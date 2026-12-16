package main

import (
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 auth "hoja.local/game-center-student-auth-candidate"
 api "hoja.local/game-center-student-auth-candidate/phoneapi"
)

// Candidate-only read projection of P5's durable match evidence.
// No browser hint, payment intent, or committed debit alone is a launch grant.
// Only friends scoped games are covered; teacher/solo remain separate.
// Context and consent ports must be provided explicitly by a trusted coordinator.
type studentProjectionAuthority struct {
 m *Main
 context func(auth.Principal)(api.Context,error)
 consent func(auth.Principal,api.Start)error
}
func pendingStudentAttempt(attempt string)api.Attempt{return api.Attempt{State:"pending",AttemptID:attempt}}
func(a studentProjectionAuthority)Context(p auth.Principal)(api.Context,error){
 if a.context==nil{return api.Context{},errPreparation};return a.context(p)
}
func(a studentProjectionAuthority)Start(p auth.Principal,q api.Start)(api.Attempt,error){
 if a.consent==nil||q.Mode!="friends"||a.consent(p,q)!=nil{return pendingStudentAttempt(q.AttemptID),errPreparation}
 // Consent is not a debit or grant. Start/settle orchestrators own mutations.
 return a.Lookup(p,q.AttemptID)
}
func projectedGrantID(r Room,s preparationSeat)string{
 raw,_:=json.Marshal([]string{"hoja-friends-grant-v1",r.StudentGate.MatchID,s.AttemptID,s.AdmissionID,r.StudentGate.Payment.TxID})
 sum:=sha256.Sum256(raw);return hex.EncodeToString(sum[:])
}
// Match exact principal even for completed/aborted rooms: scopedMember()
// intentionally rejects terminal rooms, which still need receipt lookup.
func(m *Main)projectStudentAttempt(p auth.Principal,attempt string)api.Attempt{
 m.mu.RLock();defer m.mu.RUnlock()
 return m.projectStudentAttemptLocked(p,attempt)
}
func(m *Main)projectStudentAttemptLocked(p auth.Principal,attempt string)api.Attempt{
 pending:=pendingStudentAttempt(attempt)
 if !validID(attempt){return pending}
 if m.storageFault{return pending}
 var r Room;var seat preparationSeat;found:=false
 for _,v:=range m.data.Rooms{
  g:=v.StudentGate
  if g==nil||g.Admission==nil||g.Preparation==nil||!validStudentPreparation(v,*g.Preparation)||g.Admission.School!=p.Scope.School||g.Admission.Class!=p.Scope.Class{continue}
  for _,x:=range g.Admission.Members{
   if x.StudentID!=p.StudentID||x.AttemptID!=attempt{continue}
   for _,s:=range g.Preparation.Seats{if s.AttemptID==attempt{
    if found{return pending};r=v;seat=s;found=true
   }}
  }
 }
 if !found{return pending}
 g:=r.StudentGate
 terminal:=func(id,status string)api.Attempt{return api.Attempt{State:"terminal",Receipt:&api.Receipt{ReceiptID:id,MatchID:g.MatchID,AttemptID:attempt,Status:status}}}
 if g.Abort!=nil{
  if validStudentAbort(r,*g.Abort)&&g.Abort.Status!=""{return terminal(g.Abort.ReceiptID,g.Abort.Status)}
  return pending
 }
 if g.Settlement!=nil{
  x,ok:=m.data.Results[r.ResultID]
  if ok&&x.Acked&&!r.Quarantined&&!r.Active&&studentACKAllowed(m.data,r,x.ID,x.GameDigest){return terminal(g.Settlement.ReceiptID,g.Settlement.Status)}
  return pending
 }
 if g.Teacher!=nil{
  if g.TeacherAbort!=nil{if validTeacherAbort(m.data,r,*g.TeacherAbort){return terminal(g.TeacherAbort.ReceiptID,g.TeacherAbort.Status)};return pending}
  if g.TeacherResult!=nil{ x,ok:=m.data.Results[r.ResultID];if ok&&x.Acked&&!r.Active&&!r.Quarantined&&studentACKAllowed(m.data,r,x.ID,x.GameDigest){return terminal(g.TeacherResult.ReceiptID,"free")};return pending }
  return m.projectTeacherGrantLocked(r,seat)
 }
 if g.Preparation.Cancelled||r.Complete||r.Quarantined||!r.Active||g.Payment==nil||g.ChargeIntent==nil||!validStudentPayment(r,*g.Payment)||!studentStartAllowed(m.data,r)||!m.liveLocked(r.Server){return pending}
 sess:=m.sessions[r.Server];if sess.Boot!=r.ServerBoot||sess.Epoch!=r.ServerEpoch{return pending}
 game:=frozenGameID(r.Game);if game==""{return pending}
 c:=g.ChargeIntent
 return api.Attempt{State:"granted",Grant:&api.Grant{GrantID:projectedGrantID(r,seat),MatchID:g.MatchID,AttemptID:attempt,GameID:game,Mode:"friends",StartBy:c.StartBy,WarningAt:c.WarningAt,StopAt:c.StopAt,Payment:"committed"}}
}
func(a studentProjectionAuthority)Lookup(p auth.Principal,attempt string)(api.Attempt,error){
 if a.m==nil{return pendingStudentAttempt(attempt),errPreparation}
 return a.m.projectStudentAttempt(p,attempt),nil
}
func(a studentProjectionAuthority)Settlement(p auth.Principal,attempt string)(api.Attempt,error){
 v,e:=a.Lookup(p,attempt);if v.State!="terminal"{v=pendingStudentAttempt(attempt)};return v,e
}
func(a studentProjectionAuthority)Started(p auth.Principal,attempt,grant string)error{
 v,e:=a.Lookup(p,attempt)
 if e!=nil||v.Grant==nil||v.Grant.GrantID!=grant{return errPreparation}
 // Acknowledge the client's report only; it never starts/promotes a host.
 return nil
}
func(a studentProjectionAuthority)EndHint(p auth.Principal,attempt,match,reason string)(api.Attempt,error){
 v,e:=a.Settlement(p,attempt);if v.Receipt!=nil&&v.Receipt.MatchID!=match{return pendingStudentAttempt(attempt),errPreparation}
 // Client reason is never authoritative; no settlement is initiated here.
 return v,e
}

type studentHostBarrier struct{
 Version int `json:"version"`
 State string `json:"state"`
 AttemptID string `json:"attemptId"`
 MatchID string `json:"matchId,omitempty"`
 GrantID string `json:"grantId,omitempty"`
 SessionID string `json:"sessionId,omitempty"`
}
func(a studentProjectionAuthority) HostBarrier(p auth.Principal,attempt,grant,session string)studentHostBarrier{
 pending:=studentHostBarrier{Version:1,State:"pending",AttemptID:attempt}
 if a.m==nil||!validID(attempt)||!hex64(grant)||!hex48(session){return pending}
 m:=a.m;m.mu.RLock();defer m.mu.RUnlock()
 v:=m.projectStudentAttemptLocked(p,attempt)
 if v.Grant==nil||v.Grant.GrantID!=grant||m.now().UnixMilli()>=v.Grant.StartBy{return pending}
 // Projection already checked unique principal, accepted signed prepare and
 // live host epoch. Require the original non-secret signed seat session too.
 for _,r:=range m.data.Rooms{
  g:=r.StudentGate;if g==nil||g.MatchID!=v.Grant.MatchID||g.Preparation==nil||g.Admission==nil{continue}
  for _,x:=range g.Preparation.Seats{if x.AttemptID==attempt&&x.SessionID==session{
   return studentHostBarrier{Version:1,State:"ready",AttemptID:attempt,MatchID:g.MatchID,GrantID:grant,SessionID:session}
  }}
 }
 return pending
}

type studentHostOutcome struct{
 Version int `json:"version"`
 State string `json:"state"`
 AttemptID string `json:"attemptId"`
 MatchID string `json:"matchId,omitempty"`
 GrantID string `json:"grantId,omitempty"`
 Reason string `json:"reason,omitempty"`
}
// Read of a verified durable P5 result or conclusive fault fence, independent
// of board settlement response. A renderer's finished frame is not proof.
func(a studentProjectionAuthority) HostOutcome(p auth.Principal,attempt,grant,match string)studentHostOutcome{
 pending:=studentHostOutcome{Version:1,State:"pending",AttemptID:attempt}
 if a.m==nil||!validID(attempt)||!hex64(grant)||!validID(match){return pending}
 m:=a.m;m.mu.RLock();defer m.mu.RUnlock()
 if m.storageFault{return pending}
 var r Room;var seat preparationSeat;found:=false
 for _,v:=range m.data.Rooms{
  g:=v.StudentGate
  if g==nil||g.Admission==nil||g.Preparation==nil||!validStudentPreparation(v,*g.Preparation)||g.Admission.School!=p.Scope.School||g.Admission.Class!=p.Scope.Class{continue}
  for _,x:=range g.Admission.Members{if x.StudentID==p.StudentID&&x.AttemptID==attempt{
   for _,s:=range g.Preparation.Seats{if s.AttemptID==attempt{if found{return pending};r=v;seat=s;found=true}}
  }}
 }
 if !found{return pending}
 g:=r.StudentGate
 if g.MatchID!=match||seat.SessionID==""{return pending}
 if g.Teacher!=nil{if g.TeacherStart==nil||!validTeacherStart(r,*g.TeacherStart)||!studentStartAllowed(m.data,r)||teacherGrantID(r,seat)!=grant{return pending}}else if g.Payment==nil||!validStudentPayment(r,*g.Payment)||projectedGrantID(r,seat)!=grant{return pending}
 // Only the original paid/started match with durable verified fault evidence.
 // Silence, heartbeat failure, student report and a missing result are not proof.
 if g.Abort!=nil{
  if g.Abort.Proof.Outcome=="confirmed-fault"&&validStudentAbort(r,*g.Abort)&&studentStartAllowed(m.data,r){
   return studentHostOutcome{Version:1,State:"confirmed",AttemptID:attempt,MatchID:match,GrantID:grant,Reason:"server-fault"}
  };return pending
 }
 if g.TeacherAbort!=nil{
  if validTeacherAbort(m.data,r,*g.TeacherAbort)&&g.TeacherAbort.Proof.Outcome=="confirmed-fault"&&studentStartAllowed(m.data,r){return studentHostOutcome{Version:1,State:"confirmed",AttemptID:attempt,MatchID:match,GrantID:grant,Reason:"server-fault"}};return pending
 }
 if !r.Complete{return pending}
 x,ok:=m.data.Results[r.ResultID]
 if !ok||x.Room!=r.ID||x.GameDigest!=r.ResultDigest||!validGameResult(r,x.ID,x.Payload){return pending}
 return studentHostOutcome{Version:1,State:"confirmed",AttemptID:attempt,MatchID:match,GrantID:grant,Reason:"normal"}
}
