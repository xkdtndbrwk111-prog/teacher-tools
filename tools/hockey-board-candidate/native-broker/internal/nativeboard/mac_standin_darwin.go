//go:build darwin && macstandin

package nativeboard

// TEST-ONLY macOS board stand-in for the matched USB / private relay field
// rehearsal (NOT RELEASE, NOT the HOJA board). It reuses the unchanged native
// transition code (automaticCoordinator, Manager, minimalHandoff,
// approvedUSBObserver, privateRealtimeExchange, minimalClient). Only these
// parts are Mac-specific: the ADB server owner check (lsof instead of the
// Windows pinned process handle), owner-only files instead of DPAPI, a local
// control socket, counters and explicit, logged fault injection for G-tests.
// No ADB shell/install/files: only the fixed host services of adbSocketRunner.

import (
 "bufio"
 "context"
 "crypto/rand"
 "crypto/sha256"
 "encoding/base64"
 "encoding/hex"
 "encoding/json"
 "errors"
 "flag"
 "fmt"
 "io"
 "net"
 "os"
 "os/exec"
 "path/filepath"
 "strconv"
 "strings"
 "sync"
 "sync/atomic"
 "syscall"
 "time"
)

// ---------- ADB server owner (lsof based, test only) ----------
type macADBOwner struct{
 pid,port int
 path string
 mu sync.Mutex
 ok map[int]time.Time
}
func macLsof(ctx context.Context,args ...string)(string,error){
 c,cancel:=context.WithTimeout(ctx,1200*time.Millisecond);defer cancel()
 out,e:=exec.CommandContext(c,"/usr/sbin/lsof",args...).Output();return string(out),e
}
func macPidExe(ctx context.Context,pid int)(string,error){
 out,e:=macLsof(ctx,"-nP","-a","-p",strconv.Itoa(pid),"-d","txt","-Fn");if e!=nil{return "",e}
 for _,l:=range strings.Split(out,"\n"){if strings.HasPrefix(l,"n/"){return l[1:],nil}}
 return "",errors.New("executable unavailable")
}
func newMacADBOwner(ctx context.Context,port int,path,pin string)(*macADBOwner,error){
 if port<1024||port>65535||!filepath.IsAbs(path)||!hexN(pin,64){return nil,errors.New("approved ADB configuration required")}
 canonical,e:=filepath.EvalSymlinks(path);if e!=nil||canonical!=filepath.Clean(path){return nil,errors.New("approved ADB path must be canonical")}
 f,e:=os.Open(path);if e!=nil{return nil,e};h:=sha256.New();_,e=io.Copy(h,io.LimitReader(f,128<<20));f.Close()
 if e!=nil||hex.EncodeToString(h.Sum(nil))!=pin{return nil,errors.New("approved ADB digest mismatch")}
 out,e:=macLsof(ctx,"-nP","-iTCP:"+strconv.Itoa(port),"-sTCP:LISTEN","-Fp");if e!=nil{return nil,errors.New("ADB server not listening")}
 pid:=0
 for _,l:=range strings.Split(out,"\n"){if strings.HasPrefix(l,"p"){v,e:=strconv.Atoi(l[1:]);if e!=nil||pid!=0&&pid!=v{return nil,errors.New("ambiguous ADB listener")};pid=v}}
 if pid==0{return nil,errors.New("ADB listener owner unknown")}
 exe,e:=macPidExe(ctx,pid);if e!=nil{return nil,e}
 if r,e:=filepath.EvalSymlinks(exe);e!=nil||r!=canonical{return nil,errors.New("ADB server image mismatch")}
 o:=&macADBOwner{pid:pid,port:port,path:canonical,ok:map[int]time.Time{}}
 if e=o.check(ctx,port);e!=nil{return nil,e};return o,nil
}
// Verifies the port is a loopback listener of the approved ADB server PID.
// Positive results are cached for 1 s to stay inside the 1.5 s health budget.
func(o *macADBOwner)check(ctx context.Context,port int)error{
 if e:=syscall.Kill(o.pid,0);errors.Is(e,syscall.ESRCH){return errApprovedADBStopped}
 o.mu.Lock();t,ok:=o.ok[port];o.mu.Unlock()
 if ok&&time.Since(t)<time.Second{return nil}
 out,e:=macLsof(ctx,"-nP","-a","-p",strconv.Itoa(o.pid),"-iTCP:"+strconv.Itoa(port),"-sTCP:LISTEN","-Fn")
 if e!=nil{if e2:=syscall.Kill(o.pid,0);errors.Is(e2,syscall.ESRCH){return errApprovedADBStopped};return errors.New("listener not owned by approved ADB")}
 found:=false
 for _,l:=range strings.Split(out,"\n"){
  if !strings.HasPrefix(l,"n"){continue}
  if l!="n127.0.0.1:"+strconv.Itoa(port){return errors.New("non-loopback ADB listener")}
  found=true
 }
 if !found{return errors.New("listener not owned by approved ADB")}
 o.mu.Lock();o.ok[port]=time.Now();o.mu.Unlock();return nil
}

// ---------- event log and counters ----------
type macLog struct{mu sync.Mutex;f *os.File;start time.Time}
func(l *macLog)ev(event string,kv ...any){
 m:=map[string]any{"t":time.Now().Format("15:04:05.000"),"ms":time.Since(l.start).Milliseconds(),"event":event}
 for i:=0;i+1<len(kv);i+=2{m[fmt.Sprint(kv[i])]=kv[i+1]}
 b,_:=json.Marshal(m);l.mu.Lock();defer l.mu.Unlock()
 if l.f!=nil{l.f.Write(append(b,'\n'))};fmt.Println(string(b))
}
type macStats struct{
 Exchanges,ExchangeOK,ExchangeFail,Dropped,Blocked atomic.Int64
 AppBytesOut,AppBytesIn atomic.Int64
 Sockets,DialFail,FramesOut,FramesIn,WSBytesOut,WSBytesIn atomic.Int64
}
func(s *macStats)snap()map[string]int64{
 return map[string]int64{"exchanges":s.Exchanges.Load(),"ok":s.ExchangeOK.Load(),"fail":s.ExchangeFail.Load(),"dropped":s.Dropped.Load(),"blocked":s.Blocked.Load(),
  "appBytesOut":s.AppBytesOut.Load(),"appBytesIn":s.AppBytesIn.Load(),"sockets":s.Sockets.Load(),"dialFail":s.DialFail.Load(),
  "framesOut":s.FramesOut.Load(),"framesIn":s.FramesIn.Load(),"wsBytesOut":s.WSBytesOut.Load(),"wsBytesIn":s.WSBytesIn.Load()}
}
type macCountSock struct{inner privateRelaySocket;st *macStats}
func(s *macCountSock)Push(v any)error{b,_:=json.Marshal(v);s.st.FramesOut.Add(1);s.st.WSBytesOut.Add(int64(len(b)));return s.inner.Push(v)}
func(s *macCountSock)Read()([]byte,error){b,e:=s.inner.Read();if e==nil{s.st.FramesIn.Add(1);s.st.WSBytesIn.Add(int64(len(b)))};return b,e}
func(s *macCountSock)Close()error{return s.inner.Close()}
type macFaults struct{mu sync.Mutex;delay time.Duration;dropReply,block bool; committedAction string}
func(f *macFaults)get()(time.Duration,bool,bool){f.mu.Lock();defer f.mu.Unlock();return f.delay,f.dropReply,f.block}
type macExchange struct{inner *privateRealtimeExchange;st *macStats;faults *macFaults;log *macLog; client *minimalClient}
func(x *macExchange)Exchange(ctx context.Context,wire []byte)([]byte,error){
 x.st.Exchanges.Add(1);x.st.AppBytesOut.Add(int64(len(wire)))
 delay,drop,block:=x.faults.get()
 if block{x.st.Blocked.Add(1);x.log.ev("fault_block_exchange");return nil,errPrivateRelay}
 if delay>0{x.log.ev("fault_delay_exchange","delayMs",delay.Milliseconds());t:=time.NewTimer(delay);select{case <-ctx.Done():t.Stop();x.st.ExchangeFail.Add(1);return nil,errPrivateRelay;case <-t.C:}}
 t0:=time.Now();resp,e:=x.inner.Exchange(ctx,wire);ms:=time.Since(t0).Milliseconds()
 if e!=nil{x.st.ExchangeFail.Add(1);x.log.ev("relay_exchange","ok",false,"ms",ms,"noPeer",errors.Is(e,errRelayNoPeer));return nil,e}
 x.st.ExchangeOK.Add(1);x.st.AppBytesIn.Add(int64(len(resp)))
 // Only suppress a validated committed reply to the specific armed mutation.
 x.faults.mu.Lock()
 action:=x.faults.committedAction
 committed:=false
 if action!=""&&x.client!=nil&&macCommittedReply(x.client,wire,resp,action){
  committed=true;x.faults.committedAction=""
 }
 x.faults.mu.Unlock()
 if committed{x.st.Dropped.Add(1);x.log.ev("fault_drop_committed_reply","action",action,"ms",ms);return nil,errPrivateRelay}
 if drop{x.st.Dropped.Add(1);x.log.ev("fault_drop_reply","ms",ms);return nil,errPrivateRelay}
 x.log.ev("relay_exchange","ok",true,"ms",ms,"outBytes",len(wire),"inBytes",len(resp));return resp,nil
}
func(x *macExchange)Close()error{return x.inner.Close()}

// ---------- profile ----------
type macDualProfile struct{
 Version int `json:"version"`
 Serial string `json:"serial"`
 ADBPath string `json:"adbPath"`
 ADBPin string `json:"adbPin"`
 ADBPort int `json:"adbPort"`
 Endpoint string `json:"endpoint"`
 Publishable string `json:"publishable"`
 JWT string `json:"jwt"`
 Session string `json:"session"`
 Board string `json:"board"`
 Boot string `json:"boot"`
 Key string `json:"key"`
}
func(d macDualProfile)relay()privateRelayConfig{return privateRelayConfig{d.Endpoint,d.Publishable,d.JWT,d.Session}}
func(d macDualProfile)dual()dualProfile{return dualProfile{Version:1,ADBPort:d.ADBPort,ADBPath:d.ADBPath,ADBPin:d.ADBPin,Serial:d.Serial,Endpoint:d.Endpoint,Publishable:d.Publishable,JWT:d.JWT,Session:d.Session,Board:d.Board,Boot:d.Boot,Key:d.Key}}
func(d macDualProfile)valid(c Credential)bool{
 return d.Version==1&&adbSafeSerial(d.Serial)&&filepath.IsAbs(d.ADBPath)&&hexN(d.ADBPin,64)&&d.ADBPort>=1024&&d.Board==c.BoardID&&hexN(d.Boot,48)&&hexN(d.Key,64)&&d.Endpoint==pairTrialEndpoint&&d.relay().valid(time.Now())
}

type macEnv struct{
 profile,serial,adbPath,adbPin string
 port int
 owner *macADBOwner
 runner *adbSocketRunner
}
func macOpenEnv(ctx context.Context,profile,serial,adbPath,adbPin string)(*macEnv,error){
 if e:=macPrivateDir(profile);e!=nil{return nil,fmt.Errorf("profile: %w",e)}
 if !adbSafeSerial(serial){return nil,errors.New("approved serial required")}
 o,e:=newMacADBOwner(ctx,5037,adbPath,adbPin);if e!=nil{return nil,e}
 r,e:=newADBSocketRunner(5037,o.check);if e!=nil{return nil,e}
 return &macEnv{profile,serial,adbPath,adbPin,5037,o,r},nil
}
func macFlags(name string,args []string)(*flag.FlagSet,*string,*string,*string,*string){
 fs:=flag.NewFlagSet(name,flag.ExitOnError)
 p:=fs.String("profile","","owner-only profile directory (absolute)")
 s:=fs.String("serial","","approved device serial")
 a:=fs.String("adb",os.Getenv("HOME")+"/sdk/platform-tools/adb","approved adb executable (absolute, canonical)")
 pin:=fs.String("adb-sha256","","expected adb executable SHA-256")
 return fs,p,s,a,pin
}

// ---------- pair ----------
func macPair(args []string)error{
 fs,p,s,a,pin:=macFlags("pair",args)
 host:=fs.String("host","","logical P5 endpoint <wifi-ip>:28864 shown on phone")
 certPin:=fs.String("pin","","P5 certificate SHA-256 shown on phone")
 code:=fs.String("code","","8-digit pairing code")
 fs.Parse(args)
 ctx,cancel:=context.WithTimeout(context.Background(),200*time.Second);defer cancel()
 env,e:=macOpenEnv(ctx,*p,*s,*a,*pin);if e!=nil{return e}
 path:=filepath.Join(*p,"board.json");if _,e:=os.Lstat(path);e==nil{return errors.New("board.json exists; refusing to overwrite")}
 board,_:=ID()
 c:=Credential{Endpoint:*host,Pin:strings.ToLower(*certPin),BoardID:board}
 if !validCredential(c,false){return errors.New("invalid host/pin")}
 link,e:=newADBBoardLink(ctx,env.serial,env.runner.run,env.owner.check)
 if link!=nil{defer func(){cl,cc:=context.WithTimeout(context.Background(),3*time.Second);defer cc();if e:=link.Close(cl);e!=nil{fmt.Println("forward cleanup:",e)}else{fmt.Println("owned forward removed")}}()}
 if e!=nil{return e}
 cli,e:=newBoardLinkClient(c,link);if e!=nil{return e};defer cli.Close()
 q,e:=cli.RequestPair(ctx,*code);if e!=nil{return fmt.Errorf("pair request: %w",e)}
 fmt.Println("Requested. Approve on phone. Board ID ends with",board[42:])
 for ctx.Err()==nil{
  time.Sleep(2*time.Second)
  next,e:=cli.ClaimPair(ctx,q);if e!=nil{continue}
  if e=SaveCredential(path,next);e!=nil{return e}
  fmt.Println("Paired. class label:",next.ClassLabel);return nil
 }
 return errors.New("not approved in time")
}

// ---------- provision (live boot + fresh key; writes dual.json and p5-session.json) ----------
func macReadProbe(path string)(pairRelay,error){
 var r pairRelay
 fd,e:=syscall.Open(path,syscall.O_RDONLY|syscall.O_NOFOLLOW,0);if e!=nil{return r,e}
 f:=os.NewFile(uintptr(fd),path);defer f.Close()
 st,e:=f.Stat();if e!=nil{return r,e};sys,_:=st.Sys().(*syscall.Stat_t)
 if !st.Mode().IsRegular()||sys==nil||int(sys.Uid)!=os.Getuid()||st.Mode().Perm()&0o077!=0{return r,errors.New("probe.json must be owner-only")}
 raw,e:=io.ReadAll(io.LimitReader(f,65537));if e!=nil||len(raw)>65536{return r,errors.New("probe too large")};defer clear(raw)
 var v struct{Endpoint,Publishable,Session,BoardJwt,P5Jwt string}
 if json.Unmarshal(raw,&v)!=nil{return r,errors.New("invalid probe")}
 return pairRelay{v.Endpoint,v.Publishable,v.Session,v.BoardJwt,v.P5Jwt},nil
}
func macProvision(args []string)error{
 fs,p,s,a,pin:=macFlags("provision",args)
 probe:=fs.String("probe","","owner-only probe.json from prepare_auth.py")
 fs.Parse(args)
 ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second);defer cancel()
 env,e:=macOpenEnv(ctx,*p,*s,*a,*pin);if e!=nil{return e}
 c,e:=LoadCredential(filepath.Join(*p,"board.json"));if e!=nil||c.Token==""{return errors.New("paired board.json required")}
 rel,e:=macReadProbe(*probe);if e!=nil{return e}
 now:=time.Now()
 bc,ok1:=trialPairClaims(rel.BoardJWT,now);pc,ok2:=trialPairClaims(rel.P5JWT,now)
 if rel.Endpoint!=pairTrialEndpoint||!ok1||!ok2||bc.Sub==pc.Sub||bc.Session==pc.Session||!hexN(rel.Session,48){return errors.New("probe tokens must be distinct trial sessions with 2–20 min left")}
 for _,n:=range []string{"dual.json","p5-session.json"}{if _,e:=os.Lstat(filepath.Join(*p,n));e==nil{return errors.New(n+" exists; use a fresh profile copy")}}
 link,e:=newADBBoardLink(ctx,env.serial,env.runner.run,env.owner.check)
 if link!=nil{defer func(){cl,cc:=context.WithTimeout(context.Background(),3*time.Second);defer cc();_ = link.Close(cl)}()}
 if e!=nil{return e}
 cli,e:=newBoardLinkClient(c,link);if e!=nil{return e};defer cli.Close()
 st,e:=cli.readTransportState(ctx);if e!=nil{return fmt.Errorf("live P5 state: %w",e)}
 if st.Fence.Epoch!=0&&(st.Fence.Path!="usb"||st.Fence.Boot!=st.Boot){return errors.New("P5 fence not usb/same boot")}
 var k [32]byte;if _,e:=rand.Read(k[:]);e!=nil{return e}
 key:=hex.EncodeToString(k[:]);clear(k[:])
 p5:=p5PairCredentials{rel.Endpoint,rel.Publishable,rel.P5JWT,rel.Session,c.BoardID,c.Token,st.Boot,key}
 d:=macDualProfile{1,env.serial,env.adbPath,env.adbPin,env.port,rel.Endpoint,rel.Publishable,rel.BoardJWT,rel.Session,c.BoardID,st.Boot,p5.Key}
 if !d.valid(c){return errors.New("dual profile invalid")}
 raw,_:=json.Marshal(d);defer clear(raw)
 if e=saveProtected(filepath.Join(*p,"dual.json"),raw);e!=nil{return e}
 praw,_:=json.Marshal(p5);defer clear(praw)
 fd,e:=os.OpenFile(filepath.Join(*p,"p5-session.json"),os.O_CREATE|os.O_EXCL|os.O_WRONLY,0o600);if e!=nil{return e}
 if _,e=fd.Write(praw);e!=nil{fd.Close();return e};fd.Close()
 fmt.Printf("Provisioned for live boot …%s, fence epoch %d %s; board JWT exp in %ds, P5 JWT exp in %ds. p5-session.json written (owner-only).\n",st.Boot[42:],st.Fence.Epoch,st.Fence.Path,bc.Exp-now.Unix(),pc.Exp-now.Unix())
 return nil
}

// ---------- run ----------
type macRun struct{
 log *macLog
 st *macStats
 faults *macFaults
 a *automaticCoordinator
 c Credential
 d macDualProfile
 usbFences []transportFence
 lastRoom string
 lastMode string
 lastAvail,lossAt,cloudAt,firstReturnSeen time.Time
 statsAtCloud map[string]int64
}
func(r *macRun)cloud(ctx context.Context)(*minimalClient,error){
 if ctx.Err()!=nil||!r.d.valid(r.c){return nil,errDualProfile}
 key,e:=hex.DecodeString(r.d.Key);if e!=nil{return nil,errDualProfile};defer clear(key)
 x,e:=newPrivateRealtimeExchange(r.d.relay());if e!=nil{return nil,e}
 x.dial=func(ctx context.Context,c privateRelayConfig)(privateRelaySocket,error){
  s,e:=dialPrivateRealtime(ctx,c);if e!=nil{r.st.DialFail.Add(1);return nil,e};r.st.Sockets.Add(1);return &macCountSock{s,r.st},nil
 }
 exchange:=&macExchange{inner:x,st:r.st,faults:r.faults,log:r.log}
 client,e:=newMinimalClient(r.c,r.d.Boot,r.d.Session,key,exchange)
 if e!=nil{_ = x.Close();return nil,e}
 exchange.client=client
 return client,nil
}
func(r *macRun)observeWrap(o *approvedUSBObserver)usbObserver{
 last:=usbHealthKind(255)
 return func(ctx context.Context)usbHealth{
  t0:=time.Now();h:=o.observe(ctx);ms:=time.Since(t0).Milliseconds()
  if h.kind==usbAvailable{r.lastAvail=time.Now()}
  if h.kind!=last{
   kv:=[]any{"kind",[]string{"unverified","available","unavailable"}[h.kind],"ms",ms}
   if h.kind==usbAvailable{kv=append(kv,"fenceEpoch",h.state.Fence.Epoch,"fencePath",h.state.Fence.Path,"bootMatch",h.state.Boot==r.d.Boot)}
   if h.kind==usbUnavailable&&!r.lastAvail.IsZero(){r.lossAt=time.Now();kv=append(kv,"sinceLastAvailableMs",time.Since(r.lastAvail).Milliseconds())}
   r.log.ev("usb_observation",kv...);last=h.kind
  }
  return h
 }
}
func(r *macRun)publish(v coordinatorView){
 if v.Mode==r.lastMode{return}
 kv:=[]any{"from",r.lastMode,"to",v.Mode,"relay",r.st.snap()}
 now:=time.Now()
 switch v.Mode{
 case "supabase":
  r.cloudAt=now;if !r.lossAt.IsZero(){kv=append(kv,"sinceLossMs",now.Sub(r.lossAt).Milliseconds())};if !r.lastAvail.IsZero(){kv=append(kv,"sinceLastUsbOkMs",now.Sub(r.lastAvail).Milliseconds())}
  if v.Minimal!=nil{kv=append(kv,"phase",v.Minimal.State.Phase,"epoch",v.Minimal.State.Epoch,"unresolved",v.Minimal.Unresolved,"canCommand",v.Minimal.CanCommand,"next",v.Minimal.State.NextAction,"roomMatch",v.Minimal.State.Room!=""&&v.Minimal.State.Room==r.lastRoom)}
 case "usb":
  if r.lastMode=="returning"||r.lastMode=="supabase"||r.lastMode=="waiting-usb"{if !r.cloudAt.IsZero(){kv=append(kv,"sinceCloudMs",now.Sub(r.cloudAt).Milliseconds())}}
  if v.Full!=nil{kv=append(kv,"unresolved",v.Full.Unresolved,"receipt",v.Full.Receipt,"controlReady",v.Full.Current.ControlReady,"revision",v.Full.Current.Revision,"bootMatch",v.Full.Current.P5Boot==r.d.Boot)}
  r.a.m.mu.Lock();if u,ok:=r.a.m.net.(*fencedUSBTransport);ok{kv=append(kv,"fenceEpoch",u.fence.Epoch);r.usbFences=append(r.usbFences,u.fence)};r.a.m.mu.Unlock()
 case "returning":
  if v.Full!=nil{kv=append(kv,"unresolved",v.Full.Unresolved,"receipt",v.Full.Receipt)}
 }
 r.log.ev("mode",kv...);r.lastMode=v.Mode
}
func roomOf(s State)string{var v struct{RoomID string `json:"roomId"`};_ = json.Unmarshal(s.Current.Room,&v);return v.RoomID}
func summarize(s State)map[string]any{
 var room struct{RoomID string `json:"roomId"`;Phase string `json:"phase"`;State string `json:"state"`;Game string `json:"game"`}
 _ = json.Unmarshal(s.Current.Room,&room)
 return map[string]any{"revision":s.Current.Revision,"controlReady":s.Current.ControlReady,"unresolved":s.Unresolved,"receipt":s.Receipt,"room":short(room.RoomID),"roomPhase":room.Phase+room.State,"game":room.Game,"pending":len(s.Current.Pending),"rooms":len(s.Current.Rooms)}
}
func short(s string)string{if len(s)>6{return "…"+s[len(s)-6:]};return s}
func(r *macRun)command(ctx context.Context,line string)string{
 f:=strings.Fields(line);if len(f)==0{return "empty"}
 a:=r.a;a.mu.Lock();defer a.mu.Unlock()
 r.log.ev("cmd","line",line,"mode",a.mode)
 out:=func(v any,e error)string{m:=map[string]any{"mode":a.mode};if v!=nil{m["result"]=v};if e!=nil{m["error"]=e.Error()};b,_:=json.Marshal(m);r.log.ev("cmd_result","line",line,"out",string(b));return string(b)}
 usb:=func()(*fencedUSBTransport,bool){a.m.mu.Lock();defer a.m.mu.Unlock();u,ok:=a.m.net.(*fencedUSBTransport);return u,ok&&a.mode=="usb"}
 switch f[0]{
 case "status":
  return out(map[string]any{"relay":r.st.snap(),"usbFences":len(r.usbFences),"room":short(r.lastRoom),"intent":a.m.intent!=nil},nil)
 case "open":
  if len(f)!=4{return out(nil,errors.New("open <puzzle-bubble|air-hockey> <seats> <durationMs>"))}
  if _,ok:=usb();!ok{return out(nil,errors.New("USB mode required"))}
  seats,_:=strconv.Atoi(f[2]);dur,_:=strconv.Atoi(f[3])
  s,e:=a.m.OpenGameRoom(ctx,f[1],seats,dur);if id:=roomOf(s);id!=""{r.lastRoom=id};return out(summarize(s),e)
 case "action","action-drop-committed":
  if len(f)!=2{return out(nil,errors.New("action <setup|ready|start>"))}
  if _,ok:=usb();ok{
   if f[0]=="action-drop-committed"{return out(nil,errors.New("cloud mode required for committed reply loss"))}
   s,e:=a.m.RoomAction(ctx,f[1],r.lastRoom);return out(summarize(s),e)
  }
  if a.mode=="supabase"{
   if a.cachedMinimal==nil||!a.cachedMinimal.CanCommand||a.cachedMinimal.State.NextAction!=f[1]{return out(nil,errors.New("minimal action not offered"))}
   if f[0]=="action-drop-committed"{
    if f[1]!="setup"&&f[1]!="ready"&&f[1]!="start"{return out(nil,errMinimal)}
    r.faults.mu.Lock()
    if r.faults.dropReply||r.faults.block||r.faults.delay!=0{r.faults.mu.Unlock();return out(nil,errors.New("clear other faults first"))}
    r.faults.committedAction=f[1]
    r.faults.mu.Unlock()
    defer func(){r.faults.mu.Lock();r.faults.committedAction="";r.faults.mu.Unlock()}()
   }
   v,e:=a.m.minimalAction(ctx,f[1],a.cachedMinimal.State.Room);if e!=nil{a.cachedMinimal=nil}else{a.cachedMinimal=&v};return out(minimalSummary(v),e)
  }
  return out(nil,errAutoHold)
 case "refresh":
  if _,ok:=usb();ok{s,e:=a.m.Refresh(ctx);if id:=roomOf(s);id!=""{r.lastRoom=id};return out(summarize(s),e)}
  if a.mode=="supabase"{v,e:=a.m.readMinimal(ctx);if e!=nil{a.cachedMinimal=nil}else{a.cachedMinimal=&v};return out(minimalSummary(v),e)}
  return out(nil,errAutoHold)
 case "current-cached":
  if a.cachedMinimal==nil{return out(nil,errors.New("no cached minimal"))};return out(minimalSummary(*a.cachedMinimal),nil)
 case "invite":
  u,ok:=usb();if !ok{return out(nil,errors.New("USB mode required"))}
  c,e:=u.context(ctx);if e!=nil{return out(nil,e)}
  v,e:=u.client.Invitation(c,r.lastRoom,u.fence.Boot);if e!=nil{return out(nil,e)}
  // URL is written only to the owner-only profile, never to the log.
  if e:=macSaveInvite(filepath.Dir(r.log.f.Name()),r.lastRoom,v.URL);e!=nil{return out(nil,e)}
  return out(map[string]any{"saved":true,"rejoinOnly":v.RejoinOnly},nil)
 case "result-status":
  u,ok:=usb();if !ok{return out(nil,errors.New("USB mode required"))}
  if len(f)!=1{return out(nil,errors.New("result-status takes no arguments"))}
  c,e:=u.context(ctx);if e!=nil{return out(nil,e)}
  // Direct read only; do not call Manager.Refresh (may retire an intent).
  cur,e:=u.client.Current(c);if e!=nil{return out(nil,e)}
  state,e:=safeState(State{Current:cur},r.c);if e!=nil{return out(nil,e)}
  if state.P5Boot!=r.d.Boot||state.Room==nil||state.Room.RoomID!=r.lastRoom||state.Room.Phase!="results"||len(cur.Pending)!=0{return out(nil,errors.New("matching final room unavailable"))}
  var review resultReviewEnvelope
  if e=u.client.call(c,"result/review",map[string]string{"roomId":state.Room.RoomID},true,&review);e!=nil{return out(nil,e)}
  if !validateReviewEnvelope(review,state,cur.Room,r.c){return out(nil,errors.New("review scope unavailable"))}
  // P5 review evidence requires a completed room, stored result and game ACK.
  // Board review is a different receipt; never create one from this read.
  return out(map[string]any{"room":short(state.Room.RoomID),"result":short(state.Room.ResultID),"revision":state.Revision,"p5BootMatch":true,"p5StoredAndGameAcked":true,"boardReviewed":*review.Reviewed,"deletionAuthorized":*review.DeletionAuthorized,"rows":len(state.Room.Final.Students)},nil)
 case "recover":
  s,e:=a.m.Recover(ctx);return out(summarize(s),e)
 case "fault":
  if len(f)<2{return out(nil,errors.New("fault off|delay <dur>|drop on|block on"))}
  r.faults.mu.Lock()
  switch f[1]{
  case "off":r.faults.delay=0;r.faults.dropReply=false;r.faults.block=false;r.faults.committedAction=""
  case "delay":if len(f)==3{d,_:=time.ParseDuration(f[2]);r.faults.delay=d}
  case "drop":r.faults.dropReply=len(f)==3&&f[2]=="on"
  case "block":r.faults.block=len(f)==3&&f[2]=="on"
  }
  r.faults.mu.Unlock();d,dr,b:=r.faults.get();return out(map[string]any{"delayMs":d.Milliseconds(),"drop":dr,"block":b},nil)
 case "stale-usb":
  // Delayed old-path request: authenticated USB request carrying an old epoch.
  u,ok:=usb();if !ok||len(r.usbFences)<1{return out(nil,errors.New("USB mode and earlier fence required"))}
  var old transportFence;for _,x:=range r.usbFences{if x.Epoch<u.fence.Epoch{old=x}}
  if old.Epoch==0{return out(nil,errors.New("no older fence"))}
  c:=context.WithValue(context.WithValue(ctx,bootContextKey{},old.Boot),transportEpochContextKey{},old.Epoch)
  _,e1:=u.client.Current(c)
  id,_:=ID();cur,e:=u.Current(ctx)
  var e2 error=errors.New("skipped")
  if e==nil&&r.lastRoom!=""{_,e2=u.client.Command(c,"ready",Command{id,cur.ExpectedRevision,r.lastRoom})}
  res:=map[string]any{"oldEpoch":old.Epoch,"currentEpoch":u.fence.Epoch,"readRejected":e1!=nil,"readErr":errS(e1),"mutationRejected":e2!=nil,"mutationErr":errS(e2)}
  if e2==nil{r.log.ev("BUG_stale_mutation_accepted","command",short(id))}
  return out(res,nil)
 case "stale-cloud":
  // Delayed cloud activation with the pre-return expected epoch.
  if _,ok:=usb();!ok||len(r.usbFences)<2{return out(nil,errors.New("USB mode after a return required"))}
  old:=r.usbFences[len(r.usbFences)-2]
  c,e:=r.cloud(ctx);if e!=nil{return out(nil,e)};defer c.link.Close()
  id,_:=ID();cctx,cc:=context.WithTimeout(ctx,8*time.Second);defer cc()
  f,e:=c.activate(cctx,id,old.Epoch)
  if e==nil{r.log.ev("BUG_stale_cloud_activate_accepted","epoch",f.Epoch)}
  return out(map[string]any{"expectedEpoch":old.Epoch,"rejected":e!=nil,"err":errS(e)},nil)
 case "wrong-boot":
  // Another server/boot: random boot for USB header and a sealed client.
  bad,_:=ID();res:=map[string]any{}
  if u,ok:=usb();ok{c:=context.WithValue(context.WithValue(ctx,bootContextKey{},bad),transportEpochContextKey{},u.fence.Epoch);_,e:=u.client.Current(c);res["usbRejected"]=e!=nil;res["usbErr"]=errS(e)}
  if a.mode=="supabase"{
   key,_:=hex.DecodeString(r.d.Key);x,e:=newPrivateRealtimeExchange(r.d.relay())
   if e==nil{mc,e2:=newMinimalClient(r.c,bad,r.d.Session,key,&macExchange{inner:x,st:r.st,faults:r.faults,log:r.log});if e2==nil{cctx,cc:=context.WithTimeout(ctx,8*time.Second);_,e3:=mc.state(cctx,1);cc();res["cloudRejected"]=e3!=nil;res["cloudErr"]=errS(e3);if e3==nil{r.log.ev("BUG_wrong_boot_cloud_accepted")}};_ = x.Close()}
   clear(key)
  }
  return out(res,nil)
 }
 return out(nil,errors.New("unknown command"))
}
func errS(e error)string{if e==nil{return ""};return e.Error()}
func minimalSummary(v minimalView)map[string]any{return map[string]any{"phase":v.State.Phase,"epoch":v.State.Epoch,"revision":v.State.Revision,"room":short(v.State.Room),"pending":len(v.State.Pending),"next":v.State.NextAction,"unresolved":v.Unresolved,"receipt":v.Receipt,"canCommand":v.CanCommand}}

func macRunMain(args []string)error{
 fs,p,s,a,pin:=macFlags("run",args)
 logPath:=fs.String("log","","events JSONL path (default <profile>/events-<time>.jsonl)")
 fs.Parse(args)
 ctx,cancel:=context.WithTimeout(context.Background(),20*time.Second)
 env,e:=macOpenEnv(ctx,*p,*s,*a,*pin);if e!=nil{cancel();return e}
 c,e:=LoadCredential(filepath.Join(*p,"board.json"));if e!=nil||c.Token==""{cancel();return errors.New("paired board.json required")}
 raw,e:=loadProtected(filepath.Join(*p,"dual.json"));if e!=nil{cancel();return errors.New("dual.json required")}
 var d macDualProfile;if json.Unmarshal(raw,&d)!=nil||!d.valid(c)||d.Serial!=env.serial||d.ADBPath!=env.adbPath||d.ADBPin!=env.adbPin{clear(raw);cancel();return errors.New("dual.json invalid, expired or for another ADB/serial")};clear(raw)
 if *logPath==""{*logPath=filepath.Join(*p,"events-"+time.Now().Format("150405")+".jsonl")}
 lf,e:=os.OpenFile(*logPath,os.O_CREATE|os.O_EXCL|os.O_WRONLY,0o600);if e!=nil{cancel();return e}
 L:=&macLog{f:lf,start:time.Now()};defer lf.Close()
 r:=&macRun{log:L,st:&macStats{},faults:&macFaults{},c:c,d:d,lastMode:""}
 o:=&approvedUSBObserver{credential:c,serial:d.Serial,serverPort:env.port,run:env.runner.run,check:env.owner.check}
 closeObs:=func(){cl,cc:=context.WithTimeout(context.Background(),3*time.Second);defer cc();o.close(cl);L.ev("owned_forward_closed")}
 health:=o.observe(ctx)
 if health.kind!=usbAvailable||health.state.Boot!=d.Boot{closeObs();cancel();return fmt.Errorf("USB P5 not available or boot differs from provisioned (kind %d)",health.kind)}
 L.ev("start","adbPid",env.owner.pid,"fenceEpoch",health.state.Fence.Epoch,"fencePath",health.state.Fence.Path,"bootTail",d.Boot[42:],"boardJwtLeftS",macJWTLeft(d.JWT))
 journal,e:=NewJournal(filepath.Join(*p,"intent.dat"),c);if e!=nil{closeObs();cancel();return e}
 pending,e:=journal.Load();if e!=nil||pending!=nil&&pending.Boot!=d.Boot{closeObs();cancel();return errors.New("journal held for other boot")}
 transitions:=newTransitionJournal(filepath.Join(*p,"transition.dat"),c,d.dual())
 record,e:=transitions.Load();if e!=nil{closeObs();cancel();return e}
 var manager *Manager
 if record!=nil{
  cl,e:=r.cloud(ctx);if e!=nil{closeObs();cancel();return e}
  h,e:=restoreHandoff(cl,record,health.state);if e!=nil{_ = cl.link.Close();closeObs();cancel();return e}
  manager,e=newManager(h,journal);if e!=nil{closeObs();cancel();return e};manager.transitions=transitions
  if _,e=manager.returnFromMinimal(ctx,health.client);e!=nil{closeObs();cancel();return fmt.Errorf("restart reconcile: %w",e)}
  L.ev("restart_reconciled")
 }else{
  if health.state.Fence.Epoch!=0&&health.state.Fence.Path!="usb"{closeObs();cancel();return errors.New("existing cloud fence; HOLD")}
  id,_:=ID()
  usb,e:=health.client.activateUSB(ctx,d.Boot,id,health.state.Fence.Epoch);if e!=nil{closeObs();cancel();return fmt.Errorf("activate USB: %w",e)}
  manager,e=newManager(usb,journal);if e!=nil{closeObs();cancel();return e};manager.transitions=transitions
  L.ev("usb_activated","epoch",usb.fence.Epoch)
 }
 cancel()
 ac,e:=newAutomaticCoordinator(manager,r.observeWrap(o),r.cloud);if e!=nil{closeObs();return e};r.a=ac
 life,stop:=context.WithCancel(context.Background());done:=make(chan struct{})
 go func(){defer close(done);ac.Run(life,r.publish)}()
 sock:=filepath.Join(*p,"ctl.sock");_ = os.Remove(sock)
 ln,e:=net.Listen("unix",sock);if e!=nil{stop();<-done;closeObs();return e};_ = os.Chmod(sock,0o600)
 sig:=make(chan struct{})
 go func(){
  for{
   cn,e:=ln.Accept();if e!=nil{return}
   go func(cn net.Conn){defer cn.Close();sc:=bufio.NewScanner(cn);if !sc.Scan(){return};line:=strings.TrimSpace(sc.Text())
    if line=="quit"{fmt.Fprintln(cn,`{"quit":true}`);select{case <-sig:default:close(sig)};return}
    cctx,cc:=context.WithTimeout(context.Background(),45*time.Second);defer cc();fmt.Fprintln(cn,r.command(cctx,line))}(cn)
  }
 }()
 <-sig
 ln.Close();_ = os.Remove(sock)
 stop();<-done
 ac.mu.Lock();ac.m.mu.Lock();if h,ok:=ac.m.net.(*minimalHandoff);ok{_ = h.client.link.Close()};ac.m.mu.Unlock();ac.mu.Unlock()
 closeObs();L.ev("stopped","relay",r.st.snap(),"mode",ac.mode)
 return nil
}
func macCtl(args []string)error{
 fs:=flag.NewFlagSet("ctl",flag.ExitOnError);p:=fs.String("profile","","profile");fs.Parse(args)
 cn,e:=net.DialTimeout("unix",filepath.Join(*p,"ctl.sock"),2*time.Second);if e!=nil{return e};defer cn.Close()
 _ = cn.SetDeadline(time.Now().Add(60*time.Second))
 fmt.Fprintln(cn,strings.Join(fs.Args()," "));b,_:=io.ReadAll(cn);fmt.Print(string(b));return nil
}
func macJWTLeft(jwt string)int64{
 p:=strings.Split(jwt,".");if len(p)!=3{return -1};b,e:=base64.RawURLEncoding.DecodeString(p[1]);if e!=nil{return -1}
 var c struct{Exp int64 `json:"exp"`};if json.Unmarshal(b,&c)!=nil{return -1};return c.Exp-time.Now().Unix()
}
func macInfo(args []string)error{
 fs:=flag.NewFlagSet("info",flag.ExitOnError);p:=fs.String("profile","","profile");fs.Parse(args)
 raw,e:=loadProtected(filepath.Join(*p,"dual.json"));if e!=nil{return e};defer clear(raw)
 var d macDualProfile;if json.Unmarshal(raw,&d)!=nil{return errors.New("invalid")}
 fmt.Printf("boot …%s session …%s board JWT left %ds\n",d.Boot[42:],d.Session[42:],macJWTLeft(d.JWT));return nil
}

// RunMacStandin is the TEST-ONLY entry point used by cmd/mac-dual-standin.
func RunMacStandin(args []string)int{
 if len(args)<1{fmt.Fprintln(os.Stderr,"usage: mac-dual-standin pair|provision|run|ctl|info ...");return 2}
 var e error
 switch args[0]{
 case "pair":e=macPair(args[1:])
 case "provision":e=macProvision(args[1:])
 case "run":e=macRunMain(args[1:])
 case "ctl":e=macCtl(args[1:])
 case "info":e=macInfo(args[1:])
 default:e=errors.New("unknown subcommand")
 }
 if e!=nil{fmt.Fprintln(os.Stderr,"error:",e);return 1};return 0
}
