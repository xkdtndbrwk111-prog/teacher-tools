package nativeboard

import("context";"crypto/sha256";"crypto/tls";"encoding/hex";"encoding/json";"errors";"fmt";"net/http";"net/http/httptest";"strings";"sync";"testing";"time")

// Field defect 2026-12-19 (kit 625e2e0f, real phone): the phone rebooted with
// the cable in. The board lost USB, started the backup switch (transition
// persisted) but the relay could not finish while the phone was down. P5 came
// back with a NEW boot and its persisted fence unchanged. Each USB return was
// then refused (running board: terminal hold; restarted board: restore
// refused), so the phone's debugging window always expired.
type rebootP5 struct{
 mu sync.Mutex
 boot string
 fence transportFence
 rev uint64
 activations int
}
func(p *rebootP5)restart(){b,e:=ID();if e!=nil{panic(e)};p.mu.Lock();p.boot=b;p.rev=0;p.mu.Unlock()}
func rebootFixture(t *testing.T)(Credential,*rebootP5,*Client,func(session string)*minimalClient){
 t.Helper()
 ip:="192.168.72.3";cert:=privateBoardTLS(t,ip,false);sum:=sha256.Sum256(cert.Certificate[0])
 cred:=Credential{ip+":28864",hex.EncodeToString(sum[:]),strings.Repeat("a",48),strings.Repeat("b",64),"class-a","Synthetic"}
 p:=&rebootP5{boot:strings.Repeat("c",48)}
 p.fence=transportFence{1,"usb",p.boot,strings.Repeat("1",48)}
 srv:=httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  p.mu.Lock();defer p.mu.Unlock()
  if r.Header.Get("Authorization")!="Bearer "+cred.Token||r.Header.Get("X-Hoja-Board-ID")!=cred.BoardID{http.Error(w,"denied",403);return}
  write:=func(v any){_ = json.NewEncoder(w).Encode(v)}
  switch r.URL.Path{
  case "/board/v1/me":write(Identity{cred.BoardID,cred.ClassID,cred.ClassLabel})
  case "/board/v1/transport/state":write(transportState{Boot:p.boot,Fence:p.fence})
  case "/board/v1/transport/activate":
   // Same CAS as P5 activateBoardTransport: current boot, expected epoch.
   var q struct{Boot string `json:"p5Boot"`;RequestID string `json:"requestId"`;Expected uint64 `json:"expectedEpoch"`}
   if json.NewDecoder(r.Body).Decode(&q)!=nil||q.Boot!=p.boot||q.Expected!=p.fence.Epoch{http.Error(w,"transport transition denied",409);return}
   p.activations++;p.fence=transportFence{q.Expected+1,"usb",p.boot,q.RequestID};write(p.fence)
  case "/board/v1/current":
   p.rev++;write(map[string]any{"kind":"board-current-v1","p5Boot":p.boot,"revision":p.rev,"expectedRevision":p.rev,"controlReady":true,"admissionOpen":true,"room":nil,"rooms":[]any{},"pending":[]any{}})
  case "/board/v1/receipt":
   var q struct{CommandID string `json:"commandId"`};_ = json.NewDecoder(r.Body).Decode(&q)
   write(ReceiptState{P5Boot:p.boot,CommandID:q.CommandID,State:"missing"})
  default:http.Error(w,"unexpected",400)
  }
 }));srv.TLS=&tls.Config{Certificates:[]tls.Certificate{cert}};srv.StartTLS();t.Cleanup(srv.Close)
 usb,e:=newBoardLinkClient(cred,&testBoardLink{server:srv.Listener.Addr().String()});if e!=nil{t.Fatal(e)};t.Cleanup(usb.Close)
 cloud:=func(boot string)*minimalClient{
  // The phone is rebooting: the relay has no P5 to answer.
  c,e:=newMinimalClient(cred,boot,strings.Repeat("d",48),[]byte(strings.Repeat("k",32)),&fixtureExchange{fn:func([]byte)([]byte,error){return nil,errors.New("relay: phone unreachable")}})
  if e!=nil{t.Fatal(e)};return c
 }
 return cred,p,usb,cloud
}
// Board on USB, phone reboots: switch attempted while P5 is down, transition
// persisted, relay never answers. Then P5 restarts (new boot, same fence).
func rebootStranded(t *testing.T,p *rebootP5,usb *Client,cloud func(string)*minimalClient,j *memoryJournal)(*Manager,*memoryTransition,transportFence){
 t.Helper()
 p.mu.Lock();before:=p.fence;boot0:=p.boot;p.mu.Unlock()
 m,e:=newManager(&fencedUSBTransport{client:usb,fence:before},j);if e!=nil{t.Fatal(e)}
 durable:=&memoryTransition{};m.transitions=durable
 ctx,c:=context.WithTimeout(context.Background(),10*time.Second);defer c()
 if _,e=m.enterMinimal(ctx,cloud(boot0));e==nil{t.Fatal("harness: switch succeeded without relay")}
 if durable.record==nil{t.Fatal("harness: transition not persisted")}
 p.restart()
 return m,durable,before
}
func captureUSBStages(t *testing.T)*[]string{
 t.Helper()
 var mu sync.Mutex;seen:=&[]string{}
 usbStageMu.Lock();old:=usbStageSink;oldLast:=usbStageLast;usbStageLast=map[string]string{}
 usbStageSink=func(s string){mu.Lock();*seen=append(*seen,s);mu.Unlock()};usbStageMu.Unlock()
 t.Cleanup(func(){usbStageMu.Lock();usbStageSink=old;usbStageLast=oldLast;usbStageMu.Unlock()})
 return seen
}

func TestUSBReturnAfterPhoneRebootRunningBoard(t *testing.T){
 stages:=captureUSBStages(t)
 _,p,usb,cloud:=rebootFixture(t)
 j:=&memoryJournal{}
 m,durable,before:=rebootStranded(t,p,usb,cloud,j)
 a,e:=newAutomaticCoordinator(m,func(ctx context.Context)usbHealth{return authenticatedUSBHealth(ctx,usb)},func(context.Context)(*minimalClient,error){return nil,errAutoHold})
 if e!=nil{t.Fatal("coordinator on stranded handoff",e)}
 ctx,c:=context.WithTimeout(context.Background(),20*time.Second);defer c()
 var modes []string
 for i:=0;i<3&&a.mode!="usb"&&a.mode!="hold";i++{v,_:=a.step(ctx);modes=append(modes,v.Mode)}
 p.mu.Lock();f,boot,acts:=p.fence,p.boot,p.activations;p.mu.Unlock()
 _,isUSB:=m.net.(*fencedUSBTransport)
 s,re:=m.Refresh(ctx)
 ok:=a.mode=="usb"&&isUSB&&f.Path=="usb"&&f.Boot==boot&&f.Epoch==before.Epoch+1&&acts==1&&durable.record==nil&&re==nil&&s.Current.P5Boot==boot&&s.Current.ControlReady
 p2Result(t,"USB-REBOOT-RETURN-RUNNING",rebootPass(ok),fmt.Sprintf("phone reboot during backup switch, running board: modes=%v fence epoch %d->%d on new boot=%v activations=%d transition retired=%v controls=%v",modes,before.Epoch,f.Epoch,f.Boot==boot,acts,durable.record==nil,re==nil&&s.Current.ControlReady))
 if !ok{t.Fatal("USB not re-established after P5 restart",modes,f,acts,re)}
 found:=false;for _,s:=range *stages{if s=="return-p5-restarted"{found=true}}
 if !found{t.Fatal("stage line missing",*stages)}
}

func TestUSBReturnAfterPhoneRebootBoardRestart(t *testing.T){
 _,p,usb,cloud:=rebootFixture(t)
 // A command was unresolved when the phone rebooted; the new boot reports it
 // missing, which retires it (never resent).
 j:=&memoryJournal{i:&Intent{Boot:strings.Repeat("c",48),Action:"open",Open:&Open{CommandID:strings.Repeat("f",48),ExpectedRevision:7,Game:"puzzle-bubble",Mode:"individual",Scope:"private",Seats:2,DurationMS:30000}}}
 _,durable,before:=rebootStranded(t,p,usb,cloud,j)
 ctx,c:=context.WithTimeout(context.Background(),20*time.Second);defer c()
 // Board process restarted (graceful stop + Run): same as OpenDualBroker's
 // restore path with the persisted record and the observed new boot.
 record,e:=durable.Load();if e!=nil||record==nil{t.Fatal("missing transition",e)}
 state,e:=usb.readTransportState(ctx);if e!=nil{t.Fatal(e)}
 h,re:=restoreHandoff(cloud(record.Previous.Boot),record,state)
 var s State;var ee error=re
 if re==nil{
  m,e:=newManager(h,j);if e!=nil{t.Fatal(e)};m.transitions=durable
  s,ee=m.returnFromMinimal(ctx,usb)
 }
 p.mu.Lock();f,boot,acts:=p.fence,p.boot,p.activations;p.mu.Unlock()
 ok:=re==nil&&ee==nil&&f.Path=="usb"&&f.Boot==boot&&f.Epoch==before.Epoch+1&&acts==1&&durable.record==nil&&j.i==nil&&!s.Unresolved&&s.Current.ControlReady
 p2Result(t,"USB-REBOOT-RETURN-RESTART",rebootPass(ok),fmt.Sprintf("phone reboot, then board restart: restore err=%v return err=%v fence epoch %d->%d new boot=%v activations=%d journal retired=%v",re,ee,before.Epoch,f.Epoch,f.Boot==boot,acts,j.i==nil))
 if !ok{t.Fatal("restart did not return to USB",re,ee,f,acts)}
}

// Trust is unchanged: a new boot is adopted only while P5's persisted fence
// is still this handoff's own. Another activation or a wiped fence holds.
func TestUSBReturnAfterPhoneRebootForeignFenceHolds(t *testing.T){
 for _,tc:=range []struct{name string;mut func(p *rebootP5)}{
  {"other activation on new boot",func(p *rebootP5){p.fence=transportFence{p.fence.Epoch+1,"usb",p.boot,strings.Repeat("9",48)}}},
  {"wiped fence",func(p *rebootP5){p.fence=transportFence{}}},
  {"cloud fence from an unknown request",func(p *rebootP5){p.fence=transportFence{p.fence.Epoch+1,"supabase",p.fence.Boot,strings.Repeat("8",48)}}},
 }{
  t.Run(tc.name,func(t *testing.T){
   _,p,usb,cloud:=rebootFixture(t)
   m,durable,_:=rebootStranded(t,p,usb,cloud,&memoryJournal{})
   p.mu.Lock();tc.mut(p);acts:=p.activations;p.mu.Unlock()
   a,e:=newAutomaticCoordinator(m,func(ctx context.Context)usbHealth{return authenticatedUSBHealth(ctx,usb)},func(context.Context)(*minimalClient,error){return nil,errAutoHold})
   if e!=nil{t.Fatal(e)}
   ctx,c:=context.WithTimeout(context.Background(),10*time.Second);defer c()
   for i:=0;i<3&&a.mode!="hold";i++{_,_ = a.step(ctx)}
   record,_:=durable.Load();state,_:=usb.readTransportState(ctx)
   _,re:=restoreHandoff(cloud(record.Previous.Boot),record,state)
   p.mu.Lock();after:=p.activations;p.mu.Unlock()
   ok:=a.mode=="hold"&&re!=nil&&after==acts
   p2Result(t,"USB-REBOOT-FOREIGN-HOLD",rebootPass(ok),fmt.Sprintf("%s: running=%s restore refused=%v activations=%d",tc.name,a.mode,re!=nil,after-acts))
   if !ok{t.Fatal(tc.name,a.mode,re,after-acts)}
  })
 }
}

func TestUSBStageNamesFixed(t *testing.T){
 seen:=captureUSBStages(t)
 for _,s:=range []string{"usb-auth-ok","usb-auth-ok","mode-usb","usb-auth-ok","usb-no-device","Serial ABC","usb-forward-new-auth-ok","192.168.0.2","mode-checking"}{usbStage(s)}
 got:=strings.Join(*seen,",")
 want:="usb-auth-ok,mode-usb,usb-no-device,usb-forward-new-auth-ok,mode-checking"
 p2Result(t,"USB-STAGE-LOG-FIXED",rebootPass(got==want),"stage lines "+got)
 if got!=want{t.Fatal(got)}
}
func rebootPass(ok bool)string{if ok{return "PASS"};return "FAIL"}
