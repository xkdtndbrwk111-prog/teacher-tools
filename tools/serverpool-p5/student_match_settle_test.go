package main

import (
 "encoding/json"
 "strings"
 "sync/atomic"
 "testing"
)
func TestStudentMatchSettlerResultAndRestart(t *testing.T){
 ack:=atomic.Int32{}
 m,path,cfg,addr,room:=setupPreparationControl(t,func(q controlRequest)testControlReply{
  switch q.Action{
  case "status":
   raw,_:=json.Marshal(map[string]any{"hostBoot":strings.Repeat("a",48),"sessionId":strings.Repeat("5",48),"reservation":map[string]string{"reservationId":strings.Repeat("3",48),"setupDigest":strings.Repeat("6",64)},"phase":"waiting","round":1,"startAt":nil,"admissionOpen":true,"joined":2,"connected":2})
   return testControlReply{"ok",raw,false}
  case "prepare":return testControlReply{"ok",json.RawMessage(`{"round":1,"phase":"playing","startAt":null}`),false}
  case "resultAck":return testControlReply{"ok",json.RawMessage(`{"accepted":true}`),ack.Add(1)==1}
  default:return testControlReply{"rejected",json.RawMessage(`{}`),false}
  }
 })
 now:=m.now().UnixMilli();if e:=m.prepareStudentAdmission(room,4,"policy1",now+60000,true);e!=nil{t.Fatal(e)}
 for _,x:=range []string{"1","2"}{if e:=m.recordStudentConsent(room,prepPrincipal("s"+x),"a"+x,"r"+x,4,true);e!=nil{t.Fatal(e)}}
 l:=ledgerFixture{t.TempDir()};var init map[string]any
 plan:=studentStartPlan{Fee:3,WarningAt:now+20000,StopAt:now+50000,StartBy:now+10000}
 starter:=&studentMatchStarter{m:m,fresh:func(Room,studentStartPlan)bool{return true},charge:func(_ Room,c studentChargeIntent,dispatch bool)(studentBoardCharge,error){
  if !dispatch{t.Fatal("unexpected read")}
  l.call(t,"init",map[string]any{"n":2,"fee":3,"matchId":"match1","txId":c.TxID},&init)
  v:=l.proof(t,"charge",nil)
  return studentBoardCharge{State:v.State,MatchID:v.MatchID,TxID:v.TxID,ReceiptID:v.ReceiptID,RosterDigest:v.RosterDigest,PolicyRevision:v.PolicyRevision,Participants:v.Participants,Fee:v.Fee},nil
 }}
 if _,e:=starter.advance(room,plan);e!=nil{t.Fatal(e)}
 calls,closes:=0,0;var first ledgerProof
 settler:=&studentMatchSettler{m:m,settle:func(_ Room,i studentSettlementIntent)(studentBoardCharge,error){
  calls++;v:=l.proof(t,"settle",map[string]any{"outcome":i.Outcome})
  if calls==1{first=v;return studentBoardCharge{},errStudentSettlementPending}
  if v!=first{t.Fatal("terminal changed")}
  out:=studentBoardCharge{State:v.State,MatchID:v.MatchID,TxID:v.TxID,ReceiptID:v.ReceiptID,RosterDigest:v.RosterDigest,PolicyRevision:v.PolicyRevision,Participants:v.Participants,Fee:v.Fee}
  if calls==2{out.TxID="other"}
  return out,nil
 },closeLobby:func(r Room)error{closes++;if !r.Complete||r.Quarantined||r.Active{t.Fatal("premature close")};return nil}}
 if v,e:=settler.advance(room);e==nil||v!="pending"||calls!=0||ack.Load()!=0{t.Fatal("no result settled",v,e)}
 rid,digest:=putLedgerResult(t,m,room)
 if e:=m.confirmStudentSettlement(room,studentSettlement{MatchID:"match1",ResultID:rid,ResultDigest:digest,ReceiptID:"forged",Status:"settled"},true);e==nil{t.Fatal("no durable settlement intent")}
 if v,e:=settler.advance(room);e==nil||v!="pending"||calls!=1||ack.Load()!=0{t.Fatal("lost reply",v,e)}
 m,e:=openMain(path,cfg);if e!=nil{t.Fatal(e)};if e=m.discover("s1",addr);e!=nil{t.Fatal(e)};settler.m=m
 if v,e:=settler.advance(room);e==nil||v!="pending"||calls!=2||ack.Load()!=0{t.Fatal("wrong transaction",v,e)}
 if v,e:=settler.advance(room);e==nil||v!="pending"||calls!=3||ack.Load()!=1||closes!=0{t.Fatal("lost ACK",v,e)}
 m,e=openMain(path,cfg);if e!=nil{t.Fatal(e)};if e=m.discover("s1",addr);e!=nil{t.Fatal(e)};settler.m=m
 if v,e:=settler.advance(room);e!=nil||v!="settled"||calls!=3||ack.Load()!=2||closes!=1{t.Fatal("recovered terminal",v,e,calls,ack.Load(),closes)}
 if v,e:=settler.advance(room);e!=nil||v!="settled"||calls!=3||ack.Load()!=2{t.Fatal("duplicate terminal",v,e)}
 l.balance(t,2,37,37,2,0)
 if !m.data.Results[rid].Acked||!m.eligibleLocked("s1"){t.Fatal("host not released")}
}
