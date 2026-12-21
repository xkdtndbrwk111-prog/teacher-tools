package main
import("encoding/json";"errors";"sort";"slices")
type BoardRoom struct{
 HostBoardID string `json:"hostBoardId"`
 Scope string `json:"scope"`
 Mode string `json:"mode"`
 DurationMS int `json:"durationMs"`
 OpenedRevision uint64 `json:"openedRevision,omitempty"`
 Classes []BoardRoomClass `json:"classes"`
 Roster *boardRosterSnapshot `json:"roster,omitempty"`
}
type BoardRoomClass struct{ClassID string `json:"classId"`;BoardID string `json:"boardId"`;ClassLabel string `json:"classLabel"`;Seats int `json:"seats"`;Ready bool `json:"ready,omitempty"`}
type BoardReceipt struct{BoardID string `json:"boardId"`;CommandID string `json:"commandId"`;Digest string `json:"digest"`;RoomID string `json:"roomId"`;Action string `json:"action,omitempty"`;Pending bool `json:"pending,omitempty"`}
type boardOpen struct{CommandID string `json:"commandId"`;ExpectedRevision uint64 `json:"expectedRevision"`;Game string `json:"game"`;Mode string `json:"mode"`;Scope string `json:"scope"`;Seats int `json:"seats"`;DurationMS int `json:"durationMs"`;Roster *boardRosterSnapshot `json:"roster,omitempty"`}
type boardRoomView struct{RoomID string `json:"roomId"`;Game string `json:"game"`;Scope string `json:"scope"`;Mode string `json:"mode"`;Seats int `json:"seats"`;DurationMS int `json:"durationMs"`;Status string `json:"status"`;Classes []BoardRoomClass `json:"classes"`}
func validBoardRooms(d persisted)bool{
 if len(d.BoardReceipts)>10000{return false}
 for _,r:=range d.Rooms{if b:=r.BoardRoom;b!=nil{if !hex48(b.HostBoardID)||b.Scope!="private"||!validPrivateGameConfig(r.Game,b.Mode,r.Seats,b.DurationMS)||len(b.Classes)!=1{return false};c:=b.Classes[0];if c.BoardID!=b.HostBoardID||!validID(c.ClassID)||!validBoardLabel(c.ClassLabel)||c.Seats!=r.Seats{return false};if b.Roster!=nil&&(!rosterGame(r.Game)||!validFrozenBoardRoster(b.Roster,c.ClassID,r.Seats)){return false}}}
 for key,x:=range d.BoardReceipts{r,ok:=d.Rooms[x.RoomID];if key!=x.BoardID+":"+x.CommandID||!hex48(x.BoardID)||!hex48(x.CommandID)||!hex64(x.Digest)||!ok||r.BoardRoom==nil||r.BoardRoom.HostBoardID!=x.BoardID{return false};switch x.Action{case "":if x.Pending{return false};case "setup","ready","start":default:return false}}
 return true
}
func(m *Main) boardAuthLocked(id,token string)(BoardBinding,bool){b,ok:=m.data.Boards[id];return b,!m.storageFault&&ok&&hex64(token)&&equalBoardSecret(boardHash(token),b.TokenHash)}
func ownBoardRoom(r Room,b BoardBinding)bool{return r.BoardRoom!=nil&&r.BoardRoom.HostBoardID==b.BoardID&&len(r.BoardRoom.Classes)==1&&r.BoardRoom.Classes[0].ClassID==b.ClassID}
func(m *Main) roomViewLocked(r Room)boardRoomView{
 status:="reserved";if r.Complete{status="complete"}else if r.Quarantined||!m.liveLocked(r.Server){status="unavailable"}else if r.Active{status="started"}else if r.Binding!=nil&&r.Binding.GameSessionID!=""{status="waiting"}
 b:=r.BoardRoom;return boardRoomView{r.ID,r.Game,b.Scope,b.Mode,r.Seats,b.DurationMS,status,append([]BoardRoomClass{},b.Classes...)}
}
func(m *Main) boardRooms(id,token string)(map[string]any,error){
 m.mu.RLock();defer m.mu.RUnlock();b,ok:=m.boardAuthLocked(id,token);if !ok{return nil,errors.New("unauthorized")}
 out:=[]boardRoomView{};for _,r:=range m.data.Rooms{if ownBoardRoom(r,b){out=append(out,m.roomViewLocked(r))}}
 sort.Slice(out,func(i,j int)bool{return out[i].RoomID<out[j].RoomID})
 return map[string]any{"revision":m.revision,"rooms":out},nil
}
func(m *Main) openPrivateBoardRoom(id,token string,q boardOpen)(map[string]any,error){
 m.boardMu.Lock();defer m.boardMu.Unlock()
 if !hex48(q.CommandID)||q.ExpectedRevision==0||!validPrivateGameConfig(q.Game,q.Mode,q.Seats,q.DurationMS)||q.Scope!="private"{return nil,errors.New("unsupported config")}
 if q.Roster!=nil{if !rosterGame(q.Game){return nil,errors.New("roster unsupported for game")};f,e:=freezeBoardRoster(q.Roster,q.Seats);if e!=nil{return nil,e};q.Roster=f}
 raw,_:=json.Marshal(q);digest:=controlDigest(raw);key:=id+":"+q.CommandID
 // Result review gate (F8): evaluated after the committed-receipt lookup (an
 // already committed open still replays idempotently) and before any host
 // call, reservation, receipt or tombstone. A refused command stays "missing",
 // so the board may retry it after confirming or retire it via receipt/abandon.
 check:=func()(BoardBinding,map[string]any,error){b,ok:=m.boardAuthLocked(id,token);if !ok{return b,nil,errors.New("unauthorized")};if q.Roster!=nil&&q.Roster.ClassID!=b.ClassID{return b,nil,errors.New("roster class mismatch")};if m.data.BoardAbandoned[key]{return b,nil,errors.New("command retired")};if receipt,ok:=m.data.BoardReceipts[key];ok{r:=m.data.Rooms[receipt.RoomID];if receipt.Action!=""||receipt.Digest!=digest||!ownBoardRoom(r,b){return b,nil,errors.New("command conflict")};return b,map[string]any{"roomId":r.ID,"commandId":q.CommandID},nil};if boardReviewPending(m.data,b){return b,nil,errBoardResultReviewRequired};if !m.admissionAllowedLocked(){return b,nil,errors.New("admission paused")};if m.revision!=q.ExpectedRevision{return b,nil,errors.New("stale revision")};for _,r:=range m.data.Rooms{if !r.Complete&&ownBoardRoom(r,b){return b,nil,errors.New("existing active room")}};return b,nil,nil}
 m.mu.RLock();_,receipt,e:=check();if e!=nil||receipt!=nil{m.mu.RUnlock();return receipt,e}
 candidates:=[]string{};sessions:=map[string]Session{};for sid,en:=range m.cfg.Servers{if en.ControlEndpoint!=""&&m.eligibleLocked(sid)&&m.deviceGroupAvailableLocked(m.data,sid)&&en.Qualified&&en.ExternalUsed!=nil&&en.Capacity>=q.Seats&&en.Games[q.Game]>=q.Seats&&!m.hostResetPendingLocked(sid){busy:=false;for _,r:=range m.data.Rooms{if r.Server==sid&&!r.Complete{busy=true}};if !busy{candidates=append(candidates,sid);sessions[sid]=m.sessions[sid]}}};m.mu.RUnlock()
 sort.Strings(candidates);rid,e:=randomControlID();if e!=nil{return nil,e}
 chosen:="";for _,sid:=range candidates{resp,e:=m.callGameControl(sid,rid,"capabilities",json.RawMessage(`{}`),"",sessions[sid]);if e!=nil||resp.Status!="ok"{continue};var caps struct{Schema int `json:"schema"`;Games []string `json:"games"`;Modes map[string]bool `json:"modes"`;MaxSeats int `json:"maxSeats"`;MaxClasses int `json:"maxClasses"`;MaxRounds int `json:"maxRounds"`;Formats []string `json:"formats"`;DurationMS int `json:"durationMs,omitempty"`;LinkedRoster bool `json:"linkedRoster,omitempty"`};if json.Unmarshal(resp.Payload,&caps)==nil&&caps.Schema==1&&(q.Roster==nil||caps.LinkedRoster)&&slices.Contains(caps.Games,q.Game)&&caps.Modes[q.Mode]&&caps.MaxSeats>=q.Seats&&caps.MaxClasses>=1&&caps.MaxRounds>=1&&slices.Contains(caps.Formats,"single")&&(q.Game==boundGame||caps.DurationMS==q.DurationMS){chosen=sid;break}}
 if chosen==""{return nil,errors.New("no verified compatible host")}
 m.mu.Lock();defer m.mu.Unlock();b,receipt,e:=check();if e!=nil||receipt!=nil{return receipt,e}
 if m.sessions[chosen].Epoch!=sessions[chosen].Epoch||m.sessions[chosen].Boot!=sessions[chosen].Boot||len(m.data.BoardReceipts)>=10000{return nil,errors.New("host changed or receipt capacity")}
 d:=cloneState(m.data);r:=Room{ID:rid,Server:chosen,Game:q.Game,Seats:q.Seats,BoardRoom:&BoardRoom{HostBoardID:id,Scope:q.Scope,Mode:q.Mode,DurationMS:q.DurationMS,OpenedRevision:m.revision+1,Roster:q.Roster,Classes:[]BoardRoomClass{{ClassID:b.ClassID,BoardID:b.BoardID,ClassLabel:b.ClassLabel,Seats:q.Seats}}}}
 changed,e:=m.reserveLocked(&d,r);if e!=nil||!changed{return nil,errors.New("reservation unavailable")}
 d.BoardReceipts[key]=BoardReceipt{BoardID:id,CommandID:q.CommandID,Digest:digest,RoomID:rid}
 if e=m.commitLocked(d);e!=nil{return nil,e}
 return map[string]any{"roomId":rid,"commandId":q.CommandID},nil
}
