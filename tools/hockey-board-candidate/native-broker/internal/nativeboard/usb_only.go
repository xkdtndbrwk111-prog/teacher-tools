package nativeboard

import(
 "context"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "net"
 "path/filepath"
 "strings"
 "sync"
 "time"
)

// Isolated USB-only trial. Explicit flag only; never selected from a legacy
// or dual profile. This file deliberately references NO cloud connector:
// no relay client, exchange, socket or credential type exists on this path,
// so cloud application traffic is zero by construction.
//
// Same security envelope as the USB half of the dual candidate: pinned P5
// logical TLS identity (cert DER SHA256 + IP SAN + validity), board token,
// exact approved ADB owner/serial/transport, fixed tcp:28866 remote, P5
// boot + server-issued transport epoch fence, durable intent journal with
// receipt reconciliation. Loss blocks every teacher operation; a command
// whose delivery is uncertain is never re-sent automatically.
// Profile v2 (F0): no stored ADB process ID. The approved server is found
// from the actual port owner and verified by path, inventory digest and
// listener ownership on every start and after every ADB restart.
type usbOnlyProfile struct{
 Version int `json:"version"`
 ADBPort int `json:"adbPort"`
 ADBPath string `json:"adbPath"`
 ADBPin string `json:"adbPin"`
 Serial string `json:"serial"`
 Board string `json:"board"`
 Class string `json:"class"`
}
var usbOnlyProfileKeys=[]string{"version","adbPort","adbPath","adbPin","serial","board","class"}
var errUSBOnlyProfile=errors.New("USB-only trial profile unavailable")
func validADBConfig(a pairADB)bool{return a.PID!=0&&validADBLocation(a)}
func validADBLocation(a pairADB)bool{
 return a.Port>=1024&&a.Port<=65535&&filepath.IsAbs(a.Path)&&strings.EqualFold(filepath.Base(a.Path),"adb.exe")&&hexN(a.Pin,64)&&adbSafeSerial(a.Serial)
}
func(u usbOnlyProfile)adb()pairADB{return pairADB{0,u.ADBPort,u.ADBPath,u.ADBPin,u.Serial}}
func(u usbOnlyProfile)valid(c Credential)bool{
 return u.Version==2&&validADBLocation(u.adb())&&validCredential(c,false)&&c.Token!=""&&u.Board==c.BoardID&&u.Class==c.ClassID
}
func validClassID(s string)bool{
 if len(s)<1||len(s)>64{return false}
 for _,c:=range s{if !(c>='a'&&c<='z'||c>='A'&&c<='Z'||c>='0'&&c<='9'||c=='-'||c=='_'){return false}}
 return true
}

// ---- runtime coordinator -------------------------------------------------

type usbOnlyCoordinator struct{
 mu sync.Mutex
 m *Manager
 observe usbObserver
 cred Credential
 fence transportFence
 mode string // usb | checking | offline | hold
 filter *healthFilter
 // A P5 restart re-activation whose reply may have been lost. Only this
 // exact server-issued result is accepted later; never a new request ID.
 rebootID string
 rebootFrom transportFence
}
func newUSBOnlyCoordinator(m *Manager,observe usbObserver)(*usbOnlyCoordinator,error){
 if m==nil||observe==nil{return nil,errAutoHold}
 m.mu.Lock();defer m.mu.Unlock()
 u,ok:=m.net.(*fencedUSBTransport)
 if !ok||u.client==nil||u.fence.Path!="usb"||u.fence.Epoch==0||!hexN(u.fence.Boot,48)||!hexN(u.fence.RequestID,48){return nil,errAutoHold}
 return &usbOnlyCoordinator{m:m,observe:observe,cred:u.client.credential,fence:u.fence,mode:"usb",filter:newHealthFilter(defaultTransportTuning)},nil
}
// Caller holds a.mu. All later reads/writes fail until a verified return.
func(a *usbOnlyCoordinator)block(mode string){
 a.m.mu.Lock();if u,ok:=a.m.net.(*fencedUSBTransport);ok&&u.client!=nil{u.client.Close()};a.m.net=blockedTransport{};a.m.mu.Unlock()
 a.mode=mode
}
func(a *usbOnlyCoordinator)adopt(c *Client,f transportFence){
 a.m.mu.Lock();prev,_:=a.m.net.(*fencedUSBTransport);a.m.net=&fencedUSBTransport{client:c,fence:f};a.m.mu.Unlock()
 if prev!=nil&&prev.client!=nil&&prev.client!=c{prev.client.Close()}
 a.fence=f;a.mode="usb"
}
// Local USB observer only. The first unverified observation blocks every
// teacher operation; only a confirmed ordinary loss is reported offline.
// Return is accepted only for the identical credential and the identical
// server-issued fence (epoch/path/boot/request). The single exception is a
// verified P5 restart (F3): same pinned identity, a NEW boot, and the
// server's persisted fence still exactly ours, which proves no other path
// or instance activated in between. A fresh epoch is then obtained by CAS
// from that fence. Durable intents are reconciled by receipt only (never
// re-sent); commands stay blocked by the manager until reconciled.
// Anything else, including any trust/identity failure, is a terminal hold.
func(a *usbOnlyCoordinator)step(ctx context.Context)(string,error){
 a.mu.Lock();defer a.mu.Unlock()
 if a.mode=="hold"||ctx.Err()!=nil{return a.mode,errAutoHold}
 probe,cancel:=context.WithTimeout(ctx,usbHealthTimeout);o:=a.observe(probe);cancel()
 if ctx.Err()!=nil{return a.mode,errAutoHold}
 switch a.filter.classify(o){
 case decSuspend:
  if a.mode=="usb"{a.block("checking")}
  return a.mode,nil
 case decLost:
  if a.mode!="offline"{a.block("offline")}
  return a.mode,nil
 case decAvailable:
  if o.client==nil||o.client.credential!=a.cred||!hexN(o.state.Boot,48){a.block("hold");return a.mode,errAutoHold}
  if o.state.Fence==a.fence&&o.state.Boot==a.fence.Boot{a.adopt(o.client,a.fence);return a.mode,nil}
  if a.rebootID!=""&&o.state.Fence==(transportFence{a.rebootFrom.Epoch+1,"usb",o.state.Boot,a.rebootID}){
   a.rebootID="";a.adopt(o.client,o.state.Fence);return a.mode,nil
  }
  if o.state.Boot!=a.fence.Boot&&o.state.Fence==a.fence&&a.fence.Epoch!=^uint64(0){
   if a.mode=="usb"{a.block("checking")}
   if a.rebootID==""||a.rebootFrom!=a.fence{id,e:=ID();if e!=nil{a.block("hold");return a.mode,errAutoHold};a.rebootID,a.rebootFrom=id,a.fence}
   act,stop:=context.WithTimeout(ctx,5*time.Second)
   usb,e:=o.client.activateUSB(act,o.state.Boot,a.rebootID,a.fence.Epoch);stop()
   // Unknown outcome: stay blocked; the next observation either shows the
   // exact pending result or the unchanged fence (same request ID retried).
   if e!=nil{return a.mode,nil}
   a.rebootID="";a.adopt(o.client,usb.fence);return a.mode,nil
  }
  a.block("hold");return a.mode,errAutoHold
 default:
  a.block("hold");return a.mode,errAutoHold
 }
}
func(a *usbOnlyCoordinator)Run(ctx context.Context){
 tick:=time.NewTicker(usbHealthInterval);defer tick.Stop()
 for{
  if ctx.Err()!=nil{return}
  _,_ = a.step(ctx)
  select{case <-ctx.Done():return;case <-tick.C:}
 }
}
// Same pipe surface as the USB half of the dual trial. Pairing is never a
// pipe operation here; it is the separate explicit --usb-only-pair command.
func(b *Broker)runUSBOnly(ctx context.Context,q pipeRequest)(any,error){
 a:=b.usbOnly;a.mu.Lock();defer a.mu.Unlock()
 if q.Op=="transport-status"{
  var empty struct{};if !strictObject(q.Args,nil,&empty){return nil,errAutoHold}
  return map[string]string{"mode":a.mode},nil
 }
 if a.mode!="usb"||q.Op=="pair-request"||q.Op=="pair-claim"||q.Op=="minimal-refresh"||q.Op=="minimal-action"{return nil,errAutoHold}
 a.m.mu.Lock();u,ok:=a.m.net.(*fencedUSBTransport);a.m.mu.Unlock()
 if !ok||u.fence!=a.fence{return nil,errAutoHold}
 b.client=u.client
 fenced,e:=u.context(ctx);if e!=nil{return nil,e}
 return b.runLegacy(fenced,q)
}

// ---- explicit pairing / provisioning ------------------------------------

// Non-secret operator inputs only (endpoint, independently read pin, the
// existing board ID, expected class, the one-time 8-digit code shown on the
// phone, approved ADB owner metadata). Read once, fully, before any network
// action: a later stdin EOF cannot affect the claimed credential.
type usbOnlyPairInput struct{
 Endpoint string `json:"endpoint"`
 Pin string `json:"pin"`
 BoardID string `json:"boardId"`
 ClassID string `json:"classId"`
 Code string `json:"code"`
 ADB pairADB `json:"adb"`
}
func parseUSBOnlyPair(in io.Reader)(usbOnlyPairInput,error){
 var q usbOnlyPairInput
 raw,e:=io.ReadAll(io.LimitReader(in,4097));if e!=nil||len(raw)>4096{return q,errUSBOnlyProfile};defer clear(raw)
 var v struct{Endpoint,Pin,BoardID,ClassID,Code string;ADB json.RawMessage `json:"adb"`}
 if !strictObject(raw,[]string{"endpoint","pin","boardId","classId","code","adb"},&v)||!strictObject(v.ADB,[]string{"adbPid","adbPort","adbPath","adbPin","serial"},&q.ADB){return usbOnlyPairInput{},errUSBOnlyProfile}
 q.Endpoint,q.Pin,q.BoardID,q.ClassID,q.Code=v.Endpoint,v.Pin,v.BoardID,v.ClassID,v.Code
 _,port,_:=net.SplitHostPort(q.Endpoint)
 if !validCredential(Credential{Endpoint:q.Endpoint,Pin:q.Pin,BoardID:q.BoardID},false)||port!="28864"||!validClassID(q.ClassID)||len(q.Code)!=8||strings.Trim(q.Code,"0123456789")!=""||!validADBConfig(q.ADB){return usbOnlyPairInput{},errUSBOnlyProfile}
 return q,nil
}
type usbOnlyCommit func(Credential,usbOnlyProfile)error
const usbOnlyClaimWindow=115*time.Second
const usbOnlyClaimPoll=2*time.Second
// One process holds the claimed token from P5's single reply until the
// DPAPI commit. Output carries the board ID (for on-phone comparison) and
// fixed stage markers only: never the token, claim, code or pin.
func pairUSBOnly(ctx context.Context,q usbOnlyPairInput,link boardLink,commit usbOnlyCommit,out io.Writer,onRequested func(string))(Credential,error){
 fail:=errors.New("USB-only pairing unavailable")
 c:=Credential{Endpoint:q.Endpoint,Pin:q.Pin,BoardID:q.BoardID}
 client,e:=newBoardLinkClient(c,link);if e!=nil{return Credential{},fail};defer client.Close()
 req,e:=client.RequestPair(ctx,q.Code);if e!=nil{return Credential{},fail}
 fmt.Fprintln(out,"USB_ONLY_PAIR_REQUESTED boardId="+c.BoardID+" compare on phone, then approve")
 if onRequested!=nil{onRequested(req.RequestID)}
 window,cancel:=context.WithTimeout(ctx,usbOnlyClaimWindow);defer cancel()
 var claimed Credential
 for{
  // Before approval P5 refuses the claim without consuming the window.
  claimed,e=client.ClaimPair(window,req)
  if e==nil{break}
  // A reply that P5 issued but the board rejects is final, never retried.
  if strings.Contains(e.Error(),"claimed board identity"){return Credential{},fail}
  select{case <-window.Done():return Credential{},fail;case <-time.After(usbOnlyClaimPoll):}
 }
 if claimed.BoardID!=q.BoardID||claimed.ClassID!=q.ClassID||claimed.Token==""{return Credential{},fail}
 p:=usbOnlyProfile{2,q.ADB.Port,q.ADB.Path,q.ADB.Pin,q.ADB.Serial,claimed.BoardID,claimed.ClassID}
 if !p.valid(claimed){return Credential{},fail}
 // Durable commit precedes any further use of the token.
 if commit(claimed,p)!=nil{return Credential{},fail}
 fmt.Fprintln(out,"USB_ONLY_PAIR_COMMITTED classId="+claimed.ClassID)
 v,e:=newBoardLinkClient(claimed,link);if e!=nil{return claimed,fail};defer v.Close()
 if _,e=v.Me(ctx);e!=nil{return claimed,fail}
 fmt.Fprintln(out,"USB_ONLY_PAIR_VERIFIED")
 return claimed,nil
}

// Fresh server-issued USB epoch for this broker instance, which fences any
// earlier instance. A prior P5 boot is acceptable at open time (the fence
// record and journal are re-validated); a dual cloud fence is not: that
// belongs to the separate dual recovery procedure. Pending intents are not
// sent; Manager.refresh reconciles their receipt before any new command.
func openUSBOnlyManager(ctx context.Context,health usbHealth,j intentStore)(*Manager,error){
 s:=health.state
 if health.kind!=usbAvailable||health.client==nil||j==nil||!hexN(s.Boot,48){return nil,errUSBOnlyProfile}
 if s.Fence.Epoch!=0&&s.Fence.Path!="usb"{return nil,errUSBOnlyProfile}
 id,e:=ID();if e!=nil{return nil,errUSBOnlyProfile}
 usb,e:=health.client.activateUSB(ctx,s.Boot,id,s.Fence.Epoch);if e!=nil{return nil,errUSBOnlyProfile}
 return newManager(usb,j)
}
