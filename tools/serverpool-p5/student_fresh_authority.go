package main
import (
 "crypto/sha256"
 "encoding/hex"
 auth "hoja.local/game-center-student-auth-candidate"
 "hoja.local/game-center-student-auth-candidate/policy"
)
// Durable non-bearer evidence is match-specific, not a session credential.
// Reopening P5 can recover the original proof, never mint new evidence for an
// existing allocation. The volatile lobby and live policy must still agree.
func studentRegistrationProof(match,generation string)string{
 h:=sha256.Sum256([]byte("hoja-match-registration-v1:"+match+":"+generation));return hex.EncodeToString(h[:])
}
type studentFreshAuthority struct{
 bridge frozenStudentLobby
 registration *auth.Service
 policy *policy.Store
}
func(f *studentFreshAuthority) assign(roomID,lobbyID string,revision int)error{
 if f.registration==nil||f.policy==nil||f.bridge.m==nil||f.bridge.lobby==nil{return errPreparation}
 return f.bridge.assignWithEvidence(roomID,lobbyID,revision,func(auth.Principal,int,string)bool{return true},f.registration.RegistrationEvidence)
}
func(f *studentFreshAuthority) permits(r Room)(policy.Permit,bool){
 if !f.bridge.fresh(r){return policy.Permit{},false};return f.registrationPolicy(r)
}
func(f *studentFreshAuthority) registrationPolicy(r Room)(policy.Permit,bool){
 if f.registration==nil||f.policy==nil||f.bridge.m==nil||r.StudentGate==nil||r.StudentGate.Preparation==nil||r.StudentGate.Admission==nil{return policy.Permit{},false}
 g:=r.StudentGate;if g.Teacher!=nil{return policy.Permit{},false};p:=g.Preparation;a:=g.Admission
 if !validScoped(r,*a)||a.RegistrationRevision==""||a.LobbyRoomID!=p.LobbyRoomID||a.LobbyRevision!=p.RoomRevision{return policy.Permit{},false}
 var permit policy.Permit
 for i,v:=range a.Members{
  principal:=auth.Principal{Scope:auth.Scope{School:a.School,Class:a.Class},StudentID:v.StudentID}
  current,e:=f.registration.RegistrationEvidence(principal)
  if e!=nil||a.RegistrationRevision!=current.RosterRevision||a.RegistrationProofs[v.StudentID]!=studentRegistrationProof(g.MatchID,current.Generation)||current.Self.Number!=v.Number||current.Self.Name!=v.Name{return policy.Permit{},false}
  q,e:=f.policy.Authorize(principal,current.RosterRevision,p.PolicyRevision,frozenGameID(r.Game),"friends")
  if e!=nil||i>0&&q!=permit{return policy.Permit{},false};permit=q
 }
 return permit,len(a.Members)>0
}
func(f *studentFreshAuthority) fresh(r Room,p studentStartPlan)bool{
 q,ok:=f.permits(r)
 return ok&&p.Fee==q.Fee&&p.WarningAt==q.WarningAt&&p.StopAt==q.StopAt&&p.StartBy>f.bridge.m.now().UnixMilli()&&p.StartBy<=q.WarningAt&&p.StartBy<=r.StudentGate.Preparation.ExpiresAt
}
