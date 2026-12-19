package nativeboard

import("context";"encoding/hex";"errors";"path/filepath";"strings";"time")

// Separate explicit native trial, never silently enabled from legacy profile,
// WebView or remote input. DPAPI CurrentUser protected configuration only.
type dualProfile struct{
 Version int `json:"version"`
 ADBPort int `json:"adbPort"`
 ADBPath string `json:"adbPath"`
 ADBPin string `json:"adbPin"`
 Serial string `json:"serial"`
 Endpoint string `json:"endpoint"`
 Publishable string `json:"publishable"`
 JWT string `json:"jwt"`
 Session string `json:"session"`
 Board string `json:"board"`
 Key string `json:"key"`
}
// Profile v2 (F0): no process ID and no P5 boot are stored. The ADB owner is
// re-verified from the approved path/digest/port at runtime, and the P5 boot,
// transport epoch and receipts are always taken from authenticated runtime
// state and re-validated; they are never trusted from a stored profile.
var dualProfileKeys=[]string{"version","adbPort","adbPath","adbPin","serial","endpoint","publishable","jwt","session","board","key"}
var errDualProfile=errors.New("dual trial profile unavailable")
var errRelayExpired=errors.New("backup relay credential expired; USB unaffected")
func(d dualProfile)relay()privateRelayConfig{return privateRelayConfig{d.Endpoint,d.Publishable,d.JWT,d.Session}}
// Structural validity only: an expired relay JWT disables just the backup path.
// An empty JWT marks an automatically issued profile (2026-12-19): the
// topic (session) and key are fixed at registration, tokens live in relay.dat
// and are issued, refreshed and recovered by relayTokenSource.
func(d dualProfile)valid(c Credential,_ time.Time)bool{
 return d.Version==2&&d.ADBPort>=1024&&d.ADBPort<=65535&&filepath.IsAbs(d.ADBPath)&&strings.EqualFold(filepath.Base(d.ADBPath),"adb.exe")&&hexN(d.ADBPin,64)&&adbSafeSerial(d.Serial)&&d.Board==c.BoardID&&hexN(d.Key,64)&&(d.relay().validShape()||d.automaticRelay())
}
func(d dualProfile)automaticRelay()bool{return d.JWT==""&&d.relay().siteOK()}
func(d dualProfile)relayUsable(now time.Time)bool{return d.relay().valid(now)}
func parseDualProfile(raw []byte,c Credential)(dualProfile,error){
 var d dualProfile
 if !strictObject(raw,dualProfileKeys,&d)||!d.valid(c,time.Now()){return dualProfile{},errDualProfile}
 return d,nil
}
func loadDualProfile(path string,c Credential)(dualProfile,error){
 raw,e:=loadProtected(path);if e!=nil{return dualProfile{},errDualProfile};defer clear(raw)
 return parseDualProfile(raw,c)
}
// boot is the authenticated runtime P5 boot of the USB fence being handed off
// (or of the last authenticated USB fence for a cold start); never stored.
func(d dualProfile)makeCloud(c Credential,boot string)(*minimalClient,error){return d.makeCloudFrom(c,boot,nil)}
// src (automatic relay credentials, may be nil) supplies fresh access tokens
// for d's session; without it the stored JWT must still be valid.
func(d dualProfile)makeCloudFrom(c Credential,boot string,src relayConfigSource)(*minimalClient,error){
 if !d.valid(c,time.Now())||!hexN(boot,48){return nil,errDualProfile}
 if src==nil&&!d.relayUsable(time.Now()){return nil,errRelayExpired}
 key,e:=hex.DecodeString(d.Key);if e!=nil{return nil,errDualProfile};defer clear(key)
 l,e:=newPrivateRealtimeExchangeFrom(d.relay(),src);if e!=nil{return nil,e}
 v,e:=newMinimalClient(c,boot,d.Session,key,l);if e!=nil{_ = l.Close();return nil,e};return v,nil
}
type safeMinimalState struct{
 Kind string `json:"kind"`
 Mode string `json:"mode"`
 P5Boot string `json:"p5Boot"`
 RoomID string `json:"roomId,omitempty"`
 Phase string `json:"phase"`
 Unresolved bool `json:"unresolved"`
 CanCommand bool `json:"canCommand"`
 NextAction string `json:"nextAction,omitempty"`
}
func minimalPipe(v minimalView)safeMinimalState{action:="";if v.CanCommand&&!v.Unresolved{action=v.State.NextAction};return safeMinimalState{"native-board-minimal-v1","supabase",v.State.Boot,v.State.Room,v.State.Phase,v.Unresolved,action!="",action}}
// Pipe operations share the coordinator lock, so transitions cannot overlap
// teacher mutations or invitation/result operations. Only a sanitized status
// and minimal projection are returned in cloud mode. No automatic replay.
func(b *Broker)run(ctx context.Context,q pipeRequest)(any,error){
 if b.usbStartup!=nil{
  v,ready,e:=b.usbStartup.step(ctx,q);if e!=nil||!ready{return v,e}
  b.usbStartup=nil
  if b.usbOnly==nil&&b.dual==nil{return nil,errAutoHold}
 }
 if b.usbOnly!=nil{return b.runUSBOnly(ctx,q)}
 if b.dual==nil{return b.runLegacy(ctx,q)}
 a:=b.dual;a.mu.Lock();defer a.mu.Unlock()
 if q.Op=="transport-status"{
  var empty struct{};if !strictObject(q.Args,nil,&empty){return nil,errAutoHold}
  return map[string]string{"mode":a.mode},nil
 }
 if a.mode=="usb"{
  a.m.mu.Lock();u,ok:=a.m.net.(*fencedUSBTransport);a.m.mu.Unlock()
  if !ok{return nil,errAutoHold}
  b.client=u.client
  // Direct invitation/confirm endpoints also require the immutable USB fence.
  fenced,e:=u.context(ctx);if e!=nil{return nil,e}
  if q.Op=="pair-request"||q.Op=="pair-claim"{return nil,errAutoHold}
  return b.runLegacy(fenced,q)
 }
 if a.mode!="supabase"{return nil,errAutoHold}
 switch q.Op{
 case "current":
  var empty struct{};if !strictObject(q.Args,nil,&empty){return nil,errAutoHold}
  // A regular UI poll must NOT become a periodic cloud application request.
  // Use the latest authenticated projection; explicit refresh is separate.
  if a.cachedMinimal==nil{a.m.mu.Lock();defer a.m.mu.Unlock();h,ok:=a.m.net.(*minimalHandoff);if !ok{return nil,errAutoHold};return safeMinimalState{Kind:"native-board-minimal-v1",Mode:"supabase",P5Boot:h.client.boot,Phase:"unavailable",Unresolved:a.m.intent!=nil},nil};return minimalPipe(*a.cachedMinimal),nil
 case "minimal-refresh":
  var empty struct{};if !strictObject(q.Args,nil,&empty){return nil,errAutoHold}
  v,e:=a.m.readMinimal(ctx);if e!=nil{a.cachedMinimal=nil;return nil,e};a.cachedMinimal=&v;return minimalPipe(v),nil
 case "minimal-action":
  var arg struct{RoomID string `json:"roomId"`;Action string `json:"action"`};if !strictObject(q.Args,[]string{"roomId","action"},&arg)||!hexN(arg.RoomID,48)||a.cachedMinimal==nil||!a.cachedMinimal.CanCommand||a.cachedMinimal.State.Room!=arg.RoomID||a.cachedMinimal.State.NextAction!=arg.Action{return nil,errAutoHold}
  v,e:=a.m.minimalAction(ctx,arg.Action,arg.RoomID);if e!=nil{a.cachedMinimal=nil;return nil,e};a.cachedMinimal=&v;return minimalPipe(v),nil
 default:return nil,errAutoHold
 }
}
// No credentials exposed in pipe messages, logs or generated default files.
// Relay shell that never dials: used only to restore a recorded handoff at
// restart when the backup credential has expired. Restoration needs no
// cloud request; any attempted exchange fails closed.
type inertExchange struct{}
func(inertExchange)Exchange(context.Context,[]byte)([]byte,error){return nil,errRelayExpired}
func(inertExchange)Close()error{return nil}
func(d dualProfile)inertCloud(c Credential,boot string)(*minimalClient,error){
 if !d.valid(c,time.Now())||!hexN(boot,48){return nil,errDualProfile}
 key,e:=hex.DecodeString(d.Key);if e!=nil{return nil,errDualProfile};defer clear(key)
 return newMinimalClient(c,boot,d.Session,key,inertExchange{})
}
