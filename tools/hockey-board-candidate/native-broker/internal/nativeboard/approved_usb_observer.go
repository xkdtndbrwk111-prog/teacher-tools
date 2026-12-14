package nativeboard

import("context";"errors";"strings")

var errApprovedADBStopped=errors.New("approved ADB server stopped")
type approvedUSBObserver struct{
 credential Credential
 serial string
 serverPort int
 run adbRun
 check adbListenerCheck
 link *adbBoardLink
 client *Client
}
// No ADB shell, TCP mode, restart or discovery-based new owner approval.
// A clean device-list absence, confirmed missing mapping or approved server
// exit is ordinary loss. Unauthorized/foreign/malformed is a trust hold.
func(o *approvedUSBObserver)observe(ctx context.Context)usbHealth{
 lost:=usbHealth{kind:usbUnavailable};hold:=usbHealth{kind:usbUnverified}
 if e:=o.check(ctx,o.serverPort);e!=nil{if errors.Is(e,errApprovedADBStopped){return lost};return hold}
 raw,e:=o.run(ctx,"devices","-l");if e!=nil||len(raw)>65536{return hold}
 count:=0;present:=false
 for _,line:=range strings.Split(raw,"\n"){
  line=strings.TrimSpace(line);if line==""||line=="List of devices attached"{continue}
  f:=strings.Fields(line);if len(f)<2{return hold}
  count++;if f[0]!=o.serial||f[1]!="device"{return hold};present=true
 }
 if count==0&&!present{return lost};if count!=1{return hold}
 serial,transport,e:=adbUSBIdentity(ctx,o.run);if e!=nil||serial!=o.serial{return hold}
 raw,e=o.run(ctx,"forward","--list");if e!=nil||len(raw)>65536{return hold}
 mapping:=false
 for _,line:=range strings.Split(raw,"\n"){
  f:=strings.Fields(line);if len(f)==0{continue};if len(f)!=3{return hold}
  if o.link!=nil&&f[1]==o.link.local{
   if mapping||f[0]!=o.serial||f[2]!=adbBoardRemote||transport!=o.link.transport{return hold};mapping=true
  }else if f[0]==o.serial&&f[2]==adbBoardRemote{return hold}
 }
 if o.link==nil||!mapping{
  // Exact former allocation is absent. Recreate only on the same approved
  // serial, verified ADB owner, and newly verified USB transport ID.
  if o.client!=nil{o.client.Close();o.client=nil};o.link=nil
  l,e:=newADBBoardLink(ctx,o.serial,o.run,o.check);if e!=nil||l==nil{o.link=l;return hold};o.link=l
  c,e:=newBoardLinkClient(o.credential,l);if e!=nil{return hold};o.client=c
 }
 if o.client==nil{return hold}
 if e=o.link.validate(ctx);e!=nil{return hold}
 s,e:=o.client.readTransportState(ctx)
 if e!=nil{if errors.Is(e,errP5Reachability){return lost};return hold}
 return usbHealth{kind:usbAvailable,client:o.client,state:s}
}
func(o *approvedUSBObserver)close(ctx context.Context){if o.client!=nil{o.client.Close()};if o.link!=nil{_ = o.link.Close(ctx)}}
