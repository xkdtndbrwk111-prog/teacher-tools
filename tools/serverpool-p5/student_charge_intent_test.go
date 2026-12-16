package main

import (
 "encoding/json"
 "testing"
)

func TestStudentChargeIntentAllSeatAndReadOnlyRecovery(t *testing.T){
 for _,fee:=range []int{3,0}{t.Run(map[int]string{3:"paid",0:"zero"}[fee],func(t *testing.T){
  m,path,cfg,addr,room:=setupPreparation(t);now:=m.now().UnixMilli();expires:=now+60000
  if e:=m.prepareStudentAdmission(room,4,"policy1",expires,true);e!=nil{t.Fatal(e)}
  start,warning,stop:=now+10000,now+20000,now+50000
  begin:=func()(studentChargeIntent,bool,error){return m.beginStudentCharge(room,4,"policy1",fee,warning,stop,start,true)}
  if _,ok,e:=begin();e==nil||ok{t.Fatal("charge without consent")}
  if e:=m.recordStudentConsent(room,prepPrincipal("s2"),"a1","bad",4,true);e==nil{t.Fatal("foreign attempt")}
  if e:=m.recordStudentConsent(room,prepPrincipal("s1"),"a1","r1",3,true);e==nil{t.Fatal("stale revision")}
  if e:=m.recordStudentConsent(room,prepPrincipal("s1"),"a1","r1",4,true);e!=nil{t.Fatal(e)}
  if e:=m.recordStudentConsent(room,prepPrincipal("s1"),"a1","r1",4,true);e!=nil{t.Fatal("same consent",e)}
  if e:=m.recordStudentConsent(room,prepPrincipal("s1"),"a1","changed",4,true);e==nil{t.Fatal("consent conflict")}
  if _,ok,e:=begin();e==nil||ok{t.Fatal("charge with partial consent")}
  if e:=m.recordStudentConsent(room,prepPrincipal("s2"),"a2","r2",4,true);e!=nil{t.Fatal(e)}
  tx,ok,e:=begin();if e!=nil||!ok{t.Fatal("first dispatch",e)}
  if m.cancelStudentPreparation(room,true)==nil{t.Fatal("cancelled unknown charge")}
  if _,e=m.controlPrepare(room,json.RawMessage(`{"delayMs":0}`));e==nil{t.Fatal("intent is not payment")}
  l:=ledgerFixture{t.TempDir()};var init map[string]any
  l.call(t,"init",map[string]any{"n":2,"fee":fee,"matchId":"match1","txId":tx.TxID},&init)
  v:=l.proof(t,"charge",nil);if v.State!="committed"||v.TxID!=tx.TxID{t.Fatal(v)}
  // Simulate reply loss before P5 receipt confirmation.
  m,e=openMain(path,cfg);if e!=nil{t.Fatal(e)};if e=m.discover("s1",addr);e!=nil{t.Fatal(e)}
  same,dispatch,e:=begin();if e!=nil||dispatch||same!=tx{t.Fatal("replayed debit",e)}
  got:=l.proof(t,"charge",map[string]any{"readOnly":true});if got!=v{t.Fatal("receipt changed",got)}
  p:=fixtureStudentPayment(m,room,"match1");p.TxID=got.TxID;p.ReceiptID=got.ReceiptID;p.RosterDigest=got.RosterDigest;p.Fee=fee;p.StartBy=start;p.StopAt=stop
  bad:=p;bad.TxID="wrong";if m.confirmStudentPayment(room,bad,true)==nil{t.Fatal("wrong tx")}
  bad=p;bad.Fee++;if m.confirmStudentPayment(room,bad,true)==nil{t.Fatal("wrong fee")}
  if e=m.confirmStudentPayment(room,p,true);e!=nil{t.Fatal(e)}
  debits:=2;if fee==0{debits=0}
  l.balance(t,2,40-fee,40-fee,debits,0)
 })}
}
func TestStudentChargeIntentNeverDispatchAfterUnknown(t *testing.T){
 m,path,cfg,addr,room:=setupPreparation(t);now:=m.now().UnixMilli()
 if e:=m.prepareStudentAdmission(room,4,"policy1",now+60000,true);e!=nil{t.Fatal(e)}
 for _,x:=range []string{"1","2"}{if e:=m.recordStudentConsent(room,prepPrincipal("s"+x),"a"+x,"r"+x,4,true);e!=nil{t.Fatal(e)}}
 tx,ok,e:=m.beginStudentCharge(room,4,"policy1",3,now+20000,now+50000,now+10000,true);if e!=nil||!ok{t.Fatal(e)}
 l:=ledgerFixture{t.TempDir()};var init map[string]any
 l.call(t,"init",map[string]any{"n":2,"fee":3,"matchId":"match1","txId":tx.TxID},&init)
 // Crash before any worker call. Reopen P5 and use read-only query.
 m,e=openMain(path,cfg);if e!=nil{t.Fatal(e)};if e=m.discover("s1",addr);e!=nil{t.Fatal(e)}
 again,ok,e:=m.beginStudentCharge(room,4,"policy1",3,now+20000,now+50000,now+10000,true);if e!=nil||ok||again!=tx{t.Fatal("re-dispatch",e)}
 if v:=l.proof(t,"charge",map[string]any{"readOnly":true});v.State=="committed"{t.Fatal("read mutated ledger")}
 l.balance(t,2,40,40,0,0)
 if _,e=m.controlPrepare(room,json.RawMessage(`{"delayMs":0}`));e==nil{t.Fatal("unknown charge started")}
}
