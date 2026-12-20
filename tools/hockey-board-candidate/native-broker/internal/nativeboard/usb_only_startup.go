package nativeboard

import("context";"time")

// Initial USB-only wait owns the same locked, approved profile and ADB
// owner. A negative identity reply is not a paired or authenticated board.
// Only a positively classified ordinary absence is retryable; no command,
// pairing, cloud or automatic retransmission is available before activation.
type usbOnlyStartup struct{
 observe usbObserver
 activate func(context.Context,usbHealth)error
 held bool
 // filter, when set, applies the transient window to the startup wait: a
 // phone that is still authorizing/connecting after a PC reboot keeps the
 // wait (no activation, no command) until the window is exhausted, then
 // the fallback applies (ordinary absence keeps waiting, otherwise hold).
 filter *healthFilter
 // Optional fixed stage line (field log) when the wait ends in a hold,
 // so a silent stop is visible (field 2026-12-20, B2).
 stage func(string)
}
func(s *usbOnlyStartup)hold()(any,bool,error){
 if !s.held&&s.stage!=nil{s.stage("start-held")}
 s.held=true;return nil,false,errAutoHold
}
// A fresh ADB server lists the phone a moment after it starts (field
// 2026-12-20, B2: "usb-absent" in the same second the board started adb with
// the phone attached). Absence or a transient state at start is re-observed
// a few times, bounded, before the wait begins.
var(usbStartSettleTries=3;usbStartSettleDelay=time.Second)
func settleInitialUSB(ctx context.Context,observe usbObserver,h usbHealth)usbHealth{
 for i:=0;i<usbStartSettleTries&&(h.kind==usbUnavailable||h.kind==usbTransient);i++{
  select{case <-ctx.Done():return h;case <-time.After(usbStartSettleDelay):}
  h=observe(ctx)
 }
 return h
}
func(s *usbOnlyStartup)step(ctx context.Context,q pipeRequest)(data any,ready bool,err error){
 var empty struct{}
 if s==nil||s.held||q.Op!="identity"||!strictObject(q.Args,nil,&empty){return nil,false,errAutoHold}
 if ctx.Err()!=nil||s.observe==nil||s.activate==nil{return s.hold()}
 probe,cancel:=context.WithTimeout(ctx,8*time.Second)
 h:=s.observe(probe);cancel()
 if ctx.Err()!=nil{return s.hold()}
 if s.filter!=nil&&h.kind==usbTransient{
  switch s.filter.classify(h){
  case decSuspend:return map[string]bool{"usbWaiting":true},false,nil
  case decLost:s.filter.reset();return map[string]bool{"usbWaiting":true},false,nil
  default:return s.hold()
  }
 }
 if s.filter!=nil&&h.kind==usbUnavailable{s.filter.reset()}
 switch h.kind{
 case usbUnavailable:
  return map[string]bool{"usbWaiting":true},false,nil
 case usbAvailable:
  if h.client==nil||s.activate(ctx,h)!=nil{return s.hold()}
  if s.stage!=nil{s.stage("start-usb-ready")}
  return nil,true,nil
 default:
  return s.hold()
 }
}
