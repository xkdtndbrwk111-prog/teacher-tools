package nativeboard

import("context";"errors")

// Candidate handoff bridge: same Manager mutex and durable intent store.
// The legacy full-state UI is blocked in minimal mode; never fabricate a
// detailed Current snapshot from the minimal projection. No polling loop.
type minimalHandoff struct{
 client *minimalClient
 fence transportFence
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
 h:=&minimalHandoff{client:c};m.net=h;usb.client.Close()
 request,e:=ID();if e!=nil{return minimalView{},e}
 f,e:=c.activate(ctx,request,usb.fence.Epoch);if e!=nil{return minimalView{},e}
 h.fence=f
 return m.minimalReadLocked(ctx,h)
}
func(m *Manager)minimalReadLocked(ctx context.Context,h *minimalHandoff)(minimalView,error){
 if h.fence.Epoch==0||h.fence.Path!="supabase"{return minimalView{},errMinimal}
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
 v.CanCommand=!v.Unresolved&&(s.Phase=="reserved"||s.Phase=="prepared")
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
 if !v.CanCommand||v.State.Room!=room{return v,errMinimal}
 if action=="setup"&&v.State.Phase!="reserved"||(action=="ready"||action=="start")&&v.State.Phase!="prepared"{return v,errMinimal}
 id,e:=ID();if e!=nil{return v,e}
 q:=Command{CommandID:id,ExpectedRevision:v.State.Revision,RoomID:room}
 i:=Intent{Boot:v.State.Boot,Action:action,Command:&q};if !i.valid(){return v,errMinimal}
 if e=m.store.Save(&i);e!=nil{return v,e};m.intent=&i;v.Unresolved=true;v.CanCommand=false
 if _,e=h.client.command(ctx,h.fence.Epoch,action,q);e!=nil{return v,e}
 return m.minimalReadLocked(ctx,h)
}
// Explicit native transition seam. USB must already be authenticated through
// pinned TLS, and the same cloud session must be closed before reactivation.
// Until a full current snapshot and durable receipt reconciliation succeed,
// the legacy manager is blocked. Pending/missing remains read-only here.
func(m *Manager)returnFromMinimal(ctx context.Context,c *Client)(State,error){
 m.mu.Lock();defer m.mu.Unlock()
 h,ok:=m.net.(*minimalHandoff);if !ok||c==nil||c.credential!=h.client.cred||h.fence.Epoch==0{return State{},errMinimal}
 state,e:=c.readTransportState(ctx);if e!=nil{return State{},e}
 if state.Boot!=h.client.boot||state.Fence!=h.fence{return State{},errMinimal}
 if e=h.client.link.Close();e!=nil{return State{},errMinimal}
 epoch:=h.fence.Epoch;h.fence=transportFence{} // no further cloud requests
 id,e:=ID();if e!=nil{return State{},e}
 usb,e:=c.activateUSB(ctx,state.Boot,id,epoch);if e!=nil{return State{},e}
 m.net=usb
 s,e:=m.refresh(ctx)
 if e!=nil||s.Unresolved{m.net=h;if e==nil{e=errors.New("USB restored; unresolved intent requires separate read-only recovery")};return s,e}
 if s.Current.P5Boot!=state.Boot{m.net=h;return State{},errMinimal}
 return s,nil
}
