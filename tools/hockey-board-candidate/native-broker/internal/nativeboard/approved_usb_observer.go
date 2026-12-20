package nativeboard

import("context";"errors";"strings";"time")

var errApprovedADBStopped=errors.New("approved ADB server stopped")
type approvedUSBObserver struct{
 credential Credential
 serial string
 serverPort int
 run adbRun
 check adbListenerCheck
 // Optional (F1): re-verify a replacement approved ADB server after the
 // approved one exited. nil keeps the legacy PID-pinned behaviour.
 reacquire func(context.Context)error
 // Optional (F6): durable record of the single forward this broker owns.
 // staleLocal is a recorded forward left by an earlier instance of this
 // same profile; only that exact serial/local/remote mapping may be removed.
 staleLocal string
 recordForward func(local string)error
 // Optional fixed stage names (usbStage) for the field log; nil in pairing.
 stage func(string)
 link *adbBoardLink
 client *Client
}
func transientHealth(fallback usbHealthKind)usbHealth{return usbHealth{kind:usbTransient,fallback:fallback}}
// No ADB shell, TCP mode, server restart or discovery-based approval: a
// replacement ADB server is adopted only after inventory digest, path and
// actual port-owner verification (reacquire). A clean device-list absence,
// confirmed missing mapping or approved server exit is ordinary loss.
// Device states of the approved phone that are commonly transient (offline,
// unauthorized) block commands immediately and are re-observed within a bounded
// window by the coordinator; foreign/malformed identity is a trust hold.
func(o *approvedUSBObserver)observe(ctx context.Context)usbHealth{
 h,stage:=o.observeStage(ctx)
 if o.stage!=nil{o.stage(stage)}
 return h
}
func(o *approvedUSBObserver)observeStage(ctx context.Context)(usbHealth,string){
 stage:="";h:=o.observeLegacy(ctx,&stage)
 if stage==""{
  switch h.kind{
  case usbAvailable:stage="usb-auth-ok"
  case usbUnavailable:stage="usb-absent"
  case usbTransient:stage="usb-device-transient"
  default:stage="usb-hold"
  }
 }
 return h,stage
}
func(o *approvedUSBObserver)observeLegacy(ctx context.Context,stage *string)usbHealth{
 lost:=usbHealth{kind:usbUnavailable};hold:=usbHealth{kind:usbUnverified}
 if e:=o.check(ctx,o.serverPort);e!=nil{
  if !errors.Is(e,errApprovedADBStopped){
   // A terminating server can drop its listener before the process
   // handle signals. Re-check once shortly; only a proven exit is loss.
   if !o.provenExit(){return hold}
  }
  if o.reacquire==nil{return lost}
  r:=o.reacquire(ctx)
  if errors.Is(r,errApprovedADBStopped){return lost}
  if r!=nil{return hold}
  // New verified server: every forward of the old server is gone.
  o.dropLink()
  if e=o.check(ctx,o.serverPort);e!=nil{return hold}
 }
 // A request error races with an ADB exit (D1b): re-check the owner first,
 // so an approved-server exit is loss and not a trust failure.
 failed:=func()usbHealth{
  if o.provenExit(){o.dropLink();return lost}
  if o.check(ctx,o.serverPort)!=nil{return hold}
  return transientHealth(usbUnverified)
 }
 raw,e:=o.run(ctx,"devices","-l");if e!=nil{return failed()};if len(raw)>65536{return hold}
 // Only this profile's approved serial counts (PO 2026-12-20: another
 // debugging phone on the same PC is ignored, one active at a time).
 count:=0;state:=""
 for _,line:=range strings.Split(raw,"\n"){
  line=strings.TrimSpace(line);if line==""||line=="List of devices attached"{continue}
  f:=strings.Fields(line);if len(f)<2||f[0]!=o.serial{continue}
  count++;state=f[1]
 }
 if count==0{*stage="usb-no-device";return lost}
 if count>1{return hold}
 switch state{
 case "device":
 case "offline":return transientHealth(usbUnavailable)
 case "unauthorized","authorizing","connecting":return transientHealth(usbUnverified)
 default:return hold
 }
 serial,transport,e:=adbUSBIdentity(ctx,o.run,o.serial);if e!=nil{return failed()};if serial!=o.serial{*stage="usb-other-device";return hold}
 newForward:=false
 for pass:=0;;pass++{
  raw,e=o.run(ctx,"forward","--list");if e!=nil{return failed()};if len(raw)>65536{return hold}
  mapping:=false;removed:=false
  for _,line:=range strings.Split(raw,"\n"){
   f:=strings.Fields(line);if len(f)==0{continue};if len(f)!=3{return hold}
   if o.link!=nil&&f[1]==o.link.local{
    if mapping||f[0]!=o.serial||f[2]!=adbBoardRemote||transport!=o.link.transport{return hold};mapping=true
   }else if f[0]==o.serial&&f[2]==adbBoardRemote{
    // F6: only this profile's own recorded leftover, on the verified
    // current USB transport; never remove-all or a foreign mapping.
    // Field 2026-12-20 (B1): a mapping this profile did not record (a
    // forward made by hand or by another tool) is left alone and ignored;
    // the board uses its own tcp:0 forward. Holding on it only stopped the
    // board (it gives no protection: that mapping works either way).
    if pass>0||o.staleLocal==""||f[1]!=o.staleLocal||!adbLocalPort(f[1]){*stage="usb-foreign-forward-ignored";continue}
    if _,e:=o.run(ctx,"-s",o.serial,"forward","--remove",f[1]);e!=nil{return hold}
    o.staleLocal="";removed=true
    if o.recordForward!=nil&&o.recordForward("")!=nil{return hold}
   }
  }
  if removed{continue}
  if o.link==nil||!mapping{
   // Exact former allocation is absent. Recreate only on the same approved
   // serial, verified ADB owner, and newly verified USB transport ID.
   if o.client!=nil{o.client.Close();o.client=nil};o.link=nil
   l,e:=newADBBoardLink(ctx,o.serial,o.run,o.check)
   if l!=nil&&o.recordForward!=nil&&o.recordForward(l.local)!=nil{o.link=l;*stage="usb-forward-record-failed";return hold}
   if e!=nil||l==nil{o.link=l;*stage="usb-forward-failed";return o.exited(hold)};o.link=l
   c,e:=newBoardLinkClient(o.credential,l);if e!=nil{*stage="usb-client-failed";return hold};o.client=c
   newForward=true
  }
  break
 }
 if o.client==nil{return hold}
 if e=o.link.validate(ctx);e!=nil{*stage="usb-forward-invalid";return o.exited(hold)}
 s,e:=o.client.readTransportState(ctx)
 if e!=nil{if errors.Is(e,errP5Reachability){*stage="usb-p5-unreachable";return lost};*stage="usb-auth-failed";return o.exited(hold)}
 if newForward{*stage="usb-forward-new-auth-ok"}
 return usbHealth{kind:usbAvailable,client:o.client,state:s}
}
// A failure on the USB path is a trust failure UNLESS the approved ADB
// server is proven to have exited meanwhile (D1b in-flight race): the
// forwarded stream or mapping vanishes with the server. Loss then; the
// replacement is re-verified by reacquire before any further use.
func(o *approvedUSBObserver)exited(h usbHealth)usbHealth{
 if o.provenExit(){o.dropLink();return usbHealth{kind:usbUnavailable}}
 return h
}
// Bounded poll: a terminating server may drop its listener (check error)
// before its process handle signals. Only a signalled exit counts.
func(o *approvedUSBObserver)provenExit()bool{
 for i:=0;i<4;i++{
  ctx,cancel:=context.WithTimeout(context.Background(),usbHealthTimeout);e:=o.check(ctx,o.serverPort);cancel()
  if errors.Is(e,errApprovedADBStopped){return true}
  if e==nil{return false}
  time.Sleep(150*time.Millisecond)
 }
 return false
}
func(o *approvedUSBObserver)dropLink(){if o.client!=nil{o.client.Close();o.client=nil};o.link=nil}
func(o *approvedUSBObserver)close(ctx context.Context){
 if o.client!=nil{o.client.Close()}
 if o.link!=nil{if o.link.Close(ctx)==nil&&o.recordForward!=nil{_ = o.recordForward("")}}
}
