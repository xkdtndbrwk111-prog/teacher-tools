package main
import "reflect"

// Narrow durable cancellation: only a reservation for which no host setup
// intent, control command, admission credential, or charge intent ever existed.
// Never infer this from an expired offer, network loss, or a browser click.
type studentPrebindCancel struct {
 CommandID string `json:"commandId"`
 MatchID string `json:"matchId"`
 RosterDigest string `json:"rosterDigest"`
}
func prebindCancelled(r Room)bool{return r.StudentGate!=nil&&r.StudentGate.PrebindCancel!=nil}
func validPrebindCancel(d persisted,r Room,p studentPrebindCancel)bool{
 g:=r.StudentGate
 if g==nil||g.Admission==nil||!validScoped(r,*g.Admission)||!hex48(p.CommandID)||p.MatchID!=g.MatchID||p.RosterDigest!=g.Admission.RosterDigest||r.Binding!=nil||r.BoardRoom!=nil||r.Active||r.Complete||r.Quarantined||r.ResultID!=""||r.ResultDigest!=""||len(r.Roster)!=0||r.ScoreSeq!=0||g.Preparation!=nil||g.Payment!=nil||g.ChargeIntent!=nil||g.Abort!=nil||g.TeacherStart!=nil||g.TeacherResult!=nil||g.TeacherAbort!=nil||g.TeacherRequalification!=nil||g.Settlement!=nil||g.SettlementIntent!=nil{return false}
 for _,x:=range d.ControlReceipts{if x.Room==r.ID{return false}}
 for _,x:=range d.Results{if x.Room==r.ID{return false}}
 for _,x:=range d.Rooms{if x.ID!=r.ID&&prebindCancelled(x)&&x.StudentGate.PrebindCancel.CommandID==p.CommandID{return false}}
 return true
}
func cancelledBeforeBinding(d persisted,r Room)bool{return prebindCancelled(r)&&validPrebindCancel(d,r,*r.StudentGate.PrebindCancel)}
// Trusted coordinator must prove the exact cancellation authorization and
// arrange volatile lobby/offer closure. The tombstone retains every original
// ID, and stale calls cannot bind, mutate or reuse the cancelled reservation.
// No new student or board HTTP route; no refund or fake result/ACK.
func(m *Main) cancelBeforeBinding(id string,p studentPrebindCancel,verify func(Room,studentPrebindCancel)bool)error{
 if verify==nil{return errPreparation}
 m.mu.RLock();r,ok:=m.data.Rooms[id]
 if !ok||m.storageFault||!validPrebindCancel(m.data,r,p){m.mu.RUnlock();return errPreparation}
 r=cloneState(persisted{Rooms:map[string]Room{id:r}}).Rooms[id];m.mu.RUnlock()
 if !verify(r,p){return errPreparation}
 m.controlMu.Lock();defer m.controlMu.Unlock()
 return m.change(func(d *persisted)(bool,error){
  cur,ok:=d.Rooms[id];if !ok||!reflect.DeepEqual(cur,r)||!validPrebindCancel(*d,cur,p){return false,errPreparation}
  g:=*cur.StudentGate
  if g.PrebindCancel!=nil{if *g.PrebindCancel==p{return false,nil};return false,errPreparation}
  g.PrebindCancel=&p;cur.StudentGate=&g;d.Rooms[id]=cur;return true,nil
 })
}
