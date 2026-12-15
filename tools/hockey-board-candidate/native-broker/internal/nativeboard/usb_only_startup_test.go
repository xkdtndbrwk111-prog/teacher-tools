package nativeboard

import("context";"encoding/json";"errors";"testing")

func TestUSBOnlyColdStart(t *testing.T){
 ctx:=context.Background()
 _,boot,fence,rt,mk:=usbOnlyFixture(t)
 h:=usbHealth{kind:usbUnavailable}
 calls,activations:=0,0
 b:=&Broker{}
 b.usbStartup=&usbOnlyStartup{observe:func(context.Context)usbHealth{calls++;return h},activate:func(context.Context,usbHealth)error{activations++;return nil}}
 q:=pipeRequest{1,"identity",json.RawMessage("{}")}
 for _,op:=range []string{"open","current","retry","recover","pair-request","pair-claim","minimal-refresh","transport-status"}{
  if _,e:=b.run(ctx,pipeRequest{1,op,json.RawMessage("{}")});!errors.Is(e,errAutoHold){t.Fatal(op,e)}
 }
 if _,e:=b.run(ctx,pipeRequest{1,"identity",json.RawMessage(`{"bad":1}`)});e==nil{t.Fatal("invalid args")}
 if calls!=0{t.Fatal("nonidentity observed")}
 for i:=0;i<3;i++{v,e:=b.run(ctx,q);if e!=nil||v.(map[string]bool)["usbWaiting"]!=true{t.Fatal(v,e)}}
 if calls!=3||activations!=0{t.Fatal("early activation")}
 h=usbHealth{kind:usbAvailable,client:mk(),state:transportState{Boot:boot,Fence:fence}}
 // Test gate only: the actual manager is exercised by frozen integration suite.
 _,ready,e:=b.usbStartup.step(ctx,q);if e!=nil||!ready||activations!=1{t.Fatal(ready,e)}
 if rt.n.Load()!=0{t.Fatal("startup sent unintended application traffic")}
}
func TestUSBOnlyColdStartTerminalHold(t *testing.T){
 ctx:=context.Background();_,boot,fence,_,mk:=usbOnlyFixture(t)
 for _,bad:=range []usbHealth{{kind:usbUnverified},{kind:usbAvailable},{kind:usbAvailable,client:mk(),state:transportState{Boot:boot,Fence:fence}}}{
  h:=bad;calls:=0
  s:=&usbOnlyStartup{observe:func(context.Context)usbHealth{calls++;return h},activate:func(context.Context,usbHealth)error{return errAutoHold}}
  q:=pipeRequest{1,"identity",json.RawMessage("{}")}
  if _,ready,e:=s.step(ctx,q);e==nil||ready{t.Fatal("unsafe initial state")}
  h=usbHealth{kind:usbUnavailable}
  if _,_,e:=s.step(ctx,q);e==nil||calls!=1{t.Fatal("terminal hold retried",calls)}
 }
}
