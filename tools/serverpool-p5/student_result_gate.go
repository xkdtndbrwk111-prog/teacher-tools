package main

import (
 "encoding/json"
 "errors"
)

// Candidate-only marker. No external route may create or update it.
// Existing legacy teacher rooms have nil marker and keep the old ACK behavior.
// A student-marked room is never eligible for ACK until its exact stored
// result is matched to a durable settlement receipt.
type studentResultGate struct {
 MatchID string `json:"matchId"`
 PrebindCancel *studentPrebindCancel `json:"prebindCancel,omitempty"`
 Teacher *teacherOfferBinding `json:"teacher,omitempty"`
 TeacherStart *teacherStartApproval `json:"teacherStart,omitempty"`
 TeacherResult *teacherFreeReceipt `json:"teacherResult,omitempty"`
 TeacherAbort *teacherAbortReceipt `json:"teacherAbort,omitempty"`
 TeacherRequalification *studentHostRequalification `json:"teacherRequalification,omitempty"`
 Admission *scopedAdmission `json:"admission,omitempty"`
 Preparation *studentPreparation `json:"preparation,omitempty"`
 ChargeIntent *studentChargeIntent `json:"chargeIntent,omitempty"`
 Payment *studentPayment `json:"payment,omitempty"`
 Abort *studentAbort `json:"abort,omitempty"`
 SettlementIntent *studentSettlementIntent `json:"settlementIntent,omitempty"`
 Settlement *studentSettlement `json:"settlement,omitempty"`
}
type studentSettlement struct {
 TxID string `json:"txId,omitempty"`
 MatchID string `json:"matchId"`
 ResultID string `json:"resultId"`
 ResultDigest string `json:"resultDigest"`
 ReceiptID string `json:"receiptId"`
 Status string `json:"status"`
}
func validStudentSettlement(r Room,x Result,s studentSettlement)bool{
 return r.StudentGate!=nil&&validID(r.StudentGate.MatchID)&&studentSettlementMatchesIntent(r,s)&&s.MatchID==r.StudentGate.MatchID&&validID(s.ReceiptID)&&s.Status=="settled"&&
 r.Complete&&r.ResultID==x.ID&&x.Room==r.ID&&s.ResultID==x.ID&&hex64(s.ResultDigest)&&s.ResultDigest==x.GameDigest&&s.ResultDigest==r.ResultDigest
}
func studentACKAllowed(d persisted,r Room,resultID,digest string)bool{
 if r.StudentGate==nil{return true}
 x,ok:=d.Results[resultID]
 if r.StudentGate.Teacher!=nil{return ok&&r.StudentGate.TeacherResult!=nil&&digest==x.GameDigest&&validTeacherFreeReceipt(d,r,x,*r.StudentGate.TeacherResult)}
 return ok&&r.StudentGate.Settlement!=nil&&digest==x.GameDigest&&validStudentSettlement(r,x,*r.StudentGate.Settlement)
}
func validStudentGates(d persisted)bool{
 seen:=map[string]bool{}
 for _,r:=range d.Rooms{
  g:=r.StudentGate;if g==nil{continue}
  if !validID(g.MatchID)||seen[g.MatchID]||!isBoundGame(r.Game){return false};seen[g.MatchID]=true
  if g.Admission!=nil&&!validScoped(r,*g.Admission){return false}
  if g.PrebindCancel!=nil&&!validPrebindCancel(d,r,*g.PrebindCancel){return false}
  if g.Teacher!=nil&&!validTeacherAllocation(r){return false}
  if g.TeacherStart!=nil&&!validTeacherStart(r,*g.TeacherStart){return false}
  if g.TeacherResult!=nil{if !studentACKAllowed(d,r,r.ResultID,r.ResultDigest){return false}}
  if g.TeacherAbort!=nil&&!validTeacherAbort(d,r,*g.TeacherAbort){return false}
  if g.TeacherRequalification!=nil&&!validTeacherRequalification(d,r,*g.TeacherRequalification){return false}
  if g.Preparation!=nil&&!validStudentPreparation(r,*g.Preparation){return false}
  if g.ChargeIntent!=nil&&!validStudentChargeIntent(r,*g.ChargeIntent){return false}
  if g.Payment!=nil&&!validStudentPayment(r,*g.Payment){return false}
  if (r.Active||r.Complete)&&g.Payment==nil&&(g.TeacherStart==nil||!studentStartAllowed(d,r)){return false}
  if r.Active&&!r.Complete&&!studentStartAllowed(d,r){return false}
  if g.Abort!=nil&&!validStudentAbort(r,*g.Abort){return false}
  if g.SettlementIntent!=nil&&!validStudentSettlementIntent(r,*g.SettlementIntent){return false}
  if g.Settlement!=nil{if !studentACKAllowed(d,r,r.ResultID,r.ResultDigest){return false}}
  for _,x:=range d.Results{if x.Room==r.ID&&x.Acked&&!studentACKAllowed(d,r,x.ID,x.GameDigest){return false}}
 }
 return true
}
// Internal test-only entry point: marks a pre-start room as student-paid.
// Production admission and real ledger authority must be integrated separately.
func(m *Main) markStudentResultGate(roomID,matchID string)error{
 return m.change(func(d *persisted)(bool,error){
  r,ok:=d.Rooms[roomID];if !ok||!validID(matchID)||!isBoundGame(r.Game)||r.Active||r.Complete||r.Binding!=nil||r.BoardRoom!=nil{return false,errors.New("student classification unavailable")}
  if r.StudentGate!=nil{if r.StudentGate.MatchID==matchID{return false,nil};return false,errors.New("student classification conflict")}
  for _,x:=range d.Rooms{if x.StudentGate!=nil&&x.StudentGate.MatchID==matchID{return false,errors.New("match conflict")}}
  r.StudentGate=&studentResultGate{MatchID:matchID};d.Rooms[roomID]=r;return true,nil
 })
}
// Internal test-only injected proof. verified is NOT authentication.
// Real board receipt validation is an unresolved integration requirement.
func(m *Main) confirmStudentSettlement(roomID string,s studentSettlement,verified bool)error{
 if !verified{return errors.New("settlement authority required")}
 return m.change(func(d *persisted)(bool,error){
  r,ok:=d.Rooms[roomID];x,found:=d.Results[s.ResultID]
  if !ok||!found||r.StudentGate==nil||r.StudentGate.Payment==nil||!validStudentSettlement(r,x,s){return false,errors.New("settlement mismatch")}
  if r.StudentGate.Settlement!=nil{if *r.StudentGate.Settlement==s{return false,nil};return false,errors.New("settlement conflict")}
  for _,v:=range d.Rooms{if v.ID!=roomID&&v.StudentGate!=nil&&(v.StudentGate.Settlement!=nil&&v.StudentGate.Settlement.ReceiptID==s.ReceiptID||v.StudentGate.Abort!=nil&&v.StudentGate.Abort.ReceiptID==s.ReceiptID){return false,errors.New("settlement receipt reused")}}
  g:=*r.StudentGate;g.Settlement=&s;r.StudentGate=&g;d.Rooms[roomID]=r;return true,nil
 })
}
// Last gate before any resultAck mutation, including a cached control receipt.
func studentMutationAllowed(d persisted,server,room,action string,payload json.RawMessage)bool{
 r,ok:=d.Rooms[room];if !ok||r.StudentGate==nil||action!="resultAck"{return true}
 var v struct{ResultID string `json:"resultId"`;Digest string `json:"digest"`}
 return r.Server==server&&uniqueControlJSON(payload)==nil&&json.Unmarshal(payload,&v)==nil&&studentACKAllowed(d,r,v.ResultID,v.Digest)
}

// Version 3 is reserved for state with student markers. Legacy P5 rejects it.
// A marked state must never silently downgrade to v2 on any write.
func studentStateVersion(d persisted)int{
 if d.Version==3{return 3}
 for _,r:=range d.Rooms{if r.StudentGate!=nil{return 3}}
 return 2
}
