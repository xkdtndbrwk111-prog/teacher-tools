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
}
var errStudentHostRequalification=errors.New("student host requalification unavailable")
func validStudentHostRequalification(r Room,a studentAbort,p studentHostRequalification)bool{
 return a.Status!=""&&validID(a.ReceiptID)&&validID(p.EvidenceID)&&hex64(p.EvidenceDigest)&&
 p.EvidenceID!=a.Proof.EvidenceID&&p.EvidenceDigest!=a.Proof.EvidenceDigest&&p.AbortEvidenceDigest==a.Proof.EvidenceDigest&&p.ReceiptID==a.ReceiptID&&
 p.RoomID==r.ID&&p.Server==r.Server&&p.MatchID==a.Proof.MatchID&&p.TxID==a.Proof.TxID&&
 p.OldBoot==r.ServerBoot&&p.OldEpoch==r.ServerEpoch&&hex48(p.NewBoot)&&hex64(p.NewEpoch)&&p.NewBoot!=p.OldBoot&&p.NewEpoch!=p.OldEpoch
}
// No student/board HTTP route. The verifier is a trusted candidate port,
// not a production supervisor implementation or a caller-supplied boolean.
func(m *Main) recordStudentHostRequalification(id string,p studentHostRequalification,verify func(Room,Session,studentHostRequalification)bool)error{
 if verify==nil{return errStudentHostRequalification}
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
  if a.Requalification!=nil{if *a.Requalification==p{return false,nil};return false,errStudentHostRequalification}
  a.Requalification=&p;g.Abort=&a;cur.StudentGate=&g;d.Rooms[id]=cur;return true,nil
 })
}
