package main

import(
 "crypto/rand"
 "encoding/hex"
 "encoding/json"
 "reflect"
 "sort"
 auth "hoja.local/game-center-student-auth-candidate"
 "hoja.local/game-center-student-auth-candidate/policy"
)

// Separate immutable teacher classification. No paid/zero-coin transaction
// may be attached. Teacher start and terminal receipts have their own gates.
type teacherOfferBinding struct{
 Fence policy.Fence `json:"fence"`
 OfferID string `json:"offerId"`
 OfferDigest string `json:"offerDigest"`
 StartBy int64 `json:"startBy"`
 StopAt int64 `json:"stopAt"`
}
func teacherDigest(v policy.TeacherOffer)string{
 ids:=append([]string(nil),v.Members...);sort.Strings(ids)
 raw,_:=json.Marshal(struct{Fence policy.Fence;OfferID,MatchID,GameID,RosterRevision string;Members []string;StartBy,StopAt int64}{v.Fence,v.OfferID,v.MatchID,v.GameID,v.RosterRevision,ids,v.StartBy,v.StopAt})
 return controlDigest(raw)
}
func validTeacherAllocation(r Room)bool{
 g:=r.StudentGate
 if g==nil||g.Teacher==nil||g.Admission==nil||g.ChargeIntent!=nil||g.Payment!=nil||g.Abort!=nil||g.SettlementIntent!=nil||g.Settlement!=nil||r.BoardRoom!=nil||(r.Active||r.Complete||r.ResultID!="")&&g.TeacherStart==nil{return false}
 b,a:=g.Teacher,g.Admission
 if !validID(b.OfferID)||!hex64(b.OfferDigest)||!validID(b.Fence.BoardID)||!validID(b.Fence.PhoneBoot)||b.Fence.Epoch==0||b.Fence.Scope.School!=a.School||b.Fence.Scope.Class!=a.Class||
 !validScoped(r,*a)||a.LobbyRoomID!=b.OfferID||a.LobbyRevision!=1||a.LobbyOwner!=""||len(a.LobbyOrder)!=0||a.RegistrationRevision==""||b.StartBy<=0||b.StopAt<=b.StartBy||b.StopAt-b.StartBy>3600000{return false}
 ids:=[]string{};for _,x:=range a.Members{ids=append(ids,x.StudentID)}
 if b.OfferDigest!=teacherDigest(policy.TeacherOffer{Fence:b.Fence,OfferID:b.OfferID,MatchID:g.MatchID,GameID:frozenGameID(r.Game),RosterRevision:a.RegistrationRevision,Members:ids,StartBy:b.StartBy,StopAt:b.StopAt}){return false}
 if p:=g.Preparation;p!=nil{
  if p.RoomRevision!=1||p.PolicyRevision!=b.OfferDigest||p.ExpiresAt!=b.StartBy{return false}
  for _,x:=range p.Seats{if x.ConsentRequestID!=""{return false}}
 }
 return true
}
func(a studentTeacherInvitationAuthority)teacherFresh(r Room)bool{
 if a.registration==nil||a.policy==nil||prebindCancelled(r)||r.Active||r.Complete||r.Quarantined||teacherAborted(r)||!validTeacherAllocation(r){return false}
 g:=r.StudentGate;b,ad:=g.Teacher,g.Admission
 v,e:=a.policy.TeacherOfferSnapshot(b.Fence,b.OfferID);if e!=nil||teacherDigest(v)!=b.OfferDigest{return false}
 for _,x:=range ad.Members{
  p:=auth.Principal{Scope:b.Fence.Scope,StudentID:x.StudentID}
  ev,e:=a.registration.RegistrationEvidence(p)
  if e!=nil||ev.RosterRevision!=ad.RegistrationRevision||ev.Self.Number!=x.Number||ev.Self.Name!=x.Name||ad.RegistrationProofs[x.StudentID]!=studentRegistrationProof(g.MatchID,ev.Generation){return false}
 }
 v,e=a.policy.TeacherOfferSnapshot(b.Fence,b.OfferID);return e==nil&&teacherDigest(v)==b.OfferDigest
}
// Internal coordinator only. Exact verified live offer and registrations
// provide all identity fields. No browser input, no room/lobby mutation route.
func(a studentTeacherInvitationAuthority)reserveTeacherOffer(r Room,f policy.Fence,offerID string)error{
 m:=a.m
 if m==nil||a.registration==nil||a.policy==nil||r.StudentGate!=nil||r.BoardRoom!=nil||r.Binding!=nil||r.Active||r.Complete||r.Quarantined||!hex48(r.ID){return errPreparation}
 v,e:=a.policy.TeacherOfferSnapshot(f,offerID)
 if e!=nil||frozenGameID(r.Game)!=v.GameID||r.Seats!=len(v.Members)||!validID(v.MatchID)||!validID(v.OfferID){return errPreparation}
 b:=teacherOfferBinding{f,v.OfferID,teacherDigest(v),v.StartBy,v.StopAt}
 ad:=scopedAdmission{School:f.Scope.School,Class:f.Scope.Class,LobbyRoomID:v.OfferID,LobbyRevision:1,RegistrationRevision:v.RosterRevision,RegistrationProofs:map[string]string{}}
 m.mu.RLock();old,exists:=m.data.Rooms[r.ID];m.mu.RUnlock()
 if exists{
  if !validTeacherAllocation(old)||*old.StudentGate.Teacher!=b||old.Server!=r.Server||old.Game!=r.Game||old.Seats!=r.Seats||old.Quarantined||!a.teacherFresh(old){return errPreparation}
  return nil
 }
 for _,id:=range v.Members{
  ev,e:=a.registration.RegistrationEvidence(auth.Principal{Scope:f.Scope,StudentID:id});if e!=nil||ev.RosterRevision!=v.RosterRevision{return errPreparation}
  var raw [48]byte;if _,e=rand.Read(raw[:]);e!=nil{return e}
  ad.Members=append(ad.Members,scopedStudent{StudentID:id,AttemptID:hex.EncodeToString(raw[:24]),RequestID:hex.EncodeToString(raw[24:]),Number:ev.Self.Number,Name:ev.Self.Name})
  ad.RegistrationProofs[id]=studentRegistrationProof(v.MatchID,ev.Generation)
 }
 sort.Slice(ad.Members,func(i,j int)bool{return ad.Members[i].Number<ad.Members[j].Number});ad.RosterDigest=scopedDigest(ad.Members)
 r.StudentGate=&studentResultGate{MatchID:v.MatchID,Teacher:&b,Admission:&ad}
 if !a.teacherFresh(r){return errPreparation}
 return m.change(func(d *persisted)(bool,error){
  for _,x:=range d.Rooms{
   if x.StudentGate==nil{continue}
   if studentModeConflict(*d,x,ad,true){return false,errPreparation}
   if x.StudentGate.MatchID==v.MatchID||x.StudentGate.Admission!=nil&&x.StudentGate.Admission.LobbyRoomID==offerID{return false,errPreparation}
   if x.StudentGate.Admission!=nil{for _,p:=range x.StudentGate.Admission.Members{for _,q:=range ad.Members{if p.AttemptID==q.AttemptID||p.RequestID==q.RequestID{return false,errPreparation}}}}
  }
  if m.now().UnixMilli()>=b.StartBy{return false,errPreparation}
  request:=r;request.StudentGate=nil
  changed,e:=m.reserveLocked(d,request);if e!=nil||!changed{return false,errPreparation}
  reserved:=d.Rooms[r.ID];reserved.StudentGate=r.StudentGate
  if !validTeacherAllocation(reserved){return false,errPreparation}
  d.Rooms[r.ID]=reserved;return true,nil
 })
}
// Called only after the real signed setup has bound the selected roster.
func(a studentTeacherInvitationAuthority)prepareTeacherOffer(room string)error{
 m:=a.m;if m==nil{return errPreparation}
 m.mu.RLock();r,ok:=m.data.Rooms[room];if ok{r=cloneState(persisted{Rooms:map[string]Room{room:r}}).Rooms[room]};m.mu.RUnlock()
 if !ok||r.Binding==nil||!a.teacherFresh(r)||!m.recoveryHostWaiting(r){return errPreparation}
 b:=r.StudentGate.Teacher
 if !a.teacherFresh(r){return errPreparation}
 return m.prepareStudentAdmission(room,1,b.OfferDigest,b.StartBy,true)
}
func(a studentTeacherInvitationAuthority)TeacherPreparation(p auth.Principal,offerID string)(admissionGrant,error){
 m:=a.m;if m==nil||!validID(offerID){return admissionGrant{},errPreparation}
 invitation,e:=a.TeacherInvitation(p);if e!=nil||invitation.OfferID!=offerID{return admissionGrant{},errPreparation}
 m.mu.RLock();attempt:=""
 for _,r:=range m.data.Rooms{
  if !m.preparationLiveLocked(r)||!validTeacherAllocation(r){continue}
  g:=r.StudentGate;b:=g.Teacher
  if b.Fence.Scope!=p.Scope||b.OfferID!=offerID||g.MatchID!=invitation.MatchID||b.StartBy!=invitation.StartBy||b.StopAt!=invitation.StopAt||frozenGameID(r.Game)!=invitation.GameID{continue}
  for _,v:=range g.Admission.Members{if v.StudentID==p.StudentID{if attempt!=""{m.mu.RUnlock();return admissionGrant{},errPreparation};attempt=v.AttemptID}}
 }
 m.mu.RUnlock()
 if attempt==""{return admissionGrant{},errPreparation}
 pa:=preparationAuthority{m,func(_ auth.Principal,r Room)bool{return a.teacherFresh(r)}}
 g,e:=pa.lookup(p,attempt);if e!=nil{return admissionGrant{},errPreparation}
 after,e:=a.TeacherInvitation(p);if e!=nil||!reflect.DeepEqual(invitation,after){return admissionGrant{},errPreparation}
 return g,nil
}
