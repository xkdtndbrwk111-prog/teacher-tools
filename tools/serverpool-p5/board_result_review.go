package main
import("crypto/sha256";"encoding/hex";"encoding/json";"errors";"sort")

// Stable, distinct refusal text for the board LAN API. A board must confirm
// every acknowledged result of its own class before opening another room.
// This is a teacher result-review gate only: it is NOT coin/payment approval
// and never authorizes deleting or settling results, rooms or ledgers.
var errBoardResultReviewRequired=errors.New("result review required")

// A review receipt counts only while it still matches the current evidence.
func boardResultReviewed(d persisted,r Room)bool{
 v,h,ok:=resultReviewEvidence(d,r);x,found:=d.BoardResultReviews[r.ID]
 return ok&&found&&x.BoardID==v.BoardID&&x.ClassID==v.ClassID&&x.ResultID==v.ResultID&&x.ReviewDigest==h
}
// Completed own-class room whose acknowledged result lacks a matching review
// receipt. Quarantined rooms (result not presented to the board) and games
// without a board review contract (non-roster games) are not gated here.
// The gate covers exactly the rooms the board can actually confirm (review
// evidence is producible) plus rooms whose own board receipt is still pending
// (temporary; resolves through the receipt flow). A legacy room whose evidence
// can never be produced (e.g. digest mismatch, missing final, multi-class) is
// NOT gated: otherwise the board would be blocked forever with no confirm
// path. It is never deleted, settled or marked reviewed; it stays unreviewed
// evidence, reported read-only by boardUnreviewableRooms.
func boardRoomNeedsReview(d persisted,r Room,b BoardBinding)bool{
 if !boardRoomAwaitsReview(d,r,b){return false}
 if _,_,ok:=resultReviewEvidence(d,r);ok{return true}
 for _,x:=range d.BoardReceipts{if x.RoomID==r.ID&&x.Pending{return true}}
 return false
}
func boardRoomAwaitsReview(d persisted,r Room,b BoardBinding)bool{
 if !ownBoardRoom(r,b)||!r.Complete||r.Quarantined||!rosterGame(r.Game){return false}
 res,ok:=d.Results[r.ResultID];if !ok||!res.Acked{return false}
 return !boardResultReviewed(d,r)
}
// Acknowledged, unreviewed and permanently unconfirmable (read-only report).
func boardUnreviewableRooms(d persisted,b BoardBinding)[]string{
 out:=[]string{};for _,r:=range d.Rooms{if boardRoomAwaitsReview(d,r,b)&&!boardRoomNeedsReview(d,r,b){out=append(out,r.ID)}}
 sort.Strings(out);return out
}
func boardReviewPending(d persisted,b BoardBinding)bool{
 for _,r:=range d.Rooms{if boardRoomNeedsReview(d,r,b){return true}}
 return false
}
// Oldest first (opened revision, then room ID for legacy rooms without
// chronology), so stuck boards confirm their backlog in a stable order.
func unreviewedBoardRooms(d persisted,b BoardBinding)[]Room{
 out:=[]Room{};for _,r:=range d.Rooms{if boardRoomNeedsReview(d,r,b){out=append(out,r)}}
 sort.Slice(out,func(i,j int)bool{
  if out[i].BoardRoom.OpenedRevision!=out[j].BoardRoom.OpenedRevision{return out[i].BoardRoom.OpenedRevision<out[j].BoardRoom.OpenedRevision}
  return out[i].ID<out[j].ID
 })
 return out
}

// Explicit board review evidence only. It is not a local result archive,
// proof that a human actually read it, or authorization to delete anything.
type boardResultReview struct {
 RoomID string `json:"roomId"`
 ResultID string `json:"resultId"`
 Game string `json:"game"`
 BoardID string `json:"boardId"`
 ClassID string `json:"classId"`
 ClassLabel string `json:"classLabel"`
 ResultDigest string `json:"resultDigest"`
 Final *boardFinal `json:"final"`
 Roster *boardRosterSnapshot `json:"roster,omitempty"`
}
type boardResultReviewReceipt struct {
 BoardID string `json:"boardId"`
 ClassID string `json:"classId"`
 ResultID string `json:"resultId"`
 ReviewDigest string `json:"reviewDigest"`
}
func resultReviewEvidence(d persisted,r Room)(boardResultReview,string,bool){
 var zero boardResultReview
 if r.BoardRoom==nil||!r.Complete||r.Active||r.Quarantined||len(r.BoardRoom.Classes)!=1||!rosterGame(r.Game){return zero,"",false}
 res,ok:=d.Results[r.ResultID];if !ok||!res.Acked||res.GameDigest!=r.ResultDigest{return zero,"",false}
 final:=ownFinal(r,res);if final==nil{return zero,"",false}
 for _,x:=range d.BoardReceipts{if x.RoomID==r.ID&&x.Pending{return zero,"",false}}
 cl:=r.BoardRoom.Classes[0]
 v:=boardResultReview{r.ID,res.ID,r.Game,r.BoardRoom.HostBoardID,cl.ClassID,cl.ClassLabel,res.Digest,final,r.BoardRoom.Roster}
 raw,e:=json.Marshal(v);if e!=nil{return zero,"",false}
 h:=sha256.Sum256(append([]byte("hoja-board-review-v1:"),raw...))
 return v,hex.EncodeToString(h[:]),true
}
func validBoardResultReviews(d persisted)bool{
 if len(d.BoardResultReviews)>10000{return false}
 for id,x:=range d.BoardResultReviews{
  r,ok:=d.Rooms[id];if !ok{return false}
  v,h,ok:=resultReviewEvidence(d,r)
  if !ok||x.BoardID!=v.BoardID||x.ClassID!=v.ClassID||x.ResultID!=v.ResultID||x.ReviewDigest!=h{return false}
 }
 return true
}
func(m *Main) boardReviewResult(id,token,room string)(map[string]any,error){
 m.mu.RLock();defer m.mu.RUnlock()
 b,ok:=m.boardAuthLocked(id,token);r,found:=m.data.Rooms[room]
 if !ok||!found||!ownBoardRoom(r,b){return nil,errors.New("review unavailable")}
 v,h,ok:=resultReviewEvidence(m.data,r);if !ok{return nil,errors.New("review unavailable")}
 x,reviewed:=m.data.BoardResultReviews[room]
 return map[string]any{"review":v,"reviewDigest":h,"p5Boot":m.boardBoot,"reviewed":reviewed&&x.ReviewDigest==h,"deletionAuthorized":false},nil
}
func(m *Main) confirmBoardResultReview(id,token,boot,room,result,digest string)error{
 m.boardMu.Lock();defer m.boardMu.Unlock()
 m.mu.Lock();defer m.mu.Unlock()
 b,ok:=m.boardAuthLocked(id,token);r,found:=m.data.Rooms[room]
 if !ok||!found||!ownBoardRoom(r,b)||boot!=m.boardBoot||!hex64(digest){return errors.New("review unavailable")}
 v,h,ok:=resultReviewEvidence(m.data,r);if !ok||v.ResultID!=result||h!=digest{return errors.New("review changed or unavailable")}
 receipt:=boardResultReviewReceipt{id,b.ClassID,result,h}
 if old,ok:=m.data.BoardResultReviews[room];ok{if old!=receipt{return errors.New("review conflict")};return nil}
 if len(m.data.BoardResultReviews)>=10000{return errors.New("review capacity")}
 d:=cloneState(m.data);d.BoardResultReviews[room]=receipt
 return m.persistAuxLocked(d)
}
