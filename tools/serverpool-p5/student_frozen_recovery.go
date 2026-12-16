package main
import(
 "encoding/json"
 "reflect"
 auth "hoja.local/game-center-student-auth-candidate"
 api "hoja.local/game-center-student-auth-candidate/phoneapi"
)
// Pre-charge frozen recovery only. Unknown debit/prepare and terminal states
// are deliberately left to reconciliation, never reconstructed for a new start.
func(m *Main) restorableStudentLocked(r Room)bool{
 return m.restorableStudentBaseLocked(r)&&r.StudentGate.ChargeIntent==nil&&r.StudentGate.Payment==nil
}
func(m *Main) restorableStudentBaseLocked(r Room)bool{
 if !m.preparationLiveLocked(r)||studentAborted(r)||r.StudentGate.Admission==nil{return false}
 g:=r.StudentGate;a:=g.Admission
 if g.SettlementIntent!=nil||g.Settlement!=nil||!validScoped(r,*a)||a.LobbyOwner==""||len(a.LobbyOrder)!=r.Seats{return false}
 for _,x:=range m.data.ControlReceipts{if x.Room==r.ID&&x.Action=="prepare"{return false}}
 return true
}
func(m *Main) recoveryHostWaiting(r Room)bool{
 if r.Binding==nil{return false}
 raw,e:=m.controlStatus(r.ID);if e!=nil||uniqueControlJSON(raw)!=nil{return false}
 var v struct{
  HostBoot,SessionID,Phase string
  Round int
  StartAt *float64
  AdmissionOpen bool
  Reservation *struct{ReservationID,SetupDigest string}
 }
 return json.Unmarshal(raw,&v)==nil&&v.Reservation!=nil&&v.HostBoot==r.ServerBoot&&v.SessionID==r.Binding.GameSessionID&&v.Reservation.ReservationID==r.ID&&v.Reservation.SetupDigest==r.Binding.SetupDigest&&v.Phase=="waiting"&&v.Round==1&&v.StartAt==nil&&v.AdmissionOpen
}
// Must run before the newly created student endpoint is exposed. No external
// route, new match allocation, token mint, debit, or host prepare is performed.
func(f *studentFreshAuthority) restoreFrozen(roomID string)error{
 m:=f.bridge.m;if m==nil||f.bridge.lobby==nil{return errPreparation}
 m.mu.RLock();r,ok:=m.data.Rooms[roomID];if !ok||!m.restorableStudentLocked(r){m.mu.RUnlock();return errPreparation}
 r=cloneState(persisted{Rooms:map[string]Room{roomID:r}}).Rooms[roomID];m.mu.RUnlock()
 if _,ok:=f.registrationPolicy(r);!ok||!m.recoveryHostWaiting(r){return errPreparation}
 if _,ok:=f.registrationPolicy(r);!ok{return errPreparation}
 return f.restoreExactSnapshot(r,func(cur Room)bool{return m.restorableStudentLocked(cur)})
}
func(f *studentFreshAuthority) restoreExactSnapshot(r Room,eligible func(Room)bool)error{
 m:=f.bridge.m
 a:=r.StudentGate.Admission;scope:=auth.Scope{School:a.School,Class:a.Class}
 owner:=auth.Principal{Scope:scope,StudentID:a.LobbyOwner}
 byID:=map[string]api.FrozenMember{};for _,v:=range lobbyMembers(r){byID[v.Principal.StudentID]=v}
 ordered:=make([]api.FrozenMember,0,r.Seats);for _,id:=range a.LobbyOrder{v,ok:=byID[id];if !ok{return errPreparation};ordered=append(ordered,v)}
 m.mu.RLock();defer m.mu.RUnlock()
 cur,ok:=m.data.Rooms[r.ID];if !ok||!eligible(cur)||!reflect.DeepEqual(cur,r){return errPreparation}
 return f.bridge.lobby.RestoreFrozenFriends(a.LobbyRoomID,r.StudentGate.MatchID,frozenGameID(r.Game),a.LobbyRevision,owner,ordered)
}

// Recover ONLY an already committed transaction, never replay a debit. The
// read port has no dispatch flag and must be implemented as a read-only query
// by the verified board authority. Unknown/denied/stale stays pending.
// Called before exposing the recreated phone endpoint, with the old host alive.
func(f *studentFreshAuthority) restoreCharged(roomID string,plan studentStartPlan,read func(Room,studentChargeIntent)(studentBoardCharge,error))error{
 m:=f.bridge.m;if m==nil||f.bridge.lobby==nil||read==nil{return errPreparation}
 eligible:=func(r Room)bool{
  if !m.restorableStudentBaseLocked(r){return false}
  g:=r.StudentGate
  return g.ChargeIntent!=nil&&validStudentChargeIntent(r,*g.ChargeIntent)&&sameStartPlan(*g.ChargeIntent,plan)&&
   plan.DelayMS>=0&&plan.DelayMS<=10000&&plan.StartBy-m.now().UnixMilli()>int64(plan.DelayMS)&&
   (g.Payment==nil||validStudentPayment(r,*g.Payment))
 }
 snapshot:=func()(Room,bool){
  m.mu.RLock();defer m.mu.RUnlock()
  r,ok:=m.data.Rooms[roomID];if !ok||!eligible(r){return Room{},false}
  return cloneState(persisted{Rooms:map[string]Room{roomID:r}}).Rooms[roomID],true
 }
 verify:=func(r Room)bool{
  p,ok:=f.registrationPolicy(r)
  return ok&&p.Fee==plan.Fee&&p.WarningAt==plan.WarningAt&&p.StopAt==plan.StopAt&&plan.StartBy>m.now().UnixMilli()&&m.studentHostReady(r)
 }
 r,ok:=snapshot();if !ok||!verify(r){return errPreparation}
 charge:=*r.StudentGate.ChargeIntent
 v,e:=read(r,charge);if e!=nil||!validBoardCharge(r,charge,v){return errPreparation}
 current,ok:=snapshot();if !ok||!reflect.DeepEqual(current,r)||!verify(current){return errPreparation}
 pay:=studentPayment{MatchID:v.MatchID,ReceiptID:v.ReceiptID,TxID:v.TxID,State:v.State,RosterDigest:v.RosterDigest,PolicyRevision:v.PolicyRevision,Participants:v.Participants,Fee:v.Fee,
  HostBoot:r.ServerBoot,HostEpoch:r.ServerEpoch,GameSessionID:r.Binding.GameSessionID,SetupDigest:r.Binding.SetupDigest,StartBy:charge.StartBy,StopAt:charge.StopAt}
 if e=m.confirmStudentPayment(roomID,pay,true);e!=nil{return e}
 current,ok=snapshot();if !ok||current.StudentGate.Payment==nil||*current.StudentGate.Payment!=pay||!verify(current){return errPreparation}
 return f.restoreExactSnapshot(current,eligible)
}
