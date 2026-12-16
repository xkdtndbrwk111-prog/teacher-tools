package main
import (
 "sync"
 auth "hoja.local/game-center-student-auth-candidate"
 "hoja.local/game-center-student-auth-candidate/policy"
)
// Candidate-only bridge. Seals are captured during trusted assignment, never
// reconstructed from existing assignments after restart. Restart fails closed.
type studentAuthoritySeal struct{
 lobbyID,matchID string
 revision int
 members map[auth.Principal]auth.RegistrationEvidence
}
type studentFreshAuthority struct{
 mu sync.Mutex
 bridge frozenStudentLobby
 registration *auth.Service
 policy *policy.Store
 seals map[string]studentAuthoritySeal
}
func(f *studentFreshAuthority) assign(roomID,lobbyID string,revision int)error{
 f.mu.Lock();defer f.mu.Unlock()
 if f.registration==nil||f.policy==nil||f.bridge.m==nil||f.bridge.lobby==nil{return errPreparation}
 m:=f.bridge.m;m.mu.RLock();r,ok:=m.data.Rooms[roomID];m.mu.RUnlock()
 if !ok||r.StudentGate==nil{return errPreparation}
 old,exists:=f.seals[roomID]
 if exists{
  if old.lobbyID!=lobbyID||old.matchID!=r.StudentGate.MatchID||old.revision!=revision{return errPreparation}
 }else if r.StudentGate.Admission!=nil{return errPreparation}
 captured:=map[auth.Principal]auth.RegistrationEvidence{}
 e:=f.bridge.assign(roomID,lobbyID,revision,func(p auth.Principal,n int,name string)bool{
  v,e:=f.registration.RegistrationEvidence(p)
  if e!=nil||v.Self.Number!=n||v.Self.Name!=name{return false}
  if exists{prior,ok:=old.members[p];if !ok||prior!=v{return false}}
  captured[p]=v;return true
 })
 if e!=nil{return e}
 if exists{if len(captured)!=len(old.members){return errPreparation};return nil}
 if f.seals==nil{f.seals=map[string]studentAuthoritySeal{}}
 f.seals[roomID]=studentAuthoritySeal{lobbyID,r.StudentGate.MatchID,revision,captured};return nil
}
func(f *studentFreshAuthority) permits(r Room)(policy.Permit,bool){
 f.mu.Lock();defer f.mu.Unlock()
 if f.registration==nil||f.policy==nil||r.StudentGate==nil||r.StudentGate.Preparation==nil||r.StudentGate.Admission==nil||!f.bridge.fresh(r){return policy.Permit{},false}
 g:=r.StudentGate;p:=g.Preparation;seal,ok:=f.seals[r.ID]
 if !ok||seal.lobbyID!=p.LobbyRoomID||seal.matchID!=g.MatchID||seal.revision!=p.RoomRevision||len(seal.members)!=len(g.Admission.Members){return policy.Permit{},false}
 var permit policy.Permit
 for i,v:=range g.Admission.Members{
  principal:=auth.Principal{Scope:auth.Scope{School:g.Admission.School,Class:g.Admission.Class},StudentID:v.StudentID}
  prior,ok:=seal.members[principal];current,e:=f.registration.RegistrationEvidence(principal)
  if !ok||e!=nil||prior!=current||current.Self.Number!=v.Number||current.Self.Name!=v.Name{return policy.Permit{},false}
  q,e:=f.policy.Authorize(principal,current.RosterRevision,p.PolicyRevision,frozenGameID(r.Game),"friends")
  if e!=nil||i>0&&q!=permit{return policy.Permit{},false};permit=q
 }
 return permit,len(g.Admission.Members)>0
}
func(f *studentFreshAuthority) fresh(r Room,p studentStartPlan)bool{
 q,ok:=f.permits(r)
 return ok&&p.Fee==q.Fee&&p.WarningAt==q.WarningAt&&p.StopAt==q.StopAt&&p.StartBy>f.bridge.m.now().UnixMilli()&&p.StartBy<=q.WarningAt&&p.StartBy<=r.StudentGate.Preparation.ExpiresAt
}
