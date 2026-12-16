package main

import(
 "encoding/json"
 auth "hoja.local/game-center-student-auth-candidate"
 "hoja.local/game-center-student-auth-candidate/policy"
)

// Adapter for an already authenticated USB/relay handler, NOT a public route.
// The trusted handler derives the path and school mapping; never accept them
// from a student or arbitrary request field. Uses the existing transport
// fence so a delayed command cannot cross a committed transport change.
type teacherBoardPort struct{
 authority studentTeacherInvitationAuthority
 scopeFor func(BoardBinding)(auth.Scope,bool)
}
type teacherBoardSession struct{BoardID,Token,Boot,Path string;Epoch uint64}
func(p teacherBoardPort)with(q teacherBoardSession,f policy.Fence,fn func()error)error{
 m:=p.authority.m
 if m==nil||p.scopeFor==nil||p.authority.policy==nil||p.authority.registration==nil||fn==nil{return errPreparation}
 return m.withBoardTransport(q.BoardID,q.Token,q.Boot,q.Path,q.Epoch,func()error{
  m.mu.RLock();binding,ok:=m.data.Boards[q.BoardID];m.mu.RUnlock()
  if !ok{return errPreparation}
  scope,ok:=p.scopeFor(binding)
  if !ok||scope.Class!=binding.ClassID||f.Scope!=scope||f.BoardID!=q.BoardID||f.PhoneBoot!=q.Boot||f.Epoch!=q.Epoch{return errPreparation}
  return fn()
 })
}
func(p teacherBoardPort)publish(q teacherBoardSession,v policy.TeacherOffer)error{
 return p.with(q,v.Fence,func()error{
  if !v.Closed{for _,id:=range v.Members{
   ev,e:=p.authority.registration.RegistrationEvidence(auth.Principal{Scope:v.Fence.Scope,StudentID:id})
   if e!=nil||ev.RosterRevision!=v.RosterRevision{return errPreparation}
  }}
  if e:=p.authority.policy.Bind(v.Fence,true);e!=nil{return e}
  return p.authority.policy.PublishTeacherOffer(v,true)
 })
}
func(p teacherBoardPort)start(q teacherBoardSession,f policy.Fence,room,offer,command string,delay int)(string,error){
 state:="pending"
 e:=p.with(q,f,func()error{
  m:=p.authority.m;r,ok:=m.studentStartSnapshot(room)
  if !ok||r.StudentGate.Teacher==nil||r.StudentGate.Teacher.Fence!=f||r.StudentGate.Teacher.OfferID!=offer||!hex48(command)||delay<0||delay>10000||r.Binding==nil{return errPreparation}
  g:=r.StudentGate
  // Authenticated command identity binds the exact immutable allocation.
  raw,_:=json.Marshal([]any{"teacher-board-start-v1",f,room,offer,command,delay,g.Teacher.OfferDigest,r.ServerBoot,r.ServerEpoch,r.Binding.GameSessionID,r.Binding.SetupDigest})
  n:=m.now().UnixMilli();deadline:=n+10000;if deadline>g.Teacher.StartBy{deadline=g.Teacher.StartBy}
  approval:=teacherStartApproval{CommandID:command,EvidenceDigest:controlDigest(raw),OfferDigest:g.Teacher.OfferDigest,HostBoot:r.ServerBoot,HostEpoch:r.ServerEpoch,SessionID:r.Binding.GameSessionID,SetupDigest:r.Binding.SetupDigest,DelayMS:delay,IssuedAt:n,DispatchUntil:deadline}
  if prior:=g.TeacherStart;prior!=nil{
   if prior.CommandID!=command||prior.EvidenceDigest!=approval.EvidenceDigest||prior.DelayMS!=delay{return errPreparation};approval=*prior
  }
  var e error
  state,e=p.authority.startTeacherOffer(room,approval,func(cur Room,v teacherStartApproval)bool{return cur.ID==room&&cur.StudentGate!=nil&&cur.StudentGate.Teacher!=nil&&*cur.StudentGate.Teacher==*g.Teacher&&v==approval})
  return e
 })
 return state,e
}
