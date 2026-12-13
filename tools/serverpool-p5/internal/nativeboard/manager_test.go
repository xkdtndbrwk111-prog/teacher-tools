package nativeboard
import("context";"encoding/json";"errors";"strings";"testing")
type memoryJournal struct{i *Intent;fail bool}
func(j *memoryJournal)Load()(*Intent,error){return j.i,nil}
func(j *memoryJournal)Save(i *Intent)error{if j.fail{return errors.New("disk failed")};j.i=i;return nil}
type fakeNet struct{boot string;rev uint64;calls int;last Open;receipt string;lost bool;room string;abandoned int}
func(n *fakeNet)Current(context.Context)(Current,error){n.rev++;room:=json.RawMessage("null");if n.room!=""{room,_=json.Marshal(map[string]string{"roomId":n.room})};return Current{Kind:"board-current-v1",P5Boot:n.boot,Revision:n.rev,ExpectedRevision:7,ControlReady:true,Room:room,Rooms:[]json.RawMessage{}},nil}
func(n *fakeNet)ReceiptState(_ context.Context,id string)(ReceiptState,error){r:=ReceiptState{P5Boot:n.boot,CommandID:id,State:n.receipt};if n.receipt!="missing"&&n.receipt!="abandoned"{r.RoomID=n.room;r.Action="open"};return r,nil}
func(n *fakeNet)Open(_ context.Context,q Open)(Receipt,error){n.calls++;n.last=q;if n.lost{return Receipt{},errors.New("reply lost")};n.receipt="committed";return Receipt{RoomID:n.room,CommandID:q.CommandID},nil}
func(n *fakeNet)Command(context.Context,string,Command)(Receipt,error){return Receipt{},errors.New("unexpected")}
func TestLostReplyReconcilesWithoutReplayAcrossNativeRestart(t *testing.T){
 ctx:=context.Background();j:=&memoryJournal{};n:=&fakeNet{boot:strings.Repeat("a",48),room:strings.Repeat("b",48),receipt:"missing",lost:true}
 m,e:=newManager(n,j);if e!=nil{t.Fatal(e)}
 if _,e=m.OpenRoom(ctx,25,90000);e==nil||j.i==nil||n.calls!=1{t.Fatal("intent not saved",e)}
 id:=n.last.CommandID;m,e=newManager(n,j);if e!=nil{t.Fatal(e)}
 if _,e=m.OpenRoom(ctx,25,90000);e==nil||n.calls!=1{t.Fatal("new mutation allowed")}
 s,e:=m.Refresh(ctx);if e!=nil||!s.Unresolved||s.Current.ControlReady||n.calls!=1{t.Fatal("missing in same boot treated as failure",e)}
 n.receipt="committed";s,e=m.Refresh(ctx);if e!=nil||s.Unresolved||!s.Current.ControlReady||j.i!=nil||n.calls!=1||n.last.CommandID!=id{t.Fatal("commit not reconciled",e)}
}
func TestExplicitRetryUsesOriginalBodyAndID(t *testing.T){
 ctx:=context.Background();j:=&memoryJournal{};n:=&fakeNet{boot:strings.Repeat("a",48),room:strings.Repeat("b",48),receipt:"missing",lost:true}
 m,_:=newManager(n,j);_,_=m.OpenRoom(ctx,25,90000);first:=n.last
 n.lost=false;s,e:=m.Retry(ctx);if e!=nil||s.Unresolved||n.calls!=2||n.last!=first{t.Fatal("retry changed command",e)}
}
func TestDurableJournalFailureAndNewBootMissing(t *testing.T){
 ctx:=context.Background();j:=&memoryJournal{fail:true};n:=&fakeNet{boot:strings.Repeat("a",48),receipt:"missing",lost:true}
 m,_:=newManager(n,j);if _,e:=m.OpenRoom(ctx,25,90000);e==nil||n.calls!=0{t.Fatal("sent before durable write")}
 j.fail=false;_,_=m.OpenRoom(ctx,25,90000);n.boot=strings.Repeat("b",48);n.rev=0
 s,e:=m.Refresh(ctx);if e!=nil||s.Unresolved||j.i!=nil||n.calls!=1{t.Fatal("new boot missing not reconciled",e)}
 n.boot=strings.Repeat("a",48);if _,e=m.Refresh(ctx);e==nil{t.Fatal("retired boot accepted")}
}

func(n *fakeNet)AbandonMissing(_ context.Context,boot,id string)error{
 if n.boot!=boot||n.receipt!="missing"||id!=n.last.CommandID{return errors.New("not missing")}
 n.abandoned++;n.receipt="abandoned";return nil
}
func TestExplicitRecoverRetiresMissingWithoutReplaying(t *testing.T){
 ctx:=context.Background();j:=&memoryJournal{};n:=&fakeNet{boot:strings.Repeat("a",48),room:strings.Repeat("b",48),receipt:"missing",lost:true}
 m,_:=newManager(n,j);_,_=m.OpenRoom(ctx,25,90000)
 s,e:=m.Recover(ctx);if e!=nil||s.Unresolved||j.i!=nil||n.calls!=1||n.abandoned!=1{t.Fatal("missing retirement failed",e)}
}
