package main

import("encoding/json";"strings";"testing")

func TestSealedRelayReadinessIsReadOnly(t *testing.T){
 m,id,token:=transportFixture(t);boot:=m.boardBoot
 before,e:=m.activateBoardTransport(id,token,boot,"usb",strings.Repeat("1",48),0);if e!=nil{t.Fatal(e)}
 s,e:=newSealedBoardRelay(m,id,token,boot,strings.Repeat("b",48),[]byte(strings.Repeat("k",32)));if e!=nil{t.Fatal(e)}
 round:=func(epoch uint64,request string)sealedRelayReply{
  raw,_:=json.Marshal(sealedRelayRequest{Kind:"ready",ID:request,Epoch:&epoch})
  w,e:=sealRelay(s.inbound,s.aad(),raw);if e!=nil{t.Fatal(e)}
  out,e:=s.handle(w);if e!=nil{t.Fatal(e)}
  plain,e:=openRelay(s.outbound,s.aad(),out);if e!=nil{t.Fatal(e)}
  var reply sealedRelayReply;if json.Unmarshal(plain,&reply)!=nil{t.Fatal("invalid reply")};return reply
 }
 for _,req:=range []string{strings.Repeat("2",48),strings.Repeat("3",48)}{
  v:=round(1,req);if v.ID!=req||v.Status!="ok"||v.Fence==nil||*v.Fence!=before||v.State!=nil||v.Receipt!=nil{t.Fatal(v)}
 }
 if v:=round(2,strings.Repeat("4",48));v.Status!="denied"||v.Fence!=nil{t.Fatal("stale epoch accepted",v)}
 if f,e:=m.boardTransportState(id,token);e!=nil||f!=before{t.Fatal("readiness changed fence",f,e)}
 if len(m.data.Rooms)!=0||len(m.data.BoardReceipts)!=0{t.Fatal("readiness wrote room/receipt")}
 if _,e=m.activateBoardTransport(id,token,boot,"supabase",strings.Repeat("5",48),1);e!=nil{t.Fatal(e)}
 if v:=round(2,strings.Repeat("6",48));v.Status!="denied"||v.Fence!=nil{t.Fatal("unexpected path accepted",v)}
}
