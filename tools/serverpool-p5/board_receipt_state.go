package main
import "errors"
// Read-only lookup scoped by authenticated board and current class. Never
// return payload digests, host identity, entry tokens, or other boards' receipts.
func(m *Main) boardReceiptState(id,token,command string)(map[string]string,error){
 m.mu.RLock();defer m.mu.RUnlock()
 b,ok:=m.boardAuthLocked(id,token);if !ok||!hex48(command){return nil,errors.New("unauthorized")}
 out:=map[string]string{"p5Boot":m.boardBoot,"commandId":command,"state":"missing"}
 x,ok:=m.data.BoardReceipts[id+":"+command];if !ok{return out,nil}
 r,ok:=m.data.Rooms[x.RoomID];if !ok||!ownBoardRoom(r,b){return out,nil}
 out["roomId"]=x.RoomID;out["action"]=x.Action;if x.Action==""{out["action"]="open"}
 out["state"]="committed";if x.Pending{out["state"]="pending"}
 return out,nil
}
