package nativeboard

import(
 "context"
 "crypto/rand"
 "crypto/sha1"
 "crypto/tls"
 "encoding/base64"
 "encoding/binary"
 "encoding/json"
 "errors"
 "io"
 "net/http"
 "net/url"
 "strings"
 "sync"
 "time"
 "unicode/utf8"
)

// Candidate: one bounded, explicitly requested private Realtime exchange.
// No connection at construction, polling, auto retry or background heartbeat.
// The approved provisioner supplies a short-lived user JWT and exact project.
// Private RLS membership, provisioning and Android peer are separate gates.
const realtimeRequestEvent="hoja-p5-request"
const realtimeReplyEvent="hoja-p5-reply"
const realtimeMaxFrame=8192
var errPrivateRelay=errors.New("private relay unavailable or unverified")
type privateRelayConfig struct{
 Endpoint,Publishable,JWT,Session string
}
func(c privateRelayConfig)valid(now time.Time)bool{exp,ok:=c.shape();return ok&&exp>now.Add(20*time.Second).Unix()}
// Structure only (F4): endpoint, publishable key, session and an
// authenticated JWT shape. Expiry is judged only when the relay is used, so an
// expired backup credential never blocks the USB path.
func(c privateRelayConfig)validShape()bool{_,ok:=c.shape();return ok}
// Project, publishable key and session only (no JWT): the stored shape of an
// automatically issued profile, whose tokens come from relayTokenSource.
func(c privateRelayConfig)siteOK()bool{
 u,e:=url.Parse(c.Endpoint)
 if e!=nil||u.Scheme!="https"||u.User!=nil||u.Port()!=""||u.Path!=""||u.RawQuery!=""||u.Fragment!=""||u.ForceQuery||u.Host!=u.Hostname()||!strings.HasSuffix(u.Hostname(),".supabase.co"){return false}
 project:=strings.TrimSuffix(u.Hostname(),".supabase.co")
 return len(project)==20&&strings.Trim(project,"abcdefghijklmnopqrstuvwxyz0123456789")==""&&strings.HasPrefix(c.Publishable,"sb_publishable_")&&len(c.Publishable)<=256&&hexN(c.Session,48)
}
func(c privateRelayConfig)shape()(int64,bool){
 if !c.siteOK(){return 0,false}
 parts:=strings.Split(c.JWT,".")
 if len(parts)!=3||len(c.JWT)>8192||parts[0]==""||parts[1]==""||parts[2]==""{return 0,false}
 b,e:=base64.RawURLEncoding.DecodeString(parts[1]);if e!=nil{return 0,false}
 var claims struct{Role string `json:"role"`;Exp int64 `json:"exp"`;Sub string `json:"sub"`}
 // These unverified claims are only a local rejection filter. Realtime
 // verifies signatures and authorization; never infer membership locally.
 if json.Unmarshal(b,&claims)!=nil||claims.Role!="authenticated"||claims.Sub==""||claims.Exp<=0{return 0,false}
 return claims.Exp,true
}
type privateRelaySocket interface{
 Push(any)error
 Read()([]byte,error)
 Close()error
}
type privateRelayDial func(context.Context,privateRelayConfig)(privateRelaySocket,error)
type privateRealtimeExchange struct{
 mu sync.Mutex
 cfg privateRelayConfig
 // Optional automatic credentials (relay_auto_issue.go): a fresh access
 // token for exactly cfg's endpoint, key and session at each exchange.
 src relayConfigSource
 dial privateRelayDial
 closed bool
}
func newPrivateRealtimeExchange(c privateRelayConfig)(*privateRealtimeExchange,error){
 if !c.valid(time.Now()){return nil,errPrivateRelay}
 return &privateRealtimeExchange{cfg:c,dial:dialPrivateRealtime},nil
}
func newPrivateRealtimeExchangeFrom(c privateRelayConfig,src relayConfigSource)(*privateRealtimeExchange,error){
 if src==nil{return newPrivateRealtimeExchange(c)}
 if !c.siteOK()||c.JWT!=""&&!c.validShape(){return nil,errPrivateRelay}
 return &privateRealtimeExchange{cfg:c,src:src,dial:dialPrivateRealtime},nil
}
// The config for one exchange: the stored one, or a fresh token from the
// source bound to the same endpoint, publishable key and session.
func(x *privateRealtimeExchange)current(ctx context.Context)(privateRelayConfig,bool){
 if x.src==nil{return x.cfg,x.cfg.valid(time.Now())}
 c,e:=x.src.Config(ctx)
 if e!=nil||c.Endpoint!=x.cfg.Endpoint||c.Publishable!=x.cfg.Publishable||c.Session!=x.cfg.Session||!c.valid(time.Now()){return privateRelayConfig{},false}
 return c,true
}
func(x *privateRealtimeExchange)Close()error{
 x.mu.Lock();defer x.mu.Unlock();x.closed=true;x.cfg=privateRelayConfig{};x.src=nil;return nil
}
type realtimeMessage struct{
 Topic string `json:"topic"`
 Event string `json:"event"`
 Payload json.RawMessage `json:"payload"`
 Ref string `json:"ref"`
 JoinRef string `json:"join_ref"`
}
type realtimeEnvelope struct{
 ExchangeID string `json:"exchangeId"`
 Packet string `json:"packet"`
}
func realtimePacket(event,id string,wire []byte)map[string]any{
 return map[string]any{"type":"broadcast","event":event,"payload":realtimeEnvelope{id,base64.StdEncoding.EncodeToString(wire)}}
}
func(x *privateRealtimeExchange)Exchange(parent context.Context,wire []byte)([]byte,error){
 x.mu.Lock();defer x.mu.Unlock()
 if x.closed||x.dial==nil||len(wire)<=28||len(wire)>minimalPlainLimit+28{return nil,errPrivateRelay}
 ctx,cancel:=context.WithTimeout(parent,15*time.Second);defer cancel()
 if ctx.Err()!=nil{return nil,errPrivateRelay}
 cfg,ok:=x.current(ctx);if !ok{return nil,errPrivateRelay}
 ws,e:=x.dial(ctx,cfg);if e!=nil{return nil,errPrivateRelay};defer ws.Close()
 stop:=context.AfterFunc(ctx,func(){_ = ws.Close()});defer stop()
 topic:="realtime:hoja-p5-v2-"+cfg.Session
 join:=map[string]any{"config":map[string]any{"broadcast":map[string]bool{"ack":true,"self":false},"presence":map[string]bool{"enabled":false},"postgres_changes":[]any{},"private":true},"access_token":cfg.JWT}
 push:=func(event,ref string,p any)error{return ws.Push(map[string]any{"topic":topic,"event":event,"ref":ref,"join_ref":"1","payload":p})}
 if push("phx_join","1",join)!=nil{return nil,errPrivateRelay}
 read:=func()(realtimeMessage,error){
  var m realtimeMessage
  if ctx.Err()!=nil{return m,errPrivateRelay}
  b,e:=ws.Read();if e!=nil||len(b)>realtimeMaxFrame||!utf8.Valid(b)||json.Unmarshal(b,&m)!=nil{return m,errPrivateRelay}
  if m.Topic==topic&&(m.Event=="phx_error"||m.Event=="phx_close"){return m,errPrivateRelay}
  if m.Topic==topic&&m.Event=="system"{var v struct{Status string `json:"status"`};if json.Unmarshal(m.Payload,&v)!=nil||v.Status=="error"{return m,errPrivateRelay}}
  return m,nil
 }
 ack:=func(m realtimeMessage,ref string)(bool,error){
  if m.Topic!=topic||m.Event!="phx_reply"||m.Ref!=ref{return false,nil}
  var p struct{Status string `json:"status"`}
  if json.Unmarshal(m.Payload,&p)!=nil||p.Status!="ok"||m.JoinRef!=""&&m.JoinRef!="1"{return false,errPrivateRelay};return true,nil
 }
 joined:=false
 for i:=0;i<32&&!joined;i++{m,e:=read();if e!=nil{return nil,e};joined,e=ack(m,"1");if e!=nil{return nil,e}}
 if !joined{return nil,errPrivateRelay}
 id,e:=ID();if e!=nil{return nil,errPrivateRelay}
 if push("broadcast","2",realtimePacket(realtimeRequestEvent,id,wire))!=nil{return nil,errPrivateRelay}
 delivered:=false;var result []byte
 for i:=0;i<64;i++{
  m,e:=read();if e!=nil{if delivered&&result==nil&&ctx.Err()==context.DeadlineExceeded&&parent.Err()!=context.Canceled{return nil,errRelayNoPeer};return nil,e}
  ok,e:=ack(m,"2");if e!=nil{return nil,e};delivered=delivered||ok
  if m.Topic==topic&&m.Event=="broadcast"{
   var p struct{Type string `json:"type"`;Event string `json:"event"`;Payload realtimeEnvelope `json:"payload"`;Meta struct{Replayed bool `json:"replayed"`} `json:"meta"`}
   if json.Unmarshal(m.Payload,&p)==nil&&p.Type=="broadcast"&&p.Event==realtimeReplyEvent&&p.Payload.ExchangeID==id&&!p.Meta.Replayed{
    raw,e:=base64.StdEncoding.Strict().DecodeString(p.Payload.Packet);if e!=nil||len(raw)<=28||len(raw)>minimalPlainLimit+28{return nil,errPrivateRelay}
    if result!=nil{return nil,errPrivateRelay};result=raw
   }
  }
  // Delivery ACK is not application proof: minimalClient must subsequently
  // authenticate the ciphertext and match the encrypted request ID.
  if delivered&&result!=nil{return result,nil}
 }
 return nil,errPrivateRelay
}

type privateWS struct{io.ReadWriteCloser;once sync.Once}
func(w *privateWS)Close()error{var e error;w.once.Do(func(){e=w.ReadWriteCloser.Close()});return e}
func dialPrivateRealtime(ctx context.Context,c privateRelayConfig)(privateRelaySocket,error){
 if !c.valid(time.Now()){return nil,errPrivateRelay}
 u,_:=url.Parse(c.Endpoint);u.Path="/realtime/v1/websocket";u.RawQuery=url.Values{"apikey":{c.Publishable},"vsn":{"1.0.0"}}.Encode()
 nonce:=make([]byte,16);if _,e:=rand.Read(nonce);e!=nil{return nil,errPrivateRelay}
 key:=base64.StdEncoding.EncodeToString(nonce)
 req,e:=http.NewRequestWithContext(ctx,http.MethodGet,u.String(),nil);if e!=nil{return nil,errPrivateRelay}
 req.Header.Set("Connection","Upgrade");req.Header.Set("Upgrade","websocket");req.Header.Set("Sec-WebSocket-Version","13");req.Header.Set("Sec-WebSocket-Key",key)
 t:=&http.Transport{Proxy:nil,ForceAttemptHTTP2:false,TLSClientConfig:&tls.Config{MinVersion:tls.VersionTLS12},TLSHandshakeTimeout:5*time.Second,ResponseHeaderTimeout:5*time.Second,DisableKeepAlives:true}
 defer t.CloseIdleConnections()
 client:=&http.Client{Transport:t,CheckRedirect:func(*http.Request,[]*http.Request)error{return errPrivateRelay}}
 resp,e:=client.Do(req);if e!=nil{return nil,errPrivateRelay}
 sum:=sha1.Sum([]byte(key+"258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
 rw,ok:=resp.Body.(io.ReadWriteCloser)
 if resp.StatusCode!=101||!ok||!strings.EqualFold(resp.Header.Get("Upgrade"),"websocket")||!headerToken(resp.Header.Get("Connection"),"upgrade")||resp.Header.Get("Sec-WebSocket-Accept")!=base64.StdEncoding.EncodeToString(sum[:])||resp.Header.Get("Sec-WebSocket-Extensions")!=""||resp.Header.Get("Sec-WebSocket-Protocol")!=""{resp.Body.Close();return nil,errPrivateRelay}
 return &privateWS{ReadWriteCloser:rw},nil
}
func headerToken(s,token string)bool{for _,v:=range strings.Split(s,","){if strings.EqualFold(strings.TrimSpace(v),token){return true}};return false}
func(w *privateWS)Push(v any)error{b,e:=json.Marshal(v);if e!=nil{return errPrivateRelay};return w.send(1,b)}
func(w *privateWS)send(op byte,b []byte)error{
 if len(b)>realtimeMaxFrame||op>=8&&len(b)>125{return errPrivateRelay}
 frame:=[]byte{0x80|op}
 if len(b)<126{frame=append(frame,0x80|byte(len(b)))}else{frame=append(frame,0xfe,byte(len(b)>>8),byte(len(b)))}
 mask:=make([]byte,4);if _,e:=rand.Read(mask);e!=nil{return errPrivateRelay}
 frame=append(frame,mask...);for i,v:=range b{frame=append(frame,v^mask[i%4])}
 for len(frame)>0{n,e:=w.Write(frame);if e!=nil||n<=0{return errPrivateRelay};frame=frame[n:]};return nil
}
func(w *privateWS)Read()([]byte,error){
 var out []byte;active:=false
 for frames:=0;frames<64;frames++{
  var h [2]byte;if _,e:=io.ReadFull(w.ReadWriteCloser,h[:]);e!=nil{return nil,errPrivateRelay}
  fin,op,n:=h[0]&128!=0,h[0]&15,int(h[1]&127)
  if h[0]&0x70!=0||h[1]&128!=0||n==127{return nil,errPrivateRelay}
  if n==126{var b [2]byte;if _,e:=io.ReadFull(w.ReadWriteCloser,b[:]);e!=nil{return nil,errPrivateRelay};n=int(binary.BigEndian.Uint16(b[:]));if n<126{return nil,errPrivateRelay}}
  if n>realtimeMaxFrame||len(out)+n>realtimeMaxFrame||op>=8&&(!fin||n>125){return nil,errPrivateRelay}
  b:=make([]byte,n);if _,e:=io.ReadFull(w.ReadWriteCloser,b);e!=nil{return nil,errPrivateRelay}
  switch op{
  case 8:return nil,errPrivateRelay
  case 9:if w.send(10,b)!=nil{return nil,errPrivateRelay};continue
  case 10:continue
  case 1:if active{return nil,errPrivateRelay};active=true
  case 0:if !active{return nil,errPrivateRelay}
  default:return nil,errPrivateRelay
  }
  out=append(out,b...);if fin{if !utf8.Valid(out){return nil,errPrivateRelay};return out,nil}
 }
 return nil,errPrivateRelay
}
var _ minimalExchange=(*privateRealtimeExchange)(nil)
