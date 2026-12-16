package main
import(
 "encoding/json"
 "strings"
 "testing"
)
func TestStudentPreparationPrebindCancel(t *testing.T){
 m,_,_,path,cfg,addr,ident,_:=newControlFixture(t,func(q controlRequest)testControlReply{t.Fatal("unexpected host mutation");return testControlReply{"rejected",json.RawMessage("{}"),false}})
 room:=strings.Repeat("3",48);r:=Room{ID:room,Server:"s1",Game:boundGame,Seats:2}
 if e:=m.reserveStudent(r,"match1",true);e!=nil{t.Fatal(e)}
 a:=scopedAdmission{School:"school1",Class:"class1",Members:[]scopedStudent{{StudentID:"s1",AttemptID:"a1",Number:3,Name:"가상",RequestID:strings.Repeat("a",48)},{StudentID:"s2",AttemptID:"a2",Number:25,Name:"가상",RequestID:strings.Repeat("b",48)}}};a.RosterDigest=scopedDigest(a.Members)
 if e:=m.configureScopedAdmission(room,a,true);e!=nil{t.Fatal(e)}
 p:=studentPrebindCancel{strings.Repeat("d",48),"match1",a.RosterDigest}
 verify:=func(Room,studentPrebindCancel)bool{return true}
 if m.cancelBeforeBinding(room,p,nil)==nil||m.cancelBeforeBinding(room,p,func(Room,studentPrebindCancel)bool{return false})==nil{t.Fatal("unverified cancel")}
 if e:=m.cancelBeforeBinding(room,p,verify);e!=nil{t.Fatal(e)}
 if e:=m.cancelBeforeBinding(room,p,verify);e!=nil{t.Fatal("idempotent cancel",e)}
 if !cancelledBeforeBinding(m.data,m.data.Rooms[room])||studentModeConflict(m.data,m.data.Rooms[room],a,true){t.Fatal("cancel did not release cross-mode identity")}
 if m.reserveStudent(r,"match1",true)==nil||m.configureScopedAdmission(room,a,true)==nil||m.bindIntent(room,"s1",ident.Boot,strings.Repeat("4",48),strings.Repeat("6",64))==nil{t.Fatal("cancelled reservation replay")}
 if _,e:=m.gameMutation("s1",room,"setup",json.RawMessage("{}"));e==nil{t.Fatal("cancelled control")}
 m,e:=openMain(path,cfg);if e!=nil{t.Fatal(e)}
 if e=m.discover("s1",addr);e!=nil{t.Fatal(e)}
 if !cancelledBeforeBinding(m.data,m.data.Rooms[room])||!m.eligibleLocked("s1"){t.Fatal("cancel not durable")}
 next:=r;next.ID=strings.Repeat("7",48)
 if e=m.reserveStudent(next,"match2",true);e!=nil{t.Fatal("host capacity not released",e)}
 if e=m.configureScopedAdmission(next.ID,scopedAdmission{School:"school1",Class:"class1",Members:[]scopedStudent{{StudentID:"s1",AttemptID:"b1",Number:3,Name:"가상",RequestID:strings.Repeat("e",48)},{StudentID:"s2",AttemptID:"b2",Number:25,Name:"가상",RequestID:strings.Repeat("f",48)}},RosterDigest:a.RosterDigest},true);e!=nil{t.Fatal(e)}
 if e=m.bindIntent(next.ID,"s1",ident.Boot,strings.Repeat("4",48),strings.Repeat("6",64));e!=nil{t.Fatal(e)}
 if m.cancelBeforeBinding(next.ID,studentPrebindCancel{strings.Repeat("9",48),"match2",a.RosterDigest},verify)==nil{t.Fatal("bound room cancelled")}
}

func TestStudentPreparationPrebindCancelConcurrentBind(t *testing.T){
 m,_,_,path,cfg,addr,ident,_:=newControlFixture(t,func(q controlRequest)testControlReply{t.Fatal("unexpected host mutation");return testControlReply{"rejected",json.RawMessage("{}"),false}})
 room:=strings.Repeat("3",48)
 r:=Room{ID:room,Server:"s1",Game:boundGame,Seats:2}
 if e:=m.reserveStudent(r,"match1",true);e!=nil{t.Fatal(e)}
 a:=scopedAdmission{School:"school1",Class:"class1",Members:[]scopedStudent{{StudentID:"s1",AttemptID:"a1",Number:3,Name:"가상",RequestID:strings.Repeat("a",48)},{StudentID:"s2",AttemptID:"a2",Number:25,Name:"가상",RequestID:strings.Repeat("b",48)}}}
 a.RosterDigest=scopedDigest(a.Members)
 if e:=m.configureScopedAdmission(room,a,true);e!=nil{t.Fatal(e)}
 p:=studentPrebindCancel{strings.Repeat("d",48),"match1",a.RosterDigest}
 entered,release,done:=make(chan struct{}),make(chan struct{}),make(chan error,1)
 go func(){done<-m.cancelBeforeBinding(room,p,func(Room,studentPrebindCancel)bool{close(entered);<-release;return true})}()
 <-entered
 // The trusted authorization is in flight, but the host-binding intent won.
 e:=m.bindIntent(room,"s1",ident.Boot,strings.Repeat("4",48),strings.Repeat("6",64))
 close(release)
 cancelErr:=<-done
 if e!=nil{t.Fatal("binding intent",e)}
 if cancelErr==nil||prebindCancelled(m.data.Rooms[room])||m.data.Rooms[room].Binding==nil{t.Fatal("stale verified cancellation won against durable binding")}
 reopened,e:=openMain(path,cfg);if e!=nil{t.Fatal(e)}
 if e=reopened.discover("s1",addr);e!=nil{t.Fatal(e)}
 // A rediscovered host with the same epoch is eligible to reconcile its
 // existing reservation. Eligibility alone does not grant new capacity.
 // Verify the persisted intent and the actual mutation fences separately.
 stored:=reopened.data.Rooms[room]
 if prebindCancelled(stored)||stored.Binding==nil||stored.Binding.PriorSessionID!=strings.Repeat("4",48)||stored.Binding.SetupDigest!=strings.Repeat("6",64)||stored.Binding.GameSessionID!=""{t.Fatal("binding intent lost after restart")}
 if e=reopened.cancelBeforeBinding(room,p,func(Room,studentPrebindCancel)bool{return true});e==nil{t.Fatal("stale cancellation accepted after restart")}
 next:=r;next.ID=strings.Repeat("7",48)
 if e=reopened.reserveStudent(next,"match2",true);e==nil{t.Fatal("bound host capacity reused after restart")}
 if _,ok:=reopened.data.Rooms[next.ID];ok{t.Fatal("rejected reservation persisted")}
}
