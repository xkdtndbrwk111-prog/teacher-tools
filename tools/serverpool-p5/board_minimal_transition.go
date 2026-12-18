package main

import (
 "errors"
 "sort"
)

// Minimal transition projection: durable P5 state only. Never call boardCurrent,
// fetchGameDisplay, or student APIs; no roster, counts, names, QR, or scores.
// This is for explicit transition/reconciliation, not background polling.
type boardMinimalState struct {
 Boot string `json:"p5Boot"`
 Epoch uint64 `json:"epoch"`
 Revision uint64 `json:"expectedRevision"`
 RoomID string `json:"roomId,omitempty"`
 Phase string `json:"phase"`
 Pending []string `json:"pending"`
 NextAction string `json:"nextAction,omitempty"`
}
func(m *Main) boardMinimalTransition(id,token,boot string,epoch uint64)(boardMinimalState,error){
 m.transportMu.Lock();defer m.transportMu.Unlock()
 m.mu.RLock();defer m.mu.RUnlock()
 fail:=errors.New("minimal transition unavailable")
 b,auth:=m.boardAuthLocked(id,token);f,found:=m.data.BoardTransportFences[id]
 if !auth||!found||boot!=m.boardBoot||f.Boot!=boot||f.Epoch!=epoch||f.Path!="supabase"{return boardMinimalState{},fail}
 out:=boardMinimalState{Boot:boot,Epoch:epoch,Revision:m.revision,Phase:"idle",Pending:[]string{}}
 var active Room;var latest Room;ambiguous:=false
 for _,r:=range m.data.Rooms{
  if !ownBoardRoom(r,b){continue}
  if !r.Complete{if active.ID!=""{return boardMinimalState{},fail};active=r;continue}
  if latest.ID==""||r.BoardRoom.OpenedRevision>latest.BoardRoom.OpenedRevision{latest=r;ambiguous=false}else if r.BoardRoom.OpenedRevision==latest.BoardRoom.OpenedRevision{ambiguous=true}
 }
 if active.ID==""&&ambiguous{return boardMinimalState{},fail}
 r:=active;if r.ID==""{r=latest}
 if r.ID!=""{
  out.RoomID=r.ID
  switch{case r.Quarantined:out.Phase="unavailable";case r.Complete:out.Phase="complete";case r.Active:out.Phase="started";case r.Binding!=nil&&r.Binding.GameSessionID!="":out.Phase="prepared";default:out.Phase="reserved"}
  for _,receipt:=range m.data.BoardReceipts{if receipt.BoardID==id&&receipt.RoomID==r.ID&&receipt.Pending{out.Pending=append(out.Pending,receipt.CommandID)}}
  sort.Strings(out.Pending)
  blocked:=false
  for _,receipt:=range m.data.BoardReceipts{if receipt.BoardID==id&&receipt.Pending{blocked=true;break}}
  allowed:=!blocked&&m.admissionAllowedLocked()&&m.liveLocked(r.Server)&&m.sessions[r.Server].Epoch==r.ServerEpoch
  teacherReady:=r.BoardRoom!=nil&&len(r.BoardRoom.Classes)==1&&r.BoardRoom.Classes[0].Ready
  out.NextAction=minimalNextAction(out.Phase,teacherReady,allowed)
 }
 return out,nil
}

// Durable control hint only. Start is a request; boardRoomCommand must
// still validate current host/student admission and revision before effects.
func minimalNextAction(phase string,teacherReady,allowed bool)string{
 if !allowed{return ""}
 switch phase{case "reserved":return "setup";case "prepared":if teacherReady{return "start"};return "ready"}
 return ""
}
