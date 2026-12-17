//go:build windows

package nativeboard

// P1 Windows defect reproduction (test-only, CI runner only).
// A real separate "ADB server" process (this test binary copied to
// platform-tools\adb.exe, speaking the ADB smart-socket subset the broker
// uses and forwarding to a synthetic P5 TLS listener) gives genuine PIDs,
// process exit, TCP listener ownership and file hashes. The P5 side is a
// synthetic TLS server with the pinned certificate; the actual P5 process
// boot behaviour is covered separately (TestP1D3RealP5BootRestart).
// Supabase is never contacted: CI maps the synthetic project host to
// 127.0.0.1 and the relay is only constructed on USB loss.

import(
 "context"
 "crypto/sha256"
 "crypto/tls"
 "encoding/base64"
 "encoding/hex"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "net"
 "net/http"
 "net/http/httptest"
 "os"
 "os/exec"
 "path/filepath"
 "strconv"
 "strings"
 "sync"
 "sync/atomic"
 "testing"
 "time"
)

const p1Serial="P1SYNTH0001"
const p1RelayHost="hojavalidationfake01.supabase.co"

// ---- fake ADB server (separate process) ---------------------------------

type p1FakeADB struct{ctrl string;mu sync.Mutex;forwards map[int]net.Listener}

func (f *p1FakeADB)read(name string)string{b,_:=os.ReadFile(filepath.Join(f.ctrl,name));return strings.TrimSpace(string(b))}
func (f *p1FakeADB)log(s string){
 f.mu.Lock();defer f.mu.Unlock()
 h,e:=os.OpenFile(filepath.Join(f.ctrl,"requests.log"),os.O_APPEND|os.O_CREATE|os.O_WRONLY,0600);if e!=nil{return}
 fmt.Fprintln(h,s);h.Close()
}
func p1ADBRead(c net.Conn)(string,error){
 var h [4]byte;if _,e:=io.ReadFull(c,h[:]);e!=nil{return "",e}
 n,e:=strconv.ParseUint(string(h[:]),16,16);if e!=nil||n==0{return "",fmt.Errorf("bad length")}
 b:=make([]byte,int(n));if _,e=io.ReadFull(c,b);e!=nil{return "",e}
 return string(b),nil
}
func p1ADBData(c net.Conn,s string){fmt.Fprintf(c,"OKAY%04x%s",len(s),s)}
func p1ADBFail(c net.Conn,s string){fmt.Fprintf(c,"FAIL%04x%s",len(s),s)}
func (f *p1FakeADB)devices(state string)string{
 line:=func(serial,st,id string)string{
  if st=="device"{return serial+"\tdevice usb:1-1 product:p1 model:P1 device:p1 transport_id:"+id+"\n"}
  return serial+"\t"+st+" usb:1-1 transport_id:"+id+"\n"
 }
 switch state{
 case "device":return line(p1Serial,"device","1")
 case "unauthorized","offline":return line(p1Serial,state,"1")
 case "two":return line(p1Serial,"device","1")+line("P1OTHER0002","device","2")
 }
 return ""
}
func (f *p1FakeADB)proxy(ln net.Listener){
 for{
  c,e:=ln.Accept();if e!=nil{return}
  go func(c net.Conn){
   defer c.Close()
   u,e:=net.DialTimeout("tcp4","127.0.0.1:"+f.read("target"),3*time.Second);if e!=nil{return}
   defer u.Close()
   go func(){_,_ = io.Copy(u,c);_ = u.Close()}()
   _,_ = io.Copy(c,u)
  }(c)
 }
}
func (f *p1FakeADB)handle(c net.Conn){
 defer c.Close()
 _ = c.SetDeadline(time.Now().Add(10*time.Second))
 for{
  q,e:=p1ADBRead(c);if e!=nil{return}
  f.log(q);state:=f.read("state")
  switch{
  case q=="host-usb:get-serialno":
   switch state{
   case "device":p1ADBData(c,p1Serial)
   case "two":p1ADBFail(c,"more than one device")
   case "unauthorized":p1ADBFail(c,"device unauthorized")
   case "offline":p1ADBFail(c,"device offline")
   default:p1ADBFail(c,"no devices/emulators found")
   }
   return
  case q=="host:devices-l":p1ADBData(c,f.devices(state));return
  case q=="host:list-forward":
   f.mu.Lock();var b strings.Builder
   for p:=range f.forwards{fmt.Fprintf(&b,"%s tcp:%d %s\n",p1Serial,p,adbBoardRemote)}
   f.mu.Unlock();p1ADBData(c,b.String());return
  case q=="host:transport-id:1":
   if state!="device"{p1ADBFail(c,"device unavailable");return}
   _,_ = io.WriteString(c,"OKAY");continue
  case q=="host-transport-id:1:forward:norebind:tcp:0;"+adbBoardRemote:
   ln,e:=net.Listen("tcp4","127.0.0.1:0");if e!=nil{p1ADBFail(c,"cannot bind");return}
   port:=ln.Addr().(*net.TCPAddr).Port
   f.mu.Lock();f.forwards[port]=ln;f.mu.Unlock()
   go f.proxy(ln)
   _,_ = io.WriteString(c,"OKAY");p1ADBData(c,strconv.Itoa(port));return
  case strings.HasPrefix(q,"host-transport-id:1:killforward:tcp:"):
   p,_:=strconv.Atoi(strings.TrimPrefix(q,"host-transport-id:1:killforward:tcp:"))
   f.mu.Lock();ln,ok:=f.forwards[p];delete(f.forwards,p);f.mu.Unlock()
   if !ok{p1ADBFail(c,"listener not found");return}
   _ = ln.Close();_,_ = io.WriteString(c,"OKAYOKAY");return
  default:p1ADBFail(c,"unsupported");return
  }
 }
}

// Runs only as the copied adb.exe child; skipped in the normal run.
func TestP1FakeADBHelperProcess(t *testing.T){
 port:=os.Getenv("HOJA_P1_FAKE_ADB_PORT");ctrl:=os.Getenv("HOJA_P1_FAKE_ADB_CTRL")
 if port==""||ctrl==""{t.Skip("helper process only")}
 var ln net.Listener;var e error
 for i:=0;i<150;i++{ln,e=net.Listen("tcp4","127.0.0.1:"+port);if e==nil{break};time.Sleep(100*time.Millisecond)}
 if e!=nil{os.Exit(3)}
 f:=&p1FakeADB{ctrl:ctrl,forwards:map[int]net.Listener{}}
 if os.WriteFile(filepath.Join(ctrl,"ready-"+strconv.Itoa(os.Getpid())),[]byte("ok"),0600)!=nil{os.Exit(4)}
 for{c,e:=ln.Accept();if e!=nil{os.Exit(5)};go f.handle(c)}
}

// Holds a real profile lock in a second process (T10).
func TestP1LockHelperProcess(t *testing.T){
 dir:=os.Getenv("HOJA_P1_LOCK_DIR");if dir==""{t.Skip("helper process only")}
 if _,e:=LockProfile(dir);e!=nil{os.Exit(3)}
 if os.WriteFile(filepath.Join(dir,"..","lock-ready-"+strconv.Itoa(os.Getpid())),[]byte("ok"),0600)!=nil{os.Exit(4)}
 for{time.Sleep(time.Hour)}
}

type p1ADB struct{t *testing.T;exe,ctrl,pin string;port int;cmd *exec.Cmd}

func p1StartADB(t *testing.T,target int)*p1ADB{
 t.Helper();dir:=canonTemp(t)
 tools:=filepath.Join(dir,"platform-tools");if e:=os.MkdirAll(tools,0700);e!=nil{t.Fatal(e)}
 self,e:=os.Executable();if e!=nil{t.Fatal(e)}
 raw,e:=os.ReadFile(self);if e!=nil{t.Fatal(e)}
 exe:=filepath.Join(tools,"adb.exe");if e=os.WriteFile(exe,raw,0700);e!=nil{t.Fatal(e)}
 sum:=sha256.Sum256(raw)
 ctrl:=filepath.Join(dir,"ctrl");if e=os.MkdirAll(ctrl,0700);e!=nil{t.Fatal(e)}
 ln,e:=net.Listen("tcp4","127.0.0.1:0");if e!=nil{t.Fatal(e)};port:=ln.Addr().(*net.TCPAddr).Port;ln.Close()
 a:=&p1ADB{t:t,exe:exe,ctrl:ctrl,pin:hex.EncodeToString(sum[:]),port:port}
 a.set("state","device");a.set("target",strconv.Itoa(target))
 a.start();t.Cleanup(a.kill)
 return a
}
func (a *p1ADB)set(name,v string){a.t.Helper();if e:=os.WriteFile(filepath.Join(a.ctrl,name),[]byte(v),0600);e!=nil{a.t.Fatal(e)}}
func (a *p1ADB)start(){
 a.t.Helper()
 cmd:=exec.Command(a.exe,"-test.run=^TestP1FakeADBHelperProcess$","-test.timeout=0")
 cmd.Env=append(os.Environ(),"HOJA_P1_FAKE_ADB_PORT="+strconv.Itoa(a.port),"HOJA_P1_FAKE_ADB_CTRL="+a.ctrl)
 if e:=cmd.Start();e!=nil{a.t.Fatal("fake adb start",e)}
 a.cmd=cmd
 ready:=filepath.Join(a.ctrl,"ready-"+strconv.Itoa(cmd.Process.Pid))
 until:=time.Now().Add(20*time.Second)
 for{
  if _,e:=os.Stat(ready);e==nil{return}
  if time.Now().After(until){a.t.Fatal("fake adb not ready")}
  time.Sleep(50*time.Millisecond)
 }
}
func (a *p1ADB)pid()uint32{return uint32(a.cmd.Process.Pid)}
func (a *p1ADB)kill(){if a.cmd!=nil{_ = a.cmd.Process.Kill();_ = a.cmd.Wait();a.cmd=nil}}
func (a *p1ADB)requests()int{b,_:=os.ReadFile(filepath.Join(a.ctrl,"requests.log"));return strings.Count(string(b),"\n")}
// Direct protocol client without ownership checks: used only to emulate a
// forward left behind by a previous (crashed) broker process.
func (a *p1ADB)raw()*adbSocketRunner{
 a.t.Helper();r,e:=newADBSocketRunner(a.port,func(context.Context,int)error{return nil});if e!=nil{a.t.Fatal(e)};return r
}
func (a *p1ADB)forwardCount()int{
 a.t.Helper();ctx,c:=context.WithTimeout(context.Background(),5*time.Second);defer c()
 out,e:=a.raw().run(ctx,"forward","--list");if e!=nil{a.t.Fatal("list forwards",e)}
 return len(strings.Fields(out))/3
}
func (a *p1ADB)clearForwards(){
 a.t.Helper();ctx,c:=context.WithTimeout(context.Background(),5*time.Second);defer c()
 r:=a.raw();out,e:=r.run(ctx,"forward","--list");if e!=nil{a.t.Fatal("list forwards",e)}
 f:=strings.Fields(out)
 for i:=0;i+2<len(f);i+=3{if _,e=r.run(ctx,"-t","1","forward","--remove",f[i+1]);e!=nil{a.t.Fatal("remove forward",e)}}
}

// ---- synthetic P5 TLS endpoint ------------------------------------------

type p1P5 struct{
 srv *httptest.Server
 cred Credential
 mu sync.Mutex
 boot string
 fence transportFence
 rev uint64
 hits atomic.Int32
 activations atomic.Int32
}
func p1StartP5(t *testing.T)*p1P5{
 t.Helper();const ip="192.168.72.3"
 cert:=privateBoardTLS(t,ip,false);d:=sha256.Sum256(cert.Certificate[0])
 p:=&p1P5{cred:Credential{ip+":28864",hex.EncodeToString(d[:]),strings.Repeat("b",48),strings.Repeat("c",64),"field-class","Synthetic"}}
 p.restart()
 p.srv=httptest.NewUnstartedServer(http.HandlerFunc(p.serve))
 p.srv.TLS=&tls.Config{Certificates:[]tls.Certificate{cert}};p.srv.StartTLS();t.Cleanup(p.srv.Close)
 return p
}
func (p *p1P5)port()int{return p.srv.Listener.Addr().(*net.TCPAddr).Port}
// A phone-app restart: new boot, fence state reset, registration kept.
func (p *p1P5)restart(){b,e:=ID();if e!=nil{panic(e)};p.mu.Lock();p.boot=b;p.fence=transportFence{};p.rev=0;p.mu.Unlock()}
func (p *p1P5)currentBoot()string{p.mu.Lock();defer p.mu.Unlock();return p.boot}
func (p *p1P5)epoch()uint64{p.mu.Lock();defer p.mu.Unlock();return p.fence.Epoch}
func (p *p1P5)serve(w http.ResponseWriter,r *http.Request){
 p.hits.Add(1)
 if r.Header.Get("Authorization")!="Bearer "+p.cred.Token||r.Header.Get("X-Hoja-Board-ID")!=p.cred.BoardID{http.Error(w,"denied",403);return}
 p.mu.Lock();defer p.mu.Unlock()
 enc:=json.NewEncoder(w)
 switch r.URL.Path{
 case "/board/v1/me":_ = enc.Encode(Identity{p.cred.BoardID,p.cred.ClassID,p.cred.ClassLabel})
 case "/board/v1/transport/state":_ = enc.Encode(transportState{p.boot,p.fence})
 case "/board/v1/transport/activate":
  var q struct{Boot string `json:"p5Boot"`;RequestID string `json:"requestId"`;Expected uint64 `json:"expectedEpoch"`}
  if json.NewDecoder(r.Body).Decode(&q)!=nil||q.Boot!=p.boot||q.Expected!=p.fence.Epoch{http.Error(w,"conflict",409);return}
  p.activations.Add(1);p.fence=transportFence{q.Expected+1,"usb",p.boot,q.RequestID};_ = enc.Encode(p.fence)
 case "/board/v1/current":
  if b:=r.Header.Get("X-Hoja-P5-Boot");b!=""&&b!=p.boot{http.Error(w,"boot",409);return}
  p.rev++
  _ = enc.Encode(map[string]any{"kind":"board-current-v1","p5Boot":p.boot,"revision":p.rev,"expectedRevision":p.rev,"controlReady":true,"admissionOpen":true,"room":nil,"rooms":[]any{},"pending":[]any{}})
 default:http.Error(w,"not found",404)
 }
}

// ---- profiles and pipe helpers ------------------------------------------

func p1USBProfile(t *testing.T,p *p1P5,a *p1ADB)string{
 t.Helper();dir:=filepath.Join(canonTemp(t),"usb-only-native-profile");if e:=os.Mkdir(dir,0700);e!=nil{t.Fatal(e)}
 q:=usbOnlyProfile{1,a.pid(),a.port,a.exe,a.pin,p1Serial,p.cred.BoardID,p.cred.ClassID}
 if e:=commitUSBOnly(dir)(p.cred,q);e!=nil{t.Fatal("usb-only profile",e)}
 return dir
}
func p1JWT(exp time.Time)string{
 enc:=base64.RawURLEncoding
 claims,_:=json.Marshal(map[string]any{"role":"authenticated","sub":"p1-synthetic","exp":exp.Unix()})
 return enc.EncodeToString([]byte(`{"alg":"none","typ":"JWT"}`))+"."+enc.EncodeToString(claims)+".p1signature"
}
func p1DualProfile(t *testing.T,p *p1P5,a *p1ADB,boot string,exp time.Time)string{
 t.Helper();dir:=filepath.Join(canonTemp(t),"dual-native-profile");if e:=os.Mkdir(dir,0700);e!=nil{t.Fatal(e)}
 d:=dualProfile{1,a.pid(),a.port,a.exe,a.pin,p1Serial,"https://"+p1RelayHost,"sb_publishable_p1synthetic",p1JWT(exp),strings.Repeat("d",48),p.cred.BoardID,boot,strings.Repeat("e",64)}
 raw,e:=json.Marshal(d);if e!=nil{t.Fatal(e)}
 if e=SaveCredential(filepath.Join(dir,"board.dat"),p.cred);e!=nil{t.Fatal(e)}
 if e=saveProtected(filepath.Join(dir,"dual.dat"),raw);e!=nil{t.Fatal(e)}
 return dir
}
func p1Call(b *Broker,op string)(any,error){
 ctx,c:=context.WithTimeout(context.Background(),30*time.Second);defer c()
 return b.run(ctx,pipeRequest{1,op,json.RawMessage("{}")})
}
func p1Mode(b *Broker)string{
 v,e:=p1Call(b,"transport-status");if e!=nil{return "error"}
 m,_:=v.(map[string]string);return m["mode"]
}
func p1WaitMode(b *Broker,done func(string)bool,d time.Duration)(string,[]string){
 var seen []string;last:=""
 until:=time.Now().Add(d)
 for{
  m:=p1Mode(b);if m!=last{seen=append(seen,m);last=m}
  if done(m)||time.Now().After(until){return m,seen}
  time.Sleep(200*time.Millisecond)
 }
}
func p1ActivateUSBOnly(t *testing.T,dir string)*Broker{
 t.Helper()
 b,e:=OpenUSBOnlyBroker(dir);if e!=nil{t.Fatal("usb-only open",e)}
 v,e:=p1Call(b,"identity");if e!=nil{b.Close();t.Fatal("usb-only identity",v,e)}
 if _,ok:=v.(Identity);!ok{b.Close();t.Fatal("usb-only identity not activated",v)}
 if m:=p1Mode(b);m!="usb"{b.Close();t.Fatal("usb-only mode",m)}
 return b
}
func p1OpenDual(t *testing.T,dir string)*Broker{
 t.Helper()
 b,e:=OpenDualBroker(dir);if e!=nil{t.Fatal("dual open control",e)}
 if m:=p1Mode(b);m!="usb"{b.Close();t.Fatal("dual mode",m)}
 return b
}
func p1Outcome(ok bool)string{if ok{return "REPRODUCED"};return "NOT_REPRODUCED"}

// ---- D1: ADB server restart / PC reboot ---------------------------------

func TestP1D1ADBRestartUSBOnly(t *testing.T){
 p:=p1StartP5(t);a:=p1StartADB(t,p.port())
 dir:=p1USBProfile(t,p,a);pid1:=a.pid()
 b:=p1ActivateUSBOnly(t,dir)
 p1Result(t,"D1-CONTROL","PASS","usb-only broker opened and activated USB with the provisioned ADB PID")
 a.kill();a.start();pid2:=a.pid()
 if pid2==pid1{b.Close();t.Fatal("ADB PID unchanged after restart")}
 m1,_:=p1WaitMode(b,func(m string)bool{return m!="usb"},8*time.Second)
 m2,seen:=p1WaitMode(b,func(m string)bool{return m=="usb"},14*time.Second)
 b.Close()
 p1Result(t,"D1b",p1Outcome(m2!="usb"),fmt.Sprintf("ADB killed+restarted right after activation, concurrent with the first coordinator step (same exe/port, device present): loss=%s final=%s modes=%v",m1,m2,seen))
 _,e:=OpenUSBOnlyBroker(dir)
 p1Result(t,"D1a",p1Outcome(e!=nil),fmt.Sprintf("re-open existing usb-only profile after ADB restart: error=%v",e))
 ctx,c:=context.WithTimeout(context.Background(),10*time.Second);defer c()
 o,e:=newPinnedWindowsOwner(ctx,pid2,a.port,a.exe,a.pin)
 if e==nil{o.close()}
 p1Result(t,"D1-PROBE",map[bool]string{true:"PASS",false:"FAIL"}[e==nil],"same adb path+SHA+port with the new PID passes owner verification (only the stored PID is stale)")
}

// D1d: separate the ordinary-loss path from an in-flight race. Stop the
// approved ADB server, wait until the coordinator classifies the loss, then
// start a new server (PC reboot / adb kill-server equivalent, device present).
func TestP1D1ADBStopThenStartUSBOnly(t *testing.T){
 p:=p1StartP5(t);a:=p1StartADB(t,p.port())
 dir:=p1USBProfile(t,p,a)
 b:=p1ActivateUSBOnly(t,dir)
 time.Sleep(3*time.Second) // let the immediate first coordinator step finish (clean, not in-flight)
 a.kill()
 m1,s1:=p1WaitMode(b,func(m string)bool{return m!="usb"},10*time.Second)
 time.Sleep(3*time.Second)
 a.start()
 m2,s2:=p1WaitMode(b,func(m string)bool{return m=="usb"},14*time.Second)
 b.Close()
 p1Result(t,"D1d",p1Outcome(m2!="usb"),fmt.Sprintf("ADB stopped >=3s after activation (no in-flight step) then new ADB server started: afterStop=%s %v afterStart=%s %v",m1,s1,m2,s2))
}

func TestP1D1ADBRestartDual(t *testing.T){
 p:=p1StartP5(t);a:=p1StartADB(t,p.port())
 dir:=p1DualProfile(t,p,a,p.currentBoot(),time.Now().Add(time.Hour))
 b:=p1OpenDual(t,dir);b.Close()
 p1Result(t,"D1-DUAL-CONTROL","PASS","dual broker opened with provisioned ADB PID")
 a.kill();a.start()
 _,e:=OpenDualBroker(dir)
 p1Result(t,"D1c",p1Outcome(e!=nil),fmt.Sprintf("re-open dual profile after ADB restart: error=%v",e))
}

// ---- D3: server phone app restart (new P5 boot) --------------------------

func TestP1D3P5RestartDual(t *testing.T){
 p:=p1StartP5(t);a:=p1StartADB(t,p.port())
 dir:=p1DualProfile(t,p,a,p.currentBoot(),time.Now().Add(time.Hour))
 b:=p1OpenDual(t,dir)
 p1Result(t,"D3-CONTROL","PASS","dual broker opened against the recorded boot")
 p.restart()
 m,seen:=p1WaitMode(b,func(m string)bool{return m!="usb"},10*time.Second)
 b.Close()
 p1Result(t,"D3b","OBSERVED",fmt.Sprintf("running dual broker after P5 restart: final=%s modes=%v",m,seen))
 _,e:=OpenDualBroker(dir)
 p1Result(t,"D3a",p1Outcome(e!=nil),fmt.Sprintf("re-open dual profile after P5 restart with unchanged registration: error=%v",e))
 udir:=p1USBProfile(t,p,a)
 ub,e:=OpenUSBOnlyBroker(udir)
 ok:=false
 if e==nil{if v,e2:=p1Call(ub,"identity");e2==nil{_,ok=v.(Identity)};ub.Close()}
 p1Result(t,"D3-PROBE",map[bool]string{true:"PASS",false:"FAIL"}[ok],"usb-only profile with the same registration opens after the P5 restart (no boot pin)")
}

// ---- D4: relay JWT expiry -------------------------------------------------

func TestP1D4JWTExpiry(t *testing.T){
 p:=p1StartP5(t);a:=p1StartADB(t,p.port())
 // D4a: expired JWT at start.
 dir:=p1DualProfile(t,p,a,p.currentBoot(),time.Now().Add(-time.Minute))
 r0,h0:=a.requests(),p.hits.Load()
 _,e:=OpenDualBroker(dir)
 r1,h1:=a.requests(),p.hits.Load()
 p1Result(t,"D4a",p1Outcome(e!=nil),fmt.Sprintf("dual open with expired relay JWT while USB+P5 healthy: error=%v adbRequests=%d p5Requests=%d",e,r1-r0,h1-h0))
 // D4b: JWT expires during the session, then an ordinary USB loss/return.
 exp:=time.Now().Add(33*time.Second)
 bdir:=p1DualProfile(t,p,a,p.currentBoot(),exp)
 b:=p1OpenDual(t,bdir)
 time.Sleep(time.Until(exp.Add(-19*time.Second)))
 a.set("state","absent")
 m1,s1:=p1WaitMode(b,func(m string)bool{return m!="usb"&&m!="switching"},12*time.Second)
 a.set("state","device")
 m2,s2:=p1WaitMode(b,func(m string)bool{return m=="usb"},14*time.Second)
 b.Close();a.clearForwards()
 p1Result(t,"D4b",p1Outcome(m1=="hold"&&m2=="hold"),fmt.Sprintf("JWT expired mid-session then USB loss+return: afterLoss=%s %v afterReturn=%s %v",m1,s1,m2,s2))
 // D4c control: same loss/return with a valid JWT (relay host blocked locally).
 cdir:=p1DualProfile(t,p,a,p.currentBoot(),time.Now().Add(time.Hour))
 c:=p1OpenDual(t,cdir)
 a.set("state","absent")
 m3,s3:=p1WaitMode(c,func(m string)bool{return m!="usb"&&m!="switching"},15*time.Second)
 a.set("state","device")
 m4,s4:=p1WaitMode(c,func(m string)bool{return m=="usb"},20*time.Second)
 c.Close()
 p1Result(t,"D4c","OBSERVED",fmt.Sprintf("valid JWT, relay unreachable: afterLoss=%s %v afterReturn=%s %v",m3,s3,m4,s4))
}

// ---- D5: start without USB ------------------------------------------------

func TestP1D5StartWithoutUSB(t *testing.T){
 p:=p1StartP5(t);a:=p1StartADB(t,p.port())
 a.set("state","absent")
 dir:=p1DualProfile(t,p,a,p.currentBoot(),time.Now().Add(time.Hour))
 r0:=a.requests()
 _,e:=OpenDualBroker(dir)
 p1Result(t,"D5",p1Outcome(e!=nil),fmt.Sprintf("dual open with approved relay profile and no USB device: error=%v adbRequests=%d",e,a.requests()-r0))
 udir:=p1USBProfile(t,p,a)
 ub,e:=OpenUSBOnlyBroker(udir);waiting:=false
 if e==nil{v,e2:=p1Call(ub,"identity");m,_:=v.(map[string]bool);waiting=e2==nil&&m["usbWaiting"];ub.Close()}
 p1Result(t,"D5-PROBE",map[bool]string{true:"PASS",false:"FAIL"}[waiting],"usb-only broker starts and reports usbWaiting without a device")
 a.set("state","device")
 b,e:=OpenDualBroker(dir)
 if e==nil{b.Close()}
 p1Result(t,"D5-CONTROL",map[bool]string{true:"PASS",false:"FAIL"}[e==nil],fmt.Sprintf("same dual profile opens once the device is present: error=%v",e))
}

// ---- D6: transient ADB states, D16 ---------------------------------------

func TestP1D6TransientStates(t *testing.T){
 p:=p1StartP5(t);a:=p1StartADB(t,p.port())
 dir:=p1USBProfile(t,p,a)
 for i,st:=range []string{"offline","unauthorized","two"}{
  b:=p1ActivateUSBOnly(t,dir)
  if i==0{
   _,e1:=p1Call(b,"minimal-refresh");_,e2:=p1Call(b,"minimal-action")
   p1Result(t,"D16",map[bool]string{true:"NOT_REPRODUCED",false:"REPRODUCED"}[e1!=nil&&e2!=nil],"usb-only Go broker refuses minimal-* even though the usb-only C# patch passes dualTrial=true")
  }
  a.set("state",st)
  m1,_:=p1WaitMode(b,func(m string)bool{return m!="usb"},8*time.Second)
  time.Sleep(500*time.Millisecond)
  a.set("state","device")
  m2,seen:=p1WaitMode(b,func(m string)bool{return m=="usb"},10*time.Second)
  b.Close()
  left:=a.forwardCount()
  p1Result(t,"D6-"+st,p1Outcome(m2=="hold"),fmt.Sprintf("brief %s then device again: first=%s final=%s modes=%v forwardsLeftAfterClose=%d",st,m1,m2,seen,left))
  a.clearForwards()
 }
}

// ---- D7: loss debounce (dual) --------------------------------------------

func TestP1D7LossDebounce(t *testing.T){
 p:=p1StartP5(t);a:=p1StartADB(t,p.port())
 dir:=p1DualProfile(t,p,a,p.currentBoot(),time.Now().Add(time.Hour))
 b:=p1OpenDual(t,dir)
 e0:=p.epoch();act0:=p.activations.Load()
 a.set("state","absent")
 deadline:=time.Now().Add(usbHealthInterval+500*time.Millisecond)
 var seen []string;last:="usb"
 for time.Now().Before(deadline){m:=p1Mode(b);if m!=last{seen=append(seen,m);last=m};time.Sleep(100*time.Millisecond)}
 a.set("state","device")
 m,after:=p1WaitMode(b,func(m string)bool{return m=="usb"},25*time.Second)
 b.Close()
 left:=false;for _,s:=range append(seen,after...){if s!="usb"{left=true}}
 p1Result(t,"D7",p1Outcome(left),fmt.Sprintf("single <=%s USB absence: modes=%v then %v final=%s epochDelta=%d activations=%d",usbHealthInterval+500*time.Millisecond,seen,after,m,p.epoch()-e0,p.activations.Load()-act0))
}

// ---- D8: forward left by a previous process ------------------------------

func TestP1D8StaleForward(t *testing.T){
 p:=p1StartP5(t);a:=p1StartADB(t,p.port())
 dir:=p1USBProfile(t,p,a)
 ctx,c:=context.WithTimeout(context.Background(),10*time.Second);defer c()
 out,e:=a.raw().run(ctx,"-t","1","forward","--no-rebind","tcp:0",adbBoardRemote);if e!=nil{t.Fatal("emulated leftover forward",e)}
 b,e:=OpenUSBOnlyBroker(dir);if e!=nil{t.Fatal("open",e)}
 v,e:=p1Call(b,"identity");b.Close()
 _,activated:=v.(Identity)
 p1Result(t,"D8",p1Outcome(!activated),fmt.Sprintf("start with the same serial->tcp:28866 forward left by a dead process (local tcp:%s): identityError=%v",strings.TrimSpace(out),e))
 a.clearForwards()
 b=p1ActivateUSBOnly(t,dir);b.Close()
 p1Result(t,"D8-CONTROL","PASS","after removing the leftover forward the same profile activates")
}

// ---- T10: profile lock across real processes -----------------------------

func TestP1T10LockAcrossProcesses(t *testing.T){
 root:=canonTemp(t);dir:=filepath.Join(root,"profile")
 self,e:=os.Executable();if e!=nil{t.Fatal(e)}
 cmd:=exec.Command(self,"-test.run=^TestP1LockHelperProcess$","-test.timeout=0")
 cmd.Env=append(os.Environ(),"HOJA_P1_LOCK_DIR="+dir)
 if e=cmd.Start();e!=nil{t.Fatal(e)}
 defer func(){_ = cmd.Process.Kill();_ = cmd.Wait()}()
 ready:=filepath.Join(root,"lock-ready-"+strconv.Itoa(cmd.Process.Pid))
 for until:=time.Now().Add(20*time.Second);;{if _,e=os.Stat(ready);e==nil{break};if time.Now().After(until){t.Fatal("lock helper not ready")};time.Sleep(50*time.Millisecond)}
 if r2,e2:=LockProfile(dir);e2==nil{r2();e=nil}else{e=e2}
 p1Result(t,"T10a",map[bool]string{true:"PASS",false:"FAIL"}[e!=nil],"second process cannot lock a profile held by another live process")
 _ = cmd.Process.Kill();_ = cmd.Wait()
 rel,e:=LockProfile(dir);if e==nil{rel()}
 p1Result(t,"T10b",map[bool]string{true:"PASS",false:"FAIL"}[e==nil],"lock is released by the OS when the holder is killed (no stale lock)")
}

// ---- T02: corrupt / partial protected files ------------------------------

func TestP1T02CorruptProfile(t *testing.T){
 cred:=Credential{"192.168.0.20:28864",strings.Repeat("a",64),strings.Repeat("b",48),strings.Repeat("c",64),"field-class","Synthetic"}
 q:=usbOnlyProfile{1,4242,5037,filepath.Join(os.TempDir(),"adb.exe"),strings.Repeat("d",64),"R3CYA04D3LK",cred.BoardID,cred.ClassID}
 mk:=func()string{t.Helper();d:=filepath.Join(canonTemp(t),"usb-only-native-profile");if e:=os.Mkdir(d,0700);e!=nil{t.Fatal(e)};if e:=commitUSBOnly(d)(cred,q);e!=nil{t.Fatal(e)};return d}
 cases:=[]struct{id string;mut func(string)}{
  {"T02-empty-usb",func(d string){_ = os.WriteFile(filepath.Join(d,"usb.dat"),nil,0600)}},
  {"T02-truncated-board",func(d string){b,_:=os.ReadFile(filepath.Join(d,"board.dat"));_ = os.WriteFile(filepath.Join(d,"board.dat"),b[:len(b)/2],0600)}},
  {"T02-missing-usb",func(d string){_ = os.Remove(filepath.Join(d,"usb.dat"))}},
  {"T02-garbage-board",func(d string){_ = os.WriteFile(filepath.Join(d,"board.dat"),[]byte("not dpapi"),0600)}},
 }
 for _,c:=range cases{
  d:=mk();c.mut(d)
  _,_,e:=loadUSBOnly(d)
  p1Result(t,c.id,map[bool]string{true:"PASS",false:"FAIL"}[e!=nil],"profile load fails closed")
 }
 d:=mk();tmp,_:=filepath.Glob(filepath.Join(d,".board-*.tmp"))
 p1Result(t,"T02-tmp",map[bool]string{true:"PASS",false:"FAIL"}[len(tmp)==0],fmt.Sprintf("no temp files after normal atomic saves (found %d)",len(tmp)))
}

// D1-DIAG: component-level classification of an approved ADB server exit,
// using the same owner/runner/observer wiring as OpenUSBOnlyBroker. Separates
// "exit is classified as hold" from "a step in flight during the exit holds".
func TestP1D1ObserverDiagnostic(t *testing.T){
 p:=p1StartP5(t);a:=p1StartADB(t,p.port())
 ctx,cancel:=context.WithTimeout(context.Background(),60*time.Second);defer cancel()
 owner,e:=newPinnedWindowsOwner(ctx,a.pid(),a.port,a.exe,a.pin);if e!=nil{t.Fatal("owner",e)}
 defer owner.close()
 runner,e:=newADBSocketRunner(a.port,owner.check);if e!=nil{t.Fatal(e)}
 o:=&approvedUSBObserver{credential:p.cred,serial:p1Serial,serverPort:a.port,run:runner.run,check:owner.check}
 defer o.close(context.Background())
 kinds:=map[usbHealthKind]string{usbUnverified:"hold",usbAvailable:"available",usbUnavailable:"lost"}
 var durs []time.Duration
 for i:=0;i<5;i++{
  s:=time.Now();pr,c:=context.WithTimeout(ctx,usbHealthTimeout);h:=o.observe(pr);c();durs=append(durs,time.Since(s))
  if h.kind!=usbAvailable{t.Fatal("steady observe",kinds[h.kind])}
 }
 a.kill();time.Sleep(500*time.Millisecond)
 ce:=owner.check(ctx,a.port)
 pr,c:=context.WithTimeout(ctx,usbHealthTimeout);h:=o.observe(pr);c()
 p1Result(t,"D1-DIAG","OBSERVED",fmt.Sprintf("steady observe durations=%v (interval %s, timeout %s); after clean exit: check=%v stoppedSentinel=%v observe=%s",durs,usbHealthInterval,usbHealthTimeout,ce,errors.Is(ce,errApprovedADBStopped),kinds[h.kind]))
}

// D1-DIAG2: the usb-only broker wiring (observer -> openUSBOnlyManager ->
// usbOnlyCoordinator.step) rebuilt in the test with a logging observer, so
// the per-step classification after an ADB exit is visible.
func TestP1D1CoordinatorDiagnostic(t *testing.T){
 p:=p1StartP5(t);a:=p1StartADB(t,p.port())
 ctx,cancel:=context.WithTimeout(context.Background(),60*time.Second);defer cancel()
 owner,e:=newPinnedWindowsOwner(ctx,a.pid(),a.port,a.exe,a.pin);if e!=nil{t.Fatal("owner",e)}
 defer owner.close()
 runner,e:=newADBSocketRunner(a.port,owner.check);if e!=nil{t.Fatal(e)}
 o:=&approvedUSBObserver{credential:p.cred,serial:p1Serial,serverPort:a.port,run:runner.run,check:owner.check}
 defer o.close(context.Background())
 kinds:=map[usbHealthKind]string{usbUnverified:"hold",usbAvailable:"available",usbUnavailable:"lost"}
 var mu sync.Mutex;var log []string
 logged:=func(c context.Context)usbHealth{
  ce:=owner.check(c,a.port);h:=o.observe(c)
  mu.Lock();log=append(log,fmt.Sprintf("%s(check=%v)",kinds[h.kind],ce));mu.Unlock()
  return h
 }
 h:=logged(ctx);if h.kind!=usbAvailable{t.Fatal("initial observe",kinds[h.kind])}
 m,e:=openUSBOnlyManager(ctx,h,&memoryJournal{});if e!=nil{t.Fatal("manager",e)}
 c,e:=newUSBOnlyCoordinator(m,logged);if e!=nil{t.Fatal("coordinator",e)}
 var modes []string
 for i:=0;i<2;i++{md,_:=c.step(ctx);modes=append(modes,md)}
 a.kill();time.Sleep(300*time.Millisecond)
 for i:=0;i<3;i++{md,_:=c.step(ctx);modes=append(modes,md)}
 mu.Lock();defer mu.Unlock()
 p1Result(t,"D1-DIAG2","OBSERVED",fmt.Sprintf("modes=%v observations=%v",modes,log))
}
