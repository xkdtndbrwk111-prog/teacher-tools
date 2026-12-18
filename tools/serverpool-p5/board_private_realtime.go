package main

import(
 "bytes"
 "context"
 "crypto/rand"
 "crypto/sha1"
 "crypto/tls"
 "encoding/base64"
 "encoding/binary"
 "encoding/hex"
 "encoding/json"
 "errors"
 "io"
 "net/http"
 "net"
 "net/url"
 "os"
 "path/filepath"
 "strconv"
 "strings"
 "sync"
 "time"
 "unicode/utf8"
)

// Isolated candidate only: private Realtime receiver for Claude's cold
// standby controller. No default endpoint, embedded credentials or public
// channel. Application data goes exclusively through the sealed P5 adapter.
const realtimeRequestEvent="hoja-p5-request"
const realtimeReplyEvent="hoja-p5-reply"
const realtimeMaxFrame=8192
var errPrivateRelay=errors.New("private relay unavailable or unverified")
var errRelayDNS=errors.New("relay dns")
var errRelayConnect=errors.New("relay connect or tls")
var errRelayUpgrade=errors.New("relay websocket upgrade")
var errRelayJoin=errors.New("relay private join")
func relayFailureStage(e error) string {
 switch {
 case errors.Is(e,errRelayDNS):return "dns"
 case errors.Is(e,errRelayConnect):return "connect_or_tls"
 case errors.Is(e,errRelayUpgrade):return "upgrade"
 case errors.Is(e,errRelayJoin):return "join"
 default:return "session_or_stream"
 }
}
func classifyRelayDial(e error) error {
 var dns *net.DNSError
 if errors.As(e,&dns){return errRelayDNS}
 return errRelayConnect
}
type privateRelayConfig struct{
 Endpoint,Publishable,JWT,Session string
}
func(c privateRelayConfig)valid(now time.Time)bool{
 u,e:=url.Parse(c.Endpoint)
 if e!=nil||u.Scheme!="https"||u.User!=nil||u.Port()!=""||u.Path!=""||u.RawQuery!=""||u.Fragment!=""||u.ForceQuery||u.Host!=u.Hostname()||!strings.HasSuffix(u.Hostname(),".supabase.co"){return false}
 project:=strings.TrimSuffix(u.Hostname(),".supabase.co")
 if len(project)!=20||strings.Trim(project,"abcdefghijklmnopqrstuvwxyz0123456789")!=""||!strings.HasPrefix(c.Publishable,"sb_publishable_")||len(c.Publishable)>256||!hex48(c.Session){return false}
 parts:=strings.Split(c.JWT,".")
 if len(parts)!=3||len(c.JWT)>8192||parts[0]==""||parts[1]==""||parts[2]==""{return false}
 b,e:=base64.RawURLEncoding.DecodeString(parts[1]);if e!=nil{return false}
 var claims struct{Role string `json:"role"`;Exp int64 `json:"exp"`;Sub string `json:"sub"`}
 // These unverified claims are only a local rejection filter. Realtime
 // verifies signatures and authorization; never infer membership locally.
 return json.Unmarshal(b,&claims)==nil&&claims.Role=="authenticated"&&claims.Sub!=""&&claims.Exp>now.Add(20*time.Second).Unix()
}
type privateRelaySocket interface{
 Push(any)error
 Read()([]byte,error)
 Close()error
}
type privateRelayDial func(context.Context,privateRelayConfig)(privateRelaySocket,error)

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

type privateWS struct{io.ReadWriteCloser;once sync.Once;writeMu sync.Mutex}
func(w *privateWS)Close()error{var e error;w.once.Do(func(){e=w.ReadWriteCloser.Close()});return e}
func dialPrivateRealtime(ctx context.Context,c privateRelayConfig)(privateRelaySocket,error){
 if !c.valid(time.Now()){return nil,errPrivateRelay}
 u,_:=url.Parse(c.Endpoint);u.Path="/realtime/v1/websocket";u.RawQuery=url.Values{"apikey":{c.Publishable},"vsn":{"1.0.0"}}.Encode()
 nonce:=make([]byte,16);if _,e:=rand.Read(nonce);e!=nil{return nil,errPrivateRelay}
 key:=base64.StdEncoding.EncodeToString(nonce)
 req,e:=http.NewRequestWithContext(ctx,http.MethodGet,u.String(),nil);if e!=nil{return nil,errPrivateRelay}
 req.Header.Set("Connection","Upgrade");req.Header.Set("Upgrade","websocket");req.Header.Set("Sec-WebSocket-Version","13");req.Header.Set("Sec-WebSocket-Key",key)
 t:=&http.Transport{DialContext:(&net.Dialer{Timeout:8*time.Second}).DialContext,Proxy:nil,ForceAttemptHTTP2:false,TLSClientConfig:&tls.Config{MinVersion:tls.VersionTLS12},TLSHandshakeTimeout:5*time.Second,ResponseHeaderTimeout:5*time.Second,DisableKeepAlives:true}
 defer t.CloseIdleConnections()
 client:=&http.Client{Transport:t,CheckRedirect:func(*http.Request,[]*http.Request)error{return errPrivateRelay}}
 resp,e:=client.Do(req);if e!=nil{return nil,classifyRelayDial(e)}
 sum:=sha1.Sum([]byte(key+"258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
 rw,ok:=resp.Body.(io.ReadWriteCloser)
 if resp.StatusCode!=101||!ok||!strings.EqualFold(resp.Header.Get("Upgrade"),"websocket")||!headerToken(resp.Header.Get("Connection"),"upgrade")||resp.Header.Get("Sec-WebSocket-Accept")!=base64.StdEncoding.EncodeToString(sum[:])||resp.Header.Get("Sec-WebSocket-Extensions")!=""||resp.Header.Get("Sec-WebSocket-Protocol")!=""{resp.Body.Close();return nil,errRelayUpgrade}
 return &privateWS{ReadWriteCloser:rw},nil
}
func headerToken(s,token string)bool{for _,v:=range strings.Split(s,","){if strings.EqualFold(strings.TrimSpace(v),token){return true}};return false}
func(w *privateWS)Push(v any)error{b,e:=json.Marshal(v);if e!=nil{return errPrivateRelay};return w.send(1,b)}
func(w *privateWS)send(op byte,b []byte)error{
 w.writeMu.Lock();defer w.writeMu.Unlock()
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

type privateReceiverCredentials struct{
 Endpoint string `json:"endpoint"`
 Publishable string `json:"publishable"`
 JWT string `json:"jwt"`
 Session string `json:"session"`
 Board string `json:"board"`
 Token string `json:"token"`
 Boot string `json:"boot"`
 Key string `json:"key"`
}
func readPrivateReceiver(m *Main,file string)(*privateReceiver,error){
 if !filepath.IsAbs(file){return nil,errPrivateRelay}
 info,e:=os.Lstat(file);if e!=nil||!info.Mode().IsRegular()||info.Mode().Perm()&0077!=0||info.Size()>16384{return nil,errPrivateRelay}
 raw,e:=os.ReadFile(file);if e!=nil||len(raw)>16384||uniqueControlJSON(raw)!=nil{return nil,errPrivateRelay};defer clear(raw)
 var c privateReceiverCredentials
 d:=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields()
 if d.Decode(&c)!=nil||d.Decode(new(any))!=io.EOF{return nil,errPrivateRelay}
 cfg:=privateRelayConfig{c.Endpoint,c.Publishable,c.JWT,c.Session}
 // Automatic credentials (relay-auth.json next to the session file): a fresh
 // access token for exactly this session, refreshed while the receiver runs.
 var src relayTokenProvider
 if g,ok:=loadP5RelayGrant(file);ok&&g.Session==c.Session&&g.Endpoint==c.Endpoint&&g.Publishable==c.Publishable{
  ts:=newP5TokenSource(file,g);src=ts
  ctx,cancel:=context.WithTimeout(context.Background(),20*time.Second)
  if fresh,e:=ts.Config(ctx);e==nil{cfg=fresh}
  cancel()
 }
 if !cfg.valid(time.Now())||c.Boot!=m.boardBoot||!hex64(c.Key){return nil,errPrivateRelay}
 key,e:=hex.DecodeString(c.Key);if e!=nil{return nil,errPrivateRelay};defer clear(key)
 sealed,e:=newSealedBoardRelay(m,c.Board,c.Token,c.Boot,c.Session,key);if e!=nil{return nil,errPrivateRelay}
 return &privateReceiver{cfg:cfg,src:src,handle:sealed.handle,dial:dialPrivateRealtime},nil
}
func init(){
 relayReceiverFactories["private-realtime-v2"]=func(m *Main,c relayStandbyConfig)(relayReceiver,error){return readPrivateReceiver(m,c.CredentialsFile)}
}
var relayTokenCheckEvery=time.Minute
type relayTokenProvider interface{Config(context.Context)(privateRelayConfig,error)}
type privateReceiver struct{
 cfg privateRelayConfig
 src relayTokenProvider // nil: fixed token from the session file
 handle func([]byte)([]byte,error)
 dial privateRelayDial
}
func(r *privateReceiver)Run(ctx context.Context)error{
 if ctx.Err()!=nil||r.dial==nil||r.handle==nil||!r.cfg.valid(time.Now()){return errPrivateRelay}
 ws,e:=r.dial(ctx,r.cfg);if e!=nil{return e};defer ws.Close()
 stop:=context.AfterFunc(ctx,func(){_ = ws.Close()});defer stop()
 return r.runSocket(ctx,ws)
}
func(r *privateReceiver)runSocket(ctx context.Context,ws privateRelaySocket)error{
 topic:="realtime:hoja-p5-v2-"+r.cfg.Session
 push:=func(t,event,ref,join string,p any)error{return ws.Push(map[string]any{"topic":t,"event":event,"ref":ref,"join_ref":join,"payload":p})}
 join:=map[string]any{"config":map[string]any{"broadcast":map[string]bool{"ack":true,"self":false},"presence":map[string]bool{"enabled":false},"postgres_changes":[]any{},"private":true},"access_token":r.cfg.JWT}
 if push(topic,"phx_join","1","1",join)!=nil{return errRelayJoin}
 done:=make(chan struct{});defer close(done)
 msgs:=make(chan realtimeMessage,8);fail:=make(chan struct{},1)
 go func(){
  for{
   raw,e:=ws.Read();var m realtimeMessage
   if e!=nil||len(raw)>realtimeMaxFrame||!utf8.Valid(raw)||json.Unmarshal(raw,&m)!=nil{select{case fail<-struct{}{}:default:};return}
   select{case msgs<-m:case <-done:return;case <-ctx.Done():return}
  }
 }()
 joinTimer:=time.NewTimer(8*time.Second);defer joinTimer.Stop()
 heart:=time.NewTicker(20*time.Second);defer heart.Stop()
 check:=time.NewTicker(time.Second);defer check.Stop()
 var renewC <-chan time.Time
 if r.src!=nil{rt:=time.NewTicker(relayTokenCheckEvery);defer rt.Stop();renewC=rt.C}
 joined:=false;seq:=uint64(1);pending:=map[string]time.Time{}
 // Limit even authenticated traffic. No periodic application broadcasts,
 // only protocol heartbeats while the standby controller needs the receiver.
 window:=time.Now();count:=0
 for{
  select{
  case <-ctx.Done():return nil
  case <-fail:return errPrivateRelay
  case <-joinTimer.C:if !joined{return errRelayJoin}
  case <-check.C:
   if !r.cfg.valid(time.Now()){return errPrivateRelay}
   for _,at:=range pending{if time.Since(at)>25*time.Second{return errPrivateRelay}}
  case <-renewC:
   // Phoenix access_token push keeps a long-running private channel
   // authorized past the short access-token lifetime.
   if !joined{continue}
   c,e:=r.src.Config(ctx)
   if e!=nil||c.Session!=r.cfg.Session||c.Endpoint!=r.cfg.Endpoint||c.JWT==r.cfg.JWT{continue}
   seq++;ref:=strconv.FormatUint(seq,10)
   if push(topic,"access_token",ref,"1",map[string]any{"access_token":c.JWT})!=nil{return errPrivateRelay}
   r.cfg=c
  case <-heart.C:
   if !joined{continue}
   seq++;ref:=strconv.FormatUint(seq,10)
   if len(pending)>=16||push("phoenix","heartbeat",ref,"",map[string]any{})!=nil{return errPrivateRelay};pending[ref]=time.Now()
  case m:=<-msgs:
   if ctx.Err()!=nil{return nil}
   if m.Topic==topic&&(m.Event=="phx_error"||m.Event=="phx_close"){return errPrivateRelay}
   if m.Topic==topic&&m.Event=="system"{var v struct{Status string `json:"status"`};if json.Unmarshal(m.Payload,&v)!=nil||v.Status=="error"{return errPrivateRelay}}
   if m.Event=="phx_reply"{
    var p struct{Status string `json:"status"`}
    if m.Topic==topic&&m.Ref=="1"&&!joined{
     if json.Unmarshal(m.Payload,&p)!=nil||p.Status!="ok"||m.JoinRef!=""&&m.JoinRef!="1"{return errRelayJoin};joined=true;joinTimer.Stop();continue
    }
    if _,ok:=pending[m.Ref];ok&&(m.Topic==topic||m.Topic=="phoenix"){
     if json.Unmarshal(m.Payload,&p)!=nil||p.Status!="ok"{return errPrivateRelay};delete(pending,m.Ref)
    };continue
   }
   if !joined||m.Topic!=topic||m.Event!="broadcast"{continue}
   var p struct{Type string `json:"type"`;Event string `json:"event"`;Payload realtimeEnvelope `json:"payload"`;Meta struct{Replayed bool `json:"replayed"`} `json:"meta"`}
   if json.Unmarshal(m.Payload,&p)!=nil||p.Type!="broadcast"||p.Event!=realtimeRequestEvent||!hex48(p.Payload.ExchangeID)||p.Meta.Replayed{continue}
   if time.Since(window)>=time.Second{window=time.Now();count=0};count++;if count>8{continue}
   wire,e:=base64.StdEncoding.Strict().DecodeString(p.Payload.Packet);if e!=nil||len(wire)<=28||len(wire)>relayPlainLimit+28{continue}
   if !r.cfg.valid(time.Now()){return errPrivateRelay}
   reply,e:=r.handle(wire);if e!=nil{continue}
   if ctx.Err()!=nil{return nil}
   seq++;ref:=strconv.FormatUint(seq,10)
   if len(pending)>=16||push(topic,"broadcast",ref,"1",realtimePacket(realtimeReplyEvent,p.Payload.ExchangeID,reply))!=nil{return errPrivateRelay};pending[ref]=time.Now()
  }
 }
}
