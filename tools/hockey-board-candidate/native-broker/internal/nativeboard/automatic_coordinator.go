package nativeboard

import("context";"errors";"sync";"time")

// Opt-in, single-board coordinator. Trusted native device owner supplies
// the USB observer and a fresh provisioned minimal client per loss episode.
// No WebView inputs, general network fallback, device shell or installation.
// The observer must distinguish verified physical/reachability loss from
// trust/identity failure. Unknown or unclassified failures fail closed.
type usbHealthKind uint8
const(
 usbUnverified usbHealthKind=iota
 usbAvailable
 usbUnavailable
)
type usbHealth struct{kind usbHealthKind;client *Client;state transportState}
type usbObserver func(context.Context)usbHealth
type cloudFactory func(context.Context)(*minimalClient,error)
type coordinatorView struct{
 Mode string
 Full *State
 Minimal *minimalView
}
type automaticCoordinator struct{
 mu sync.Mutex
 m *Manager
 observe usbObserver
 cloud cloudFactory
 mode string
 cachedMinimal *minimalView
 returnObserved transportState
 returnSeen bool
}
const usbHealthInterval=2*time.Second
const usbHealthTimeout=1500*time.Millisecond
var errAutoHold=errors.New("automatic transport held")
type blockedTransport struct{}
func(blockedTransport)Current(context.Context)(Current,error){return Current{},errAutoHold}
func(blockedTransport)ReceiptState(context.Context,string)(ReceiptState,error){return ReceiptState{},errAutoHold}
func(blockedTransport)AbandonMissing(context.Context,string,string)error{return errAutoHold}
func(blockedTransport)Open(context.Context,Open)(Receipt,error){return Receipt{},errAutoHold}
func(blockedTransport)Command(context.Context,string,Command)(Receipt,error){return Receipt{},errAutoHold}
func newAutomaticCoordinator(m *Manager,observe usbObserver,cloud cloudFactory)(*automaticCoordinator,error){
 if m==nil||observe==nil||cloud==nil{return nil,errAutoHold}
 m.mu.Lock();defer m.mu.Unlock()
 mode:="usb"
 switch u:=m.net.(type){
 case *fencedUSBTransport:if u.client==nil||u.fence.Path!="usb"||u.fence.Epoch==0{return nil,errAutoHold}
 case *minimalHandoff:if u.client==nil||!u.record().valid(u.client.boot){return nil,errAutoHold};mode="returning"
 default:return nil,errAutoHold
 }
 return &automaticCoordinator{m:m,observe:observe,cloud:cloud,mode:mode},nil
}
func(a *automaticCoordinator)hold()coordinatorView{
 a.m.mu.Lock()
 if h,ok:=a.m.net.(*minimalHandoff);ok{_ = h.client.link.Close();h.relayClosed=true}
 a.m.net=blockedTransport{};a.m.mu.Unlock()
 a.cachedMinimal=nil;a.mode="hold";return coordinatorView{Mode:a.mode}
}
// Poll only the local USB observer, never cloud. Cloud application calls
// occur only on a loss episode, explicit teacher operations or reconciliation.
// The loop is serial, so ticks cannot overlap a switch or replay commands.
func(a *automaticCoordinator)Run(ctx context.Context,publish func(coordinatorView)){
 tick:=time.NewTicker(usbHealthInterval);defer tick.Stop()
 for{
  if ctx.Err()!=nil{return}
  v,_:=a.step(ctx);if publish!=nil{publish(v)}
  select{case <-ctx.Done():return;case <-tick.C:}
 }
}
func(a *automaticCoordinator)step(ctx context.Context)(coordinatorView,error){
 a.mu.Lock();defer a.mu.Unlock()
 if a.mode=="hold"||ctx.Err()!=nil{return coordinatorView{Mode:a.mode},errAutoHold}
 probe,cancel:=context.WithTimeout(ctx,usbHealthTimeout);o:=a.observe(probe);cancel()
 if ctx.Err()!=nil{return coordinatorView{Mode:a.mode},errAutoHold}
 if o.kind==usbUnverified||o.kind!=usbAvailable&&o.kind!=usbUnavailable{return a.hold(),errAutoHold}
 a.m.mu.Lock()
 u,isUSB:=a.m.net.(*fencedUSBTransport);h,isCloud:=a.m.net.(*minimalHandoff)
 a.m.mu.Unlock()
 if !isUSB&&!isCloud{return a.hold(),errAutoHold}
 if o.kind==usbAvailable{
  if o.client==nil||o.state.Boot==""||o.state.Fence.Boot!=o.state.Boot{return a.hold(),errAutoHold}
  if isUSB{
   if o.client.credential!=u.client.credential||o.state.Fence!=u.fence{return a.hold(),errAutoHold}
   // Adopt the freshly verified client (same fence and credential) only
   // under the journal mutex. This permits a re-created owned forward.
   a.m.mu.Lock();if a.m.net!=u{a.m.mu.Unlock();return a.hold(),errAutoHold}
   a.m.net=&fencedUSBTransport{client:o.client,fence:u.fence};a.m.mu.Unlock()
   if o.client!=u.client{u.client.Close()}
   a.mode="usb";return coordinatorView{Mode:"usb"},nil
  }
  if o.client.credential!=h.client.cred||o.state.Boot!=h.client.boot{return a.hold(),errAutoHold}
  // Only the exact previously recorded fences are eligible. A fresh physical
  // enumeration is not sufficient, and a brief return must not churn epochs.
  if !h.knownFence(o.state.Fence)&&!h.proposedReturn(o.state.Fence)&&o.state.Fence!=h.restored{return a.hold(),errAutoHold}
  if !a.returnSeen||a.returnObserved!=o.state{a.returnObserved=o.state;a.returnSeen=true;return coordinatorView{Mode:a.mode},nil}
  a.returnSeen=false
  a.mode="returning"
  s,e:=a.m.returnFromMinimal(ctx,o.client)
  if e!=nil{return coordinatorView{Mode:a.mode},e}
  if s.Unresolved{return coordinatorView{Mode:a.mode,Full:&s},nil}
  a.cachedMinimal=nil;a.mode="usb";return coordinatorView{Mode:a.mode,Full:&s},nil
 }
 // An approved ordinary loss is the only cloud trigger. A failed readiness
 // or activation is not replayed on every tick; wait for USB recovery.
 a.returnSeen=false
 if isCloud{return coordinatorView{Mode:a.mode},nil}
 a.mode="switching"
 c,e:=a.cloud(ctx);if e!=nil||c==nil{return a.hold(),errAutoHold}
 v,e:=a.m.enterMinimal(ctx,c)
 if e!=nil{
  a.m.mu.Lock();_,locked:=a.m.net.(*minimalHandoff);a.m.mu.Unlock()
  if !locked{_ = c.link.Close();return a.hold(),e}
  a.mode="waiting-usb";return coordinatorView{Mode:a.mode},e
 }
 a.cachedMinimal=&v;a.mode="supabase";return coordinatorView{Mode:a.mode,Minimal:&v},nil
}
// Local probe on an already approved native link. No new transport creation,
// arbitrary address or network fallback. Ordinary errors may only be supplied
// by the trusted observer after explicit device/owner verification.
func authenticatedUSBHealth(ctx context.Context,c *Client)usbHealth{
 if c==nil{return usbHealth{kind:usbUnverified}}
 s,e:=c.readTransportState(ctx);if e!=nil{return usbHealth{kind:usbUnverified}}
 return usbHealth{kind:usbAvailable,client:c,state:s}
}
