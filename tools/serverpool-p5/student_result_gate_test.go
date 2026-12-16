package main

import(
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "strings"
 "testing"
)

func TestStudentResultRequiresSettlementAcrossP5Restart(t *testing.T){
 roomID:=strings.Repeat("3",48);prior:=strings.Repeat("4",48);session:=strings.Repeat("5",48);rules:=strings.Repeat("6",64)
 result:=json.RawMessage(`{"round":1,"reason":"time-limit","rows":[{"id":"p1"},{"id":"p2"}]}`)
 sum:=sha256.Sum256(result);digest:=hex.EncodeToString(sum[:]);rid:=controlResultID(session)
 record,_:=json.Marshal(map[string]any{"schema":1,"resultId":rid,"sessionId":session,"gameId":boundGame,"round":1,"rulesBuild":rules,"digest":digest,"result":result})
 calls,acks:=0,0
 reply:=func(q controlRequest)testControlReply{
  switch q.Action{
  case "prepare":return testControlReply{"ok",json.RawMessage(`{"round":1,"phase":"playing","startAt":null}`),false}
  case "results":calls++;p,_:=json.Marshal(map[string]string{"recordJson":string(record),"resultId":rid,"sessionId":session,"digest":digest});return testControlReply{"ok",p,false}
  case "resultAck":acks++;return testControlReply{"ok",json.RawMessage(`{"accepted":true}`),false}
  default:return testControlReply{"rejected",json.RawMessage(`{}`),false}
  }
 }
 m,_,_,path,cfg,addr,ident,_:=newControlFixture(t,reply)
 if e:=m.reserve(Room{ID:roomID,Server:"s1",Game:boundGame,Seats:2});e!=nil{t.Fatal(e)}
 if e:=m.markStudentResultGate(roomID,"match1");e!=nil{t.Fatal(e)}
 if e:=m.releasePending(roomID);e==nil{t.Fatal("student marker lost")}
 if m.data.Version!=3{t.Fatal("student state did not reject legacy format")}
 boot:=ident.Boot
 if e:=m.bindIntent(roomID,"s1",boot,prior,rules);e!=nil{t.Fatal(e)}
 if e:=m.bindGame(roomID,"s1",boot,session,rules);e!=nil{t.Fatal(e)}
 pay:=fixtureStudentPayment(m,roomID,"match1")
 if e:=m.confirmStudentPayment(roomID,pay,true);e!=nil{t.Fatal(e)}
 if _,e:=m.controlPrepare(roomID,json.RawMessage(`{"delayMs":0}`));e!=nil{t.Fatal(e)}
 ident.Boot=strings.Repeat("b",48)
 if e:=m.discover("s1",addr);e!=nil{t.Fatal(e)}
 m,e:=openMain(path,cfg);if e!=nil{t.Fatal(e)}
 m.heartbeatOnce()
 if calls!=1||acks!=0||!m.data.Rooms[roomID].Quarantined||m.data.Results[rid].Acked||m.eligibleLocked("s1"){t.Fatal("unsettled recovery escaped gate",calls,acks)}
 body,_:=json.Marshal(map[string]string{"resultId":rid,"digest":digest})
 if _,e=m.gameMutation("s1",roomID,"resultAck",body);e==nil||acks!=0{t.Fatal("direct ACK escaped gate")}
 proof:=studentSettlement{MatchID:"match1",ResultID:rid,ResultDigest:digest,ReceiptID:"receipt1",Status:"settled"}
 bad:=proof;bad.ResultDigest=strings.Repeat("a",64)
 if m.confirmStudentSettlement(roomID,bad,true)==nil||m.confirmStudentSettlement(roomID,proof,false)==nil{t.Fatal("invalid proof accepted")}
 if e=m.confirmStudentSettlement(roomID,proof,true);e!=nil{t.Fatal(e)}
 if e=m.confirmStudentSettlement(roomID,proof,true);e!=nil{t.Fatal(e)}
 bad=proof;bad.ReceiptID="receipt2"
 if m.confirmStudentSettlement(roomID,bad,true)==nil{t.Fatal("conflicting receipt accepted")}
 m,e=openMain(path,cfg);if e!=nil{t.Fatal(e)}
 m.heartbeatOnce()
 if acks!=1||!m.data.Results[rid].Acked||m.data.Rooms[roomID].Quarantined||!m.eligibleLocked("s1"){t.Fatal("settled result not released",acks)}
 m.recoverServerResults("s1")
 if acks!=1{t.Fatal("duplicate ACK")}
 if m.data.Version!=3{t.Fatal("student state downgraded")}
}
func TestStudentGateRejectsMalformedPersistedEvidence(t *testing.T){
 d:=persisted{Rooms:map[string]Room{"room":{ID:"room",Game:boundGame,StudentGate:&studentResultGate{MatchID:"match"}}},Results:map[string]Result{}}
 if !validStudentGates(d){t.Fatal("pending gate invalid")}
 d.Results["result"]=Result{ID:"result",Room:"room",Acked:true}
 if validStudentGates(d){t.Fatal("unsettled acknowledged result accepted")}
}
