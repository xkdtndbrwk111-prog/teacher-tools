package main
import("errors";"encoding/json";"sort";"context";"encoding/base64";"net/http";"time")
// Separate read revision (per boot) from durable mutation revision. Never use
// read projections to synthesize a final score or claim a host is ready.
type boardCurrentRoom struct{
 RoomID string `json:"roomId"`
 HostBoardID string `json:"hostBoardId"`
 Scope string `json:"scope"`
 Game string `json:"game"`
 Mode string `json:"mode"`
 DurationMS int `json:"durationMs"`
 Seats int `json:"seats"`
 Classes []BoardRoomClass `json:"classes"`
 Phase string `json:"phase"`
 Available bool `json:"available"`
 CanStart bool `json:"canStart"`
 Joined *int `json:"joined"`
 Connected *int `json:"connected"`
 ResultID string `json:"resultId,omitempty"`
 ReviewAvailable bool `json:"reviewAvailable,omitempty"`
 ResultReviewed bool `json:"resultReviewed,omitempty"`
 LiveStudents []displayStudent `json:"liveStudents"`
 RemainingMS *int `json:"remainingMs"`
 SharedMetrics map[string]int `json:"sharedMetrics,omitempty"`
 Final *boardFinal `json:"final"`
 HockeyMatches []hockeyLiveMatch `json:"hockeyMatches,omitempty"`
 Roster *boardRosterSnapshot `json:"roster,omitempty"`
 CanCancel bool `json:"canCancel,omitempty"`
}
func(m *Main) boardCurrent(id,token string)(map[string]any,error){
 m.boardMu.Lock();defer m.boardMu.Unlock()
 m.mu.RLock();b,ok:=m.boardAuthLocked(id,token)
 if !ok{m.mu.RUnlock();return nil,errors.New("unauthorized")}
 var r Room;finished:=[]Room{}
 for _,x:=range m.data.Rooms{if ownBoardRoom(x,b){if !x.Complete{if r.ID!=""{m.mu.RUnlock();return nil,errors.New("multiple active rooms")};r=x}else{finished=append(finished,x)}}}
 // Restore the last completed match until a newer room is opened. Old states
 // without chronology are unambiguous only if there is a single match.
 // F8 recovery: with no incomplete room, an unreviewed acknowledged result of
 // this board/class takes precedence (oldest first), so a board left behind a
 // newer room by an earlier version can settle it via the existing
 // result/review + result/confirm flow. Read-only; nothing is deleted.
 if r.ID==""&&len(finished)>0{
  if due:=unreviewedBoardRooms(m.data,b);len(due)>0{r=due[0]}else{
   sort.Slice(finished,func(i,j int)bool{return finished[i].BoardRoom.OpenedRevision>finished[j].BoardRoom.OpenedRevision})
   if len(finished)==1||finished[0].BoardRoom.OpenedRevision>finished[1].BoardRoom.OpenedRevision{r=finished[0]}
  }
 }
 session:=m.sessions[r.Server];epoch:=session.Epoch
 enrolled:=m.eligibleLocked(r.Server);secret:=m.cfg.Servers[r.Server].Secret
 m.mu.RUnlock()
 var status boardHostStatus;fresh:=false
 if r.ID!=""&&r.Binding!=nil&&hex48(r.Binding.GameSessionID){v,e:=m.boundBoardStatus(r);if e==nil{status=v;fresh=true}}
 var display gameDisplay;displayOK:=false
 if fresh&&enrolled&&!r.Complete&&!r.Quarantined&&(status.Phase=="waiting"||status.Phase=="playing")&&session.Boot==r.ServerBoot&&session.Epoch==r.ServerEpoch{
  ctx,cancel:=context.WithTimeout(context.Background(),1200*time.Millisecond)
  key,_:=base64.StdEncoding.DecodeString(secret)
  g,e:=fetchGameDisplay(ctx,r.Server,session.Endpoint,session,key,boardDisplayHTTP);cancel()
  if e==nil{display=g;displayOK=true}
 }
 m.mu.Lock();defer m.mu.Unlock()
 if _,ok=m.boardAuthLocked(id,token);!ok{return nil,errors.New("unauthorized")}
 var room *boardCurrentRoom
 pending:=[]map[string]string{}
 if r.ID!=""{
  current,ok:=m.data.Rooms[r.ID];if !ok||!ownBoardRoom(current,b){return nil,errors.New("room changed")}
  r=current
  // Also reconcile already-settled rooms from earlier candidate versions.
  if r.Complete&&!r.Quarantined{d:=cloneState(m.data);if reconcileSettledBoardReceipts(&d,r){if e:=m.persistAuxLocked(d);e!=nil{return nil,e}}}
  v:=&boardCurrentRoom{RoomID:r.ID,HostBoardID:r.BoardRoom.HostBoardID,Scope:r.BoardRoom.Scope,Game:r.Game,Mode:r.BoardRoom.Mode,DurationMS:r.BoardRoom.DurationMS,Seats:r.Seats,Classes:append([]BoardRoomClass{},r.BoardRoom.Classes...),Phase:"unavailable"}
  for _,x:=range m.data.BoardReceipts{if x.RoomID==r.ID&&x.Pending&&x.BoardID==id{pending=append(pending,map[string]string{"commandId":x.CommandID,"action":x.Action})}}
  sort.Slice(pending,func(i,j int)bool{return pending[i]["commandId"]<pending[j]["commandId"]})
  if r.Complete{v.Phase="result-pending";if res,ok:=m.data.Results[r.ResultID];ok&&res.Acked&&!r.Quarantined{v.Phase="results";v.ResultID=r.ResultID;v.Available=true;v.Final=ownFinal(r,res)}}
  if !r.Complete&&!r.Quarantined&&m.liveLocked(r.Server)&&m.sessions[r.Server].Epoch==epoch&&r.ServerEpoch==epoch{
   if r.Binding==nil||r.Binding.GameSessionID==""{v.Phase="reserved";v.Available=true}else if fresh&&status.SessionID==r.Binding.GameSessionID&&status.Reservation!=nil&&status.Reservation.SetupDigest==r.Binding.SetupDigest{
    switch status.Phase{case "waiting":v.Phase="waiting";if status.StartAt!=nil{v.Phase="countdown"};case "playing":v.Phase="playing";case "finished":v.Phase="result-pending"}
    v.Available=v.Phase!="unavailable";v.Joined=&status.Joined;v.Connected=&status.Connected
    v.CanStart=m.admissionAllowedLocked()&&v.Phase=="waiting"&&status.AdmissionOpen&&requiredStudents(r,status.Joined,status.Connected)&&r.BoardRoom.Classes[0].Ready&&len(pending)==0&&!r.Active
    // Missing, stale or mismatched roster is unknown, never zero students.
    if displayOK&&m.eligibleLocked(r.Server){if rows,remaining,ok:=ownLiveStudents(display,r,status);ok{v.LiveStudents=rows;v.RemainingMS=remaining;if r.Game==hockeyGameID{v.HockeyMatches=display.HockeyMatches};if isCoopGame(r.Game){v.SharedMetrics,_=coopMetrics(r.Game,display.Metrics)}}}
   }
  }
  // Not started (durable proof, board_room_cancel.go): the teacher may close it.
  v.CanCancel=notStartedBoardRoom(m.data,r)
  if v.Joined!=nil&&v.Connected!=nil{m.diagStudentsLocked(r.ID,v.Phase,*v.Joined,*v.Connected)}
  if r.BoardRoom.Roster!=nil&&v.Available&&((v.Phase=="results"&&v.Final!=nil)||(fresh&&r.Binding!=nil&&status.SessionID==r.Binding.GameSessionID&&status.Reservation!=nil&&status.Reservation.SetupDigest==r.Binding.SetupDigest)){v.Roster=r.BoardRoom.Roster}
  if v.Phase=="results"&&v.Final!=nil{_,h,ok:=resultReviewEvidence(m.data,r);v.ReviewAvailable=ok;if ok{receipt,found:=m.data.BoardResultReviews[r.ID];v.ResultReviewed=found&&receipt.ReviewDigest==h}}
  room=v
 }
 // Increment only the in-memory per-boot read ordering; mutations use m.revision.
 m.boardReadRevision++
 return map[string]any{"kind":"board-current-v1","p5Boot":m.boardBoot,"revision":m.boardReadRevision,"expectedRevision":m.revision,"admissionOpen":m.admissionAllowedLocked(),"controlReady":len(pending)==0&&(room==nil||room.Available&&room.Phase!="result-pending"),"room":room,"rooms":[]json.RawMessage{},"pending":pending},nil
}

var boardDisplayHTTP=&http.Client{Timeout:1200*time.Millisecond,CheckRedirect:func(*http.Request,[]*http.Request)error{return errors.New("redirect denied")},Transport:&http.Transport{Proxy:nil,DisableKeepAlives:true}}
func ownLiveStudents(g gameDisplay,r Room,status boardHostStatus)([]displayStudent,*int,bool){
 if r.BoardRoom==nil||r.BoardRoom.Scope!="private"||r.BoardRoom.Mode!="individual"||len(r.BoardRoom.Classes)!=1||len(g.Classes)!=1||!validGameDisplay(g,r)||g.Phase!=status.Phase||(g.Phase!="waiting"&&g.Phase!="playing"){return nil,nil,false}
 cl:=g.Classes[0];if cl.Capacity!=r.Seats||cl.Joined!=status.Joined||cl.Connected!=status.Connected{return nil,nil,false}
 return append([]displayStudent{},cl.Students...),g.RemainingMS,true
}
