package main
import ("errors";"strings")
// Read-only lookup scoped by authenticated board and current class. Never
// return payload digests, host identity, entry tokens, or other boards' receipts.
func(m *Main) boardReceiptState(id,token,command string)(map[string]string,error){
 m.mu.RLock();defer m.mu.RUnlock()
 b,ok:=m.boardAuthLocked(id,token);if !ok||!hex48(command){return nil,errors.New("unauthorized")}
 out:=map[string]string{"p5Boot":m.boardBoot,"commandId":command,"state":"missing"}
 key:=id+":"+command;if m.data.BoardAbandoned[key]{out["state"]="abandoned";return out,nil};x,ok:=m.data.BoardReceipts[key];if !ok{return out,nil}
 r,ok:=m.data.Rooms[x.RoomID];if !ok||!ownBoardRoom(r,b){return out,nil}
 out["roomId"]=x.RoomID;out["action"]=x.Action;if x.Action==""{out["action"]="open"}
 out["state"]="committed";if x.Pending{out["state"]="pending"}
 return out,nil
}

// Explicitly retire only a command with no durable receipt. Serialize with all
// room mutations: a delayed request either commits first or observes a tombstone.
// This is NOT cancellation of a pending/committed game-host side effect.
func validBoardAbandoned(d persisted)bool{
 if len(d.BoardAbandoned)>10000{return false}
 for key,v:=range d.BoardAbandoned{parts:=strings.Split(key,":");if !v||len(parts)!=2||!hex48(parts[0])||!hex48(parts[1]){return false};if _,ok:=d.BoardReceipts[key];ok{return false}}
 return true
}
func(m *Main) abandonMissingBoardCommand(id,token,boot,command string)error{
 m.boardMu.Lock();defer m.boardMu.Unlock()
 m.mu.Lock();defer m.mu.Unlock()
 if _,ok:=m.boardAuthLocked(id,token);!ok||boot!=m.boardBoot||!hex48(command){return errors.New("unauthorized or stale boot")}
 key:=id+":"+command
 if _,ok:=m.data.BoardReceipts[key];ok{return errors.New("command already recorded")}
 if m.data.BoardAbandoned[key]{return nil}
 if len(m.data.BoardAbandoned)>=10000{return errors.New("retired command capacity")}
 d:=cloneState(m.data);d.BoardAbandoned[key]=true
 return m.persistAuxLocked(d)
}
