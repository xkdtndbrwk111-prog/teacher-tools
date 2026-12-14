package main
import("context";"encoding/base64";"encoding/json";"strings";"testing";"time";"sync";"bytes")
type receiverFixture struct{in chan []byte;out chan map[string]any;done chan struct{};once sync.Once}
func(f *receiverFixture)Push(v any)error{f.out<-v.(map[string]any);return nil}
func(f *receiverFixture)Read()([]byte,error){select{case v:=<-f.in:return v,nil;case <-f.done:return nil,errPrivateRelay}}
func(f *receiverFixture)Close()error{f.once.Do(func(){close(f.done)});return nil}
func TestPrivateReceiverStandbyWire(t *testing.T){
 m,id,token:=transportFixture(t);boot:=m.boardBoot
 if _,e:=m.activateBoardTransport(id,token,boot,"usb",strings.Repeat("1",48),0);e!=nil{t.Fatal(e)}
 session:=strings.Repeat("b",48);sealed,e:=newSealedBoardRelay(m,id,token,boot,session,[]byte(strings.Repeat("k",32)));if e!=nil{t.Fatal(e)}
 claims,_:=json.Marshal(map[string]any{"role":"authenticated","sub":"synthetic","exp":time.Now().Add(time.Hour).Unix()})
 cfg:=privateRelayConfig{"https://abcdefghijklmnopqrst.supabase.co","sb_publishable_synthetic","e30."+base64.RawURLEncoding.EncodeToString(claims)+".synthetic",session}
 f:=&receiverFixture{in:make(chan []byte,16),out:make(chan map[string]any,16),done:make(chan struct{})}
 rec:=&privateReceiver{cfg:cfg,handle:sealed.handle,dial:func(context.Context,privateRelayConfig)(privateRelaySocket,error){return f,nil}}
 ctx,cancel:=context.WithCancel(context.Background());defer cancel();finished:=make(chan error,1);go func(){finished<-rec.Run(ctx)}()
 next:=func()map[string]any{select{case v:=<-f.out:return v;case <-time.After(3*time.Second):t.Fatal("no outgoing frame");return nil}}
 topic:="realtime:hoja-p5-v2-"+session
 join:=next();if join["event"]!="phx_join"||join["topic"]!=topic||join["payload"].(map[string]any)["config"].(map[string]any)["private"]!=true{t.Fatal("bad join")}
 push:=func(ev,ref string,p any){b,_:=json.Marshal(map[string]any{"topic":topic,"event":ev,"ref":ref,"join_ref":"1","payload":p});f.in<-b}
 push("phx_reply","1",map[string]string{"status":"ok"})
 exchange:=strings.Repeat("e",48);epoch:=uint64(1)
 raw,_:=json.Marshal(sealedRelayRequest{Kind:"activate",ID:strings.Repeat("2",48),Epoch:&epoch})
 wire,e:=sealRelay(sealed.inbound,sealed.aad(),raw);if e!=nil{t.Fatal(e)}
 push("broadcast","",realtimePacket(realtimeReplyEvent,exchange,wire)) // wrong direction
 corrupt:=append([]byte(nil),wire...);corrupt[len(corrupt)-1]^=1
 push("broadcast","",realtimePacket(realtimeRequestEvent,exchange,corrupt))
 push("broadcast","",realtimePacket(realtimeRequestEvent,exchange,wire))
 v:=next();p:=v["payload"].(map[string]any);envelope:=p["payload"].(realtimeEnvelope)
 if p["event"]!=realtimeReplyEvent||envelope.ExchangeID!=exchange{t.Fatal("response scope")}
 b,e:=base64.StdEncoding.DecodeString(envelope.Packet);if e!=nil{t.Fatal(e)}
 plain,e:=openRelay(sealed.outbound,sealed.aad(),b);if e!=nil{t.Fatal(e)}
 var reply sealedRelayReply;if json.Unmarshal(plain,&reply)!=nil||reply.Fence==nil||reply.Fence.Epoch!=2||reply.Status!="ok"{t.Fatal("invalid reply")}
 if bytes.Contains(plain,[]byte(token)){t.Fatal("credential exposed")}
 push("phx_reply",v["ref"].(string),map[string]string{"status":"ok"})
 cancel();select{case <-finished:case <-time.After(3*time.Second):t.Fatal("receiver did not stop")}
 select{case <-f.done:default:t.Fatal("socket not closed")}
}
