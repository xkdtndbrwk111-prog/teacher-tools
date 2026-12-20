//go:build windows

package nativeboard

// P2 acceptance (converted from the P1 Windows defect reproductions,
// test-only, CI runner only). Same real separate fake-ADB process and
// synthetic pinned-TLS P5 as P1. Profiles are written in the legacy v1
// format so every scenario also exercises the automatic v1->v2 migration.
// The fake adb.exe digest is injected into the approved inventory per test.
// Supabase is never contacted: CI maps the synthetic host to 127.0.0.1.
import(
 "bytes"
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
 case "unauthorized","offline","authorizing","connecting":return line(p1Serial,state,"1")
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
  case q=="host:devices-l":p1ADBData(c,f.devices(state));return
  case q=="host:list-forward":
   f.mu.Lock();var b strings.Builder
   for p:=range f.forwards{fmt.Fprintf(&b,"%s tcp:%d %s\n",p1Serial,p,adbBoardRemote)}
   f.mu.Unlock();p1ADBData(c,b.String());return
  case q=="host:transport:"+p1Serial:
   if state!="device"&&state!="two"{p1ADBFail(c,"device unavailable");return}
   _,_ = io.WriteString(c,"OKAY");continue
  case q=="host-serial:"+p1Serial+":forward:norebind:tcp:0;"+adbBoardRemote:
   if state!="device"&&state!="two"{p1ADBFail(c,"device unavailable");return}
   ln,e:=net.Listen("tcp4","127.0.0.1:0");if e!=nil{p1ADBFail(c,"cannot bind");return}
   port:=ln.Addr().(*net.TCPAddr).Port
   f.mu.Lock();f.forwards[port]=ln;f.mu.Unlock()
   go f.proxy(ln)
   _,_ = io.WriteString(c,"OKAY");p1ADBData(c,strconv.Itoa(port));return
  case strings.HasPrefix(q,"host-serial:"+p1Serial+":killforward:tcp:"):
   p,_:=strconv.Atoi(strings.TrimPrefix(q,"host-serial:"+p1Serial+":killforward:tcp:"))
   f.mu.Lock();ln,ok:=f.forwards[p];delete(f.forwards,p);f.mu.Unlock()
   if !ok{p1ADBFail(c,"listener not found");return}
   _ = ln.Close();_,_ = io.WriteString(c,"OKAYOKAY");return
  default:p1ADBFail(c,"unsupported");return
  }
 }
}

// Runs only as the copied adb.exe child; skipped in the normal run.
func TestP2AFakeADBHelperProcess(t *testing.T){
 port:=os.Getenv("HOJA_P1_FAKE_ADB_PORT");ctrl:=os.Getenv("HOJA_P1_FAKE_ADB_CTRL")
 if port==""||ctrl==""{t.Skip("helper process only")}
 var ln net.Listener;var e error
 for i:=0;i<150;i++{ln,e=net.Listen("tcp4","127.0.0.1:"+port);if e==nil{break};time.Sleep(100*time.Millisecond)}
 if e!=nil{os.Exit(3)}
 f:=&p1FakeADB{ctrl:ctrl,forwards:map[int]net.Listener{}}
 if os.WriteFile(filepath.Join(ctrl,"ready-"+strconv.Itoa(os.Getpid())),[]byte("ok"),0600)!=nil{os.Exit(4)}
 for{c,e:=ln.Accept();if e!=nil{os.Exit(5)};go f.handle(c)}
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
 cmd:=exec.Command(a.exe,"-test.run=^TestP2AFakeADBHelperProcess$","-test.timeout=0")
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
 for i:=0;i+2<len(f);i+=3{if _,e=r.run(ctx,"-s",p1Serial,"forward","--remove",f[i+1]);e!=nil{a.t.Fatal("remove forward",e)}}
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
// A phone-app restart: new boot; the persisted fence and registration are
// kept, exactly like the real P5 (BoardTransportFences is persisted).
func (p *p1P5)restart(){b,e:=ID();if e!=nil{panic(e)};p.mu.Lock();p.boot=b;p.rev=0;p.mu.Unlock()}
// Storage wiped: fence record lost. Ambiguous, must not be auto-adopted.
func (p *p1P5)wipe(){b,e:=ID();if e!=nil{panic(e)};p.mu.Lock();p.boot=b;p.fence=transportFence{};p.rev=0;p.mu.Unlock()}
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


// ---- legacy v1 profiles (migrated on open) and pipe helpers --------------

func p1USBProfile(t *testing.T,p *p1P5,a *p1ADB)string{
 t.Helper();withApprovedADB(t,a.pin)
 dir:=filepath.Join(canonTemp(t),"usb-only-native-profile");if e:=os.Mkdir(dir,0700);e!=nil{t.Fatal(e)}
 raw,e:=json.Marshal(usbOnlyProfileV1{1,a.pid(),a.port,a.exe,a.pin,p1Serial,p.cred.BoardID,p.cred.ClassID});if e!=nil{t.Fatal(e)}
 if e=SaveCredential(filepath.Join(dir,"board.dat"),p.cred);e!=nil{t.Fatal(e)}
 if e=saveProtected(filepath.Join(dir,"usb.dat"),raw);e!=nil{t.Fatal(e)}
 return dir
}
func p1JWT(exp time.Time)string{
 enc:=base64.RawURLEncoding
 claims,_:=json.Marshal(map[string]any{"role":"authenticated","sub":"p1-synthetic","exp":exp.Unix()})
 return enc.EncodeToString([]byte(`{"alg":"none","typ":"JWT"}`))+"."+enc.EncodeToString(claims)+".p1signature"
}
func p1DualProfile(t *testing.T,p *p1P5,a *p1ADB,boot string,exp time.Time)string{
 t.Helper();withApprovedADB(t,a.pin)
 dir:=filepath.Join(canonTemp(t),"dual-native-profile");if e:=os.Mkdir(dir,0700);e!=nil{t.Fatal(e)}
 d:=dualProfileV1{1,a.pid(),a.port,a.exe,a.pin,p1Serial,"https://"+p1RelayHost,"sb_publishable_p1synthetic",p1JWT(exp),strings.Repeat("d",48),p.cred.BoardID,boot,strings.Repeat("e",64)}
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
 b,e:=OpenDualBroker(dir);if e!=nil{t.Fatal("dual open",e)}
 if m:=p1Mode(b);m!="usb"{b.Close();t.Fatal("dual mode",m)}
 return b
}
func p2Pass(ok bool)string{if ok{return "PASS"};return "FAIL"}
func p2Check(t *testing.T,id string,ok bool,detail string){t.Helper();p2Result(t,id,p2Pass(ok),detail);if !ok{t.Error(id,detail)}}

// ---- D1: ADB server restart / PC reboot ---------------------------------

func TestP2AD1ADBRestartUSBOnly(t *testing.T){
 p:=p1StartP5(t);a:=p1StartADB(t,p.port())
 dir:=p1USBProfile(t,p,a);pid1:=a.pid()
 b:=p1ActivateUSBOnly(t,dir)
 raw,e:=loadProtected(filepath.Join(dir,"usb.dat"));v2:=e==nil&&bytes.Contains(raw,[]byte(`"version":2`))&&!bytes.Contains(raw,[]byte("adbPid"))
 _,be:=os.Stat(filepath.Join(dir,"usb.dat.v1.bak"))
 p2Check(t,"F0-OPEN-MIGRATED",v2&&be==nil,"v1 usb-only profile migrated to v2 on open, backup kept")
 // In-flight race: restart right after activation (D1b).
 a.kill();a.start()
 if a.pid()==pid1{b.Close();t.Fatal("ADB PID unchanged after restart")}
 m2,seen:=p1WaitMode(b,func(m string)bool{return m=="usb"},20*time.Second)
 b.Close()
 p2Check(t,"D1b",m2=="usb",fmt.Sprintf("ADB killed+restarted during the first step: final=%s modes=%v",m2,seen))
 // Re-open after restart with a different PID (D1a).
 b,e=OpenUSBOnlyBroker(dir);ok:=false
 if e==nil{v,e2:=p1Call(b,"identity");_,ok=v.(Identity);ok=ok&&e2==nil;b.Close()}
 p2Check(t,"D1a",ok,fmt.Sprintf("re-open after ADB restart (new PID): error=%v",e))
}
func TestP2AD1ADBStopThenStartUSBOnly(t *testing.T){
 p:=p1StartP5(t);a:=p1StartADB(t,p.port())
 dir:=p1USBProfile(t,p,a)
 b:=p1ActivateUSBOnly(t,dir)
 time.Sleep(3*time.Second)
 a.kill()
 m1,s1:=p1WaitMode(b,func(m string)bool{return m=="offline"||m=="hold"},12*time.Second)
 if _,e:=p1Call(b,"current");e==nil{t.Error("read allowed while ADB stopped")}
 time.Sleep(3*time.Second)
 a.start()
 m2,s2:=p1WaitMode(b,func(m string)bool{return m=="usb"||m=="hold"},20*time.Second)
 _,ce:=p1Call(b,"current")
 b.Close()
 p2Check(t,"D1d",m1=="offline"&&m2=="usb"&&ce==nil,fmt.Sprintf("ADB stopped then new verified server: afterStop=%s %v afterStart=%s %v currentErr=%v",m1,s1,m2,s2,ce))
}
func TestP2AD1ADBRestartDual(t *testing.T){
 p:=p1StartP5(t);a:=p1StartADB(t,p.port())
 dir:=p1DualProfile(t,p,a,p.currentBoot(),time.Now().Add(time.Hour))
 b:=p1OpenDual(t,dir);b.Close()
 a.kill();a.start()
 b,e:=OpenDualBroker(dir);m:=""
 if e==nil{m=p1Mode(b);b.Close()}
 p2Check(t,"D1c",e==nil&&m=="usb",fmt.Sprintf("re-open dual after ADB restart: error=%v mode=%s",e,m))
}
// Replacement ADB server not in the approved inventory: security hold.
func TestP2AD1UnapprovedReplacement(t *testing.T){
 p:=p1StartP5(t);a:=p1StartADB(t,p.port())
 dir:=p1USBProfile(t,p,a)
 b:=p1ActivateUSBOnly(t,dir)
 time.Sleep(3*time.Second)
 a.kill()
 p1WaitMode(b,func(m string)bool{return m=="offline"},12*time.Second)
 // Same path, different bytes (and digest): an unapproved binary.
 raw,e:=os.ReadFile(a.exe);if e!=nil{t.Fatal(e)}
 if e=os.WriteFile(a.exe,append(raw,[]byte("unapproved")...),0700);e!=nil{t.Fatal(e)}
 a.start()
 m,seen:=p1WaitMode(b,func(m string)bool{return m=="usb"||m=="hold"},15*time.Second)
 b.Close()
 p2Check(t,"F1-UNAPPROVED",m=="hold",fmt.Sprintf("replacement adb.exe with a non-inventory digest: final=%s modes=%v",m,seen))
}

// ---- D3: server phone app restart ----------------------------------------

func TestP2AD3P5Restart(t *testing.T){
 p:=p1StartP5(t);a:=p1StartADB(t,p.port())
 dir:=p1DualProfile(t,p,a,p.currentBoot(),time.Now().Add(time.Hour))
 b:=p1OpenDual(t,dir)
 e0,boot0:=p.epoch(),p.currentBoot()
 p.restart()
 m,seen:=p1WaitMode(b,func(m string)bool{return m=="usb"&&p.epoch()==e0+1||m=="hold"},15*time.Second)
 _,ce:=p1Call(b,"current")
 b.Close()
 p2Check(t,"D3b",m=="usb"&&p.epoch()==e0+1&&p.currentBoot()!=boot0&&ce==nil,fmt.Sprintf("running dual broker across P5 restart: final=%s modes=%v epoch %d->%d currentErr=%v",m,seen,e0,p.epoch(),ce))
 b,e:=OpenDualBroker(dir);mo:=""
 if e==nil{mo=p1Mode(b);b.Close()}
 p2Check(t,"D3a",e==nil&&mo=="usb",fmt.Sprintf("re-open dual profile after P5 restart: error=%v mode=%s",e,mo))
 // Wiped P5 fence after restart is ambiguous: never auto-adopted.
 b=p1OpenDual(t,dir)
 p.wipe()
 m,seen=p1WaitMode(b,func(m string)bool{return m=="hold"||m=="usb"&&p.epoch()!=0},12*time.Second)
 b.Close()
 p2Check(t,"F3-WIPED",m=="hold",fmt.Sprintf("P5 restart with lost fence record: final=%s modes=%v",m,seen))
}

// ---- D4: relay JWT expiry -------------------------------------------------

func TestP2AD4JWTExpiry(t *testing.T){
 p:=p1StartP5(t);a:=p1StartADB(t,p.port())
 dir:=p1DualProfile(t,p,a,p.currentBoot(),time.Now().Add(-time.Minute))
 b,e:=OpenDualBroker(dir);m:=""
 if e==nil{m=p1Mode(b)}
 p2Check(t,"D4a",e==nil&&m=="usb",fmt.Sprintf("dual open with expired relay JWT, USB healthy: error=%v mode=%s",e,m))
 if e!=nil{return}
 a.set("state","absent")
 m1,s1:=p1WaitMode(b,func(m string)bool{return m=="waiting-usb"||m=="hold"},12*time.Second)
 _,ce:=p1Call(b,"current")
 a.set("state","device")
 m2,s2:=p1WaitMode(b,func(m string)bool{return m=="usb"||m=="hold"},14*time.Second)
 b.Close()
 p2Check(t,"D4b",m1=="waiting-usb"&&ce!=nil&&m2=="usb",fmt.Sprintf("expired JWT then USB loss+return: afterLoss=%s %v (current refused=%v) afterReturn=%s %v",m1,s1,ce!=nil,m2,s2))
}

// ---- D5: start without USB ------------------------------------------------

func TestP2AD5StartWithoutUSB(t *testing.T){
 p:=p1StartP5(t);a:=p1StartADB(t,p.port())
 a.set("state","absent")
 dir:=p1DualProfile(t,p,a,p.currentBoot(),time.Now().Add(time.Hour))
 h0:=p.hits.Load()
 b,e:=OpenDualBroker(dir)
 if e!=nil{p2Check(t,"D5",false,fmt.Sprintf("dual open without USB: %v",e));return}
 v,e1:=p1Call(b,"identity");w,_:=v.(map[string]bool)
 _,e2:=p1Call(b,"current");_,e3:=p1Call(b,"open")
 p2Check(t,"D5",e1==nil&&w["usbWaiting"]&&e2!=nil&&e3!=nil&&p.hits.Load()==h0,fmt.Sprintf("dual start without USB: waiting=%v currentRefused=%v openRefused=%v p5Hits=%d",w["usbWaiting"],e2!=nil,e3!=nil,p.hits.Load()-h0))
 a.set("state","device")
 v,e=p1Call(b,"identity");_,ok:=v.(Identity);m:=p1Mode(b)
 b.Close()
 p2Check(t,"D5-ARRIVE",e==nil&&ok&&m=="usb",fmt.Sprintf("USB arrives later: identity ok=%v mode=%s err=%v",ok,m,e))
}

// ---- D6: transient ADB states --------------------------------------------

func TestP2AD6TransientStates(t *testing.T){
 p:=p1StartP5(t);a:=p1StartADB(t,p.port())
 dir:=p1USBProfile(t,p,a)
 for _,st:=range []string{"offline","unauthorized"}{
  b:=p1ActivateUSBOnly(t,dir)
  time.Sleep(2500*time.Millisecond)
  a.set("state",st)
  m1,_:=p1WaitMode(b,func(m string)bool{return m!="usb"},8*time.Second)
  _,ce:=p1Call(b,"current")
  time.Sleep(500*time.Millisecond)
  a.set("state","device")
  m2,seen:=p1WaitMode(b,func(m string)bool{return m=="usb"||m=="hold"},10*time.Second)
  b.Close()
  left:=a.forwardCount()
  p2Check(t,"D6-"+st,m1=="checking"&&ce!=nil&&m2=="usb"&&left==0,fmt.Sprintf("brief %s then device: first=%s (blocked=%v) final=%s modes=%v forwardsLeft=%d",st,m1,ce!=nil,m2,seen,left))
  a.clearForwards()
 }
 // PO 2026-12-20: a second debugging phone on the same PC is ignored; the
 // approved phone stays on USB (every request names its serial).
 {
  b:=p1ActivateUSBOnly(t,dir)
  m0,_:=p1WaitMode(b,func(m string)bool{return m=="usb"},10*time.Second)
  a.set("state","two")
  m1,seen:=p1WaitMode(b,func(m string)bool{return m!="usb"},6*time.Second)
  _,ce:=p1Call(b,"current")
  a.set("state","device");b.Close();left:=a.forwardCount();a.clearForwards()
  p2Check(t,"D6-SECOND-PHONE",m0=="usb"&&m1=="usb"&&ce==nil&&left==0,fmt.Sprintf("second phone attached: start=%s during=%s modes=%v current-err=%v forwardsLeft=%d",m0,m1,seen,ce,left))
 }
 // Persisting unauthorized beyond the window is a hold (never silent).
 b:=p1ActivateUSBOnly(t,dir)
 a.set("state","unauthorized")
 m,seen:=p1WaitMode(b,func(m string)bool{return m=="hold"},20*time.Second)
 a.set("state","device");b.Close();a.clearForwards()
 p2Check(t,"D6-PERSIST",m=="hold",fmt.Sprintf("unauthorized > 10 s / 5 observations: final=%s modes=%v",m,seen))
}

// ---- D7: loss debounce (dual) --------------------------------------------

func TestP2AD7LossDebounce(t *testing.T){
 p:=p1StartP5(t);a:=p1StartADB(t,p.port())
 dir:=p1DualProfile(t,p,a,p.currentBoot(),time.Now().Add(time.Hour))
 b:=p1OpenDual(t,dir)
 time.Sleep(2500*time.Millisecond)
 e0:=p.epoch();act0:=p.activations.Load()
 a.set("state","absent")
 var seen []string;last:="usb";blocked:=false
 // Shorter than one health interval: at most one loss observation.
 for d:=time.Now().Add(1500*time.Millisecond);time.Now().Before(d);{
  m:=p1Mode(b);if m!=last{seen=append(seen,m);last=m}
  if m=="checking"{if _,e:=p1Call(b,"current");e!=nil{blocked=true}}
  time.Sleep(100*time.Millisecond)
 }
 a.set("state","device")
 m,after:=p1WaitMode(b,func(m string)bool{return m=="usb"},10*time.Second)
 b.Close()
 bad:=false;for _,s:=range append(seen,after...){if s=="switching"||s=="supabase"||s=="waiting-usb"||s=="hold"{bad=true}}
 p2Check(t,"D7",!bad&&m=="usb"&&p.epoch()==e0&&p.activations.Load()==act0&&(len(seen)==0||blocked),fmt.Sprintf("single 1.5 s USB absence: modes=%v then %v final=%s epochDelta=%d activations=%d blockedWhileChecking=%v",seen,after,m,p.epoch()-e0,p.activations.Load()-act0,blocked))
}

// ---- D8: forward left by a previous (crashed) process --------------------

func TestP2AD8StaleForward(t *testing.T){
 p:=p1StartP5(t);a:=p1StartADB(t,p.port())
 dir:=p1USBProfile(t,p,a)
 ctx,c:=context.WithTimeout(context.Background(),10*time.Second);defer c()
 out,e:=a.raw().run(ctx,"-s",p1Serial,"forward","--no-rebind","tcp:0",adbBoardRemote);if e!=nil{t.Fatal("emulated leftover",e)}
 local:="tcp:"+strings.TrimSpace(out)
 // Crash state: the dead process had recorded its owned forward.
 if e=ownedForwardRecorder(dir,p1Serial)(local);e!=nil{t.Fatal(e)}
 b,e:=OpenUSBOnlyBroker(dir);if e!=nil{t.Fatal("open",e)}
 v,e:=p1Call(b,"identity");_,activated:=v.(Identity)
 n:=a.forwardCount()
 b.Close()
 _,fe:=os.Stat(filepath.Join(dir,"forward.dat"))
 p2Check(t,"D8",activated&&n==1&&a.forwardCount()==0&&os.IsNotExist(fe),fmt.Sprintf("recorded leftover %s removed, activated=%v err=%v forwardsWhileActive=%d afterClose=%d recordRemoved=%v",local,activated,e,n,a.forwardCount(),os.IsNotExist(fe)))
 // Unrecorded mapping (made by hand or another tool): untouched and ignored;
 // the board starts on its own forward (field 2026-12-20 B1: it used to hold,
 // and the board did not start until adb kill-server).
 out,e=a.raw().run(ctx,"-s",p1Serial,"forward","--no-rebind","tcp:0",adbBoardRemote);if e!=nil{t.Fatal(e)}
 b,e=OpenUSBOnlyBroker(dir);if e!=nil{t.Fatal(e)}
 v,ie:=p1Call(b,"identity");_,act:=v.(Identity);during:=a.forwardCount();b.Close()
 p2Check(t,"D8-FOREIGN",ie==nil&&act&&during==2&&a.forwardCount()==1,fmt.Sprintf("unrecorded leftover tcp:%s kept, board started on its own forward: activated=%v err=%v forwardsWhileActive=%d afterClose=%d",strings.TrimSpace(out),act,ie,during,a.forwardCount()))
 a.clearForwards()
}

// ---- F0 HOLD on an untrusted v1 profile ----------------------------------

func TestP2AF0UntrustedProfileHolds(t *testing.T){
 p:=p1StartP5(t);a:=p1StartADB(t,p.port())
 dir:=p1USBProfile(t,p,a)
 approvedADBInventoryMu.Lock();delete(approvedADBInventory,a.pin);approvedADBInventoryMu.Unlock()
 before,_:=loadProtected(filepath.Join(dir,"usb.dat"))
 board0,_:=os.ReadFile(filepath.Join(dir,"board.dat"))
 _,e:=OpenUSBOnlyBroker(dir)
 after,_:=loadProtected(filepath.Join(dir,"usb.dat"))
 board1,_:=os.ReadFile(filepath.Join(dir,"board.dat"))
 _,be:=os.Stat(filepath.Join(dir,"usb.dat.v1.bak"))
 p2Check(t,"F0-HOLD",errors.Is(e,errProfileHold)&&bytes.Equal(before,after)&&bytes.Equal(board0,board1)&&os.IsNotExist(be),fmt.Sprintf("unapproved digest: err=%v profileUnchanged=%v boardUnchanged=%v",e,bytes.Equal(before,after),bytes.Equal(board0,board1)))
}

// Field 2026-12-20 (B2): started with the phone attached but not yet listed by
// a fresh ADB server -> USB at open, no teacher action; started with the phone
// absent and plugged in later -> USB on the next identity (the page asks again
// while usbWaiting).
func TestP2AD5ColdADBPhoneListedLate(t *testing.T){
 p:=p1StartP5(t);a:=p1StartADB(t,p.port())
 a.set("state","absent")
 dir:=p1DualProfile(t,p,a,p.currentBoot(),time.Now().Add(time.Hour))
 go func(){time.Sleep(700*time.Millisecond);a.set("state","device")}()
 b,e:=OpenDualBroker(dir)
 if e!=nil{p2Check(t,"D5-COLD-PRESENT",false,fmt.Sprintf("open: %v",e));return}
 v,e1:=p1Call(b,"identity");_,ok:=v.(Identity);m:=p1Mode(b)
 b.Close();a.clearForwards()
 p2Check(t,"D5-COLD-PRESENT",e1==nil&&ok&&m=="usb",fmt.Sprintf("phone listed 0.7 s after open: identity ok=%v mode=%s err=%v",ok,m,e1))
 a.set("state","absent")
 b,e=OpenDualBroker(dir)
 if e!=nil{p2Check(t,"D5-LATER-PLUG",false,fmt.Sprintf("open: %v",e));return}
 waits:=0
 for i:=0;i<3;i++{v,_=p1Call(b,"identity");if w,_:=v.(map[string]bool);w["usbWaiting"]{waits++}}
 a.set("state","device")
 var m2 string;var ok2 bool
 for i:=0;i<5&&!ok2;i++{v,_=p1Call(b,"identity");_,ok2=v.(Identity);time.Sleep(300*time.Millisecond)}
 m2=p1Mode(b);b.Close()
 p2Check(t,"D5-LATER-PLUG",waits==3&&ok2&&m2=="usb",fmt.Sprintf("absent: waiting identities=%d; plugged: identity ok=%v mode=%s",waits,ok2,m2))
}
