package nativeboard

import (
 "context"
 "testing"
 "time"
)

// Field 2026-12-20 (B2): a fresh ADB server lists the phone a moment late;
// start re-observes (bounded) and a hold is always reported as a stage line.
func TestUSBStartSettleAndHeldStage(t *testing.T){
 oldTries,oldDelay:=usbStartSettleTries,usbStartSettleDelay
 usbStartSettleTries,usbStartSettleDelay=3,5*time.Millisecond
 defer func(){usbStartSettleTries,usbStartSettleDelay=oldTries,oldDelay}()
 n:=0
 seq:=[]usbHealthKind{usbUnavailable,usbUnavailable,usbAvailable}
 observe:=func(context.Context)usbHealth{k:=seq[n];if n<len(seq)-1{n++};return usbHealth{kind:k}}
 if h:=settleInitialUSB(context.Background(),observe,observe(context.Background()));h.kind!=usbAvailable{p2Result(t,"USB-START-SETTLE","FAIL","late phone");t.Fatal(h.kind)}
 n=0;seq=[]usbHealthKind{usbUnavailable}
 calls:=0;absent:=func(context.Context)usbHealth{calls++;return usbHealth{kind:usbUnavailable}}
 if h:=settleInitialUSB(context.Background(),absent,usbHealth{kind:usbUnavailable});h.kind!=usbUnavailable||calls!=3{t.Fatal("bounded",calls)}
 calls=0
 if h:=settleInitialUSB(context.Background(),absent,usbHealth{kind:usbUnverified});h.kind!=usbUnverified||calls!=0{t.Fatal("hold must not be retried",calls)}
 p2Result(t,"USB-START-SETTLE","PASS","fresh_adb_late_listing_reobserved_3x_bounded_hold_not_retried")
 var stages []string
 s:=&usbOnlyStartup{observe:func(context.Context)usbHealth{return usbHealth{kind:usbUnverified}},activate:func(context.Context,usbHealth)error{return nil},stage:func(v string){stages=append(stages,v)}}
 q:=pipeRequest{Op:"identity",Args:[]byte("{}")}
 if _,_,e:=s.step(context.Background(),q);e==nil{t.Fatal("hold not reported")}
 if _,_,e:=s.step(context.Background(),q);e==nil{t.Fatal("held must stay")}
 if len(stages)!=1||stages[0]!="start-held"{p2Result(t,"USB-START-HELD-STAGE","FAIL","stage");t.Fatal(stages)}
 p2Result(t,"USB-START-HELD-STAGE","PASS","hold_reported_once_as_start-held")
}
