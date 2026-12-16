package main

import (
 "encoding/json"
 "strings"
 "testing"
)
func TestStudentAbortTerminalRecovery(t *testing.T){
 for _,paid:=range []bool{true,false}{t.Run(map[bool]string{true:"refunded",false:"not-charged"}[paid],func(t *testing.T){
  m,path,cfg,addr,room:=setupPreparation(t);now:=m.now().UnixMilli()
  if e:=m.prepareStudentAdmission(room,4,"policy1",now+60000,true);e!=nil{t.Fatal(e)}
  for _,x:=range []string{"1","2"}{if e:=m.recordStudentConsent(room,prepPrincipal("s"+x),"a"+x,"r"+x,4,true);e!=nil{t.Fatal(e)}}
  tx,dispatch,e:=m.beginStudentCharge(room,4,"policy1",3,now+20000,now+50000,now+10000,true);if e!=nil||!dispatch{t.Fatal(e)}
  l:=ledgerFixture{t.TempDir()};var init map[string]any
  l.call(t,"init",map[string]any{"n":2,"fee":3,"matchId":"match1","txId":tx.TxID},&init)
  if paid{v:=l.proof(t,"charge",nil);if v.State!="committed"{t.Fatal(v)};l.balance(t,2,37,37,2,0)}
  r:=m.data.Rooms[room]
  p:=studentAbortProof{EvidenceID:"fixture-proof",EvidenceDigest:strings.Repeat("a",64),MatchID:"match1",TxID:tx.TxID,HostBoot:r.ServerBoot,HostEpoch:r.ServerEpoch,GameSessionID:r.Binding.GameSessionID,SetupDigest:r.Binding.SetupDigest,Outcome:"confirmed-not-started"}
  verified:=false;calls,closes:=0,0;var first ledgerProof
  s:=&studentAbortCoordinator{m:m,verify:func(Room,studentAbortProof)bool{return verified},settle:func(_ Room,p studentAbortProof)(studentBoardCharge,error){
   calls++;v:=l.proof(t,"settle",map[string]any{"outcome":p.Outcome})
   if calls==1{first=v;return studentBoardCharge{},errStudentAbortPending}
   if v!=first{t.Fatal("terminal changed",v)}
   out:=studentBoardCharge{State:v.State,MatchID:v.MatchID,TxID:v.TxID,ReceiptID:v.ReceiptID,RosterDigest:v.RosterDigest,PolicyRevision:v.PolicyRevision,Participants:v.Participants,Fee:v.Fee}
   if calls==2{out.TxID="wrong"}
   return out,nil
  },closeLobby:func(r Room)error{
   closes++;if !studentAborted(r)||r.StudentGate.Abort.Status==""||!r.Quarantined{t.Fatal("premature cleanup")}
   if closes==1{return errPreparation};return nil
  }}
  if v,e:=s.advance(room,p);e==nil||v!="pending"||calls!=0{t.Fatal("unverified proof",v,e)}
  verified=true;bad:=p;bad.HostEpoch="other"
  if v,e:=s.advance(room,bad);e==nil||v!="pending"||calls!=0{t.Fatal("wrong epoch",v,e)}
  if v,e:=s.advance(room,p);e==nil||v!="pending"||calls!=1{t.Fatal("lost terminal reply",v,e)}
  if _,_,e=m.beginStudentCharge(room,4,"policy1",3,now+20000,now+50000,now+10000,true);e==nil{t.Fatal("new debit after abort")}
  if _,e=m.controlPrepare(room,json.RawMessage(`{"delayMs":0}`));e==nil{t.Fatal("start after abort")}
  m,e=openMain(path,cfg);if e!=nil{t.Fatal(e)};if e=m.discover("s1",addr);e!=nil{t.Fatal(e)};s.m=m
  if v,e:=s.advance(room,p);e==nil||v!="pending"||calls!=2{t.Fatal("wrong receipt",v,e)}
  want:="not-charged";debits,credits:=0,0;if paid{want="refunded";debits,credits=2,2}
  if v,e:=s.advance(room,p);e==nil||v!="pending"||calls!=3||closes!=1{t.Fatal("cleanup failure",v,e,calls,closes)}
  m,e=openMain(path,cfg);if e!=nil{t.Fatal(e)};s.m=m
  if v,e:=s.advance(room,p);e!=nil||v!=want||calls!=3||closes!=2{t.Fatal("recover terminal",v,e,calls,closes)}
  if v,e:=s.advance(room,p);e!=nil||v!=want||calls!=3||closes!=3{t.Fatal("duplicate terminal",v,e)}
  bad=p;bad.Outcome="confirmed-fault";if _,e:=s.advance(room,bad);e==nil{t.Fatal("changed outcome")}
  if !m.data.Rooms[room].Quarantined||m.eligibleLocked("s1"){t.Fatal("unsafe host release")}
  if e=m.releaseQuarantine(room);e==nil{t.Fatal("release without cleanup")}
  // Even a late debit attempt cannot override the terminal adapter record.
  if v:=l.proof(t,"charge",nil);v.State!=want{t.Fatal("late debit",v)}
  l.balance(t,2,40,40,debits,credits)
 })}
}
func TestStudentAbortConfirmedFaultAndResultConflict(t *testing.T){
 for _,finished:=range []bool{false,true}{t.Run(map[bool]string{true:"normal-result-wins",false:"confirmed-fault"}[finished],func(t *testing.T){
  m,_,_,_,room:=setupPreparationControl(t,func(q controlRequest)testControlReply{
   switch q.Action{
   case "status":
    raw,_:=json.Marshal(map[string]any{"hostBoot":strings.Repeat("a",48),"sessionId":strings.Repeat("5",48),"reservation":map[string]string{"reservationId":strings.Repeat("3",48),"setupDigest":strings.Repeat("6",64)},"phase":"waiting","round":1,"startAt":nil,"admissionOpen":true,"joined":2,"connected":2})
    return testControlReply{"ok",raw,false}
   case "prepare":return testControlReply{"ok",json.RawMessage(`{"round":1,"phase":"playing","startAt":null}`),false}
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
   v:=l.proof(t,"charge",nil);return studentBoardCharge{State:v.State,MatchID:v.MatchID,TxID:v.TxID,ReceiptID:v.ReceiptID,RosterDigest:v.RosterDigest,PolicyRevision:v.PolicyRevision,Participants:v.Participants,Fee:v.Fee},nil
  }}
  if _,e:=starter.advance(room,plan);e!=nil{t.Fatal(e)}
  r:=m.data.Rooms[room]
  p:=studentAbortProof{EvidenceID:"fixture-fault",EvidenceDigest:strings.Repeat("b",64),MatchID:"match1",TxID:r.StudentGate.ChargeIntent.TxID,HostBoot:r.ServerBoot,HostEpoch:r.ServerEpoch,GameSessionID:r.Binding.GameSessionID,SetupDigest:r.Binding.SetupDigest,Outcome:"confirmed-fault"}
  if finished{putLedgerResult(t,m,room);if e:=m.beginStudentAbort(room,p,true);e==nil{t.Fatal("normal result overridden")};return}
  bad:=p;bad.Outcome="confirmed-not-started";if e:=m.beginStudentAbort(room,bad,true);e==nil{t.Fatal("started match classified not started")}
  s:=&studentAbortCoordinator{m:m,verify:func(Room,studentAbortProof)bool{return true},settle:func(_ Room,p studentAbortProof)(studentBoardCharge,error){
   v:=l.proof(t,"settle",map[string]any{"outcome":p.Outcome})
   return studentBoardCharge{State:v.State,MatchID:v.MatchID,TxID:v.TxID,ReceiptID:v.ReceiptID,RosterDigest:v.RosterDigest,PolicyRevision:v.PolicyRevision,Participants:v.Participants,Fee:v.Fee},nil
  }}
  if v,e:=s.advance(room,p);e!=nil||v!="refunded"{t.Fatal(v,e)}
  if _,e:=starter.advance(room,plan);e==nil{t.Fatal("started after abort")}
  if _,e:=m.beginStudentSettlement(room);e==nil{t.Fatal("normal settlement after abort")}
  l.balance(t,2,40,40,2,2)
  if !m.data.Rooms[room].Quarantined{t.Fatal("faulty host released")}
 })}
}
