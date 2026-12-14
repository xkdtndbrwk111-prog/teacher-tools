package nativeboard

import("context";"encoding/json";"strings";"testing")

func TestReadinessBoundedAndExact(t *testing.T){
 for _,s:=range []struct{name string;miss int;wrong bool;want int;ok bool}{{"delayed peer",2,false,3,true},{"no peer",3,false,3,false},{"wrong fence",0,true,1,false}}{
 t.Run(s.name,func(t *testing.T){
  cred:=Credential{"192.168.1.2:28864",strings.Repeat("a",64),strings.Repeat("b",48),strings.Repeat("c",64),"class-a","Synthetic"}
  boot,session:=strings.Repeat("d",48),strings.Repeat("e",48)
  link:=&fixtureExchange{};c,e:=newMinimalClient(cred,boot,session,[]byte(strings.Repeat("k",32)),link);if e!=nil{t.Fatal(e)}
  prev:=transportFence{1,"usb",boot,strings.Repeat("f",48)}
  count:=0;seen:=map[string]bool{}
  link.fn=func(w []byte)([]byte,error){
   raw,e:=minimalOpen(c.send,c.aad(),w);if e!=nil{return nil,e}
   var q minimalRequest;if json.Unmarshal(raw,&q)!=nil||q.Kind!="ready"||q.Epoch==nil||*q.Epoch!=1||seen[q.ID]{t.Fatal("unexpected mutation or replay")}
   seen[q.ID]=true;count++;if count<=s.miss{return nil,errRelayNoPeer}
   f:=prev;if s.wrong{f.RequestID=strings.Repeat("1",48)}
   b,_:=json.Marshal(minimalReply{ID:q.ID,Status:"ok",Fence:&f});return minimalSeal(c.recv,c.aad(),b)
  }
  e=c.waitReady(context.Background(),prev)
  if (e==nil)!=s.ok||count!=s.want{t.Fatal(e,count)}
 })
 }
}
