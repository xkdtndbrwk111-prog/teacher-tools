package main

import (
 "encoding/json"
 "fmt"
 "strings"
 "sync/atomic"
 "testing"
)

func TestStandbyPreviousBootCloudFenceDoesNotWakeReceiver(t *testing.T){
 m,id,token:=transportFixture(t)
 boot:=m.boardBoot
 if _,e:=m.activateBoardTransport(id,token,boot,"supabase",strings.Repeat("1",48),0);e!=nil{t.Fatal(e)}
 saved,e:=loadMain(m.path,m.cfg,true);if e!=nil{t.Fatal(e)}
 if saved.boardBoot==boot{t.Fatal("boot did not change")}
 old,e:=saved.boardTransportState(id,token);if e!=nil||old.Path!="supabase"||old.Boot!=boot{t.Fatal("old fence lost",old,e)}
 opened,closed:=new(atomic.Int64),new(atomic.Int64)
 s,e:=newRelayStandby(saved,true,&relayStandbyConfig{Mode:"probe"});if e!=nil{t.Fatal(e)}
 s.factory=func(*Main,relayStandbyConfig)(relayReceiver,error){return countingReceiver{opened,closed,false},nil}
 saved.usbStandby=s;s.start();defer s.close()
 if e=s.report(usbLinkPresent,1);e!=nil{t.Fatal(e)}
 steady(t,"old boot started receiver",func()bool{return opened.Load()==0&&!s.status().CloudFence})
 if e=saved.withBoardTransport(id,token,boot,"supabase",1,func()error{t.Error("old boot mutation");return nil});e==nil{t.Fatal("stale mutation accepted")}
 if _,e=saved.activateBoardTransport(id,token,saved.boardBoot,"usb",strings.Repeat("2",48),1);e!=nil{t.Fatal(e)}
 steady(t,"fresh USB started relay",func()bool{return opened.Load()==0})
}

func TestStandbyRepeatedSealedHandoffPreservesReceipt(t *testing.T){
 m,id,token,s,opened,closed:=standbyFixture(t,nil)
 boot:=m.boardBoot
 if _,e:=m.activateBoardTransport(id,token,boot,"usb",strings.Repeat("1",48),0);e!=nil{t.Fatal(e)}
 if e:=s.report(usbLinkPresent,1);e!=nil{t.Fatal(e)}
 relay,e:=newSealedBoardRelay(m,id,token,boot,strings.Repeat("a",48),[]byte(strings.Repeat("k",32)));if e!=nil{t.Fatal(e)}
 request:=func(q sealedRelayRequest)[]byte{t.Helper();raw,_:=json.Marshal(q);wire,e:=sealRelay(relay.inbound,relay.aad(),raw);if e!=nil{t.Fatal(e)};return wire}
 round:=func(w []byte)sealedRelayReply{t.Helper();out,e:=relay.handle(w);if e!=nil{t.Fatal(e)};raw,e:=openRelay(relay.outbound,relay.aad(),out);if e!=nil{t.Fatal(e)};var v sealedRelayReply;if json.Unmarshal(raw,&v)!=nil{t.Fatal("bad response")};return v}
 epoch:=uint64(1);seq:=uint64(1);cmd:=strings.Repeat("c",48)
 for i:=1;i<=5;i++{
  seq++;if e=s.report(usbLinkLost,seq);e!=nil{t.Fatal(e)}
  eventually(t,"relay starts",func()bool{return opened.Load()==int64(i)&&s.status().Receiving})
  aid:=fmt.Sprintf("%048x",i+100)
  act:=request(sealedRelayRequest{Kind:"activate",ID:aid,Epoch:&epoch})
  v:=round(act);if v.Status!="ok"||v.Fence==nil||v.Fence.Epoch!=epoch+1{t.Fatal(v)}
  if v=round(act);v.Status!="ok"||v.Fence==nil||v.Fence.Epoch!=epoch+1{t.Fatal("activation replay mismatch",v)}
  oldUSB:=epoch;epoch++
  if e=m.withBoardTransport(id,token,boot,"usb",oldUSB,func()error{t.Error("stale USB command");return nil});e==nil{t.Fatal("stale USB accepted")}
  v=round(request(sealedRelayRequest{Kind:"state",ID:fmt.Sprintf("%048x",i+200),Epoch:&epoch}))
  if v.Status!="ok"||v.State==nil||v.State.Phase!="idle"{t.Fatal(v)}
  delayed:=request(sealedRelayRequest{Kind:"receipt",ID:fmt.Sprintf("%048x",i+300),Epoch:&epoch,Command:cmd})
  if v=round(delayed);v.Status!="ok"||v.Receipt["state"]!="missing"{t.Fatal("missing receipt not preserved",v)}
  seq++;if e=s.report(usbLinkPresent,seq);e!=nil{t.Fatal(e)}
  steady(t,"premature relay stop",func()bool{return s.status().Receiving&&closed.Load()==int64(i-1)})
  if _,e=m.activateBoardTransport(id,token,boot,"usb",fmt.Sprintf("%048x",i+400),epoch);e!=nil{t.Fatal(e)}
  epoch++
  eventually(t,"relay closes after USB fence",func()bool{return closed.Load()==int64(i)&&!s.status().Receiving})
  if v=round(delayed);v.Status!="denied"||v.Receipt!=nil{t.Fatal("old receipt path accepted",v)}
  if v=round(act);v.Status!="denied"{t.Fatal("old activation accepted",v)}
  steady(t,"stable USB reopened relay",func()bool{return opened.Load()==int64(i)})
 }
 if len(m.data.Rooms)!=0||len(m.data.BoardReceipts)!=0{t.Fatal("unexpected command or receipt")}
 if v:=s.status();v.Starts!=5||v.Stops!=5||v.CloudFence{t.Fatal(v)}
}
