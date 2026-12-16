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
 if !m.preparationLiveLocked(r)||studentAborted(r)||r.StudentGate.Admission==nil{return false}
 g:=r.StudentGate;a:=g.Admission
 if g.ChargeIntent!=nil||g.Payment!=nil||g.SettlementIntent!=nil||g.Settlement!=nil||!validScoped(r,*a)||a.LobbyOwner==""||len(a.LobbyOrder)!=r.Seats{return false}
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
 a:=r.StudentGate.Admission;scope:=auth.Scope{School:a.School,Class:a.Class}
 owner:=auth.Principal{Scope:scope,StudentID:a.LobbyOwner}
 byID:=map[string]api.FrozenMember{};for _,v:=range lobbyMembers(r){byID[v.Principal.StudentID]=v}
 ordered:=make([]api.FrozenMember,0,r.Seats);for _,id:=range a.LobbyOrder{v,ok:=byID[id];if !ok{return errPreparation};ordered=append(ordered,v)}
 m.mu.RLock();defer m.mu.RUnlock()
 cur,ok:=m.data.Rooms[roomID];if !ok||!m.restorableStudentLocked(cur)||!reflect.DeepEqual(cur,r){return errPreparation}
 return f.bridge.lobby.RestoreFrozenFriends(a.LobbyRoomID,r.StudentGate.MatchID,frozenGameID(r.Game),a.LobbyRevision,owner,ordered)
}
