package main

import (
 "crypto/rand"
 "encoding/hex"
 "errors"
 "reflect"
 auth "hoja.local/game-center-student-auth-candidate"
)

// Isolated preparation authority. The admission ID is a session-bound
// correlation identifier, not a host bearer. No playerToken is stored.
// A trusted coordinator must supply the current room revision and policy
// evidence; these are never accepted directly from student JSON.
type studentPreparation struct {
 RoomRevision int `json:"roomRevision"`
 LobbyRoomID string `json:"lobbyRoomId,omitempty"`
 PolicyRevision string `json:"policyRevision"`
 RosterDigest string `json:"rosterDigest"`
 HostBoot string `json:"hostBoot"`
 HostEpoch string `json:"hostEpoch"`
 GameSessionID string `json:"gameSessionId"`
 SetupDigest string `json:"setupDigest"`
 ExpiresAt int64 `json:"expiresAt"`
 Cancelled bool `json:"cancelled"`
 Seats []preparationSeat `json:"seats"`
}
type preparationSeat struct {
 AttemptID string `json:"attemptId"`
 AdmissionID string `json:"admissionId"`
 ConsentRequestID string `json:"consentRequestId,omitempty"`
 SessionID string `json:"sessionId,omitempty"`
}
var errPreparation=errors.New("student preparation unavailable")

func validStudentPreparation(r Room,p studentPreparation)bool{
 g:=r.StudentGate
 if g==nil||g.Admission==nil||r.Binding==nil||p.RoomRevision<1||(p.LobbyRoomID!=""&&!validID(p.LobbyRoomID))||!validID(p.PolicyRevision)||p.RosterDigest!=g.Admission.RosterDigest||
 (g.Admission.LobbyRoomID!=""&&(p.LobbyRoomID!=g.Admission.LobbyRoomID||p.RoomRevision!=g.Admission.LobbyRevision))||
 p.HostBoot!=r.ServerBoot||p.HostEpoch!=r.ServerEpoch||!hex48(p.GameSessionID)||p.GameSessionID!=r.Binding.GameSessionID||
 !hex64(p.SetupDigest)||p.SetupDigest!=r.Binding.SetupDigest||p.ExpiresAt<=0||len(p.Seats)!=r.Seats{return false}
 seen:=map[string]bool{};attempts:=map[string]bool{}
 for _,v:=range p.Seats{
  if !validID(v.AttemptID)||(v.ConsentRequestID!=""&&!validID(v.ConsentRequestID))||!hex48(v.AdmissionID)||(v.SessionID!=""&&(!hex48(v.SessionID)||r.Game!=hockeyGameID&&v.SessionID!=p.GameSessionID||r.Game==hockeyGameID&&v.SessionID==p.GameSessionID))||seen[v.AdmissionID]||attempts[v.AttemptID]{return false}
  seen[v.AdmissionID]=true;attempts[v.AttemptID]=true
 }
 for _,x:=range g.Admission.Members{if !attempts[x.AttemptID]{return false}}
 return true
}
func preparationMatchesPayment(r Room,p studentPayment)bool{
 if r.StudentGate==nil||r.StudentGate.Preparation==nil{return true}
 a:=r.StudentGate.Preparation
 return validStudentPreparation(r,*a)&&!a.Cancelled&&p.PolicyRevision==a.PolicyRevision&&p.RosterDigest==a.RosterDigest&&p.StartBy<=a.ExpiresAt&&studentChargeMatchesPayment(r,p)
}
func(m *Main) preparationLiveLocked(r Room)bool{
 a:=r.StudentGate
 if m.storageFault||a==nil||a.Preparation==nil||!validStudentPreparation(r,*a.Preparation)||a.Preparation.Cancelled||r.Complete||r.Quarantined||r.Active||
 m.now().UnixMilli()>=a.Preparation.ExpiresAt||!m.liveLocked(r.Server){return false}
 s:=m.sessions[r.Server];return s.Boot==r.ServerBoot&&s.Epoch==r.ServerEpoch
}
// Called only after trusted lobby freeze, scoped roster and host setup.
// The injected verification port must be a real authority before deployment.
func(m *Main) prepareStudentAdmission(roomID string,revision int,policyRevision string,expires int64,verified bool)error{
 if !verified||revision<1||!validID(policyRevision){return errPreparation}
 return m.change(func(d *persisted)(bool,error){
  r,ok:=d.Rooms[roomID];if !ok||r.StudentGate==nil||r.StudentGate.Admission==nil||r.Binding==nil||r.StudentGate.Payment!=nil||r.Active||r.Complete||r.Quarantined||!m.liveLocked(r.Server){return false,errPreparation}
  now:=m.now().UnixMilli();if expires<=now||expires-now>120000{return false,errPreparation}
  if b:=r.StudentGate.Teacher;b!=nil&&(revision!=1||policyRevision!=b.OfferDigest||expires!=b.StartBy){return false,errPreparation}
  s:=m.sessions[r.Server];if s.Boot!=r.ServerBoot||s.Epoch!=r.ServerEpoch{return false,errPreparation}
  if p:=r.StudentGate.Preparation;p!=nil{
   if !p.Cancelled&&validStudentPreparation(r,*p)&&p.RoomRevision==revision&&p.PolicyRevision==policyRevision&&p.ExpiresAt==expires{return false,nil}
   return false,errPreparation
  }
  p:=studentPreparation{RoomRevision:revision,LobbyRoomID:r.StudentGate.Admission.LobbyRoomID,PolicyRevision:policyRevision,RosterDigest:r.StudentGate.Admission.RosterDigest,
   HostBoot:r.ServerBoot,HostEpoch:r.ServerEpoch,GameSessionID:r.Binding.GameSessionID,SetupDigest:r.Binding.SetupDigest,ExpiresAt:expires}
  for _,x:=range r.StudentGate.Admission.Members{
   var raw [24]byte;if _,e:=rand.Read(raw[:]);e!=nil{return false,e}
   p.Seats=append(p.Seats,preparationSeat{AttemptID:x.AttemptID,AdmissionID:hex.EncodeToString(raw[:])})
  }
  if !validStudentPreparation(r,p){return false,errPreparation}
  g:=*r.StudentGate;g.Preparation=&p;r.StudentGate=&g;d.Rooms[roomID]=r;return true,nil
 })
}
// Cancel is a durable pre-payment tombstone, not a host cleanup or refund.
// Once payment is present, reconciliation must own the outcome.
func(m *Main) cancelStudentPreparation(roomID string,verified bool)error{
 if !verified{return errPreparation}
 return m.change(func(d *persisted)(bool,error){
  r,ok:=d.Rooms[roomID];if !ok||r.StudentGate==nil||r.StudentGate.Preparation==nil||r.StudentGate.Payment!=nil||r.StudentGate.ChargeIntent!=nil||r.Active||r.Complete{return false,errPreparation}
  g:=*r.StudentGate;p:=*g.Preparation;if p.Cancelled{return false,nil};p.Cancelled=true;g.Preparation=&p;r.StudentGate=&g;d.Rooms[roomID]=r;return true,nil
 })
}

// Only called after authentication. Lookup must recheck the room/policy/member
// evidence outside the P5 lock, then re-read the exact durable snapshot.
// This port is not implemented by a browser or by the student's own claims.
type preparationAuthority struct{
 m *Main
 fresh func(auth.Principal,Room)bool
}
func(a preparationAuthority) snapshot(p auth.Principal,attempt string)(Room,admissionGrant,error){
 if a.m==nil||a.fresh==nil||!validID(attempt){return Room{},admissionGrant{},errPreparation}
 m:=a.m;m.mu.RLock();defer m.mu.RUnlock()
 var found Room;var result admissionGrant
 for _,r:=range m.data.Rooms{
  if !m.preparationLiveLocked(r){continue}
  _,ok:=scopedMember(r,scopedPrincipal{School:p.Scope.School,Class:p.Scope.Class,StudentID:p.StudentID,AttemptID:attempt});if !ok{continue}
  for _,x:=range r.StudentGate.Preparation.Seats{if x.AttemptID==attempt{
   if result.AdmissionID!=""{return Room{},admissionGrant{},errPreparation}
   result=admissionGrant{RoomID:r.ID,AttemptID:attempt,AdmissionID:x.AdmissionID,MatchID:r.StudentGate.MatchID,GameID:r.Game,ExpiresAt:r.StudentGate.Preparation.ExpiresAt}
   // Deep copy: injected port cannot mutate the P5 persisted state.
   found=cloneState(persisted{Rooms:map[string]Room{r.ID:r}}).Rooms[r.ID]
  }}
 }
 if result.AdmissionID==""{return Room{},admissionGrant{},errPreparation}
 return found,result,nil
}
func(a preparationAuthority) lookup(p auth.Principal,attempt string)(admissionGrant,error){
 r,g,e:=a.snapshot(p,attempt);if e!=nil||!a.fresh(p,r){return admissionGrant{},errPreparation}
 again,h,e:=a.snapshot(p,attempt);if e!=nil||h!=g||!reflect.DeepEqual(r,again){return admissionGrant{},errPreparation}
 return g,nil
}
func(a preparationAuthority) AdmissionFor(p auth.Principal,attempt,id string)(admissionGrant,error){
 g,e:=a.lookup(p,attempt);if e!=nil||g.AdmissionID!=id{return admissionGrant{},errPreparation};return g,nil
}

 // Record only the signed, non-secret seat session mapping. Hockey duel session
 // differs from the class session. The bearer never enters persisted state.
func(a preparationAuthority) recordAdmissionSession(p auth.Principal,g admissionGrant,v scopedSeatReply)error{
 if a.m==nil{return errPreparation}
 return a.m.change(func(d *persisted)(bool,error){
  r,ok:=d.Rooms[g.RoomID];if !ok||!a.m.preparationLiveLocked(r)||!scopedSessionMatches(r,v)||r.StudentGate.MatchID!=g.MatchID||r.Game!=g.GameID{return false,errPreparation}
  x,ok:=scopedMember(r,scopedPrincipal{School:p.Scope.School,Class:p.Scope.Class,StudentID:p.StudentID,AttemptID:g.AttemptID})
  if !ok||x.Number!=v.Number||x.Name!=v.Name{return false,errPreparation}
  gate:=*r.StudentGate;prep:=*gate.Preparation
  if prep.ExpiresAt!=g.ExpiresAt{return false,errPreparation}
  for i,s:=range prep.Seats{if s.AttemptID==g.AttemptID&&s.AdmissionID==g.AdmissionID{
   if s.SessionID==v.SessionID{return false,nil}
   if s.SessionID!=""{return false,errPreparation}
   prep.Seats=append([]preparationSeat(nil),prep.Seats...);prep.Seats[i].SessionID=v.SessionID
   gate.Preparation=&prep;r.StudentGate=&gate;d.Rooms[r.ID]=r;return true,nil
  }}
  return false,errPreparation
 })
}
