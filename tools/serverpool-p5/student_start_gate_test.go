package main
import(
 "encoding/json"
 "strings"
 "testing"
 "time"
)
func fixtureStudentPayment(m *Main,room,match string)studentPayment{
 r:=m.data.Rooms[room];now:=m.now().UnixMilli()
 return studentPayment{MatchID:match,ReceiptID:"receipt1",TxID:"tx1",State:"committed",RosterDigest:strings.Repeat("a",64),PolicyRevision:"policy1",Participants:r.Seats,Fee:0,HostBoot:r.ServerBoot,HostEpoch:r.ServerEpoch,GameSessionID:r.Binding.GameSessionID,SetupDigest:r.Binding.SetupDigest,StartBy:now+10000,StopAt:now+40000}
}
func setupStudentStart(t *testing.T,drop bool)(*Main,string,Config,string,string,*int){
 t.Helper();calls:=0
 m,_,_,path,cfg,addr,ident,_:=newControlFixture(t,func(q controlRequest)testControlReply{
  if q.Action=="prepare"{calls++;return testControlReply{"ok",json.RawMessage(`{"round":1,"phase":"playing","startAt":null}`),drop}}
  return testControlReply{"rejected",json.RawMessage(`{}`),false}
 })
 room:=strings.Repeat("3",48);r:=Room{ID:room,Server:"s1",Game:boundGame,Seats:2}
 if m.reserveStudent(r,"match1",false)==nil{t.Fatal("unverified reserve")}
 if e:=m.reserveStudent(r,"match1",true);e!=nil{t.Fatal(e)}
 if m.data.Version!=3||m.data.Rooms[room].StudentGate==nil{t.Fatal("unmarked reserve")}
 if e:=m.reserveStudent(r,"match1",true);e!=nil{t.Fatal(e)}
 if m.reserve(r)==nil||m.reserveStudent(r,"match2",true)==nil{t.Fatal("reservation conflict")}
 prior,session,digest:=strings.Repeat("4",48),strings.Repeat("5",48),strings.Repeat("6",64)
 if e:=m.bindIntent(room,"s1",ident.Boot,prior,digest);e!=nil{t.Fatal(e)}
 if e:=m.bindGame(room,"s1",ident.Boot,session,digest);e!=nil{t.Fatal(e)}
 return m,path,cfg,addr,room,&calls
}
func TestStudentPrepareRequiresPaymentAndHostAcceptance(t *testing.T){
 m,path,cfg,addr,room,calls:=setupStudentStart(t,false)
 r:=m.data.Rooms[room];proof:=bindingProof{Server:r.Server,Boot:r.ServerBoot,Session:r.Binding.GameSessionID}
 body:=json.RawMessage(`{"delayMs":0}`)
 if _,e:=m.controlPrepare(room,body);e==nil||*calls!=0{t.Fatal("unpaid prepare")}
 if m.start(room,proof)==nil{t.Fatal("direct unpaid start")}
 if _,e:=m.controlInvitations(room);e==nil{t.Fatal("legacy invitation exposed")}
 p:=fixtureStudentPayment(m,room,"match1")
 bad:=p;bad.Participants=1
 if m.confirmStudentPayment(room,bad,true)==nil||m.confirmStudentPayment(room,p,false)==nil{t.Fatal("invalid payment")}
 if e:=m.confirmStudentPayment(room,p,true);e!=nil{t.Fatal(e)}
 if m.start(room,proof)==nil{t.Fatal("payment without host acceptance")}
 bad=p;bad.Fee=5;if m.confirmStudentPayment(room,bad,true)==nil{t.Fatal("payment conflict")}
 m,e:=openMain(path,cfg);if e!=nil{t.Fatal(e)}
 if e=m.discover("s1",addr);e!=nil{t.Fatal(e)}
 if _,e=m.controlPrepare(room,body);e!=nil{t.Fatal(e)}
 if *calls!=1||!m.data.Rooms[room].Active{t.Fatal("not active",*calls)}
 if _,e=m.controlPrepare(room,body);e!=nil||*calls!=1{t.Fatal("duplicate prepare",e,*calls)}
}
func TestStudentPrepareUnknownNeverResent(t *testing.T){
 m,path,cfg,addr,room,calls:=setupStudentStart(t,true)
 p:=fixtureStudentPayment(m,room,"match1");if e:=m.confirmStudentPayment(room,p,true);e!=nil{t.Fatal(e)}
 body:=json.RawMessage(`{"delayMs":0}`)
 if _,e:=m.controlPrepare(room,body);e==nil||*calls!=1{t.Fatal("expected unknown")}
 m,e:=openMain(path,cfg);if e!=nil{t.Fatal(e)};if e=m.discover("s1",addr);e!=nil{t.Fatal(e)}
 for _,v:=range []json.RawMessage{body,json.RawMessage(`{"delayMs":1}`)}{if _,e=m.controlPrepare(room,v);e==nil||*calls!=1{t.Fatal("unknown was replayed")}}
 if m.data.Rooms[room].Active{t.Fatal("unknown start promoted")}
}
func TestStudentExpiredPaymentBlocksNewPrepare(t *testing.T){
 m,_,_,_,room,calls:=setupStudentStart(t,false)
 p:=fixtureStudentPayment(m,room,"match1");if e:=m.confirmStudentPayment(room,p,true);e!=nil{t.Fatal(e)}
 fake:=time.UnixMilli(p.StartBy);m.mu.Lock();m.now=func()time.Time{return fake};s:=m.sessions["s1"];s.Seen=fake.UnixMilli();m.sessions["s1"]=s;m.mu.Unlock()
 if _,e:=m.controlPrepare(room,json.RawMessage(`{"delayMs":0}`));e==nil||*calls!=0{t.Fatal("expired payment launched")}
}
