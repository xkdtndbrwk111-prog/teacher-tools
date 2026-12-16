package main

import(
 "encoding/json"
 "errors"
)

// A free completion receipt is P5's own deterministic record of a verified
// original host result and the exact durable teacher start approval. It is not
// a board ledger receipt and never invokes any coin operation.
type teacherFreeReceipt struct{
 ReceiptID string `json:"receiptId"`
 MatchID string `json:"matchId"`
 CommandID string `json:"commandId"`
 OfferDigest string `json:"offerDigest"`
 ResultID string `json:"resultId"`
 ResultDigest string `json:"resultDigest"`
 EnvelopeDigest string `json:"envelopeDigest"`
 Status string `json:"status"`
}
func teacherFreeReceiptFor(r Room,x Result)teacherFreeReceipt{
 g:=r.StudentGate
 v:=teacherFreeReceipt{MatchID:g.MatchID,CommandID:g.TeacherStart.CommandID,OfferDigest:g.Teacher.OfferDigest,ResultID:x.ID,ResultDigest:x.GameDigest,EnvelopeDigest:x.Digest,Status:"free"}
 raw,_:=json.Marshal([]string{"hoja-teacher-free-result-v1",r.ID,v.MatchID,v.CommandID,v.OfferDigest,v.ResultID,v.ResultDigest,v.EnvelopeDigest})
 v.ReceiptID=controlDigest(raw);return v
}
func validTeacherFreeReceipt(d persisted,r Room,x Result,v teacherFreeReceipt)bool{
 g:=r.StudentGate
 if g==nil||g.Teacher==nil||g.TeacherStart==nil||!validTeacherStart(r,*g.TeacherStart)||!studentStartAllowed(d,r)||!r.Complete||x.Room!=r.ID||x.ID!=r.ResultID||x.GameDigest!=r.ResultDigest||!hex64(x.Digest)||controlDigest(x.Payload)!=x.Digest||!validGameResult(r,x.ID,x.Payload){return false}
 digest,ok:=storedGameDigest(r,x.ID,x.Payload)
 return ok&&digest==x.GameDigest&&v==teacherFreeReceiptFor(r,x)
}
// Only teacher results recovered through authenticated signed host control
// can reach this path (legacy direct result submission rejects teacher rooms).
// Store receipt before ACK, and keep it unchanged across restart and ACK loss.
func(m *Main)confirmTeacherFreeResult(id string)error{
 return m.change(func(d *persisted)(bool,error){
  r,ok:=d.Rooms[id];if !ok||r.StudentGate==nil||r.StudentGate.Teacher==nil||r.StudentGate.TeacherStart==nil||!r.Complete{return false,errors.New("teacher result unavailable")}
  x,ok:=d.Results[r.ResultID];if !ok{return false,errors.New("teacher result unavailable")}
  v:=teacherFreeReceiptFor(r,x)
  if !validTeacherFreeReceipt(*d,r,x,v){return false,errors.New("teacher result mismatch")}
  g:=*r.StudentGate
  if g.TeacherResult!=nil{if *g.TeacherResult==v{return false,nil};return false,errors.New("teacher receipt conflict")}
  if !r.Quarantined||x.Acked{return false,errors.New("teacher result not pending ACK")}
  for _,other:=range d.Rooms{if other.ID!=id&&other.StudentGate!=nil&&other.StudentGate.TeacherResult!=nil&&other.StudentGate.TeacherResult.ReceiptID==v.ReceiptID{return false,errors.New("teacher receipt reused")}}
  g.TeacherResult=&v;r.StudentGate=&g;d.Rooms[id]=r;return true,nil
 })
}
