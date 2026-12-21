package nativeboard

import(
 "context";"crypto/sha256";"crypto/tls";"encoding/hex";"encoding/json";"errors"
 "io";"net/http";"net/http/httptest";"strings";"testing"
)

// Room cancel (field 2026-12-21, 4-player school test): "방 닫기" for a room
// that has not started; P5 contract POST /board/v1/rooms/cancel.

type cancelNet struct{
 boot,room,phase,receipt string;canCancel,controlReady bool;rev uint64
 commands []string;last Command;lost bool
}
func(n *cancelNet)Current(context.Context)(Current,error){
 n.rev++;room:=json.RawMessage("null")
 if n.room!=""{room,_=json.Marshal(map[string]any{"roomId":n.room,"phase":n.phase,"canCancel":n.canCancel})}
 return Current{Kind:"board-current-v1",P5Boot:n.boot,Revision:n.rev,ExpectedRevision:7,ControlReady:n.controlReady,Room:room,Rooms:[]json.RawMessage{}},nil
}
func(n *cancelNet)ReceiptState(_ context.Context,id string)(ReceiptState,error){
 r:=ReceiptState{P5Boot:n.boot,CommandID:id,State:n.receipt}
 if n.receipt!="missing"&&n.receipt!="abandoned"{r.RoomID=n.last.RoomID;r.Action="cancel"};return r,nil
}
func(n *cancelNet)AbandonMissing(context.Context,string,string)error{return errors.New("unexpected")}
func(n *cancelNet)Open(context.Context,Open)(Receipt,error){return Receipt{},errors.New("unexpected")}
func(n *cancelNet)Command(_ context.Context,action string,q Command)(Receipt,error){
 n.commands=append(n.commands,action);n.last=q
 if n.lost{return Receipt{},errors.New("reply lost")}
 n.receipt="committed";n.room="";return Receipt{RoomID:q.RoomID,CommandID:q.CommandID,Action:action},nil
}

func TestRoomCancelManager(t *testing.T){
 ctx:=context.Background();room:=strings.Repeat("b",48)
 newNet:=func(phase string,can,control bool)*cancelNet{return &cancelNet{boot:strings.Repeat("a",48),room:room,phase:phase,canCancel:can,controlReady:control,receipt:"missing"}}
 // Not started, offered: one cancel with the current room, then home.
 for _,phase:=range []string{"reserved","waiting","unavailable"}{
  n:=newNet(phase,true,phase!="unavailable");j:=&memoryJournal{};m,_:=newManager(n,j)
  s,e:=m.CancelRoom(ctx,room)
  if e!=nil||len(n.commands)!=1||n.commands[0]!="cancel"||n.last.RoomID!=room||n.last.ExpectedRevision!=7||!hexN(n.last.CommandID,48)||s.Unresolved||j.i!=nil||string(s.Current.Room)!="null"{
   p2Result(t,"ROOM-CANCEL-SEND","FAIL",phase);t.Fatal(phase,e,n.commands,s)
  }
 }
 p2Result(t,"ROOM-CANCEL-SEND","PASS","reserved_waiting_unavailable_with_canCancel_send_one_cancel_receipt_reconciled_room_null")
 // Refused without a request: not offered, started phases, another room, unresolved intent.
 refuse:=[]struct{name,phase string;can bool;room string}{
  {"not-offered","waiting",false,room},{"countdown","countdown",true,room},{"playing","playing",true,room},
  {"results","results",true,room},{"result-pending","result-pending",true,room},{"other-room","waiting",true,strings.Repeat("c",48)},{"bad-id","waiting",true,"x"},
 }
 for _,c:=range refuse{
  n:=newNet(c.phase,c.can,true);m,_:=newManager(n,&memoryJournal{})
  if _,e:=m.CancelRoom(ctx,c.room);e==nil||len(n.commands)!=0{p2Result(t,"ROOM-CANCEL-GUARD","FAIL",c.name);t.Fatal(c.name)}
 }
 n:=newNet("waiting",true,true);n.lost=true;j:=&memoryJournal{};m,_:=newManager(n,j)
 if _,e:=m.CancelRoom(ctx,room);e==nil||j.i==nil||j.i.Action!="cancel"{t.Fatal("lost reply must keep the journaled intent")}
 if _,e:=m.CancelRoom(ctx,room);e==nil||len(n.commands)!=1{p2Result(t,"ROOM-CANCEL-GUARD","FAIL","second cancel while unresolved");t.Fatal("re-sent")}
 if _,e:=m.RoomAction(ctx,"start",room);e==nil||len(n.commands)!=1{t.Fatal("start allowed while cancel unresolved")}
 // Restart with the journaled cancel: loads, retry re-sends the same ID.
 first:=n.last;m,e:=newManager(n,j);if e!=nil{t.Fatal("journaled cancel not loadable",e)}
 n.lost=false;if s,e:=m.Retry(ctx);e!=nil||s.Unresolved||len(n.commands)!=2||n.last!=first{t.Fatal("retry changed the cancel",e)}
 p2Result(t,"ROOM-CANCEL-GUARD","PASS","not_offered_started_phases_other_room_refused_without_request_lost_reply_journaled_and_retried_with_same_id")
}

func TestRoomCancelSafeState(t *testing.T){
 c:=Credential{BoardID:strings.Repeat("d",48),ClassID:"class-a",ClassLabel:"1반"}
 mk:=func(phase string,can,available bool)State{
  room:=map[string]any{"roomId":strings.Repeat("b",48),"hostBoardId":c.BoardID,"scope":"private","game":"puzzle-bubble","mode":"individual","durationMs":90000,"seats":4,
   "classes":[]map[string]any{{"classId":c.ClassID,"boardId":c.BoardID,"classLabel":c.ClassLabel,"seats":4,"ready":true}},"phase":phase,"available":available,"canStart":false,"canCancel":can,"joined":nil,"connected":nil,"liveStudents":nil,"remainingMs":nil,"final":nil}
  if phase=="results"{room["resultId"]="r1"}
  b,_:=json.Marshal(room);return State{Current:Current{P5Boot:strings.Repeat("a",48),Revision:3,ControlReady:true,Room:b}}
 }
 for _,x:=range []struct{phase string;available,want bool}{{"waiting",true,true},{"reserved",true,true},{"unavailable",false,true},{"countdown",true,false},{"playing",true,false}}{
  v,e:=safeState(mk(x.phase,true,x.available),c)
  if e!=nil||v.Room==nil||v.Room.CanCancel!=x.want{p2Result(t,"ROOM-CANCEL-PROJECTION","FAIL",x.phase);t.Fatal(x.phase,e)}
 }
 if v,_:=safeState(mk("waiting",false,true),c);v.Room.CanCancel{t.Fatal("canCancel invented")}
 p2Result(t,"ROOM-CANCEL-PROJECTION","PASS","canCancel_passed_for_reserved_waiting_unavailable_forced_off_once_started_never_invented")
}

// Wire: exact path and body, receipt action must be cancel; 409 is surfaced.
func TestRoomCancelWire(t *testing.T){
 const ip="192.168.72.9"
 cert:=privateBoardTLS(t,ip,false);sum:=sha256.Sum256(cert.Certificate[0])
 var path string;var body map[string]any;status,action:=200,"cancel"
 s:=httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  path=r.Method+" "+r.URL.Path;raw,_:=io.ReadAll(r.Body);body=nil;_=json.Unmarshal(raw,&body)
  if status!=200{w.WriteHeader(status);_,_=w.Write([]byte(`{"error":"already started"}`));return}
  _=json.NewEncoder(w).Encode(map[string]string{"roomId":body["roomId"].(string),"commandId":body["commandId"].(string),"action":action})
 }));s.TLS=&tls.Config{Certificates:[]tls.Certificate{cert}};s.StartTLS();defer s.Close()
 cl,e:=newBoardLinkClient(Credential{Endpoint:ip+":28864",Pin:hex.EncodeToString(sum[:]),BoardID:strings.Repeat("d",48),Token:strings.Repeat("e",64)},&testBoardLink{server:s.Listener.Addr().String()})
 if e!=nil{t.Fatal(e)};defer cl.Close()
 q:=Command{CommandID:strings.Repeat("1",48),ExpectedRevision:9,RoomID:strings.Repeat("b",48)}
 r,e:=cl.Command(context.Background(),"cancel",q)
 if e!=nil||path!="POST /board/v1/rooms/cancel"||len(body)!=3||body["expectedRevision"]!=float64(9)||r.Action!="cancel"{p2Result(t,"ROOM-CANCEL-WIRE","FAIL",path);t.Fatal(e,path,body)}
 action="start";if _,e=cl.Command(context.Background(),"cancel",q);e==nil{t.Fatal("wrong receipt action accepted")}
 status=409;_,e=cl.Command(context.Background(),"cancel",q);var he HTTPError
 if !errors.As(e,&he)||he.Status!=409{p2Result(t,"ROOM-CANCEL-WIRE","FAIL","409");t.Fatal("409 not surfaced",e)}
 if _,e=cl.Command(context.Background(),"close",q);e==nil{t.Fatal("unknown action sent")}
 p2Result(t,"ROOM-CANCEL-WIRE","PASS","POST_board_v1_rooms_cancel_body_commandId_expectedRevision_roomId_receipt_action_checked_409_surfaced")
}
