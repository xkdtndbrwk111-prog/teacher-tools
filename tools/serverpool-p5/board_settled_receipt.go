package main

// An acknowledged exact game result proves that the already-bound setup and
// start took effect. Do not issue a second prepare when the match has finished.
// Caller owns m.mu and commits the cloned durable state.
func reconcileSettledBoardReceipts(d *persisted,r Room)bool{
 if r.BoardRoom==nil||r.BoardRoom.Scope!="private"||!r.Complete||r.Active||r.Quarantined{return false}
 res,ok:=d.Results[r.ResultID]
 if !ok||!res.Acked||res.Room!=r.ID||res.GameDigest==""||res.GameDigest!=r.ResultDigest||!validGameResult(r,res.ID,res.Payload){return false}
 changed:=false
 for k,x:=range d.BoardReceipts{
  if x.RoomID==r.ID&&x.BoardID==r.BoardRoom.HostBoardID&&x.Pending&&(x.Action=="setup"||x.Action=="start"){
   x.Pending=false;d.BoardReceipts[k]=x;changed=true
  }
 }
 return changed
}
