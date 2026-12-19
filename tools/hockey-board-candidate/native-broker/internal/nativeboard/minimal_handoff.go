package nativeboard

import "context"

// Candidate handoff bridge: same Manager mutex and durable intent store.
// The legacy full-state UI is blocked in minimal mode; never fabricate a
// detailed Current snapshot from the minimal projection. No polling loop.
type minimalHandoff struct{
 client *minimalClient
 fence transportFence
 previous transportFence
 activationID string
 relayClosed bool
 returnExpected transportFence
 returnID string
 restored transportFence
}
func(*minimalHandoff)Current(context.Context)(Current,error){return Current{},errMinimal}
func(*minimalHandoff)ReceiptState(context.Context,string)(ReceiptState,error){return ReceiptState{},errMinimal}
func(*minimalHandoff)AbandonMissing(context.Context,string,string)error{return errMinimal}
func(*minimalHandoff)Open(context.Context,Open)(Receipt,error){return Receipt{},errMinimal}
func(*minimalHandoff)Command(context.Context,string,Command)(Receipt,error){return Receipt{},errMinimal}
type minimalView struct{State minimalState;Unresolved bool;Receipt string;CanCommand bool}
func(m *Manager)enterMinimal(ctx context.Context,c *minimalClient)(minimalView,error){
 m.mu.Lock();defer m.mu.Unlock()
 usb,ok:=m.net.(*fencedUSBTransport)
 if !ok||c==nil||usb.client.credential!=c.cred||usb.fence.Boot!=c.boot||usb.fence.Path!="usb"||m.lastBoot!=""&&m.lastBoot!=c.boot||m.intent!=nil&&m.intent.Boot!=c.boot{return minimalView{},errMinimal}
 // Disable the full-state path BEFORE any cloud activation. Failure leaves
 // both command interfaces locked; never fall back to stale USB epoch.
 request,e:=ID();if e!=nil{return minimalView{},e}
 h:=&minimalHandoff{client:c,previous:usb.fence,activationID:request}
 if e=m.saveTransition(h);e!=nil{return minimalView{},e}
 m.net=h;usb.client.Close()
 if e=c.waitReady(ctx,usb.fence);e!=nil{return minimalView{},e}
 f,e:=c.activate(ctx,request,usb.fence.Epoch);if e!=nil{return minimalView{},e}
 h.fence=f
 return m.minimalReadLocked(ctx,h)
}
func(m *Manager)minimalReadLocked(ctx context.Context,h *minimalHandoff)(minimalView,error){
 if h.relayClosed||h.fence.Epoch==0||h.fence.Path!="supabase"{return minimalView{},errMinimal}
 s,e:=h.client.state(ctx,h.fence.Epoch);if e!=nil{return minimalView{},e}
 v:=minimalView{State:s,Unresolved:m.intent!=nil||len(s.Pending)>0}
 if i:=m.intent;i!=nil{
  r,e:=h.client.receipt(ctx,h.fence.Epoch,i.id());if e!=nil{return v,e}
  if i.Boot!=s.Boot||r.State!="missing"&&r.State!="abandoned"&&(r.Action!=i.Action||i.Command!=nil&&r.RoomID!=i.Command.RoomID){return v,errMinimal}
  v.Receipt=r.State
  // Only explicit durable committed/abandoned proof retires the original
  // journal; a missing/pending response never causes replay or a new ID.
  if r.State=="committed"||r.State=="abandoned"{
   if e=m.store.Save(nil);e!=nil{return v,e};m.intent=nil
  }
 }
 v.Unresolved=m.intent!=nil||len(s.Pending)>0
 v.CanCommand=!v.Unresolved&&s.NextAction!=""
 return v,nil
}
func(m *Manager)readMinimal(ctx context.Context)(minimalView,error){
 m.mu.Lock();defer m.mu.Unlock()
 h,ok:=m.net.(*minimalHandoff);if !ok{return minimalView{},errMinimal};return m.minimalReadLocked(ctx,h)
}
func(m *Manager)minimalAction(ctx context.Context,action,room string)(minimalView,error){
 m.mu.Lock();defer m.mu.Unlock()
 h,ok:=m.net.(*minimalHandoff);if !ok{return minimalView{},errMinimal}
 v,e:=m.minimalReadLocked(ctx,h);if e!=nil{return v,e}
 if !v.CanCommand||v.State.Room!=room||v.State.NextAction!=action{return v,errMinimal}
 if action=="setup"&&v.State.Phase!="reserved"||(action=="ready"||action=="start")&&v.State.Phase!="prepared"{return v,errMinimal}
 id,e:=ID();if e!=nil{return v,e}
 q:=Command{CommandID:id,ExpectedRevision:v.State.Revision,RoomID:room}
 i:=Intent{Boot:v.State.Boot,Action:action,Command:&q};if !i.valid(){return v,errMinimal}
 if e=m.store.Save(&i);e!=nil{return v,e};m.intent=&i;v.Unresolved=true;v.CanCommand=false
 if _,e=h.client.command(ctx,h.fence.Epoch,action,q);e!=nil{return v,e}
 return m.minimalReadLocked(ctx,h)
}
// A lost activation reply is not proof of failure. USB reconnect checks
// the authoritative fence, including the original transition ID; only this
// handoff's old USB, proposed cloud, or proposed return fence is acceptable.
func(h *minimalHandoff)knownFence(f transportFence)bool{
 if f==h.previous{return true}
 if h.previous.Epoch!=^uint64(0)&&f==(transportFence{h.previous.Epoch+1,"supabase",h.client.boot,h.activationID}){return true}
 return false
}
func(h *minimalHandoff)proposedReturn(f transportFence)bool{return h.returnAt(f,h.client.boot)}
func(h *minimalHandoff)returnAt(f transportFence,boot string)bool{
 return h.returnID!=""&&h.returnExpected.Epoch!=^uint64(0)&&f==(transportFence{h.returnExpected.Epoch+1,"usb",boot,h.returnID})
}
// P5 restarted while the board was on the backup path (phone reboot, field
// 2026-12-19): same pinned identity and credential, a NEW boot, and the
// server's persisted fence still exactly one of this handoff's own fences
// (old USB or the proposed cloud activation, both on the recorded boot) or
// this handoff's own return already committed on the new boot. That proves
// no other path or instance activated in between, as F3 does for USB.
func(h *minimalHandoff)restartedReturn(s transportState)bool{
 if !hexN(s.Boot,48)||s.Boot==h.client.boot{return false}
 if h.restored.Epoch!=0{return h.restored.Boot==s.Boot&&s.Fence==h.restored}
 return h.knownFence(s.Fence)||h.returnAt(s.Fence,s.Boot)
}
// USB must authenticate the same identity and boot (or a verified P5
// restart, restartedReturn). Close cloud before any
// USB activation, even if the cloud activation reply was lost. Advance epoch
// even if the original USB fence is still active: a delayed activation using
// that expected epoch must never succeed after return. Lost return reply is
// resolved by matching its exact committed fence, not by repeating mutations.
func(m *Manager)returnFromMinimal(ctx context.Context,c *Client)(State,error){
 m.mu.Lock();defer m.mu.Unlock()
 h,ok:=m.net.(*minimalHandoff);if !ok||c==nil||c.credential!=h.client.cred{return State{},errMinimal}
 state,e:=c.readTransportState(ctx);if e!=nil{return State{},e}
 if h.restartedReturn(state){usbStage("return-p5-restarted")}else if state.Boot!=h.client.boot{return State{},errMinimal}else if h.restored.Epoch!=0{
  if state.Fence!=h.restored{return State{},errMinimal}
 }else if !h.knownFence(state.Fence)&&!h.proposedReturn(state.Fence){return State{},errMinimal}
 if !h.relayClosed{
  if e=h.client.link.Close();e!=nil{return State{},errMinimal};h.relayClosed=true
 }
 var usb *fencedUSBTransport
 if h.restored.Epoch!=0||h.returnAt(state.Fence,state.Boot){
  usb=&fencedUSBTransport{client:c,fence:state.Fence}
 }else{
  if state.Fence.Epoch==^uint64(0){return State{},errMinimal}
  if h.returnID==""||h.returnExpected!=state.Fence{
   id,e:=ID();if e!=nil{return State{},e};h.returnID=id;h.returnExpected=state.Fence
  }
  if e=m.saveTransition(h);e!=nil{return State{},e}
  usb,e=c.activateUSB(ctx,state.Boot,h.returnID,state.Fence.Epoch);if e!=nil{return State{},e}
 }
 h.restored=usb.fence
 // Temporarily permit only the manager's read/reconcile operation under its
 // own mutex. No other goroutine can send. Keep a blocked handoff if the
 // durable receipt is still missing/pending or the full read fails. Repeated
 // return calls can refresh this exact USB fence without a new activation.
 m.net=usb
 s,e:=m.refresh(ctx)
 if e!=nil||s.Unresolved||s.Current.P5Boot!=state.Boot{
  m.net=h;s.Current.ControlReady=false
  if e!=nil{return s,e}
  if s.Current.P5Boot!=state.Boot{return s,errMinimal}
  return s,nil
 }
 if e=m.saveTransition(nil);e!=nil{m.net=h;s.Current.ControlReady=false;return s,e}
 return s,nil
}
