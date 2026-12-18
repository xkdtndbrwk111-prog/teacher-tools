package main
import("encoding/json";"strings";"testing")
func TestTransportFenceRealRoomAndMinimalProjection(t *testing.T){
 m,_,_,_,_,_,_,_:=newControlFixture(t,func(q controlRequest)testControlReply{return testControlReply{"ok",json.RawMessage(`{"schema":1,"games":["puzzle-bubble"],"modes":{"individual":true},"maxSeats":30,"maxClasses":2,"maxRounds":1,"formats":["single"]}`),false}})
 id:=strings.Repeat("a",48);code,e:=m.startBoardPairing("class-a","Synthetic Class");if e!=nil{t.Fatal(e)}
 rid,claim,e:=m.requestBoardPairing(code,id);if e!=nil{t.Fatal(e)}
 if e=m.approveBoardPairing(rid,id,"class-a");e!=nil{t.Fatal(e)}
 token,_,e:=m.claimBoardPairing(rid,claim);if e!=nil{t.Fatal(e)}
 boot:=m.boardBoot
 if _,e=m.activateBoardTransport(id,token,boot,"usb",strings.Repeat("1",48),0);e!=nil{t.Fatal(e)}
 q:=boardOpen{strings.Repeat("c",48),m.revision,boundGame,"individual","private",2,30000,nil}
 var room any
 open:=func()error{v,e:=m.openPrivateBoardRoom(id,token,q);if e==nil{room=v["roomId"]};return e}
 if e=m.withBoardTransport(id,token,boot,"usb",1,open);e!=nil{t.Fatal(e)}
 original:=room
 if _,e=m.activateBoardTransport(id,token,boot,"supabase",strings.Repeat("2",48),1);e!=nil{t.Fatal(e)}
 v,e:=m.boardMinimalTransition(id,token,boot,2);if e!=nil||v.RoomID!=original||v.Phase!="reserved"||v.NextAction!="setup"||len(v.Pending)!=0{t.Fatal(v,e)}
 raw,_:=json.Marshal(v);var fields map[string]json.RawMessage;if json.Unmarshal(raw,&fields)!=nil{t.Fatal("bad JSON")}
 for k:=range fields{switch k{case "p5Boot","epoch","expectedRevision","roomId","phase","pending","nextAction":default:t.Fatal("unexpected projection field",k)}}
 receipt,e:=m.boardReceiptState(id,token,q.CommandID);if e!=nil||receipt["state"]!="committed"||receipt["roomId"]!=original{t.Fatal(receipt,e)}
 if e=m.withBoardTransport(id,token,boot,"usb",1,open);e==nil{t.Fatal("old path accepted")}
 if _,e=m.activateBoardTransport(id,token,boot,"usb",strings.Repeat("3",48),2);e!=nil{t.Fatal(e)}
 if _,e=m.boardMinimalTransition(id,token,boot,2);e==nil{t.Fatal("old minimal path accepted")}
 if e=m.withBoardTransport(id,token,boot,"supabase",2,open);e==nil{t.Fatal("delayed relay accepted")}
 if len(m.data.Rooms)!=1||len(m.data.BoardReceipts)!=1||room!=original{t.Fatal("duplicate room or receipt")}
}

func TestMinimalNextActionDurableOnly(t *testing.T){
 for _,c:=range []struct{phase string;ready,allowed bool;want string}{
 {"reserved",false,true,"setup"},{"prepared",false,true,"ready"},{"prepared",true,true,"start"},{"prepared",true,false,""},{"started",true,true,""},{"complete",true,true,""},{"idle",false,true,""},{"unavailable",true,true,""},
 }{if got:=minimalNextAction(c.phase,c.ready,c.allowed);got!=c.want{t.Fatal(c,got)}}
}
