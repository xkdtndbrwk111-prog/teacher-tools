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
 // Device state that is often transient (offline, unauthorized, second
 // device, ADB request racing an exit). Commands block immediately; the
 // coordinator re-observes within a bounded window, then applies fallback.
 usbTransient
)
type usbHealth struct{kind usbHealthKind;client *Client;state transportState;fallback usbHealthKind}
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
 filter *healthFilter
 // F4: one cloud attempt per loss episode. A refused/expired backup
 // credential is surfaced, not retried on every tick.
 cloudFailed error
 rebootID string
 rebootFrom transportFence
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
// Commands blocked while the exact USB fence is remembered for a verified
// return. Used for the unconfirmed first loss, transient device states and
// a USB loss whose cloud backup is unavailable.
type pausedUSB struct{blockedTransport;u *fencedUSBTransport}
func newAutomaticCoordinator(m *Manager,observe usbObserver,cloud cloudFactory)(*automaticCoordinator,error){
 if m==nil||observe==nil||cloud==nil{return nil,errAutoHold}
 m.mu.Lock();defer m.mu.Unlock()
 mode:="usb"
 switch u:=m.net.(type){
 case *fencedUSBTransport:if u.client==nil||u.fence.Path!="usb"||u.fence.Epoch==0{return nil,errAutoHold}
 case *minimalHandoff:if u.client==nil||!u.record().valid(u.client.boot){return nil,errAutoHold};mode="returning"
 default:return nil,errAutoHold
 }
 return &automaticCoordinator{m:m,observe:observe,cloud:cloud,mode:mode,filter:newHealthFilter(defaultTransportTuning)},nil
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
  v,_:=a.step(ctx);usbModeStage(v.Mode);if publish!=nil{publish(v)}
  select{case <-ctx.Done():return;case <-tick.C:}
 }
}
// Caller holds a.mu. Replace m.net only if it is still exactly `was`.
func(a *automaticCoordinator)swap(was,next transport)bool{
 a.m.mu.Lock();defer a.m.mu.Unlock()
 if a.m.net!=was{return false};a.m.net=next;return true
}
func(a *automaticCoordinator)step(ctx context.Context)(coordinatorView,error){
 a.mu.Lock();defer a.mu.Unlock()
 if a.mode=="hold"||ctx.Err()!=nil{return coordinatorView{Mode:a.mode},errAutoHold}
 probe,cancel:=context.WithTimeout(ctx,usbHealthTimeout);o:=a.observe(probe);cancel()
 if ctx.Err()!=nil{return coordinatorView{Mode:a.mode},errAutoHold}
 decision:=a.filter.classify(o)
 if decision==decHold{return a.hold(),errAutoHold}
 a.m.mu.Lock();net:=a.m.net;a.m.mu.Unlock()
 var u *fencedUSBTransport;paused:=false
 h,isCloud:=net.(*minimalHandoff)
 switch n:=net.(type){case *fencedUSBTransport:u=n;case *pausedUSB:u,paused=n.u,true}
 if u==nil&&!isCloud{return a.hold(),errAutoHold}
 switch decision{
 case decSuspend:
  // Block immediately; no epoch, fence or cloud change on one observation.
  a.returnSeen=false
  if u!=nil&&!paused{
   if !a.swap(net,&pausedUSB{u:u}){return a.hold(),errAutoHold}
   a.mode="checking"
  }
  return coordinatorView{Mode:a.mode},nil
 case decAvailable:
  if o.client==nil||!hexN(o.state.Boot,48){return a.hold(),errAutoHold}
  if u!=nil{
   if o.client.credential!=u.client.credential{return a.hold(),errAutoHold}
   next:=u.fence
   switch{
   case o.state.Fence==u.fence&&o.state.Boot==u.fence.Boot:
   case a.rebootID!=""&&a.rebootFrom==u.fence&&o.state.Fence==(transportFence{u.fence.Epoch+1,"usb",o.state.Boot,a.rebootID}):
    next=o.state.Fence
   case o.state.Boot!=u.fence.Boot&&o.state.Fence==u.fence&&u.fence.Epoch!=^uint64(0):
    // F3 verified P5 restart: same pinned identity and credential, new
    // boot, server fence still exactly ours. CAS a fresh USB epoch; the
    // journal is reconciled by receipt only, never re-sent.
    if !paused{if !a.swap(net,&pausedUSB{u:u}){return a.hold(),errAutoHold};a.m.mu.Lock();net=a.m.net;a.m.mu.Unlock()}
    a.mode="checking"
    if a.rebootID==""||a.rebootFrom!=u.fence{id,e:=ID();if e!=nil{return a.hold(),errAutoHold};a.rebootID,a.rebootFrom=id,u.fence}
    act,stop:=context.WithTimeout(ctx,5*time.Second)
    usb,e:=o.client.activateUSB(act,o.state.Boot,a.rebootID,u.fence.Epoch);stop()
    if e!=nil{return coordinatorView{Mode:a.mode},nil}
    next=usb.fence
   default:
    return a.hold(),errAutoHold
   }
   if !a.swap(net,&fencedUSBTransport{client:o.client,fence:next}){return a.hold(),errAutoHold}
   if o.client!=u.client{u.client.Close()}
   if next!=u.fence{a.rebootID=""}
   a.cloudFailed=nil;a.mode="usb";return coordinatorView{Mode:"usb"},nil
  }
  if o.client.credential!=h.client.cred{usbStage("hold-credential");return a.hold(),errAutoHold}
  if !h.restartedReturn(o.state){
   if o.state.Fence.Boot!=o.state.Boot||o.state.Boot!=h.client.boot{usbStage("hold-boot-mismatch");return a.hold(),errAutoHold}
   // Only the exact previously recorded fences are eligible. A fresh physical
   // enumeration is not sufficient, and a brief return must not churn epochs.
   if !h.knownFence(o.state.Fence)&&!h.proposedReturn(o.state.Fence)&&o.state.Fence!=h.restored{usbStage("hold-fence-unknown");return a.hold(),errAutoHold}
  }
  // else: verified P5 restart while on the backup path (phone reboot); only
  // this handoff's own recorded fences on the old boot are eligible.
  if !a.returnSeen||a.returnObserved!=o.state{a.returnObserved=o.state;a.returnSeen=true;return coordinatorView{Mode:a.mode},nil}
  a.returnSeen=false
  a.mode="returning"
  s,e:=a.m.returnFromMinimal(ctx,o.client)
  if e!=nil{return coordinatorView{Mode:a.mode},e}
  if s.Unresolved{return coordinatorView{Mode:a.mode,Full:&s},nil}
  a.cachedMinimal=nil;a.cloudFailed=nil;a.mode="usb";return coordinatorView{Mode:a.mode,Full:&s},nil
 }
 // decLost: a confirmed approved ordinary loss is the only cloud trigger.
 // A failed readiness or activation is not replayed on every tick.
 a.returnSeen=false
 if isCloud{return coordinatorView{Mode:a.mode},nil}
 if a.cloudFailed!=nil{a.mode="waiting-usb";return coordinatorView{Mode:a.mode},a.cloudFailed}
 if paused{if !a.swap(net,u){return a.hold(),errAutoHold};net=u}
 a.mode="switching"
 c,e:=a.cloud(ctx)
 if e!=nil||c==nil{
  // F4: backup path unavailable (expired/invalid relay credential or
  // relay setup failure before any activation). USB fence is untouched;
  // commands stay blocked until the exact USB fence returns.
  if e==nil{e=errAutoHold}
  if !a.swap(net,&pausedUSB{u:u}){return a.hold(),errAutoHold}
  a.cloudFailed=e;a.mode="waiting-usb";return coordinatorView{Mode:a.mode},e
 }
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
