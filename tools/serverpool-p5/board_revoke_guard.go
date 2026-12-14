package main

// This is a credential lifecycle guard, not an authorization to delete
// results, rosters, or receipts. The original admin-only revoke route remains.
func boardSettledForDisconnect(d persisted,id string)bool{
 for _,r:=range d.Rooms{
  if r.BoardRoom==nil||r.BoardRoom.HostBoardID!=id{continue}
  v,h,ok:=resultReviewEvidence(d,r);x,found:=d.BoardResultReviews[r.ID]
  if !ok||!found||x.BoardID!=id||x.ClassID!=v.ClassID||x.ResultID!=v.ResultID||x.ReviewDigest!=h{return false}
 }
 for _,x:=range d.BoardReceipts{if x.BoardID==id&&x.Pending{return false}}
 return true
}
// A board ID that still has history cannot be assigned to another class
// or change its class label (old final projections include the label).
// Reissuing a credential while a result is unsettled is intentionally
// rejected, including at claim after a previously approved request.
func boardPairingSafe(d persisted,id,classID,label string)bool{
 if b,ok:=d.Boards[id];ok&&(b.ClassID!=classID||b.ClassLabel!=label){return false}
 for _,r:=range d.Rooms{
  if r.BoardRoom==nil||r.BoardRoom.HostBoardID!=id{continue}
  if len(r.BoardRoom.Classes)!=1||r.BoardRoom.Classes[0].ClassID!=classID||r.BoardRoom.Classes[0].ClassLabel!=label{return false}
 }
 return boardSettledForDisconnect(d,id)
}
