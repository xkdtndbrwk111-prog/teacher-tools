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
}
func(s *usbOnlyStartup)step(ctx context.Context,q pipeRequest)(data any,ready bool,err error){
 var empty struct{}
 if s==nil||s.held||q.Op!="identity"||!strictObject(q.Args,nil,&empty){return nil,false,errAutoHold}
 if ctx.Err()!=nil||s.observe==nil||s.activate==nil{s.held=true;return nil,false,errAutoHold}
 probe,cancel:=context.WithTimeout(ctx,8*time.Second)
 h:=s.observe(probe);cancel()
 if ctx.Err()!=nil{s.held=true;return nil,false,errAutoHold}
 if s.filter!=nil&&h.kind==usbTransient{
  switch s.filter.classify(h){
  case decSuspend:return map[string]bool{"usbWaiting":true},false,nil
  case decLost:s.filter.reset();return map[string]bool{"usbWaiting":true},false,nil
  default:s.held=true;return nil,false,errAutoHold
  }
 }
 if s.filter!=nil&&h.kind==usbUnavailable{s.filter.reset()}
 switch h.kind{
 case usbUnavailable:
  return map[string]bool{"usbWaiting":true},false,nil
 case usbAvailable:
  if h.client==nil||s.activate(ctx,h)!=nil{s.held=true;return nil,false,errAutoHold}
  return nil,true,nil
 default:
  s.held=true;return nil,false,errAutoHold
 }
}
