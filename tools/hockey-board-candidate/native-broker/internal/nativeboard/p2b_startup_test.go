package nativeboard

import("context";"encoding/json";"fmt";"testing";"time")

// Startup gate transient window (portable): transient observations keep the
// wait without activation; exhausting the window applies the fallback.
func TestP2BStartupTransientWindow(t *testing.T){
 ctx:=context.Background();q:=pipeRequest{1,"identity",json.RawMessage("{}")}
 run:=func(h usbHealth,n int)(waits int,held bool,activations int){
  now:=time.Unix(1000,0)
  f:=newHealthFilter(defaultTransportTuning);f.now=func()time.Time{now=now.Add(time.Second);return now}
  s:=&usbOnlyStartup{observe:func(context.Context)usbHealth{return h},activate:func(context.Context,usbHealth)error{activations++;return nil},filter:f}
  for i:=0;i<n;i++{
   v,_,e:=s.step(ctx,q)
   if e!=nil{held=true;break}
   if w,_:=v.(map[string]bool);w["usbWaiting"]{waits++}
  }
  return
 }
 w1,h1,a1:=run(transientHealth(usbUnverified),10)
 w2,h2,a2:=run(transientHealth(usbUnavailable),10)
 ok:=w1==defaultTransportTuning.TransientMaxObservations-1&&h1&&a1==0&&w2==10&&!h2&&a2==0
 out:="FAIL";if ok{out="PASS"}
 p2Result(t,"D1-BOOT-GATE",out,fmt.Sprintf("unverified transient: waits=%d then held=%v; own-offline transient: waits=%d held=%v; activations=%d",w1,h1,w2,h2,a1+a2))
 if !ok{t.Fatal("startup transient window")}
}
