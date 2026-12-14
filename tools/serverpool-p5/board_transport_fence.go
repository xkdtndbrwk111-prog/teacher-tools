package main

import "errors"

// Independent server-side rehearsal. All paths must enter this gate before
// authenticated mutations. The caller must derive path from a trusted local
// endpoint or verified relay session, NEVER from a request's self-reported path.
// No new HTTP endpoint or relay is wired here.
type boardTransportFence struct {
 Epoch uint64 `json:"epoch"`
 Path string `json:"path"`
 Boot string `json:"boot"`
 RequestID string `json:"requestId"`
}
func validTransportPath(s string)bool{return s=="usb"||s=="supabase"}
func validBoardTransportFences(d persisted)bool{
 if len(d.BoardTransportFences)>300{return false}
 for id,f:=range d.BoardTransportFences{
  if _,ok:=d.Boards[id];!ok||!hex48(id)||f.Epoch==0||!validTransportPath(f.Path)||!hex48(f.Boot)||!hex48(f.RequestID){return false}
 }
 return true
}
// compare-and-swap plus idempotent transition ID. A delayed duplicate
// cannot reactivate an old path after a newer transition has committed.
func(m *Main) activateBoardTransport(id,token,boot,path,requestID string,expected uint64)(boardTransportFence,error){
 m.transportMu.Lock();defer m.transportMu.Unlock()
 m.mu.Lock();defer m.mu.Unlock()
 fail:=errors.New("transport transition denied")
 if _,ok:=m.boardAuthLocked(id,token);!ok||m.storageFault||boot!=m.boardBoot||!validTransportPath(path)||!hex48(requestID){return boardTransportFence{},fail}
 old:=m.data.BoardTransportFences[id]
 if old.RequestID==requestID{
  if old.Boot==boot&&old.Path==path&&old.Epoch>0&&old.Epoch-1==expected{return old,nil}
  return boardTransportFence{},fail
 }
 if old.Epoch!=expected||expected==^uint64(0){return boardTransportFence{},fail}
 next:=boardTransportFence{Epoch:expected+1,Path:path,Boot:boot,RequestID:requestID}
 d:=cloneState(m.data);d.BoardTransportFences[id]=next
 if !validBoardTransportFences(d){return boardTransportFence{},fail}
 if e:=m.persistAuxLocked(d);e!=nil{return boardTransportFence{},e}
 // Non-blocking hint; the standby controller re-reads the fence itself.
 m.usbStandby.poke()
 return next,nil
}
// Hold gate across whole mutation, including durable intent and game-host
// effects. Existing board operations still recheck auth, boot, scope and receipt.
// No new mutation can slip through between fence validation and execution.
func(m *Main) withBoardTransport(id,token,boot,path string,epoch uint64,fn func()error)error{
 m.transportMu.Lock();defer m.transportMu.Unlock()
 m.mu.RLock()
 f,found:=m.data.BoardTransportFences[id];_,auth:=m.boardAuthLocked(id,token)
 ok:=found&&auth&&!m.storageFault&&boot==m.boardBoot&&f.Boot==boot&&f.Epoch==epoch&&f.Path==path&&validTransportPath(path)&&fn!=nil
 m.mu.RUnlock()
 if !ok{return errors.New("transport fence denied")}
 return fn()
}
// Authoritative read for reconnect/CAS, no student or game state.
func(m *Main) boardTransportState(id,token string)(boardTransportFence,error){
 m.mu.RLock();defer m.mu.RUnlock()
 if _,ok:=m.boardAuthLocked(id,token);!ok||m.storageFault{return boardTransportFence{},errors.New("transport state denied")}
 return m.data.BoardTransportFences[id],nil
}
