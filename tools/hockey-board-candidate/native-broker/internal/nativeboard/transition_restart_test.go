package nativeboard

import("context";"crypto/sha256";"crypto/tls";"encoding/hex";"encoding/json";"errors";"net/http";"net/http/httptest";"strings";"sync";"testing")

func TestPersistedHandoffAcrossBoardRestart(t *testing.T){
 for _,scenario:=range []struct{name string;cloudCommit,returnLost,pending bool}{{"cloud not committed",false,false,false},{"cloud committed reply lost",true,false,false},{"USB return reply lost",true,true,false},{"pending receipt read-only",true,false,true}}{
 t.Run(scenario.name,func(t *testing.T){
 ctx:=context.Background();ip:="192.168.72.3";cert:=privateBoardTLS(t,ip,false);sum:=sha256.Sum256(cert.Certificate[0])
 cred:=Credential{ip+":28864",hex.EncodeToString(sum[:]),strings.Repeat("a",48),strings.Repeat("b",64),"class-a","Synthetic"}
 boot,session,room,original:=strings.Repeat("c",48),strings.Repeat("d",48),strings.Repeat("e",48),strings.Repeat("f",48)
 var mu sync.Mutex
 fence:=transportFence{1,"usb",boot,strings.Repeat("1",48)}
 revision:=uint64(0);activations:=0;lost:=scenario.returnLost;receipt:="committed";if scenario.pending{receipt="pending"}
 srv:=httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
 mu.Lock();defer mu.Unlock()
 if r.Header.Get("Authorization")!="Bearer "+cred.Token||r.Header.Get("X-Hoja-Board-ID")!=cred.BoardID{http.Error(w,"denied",403);return}
 write:=func(v any){_ = json.NewEncoder(w).Encode(v)}
 switch r.URL.Path{
 case "/board/v1/me":write(Identity{cred.BoardID,cred.ClassID,cred.ClassLabel})
 case "/board/v1/transport/state":write(transportState{Boot:boot,Fence:fence})
 case "/board/v1/transport/activate":
  var q struct{Boot string `json:"p5Boot"`;RequestID string `json:"requestId"`;Expected uint64 `json:"expectedEpoch"`}
  if json.NewDecoder(r.Body).Decode(&q)!=nil||q.Boot!=boot||q.Expected!=fence.Epoch{http.Error(w,"stale",409);return}
  activations++;fence=transportFence{q.Expected+1,"usb",boot,q.RequestID}
  if lost{lost=false;http.Error(w,"lost reply",503);return};write(fence)
 case "/board/v1/current":
  revision++;write(map[string]any{"kind":"board-current-v1","p5Boot":boot,"revision":revision,"expectedRevision":8,"controlReady":true,"room":map[string]string{"roomId":room},"rooms":[]any{},"pending":[]any{}})
 case "/board/v1/receipt":write(ReceiptState{P5Boot:boot,CommandID:original,State:receipt,RoomID:room,Action:"open"})
 default:http.Error(w,"unexpected mutation",400)
 }
 }));srv.TLS=&tls.Config{Certificates:[]tls.Certificate{cert}};srv.StartTLS();defer srv.Close()
 usb,e:=newBoardLinkClient(cred,&testBoardLink{server:srv.Listener.Addr().String()});if e!=nil{t.Fatal(e)};defer usb.Close()
 link:=&fixtureExchange{};cloud,e:=newMinimalClient(cred,boot,session,[]byte(strings.Repeat("k",32)),link);if e!=nil{t.Fatal(e)}
 link.fn=func(w []byte)([]byte,error){
 raw,e:=minimalOpen(cloud.send,cloud.aad(),w);if e!=nil{return nil,e};var q minimalRequest;if e=json.Unmarshal(raw,&q);e!=nil{return nil,e}
 if q.Kind=="ready"{mu.Lock();f:=fence;mu.Unlock();b,_:=json.Marshal(minimalReply{ID:q.ID,Status:"ok",Fence:&f});return minimalSeal(cloud.recv,cloud.aad(),b)}
 if q.Kind!="activate"{return nil,errors.New("unexpected cloud request")}
 if scenario.cloudCommit{mu.Lock();fence=transportFence{2,"supabase",boot,q.ID};mu.Unlock()};return nil,errors.New("lost cloud reply")
 }
 j:=&memoryJournal{i:&Intent{Boot:boot,Action:"open",Open:&Open{CommandID:original,ExpectedRevision:7,Game:"puzzle-bubble",Mode:"individual",Scope:"private",Seats:2,DurationMS:30000}}}
 m,e:=newManager(&fencedUSBTransport{client:usb,fence:fence},j);if e!=nil{t.Fatal(e)}
 durable:=&memoryTransition{};m.transitions=durable
 if _,e=m.enterMinimal(ctx,cloud);e==nil{t.Fatal("lost cloud reply accepted")}
 if _,e=m.Refresh(ctx);e==nil{t.Fatal("legacy controls not blocked")}
 restart:=func()*Manager{
  record,e:=durable.Load();if e!=nil||record==nil{t.Fatal("missing persisted transition",e)}
  peer,e:=newMinimalClient(cred,boot,session,[]byte(strings.Repeat("k",32)),&fixtureExchange{});if e!=nil{t.Fatal(e)}
  state,e:=usb.readTransportState(ctx);if e!=nil{t.Fatal(e)}
  h,e:=restoreHandoff(peer,record,state);if e!=nil{t.Fatal(e)}
  next,e:=newManager(h,j);if e!=nil{t.Fatal(e)};next.transitions=durable;return next
 }
 m=restart()
 s,e:=m.returnFromMinimal(ctx,usb)
 if scenario.returnLost{if e==nil{t.Fatal("lost USB reply accepted")};m=restart();s,e=m.returnFromMinimal(ctx,usb)}
 if e!=nil{t.Fatal(e)}
 if scenario.pending{
  if !s.Unresolved||s.Current.ControlReady||j.i==nil{t.Fatal("pending not read-only")}
  if _,e=m.Retry(ctx);e==nil{t.Fatal("retry allowed")}
  mu.Lock();receipt="committed";mu.Unlock()
  s,e=m.returnFromMinimal(ctx,usb);if e!=nil{t.Fatal(e)}
 }
 if durable.record!=nil{t.Fatal("transition journal not retired")}
 if s.Unresolved||!s.Current.ControlReady||j.i!=nil{t.Fatal("reconciliation failed",s)}
 mu.Lock();defer mu.Unlock()
 expected:=uint64(2);if scenario.cloudCommit{expected=3}
 if fence.Path!="usb"||fence.Epoch!=expected||activations!=1{t.Fatal("duplicate or missing activation",fence,activations)}
 })
 }
}

type memoryTransition struct{record *transitionRecord;fail bool}
func(j *memoryTransition)Load()(*transitionRecord,error){if j.record==nil{return nil,nil};v:=*j.record;return &v,nil}
func(j *memoryTransition)Save(v *transitionRecord)error{if j.fail{return errors.New("synthetic disk failure")};if v==nil{j.record=nil;return nil};x:=*v;j.record=&x;return nil}
func TestTransitionMustPersistBeforeNetwork(t *testing.T){
 cred:=Credential{"192.168.1.2:28864",strings.Repeat("a",64),strings.Repeat("b",48),strings.Repeat("c",64),"class-a","Synthetic"}
 boot,session:=strings.Repeat("d",48),strings.Repeat("e",48)
 usb:=&fencedUSBTransport{client:&Client{credential:cred},fence:transportFence{1,"usb",boot,strings.Repeat("f",48)}}
 m,e:=newManager(usb,&memoryJournal{});if e!=nil{t.Fatal(e)};m.transitions=&memoryTransition{fail:true}
 link:=&fixtureExchange{fn:func([]byte)([]byte,error){t.Fatal("network before transition persistence");return nil,errMinimal}}
 cloud,e:=newMinimalClient(cred,boot,session,[]byte(strings.Repeat("k",32)),link);if e!=nil{t.Fatal(e)}
 if _,e=m.enterMinimal(context.Background(),cloud);e==nil{t.Fatal("disk failure accepted")}
 rec:=&transitionRecord{Previous:usb.fence,ActivationID:strings.Repeat("1",48)}
 wrong:=transportState{Boot:boot,Fence:transportFence{2,"supabase",boot,strings.Repeat("2",48)}}
 if _,e=restoreHandoff(cloud,rec,wrong);e==nil{t.Fatal("foreign activation adopted")}
}
