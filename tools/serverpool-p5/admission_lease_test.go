package main
import("testing";"strings";"net/http/httptest";"time";"encoding/json")
func TestAdmissionLeaseFailClosed(t *testing.T){
 m,_,_,path,cfg,_,_,_:=newControlFixture(t,func(q controlRequest)testControlReply{
  return testControlReply{"ok",json.RawMessage(`{"schema":1,"games":["puzzle-bubble"],"modes":{"individual":true},"maxSeats":22,"maxClasses":1,"maxRounds":1,"formats":["single"]}`),false}
 })
 now:=time.Now();m.now=func()time.Time{return now};m.admissionRequired=true
 board:=strings.Repeat("a",48);code,e:=m.startBoardPairing("class-1","시험반");if e!=nil{t.Fatal(e)}
 rid,claim,e:=m.requestBoardPairing(code,board);if e!=nil{t.Fatal(e)}
 if e=m.approveBoardPairing(rid,board,"class-1");e!=nil{t.Fatal(e)}
 tok,_,e:=m.claimBoardPairing(rid,claim);if e!=nil{t.Fatal(e)}
 q:=boardOpen{strings.Repeat("b",48),m.revision,boundGame,"individual","private",2,30000,nil}
 call:=func(path,body,token,origin string)int{r:=httptest.NewRequest("POST",path,strings.NewReader(body));r.Header.Set("Content-Type","application/json");r.Header.Set("Authorization","Bearer "+token);if origin!=""{r.Header.Set("Origin",origin)};w:=httptest.NewRecorder();m.handler().ServeHTTP(w,r);return w.Code}
 checkProjection:=func(want bool){t.Helper();v,e:=m.boardCurrent(board,tok);if e!=nil||v["admissionOpen"]!=want{t.Fatalf("admission projection %v %v",v["admissionOpen"],e)}}
 checkProjection(false)
 if _,e=m.openPrivateBoardRoom(board,tok,q);e==nil{t.Fatal("startup open")}
 if call("/v1/admission/renew","{}","wrong","")!=403||call("/v1/admission/renew","{}",cfg.AdminToken,"https://bad")!=403||call("/v1/admission/renew",`{"bad":true}`,cfg.AdminToken,"")!=400{t.Fatal("unauthorized lease")}
 if call("/v1/admission/renew","{}",cfg.AdminToken,"")!=200||!m.admissionAllowed(){t.Fatal("renew")}
 checkProjection(true)
 now=now.Add(admissionTTL);if m.admissionAllowed(){t.Fatal("expired permission")}
 checkProjection(false)
 if _,e=m.openPrivateBoardRoom(board,tok,q);e==nil{t.Fatal("expired open")}
 // The mock host authenticates against real time. Restore the real clock
 // before exercising the actual signed capabilities exchange.
 m.now=time.Now
 if call("/v1/admission/renew","{}",cfg.AdminToken,"")!=200{t.Fatal("renew again")}
 out,e:=m.openPrivateBoardRoom(board,tok,q);if e!=nil{t.Fatal(e)}
 room:=out["roomId"].(string)
 if call("/v1/admission/close","{}",cfg.AdminToken,"")!=200||m.admissionAllowed(){t.Fatal("close")}
 checkProjection(false)
 if _,e=m.openPrivateBoardRoom(board,tok,q);e!=nil{t.Fatal("committed receipt blocked",e)}
 if _,e=m.boardRoomCommand(board,tok,"setup",boardRoomCommand{strings.Repeat("c",48),m.revision,room});e==nil{t.Fatal("setup admitted")}
 if _,e=m.gameMutation("s1",room,"prepare",json.RawMessage(`{}`));e==nil{t.Fatal("prepare admitted")}
 if len(m.data.ControlReceipts)!=0{t.Fatal("blocked prepare made receipt")}
 if _,e=m.gameMutation("s1",room,"resultAck",json.RawMessage(`{}`));e!=nil{t.Fatal("result ACK path fenced",e)}
 if _,e=m.boardCurrent(board,tok);e!=nil{t.Fatal("reads blocked",e)}
 n,e:=openMain(path,cfg);if e!=nil{t.Fatal(e)};n.admissionRequired=true;if n.admissionAllowed(){t.Fatal("permission persisted")}
}
