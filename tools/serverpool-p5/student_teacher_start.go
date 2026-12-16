package main

import(
 "encoding/json"
 "reflect"
 api "hoja.local/game-center-student-auth-candidate/phoneapi"
)

// Distinct teacher approval, not a payment or zero-fee transaction.
// The verified coordinator derives the approval from an authenticated board
// start command and binds it to the exact selected class and signed setup.
// No student HTTP operation may create one.
type teacherStartApproval struct{
 CommandID string `json:"commandId"`
 EvidenceDigest string `json:"evidenceDigest"`
 OfferDigest string `json:"offerDigest"`
 HostBoot string `json:"hostBoot"`
 HostEpoch string `json:"hostEpoch"`
 SessionID string `json:"sessionId"`
 SetupDigest string `json:"setupDigest"`
 DelayMS int `json:"delayMs"`
 IssuedAt int64 `json:"issuedAt"`
 DispatchUntil int64 `json:"dispatchUntil"`
}
func teacherSeatsAdmitted(r Room)bool{
 g:=r.StudentGate
 if g==nil||g.Teacher==nil||g.Preparation==nil||!validStudentPreparation(r,*g.Preparation)||g.Preparation.Cancelled{return false}
 for _,s:=range g.Preparation.Seats{if !hex48(s.SessionID){return false}}
 return true
}
func validTeacherStart(r Room,p teacherStartApproval)bool{
 if !validTeacherAllocation(r)||!teacherSeatsAdmitted(r)||r.Binding==nil{return false}
 b:=r.StudentGate.Teacher
 return hex48(p.CommandID)&&hex64(p.EvidenceDigest)&&p.OfferDigest==b.OfferDigest&&p.HostBoot==r.ServerBoot&&p.HostEpoch==r.ServerEpoch&&p.SessionID==r.Binding.GameSessionID&&p.SetupDigest==r.Binding.SetupDigest&&p.DelayMS>=0&&p.DelayMS<=10000&&p.IssuedAt>0&&p.DispatchUntil>p.IssuedAt&&p.DispatchUntil-p.IssuedAt<=15000&&p.DispatchUntil<=b.StartBy&&int64(p.DelayMS)<b.StartBy-p.IssuedAt
}
func teacherPreparePayload(r Room,server string,raw json.RawMessage,now int64)bool{
 g:=r.StudentGate
 if g==nil||g.TeacherAbort!=nil||g.TeacherStart==nil||!validTeacherStart(r,*g.TeacherStart)||r.Active||r.Complete||r.Quarantined||r.Server!=server{return false}
 p:=g.TeacherStart
 if now<p.IssuedAt||now>=p.DispatchUntil||int64(p.DelayMS)>=g.Teacher.StartBy-now{return false}
 var fields map[string]json.RawMessage;var v struct{SessionID string `json:"sessionId"`;DelayMS int `json:"delayMs"`}
 return uniqueControlJSON(raw)==nil&&json.Unmarshal(raw,&fields)==nil&&len(fields)==2&&fields["sessionId"]!=nil&&fields["delayMs"]!=nil&&json.Unmarshal(raw,&v)==nil&&v.SessionID==p.SessionID&&v.DelayMS==p.DelayMS
}
// Persist exactly one verified approval. A missing/lost host reply is not
// retried by changing the command or the delay. Existing gameMutation owns
// the durable prepare dispatch fence; an unresolved outcome stays pending.
func(a studentTeacherInvitationAuthority)approveTeacherStart(id string,p teacherStartApproval,verify func(Room,teacherStartApproval)bool)error{
 m:=a.m;if m==nil||verify==nil{return errPreparation}
 r,ok:=m.studentStartSnapshot(id)
 if !ok||teacherAborted(r)||!validTeacherStart(r,p)||r.Quarantined{return errPreparation}
 if r.StudentGate.TeacherStart!=nil{
  if *r.StudentGate.TeacherStart==p&&verify(r,p){return nil};return errPreparation
 }
 if !a.teacherFresh(r)||!m.studentHostReady(r)||!verify(r,p)||!a.teacherFresh(r){return errPreparation}
 m.controlMu.Lock();defer m.controlMu.Unlock()
 return m.change(func(d *persisted)(bool,error){
  cur,ok:=d.Rooms[id];n:=m.now().UnixMilli()
  if !ok||!reflect.DeepEqual(r,cur)||!m.preparationLiveLocked(cur)||n<p.IssuedAt||n>=p.DispatchUntil||int64(p.DelayMS)>=cur.StudentGate.Teacher.StartBy-n{return false,errPreparation}
  for _,x:=range d.Rooms{if x.StudentGate!=nil&&x.StudentGate.TeacherStart!=nil{v:=x.StudentGate.TeacherStart;if v.CommandID==p.CommandID||v.EvidenceDigest==p.EvidenceDigest{return false,errPreparation}}}
  g:=*cur.StudentGate;g.TeacherStart=&p;cur.StudentGate=&g;d.Rooms[id]=cur;return true,nil
 })
}
func(a studentTeacherInvitationAuthority)startTeacherOffer(id string,p teacherStartApproval,verify func(Room,teacherStartApproval)bool)(string,error){
 if e:=a.approveTeacherStart(id,p,verify);e!=nil{return "pending",e}
 m:=a.m;r,ok:=m.studentStartSnapshot(id);if !ok||r.StudentGate.TeacherStart==nil||*r.StudentGate.TeacherStart!=p{return "pending",errPreparation}
 if r.Active||r.Complete{if studentStartAllowedSnapshot(m,r){return "started",nil};return "pending",errPreparation}
 m.mu.RLock();prior:=false;for _,x:=range m.data.ControlReceipts{if x.Room==id&&x.Action=="prepare"{prior=true;break}};m.mu.RUnlock()
 if !prior&&(!a.teacherFresh(r)||!m.studentHostReady(r)){return "pending",errPreparation}
 body,_:=json.Marshal(map[string]int{"delayMs":p.DelayMS})
 if _,e:=m.controlPrepare(id,body);e!=nil{return "pending",e}
 return "started",nil
}
func studentStartAllowedSnapshot(m *Main,r Room)bool{
 m.mu.RLock();defer m.mu.RUnlock();cur,ok:=m.data.Rooms[r.ID];return ok&&reflect.DeepEqual(cur,r)&&studentStartAllowed(m.data,cur)
}
func teacherGrantID(r Room,s preparationSeat)string{
 g:=r.StudentGate;raw,_:=json.Marshal([]string{"hoja-teacher-grant-v1",g.MatchID,s.AttemptID,s.AdmissionID,g.TeacherStart.CommandID,g.Teacher.OfferDigest})
 return controlDigest(raw)
}
func(m *Main)projectTeacherGrantLocked(r Room,s preparationSeat)api.Attempt{
 pending:=pendingStudentAttempt(s.AttemptID);g:=r.StudentGate
 if g.TeacherStart==nil||!validTeacherStart(r,*g.TeacherStart)||!r.Active||r.Complete||r.Quarantined||!studentStartAllowed(m.data,r)||!m.liveLocked(r.Server)||!hex48(s.SessionID){return pending}
 sess:=m.sessions[r.Server];if sess.Boot!=r.ServerBoot||sess.Epoch!=r.ServerEpoch{return pending}
 b:=g.Teacher
 return api.Attempt{State:"granted",Grant:&api.Grant{GrantID:teacherGrantID(r,s),MatchID:g.MatchID,AttemptID:s.AttemptID,GameID:frozenGameID(r.Game),Mode:"teacher",StartBy:b.StartBy,WarningAt:b.StopAt,StopAt:b.StopAt,Payment:"free"}}
}
