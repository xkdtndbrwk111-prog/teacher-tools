package nativeboard

// Integration regression (2026-12-19, teacher-integration branch): the board
// broker against the in-tree P5 process (P5_REF = this commit). Reuses the
// P3 E2E harness (synthetic game host, real P5 binary, injected USB stream
// to 127.0.0.1:28866) and the UX code-only pairing path. No phone, ADB
// daemon, Windows host process or Supabase. Every check is a HOJA_RESULT.

import(
 "bytes"
 "context"
 "encoding/json"
 "errors"
 "io"
 "net"
 "net/http"
 "os"
 "strconv"
 "strings"
 "sync"
 "testing"
 "time"
)

// ---- shared helpers ----------------------------------------------------------

func integBins(t *testing.T)(string,string){
 t.Helper();bin,hockey,_:=e2eBins(t);return bin,hockey
}
// Code-only teacher pairing (dialog path) with the phone approving after the
// request appears. Returns the credential and the commit record.
func integPair(t *testing.T,ctx context.Context,p *usbOnlyP5,link *testBoardLink,boardID,classID,label,code string)(Credential,*nativePairCommit,string,error){
 t.Helper()
 now:=time.Now()
 raw,_:=json.Marshal(nativePairFixture(t,now))
 q,e:=parseDualNativePair(bytes.NewReader(raw),now);if e!=nil{t.Fatal("harness: pair input",e)}
 q.Endpoint,q.Pin,q.BoardID,q.ClassID,q.ClassLabel,q.Code="","",boardID,classID,label,code
 var mu sync.Mutex;var approveErr error
 approve:=func(req string){go func(){
  time.Sleep(1500*time.Millisecond)
  e:=p.local(ctx,"/v1/board/pair/approve",map[string]string{"requestId":req,"boardId":boardID,"classId":classID},nil)
  mu.Lock();approveErr=e;mu.Unlock()
 }()}
 observe:=func(ctx context.Context,c Credential)usbHealth{
  cl,e:=newBoardLinkClient(c,link);if e!=nil{return usbHealth{kind:usbUnverified}}
  s,e:=cl.readTransportState(ctx);if e!=nil{cl.Close();return usbHealth{kind:usbUnverified}}
  return usbHealth{kind:usbAvailable,client:cl,state:s}
 }
 mc:=&nativePairCommit{};var out bytes.Buffer
 short,cancel:=context.WithTimeout(ctx,40*time.Second);defer cancel()
 cred,e:=pairDualNative(short,q,link,observe,mc.commit,&out,approve,time.Now)
 mu.Lock();ae:=approveErr;mu.Unlock()
 if e==nil&&ae!=nil{e=ae}
 return cred,mc,out.String(),e
}
func integOpenCode(t *testing.T,ctx context.Context,p *usbOnlyP5,classID,label string,replace bool)(int,string,string){
 t.Helper()
 code,raw,e:=e2eAdmin(ctx,p,"POST","/v1/board/pair/open",map[string]any{"classId":classID,"classLabel":label,"replace":replace})
 if e!=nil{t.Fatal("harness: pair open",e)}
 var v struct{Code string `json:"code"`};_ = json.Unmarshal(raw,&v)
 return code,strings.TrimSpace(string(raw)),v.Code
}
// Same observer as the shipped USB-only coordinator, plus an unplug switch.
func integObserve(link *testBoardLink,c Credential)usbObserver{
 return func(ctx context.Context)usbHealth{
  if link.offline.Load(){return usbHealth{kind:usbUnavailable}}
  cl,e:=newBoardLinkClient(c,link);if e!=nil{return usbHealth{kind:usbUnverified}}
  s,e:=cl.readTransportState(ctx);if e!=nil{cl.Close();return usbHealth{kind:usbUnverified}}
  return usbHealth{kind:usbAvailable,client:cl,state:s}
 }
}
// Board GET with the board credential on the fenced USB API (raw status/body).
func integGet(ctx context.Context,c *Client,path string)(int,[]byte,error){
 q,e:=http.NewRequestWithContext(ctx,"GET","https://"+c.credential.Endpoint+"/board/v1/"+path,nil);if e!=nil{return 0,nil,e}
 if boot,ok:=ctx.Value(bootContextKey{}).(string);ok{q.Header.Set("X-Hoja-P5-Boot",boot)}
 if ep,ok:=ctx.Value(transportEpochContextKey{}).(uint64);ok{q.Header.Set("X-Hoja-Transport-Epoch",strconv.FormatUint(ep,10))}
 q.Header.Set("Authorization","Bearer "+c.credential.Token);q.Header.Set("X-Hoja-Board-ID",c.credential.BoardID)
 r,e:=c.http.Do(q);if e!=nil{return 0,nil,e}
 defer r.Body.Close()
 b,_:=io.ReadAll(io.LimitReader(r.Body,1<<16))
 return r.StatusCode,b,nil
}
func integConfirm(t *testing.T,ctx context.Context,b *Broker,room,rid string)bool{
 t.Helper()
 s,e:=e2eState(ctx,b,"current","{}");if e!=nil{return false}
 r,e:=e2eServe(b,"confirm-result-review",e2eConfirmArgs(room,rid,s.P5Boot))
 if e!=nil||!r.OK{return false}
 s,e=e2eState(ctx,b,"current","{}")
 return e==nil&&s.Room!=nil&&s.Room.RoomID==room&&s.Room.ResultReviewed
}

// Fake local ADB daemon: answers the fixed identity reads and the one grant,
// records every service string it receives (the exact wire requests).
type integADB struct{mu sync.Mutex;services []string;serial,transport string;pmOutput string}
func(f *integADB)serve(t *testing.T)int{
 t.Helper()
 ln,e:=net.Listen("tcp4","127.0.0.1:0");if e!=nil{t.Fatal(e)}
 t.Cleanup(func(){_ = ln.Close()})
 read:=func(c net.Conn)(string,error){
  var p [4]byte;if _,e:=io.ReadFull(c,p[:]);e!=nil{return "",e}
  n,e:=strconv.ParseUint(string(p[:]),16,16);if e!=nil{return "",e}
  b:=make([]byte,int(n));if _,e=io.ReadFull(c,b);e!=nil{return "",e};return string(b),nil
 }
 reply:=func(c net.Conn,s string){_,_ = io.WriteString(c,"OKAY");_,_ = io.WriteString(c,strconv.FormatInt(int64(len(s))|0x10000,16)[1:]+s)}
 go func(){for{
  c,e:=ln.Accept();if e!=nil{return}
  go func(c net.Conn){
   defer c.Close();_ = c.SetDeadline(time.Now().Add(5*time.Second))
   for{
    s,e:=read(c);if e!=nil{return}
    f.mu.Lock();f.services=append(f.services,s);f.mu.Unlock()
    switch{
    case s=="host-usb:get-serialno":reply(c,f.serial);return
    case s=="host:devices-l":reply(c,f.serial+" device usb:1-1 product:p model:m device:d transport_id:"+f.transport+"\n");return
    case s=="host:transport-id:"+f.transport:_,_ = io.WriteString(c,"OKAY") // next request on this connection
    case strings.HasPrefix(s,"shell:"):_,_ = io.WriteString(c,"OKAY");_,_ = io.WriteString(c,f.pmOutput);return
    default:_,_ = io.WriteString(c,"FAIL");return
    }
   }
  }(c)
 }}()
 return ln.Addr().(*net.TCPAddr).Port
}
func(f *integADB)log()[]string{f.mu.Lock();defer f.mu.Unlock();return append([]string(nil),f.services...)}

// ---- 1. first registration, then the one fixed grant -------------------------

func TestIntegFirstRegistrationThenFixedGrantP5Process(t *testing.T){
 bin,_:=integBins(t)
 p:=startUSBOnlyP5(t,bin);defer p.stop()
 ctx,cancel:=context.WithTimeout(context.Background(),120*time.Second);defer cancel()
 link:=&testBoardLink{server:"127.0.0.1:28866"}
 board,class,label:=strings.Repeat("a",48),"integ-class","Synthetic"
 adb:=&integADB{serial:"R3CYA04D3LK",transport:"7"};port:=adb.serve(t)
 runner,e:=newADBSocketRunner(port,func(context.Context,int)error{return nil});if e!=nil{t.Fatal(e)}

 // Before registration nothing is sent to the device.
 _,_,code:=integOpenCode(t,ctx,p,class,label,false)
 cred,mc,out,e:=integPair(t,ctx,p,link,board,class,label,code)
 lines:=strings.Split(strings.TrimSpace(out),"\n")
 ok:=e==nil&&mc.n==1&&cred.ClassID==class&&cred.Endpoint==p.logical&&cred.Pin==p.pin&&len(lines)==2&&strings.HasPrefix(lines[0],"DUAL_NATIVE_PAIR_REQUESTED boardId="+board)&&lines[1]=="DUAL_NATIVE_PAIR_COMMITTED classId="+class&&len(adb.log())==0
 for _,s:=range []string{cred.Token,cred.Pin,code}{if s!=""&&strings.Contains(out,s){ok=false}}
 e2eResult(t,"INTEG-FIRST-REGISTRATION",ok,"code->request->phone approve->claim->save: err=%v commits=%d output-lines=%d device-requests-before-grant=%d",e,mc.n,len(lines),len(adb.log()))
 if !ok{t.FailNow()}
 // Credential works on the board API right after the save (board can start).
 b,_,_:=e2eBroker(t,ctx,link,cred)
 s,se:=e2eState(ctx,b,"current","{}")
 e2eResult(t,"INTEG-FIRST-REGISTRATION-USABLE",se==nil&&s.Kind=="native-board-state-v1"&&hexN(s.P5Boot,48),"saved credential opens the USB board API: err=%v kind=%s",se,s.Kind)

 // Exactly one fixed grant on the verified serial's transport.
 granted:=grantAutoUSBSetting(ctx,runner.run,"R3CYA04D3LK")
 want:=[]string{"host-usb:get-serialno","host:devices-l","host:transport-id:7","shell:pm grant kr.hoja.classroom.usbrelayreviewlab android.permission.WRITE_SECURE_SETTINGS"}
 got:=adb.log();same:=len(got)==len(want)
 if same{for i:=range want{if got[i]!=want[i]{same=false}}}
 shell:=0;for _,s:=range got{if strings.HasPrefix(s,"shell:"){shell++}}
 e2eResult(t,"INTEG-FIXED-GRANT-ONCE",granted&&same&&shell==1,"granted=%v wire=%q",granted,got)
 // Other device, pm error: no second shell request beyond the fixed one, reported failed.
 other:=&integADB{serial:"OTHERSERIAL1",transport:"8"};op:=other.serve(t)
 r2,_:=newADBSocketRunner(op,func(context.Context,int)error{return nil})
 g2:=grantAutoUSBSetting(ctx,r2.run,"R3CYA04D3LK")
 pmErr:=&integADB{serial:"R3CYA04D3LK",transport:"9",pmOutput:"Error: java.lang.SecurityException"};pp:=pmErr.serve(t)
 r3,_:=newADBSocketRunner(pp,func(context.Context,int)error{return nil})
 g3:=grantAutoUSBSetting(ctx,r3.run,"R3CYA04D3LK")
 noShell:=true;for _,s:=range other.log(){if strings.HasPrefix(s,"shell:"){noShell=false}}
 e2eResult(t,"INTEG-FIXED-GRANT-REFUSALS",!g2&&noShell&&!g3,"other-device granted=%v shell-sent=%v; pm-error granted=%v",g2,!noShell,g3)
 // Registration is independent of the grant outcome: credential still valid.
 h:=e2eObserve(link,cred)(ctx);if h.client!=nil{defer h.client.Close()}
 e2eResult(t,"INTEG-GRANT-KEEPS-REGISTRATION",h.kind==usbAvailable,"credential after failed grant available=%v",h.kind==usbAvailable)
}

// ---- 2. board replace end-to-end ---------------------------------------------

func TestIntegBoardReplaceP5Process(t *testing.T){
 bin,_:=integBins(t)
 f:=loadE2EFixture(t);linked:=f.frame(t,"BUBBLE-OPEN-LINKED")
 h:=newE2EHost(t,"puzzle-bubble")
 p:=startE2EP5(t,bin,h);defer p.stop()
 ctx,cancel:=context.WithTimeout(context.Background(),240*time.Second);defer cancel()
 e2eDiscover(t,ctx,p,h)
 link:=&testBoardLink{server:"127.0.0.1:28866"}
 class,label:=f.Identity.ClassID,f.Identity.ClassLabel
 oldCred:=e2ePair(t,ctx,p,link,f.Identity)
 b,_,_:=e2eBroker(t,ctx,link,oldCred)
 room,rid,_,_:=e2ePlay(t,ctx,p,h,b,func()(SafeState,error){return e2eServeState(b,linked.Op,linked.Args)})

 // Unsettled match (result not reviewed): replace refused with the exact A11-P02 body; old board kept.
 st,body,_:=integOpenCode(t,ctx,p,class,label,true)
 s,e:=e2eState(ctx,b,"current","{}")
 e2eResult(t,"INTEG-REPLACE-UNSETTLED-REFUSED",st==409&&body==`{"error":"existing board history or unsettled room"}`&&e==nil&&s.Room!=nil&&s.Room.RoomID==room,
  "replace with unreviewed result: HTTP %d %s; old board still reads its room=%v err=%v",st,body,s.Room!=nil&&s.Room.RoomID==room,e)
 // Without replace a second board is refused at approve (A11-P01), old board kept.
 _,_,plainCode:=integOpenCode(t,ctx,p,class,label,false)
 newBoard:=strings.Repeat("d",48)
 if newBoard==oldCred.BoardID{newBoard=strings.Repeat("e",48)}
 _,mcNo,_,eNo:=integPair(t,ctx,p,link,newBoard,class,label,plainCode)
 e2eResult(t,"INTEG-REPLACE-REQUIRED",eNo!=nil&&mcNo.n==0,"second board without replace refused=%v commits=%d",eNo!=nil,mcNo.n)

 // Settle (teacher review), then replace: old board revoked, new board pairs.
 settled:=integConfirm(t,ctx,b,room,rid)
 st,body,code:=integOpenCode(t,ctx,p,class,label,true)
 e2eResult(t,"INTEG-REPLACE-OPEN",settled&&st==200&&len(code)==8,"after review: settled=%v replace HTTP %d code-issued=%v",settled,st,len(code)==8)
 oldClient,_:=newBoardLinkClient(oldCred,link);defer oldClient.Close()
 meStatus:=0;if _,e:=oldClient.Me(ctx);e!=nil{var he HTTPError;if errors.As(e,&he){meStatus=he.Status}}
 oldHealth:=integObserve(link,oldCred)(ctx);if oldHealth.client!=nil{oldHealth.client.Close()}
 e2eResult(t,"INTEG-REPLACE-OLD-REFUSED",meStatus==403&&oldHealth.kind!=usbAvailable,"old board /me HTTP %d; old board USB start available=%v",meStatus,oldHealth.kind==usbAvailable)
 newCred,mc,_,e:=integPair(t,ctx,p,link,newBoard,class,label,code)
 e2eResult(t,"INTEG-REPLACE-NEW-PAIRED",e==nil&&mc.n==1&&newCred.BoardID==newBoard&&newCred.ClassID==class,"new board pairs with the replace code: err=%v commits=%d",e,mc.n)
 if e!=nil{t.FailNow()}
 nb,_,_:=e2eBroker(t,ctx,link,newCred)
 next,ne:=e2eServeState(nb,linked.Op,linked.Args)
 inv,_:=e2eInventory(t,ctx,p)
 e2eResult(t,"INTEG-REPLACE-NEW-OPENS",ne==nil&&next.Room!=nil&&next.Room.RoomID!=room&&inv.Results>=1&&!inv.DeletionAuthorized,
  "new board opens a match: err=%v new-room=%v; old results kept=%d deletionAuthorized=%v",ne,next.Room!=nil&&next.Room.RoomID!=room,inv.Results,inv.DeletionAuthorized)
 if errors.Is(ctx.Err(),context.DeadlineExceeded){t.Fatal("harness: timeout")}
}

// ---- 3+4. two consecutive matches per game, restarts in between ---------------

func integTwoMatches(t *testing.T,bin,game,tag,linkedID string){
 f:=loadE2EFixture(t);linked:=f.frame(t,linkedID)
 h:=newE2EHost(t,game)
 p:=startE2EP5(t,bin,h);defer p.stop()
 ctx,cancel:=context.WithTimeout(context.Background(),300*time.Second);defer cancel()
 e2eDiscover(t,ctx,p,h)
 link:=&testBoardLink{server:"127.0.0.1:28866"}
 cred:=e2ePair(t,ctx,p,link,f.Identity)
 pfx:="INTEG-"+tag+"-"
 b,_,_:=e2eBroker(t,ctx,link,cred)
 before,_:=e2eInventory(t,ctx,p)
 rooms:=[]string{};rids:=[]string{}
 for i:=1;i<=2;i++{
  room,rid,_,final:=e2ePlay(t,ctx,p,h,b,func()(SafeState,error){return e2eServeState(b,linked.Op,linked.Args)})
  // Results persisted across a P5 restart before the teacher reviews.
  boot,_:=e2eState(ctx,b,"current","{}")
  e2eRestart(t,ctx,p,h,bin)
  // Board process restart: a fresh broker from the saved credential, no re-pair.
  b,_,_=e2eBroker(t,ctx,link,cred)
  s,e:=e2eState(ctx,b,"current","{}")
  e2eResult(t,pfx+"MATCH"+strconv.Itoa(i)+"-RESULT-PERSISTED",final!=nil&&e==nil&&s.P5Boot!=boot.P5Boot&&s.Room!=nil&&s.Room.RoomID==room&&s.Room.ResultID==rid&&s.Room.ReviewAvailable&&!s.Room.ResultReviewed&&s.ControlReady,
   "match %d room %s: after P5+board restart same result, still reviewable, control ready err=%v",i,e2eShort(room),e)
  ok:=integConfirm(t,ctx,b,room,rid)
  e2eResult(t,pfx+"MATCH"+strconv.Itoa(i)+"-REVIEWED",ok,"match %d confirm through pipe ok=%v",i,ok)
  rooms=append(rooms,room);rids=append(rids,rid)
 }
 // Both results durable after another restart; next open available.
 e2eRestart(t,ctx,p,h,bin)
 b,_,_=e2eBroker(t,ctx,link,cred)
 inv,res:=e2eInventory(t,ctx,p)
 both:=len(rids)==2&&rids[0]!=rids[1]&&rooms[0]!=rooms[1]
 for _,r:=range rids{if !bytes.Contains(res,[]byte(r)){both=false}}
 e2eResult(t,pfx+"TWO-RESULTS-DURABLE",both&&inv.Results==before.Results+2&&inv.UnreviewedCompleted==0&&!inv.DeletionAuthorized,
  "results %d->%d both-ids-in-inventory=%v unreviewed=%d deletionAuthorized=%v",before.Results,inv.Results,both,inv.UnreviewedCompleted,inv.DeletionAuthorized)
 next,ne:=e2eServeState(b,linked.Op,linked.Args)
 e2eResult(t,pfx+"THIRD-OPEN",ne==nil&&next.Room!=nil&&next.Room.RoomID!=rooms[1]&&next.Room.Phase=="reserved","open after two reviewed matches: err=%v",ne)
 pending,_,_:=e2eAdmin(ctx,p,"POST","/v1/board/pair/pending",map[string]string{})
 e2eResult(t,pfx+"NO-TEACHER-REPAIR",pending==409,"no pairing was needed across %d restarts (pending pairing HTTP %d)",3,pending)
 if errors.Is(ctx.Err(),context.DeadlineExceeded){t.Fatal("harness: timeout")}
}
func TestIntegBubbleTwoMatchesRestartsP5Process(t *testing.T){
 bin,_:=integBins(t);integTwoMatches(t,bin,"puzzle-bubble","BUBBLE","BUBBLE-OPEN-LINKED")
}
func TestIntegHockeyTwoMatchesRestartsP5Process(t *testing.T){
 _,hockey:=integBins(t);integTwoMatches(t,hockey,"air-hockey","HOCKEY","HOCKEY-OPEN-LINKED")
}

// ---- 5. USB unplug/replug mid-match + phoneUsbAuto round trip ----------------

func TestIntegUSBReplugAndPhoneAutoP5Process(t *testing.T){
 bin,_:=integBins(t)
 f:=loadE2EFixture(t);linked:=f.frame(t,"BUBBLE-OPEN-LINKED")
 h:=newE2EHost(t,"puzzle-bubble")
 p:=startE2EP5(t,bin,h);defer p.stop()
 ctx,cancel:=context.WithTimeout(context.Background(),240*time.Second);defer cancel()
 // Same board config plus the phone's relay standby in no-network probe mode
 // (required for the phoneUsbAuto projection), then restart P5 on it.
 var cfg map[string]any
 raw,e:=os.ReadFile(p.board);if e==nil{e=json.Unmarshal(raw,&cfg)}
 if e!=nil{t.Fatal("harness: board config",e)}
 cfg["relay"]=map[string]any{"mode":"probe"}
 raw,_=json.Marshal(cfg);if e=os.WriteFile(p.board,raw,0600);e!=nil{t.Fatal(e)}
 e2eRestart(t,ctx,p,h,bin)
 link:=&testBoardLink{server:"127.0.0.1:28866"}
 cred:=e2ePair(t,ctx,p,link,f.Identity)
 j:=&memoryJournal{}
 first:=integObserve(link,cred)(ctx);if first.kind!=usbAvailable{t.Fatal("harness: USB unavailable")}
 m,e:=openUSBOnlyManager(ctx,first,j);if e!=nil{t.Fatal("harness: manager",e)}
 a,e:=newUSBOnlyCoordinator(m,integObserve(link,cred));if e!=nil{t.Fatal(e)}
 b:=&Broker{credential:cred,manager:m,client:first.client,usbOnly:a}

 // phoneUsbAuto: phone reports to P5 admin, board sees it on /current over USB.
 states:=[]string{}
 for _,st:=range []string{"on","manual-off"}{
  c,_,_:=e2eAdmin(ctx,p,"POST","/v1/usb-auto",map[string]string{"state":st})
  u,fctx:=e2eFenced(t,ctx,a)
  code,body,ge:=integGet(fctx,u.client,"current")
  var v map[string]any;_ = json.Unmarshal(body,&v)
  got,_:=v["phoneUsbAuto"].(string)
  if c!=200||ge!=nil||code!=200{got="error:"+strconv.Itoa(c)+"/"+strconv.Itoa(code)}
  states=append(states,got)
 }
 c,_,_:=e2eAdmin(ctx,p,"POST","/v1/usb-auto",map[string]string{"state":"granted"})
 e2eResult(t,"INTEG-PHONE-USB-AUTO",len(states)==2&&states[0]=="on"&&states[1]=="manual-off"&&c==409,"board /current phoneUsbAuto after phone reports on,manual-off = %v; unknown state HTTP %d",states,c)

 // Mid-match unplug/replug: reads blocked while unplugged; on return only the
 // identical server-issued fence is adopted (same boot, same epoch); any other
 // epoch is refused by P5; the match settles and is confirmable.
 s,e:=e2eServeState(b,linked.Op,linked.Args)
 if e!=nil||s.Room==nil{t.Fatal("harness: open",e)}
 room:=s.Room.RoomID;arg:=`{"roomId":"`+room+`"}`
 for _,op:=range []string{"setup","ready","start"}{if s,e=e2eState(ctx,b,op,arg);e!=nil||s.Room==nil{t.Fatal("harness:",op,e)}}
 before:=a.fence
 link.offline.Store(true)
 s1,_:=a.step(ctx);_,readErr:=e2eState(ctx,b,"current","{}");s2,_:=a.step(ctx)
 _,offErr:=e2eState(ctx,b,"current","{}")
 link.offline.Store(false)
 s3,e3:=a.step(ctx)
 e2eResult(t,"INTEG-USB-UNPLUG-REPLUG",s1=="checking"&&readErr!=nil&&s2=="offline"&&offErr!=nil&&s3=="usb"&&e3==nil&&a.fence==before,
  "steps %s/%s/%s, reads refused while unplugged=%v, identical fence adopted on return=%v (epoch %d)",s1,s2,s3,readErr!=nil&&offErr!=nil,a.fence==before,a.fence.Epoch)
 u,fctx:=e2eFenced(t,ctx,a)
 okCode,_,_:=integGet(fctx,u.client,"current")
 staleCode,_,_:=integGet(context.WithValue(fctx,transportEpochContextKey{},before.Epoch+1),u.client,"current")
 e2eResult(t,"INTEG-USB-OTHER-EPOCH-REFUSED",okCode==200&&staleCode==409,"current with the fence epoch: HTTP %d; with another epoch: HTTP %d",okCode,staleCode)
 if !h.finish(){t.Fatal("harness: synthetic host was not playing")}
 deadline:=time.Now().Add(40*time.Second);var rid string
 for{
  _,_,_ = e2eAdmin(ctx,p,"POST","/v1/game/recover",map[string]string{"server":h.id})
  s,e=e2eState(ctx,b,"current","{}")
  if e==nil&&s.Room!=nil&&s.Room.RoomID==room&&s.Room.Phase=="results"&&s.Room.ReviewAvailable{rid=s.Room.ResultID;break}
  if time.Now().After(deadline){t.Fatal("harness: result did not settle after replug",e)}
  time.Sleep(500*time.Millisecond)
 }
 ok:=integConfirm(t,ctx,b,room,rid)
 e2eResult(t,"INTEG-USB-REPLUG-MATCH-SETTLES",ok&&j.i==nil,"match started before unplug settles and is confirmed after replug=%v journal-clean=%v",ok,j.i==nil)
 if errors.Is(ctx.Err(),context.DeadlineExceeded){t.Fatal("harness: timeout")}
}
