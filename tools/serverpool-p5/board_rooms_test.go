package main
import("testing";"strings";"encoding/json")
func TestPrivateBoardRoomReservationReceiptAndScope(t *testing.T){
 m,_,_,path,cfg,addr,_,_:=newControlFixture(t,func(q controlRequest)testControlReply{if q.Action=="capabilities"{return testControlReply{"ok",json.RawMessage(`{"schema":1,"games":["puzzle-bubble"],"modes":{"individual":true},"maxSeats":30,"maxClasses":2,"maxRounds":1,"formats":["single"]}`),false}};return testControlReply{"rejected",json.RawMessage(`{}`),false}})
 pair:=func(id,class string)string{code,e:=m.startBoardPairing(class,class);if e!=nil{t.Fatal(e)};rid,claim,e:=m.requestBoardPairing(code,id);if e!=nil{t.Fatal(e)};if e=m.approveBoardPairing(rid,id,class);e!=nil{t.Fatal(e)};token,_,e:=m.claimBoardPairing(rid,claim);if e!=nil{t.Fatal(e)};return token}
 a,b:=strings.Repeat("a",48),strings.Repeat("b",48);ta,tb:=pair(a,"class-a"),pair(b,"class-b")
 q:=boardOpen{strings.Repeat("c",48),m.revision,boundGame,"individual","private",2,30000}
 out,e:=m.openPrivateBoardRoom(a,ta,q);if e!=nil{t.Fatal(e)};rid:=out["roomId"]
 again,e:=m.openPrivateBoardRoom(a,ta,q);if e!=nil||again["roomId"]!=rid{t.Fatal("receipt retry",e)}
 altered:=q;altered.Seats=3;if _,e=m.openPrivateBoardRoom(a,ta,altered);e==nil{t.Fatal("conflicting command")}
 own,e:=m.boardRooms(a,ta);if e!=nil||len(own["rooms"].([]boardRoomView))!=1{t.Fatal("own room")}
 other,e:=m.boardRooms(b,tb);if e!=nil||len(other["rooms"].([]boardRoomView))!=0{t.Fatal("private leak")}
 if _,e=m.boardRooms(b,ta);e==nil{t.Fatal("cross credential")}
 n,e:=openMain(path,cfg);if e!=nil{t.Fatal(e)};if e=n.discover("s1",addr);e!=nil{t.Fatal(e)};again,e=n.openPrivateBoardRoom(a,ta,q);if e!=nil||again["roomId"]!=rid||len(n.data.Rooms)!=1{t.Fatal("durable receipt",e)}
}
