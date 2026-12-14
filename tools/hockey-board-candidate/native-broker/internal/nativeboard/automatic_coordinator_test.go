package nativeboard

import("context";"encoding/json";"errors";"net/http";"strings";"testing")

func TestAutomaticCoordinatorNoIdleRelayAndSingleLoss(t *testing.T){
 ctx:=context.Background();cred:=Credential{"192.168.1.2:28864",strings.Repeat("a",64),strings.Repeat("b",48),strings.Repeat("c",64),"class-a","Synthetic"}
 boot,session,room:=strings.Repeat("d",48),strings.Repeat("e",48),strings.Repeat("f",48)
 usb:=&Client{credential:cred,transport:&http.Transport{}}
 fence:=transportFence{1,"usb",boot,strings.Repeat("1",48)}
 j:=&memoryJournal{};m,e:=newManager(&fencedUSBTransport{client:usb,fence:fence},j);if e!=nil{t.Fatal(e)}
 health:=usbHealth{kind:usbAvailable,client:usb,state:transportState{Boot:boot,Fence:fence}}
 factoryCalls,requests,activations:=0,0,0
 link:=&fixtureExchange{};c,e:=newMinimalClient(cred,boot,session,[]byte(strings.Repeat("k",32)),link);if e!=nil{t.Fatal(e)}
 link.fn=func(w []byte)([]byte,error){
  requests++;raw,e:=minimalOpen(c.send,c.aad(),w);if e!=nil{return nil,e};var q minimalRequest;if e=json.Unmarshal(raw,&q);e!=nil{return nil,e}
  v:=minimalReply{ID:q.ID,Status:"ok"}
  switch q.Kind{
  case "ready":v.Fence=&fence
  case "activate":activations++;v.Fence=&transportFence{2,"supabase",boot,q.ID}
  case "state":v.State=&minimalState{Boot:boot,Epoch:2,Revision:8,Room:room,Phase:"started",Pending:[]string{}}
  default:return nil,errors.New("unexpected mutation")
  }
  b,_:=json.Marshal(v);return minimalSeal(c.recv,c.aad(),b)
 }
 a,e:=newAutomaticCoordinator(m,func(context.Context)usbHealth{return health},func(context.Context)(*minimalClient,error){factoryCalls++;return c,nil});if e!=nil{t.Fatal(e)}
 for i:=0;i<5;i++{v,e:=a.step(ctx);if e!=nil||v.Mode!="usb"{t.Fatal(v,e)}}
 if requests!=0||factoryCalls!=0{t.Fatal("idle relay traffic")}
 health=usbHealth{kind:usbUnavailable}
 v,e:=a.step(ctx);if e!=nil||v.Mode!="supabase"||v.Minimal==nil||v.Minimal.State.Room!=room{t.Fatal(v,e)}
 if factoryCalls!=1||activations!=1||requests!=3{t.Fatal("unexpected exchanges",factoryCalls,activations,requests)}
 for i:=0;i<5;i++{if _,e=a.step(ctx);e!=nil{t.Fatal(e)}}
 if requests!=3||factoryCalls!=1{t.Fatal("cloud polling or replay")}
 if _,e=m.Refresh(ctx);e==nil{t.Fatal("legacy path not locked")}
 health=usbHealth{kind:usbUnverified}
 if v,e=a.step(ctx);e==nil||v.Mode!="hold"{t.Fatal(v,e)}
 if _,e=m.Refresh(ctx);e==nil{t.Fatal("trust error allowed controls")}
}
func TestAutomaticCoordinatorUnverifiedNeverFallsBack(t *testing.T){
 cred:=Credential{"192.168.1.2:28864",strings.Repeat("a",64),strings.Repeat("b",48),strings.Repeat("c",64),"class-a","Synthetic"}
 boot:=strings.Repeat("d",48)
 m,e:=newManager(&fencedUSBTransport{client:&Client{credential:cred,transport:&http.Transport{}},fence:transportFence{1,"usb",boot,strings.Repeat("1",48)}},&memoryJournal{});if e!=nil{t.Fatal(e)}
 a,e:=newAutomaticCoordinator(m,func(context.Context)usbHealth{return usbHealth{}},func(context.Context)(*minimalClient,error){t.Fatal("trust failure opened cloud");return nil,errAutoHold});if e!=nil{t.Fatal(e)}
 if v,e:=a.step(context.Background());e==nil||v.Mode!="hold"{t.Fatal(v,e)}
}
