package main

import (
 "encoding/json"
 "errors"
 "sync"
)

// Internal isolated orchestration. The board port must be implemented by an
// authenticated authority; a student request is never a ledger receipt.
// dispatch=false MUST be a read-only query of the exact persisted transaction.
type studentBoardCharge struct{
 State,MatchID,TxID,ReceiptID,RosterDigest,PolicyRevision string
 Participants,Fee int
}
type studentStartPlan struct{Fee int;WarningAt,StopAt,StartBy int64;DelayMS int}
type studentMatchStarter struct{
 mu sync.Mutex
 m *Main
 fresh func(Room,studentStartPlan)bool
 charge func(Room,studentChargeIntent,bool)(studentBoardCharge,error)
}
var errStudentStartPending=errors.New("student start pending")

// Authenticated signed host status; exact reservation and setup binding,
// all seats joined and connected, no start yet. Counts are sufficient only
// for the existing scoped host whose seats cannot be claimed by other users.
// No renderer credential or roster is returned to students.
func(m *Main) studentHostReady(r Room)bool{
 if r.StudentGate==nil||r.StudentGate.Admission==nil||r.Binding==nil||(r.StudentGate.Teacher==nil&&!allStudentConsents(r)||r.StudentGate.Teacher!=nil&&!teacherSeatsAdmitted(r)){return false}
 raw,e:=m.controlStatus(r.ID);if e!=nil||uniqueControlJSON(raw)!=nil{return false}
 var v struct{
  HostBoot,SessionID,Phase string
  Round int
  StartAt *float64
  AdmissionOpen bool
  Joined,Connected int
  Reservation *struct{ReservationID,SetupDigest string}
 }
 if json.Unmarshal(raw,&v)!=nil||v.Reservation==nil{return false}
 return v.HostBoot==r.ServerBoot&&v.SessionID==r.Binding.GameSessionID&&v.Reservation.ReservationID==r.ID&&v.Reservation.SetupDigest==r.Binding.SetupDigest&&
 v.Phase=="waiting"&&v.Round==1&&v.StartAt==nil&&v.AdmissionOpen&&v.Joined==r.Seats&&v.Connected==r.Seats
}
func(m *Main) studentStartSnapshot(id string)(Room,bool){
 m.mu.RLock();defer m.mu.RUnlock();r,ok:=m.data.Rooms[id]
 if !ok||m.storageFault||r.StudentGate==nil||r.StudentGate.Preparation==nil||r.StudentGate.Admission==nil{return Room{},false}
 return cloneState(persisted{Rooms:map[string]Room{id:r}}).Rooms[id],true
}
func validBoardCharge(r Room,c studentChargeIntent,v studentBoardCharge)bool{
 return v.State=="committed"&&v.MatchID==r.StudentGate.MatchID&&v.TxID==c.TxID&&validID(v.ReceiptID)&&v.RosterDigest==r.StudentGate.Admission.RosterDigest&&
 v.PolicyRevision==r.StudentGate.Preparation.PolicyRevision&&v.Participants==r.Seats&&v.Fee==c.Fee
}
func sameStartPlan(c studentChargeIntent,p studentStartPlan)bool{return c.Fee==p.Fee&&c.WarningAt==p.WarningAt&&c.StopAt==p.StopAt&&c.StartBy==p.StartBy}
func(s *studentMatchStarter) advance(id string,plan studentStartPlan)(string,error){
 s.mu.Lock();defer s.mu.Unlock()
 if s.m==nil||s.fresh==nil||s.charge==nil||plan.Fee<0||plan.DelayMS<0||plan.DelayMS>10000{return "pending",errStudentStartPending}
 m:=s.m;r,ok:=m.studentStartSnapshot(id);if !ok||studentAborted(r)||r.StudentGate.Teacher!=nil||!allStudentConsents(r){return "pending",errStudentStartPending}
 g:=r.StudentGate
 if g.ChargeIntent!=nil&&!sameStartPlan(*g.ChargeIntent,plan){return "pending",errStudentStartPending}
 if r.Active||r.Complete{
  if g.Payment!=nil&&g.ChargeIntent!=nil{return "started",nil};return "pending",errStudentStartPending
 }
 // Never repeat an ambiguous host prepare, including after restart.
 m.mu.RLock();attempted:=false
 for _,x:=range m.data.ControlReceipts{if x.Room==id&&x.Action=="prepare"{attempted=true;break}}
 m.mu.RUnlock()
 if attempted{
  // Existing controlPrepare is allowed to read a successful cached receipt
  // and promote durable state, but never dispatch a pending mutation again.
  if g.Payment==nil{return "pending",errStudentStartPending}
  body,_:=json.Marshal(map[string]int{"delayMs":plan.DelayMS})
  if _,e:=m.controlPrepare(id,body);e!=nil{return "pending",errStudentStartPending};return "started",nil
 }
 if plan.StartBy-m.now().UnixMilli()<=int64(plan.DelayMS)||!s.fresh(r,plan)||!m.studentHostReady(r){return "pending",errStudentStartPending}
 p:=g.Preparation
 c,dispatch,e:=m.beginStudentCharge(id,p.RoomRevision,p.PolicyRevision,plan.Fee,plan.WarningAt,plan.StopAt,plan.StartBy,true)
 if e!=nil{return "pending",errStudentStartPending}
 if g.Payment==nil{
  v,e:=s.charge(r,c,dispatch);if e!=nil||!validBoardCharge(r,c,v){return "pending",errStudentStartPending}
  // Recheck after board round trip. An already committed debit with a stale
  // host/policy remains pending for reconciliation, not a new charge/start.
  r,ok=m.studentStartSnapshot(id);if !ok||!s.fresh(r,plan)||!m.studentHostReady(r){return "pending",errStudentStartPending}
  pay:=studentPayment{MatchID:v.MatchID,ReceiptID:v.ReceiptID,TxID:v.TxID,State:v.State,RosterDigest:v.RosterDigest,PolicyRevision:v.PolicyRevision,Participants:v.Participants,Fee:v.Fee,
   HostBoot:r.ServerBoot,HostEpoch:r.ServerEpoch,GameSessionID:r.Binding.GameSessionID,SetupDigest:r.Binding.SetupDigest,StartBy:c.StartBy,StopAt:c.StopAt}
  if e=m.confirmStudentPayment(id,pay,true);e!=nil{return "pending",errStudentStartPending}
 }
 r,ok=m.studentStartSnapshot(id)
 if !ok||r.StudentGate.Payment==nil||!s.fresh(r,plan)||!m.studentHostReady(r){return "pending",errStudentStartPending}
 body,_:=json.Marshal(map[string]int{"delayMs":plan.DelayMS})
 if _,e=m.controlPrepare(id,body);e!=nil{return "pending",errStudentStartPending}
 return "started",nil
}
