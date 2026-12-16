package main

import (
 "crypto/rand"
 "fmt"
 auth "hoja.local/game-center-student-auth-candidate"
)

// A persisted dispatch fence, not a board receipt. The caller may dispatch a
// debit only on the first successful begin, after all individual consents and
// an independently verified live host/policy/lobby barrier. Unknown outcomes
// are queried by the same transaction ID, never automatically sent again.
type studentChargeIntent struct {
 TxID string `json:"txId"`
 Fee int `json:"fee"`
 WarningAt int64 `json:"warningAt"`
 StopAt int64 `json:"stopAt"`
 StartBy int64 `json:"startBy"`
}
func chargeUUID()(string,error){
 var b [16]byte;if _,e:=rand.Read(b[:]);e!=nil{return "",e}
 b[6]=(b[6]&15)|64;b[8]=(b[8]&63)|128
 return fmt.Sprintf("%x-%x-%x-%x-%x",b[:4],b[4:6],b[6:8],b[8:10],b[10:]),nil
}
func allStudentConsents(r Room)bool{
 if r.StudentGate==nil||r.StudentGate.Preparation==nil{return false}
 p:=r.StudentGate.Preparation
 if !validStudentPreparation(r,*p)||p.Cancelled{return false}
 for _,s:=range p.Seats{if !validID(s.ConsentRequestID){return false}}
 return true
}
func validStudentChargeIntent(r Room,c studentChargeIntent)bool{
 return allStudentConsents(r)&&r.StudentGate.Teacher==nil&&validID(c.TxID)&&c.Fee>=0&&c.StartBy>0&&c.StartBy<=c.WarningAt&&c.StopAt-c.WarningAt==30000&&c.StartBy<=r.StudentGate.Preparation.ExpiresAt
}
func studentChargeMatchesPayment(r Room,p studentPayment)bool{
 c:=r.StudentGate.ChargeIntent
 return c!=nil&&validStudentChargeIntent(r,*c)&&p.TxID==c.TxID&&p.Fee==c.Fee&&p.StartBy==c.StartBy&&p.StopAt==c.StopAt
}
func(m *Main) recordStudentConsent(roomID string,principal auth.Principal,attempt,request string,revision int,verified bool)error{
 if !verified||!validID(attempt)||!validID(request){return errPreparation}
 return m.change(func(d *persisted)(bool,error){
  r,ok:=d.Rooms[roomID];if !ok||studentAborted(r)||r.StudentGate==nil||r.StudentGate.Teacher!=nil||r.StudentGate.Preparation==nil{return false,errPreparation}
  g:=*r.StudentGate;p:=*g.Preparation
  if p.RoomRevision!=revision||p.Cancelled{return false,errPreparation}
  _,ok=scopedMember(r,scopedPrincipal{School:principal.Scope.School,Class:principal.Scope.Class,StudentID:principal.StudentID,AttemptID:attempt})
  if !ok{return false,errPreparation}
  for i,s:=range p.Seats{if s.AttemptID==attempt{
   if s.ConsentRequestID==request{return false,nil}
   if s.ConsentRequestID!=""||g.ChargeIntent!=nil||g.Payment!=nil||!m.preparationLiveLocked(r){return false,errPreparation}
   p.Seats=append([]preparationSeat(nil),p.Seats...);p.Seats[i].ConsentRequestID=request
   g.Preparation=&p;r.StudentGate=&g;d.Rooms[roomID]=r;return true,nil
  }}
  return false,errPreparation
 })
}
// The evidence arguments come from a trusted all-seat coordinator, not from
// student JSON. The verified flag is an isolated test port, not proof itself.
func(m *Main) beginStudentCharge(roomID string,revision int,policy string,fee int,warning,stop,startBy int64,verified bool)(studentChargeIntent,bool,error){
 var out studentChargeIntent;dispatch:=false
 if !verified{return out,false,errPreparation}
 e:=m.change(func(d *persisted)(bool,error){
  r,ok:=d.Rooms[roomID];if !ok||studentAborted(r)||r.StudentGate==nil||r.StudentGate.Teacher!=nil||r.StudentGate.Preparation==nil{return false,errPreparation}
  g:=*r.StudentGate;p:=g.Preparation
  if p.RoomRevision!=revision||p.PolicyRevision!=policy||p.Cancelled{return false,errPreparation}
  if old:=g.ChargeIntent;old!=nil{
   if old.Fee!=fee||old.WarningAt!=warning||old.StopAt!=stop||old.StartBy!=startBy{return false,errPreparation}
   out=*old;return false,nil
  }
  if g.Payment!=nil||!m.preparationLiveLocked(r)||!allStudentConsents(r)||m.now().UnixMilli()>=startBy{return false,errPreparation}
  tx,e:=chargeUUID();if e!=nil{return false,e}
  out=studentChargeIntent{tx,fee,warning,stop,startBy}
  if !validStudentChargeIntent(r,out){return false,errPreparation}
  g.ChargeIntent=&out;r.StudentGate=&g;d.Rooms[roomID]=r;dispatch=true;return true,nil
 })
 if e!=nil{return studentChargeIntent{},false,e};return out,dispatch,nil
}
