package main

import (
 "errors"
 "sync"
)

// The normal-result settlement path is bound to the already verified P5
// result record. Student end hints, silence and elapsed time are not outcomes.
// The board port must be idempotent for the exact transaction and outcome;
// unlike debit, an identical settlement request can be retried.
type studentSettlementIntent struct{
 TxID string `json:"txId"`
 MatchID string `json:"matchId"`
 ResultID string `json:"resultId"`
 ResultDigest string `json:"resultDigest"`
 Outcome string `json:"outcome"`
}
func validStudentSettlementIntent(r Room,i studentSettlementIntent)bool{
 g:=r.StudentGate
 return g!=nil&&g.Abort==nil&&g.Preparation!=nil&&g.ChargeIntent!=nil&&g.Payment!=nil&&validStudentPayment(r,*g.Payment)&&
 r.Complete&&i.TxID==g.Payment.TxID&&i.MatchID==g.MatchID&&i.ResultID==r.ResultID&&hex64(i.ResultDigest)&&i.ResultDigest==r.ResultDigest&&i.Outcome=="normal"
}
func studentSettlementMatchesIntent(r Room,s studentSettlement)bool{
 g:=r.StudentGate
 if g.Preparation==nil{return s.TxID==""||g.Payment!=nil&&s.TxID==g.Payment.TxID}
 i:=g.SettlementIntent
 return i!=nil&&validStudentSettlementIntent(r,*i)&&s.TxID==i.TxID&&s.MatchID==i.MatchID&&s.ResultID==i.ResultID&&s.ResultDigest==i.ResultDigest
}
var errStudentSettlementPending=errors.New("student settlement pending")
func(m *Main) beginStudentSettlement(id string)(studentSettlementIntent,error){
 var out studentSettlementIntent
 e:=m.change(func(d *persisted)(bool,error){
  r,ok:=d.Rooms[id];if !ok||r.StudentGate==nil||r.StudentGate.Payment==nil{return false,errStudentSettlementPending}
  g:=*r.StudentGate
  x,ok:=d.Results[r.ResultID];if !ok||x.Room!=id||x.GameDigest!=r.ResultDigest||!validGameResult(r,x.ID,x.Payload){return false,errStudentSettlementPending}
  out=studentSettlementIntent{TxID:g.Payment.TxID,MatchID:g.MatchID,ResultID:x.ID,ResultDigest:x.GameDigest,Outcome:"normal"}
  if !validStudentSettlementIntent(r,out){return false,errStudentSettlementPending}
  if g.SettlementIntent!=nil{if *g.SettlementIntent!=out{return false,errStudentSettlementPending};return false,nil}
  if g.Settlement!=nil{return false,errStudentSettlementPending}
  g.SettlementIntent=&out;r.StudentGate=&g;d.Rooms[id]=r;return true,nil
 })
 if e!=nil{return studentSettlementIntent{},e};return out,nil
}

type studentMatchSettler struct{
 mu sync.Mutex
 m *Main
 settle func(Room,studentSettlementIntent)(studentBoardCharge,error)
 // Optional internal lobby cleanup only after durable ACK/release.
 // Failure leaves the completed result intact; retry never changes coins.
 closeLobby func(Room)error
}
func(s *studentMatchSettler) advance(id string)(string,error){
 s.mu.Lock();defer s.mu.Unlock()
 if s.m==nil||s.settle==nil{return "pending",errStudentSettlementPending}
 m:=s.m;r,ok:=m.studentStartSnapshot(id)
 if !ok||studentAborted(r)||r.StudentGate.Payment==nil{return "pending",errStudentSettlementPending}
 if !r.Complete{
  // This is a read/recovery of an authenticated host result, not a start.
  if !r.Active{return "pending",errStudentSettlementPending}
  m.recoverServerResults(r.Server)
 }
 i,e:=m.beginStudentSettlement(id);if e!=nil{return "pending",errStudentSettlementPending}
 r,ok=m.studentStartSnapshot(id);if !ok{return "pending",errStudentSettlementPending}
 if r.StudentGate.Settlement==nil{
  v,e:=s.settle(r,i)
  p:=r.StudentGate.Payment
  if e!=nil||v.State!="settled"||!validID(v.ReceiptID)||v.TxID!=i.TxID||v.MatchID!=i.MatchID||v.RosterDigest!=p.RosterDigest||v.PolicyRevision!=p.PolicyRevision||v.Participants!=p.Participants||v.Fee!=p.Fee{return "pending",errStudentSettlementPending}
  if e=m.confirmStudentSettlement(id,studentSettlement{TxID:i.TxID,MatchID:i.MatchID,ResultID:i.ResultID,ResultDigest:i.ResultDigest,ReceiptID:v.ReceiptID,Status:v.State},true);e!=nil{return "pending",errStudentSettlementPending}
 }
 // ACK already confirmed => no new host mutation. Pending ACK uses the same
 // command ID via the existing idempotent host receipt mechanism.
 if e=m.ackRecoveredResult(r.Server,id,i.ResultID);e!=nil{return "pending",errStudentSettlementPending}
 r,ok=m.studentStartSnapshot(id);if !ok||r.Quarantined||!r.Complete{return "pending",errStudentSettlementPending}
 if s.closeLobby!=nil&&s.closeLobby(r)!=nil{return "pending",errStudentSettlementPending}
 return "settled",nil
}
