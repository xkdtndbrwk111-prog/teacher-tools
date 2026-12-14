package nativeboard

import("bytes";"context";"encoding/base64";"encoding/json";"errors";"strings";"testing";"time")
type realtimeFixture struct{pushes []map[string]any;messages [][]byte;closed bool;denied,onlyACK bool}
func(f *realtimeFixture)Push(v any)error{
 p:=v.(map[string]any);f.pushes=append(f.pushes,p)
 queue:=func(event,ref string,payload any){b,_:=json.Marshal(map[string]any{"topic":p["topic"],"event":event,"ref":ref,"join_ref":"1","payload":payload});f.messages=append(f.messages,b)}
 if p["event"]=="phx_join"{status:="ok";if f.denied{status="error"};queue("phx_reply","1",map[string]string{"status":status});return nil}
 packet:=p["payload"].(map[string]any)["payload"].(realtimeEnvelope)
 queue("phx_reply","2",map[string]string{"status":"ok"})
 if !f.onlyACK{
  queue("broadcast","",realtimePacket(realtimeReplyEvent,strings.Repeat("f",48),bytes.Repeat([]byte{3},40)))
  queue("broadcast","",realtimePacket(realtimeReplyEvent,packet.ExchangeID,bytes.Repeat([]byte{2},40)))
 }
 return nil
}
func(f *realtimeFixture)Read()([]byte,error){if len(f.messages)==0{return nil,errors.New("no reply")};v:=f.messages[0];f.messages=f.messages[1:];return v,nil}
func(f *realtimeFixture)Close()error{f.closed=true;return nil}
func fakeRealtimeConfig()privateRelayConfig{
 b,_:=json.Marshal(map[string]any{"role":"authenticated","sub":"synthetic-user","exp":time.Now().Add(time.Hour).Unix()})
 return privateRelayConfig{"https://abcdefghijklmnopqrst.supabase.co","sb_publishable_synthetic","e30."+base64.RawURLEncoding.EncodeToString(b)+".synthetic",strings.Repeat("a",48)}
}
func TestPrivateRealtimeOnDemand(t *testing.T){
 c:=fakeRealtimeConfig();x,e:=newPrivateRealtimeExchange(c);if e!=nil{t.Fatal(e)}
 count:=0;f:=&realtimeFixture{}
 x.dial=func(context.Context,privateRelayConfig)(privateRelaySocket,error){count++;return f,nil}
 if count!=0{t.Fatal("eager connection")}
 out,e:=x.Exchange(context.Background(),bytes.Repeat([]byte{1},40))
 if e!=nil||!bytes.Equal(out,bytes.Repeat([]byte{2},40))||count!=1||len(f.pushes)!=2||!f.closed{t.Fatal("exchange",e,count)}
 join:=f.pushes[0]["payload"].(map[string]any);cfg:=join["config"].(map[string]any)
 if cfg["private"]!=true||join["access_token"]!=c.JWT||f.pushes[0]["topic"]!="realtime:hoja-p5-v2-"+c.Session{t.Fatal("wrong private join")}
 if cfg["presence"].(map[string]bool)["enabled"]||len(cfg["postgres_changes"].([]any))!=0||cfg["broadcast"].(map[string]bool)["self"]{t.Fatal("unneeded channel features")}
 if e=x.Close();e!=nil{t.Fatal(e)}
 if _,e=x.Exchange(context.Background(),bytes.Repeat([]byte{1},40));e==nil||count!=1{t.Fatal("closed exchange reopened")}
}
func TestPrivateRealtimeDenials(t *testing.T){
 for _,f:=range []*realtimeFixture{{denied:true},{onlyACK:true}}{
  x,e:=newPrivateRealtimeExchange(fakeRealtimeConfig());if e!=nil{t.Fatal(e)}
  x.dial=func(context.Context,privateRelayConfig)(privateRelaySocket,error){return f,nil}
  if _,e=x.Exchange(context.Background(),bytes.Repeat([]byte{1},40));e==nil||!f.closed{t.Fatal("denial or ACK alone accepted")}
  if f.denied&&len(f.pushes)!=1{t.Fatal("sent before join")}
 }
 c:=fakeRealtimeConfig();c.Endpoint="http://abcdefghijklmnopqrst.supabase.co"
 if _,e:=newPrivateRealtimeExchange(c);e==nil{t.Fatal("insecure endpoint")}
 c=fakeRealtimeConfig();c.Publishable="sb_secret_synthetic"
 if _,e:=newPrivateRealtimeExchange(c);e==nil{t.Fatal("secret key")}
}
