package main

// Count-only local audit. This intentionally grants no permission to delete,
// revoke, redact or retire a room, receipt, or result.
type retentionAudit struct {
 Rooms int `json:"rooms"`
 FrozenRosters int `json:"frozenRosters"`
 FrozenSeats int `json:"frozenSeats"`
 Incomplete int `json:"incomplete"`
 Active int `json:"active"`
 Quarantined int `json:"quarantined"`
 Unacknowledged int `json:"unacknowledged"`
 UnverifiedCompleted int `json:"unverifiedCompleted"`
 UnreviewedCompleted int `json:"unreviewedCompleted"`
 PendingBoardCommands int `json:"pendingBoardCommands"`
 Results int `json:"results"`
 BoardBindings int `json:"boardBindings"`
 ControlReceipts int `json:"controlReceipts"`
 BoardReceipts int `json:"boardReceipts"`
 AbandonedCommands int `json:"abandonedCommands"`
 PairingOpen bool `json:"pairingOpen"`
 StorageFault bool `json:"storageFault"`
 LocalReviewReady bool `json:"localReviewReady"`
 DeletionAuthorized bool `json:"deletionAuthorized"`
}

func(m *Main) retentionAudit() retentionAudit {
 m.mu.RLock()
 defer m.mu.RUnlock()
 d:=m.data
 v:=retentionAudit{Rooms:len(d.Rooms),Results:len(d.Results),BoardBindings:len(d.Boards),ControlReceipts:len(d.ControlReceipts),BoardReceipts:len(d.BoardReceipts),AbandonedCommands:len(d.BoardAbandoned),StorageFault:m.storageFault,PairingOpen:m.pairing!=nil&&m.now!=nil&&m.now().Before(m.pairing.Expires)}
 for _,r:=range d.Rooms {
  if r.BoardRoom!=nil&&r.BoardRoom.Roster!=nil {v.FrozenRosters++;v.FrozenSeats+=len(r.BoardRoom.Roster.Students)}
  if !r.Complete{v.Incomplete++}
  if r.Active{v.Active++}
  if r.Quarantined{v.Quarantined++}
  if r.Complete {
   res,ok:=d.Results[r.ResultID]
   if !ok||res.Room!=r.ID||res.ID!=r.ResultID||!res.Acked||r.BoardRoom==nil||ownFinal(r,res)==nil {v.UnverifiedCompleted++}else{_,h,ok:=resultReviewEvidence(d,r);x,found:=d.BoardResultReviews[r.ID];if !ok||!found||x.ReviewDigest!=h{v.UnreviewedCompleted++}}
  }
 }
 for _,x:=range d.Results{if !x.Acked{v.Unacknowledged++}}
 for _,x:=range d.BoardReceipts{if x.Pending{v.PendingBoardCommands++}}
 // Even a clean local inventory is NOT proof that a game phone or board
 // has finished its lifecycle; never interpret this as purge authorization.
 v.LocalReviewReady=!v.StorageFault&&!v.PairingOpen&&v.Incomplete==0&&v.Active==0&&v.Quarantined==0&&v.Unacknowledged==0&&v.UnverifiedCompleted==0&&v.UnreviewedCompleted==0&&v.PendingBoardCommands==0
 return v
}
