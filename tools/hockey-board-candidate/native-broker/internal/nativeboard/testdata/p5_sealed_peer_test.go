package main

import("bufio";"encoding/base64";"encoding/json";"fmt";"os";"strings";"testing")

// Test-only stdio bridge; copied to the pinned P5 checkout only in CI.
// No TCP listener, real credential, classroom data or production relay.
func TestNativeSealedPeer(t *testing.T){
 m,_,_,_,_,_,_,_:=newControlFixture(t,func(q controlRequest)testControlReply{return testControlReply{"ok",json.RawMessage(`{"schema":1,"games":["puzzle-bubble"],"modes":{"individual":true},"maxSeats":30,"maxClasses":2,"maxRounds":1,"formats":["single"]}`),false}})
 id:=strings.Repeat("a",48);code,e:=m.startBoardPairing("class-a","Synthetic");if e!=nil{t.Fatal(e)}
 rid,claim,e:=m.requestBoardPairing(code,id);if e!=nil{t.Fatal(e)}
 if e=m.approveBoardPairing(rid,id,"class-a");e!=nil{t.Fatal(e)}
 token,_,e:=m.claimBoardPairing(rid,claim);if e!=nil{t.Fatal(e)}
 boot,session,cmd:=m.boardBoot,strings.Repeat("b",48),strings.Repeat("c",48)
 if _,e=m.activateBoardTransport(id,token,boot,"usb",strings.Repeat("1",48),0);e!=nil{t.Fatal(e)}
 var room string
 if e=m.withBoardTransport(id,token,boot,"usb",1,func()error{v,e:=m.openPrivateBoardRoom(id,token,boardOpen{cmd,m.revision,boundGame,"individual","private",2,30000,nil});if e==nil{room=v["roomId"].(string)};return e});e!=nil{t.Fatal(e)}
 s,e:=newSealedBoardRelay(m,id,token,boot,session,[]byte(strings.Repeat("k",32)));if e!=nil{t.Fatal(e)}
 hello,_:=json.Marshal(map[string]string{"Boot":boot,"Board":id,"Token":token,"Session":session,"Room":room,"Command":cmd});fmt.Println(string(hello))
 scanner:=bufio.NewScanner(os.Stdin)
 for scanner.Scan(){
  if scanner.Text()=="return-usb"{if _,e=m.activateBoardTransport(id,token,boot,"usb",strings.Repeat("3",48),2);e!=nil{t.Fatal(e)};fmt.Println("usb-ok");continue}
  wire,e:=base64.StdEncoding.DecodeString(scanner.Text());if e!=nil{t.Fatal(e)}
  out,e:=s.handle(wire);if e!=nil{t.Fatal(e)};fmt.Println(base64.StdEncoding.EncodeToString(out))
 }
 if e=scanner.Err();e!=nil{t.Fatal(e)}
 if len(m.data.Rooms)!=1||len(m.data.BoardReceipts)!=1{t.Fatal("duplicate durable record")}
}
