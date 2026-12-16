package main

import(
 "encoding/json"
 "fmt"
 "strings"
 "sync/atomic"
 "testing"
)
func TestStudentMatchStarterFences(t *testing.T){
 for _,lost:=range []bool{false,true}{t.Run(fmt.Sprintf("lost-host-%t",lost),func(t *testing.T){
  connected:=atomic.Int32{};connected.Store(1)
  prepares:=atomic.Int32{}
  m,path,cfg,addr,room:=setupPreparationControl(t,func(q controlRequest)testControlReply{
   switch q.Action{
   case "status":
    raw,_:=json.Marshal(map[string]any{"hostBoot":strings.Repeat("a",48),"sessionId":strings.Repeat("5",48),"reservation":map[string]string{"reservationId":strings.Repeat("3",48),"setupDigest":strings.Repeat("6",64)},"phase":"waiting","round":1,"startAt":nil,"admissionOpen":true,"joined":2,"connected":connected.Load()})
    return testControlReply{"ok",raw,false}
   case "prepare":
    prepares.Add(1);return testControlReply{"ok",json.RawMessage(`{"round":1,"phase":"playing","startAt":null}`),lost}
   default:return testControlReply{"rejected",json.RawMessage(`{}`),false}
   }
  })
  now:=m.now().UnixMilli();if e:=m.prepareStudentAdmission(room,4,"policy1",now+60000,true);e!=nil{t.Fatal(e)}
  for _,x:=range []string{"1","2"}{if e:=m.recordStudentConsent(room,prepPrincipal("s"+x),"a"+x,"r"+x,4,true);e!=nil{t.Fatal(e)}}
  plan:=studentStartPlan{Fee:3,WarningAt:now+20000,StopAt:now+50000,StartBy:now+10000}
  dispatches,reads:=0,0;fresh:=true;staleAfterCharge:=true;badReceipt:=true
  s:=&studentMatchStarter{m:m,fresh:func(Room,studentStartPlan)bool{return fresh},charge:func(r Room,c studentChargeIntent,dispatch bool)(studentBoardCharge,error){
   if dispatch{dispatches++}else{reads++}
   v:=studentBoardCharge{State:"committed",MatchID:r.StudentGate.MatchID,TxID:c.TxID,ReceiptID:"receipt1",RosterDigest:r.StudentGate.Admission.RosterDigest,PolicyRevision:"policy1",Participants:2,Fee:c.Fee}
   if badReceipt{v.TxID="wrong";badReceipt=false;return v,nil}
   if staleAfterCharge{fresh=false;staleAfterCharge=false}
   return v,nil
  }}
  if v,e:=s.advance(room,plan);e==nil||v!="pending"||dispatches!=0{t.Fatal("not all connected",v,e)}
  connected.Store(2)
  if v,e:=s.advance(room,plan);e==nil||v!="pending"||dispatches!=1||prepares.Load()!=0{t.Fatal("wrong receipt",v,e)}
  if v,e:=s.advance(room,plan);e==nil||v!="pending"||reads!=1||prepares.Load()!=0{t.Fatal("policy stale after debit",v,e)}
  fresh=true
  v,e:=s.advance(room,plan);if lost{if e==nil||v!="pending"{t.Fatal("unknown host outcome",v,e)}}else if e!=nil||v!="started"{t.Fatal("valid start",v,e)}
  if dispatches!=1||reads!=2||prepares.Load()!=1{t.Fatal("dispatch counts",dispatches,reads,prepares.Load())}
  m,e=openMain(path,cfg);if e!=nil{t.Fatal(e)};if e=m.discover("s1",addr);e!=nil{t.Fatal(e)};s.m=m
  v,e=s.advance(room,plan);if lost{if e==nil||v!="pending"{t.Fatal("unknown promoted",v,e)}}else if e!=nil||v!="started"{t.Fatal("reopen started",v,e)}
  if dispatches!=1||reads!=2||prepares.Load()!=1{t.Fatal("replayed mutation",dispatches,reads,prepares.Load())}
 })}
}
