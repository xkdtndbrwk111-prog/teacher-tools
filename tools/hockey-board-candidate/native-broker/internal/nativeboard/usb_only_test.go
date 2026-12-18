package nativeboard

import(
 "bytes"
 "context"
 "encoding/json"
 "errors"
 "go/ast"
 "go/parser"
 "go/token"
 "net/http"
 "os"
 "path/filepath"
 "strings"
 "sync/atomic"
 "testing"
)

// Counts every application request a Client would send. The coordinator
// itself must never send one: it only consumes local observer results.
type countingRT struct{n atomic.Int32}
func(c *countingRT)RoundTrip(*http.Request)(*http.Response,error){c.n.Add(1);return nil,errors.New("no network in unit test")}
func usbOnlyFixture(t *testing.T)(Credential,string,transportFence,*countingRT,func()*Client){
 t.Helper()
 cred:=Credential{"192.168.1.2:28864",strings.Repeat("a",64),strings.Repeat("b",48),strings.Repeat("c",64),"field-class","Synthetic"}
 boot:=strings.Repeat("d",48);fence:=transportFence{3,"usb",boot,strings.Repeat("1",48)}
 rt:=&countingRT{}
 mk:=func()*Client{return &Client{credential:cred,http:&http.Client{Transport:rt},transport:&http.Transport{}}}
 return cred,boot,fence,rt,mk
}

func TestUSBOnlyLossBlocksAndOnlyExactFenceReturns(t *testing.T){
 ctx:=context.Background();cred,boot,fence,rt,mk:=usbOnlyFixture(t)
 first:=mk();j:=&memoryJournal{}
 m,e:=newManager(&fencedUSBTransport{client:first,fence:fence},j);if e!=nil{t.Fatal(e)}
 health:=usbHealth{kind:usbAvailable,client:first,state:transportState{Boot:boot,Fence:fence}}
 a,e:=newUSBOnlyCoordinator(m,func(context.Context)usbHealth{return health});if e!=nil{t.Fatal(e)}
 for i:=0;i<3;i++{if v,e:=a.step(ctx);e!=nil||v!="usb"{t.Fatal(v,e)}}
 // Ordinary cable/ADB loss: every read and write is held, nothing journaled.
 health=usbHealth{kind:usbUnavailable}
 if v,e:=a.step(ctx);e!=nil||v!="checking"{t.Fatal("first loss must block without confirming",v,e)}
 for i:=0;i<3;i++{if v,e:=a.step(ctx);e!=nil||v!="offline"{t.Fatal(v,e)}}
 if _,e=m.Refresh(ctx);!errors.Is(e,errAutoHold){t.Fatal("offline read allowed",e)}
 if _,e=m.OpenGameRoom(ctx,"puzzle-bubble",2,30000);e==nil{t.Fatal("offline open allowed")}
 if _,e=m.RoomAction(ctx,"start",strings.Repeat("f",48));e==nil{t.Fatal("offline start allowed")}
 if j.i!=nil{t.Fatal("offline command journaled")}
 // Return on the identical fence with a freshly created owned forward.
 second:=mk();health=usbHealth{kind:usbAvailable,client:second,state:transportState{Boot:boot,Fence:fence}}
 if v,e:=a.step(ctx);e!=nil||v!="usb"{t.Fatal(v,e)}
 m.mu.Lock();u,ok:=m.net.(*fencedUSBTransport);m.mu.Unlock()
 if !ok||u.client!=second||u.fence!=fence{t.Fatal("fresh verified client not adopted")}
 // Another instance activated a newer epoch: this instance is fenced out.
 newer:=fence;newer.Epoch++;newer.RequestID=strings.Repeat("2",48)
 health=usbHealth{kind:usbAvailable,client:mk(),state:transportState{Boot:boot,Fence:newer}}
 if v,e:=a.step(ctx);e==nil||v!="hold"{t.Fatal(v,e)}
 // Hold is terminal even if the old fence reappears.
 health=usbHealth{kind:usbAvailable,client:mk(),state:transportState{Boot:boot,Fence:fence}}
 if v,e:=a.step(ctx);e==nil||v!="hold"{t.Fatal(v,e)}
 if _,e=m.Refresh(ctx);!errors.Is(e,errAutoHold){t.Fatal("hold read allowed")}
 if rt.n.Load()!=0{t.Fatal("coordinator sent application traffic",rt.n.Load())}
 _ = cred
}

func TestUSBOnlyBootIdentityAndTrustFailuresHold(t *testing.T){
 ctx:=context.Background()
 cases:=map[string]func(Credential,string,transportFence,func()*Client)usbHealth{
  "boot":func(c Credential,b string,f transportFence,mk func()*Client)usbHealth{nb:=strings.Repeat("e",48);f2:=f;f2.Boot=nb;return usbHealth{kind:usbAvailable,client:mk(),state:transportState{Boot:nb,Fence:f2}}},
  "token":func(c Credential,b string,f transportFence,mk func()*Client)usbHealth{x:=mk();x.credential.Token=strings.Repeat("9",64);return usbHealth{kind:usbAvailable,client:x,state:transportState{Boot:b,Fence:f}}},
  "board":func(c Credential,b string,f transportFence,mk func()*Client)usbHealth{x:=mk();x.credential.BoardID=strings.Repeat("8",48);return usbHealth{kind:usbAvailable,client:x,state:transportState{Boot:b,Fence:f}}},
  "class":func(c Credential,b string,f transportFence,mk func()*Client)usbHealth{x:=mk();x.credential.ClassID="other-class";return usbHealth{kind:usbAvailable,client:x,state:transportState{Boot:b,Fence:f}}},
  "pin":func(c Credential,b string,f transportFence,mk func()*Client)usbHealth{x:=mk();x.credential.Pin=strings.Repeat("7",64);return usbHealth{kind:usbAvailable,client:x,state:transportState{Boot:b,Fence:f}}},
  "unverified":func(Credential,string,transportFence,func()*Client)usbHealth{return usbHealth{kind:usbUnverified}},
  "nil-client":func(c Credential,b string,f transportFence,mk func()*Client)usbHealth{return usbHealth{kind:usbAvailable,state:transportState{Boot:b,Fence:f}}},
 }
 for name,bad:=range cases{
  cred,boot,fence,rt,mk:=usbOnlyFixture(t)
  m,e:=newManager(&fencedUSBTransport{client:mk(),fence:fence},&memoryJournal{});if e!=nil{t.Fatal(e)}
  h:=bad(cred,boot,fence,mk)
  a,e:=newUSBOnlyCoordinator(m,func(context.Context)usbHealth{return h});if e!=nil{t.Fatal(e)}
  if v,e:=a.step(ctx);e==nil||v!="hold"{t.Fatal(name,v,e)}
  if _,e=m.Refresh(ctx);!errors.Is(e,errAutoHold){t.Fatal(name,"controls after trust failure")}
  if rt.n.Load()!=0{t.Fatal(name,"traffic")}
 }
}

// An unresolved command survives loss/return without any automatic send;
// new commands stay blocked until a teacher-explicit reconciliation.
func TestUSBOnlyNoAutomaticResend(t *testing.T){
 ctx:=context.Background();_,boot,fence,rt,mk:=usbOnlyFixture(t)
 pending:=&Intent{Boot:boot,Action:"start",Command:&Command{strings.Repeat("4",48),7,strings.Repeat("f",48)}}
 j:=&memoryJournal{i:pending}
 m,e:=newManager(&fencedUSBTransport{client:mk(),fence:fence},j);if e!=nil{t.Fatal(e)}
 health:=usbHealth{kind:usbAvailable,client:mk(),state:transportState{Boot:boot,Fence:fence}}
 a,e:=newUSBOnlyCoordinator(m,func(context.Context)usbHealth{return health});if e!=nil{t.Fatal(e)}
 for i:=0;i<4;i++{
  if i%2==1{health=usbHealth{kind:usbUnavailable}}else{health=usbHealth{kind:usbAvailable,client:mk(),state:transportState{Boot:boot,Fence:fence}}}
  if _,e=a.step(ctx);e!=nil{t.Fatal(e)}
 }
 if rt.n.Load()!=0{t.Fatal("automatic resend or poll",rt.n.Load())}
 if _,e=m.OpenGameRoom(ctx,"air-hockey",2,90000);e==nil||!strings.Contains(e.Error(),"unresolved"){t.Fatal("new command while unresolved",e)}
 if rt.n.Load()!=0||j.i==nil||j.i.id()!=pending.id(){t.Fatal("pending intent changed or sent")}
}

func TestUSBOnlyPipeSurface(t *testing.T){
 ctx:=context.Background();cred,boot,fence,rt,mk:=usbOnlyFixture(t)
 m,e:=newManager(&fencedUSBTransport{client:mk(),fence:fence},&memoryJournal{});if e!=nil{t.Fatal(e)}
 health:=usbHealth{kind:usbAvailable,client:mk(),state:transportState{Boot:boot,Fence:fence}}
 a,e:=newUSBOnlyCoordinator(m,func(context.Context)usbHealth{return health});if e!=nil{t.Fatal(e)}
 b:=&Broker{credential:cred,manager:m,usbOnly:a}
 if b.dual!=nil{t.Fatal("dual coordinator present")}
 for _,op:=range []string{"pair-request","pair-claim","minimal-refresh","minimal-action"}{
  if _,e=b.run(ctx,pipeRequest{1,op,json.RawMessage(`{}`)});!errors.Is(e,errAutoHold){t.Fatal(op,"allowed",e)}
 }
 health=usbHealth{kind:usbUnavailable};if _,e=a.step(ctx);e!=nil{t.Fatal(e)};if _,e=a.step(ctx);e!=nil{t.Fatal(e)}
 v,e:=b.run(ctx,pipeRequest{2,"transport-status",json.RawMessage(`{}`)})
 if e!=nil||v.(map[string]string)["mode"]!="offline"{t.Fatal(v,e)}
 for _,op:=range []string{"current","identity","retry","recover"}{
  if _,e=b.run(ctx,pipeRequest{3,op,json.RawMessage(`{}`)});!errors.Is(e,errAutoHold){t.Fatal(op,"offline allowed",e)}
 }
 // Host closing stdin ends the pipe cleanly; nothing is resent on EOF.
 var out bytes.Buffer
 if e=b.Serve(strings.NewReader(`{"id":1,"op":"open","args":{"game":"air-hockey","seats":2,"durationMs":90000}}`+"\n"),&out);e!=nil{t.Fatal(e)}
 if !strings.Contains(out.String(),`"ok":false`)||!strings.Contains(out.String(),"operation-unavailable"){t.Fatal(out.String())}
 if rt.n.Load()!=0{t.Fatal("traffic while offline")}
}

func TestUSBOnlyPairInputStrict(t *testing.T){
 adb:=filepath.Join(os.TempDir(),"adb.exe")
 base:=func()map[string]any{return map[string]any{"endpoint":"192.168.0.20:28864","pin":strings.Repeat("a",64),"boardId":strings.Repeat("b",48),"classId":"field-class","code":"01234567","adb":map[string]any{"adbPid":4242,"adbPort":5037,"adbPath":adb,"adbPin":strings.Repeat("c",64),"serial":"R3CYA04D3LK"}}}
 enc:=func(v map[string]any)*bytes.Reader{b,_:=json.Marshal(v);return bytes.NewReader(b)}
 if q,e:=parseUSBOnlyPair(enc(base()));e!=nil||q.ADB.Serial!="R3CYA04D3LK"||q.Code!="01234567"{t.Fatal(q,e)}
 bad:=[]func(map[string]any){
  func(v map[string]any){v["token"]=strings.Repeat("d",64)},
  func(v map[string]any){delete(v,"adb")},
  func(v map[string]any){v["code"]="1234567"},
  func(v map[string]any){v["code"]="1234567a"},
  func(v map[string]any){v["endpoint"]="192.168.0.20:28866"},
  func(v map[string]any){v["endpoint"]="8.8.8.8:28864"},
  func(v map[string]any){v["endpoint"]="127.0.0.1:28864"},
  func(v map[string]any){v["pin"]=strings.Repeat("A",64)},
  func(v map[string]any){v["boardId"]=strings.Repeat("b",47)},
  func(v map[string]any){v["classId"]="field class"},
  func(v map[string]any){v["adb"].(map[string]any)["adbPath"]="adb.exe"},
  func(v map[string]any){v["adb"].(map[string]any)["adbPath"]=filepath.Join(os.TempDir(),"other.exe")},
  func(v map[string]any){v["adb"].(map[string]any)["serial"]="emulator-5554"},
  func(v map[string]any){v["adb"].(map[string]any)["adbPort"]=80},
  func(v map[string]any){v["adb"].(map[string]any)["extra"]=1},
 }
 for i,f:=range bad{v:=base();f(v);if _,e:=parseUSBOnlyPair(enc(v));e==nil{t.Fatal("accepted bad input",i)}}
 if _,e:=parseUSBOnlyPair(strings.NewReader(strings.Repeat(" ",5000))); e==nil{t.Fatal("oversize accepted")}
}

func TestUSBOnlyProfileBindsCredential(t *testing.T){
 cred,_,_,_,_:=usbOnlyFixture(t)
 p:=usbOnlyProfile{2,5037,filepath.Join(os.TempDir(),"adb.exe"),strings.Repeat("c",64),"R3CYA04D3LK",cred.BoardID,cred.ClassID}
 if !p.valid(cred){t.Fatal("valid profile rejected")}
 x:=p;x.Board=strings.Repeat("e",48);if x.valid(cred){t.Fatal("other board accepted")}
 x=p;x.Class="other";if x.valid(cred){t.Fatal("other class accepted")}
 c:=cred;c.Token="";if p.valid(c){t.Fatal("unpaired credential accepted")}
}

// Cloud traffic zero by construction: no cloud/relay identifier is reachable
// from the USB-only sources, whatever the comments say.
func TestUSBOnlyHasNoCloudConnector(t *testing.T){
 forbidden:=map[string]bool{"minimalClient":true,"newMinimalClient":true,"privateRelayConfig":true,"newPrivateRealtimeExchange":true,"makeCloud":true,"dualProfile":true,"loadDualProfile":true,"automaticCoordinator":true,"newAutomaticCoordinator":true,"enterMinimal":true,"returnFromMinimal":true,"minimalHandoff":true,"cloudFactory":true,"restoreHandoff":true,"newTransitionJournal":true,"OpenDualBroker":true}
 for _,name:=range []string{"usb_only.go","usb_only_windows.go","usb_only_other.go"}{
  f,e:=parser.ParseFile(token.NewFileSet(),name,nil,parser.SkipObjectResolution);if e!=nil{t.Fatal(e)}
  ast.Inspect(f,func(n ast.Node)bool{if id,ok:=n.(*ast.Ident);ok&&forbidden[id.Name]{t.Fatal(name,"references",id.Name)};return true})
 }
}

// F3 (P2): a new boot whose server fence is still exactly ours is a verified
// P5 restart candidate (formerly "boot-only" hold). Until a fresh epoch is
// confirmed by CAS, every operation stays blocked and nothing is journaled.
func TestUSBOnlyBootRestartCandidateStaysBlocked(t *testing.T){
 ctx:=context.Background();_,_,fence,_,mk:=usbOnlyFixture(t)
 j:=&memoryJournal{}
 m,e:=newManager(&fencedUSBTransport{client:mk(),fence:fence},j);if e!=nil{t.Fatal(e)}
 h:=usbHealth{kind:usbAvailable,client:mk(),state:transportState{Boot:strings.Repeat("e",48),Fence:fence}}
 a,e:=newUSBOnlyCoordinator(m,func(context.Context)usbHealth{return h});if e!=nil{t.Fatal(e)}
 if v,_:=a.step(ctx);v=="usb"{t.Fatal("unconfirmed restart adopted")}
 if _,e=m.Refresh(ctx);!errors.Is(e,errAutoHold){t.Fatal("controls during restart recovery",e)}
 if j.i!=nil||a.fence!=fence{t.Fatal("journal or fence changed")}
}
