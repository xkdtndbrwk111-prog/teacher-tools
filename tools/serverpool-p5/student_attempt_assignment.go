package main
import(
 "crypto/rand"
 "encoding/hex"
 "reflect"
 "sort"
 auth "hoja.local/game-center-student-auth-candidate"
)
// Trusted roster assignment only; no browser-supplied identity or attempt ID.
// Freeze before persistence; a failed write leaves the volatile lobby locked.
// Host setup and preparation remain separate explicit steps.
func(f frozenStudentLobby) assign(roomID,lobbyID string,revision int,verify func(auth.Principal,int,string)bool)error{
 return f.assignWithEvidence(roomID,lobbyID,revision,verify,nil)
}
// Evidence is captured in the same durable allocation, never appended to a
// legacy assignment. No bearer, raw registration generation or token is saved.
func(f frozenStudentLobby) assignWithEvidence(roomID,lobbyID string,revision int,verify func(auth.Principal,int,string)bool,evidence func(auth.Principal)(auth.RegistrationEvidence,error))error{
 if f.m==nil||f.lobby==nil||verify==nil||!validID(lobbyID)||revision<1{return errPreparation}
 m:=f.m;m.mu.RLock();r,ok:=m.data.Rooms[roomID];live:=ok&&m.liveLocked(r.Server)&&m.sessions[r.Server].Epoch==r.ServerEpoch;m.mu.RUnlock()
 if !live||r.StudentGate==nil||prebindCancelled(r)||r.Active||r.Complete||r.Quarantined{return errPreparation}
 game:=frozenGameID(r.Game);owner,members,e:=f.lobby.ReadyFriendsSnapshot(lobbyID,game,revision);if e!=nil||len(members)!=r.Seats||len(members)==0{return errPreparation}
 scope:=members[0].Principal.Scope
 a:=scopedAdmission{School:scope.School,Class:scope.Class,LobbyRoomID:lobbyID,LobbyRevision:revision}
 if evidence!=nil{a.RegistrationProofs=map[string]string{};a.LobbyOwner=owner.StudentID;for _,v:=range members{a.LobbyOrder=append(a.LobbyOrder,v.Principal.StudentID)}}
 for _,v:=range members{
  if v.Principal.Scope!=scope||!verify(v.Principal,v.Self.Number,v.Self.DisplayName){return errPreparation}
  x:=scopedStudent{StudentID:v.Principal.StudentID,Number:v.Self.Number,Name:v.Self.DisplayName}
  if evidence!=nil{
   v2,e:=evidence(v.Principal);if e!=nil||v2.Self.Number!=x.Number||v2.Self.Name!=x.Name||!hex64(v2.RosterRevision)||!hex64(v2.Generation){return errPreparation}
   if a.RegistrationRevision==""{a.RegistrationRevision=v2.RosterRevision};if a.RegistrationRevision!=v2.RosterRevision{return errPreparation}
   a.RegistrationProofs[x.StudentID]=studentRegistrationProof(r.StudentGate.MatchID,v2.Generation)
  }
  if old:=r.StudentGate.Admission;old!=nil{
   if old.LobbyRoomID!=lobbyID||old.LobbyRevision!=revision{return errPreparation}
   for _,s:=range old.Members{if s.StudentID==x.StudentID{x.AttemptID=s.AttemptID;x.RequestID=s.RequestID}}
  }else{
   var raw [48]byte;if _,e=rand.Read(raw[:]);e!=nil{return e}
   x.AttemptID=hex.EncodeToString(raw[:24]);x.RequestID=hex.EncodeToString(raw[24:])
  }
  a.Members=append(a.Members,x)
 }
 sort.Slice(a.Members,func(i,j int)bool{return a.Members[i].Number<a.Members[j].Number})
 a.RosterDigest=scopedDigest(a.Members)
 if !validScoped(r,a){return errPreparation}
 if old:=r.StudentGate.Admission;old!=nil&&!reflect.DeepEqual(*old,a){return errPreparation}
 if e=f.lobby.FreezeFriendsSnapshot(lobbyID,r.StudentGate.MatchID,game,revision,owner,members);e!=nil{return e}
 return m.configureScopedAdmission(roomID,a,true)
}
func(a preparationAuthority) lookupRoom(p auth.Principal,lobbyID string)(admissionGrant,error){
 if a.m==nil||!validID(lobbyID){return admissionGrant{},errPreparation}
 m:=a.m;m.mu.RLock();attempt:=""
 for _,r:=range m.data.Rooms{
  if !m.preparationLiveLocked(r){continue};g:=r.StudentGate
  if g.Preparation.LobbyRoomID!=lobbyID||g.Admission.LobbyRoomID!=lobbyID||g.Admission.School!=p.Scope.School||g.Admission.Class!=p.Scope.Class{continue}
  for _,v:=range g.Admission.Members{if v.StudentID==p.StudentID{if attempt!=""{m.mu.RUnlock();return admissionGrant{},errPreparation};attempt=v.AttemptID}}
 }
 m.mu.RUnlock()
 if attempt==""{return admissionGrant{},errPreparation};return a.lookup(p,attempt)
}
