package main

import(
 "encoding/json"
 "reflect"
)

// Candidate trusted supervisor evidence only. A teacher cancel request,
// expired lease, missing heartbeat or student hint is NOT proof that the
// host is fenced and no result can appear. Keep quarantine until separate
// host cleanup/requalification; never fabricate a normal result or ACK.
type teacherAbortProof struct{
 EvidenceID string `json:"evidenceId"`
 EvidenceDigest string `json:"evidenceDigest"`
 OfferDigest string `json:"offerDigest"`
 MatchID string `json:"matchId"`
 HostBoot string `json:"hostBoot"`
 HostEpoch string `json:"hostEpoch"`
 SessionID string `json:"sessionId"`
 SetupDigest string `json:"setupDigest"`
 Outcome string `json:"outcome"`
}
type teacherAbortReceipt struct{
 Proof teacherAbortProof `json:"proof"`
 ReceiptID string `json:"receiptId"`
 Status string `json:"status"`
}
func teacherAborted(r Room)bool{return r.StudentGate!=nil&&r.StudentGate.TeacherAbort!=nil}
func teacherAbortReceiptFor(r Room,p teacherAbortProof)teacherAbortReceipt{
 raw,_:=json.Marshal([]string{"hoja-teacher-abort-v1",r.ID,p.MatchID,p.OfferDigest,p.HostBoot,p.HostEpoch,p.SessionID,p.SetupDigest,p.EvidenceID,p.EvidenceDigest,p.Outcome})
 return teacherAbortReceipt{Proof:p,ReceiptID:controlDigest(raw),Status:"not-charged"}
}
func validTeacherAbort(d persisted,r Room,v teacherAbortReceipt)bool{
 g:=r.StudentGate;p:=v.Proof
 if !validTeacherAllocation(r)||g.TeacherResult!=nil||g.Preparation==nil||!validStudentPreparation(r,*g.Preparation)||r.Binding==nil||r.Complete||r.ResultID!=""||!r.Quarantined||!validID(p.EvidenceID)||!hex64(p.EvidenceDigest)||p.OfferDigest!=g.Teacher.OfferDigest||p.MatchID!=g.MatchID||p.HostBoot!=r.ServerBoot||p.HostEpoch!=r.ServerEpoch||p.SessionID!=r.Binding.GameSessionID||p.SetupDigest!=r.Binding.SetupDigest{return false}
 if p.Outcome!="confirmed-fault"&&p.Outcome!="confirmed-not-started"{return false}
 for _,x:=range d.Results{if x.Room==r.ID{return false}}
 if p.Outcome=="confirmed-not-started"{
  if r.Active{return false}
  for _,x:=range d.ControlReceipts{if x.Room==r.ID&&x.Action=="prepare"&&x.Status=="ok"{return false}}
 }
 return v==teacherAbortReceiptFor(r,p)
}
func(m *Main)confirmTeacherAbort(id string,p teacherAbortProof,verify func(Room,teacherAbortProof)bool)error{
 if verify==nil{return errPreparation}
 r,ok:=m.studentStartSnapshot(id);if !ok||!validTeacherAllocation(r){return errPreparation}
 if teacherAborted(r){
  m.mu.RLock();defer m.mu.RUnlock()
  cur,ok:=m.data.Rooms[id];if ok&&reflect.DeepEqual(cur,r)&&validTeacherAbort(m.data,r,*r.StudentGate.TeacherAbort)&&r.StudentGate.TeacherAbort.Proof==p{return nil};return errPreparation
 }
 if !verify(r,p){return errPreparation}
 m.controlMu.Lock();defer m.controlMu.Unlock()
 return m.change(func(d *persisted)(bool,error){
  cur,ok:=d.Rooms[id];if !ok||!reflect.DeepEqual(cur,r){return false,errPreparation}
  cur.Quarantined=true;cur.QuarantineReason="teacher-abort-awaiting-host-cleanup"
  v:=teacherAbortReceiptFor(cur,p)
  if !validTeacherAbort(*d,cur,v){return false,errPreparation}
  for _,x:=range d.Rooms{
   if x.StudentGate==nil{continue}
   if q:=x.StudentGate.TeacherAbort;q!=nil&&(q.Proof.EvidenceID==p.EvidenceID||q.Proof.EvidenceDigest==p.EvidenceDigest||q.ReceiptID==v.ReceiptID){return false,errPreparation}
   if q:=x.StudentGate.Abort;q!=nil&&(q.Proof.EvidenceID==p.EvidenceID||q.Proof.EvidenceDigest==p.EvidenceDigest){return false,errPreparation}
  }
  g:=*cur.StudentGate;g.TeacherAbort=&v;cur.StudentGate=&g;d.Rooms[id]=cur;return true,nil
 })
}
