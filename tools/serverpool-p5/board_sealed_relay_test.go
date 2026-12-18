package main

import (
 "encoding/json"
 "strings"
 "testing"
)

func TestSealedRelayTransition(t *testing.T){
 m,id,token:=transportFixture(t);boot:=m.boardBoot
 if _,e:=m.activateBoardTransport(id,token,boot,"usb",strings.Repeat("1",48),0);e!=nil{t.Fatal(e)}
 s,e:=newSealedBoardRelay(m,id,token,boot,strings.Repeat("a",48),[]byte(strings.Repeat("k",32)));if e!=nil{t.Fatal(e)}
 req:=func(kind,request string,epoch uint64)[]byte{
  raw,_:=json.Marshal(sealedRelayRequest{Kind:kind,ID:strings.Repeat(request,48),Epoch:&epoch})
  wire,e:=sealRelay(s.inbound,s.aad(),raw);if e!=nil{t.Fatal(e)};return wire
 }
 decode:=func(wire []byte)sealedRelayReply{
  out,e:=s.handle(wire);if e!=nil{t.Fatal(e)}
  raw,e:=openRelay(s.outbound,s.aad(),out);if e!=nil{t.Fatal(e)}
  var reply sealedRelayReply;if e=json.Unmarshal(raw,&reply);e!=nil{t.Fatal(e)};return reply
 }
 activate:=req("activate","2",1)
 corrupted:=append([]byte(nil),activate...);corrupted[len(corrupted)-1]^=1
 if _,e=s.handle(corrupted);e==nil{t.Fatal("tampered ciphertext")}
 other,e:=newSealedBoardRelay(m,id,token,boot,strings.Repeat("b",48),[]byte(strings.Repeat("k",32)));if e!=nil{t.Fatal(e)}
 if _,e=other.handle(activate);e==nil{t.Fatal("wrong session")}
 if _,e=newSealedBoardRelay(m,id,strings.Repeat("c",64),boot,strings.Repeat("a",48),[]byte(strings.Repeat("k",32)));e==nil{t.Fatal("wrong token")}
 if v:=decode(activate);v.Status!="ok"||v.Fence==nil||v.Fence.Epoch!=2{t.Fatal(v)}
 if v:=decode(activate);v.Status!="ok"||v.Fence==nil||v.Fence.Epoch!=2{t.Fatal("activation not idempotent",v)}
 if v:=decode(req("state","3",2));v.Status!="ok"||v.State==nil||v.State.Phase!="idle"{t.Fatal(v)}
 if _,e=m.activateBoardTransport(id,token,boot,"usb",strings.Repeat("4",48),2);e!=nil{t.Fatal(e)}
 if v:=decode(activate);v.Status!="denied"||v.Fence!=nil{t.Fatal("old activation accepted",v)}
 if v:=decode(req("state","5",2));v.Status!="denied"||v.State!=nil{t.Fatal("old state accepted",v)}
 if _,e=s.handle(make([]byte,3000));e==nil{t.Fatal("oversized accepted")}
}
func TestSealedRelayStrictAllowlist(t *testing.T){
 id:=strings.Repeat("a",48)
 for _,raw:=range []string{
  `{"kind":"state","id":"`+id+`","epoch":2,"roster":[]}`,
  `{"kind":"state","id":"`+id+`","epoch":2,"epoch":3}`,
  `{"kind":"activate","id":"`+id+`","epoch":null}`,
  `{"kind":"open","id":"`+id+`","epoch":2}`,
  `{"kind":"state","id":"`+id+`","epoch":2,"qr":"x"}`,
 }{if _,e:=parseSealedRelay([]byte(raw));e==nil{t.Fatal("accepted unexpected field/kind")}}
}
func TestSealedRelayRealRoomReceipt(t *testing.T){
 m,_,_,_,_,_,_,_:=newControlFixture(t,func(q controlRequest)testControlReply{return testControlReply{"ok",json.RawMessage(`{"schema":1,"games":["puzzle-bubble"],"modes":{"individual":true},"maxSeats":30,"maxClasses":2,"maxRounds":1,"formats":["single"]}`),false}})
 id:=strings.Repeat("a",48);code,e:=m.startBoardPairing("class-a","Synthetic Class");if e!=nil{t.Fatal(e)}
 rid,claim,e:=m.requestBoardPairing(code,id);if e!=nil{t.Fatal(e)}
 if e=m.approveBoardPairing(rid,id,"class-a");e!=nil{t.Fatal(e)}
 token,_,e:=m.claimBoardPairing(rid,claim);if e!=nil{t.Fatal(e)}
 boot:=m.boardBoot
 if _,e=m.activateBoardTransport(id,token,boot,"usb",strings.Repeat("1",48),0);e!=nil{t.Fatal(e)}
 cmd:=strings.Repeat("c",48)
 if e=m.withBoardTransport(id,token,boot,"usb",1,func()error{_,e:=m.openPrivateBoardRoom(id,token,boardOpen{cmd,m.revision,boundGame,"individual","private",2,30000,nil});return e});e!=nil{t.Fatal(e)}
 s,e:=newSealedBoardRelay(m,id,token,boot,strings.Repeat("b",48),[]byte(strings.Repeat("k",32)));if e!=nil{t.Fatal(e)}
 epoch:=uint64(1)
 round:=func(q sealedRelayRequest)sealedRelayReply{
  raw,_:=json.Marshal(q);w,e:=sealRelay(s.inbound,s.aad(),raw);if e!=nil{t.Fatal(e)}
  v,e:=s.handle(w);if e!=nil{t.Fatal(e)}
  plain,e:=openRelay(s.outbound,s.aad(),v);if e!=nil{t.Fatal(e)}
  var reply sealedRelayReply;if e=json.Unmarshal(plain,&reply);e!=nil{t.Fatal(e)};return reply
 }
 if v:=round(sealedRelayRequest{Kind:"activate",ID:strings.Repeat("2",48),Epoch:&epoch});v.Status!="ok"{t.Fatal(v)}
 epoch=2
 state:=round(sealedRelayRequest{Kind:"state",ID:strings.Repeat("3",48),Epoch:&epoch})
 if state.State==nil||state.State.Phase!="reserved"||state.State.RoomID==""{t.Fatal(state)}
 receipt:=round(sealedRelayRequest{Kind:"receipt",ID:strings.Repeat("4",48),Epoch:&epoch,Command:cmd})
 if receipt.Receipt["state"]!="committed"||receipt.Receipt["roomId"]!=state.State.RoomID{t.Fatal(receipt)}
 if _,e=m.activateBoardTransport(id,token,boot,"usb",strings.Repeat("5",48),2);e!=nil{t.Fatal(e)}
 if v:=round(sealedRelayRequest{Kind:"receipt",ID:strings.Repeat("6",48),Epoch:&epoch,Command:cmd});v.Status!="denied"||v.Receipt!=nil{t.Fatal(v)}
 if len(m.data.Rooms)!=1||len(m.data.BoardReceipts)!=1{t.Fatal("unexpected mutation")}
}
