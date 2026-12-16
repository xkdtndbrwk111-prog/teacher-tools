package main

import (
 "errors"
 "sync"
)

// Candidate-only trusted outcome proof. An external authority must establish
// the original host is fenced (cannot continue or produce a later result) and
// the outcome is conclusive. A timeout, lost heartbeat, new boot, or client
// report is NOT such proof. No public route or automatic inference.
type studentAbortProof struct {
 EvidenceID string `json:"evidenceId"`
 EvidenceDigest string `json:"evidenceDigest"`
 MatchID string `json:"matchId"`
 TxID string `json:"txId"`
 HostBoot string `json:"hostBoot"`
 HostEpoch string `json:"hostEpoch"`
 GameSessionID string `json:"gameSessionId"`
 SetupDigest string `json:"setupDigest"`
 Outcome string `json:"outcome"`
}
type studentAbort struct{
 Proof studentAbortProof `json:"proof"`
 ReceiptID string `json:"receiptId,omitempty"`
 Status string `json:"status,omitempty"`
 Requalification *studentHostRequalification `json:"hostRequalification,omitempty"`
}
var errStudentAbortPending=errors.New("student abort pending")
func validStudentAbort(r Room,a studentAbort)bool{
 g:=r.StudentGate;p:=a.Proof
 if g==nil||g.Preparation==nil||g.ChargeIntent==nil||r.Binding==nil||g.SettlementIntent!=nil||g.Settlement!=nil||
 r.Complete||r.ResultID!=""||!r.Quarantined||!validID(p.EvidenceID)||!hex64(p.EvidenceDigest)||
 p.MatchID!=g.MatchID||p.TxID!=g.ChargeIntent.TxID||p.HostBoot!=r.ServerBoot||p.HostEpoch!=r.ServerEpoch||
 p.GameSessionID!=r.Binding.GameSessionID||p.SetupDigest!=r.Binding.SetupDigest{return false}
 if p.Outcome!="confirmed-fault"&&p.Outcome!="confirmed-not-started"||p.Outcome=="confirmed-not-started"&&r.Active{return false}
 if a.Requalification!=nil&&!validStudentHostRequalification(r,a,*a.Requalification){return false}
 if a.Status==""{return a.ReceiptID==""}
 return validID(a.ReceiptID)&&(a.Status=="refunded"||a.Status=="not-charged"&&g.Payment==nil)
}
func studentAborted(r Room)bool{return r.StudentGate!=nil&&r.StudentGate.Abort!=nil}

// Serialize against signed control mutations before persisting the fence.
// The verification port is invoked by the coordinator, not by student input.
func(m *Main) beginStudentAbort(id string,p studentAbortProof,verified bool)error{
 if !verified{return errStudentAbortPending}
 m.controlMu.Lock();defer m.controlMu.Unlock()
 return m.change(func(d *persisted)(bool,error){
  r,ok:=d.Rooms[id];if !ok||r.StudentGate==nil{return false,errStudentAbortPending}
  g:=*r.StudentGate
  if g.Abort!=nil{if g.Abort.Proof==p{return false,nil};return false,errStudentAbortPending}
  for _,x:=range d.Results{if x.Room==id{return false,errStudentAbortPending}}
  if p.Outcome=="confirmed-not-started"{
   for _,x:=range d.ControlReceipts{if x.Room==id&&x.Action=="prepare"&&x.Status=="ok"{return false,errStudentAbortPending}}
  }
  r.Quarantined=true;r.QuarantineReason="student-abort-awaiting-host-cleanup"
  a:=studentAbort{Proof:p}
  if !validStudentAbort(r,a){return false,errStudentAbortPending}
  g.Abort=&a;r.StudentGate=&g;d.Rooms[id]=r;return true,nil
 })
}
func(m *Main) confirmStudentAbort(id string,p studentAbortProof,v studentBoardCharge)error{
 return m.change(func(d *persisted)(bool,error){
  r,ok:=d.Rooms[id];if !ok||!studentAborted(r){return false,errStudentAbortPending}
  g:=*r.StudentGate;a:=*g.Abort;c:=g.ChargeIntent
  if a.Proof!=p||!validID(v.ReceiptID)||v.TxID!=c.TxID||v.MatchID!=g.MatchID||v.RosterDigest!=g.Preparation.RosterDigest||
   v.PolicyRevision!=g.Preparation.PolicyRevision||v.Participants!=r.Seats||v.Fee!=c.Fee{return false,errStudentAbortPending}
  if a.Status!=""{if a.Status==v.State&&a.ReceiptID==v.ReceiptID{return false,nil};return false,errStudentAbortPending}
  a.Status=v.State;a.ReceiptID=v.ReceiptID
  if !validStudentAbort(r,a){return false,errStudentAbortPending}
  for _,other:=range d.Rooms{if other.ID==id||other.StudentGate==nil{continue};o:=other.StudentGate
   if o.Abort!=nil&&o.Abort.ReceiptID==a.ReceiptID||o.Settlement!=nil&&o.Settlement.ReceiptID==a.ReceiptID{return false,errStudentAbortPending}}
  g.Abort=&a;r.StudentGate=&g;d.Rooms[id]=r;return true,nil
 })
}
type studentAbortCoordinator struct{
 mu sync.Mutex
 m *Main
 verify func(Room,studentAbortProof)bool
 // Same transaction/outcome, idempotent terminal adapter; no debit operation.
 settle func(Room,studentAbortProof)(studentBoardCharge,error)
 // Financial receipt permits lobby cleanup, never host release.
 closeLobby func(Room)error
}
func(s *studentAbortCoordinator) advance(id string,p studentAbortProof)(string,error){
 s.mu.Lock();defer s.mu.Unlock()
 if s.m==nil||s.verify==nil||s.settle==nil{return "pending",errStudentAbortPending}
 m:=s.m;r,ok:=m.studentStartSnapshot(id);if !ok{return "pending",errStudentAbortPending}
 if !studentAborted(r){
  if !s.verify(r,p)||m.beginStudentAbort(id,p,true)!=nil{return "pending",errStudentAbortPending}
 }
 r,ok=m.studentStartSnapshot(id);if !ok||!studentAborted(r)||r.StudentGate.Abort.Proof!=p{return "pending",errStudentAbortPending}
 if r.StudentGate.Abort.Status==""{
  v,e:=s.settle(r,p);if e!=nil||m.confirmStudentAbort(id,p,v)!=nil{return "pending",errStudentAbortPending}
 }
 r,ok=m.studentStartSnapshot(id)
 if !ok||!studentAborted(r)||!validStudentAbort(r,*r.StudentGate.Abort)||r.StudentGate.Abort.Proof!=p||r.StudentGate.Abort.Status==""{return "pending",errStudentAbortPending}
 // Retry only cleanup after durable terminal receipt. Financial terminal
 // state is NOT host release; the host stays quarantined.
 if s.closeLobby!=nil&&s.closeLobby(r)!=nil{return "pending",errStudentAbortPending}
 return r.StudentGate.Abort.Status,nil
}
