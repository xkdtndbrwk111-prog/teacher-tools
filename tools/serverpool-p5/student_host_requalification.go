package main

import (
 "errors"
 "reflect"
)

// Candidate-only durable evidence for the eventual host rearm gate. The
// supervisor must prove the original process cannot produce a result, the
// result store was checked, the replacement is clean/idle and its identity
// is authenticated. Discovery by itself is not that proof.
// This record does NOT release a host, erase quarantine, free capacity,
// fabricate a result/ACK, or authorize a new reservation.
type studentHostRequalification struct {
 EvidenceID string `json:"evidenceId"`
 EvidenceDigest string `json:"evidenceDigest"`
 AbortEvidenceDigest string `json:"abortEvidenceDigest"`
 ReceiptID string `json:"receiptId"`
 RoomID string `json:"roomId"`
 Server string `json:"server"`
 MatchID string `json:"matchId"`
 TxID string `json:"txId"`
 OldBoot string `json:"oldBoot"`
 OldEpoch string `json:"oldEpoch"`
 NewBoot string `json:"newBoot"`
 NewEpoch string `json:"newEpoch"`
 Activation *studentHostActivation `json:"activation,omitempty"`
}
var errStudentHostRequalification=errors.New("student host requalification unavailable")
func validStudentHostRequalification(r Room,a studentAbort,p studentHostRequalification)bool{
 return (p.Activation==nil||validStudentHostActivation(p,*p.Activation))&&a.Status!=""&&validID(a.ReceiptID)&&validID(p.EvidenceID)&&hex64(p.EvidenceDigest)&&
 p.EvidenceID!=a.Proof.EvidenceID&&p.EvidenceDigest!=a.Proof.EvidenceDigest&&p.AbortEvidenceDigest==a.Proof.EvidenceDigest&&p.ReceiptID==a.ReceiptID&&
 p.RoomID==r.ID&&p.Server==r.Server&&p.MatchID==a.Proof.MatchID&&p.TxID==a.Proof.TxID&&
 p.OldBoot==r.ServerBoot&&p.OldEpoch==r.ServerEpoch&&hex48(p.NewBoot)&&hex64(p.NewEpoch)&&p.NewBoot!=p.OldBoot&&p.NewEpoch!=p.OldEpoch
}
// No student/board HTTP route. The verifier is a trusted candidate port,
// not a production supervisor implementation or a caller-supplied boolean.
func(m *Main) recordStudentHostRequalification(id string,p studentHostRequalification,verify func(Room,Session,studentHostRequalification)bool)error{
 if verify==nil||p.Activation!=nil{return errStudentHostRequalification}
 eligible:=func(d persisted,r Room,s Session)bool{
  if m.storageFault||!studentAborted(r)||!validStudentAbort(r,*r.StudentGate.Abort)||!validStudentHostRequalification(r,*r.StudentGate.Abort,p)||!m.liveLocked(r.Server)||s.ID!=r.Server||s.Boot!=p.NewBoot||s.Epoch!=p.NewEpoch{return false}
  en,ok:=m.cfg.Servers[r.Server];if !ok||!en.Qualified||en.ExternalUsed==nil||*en.ExternalUsed!=0||en.ControlEndpoint==""{return false}
  for _,x:=range d.Results{if x.Room==r.ID{return false}}
  for _,x:=range d.Rooms{if x.ID==r.ID||!studentAborted(x)||x.StudentGate.Abort.Requalification==nil{continue};old:=x.StudentGate.Abort.Requalification;if old.EvidenceID==p.EvidenceID||old.EvidenceDigest==p.EvidenceDigest{return false}}
  return true
 }
 m.mu.RLock()
 r,ok:=m.data.Rooms[id];s:=m.sessions[r.Server]
 if !ok||!eligible(m.data,r,s){m.mu.RUnlock();return errStudentHostRequalification}
 r=cloneState(persisted{Rooms:map[string]Room{id:r}}).Rooms[id];m.mu.RUnlock()
 if !verify(r,s,p){return errStudentHostRequalification}
 m.controlMu.Lock();defer m.controlMu.Unlock()
 return m.change(func(d *persisted)(bool,error){
  cur,ok:=d.Rooms[id];now:=m.sessions[cur.Server]
  if !ok||!eligible(*d,cur,now)||now.Boot!=s.Boot||now.Epoch!=s.Epoch||now.Endpoint!=s.Endpoint||!reflect.DeepEqual(cur,r){return false,errStudentHostRequalification}
  g:=*cur.StudentGate;a:=*g.Abort
  if a.Requalification!=nil{old:=*a.Requalification;old.Activation=nil;if old==p{return false,nil};return false,errStudentHostRequalification}
  a.Requalification=&p;g.Abort=&a;cur.StudentGate=&g;d.Rooms[id]=cur;return true,nil
 })
}

// Separate approval after the exact replacement identity has been recorded.
// The trusted supervisor must attest current clean/idle host and closed lobby.
// No route or automatic approval from a heartbeat.
type studentHostActivation struct{
 EvidenceID string `json:"evidenceId"`
 EvidenceDigest string `json:"evidenceDigest"`
 RequalificationDigest string `json:"requalificationDigest"`
}
func validStudentHostActivation(p studentHostRequalification,a studentHostActivation)bool{
 return validID(a.EvidenceID)&&hex64(a.EvidenceDigest)&&a.EvidenceID!=p.EvidenceID&&a.EvidenceDigest!=p.EvidenceDigest&&a.EvidenceDigest!=p.AbortEvidenceDigest&&a.RequalificationDigest==p.EvidenceDigest
}
// Historical room remains quarantined, immutable and non-startable. Only the
// exact independently activated successor may ignore this old reservation.
// Another boot (including old-boot replay) fails closed; renewal is separate.
func rearmedStudentRoom(d persisted,r Room,s Session)bool{
 if cancelledBeforeBinding(d,r){return true}
 if teacherAborted(r){p:=r.StudentGate.TeacherRequalification;return p!=nil&&p.Activation!=nil&&validTeacherRequalification(d,r,*p)&&s.ID==r.Server&&s.Boot==p.NewBoot&&s.Epoch==p.NewEpoch}
 if !studentAborted(r)||!validStudentAbort(r,*r.StudentGate.Abort){return false}
 p:=r.StudentGate.Abort.Requalification
 if p==nil||p.Activation==nil||s.ID!=r.Server||s.Boot!=p.NewBoot||s.Epoch!=p.NewEpoch{return false}
 for _,x:=range d.Results{if x.Room==r.ID{return false}}
 return true
}
func(m *Main) activateStudentHost(id string,a studentHostActivation,verify func(Room,Session,studentHostActivation)bool)error{
 if verify==nil{return errStudentHostRequalification}
 eligible:=func(d persisted,r Room,s Session)bool{
  if m.storageFault||!studentAborted(r)||!validStudentAbort(r,*r.StudentGate.Abort)||!m.liveLocked(r.Server){return false}
  p:=r.StudentGate.Abort.Requalification
  if p==nil||!validStudentHostActivation(*p,a)||a.EvidenceID==r.StudentGate.Abort.Proof.EvidenceID||s.ID!=r.Server||s.Boot!=p.NewBoot||s.Epoch!=p.NewEpoch{return false}
  en,ok:=m.cfg.Servers[r.Server];if !ok||!en.Qualified||en.ExternalUsed==nil||*en.ExternalUsed!=0||en.ControlEndpoint==""{return false}
  for _,x:=range d.Results{if x.Room==r.ID{return false}}
  for _,x:=range d.Rooms{
   if x.ID==r.ID{continue}
   if studentAborted(x)&&x.StudentGate.Abort.Requalification!=nil{
    p:=x.StudentGate.Abort.Requalification
    if p.EvidenceID==a.EvidenceID||p.EvidenceDigest==a.EvidenceDigest||p.Activation!=nil&&(p.Activation.EvidenceID==a.EvidenceID||p.Activation.EvidenceDigest==a.EvidenceDigest){return false}
   }
   if x.Server==r.Server&&!x.Complete&&!rearmedStudentRoom(d,x,s){return false}
  }
  return m.deviceGroupAvailableLocked(d,r.Server)
 }
 m.mu.RLock();r,ok:=m.data.Rooms[id];s:=m.sessions[r.Server]
 if !ok||!eligible(m.data,r,s){m.mu.RUnlock();return errStudentHostRequalification}
 r=cloneState(persisted{Rooms:map[string]Room{id:r}}).Rooms[id];m.mu.RUnlock()
 if !verify(r,s,a){return errStudentHostRequalification}
 m.controlMu.Lock();defer m.controlMu.Unlock()
 return m.change(func(d *persisted)(bool,error){
  cur,ok:=d.Rooms[id];now:=m.sessions[cur.Server]
  if !ok||!eligible(*d,cur,now)||now.Boot!=s.Boot||now.Epoch!=s.Epoch||now.Endpoint!=s.Endpoint||!reflect.DeepEqual(cur,r){return false,errStudentHostRequalification}
  g:=*cur.StudentGate;ab:=*g.Abort;p:=*ab.Requalification
  if p.Activation!=nil{if *p.Activation==a{return false,nil};return false,errStudentHostRequalification}
  p.Activation=&a;ab.Requalification=&p;g.Abort=&ab;cur.StudentGate=&g;d.Rooms[id]=cur;return true,nil
 })
}
