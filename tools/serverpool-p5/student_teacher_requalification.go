package main

import "reflect"

// Teacher recovery has no ledger transaction. The historical free abort
// remains immutable and quarantined. The two independent supervisor proofs
// authorize only the exact clean replacement host identity, not the old room.
func validTeacherRequalification(d persisted,r Room,p studentHostRequalification)bool{
 if !teacherAborted(r)||!validTeacherAbort(d,r,*r.StudentGate.TeacherAbort){return false}
 a:=r.StudentGate.TeacherAbort
 return p.TxID==""&&validID(p.EvidenceID)&&hex64(p.EvidenceDigest)&&p.EvidenceID!=a.Proof.EvidenceID&&p.EvidenceDigest!=a.Proof.EvidenceDigest&&p.AbortEvidenceDigest==a.Proof.EvidenceDigest&&p.ReceiptID==a.ReceiptID&&
 p.RoomID==r.ID&&p.Server==r.Server&&p.MatchID==a.Proof.MatchID&&p.OldBoot==r.ServerBoot&&p.OldEpoch==r.ServerEpoch&&hex48(p.NewBoot)&&hex64(p.NewEpoch)&&p.NewBoot!=p.OldBoot&&p.NewEpoch!=p.OldEpoch&&
 (p.Activation==nil||validStudentHostActivation(p,*p.Activation)&&p.Activation.EvidenceID!=a.Proof.EvidenceID)
}
func(m *Main)teacherReplacementLive(d persisted,r Room,s Session,p studentHostRequalification)bool{
 if m.storageFault||!validTeacherRequalification(d,r,p)||!m.liveLocked(r.Server)||s.ID!=r.Server||s.Boot!=p.NewBoot||s.Epoch!=p.NewEpoch{return false}
 en,ok:=m.cfg.Servers[r.Server]
 return ok&&en.Qualified&&en.ExternalUsed!=nil&&*en.ExternalUsed==0&&en.ControlEndpoint!=""
}
func usedTeacherRecoveryEvidence(d persisted,room,id,digest string)bool{
 for _,x:=range d.Rooms{
  if x.ID==room||x.StudentGate==nil{continue}
  g:=x.StudentGate
  if g.TeacherAbort!=nil&&(g.TeacherAbort.Proof.EvidenceID==id||g.TeacherAbort.Proof.EvidenceDigest==digest){return true}
  var p *studentHostRequalification
  if g.Abort!=nil{if g.Abort.Proof.EvidenceID==id||g.Abort.Proof.EvidenceDigest==digest{return true};p=g.Abort.Requalification}
  if g.TeacherRequalification!=nil{p=g.TeacherRequalification}
  if p!=nil&&(p.EvidenceID==id||p.EvidenceDigest==digest||p.Activation!=nil&&(p.Activation.EvidenceID==id||p.Activation.EvidenceDigest==digest)){return true}
 }
 return false
}
func(m *Main)recordTeacherHostRequalification(id string,p studentHostRequalification,verify func(Room,Session,studentHostRequalification)bool)error{
 if verify==nil||p.Activation!=nil{return errStudentHostRequalification}
 eligible:=func(d persisted,r Room,s Session)bool{return m.teacherReplacementLive(d,r,s,p)&&!usedTeacherRecoveryEvidence(d,r.ID,p.EvidenceID,p.EvidenceDigest)}
 m.mu.RLock();r,ok:=m.data.Rooms[id];s:=m.sessions[r.Server]
 if !ok||!eligible(m.data,r,s){m.mu.RUnlock();return errStudentHostRequalification}
 r=cloneState(persisted{Rooms:map[string]Room{id:r}}).Rooms[id];m.mu.RUnlock()
 if !verify(r,s,p){return errStudentHostRequalification}
 m.controlMu.Lock();defer m.controlMu.Unlock()
 return m.change(func(d *persisted)(bool,error){
  cur,ok:=d.Rooms[id];now:=m.sessions[cur.Server]
  if !ok||!reflect.DeepEqual(cur,r)||!eligible(*d,cur,now)||now.Endpoint!=s.Endpoint{return false,errStudentHostRequalification}
  g:=*cur.StudentGate
  if g.TeacherRequalification!=nil{prev:=*g.TeacherRequalification;prev.Activation=nil;if prev==p{return false,nil};return false,errStudentHostRequalification}
  g.TeacherRequalification=&p;cur.StudentGate=&g;d.Rooms[id]=cur;return true,nil
 })
}
// verify must also establish that the old teacher offer is closed and no
// old student admission is actionable. No automatic approval on discovery.
func(m *Main)activateTeacherHost(id string,a studentHostActivation,verify func(Room,Session,studentHostActivation)bool)error{
 if verify==nil{return errStudentHostRequalification}
 eligible:=func(d persisted,r Room,s Session)bool{
  if !teacherAborted(r)||r.StudentGate.TeacherRequalification==nil{return false}
  p:=r.StudentGate.TeacherRequalification
  if !m.teacherReplacementLive(d,r,s,*p)||!validStudentHostActivation(*p,a)||a.EvidenceID==r.StudentGate.TeacherAbort.Proof.EvidenceID||usedTeacherRecoveryEvidence(d,r.ID,a.EvidenceID,a.EvidenceDigest){return false}
  for _,x:=range d.Rooms{if x.ID!=r.ID&&x.Server==r.Server&&!x.Complete&&!rearmedStudentRoom(d,x,s){return false}}
  return m.deviceGroupAvailableLocked(d,r.Server)
 }
 m.mu.RLock();r,ok:=m.data.Rooms[id];s:=m.sessions[r.Server]
 if !ok||!eligible(m.data,r,s){m.mu.RUnlock();return errStudentHostRequalification}
 r=cloneState(persisted{Rooms:map[string]Room{id:r}}).Rooms[id];m.mu.RUnlock()
 if !verify(r,s,a){return errStudentHostRequalification}
 m.controlMu.Lock();defer m.controlMu.Unlock()
 return m.change(func(d *persisted)(bool,error){
  cur,ok:=d.Rooms[id];now:=m.sessions[cur.Server]
  if !ok||!reflect.DeepEqual(cur,r)||!eligible(*d,cur,now)||now.Endpoint!=s.Endpoint{return false,errStudentHostRequalification}
  g:=*cur.StudentGate;p:=*g.TeacherRequalification
  if p.Activation!=nil{if *p.Activation==a{return false,nil};return false,errStudentHostRequalification}
  p.Activation=&a;g.TeacherRequalification=&p;cur.StudentGate=&g;d.Rooms[id]=cur;return true,nil
 })
}
