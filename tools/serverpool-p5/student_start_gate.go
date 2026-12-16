package main

import (
 "encoding/json"
 "errors"
)

// Internal candidate evidence. No public input and no production verifier yet.
// The payment authority must verify actual roster/consent, board receipt,
// transport fence and host seat mapping before supplying this proof.
type studentPayment struct {
 MatchID string `json:"matchId"`
 ReceiptID string `json:"receiptId"`
 TxID string `json:"txId"`
 State string `json:"state"`
 RosterDigest string `json:"rosterDigest"`
 PolicyRevision string `json:"policyRevision"`
 Participants int `json:"participants"`
 Fee int `json:"fee"`
 HostBoot string `json:"hostBoot"`
 HostEpoch string `json:"hostEpoch"`
 GameSessionID string `json:"gameSessionId"`
 SetupDigest string `json:"setupDigest"`
 StartBy int64 `json:"startBy"`
 StopAt int64 `json:"stopAt"`
}
func validStudentPayment(r Room,p studentPayment)bool{
 return r.StudentGate!=nil&&r.StudentGate.Teacher==nil&&r.Binding!=nil&&preparationMatchesPayment(r,p)&&p.MatchID==r.StudentGate.MatchID&&(r.StudentGate.Admission==nil||r.StudentGate.Admission.RosterDigest==p.RosterDigest)&&validID(p.ReceiptID)&&validID(p.TxID)&&p.State=="committed"&&
 hex64(p.RosterDigest)&&validID(p.PolicyRevision)&&p.Participants==r.Seats&&p.Participants>=2&&p.Participants<=22&&p.Fee>=0&&
 p.HostBoot==r.ServerBoot&&p.HostEpoch==r.ServerEpoch&&hex48(p.GameSessionID)&&p.GameSessionID==r.Binding.GameSessionID&&
 hex64(p.SetupDigest)&&p.SetupDigest==r.Binding.SetupDigest&&p.StartBy>0&&p.StopAt>p.StartBy
}
// Atomic classification at creation; never first create an unmarked legacy room.
func(m *Main) reserveStudent(r Room,matchID string,verified bool)error{
 if !verified||!validID(matchID)||!studentScopedCapacity(r.Game,r.Seats)||r.BoardRoom!=nil{return errors.New("student reserve authority required")}
 return m.change(func(d *persisted)(bool,error){
  if old,ok:=d.Rooms[r.ID];ok{
   if old.StudentGate!=nil&&old.StudentGate.Teacher==nil&&old.StudentGate.MatchID==matchID&&old.Game==r.Game&&old.Server==r.Server&&old.Seats==r.Seats&&!old.Complete&&!studentAborted(old)&&!prebindCancelled(old)&&!old.Quarantined{return false,nil}
   return false,errors.New("student reservation conflict")
  }
  for _,old:=range d.Rooms{if old.StudentGate!=nil&&old.StudentGate.MatchID==matchID{return false,errors.New("match conflict")}}
  changed,e:=m.reserveLocked(d,r);if e!=nil||!changed{return false,e}
  v:=d.Rooms[r.ID];v.StudentGate=&studentResultGate{MatchID:matchID};d.Rooms[r.ID]=v;return true,nil
 })
}
func(m *Main) confirmStudentPayment(roomID string,p studentPayment,verified bool)error{
 if !verified{return errors.New("payment authority required")}
 return m.change(func(d *persisted)(bool,error){
  r,ok:=d.Rooms[roomID];if !ok||studentAborted(r)||!validStudentPayment(r,p){return false,errors.New("payment mismatch")}
  if r.StudentGate.Payment!=nil{if *r.StudentGate.Payment==p{return false,nil};return false,errors.New("payment conflict")}
  if r.StudentGate.Preparation!=nil&&!m.preparationLiveLocked(r){return false,errPreparation}
  if r.Active||r.Complete||r.Quarantined||!m.liveLocked(r.Server)||m.sessions[r.Server].Epoch!=r.ServerEpoch||m.now().UnixMilli()>=p.StartBy{return false,errors.New("payment stale")}
  for _,v:=range d.Rooms{if v.StudentGate!=nil&&v.StudentGate.Payment!=nil&&(v.StudentGate.Payment.TxID==p.TxID||v.StudentGate.Payment.ReceiptID==p.ReceiptID){return false,errors.New("payment reused")}}
  g:=*r.StudentGate;g.Payment=&p;r.StudentGate=&g;d.Rooms[roomID]=r;return true,nil
 })
}
func studentPreparePayload(r Room,server string,raw json.RawMessage,now int64)bool{
 if r.StudentGate==nil{return true}
 if r.StudentGate.Teacher!=nil{return teacherPreparePayload(r,server,raw,now)}
 p:=r.StudentGate.Payment
 if studentAborted(r)||p==nil||!validStudentPayment(r,*p)||r.Server!=server||r.Complete||r.Quarantined||r.Active||now>=p.StartBy{return false}
 var fields map[string]json.RawMessage
 var v struct{SessionID string `json:"sessionId"`;DelayMS int `json:"delayMs"`}
 if uniqueControlJSON(raw)!=nil||json.Unmarshal(raw,&fields)!=nil||len(fields)!=2||fields["sessionId"]==nil||fields["delayMs"]==nil||json.Unmarshal(raw,&v)!=nil{return false}
 return v.SessionID==p.GameSessionID&&v.DelayMS>=0&&v.DelayMS<=10000&&int64(v.DelayMS)<p.StartBy-now
}
// A direct legacy start call cannot promote a student room without a durable
// accepted host prepare response. Expiry after host acceptance does not erase
// the real started match; reconciliation is not a new host mutation.
func studentStartAllowed(d persisted,r Room)bool{
 if r.StudentGate==nil{return true}
 if r.StudentGate.Teacher!=nil{if r.StudentGate.TeacherStart==nil||!validTeacherStart(r,*r.StudentGate.TeacherStart){return false}}else if r.StudentGate.Payment==nil||!validStudentPayment(r,*r.StudentGate.Payment){return false}
 for _,x:=range d.ControlReceipts{if x.Room==r.ID&&x.Server==r.Server&&x.HostBoot==r.ServerBoot&&x.Action=="prepare"&&x.Status=="ok"&&studentPrepareAccepted(r,x.Payload){return true}}
 return false
}

// The frozen real host returns {round,phase,startAt}, not {accepted:true}.
// A signed successful control receipt is still required by the caller.
func studentPrepareAccepted(r Room,raw json.RawMessage)bool{
 if uniqueControlJSON(raw)!=nil{return false}
 if r.Game==hockeyGameID{var v struct{SessionID string `json:"sessionId"`; Round int `json:"round"`; Started bool `json:"started"`};return r.Binding!=nil&&json.Unmarshal(raw,&v)==nil&&v.SessionID==r.Binding.GameSessionID&&v.Round==1&&v.Started}
 var v struct{Round int `json:"round"`;Phase string `json:"phase"`;StartAt *float64 `json:"startAt"`}
 if json.Unmarshal(raw,&v)!=nil||v.Round!=1{return false}
 return v.Phase=="playing"&&v.StartAt==nil||v.Phase=="waiting"&&v.StartAt!=nil&&*v.StartAt>=0
}
