package nativeboard

import(
 "context"
 "crypto/rand"
 "encoding/base64"
 "encoding/json"
 "os"
 "runtime"
 "strings"
 "testing"
 "time"
)

// Explicit local-only hosted rehearsal. Never runs on CI, no P5 mutation,
// no live classroom credentials or real student data. The file must be
// supplied by the operator after approving a dedicated project/topic.
type hostedProbeInput struct{
 Endpoint string `json:"endpoint"`
 Publishable string `json:"publishable"`
 Session string `json:"session"`
 BoardJWT string `json:"boardJwt"`
 P5JWT string `json:"p5Jwt"`
 OutsiderJWT string `json:"outsiderJwt"`
 WrongSessionJWT string `json:"wrongSessionJwt"`

}
type probeClaims struct{Role string `json:"role"`;Sub string `json:"sub"`;Session string `json:"session_id"`;Exp int64 `json:"exp"`}
func readProbeClaims(jwt string)(probeClaims,error){
 var c probeClaims
 a:=strings.Split(jwt,".");if len(a)!=3||len(jwt)>8192{return c,errPrivateRelay}
 b,e:=base64.RawURLEncoding.DecodeString(a[1]);if e!=nil{return c,errPrivateRelay}
 if json.Unmarshal(b,&c)!=nil||c.Role!="authenticated"||c.Sub==""||c.Session==""||c.Exp==0{return c,errPrivateRelay}
 return c,nil
}
func(q hostedProbeInput)validate(now time.Time)error{
 vals:=[]string{q.BoardJWT,q.P5JWT,q.OutsiderJWT,q.WrongSessionJWT}
 seen:=map[string]bool{};sessions:=map[string]bool{};cs:=make([]probeClaims,0,len(vals))
 for _,j:=range vals{
  if seen[j]{return errPrivateRelay};seen[j]=true
  c,e:=readProbeClaims(j);if e!=nil||sessions[c.Session]{return errPrivateRelay};sessions[c.Session]=true
  if !(privateRelayConfig{q.Endpoint,q.Publishable,j,q.Session}).valid(now)||c.Exp>now.Add(20*time.Minute).Unix(){return errPrivateRelay}
  cs=append(cs,c)
 }
 if cs[0].Sub==cs[1].Sub||cs[2].Sub==cs[0].Sub||cs[2].Sub==cs[1].Sub||cs[3].Sub!=cs[0].Sub{return errPrivateRelay}
 return nil
}
type probeJoinResult uint8
const(probeUnknown probeJoinResult=iota;probeAllowed;probeDenied)
func classifyProbeJoin(m realtimeMessage,topic string)(probeJoinResult,error){
 if m.Topic!=topic||m.Event!="phx_reply"||m.Ref!="1"{return probeUnknown,nil}
 var p struct{Status string `json:"status"`}
 if json.Unmarshal(m.Payload,&p)!=nil||m.JoinRef!=""&&m.JoinRef!="1"{return probeUnknown,errPrivateRelay}
 switch p.Status{case "ok":return probeAllowed,nil;case "error":return probeDenied,nil}
 return probeUnknown,errPrivateRelay
}
// probeDenyReason extracts the server's join-denial reason for the local
// report. Printable ASCII only, truncated, and anything JWT-shaped is
// redacted, so it cannot leak a token into logs.
func probeDenyReason(payload json.RawMessage)string{
 var p struct{Response struct{Reason string `json:"reason"`} `json:"response"`}
 if json.Unmarshal(payload,&p)!=nil||p.Response.Reason==""{return "(no reason)"}
 r:=[]rune{}
 for _,c:=range p.Response.Reason{if c>=0x20&&c<0x7f{r=append(r,c)};if len(r)>=160{break}}
 out:=string(r)
 if strings.Contains(out,"eyJ"){return "(redacted)"}
 return out
}
type hostedProbePeer struct{ws privateRelaySocket;cancel context.CancelFunc;stop func()bool;topic string}
func(p *hostedProbePeer)close(){p.stop();_ = p.ws.Close();p.cancel()}
func(p *hostedProbePeer)push(event,ref string,v any)error{return p.ws.Push(map[string]any{"topic":p.topic,"event":event,"ref":ref,"join_ref":"1","payload":v})}
func(p *hostedProbePeer)read()(realtimeMessage,error){
 var m realtimeMessage
 raw,e:=p.ws.Read();if e!=nil||len(raw)>realtimeMaxFrame||json.Unmarshal(raw,&m)!=nil{return m,errPrivateRelay};return m,nil
}
// Use the exact verified production TLS transport, with a valid base
// config to open a socket. Only this test changes the join JWT/private
// field to exercise negative authorization. No production bypass.
func openProbePeer(parent context.Context,c privateRelayConfig,jwt,session string,private bool)(*hostedProbePeer,probeJoinResult,error){
 p,v,_,e:=openProbePeerReason(parent,c,jwt,session,private);return p,v,e
}
func openProbePeerReason(parent context.Context,c privateRelayConfig,jwt,session string,private bool)(*hostedProbePeer,probeJoinResult,string,error){
 return openProbePeerJoin(parent,c,jwt,session,private,map[string]any{"enabled":false})
}
// openProbePeerJoin lets only the presence stage request presence; every
// other stage keeps the production join config (presence disabled).
func openProbePeerJoin(parent context.Context,c privateRelayConfig,jwt,session string,private bool,presence map[string]any)(*hostedProbePeer,probeJoinResult,string,error){
 ctx,cancel:=context.WithTimeout(parent,30*time.Second) // probe peers live through multi-step stages
 ws,e:=dialPrivateRealtime(ctx,c);if e!=nil{cancel();return nil,probeUnknown,"",e}
 p:=&hostedProbePeer{ws:ws,cancel:cancel,stop:context.AfterFunc(ctx,func(){_ = ws.Close()}),topic:"realtime:hoja-p5-v2-"+session}
 join:=map[string]any{"config":map[string]any{"broadcast":map[string]bool{"ack":true,"self":false},"presence":presence,"postgres_changes":[]any{},"private":private}}
 if jwt!=""{join["access_token"]=jwt}
 if p.push("phx_join","1",join)!=nil{p.close();return nil,probeUnknown,"",errPrivateRelay}
 for i:=0;i<32;i++{
  m,e:=p.read();if e!=nil{p.close();return nil,probeUnknown,"",e}
  result,e:=classifyProbeJoin(m,p.topic);if e!=nil{p.close();return nil,probeUnknown,"",e}
  if result==probeDenied{p.close();return nil,result,probeDenyReason(m.Payload),nil}
  if result==probeAllowed{return p,result,"",nil}
 }
 p.close();return nil,probeUnknown,"",errPrivateRelay
}
func(p *hostedProbePeer)ack(ref string)error{
 for i:=0;i<32;i++{m,e:=p.read();if e!=nil{return e};if m.Topic==p.topic&&m.Event=="phx_reply"&&m.Ref==ref{
  var v struct{Status string `json:"status"`};if json.Unmarshal(m.Payload,&v)!=nil||v.Status!="ok"{return errPrivateRelay};return nil
 }}
 return errPrivateRelay
}
func(p *hostedProbePeer)receive(event,id string)([]byte,error){
 for i:=0;i<32;i++{m,e:=p.read();if e!=nil{return nil,e};if m.Topic!=p.topic||m.Event!="broadcast"{continue}
  var v struct{Type string `json:"type"`;Event string `json:"event"`;Payload realtimeEnvelope `json:"payload"`;Meta struct{Replayed bool `json:"replayed"`} `json:"meta"`}
  if json.Unmarshal(m.Payload,&v)!=nil||v.Type!="broadcast"||v.Event!=event||v.Payload.ExchangeID!=id||v.Meta.Replayed{continue}
  b,e:=base64.StdEncoding.Strict().DecodeString(v.Payload.Packet);if e!=nil||len(b)>minimalPlainLimit+28{return nil,errPrivateRelay};return b,nil
 }
 return nil,errPrivateRelay
}
func TestHostedProbeJoinClassification(t *testing.T){
 topic:="realtime:hoja-p5-v2-"+strings.Repeat("a",48)
 for _,x:=range []struct{event,ref,status string;want probeJoinResult}{
 {"phx_reply","1","ok",probeAllowed},{"phx_reply","1","error",probeDenied},{"phx_reply","2","error",probeUnknown},{"phx_error","1","error",probeUnknown},
 }{raw,_:=json.Marshal(map[string]string{"status":x.status});got,e:=classifyProbeJoin(realtimeMessage{Topic:topic,Event:x.event,Ref:x.ref,Payload:raw},topic);if e!=nil||got!=x.want{t.Fatal("join classification mismatch")}}
 if _,e:=classifyProbeJoin(realtimeMessage{Topic:topic,Event:"phx_reply",Ref:"1",Payload:json.RawMessage("{}")},topic);e==nil{t.Fatal("malformed ACK accepted")}
}
func TestProbeDenyReasonSanitized(t *testing.T){
 if probeDenyReason(json.RawMessage(`{"response":{"reason":"Token has expired 12 seconds ago"}}`))!="Token has expired 12 seconds ago"{t.Fatal("reason not kept")}
 if probeDenyReason(json.RawMessage(`{"response":{"reason":"bad eyJhbGciOi.x.y"}}`))!="(redacted)"{t.Fatal("JWT-shaped reason not redacted")}
 if probeDenyReason(json.RawMessage(`{}`))!="(no reason)"{t.Fatal("missing reason not handled")}
 if len(probeDenyReason(json.RawMessage(`{"response":{"reason":"`+strings.Repeat("x",500)+`"}}`)))!=160{t.Fatal("reason not truncated")}
}
func TestHostedPrivateRelayOptIn(t *testing.T){
 file:=os.Getenv("HOJA_RELAY_PROBE_FILE")
 if file==""{t.Skip("explicit isolated hosted probe not configured")}
 if os.Getenv("GITHUB_ACTIONS")!=""||runtime.GOOS=="windows"{t.Fatal("hosted probe requires approved local POSIX operator")}
 st,e:=os.Lstat(file);if e!=nil||!st.Mode().IsRegular()||st.Mode().Perm()&0077!=0||st.Size()>65536{t.Fatal("protected probe input required")}
 raw,e:=os.ReadFile(file);if e!=nil||len(raw)>65536{t.Fatal("probe input unavailable")};defer clear(raw)
 var q hostedProbeInput
 if !strictObject(raw,[]string{"endpoint","publishable","session","boardJwt","p5Jwt","outsiderJwt","wrongSessionJwt"},&q)||q.validate(time.Now())!=nil{t.Fatal("invalid test session configuration")}
 cfg:=privateRelayConfig{q.Endpoint,q.Publishable,q.BoardJWT,q.Session}
 ctx,cancel:=context.WithTimeout(context.Background(),3*time.Minute);defer cancel()
 other,e:=ID();if e!=nil{t.Fatal("random test topic unavailable")}
 // Each stage is a separate result. Public-channel behavior must never
 // change the verdict for private authorization. Before/after stages use
 // the SAME protected session file; preserve local test evidence.
 expect:=func(name,jwt,session string,private bool,want probeJoinResult){
  t.Run(name,func(t *testing.T){p,v,r,e:=openProbePeerReason(ctx,cfg,jwt,session,private);if p!=nil{p.close()};if v==probeDenied{t.Logf("server denial reason: %s",r)};t.Logf("join result: %s, transport error: %t",[]string{"unknown","allowed","denied"}[v],e!=nil);if e!=nil||v!=want{t.Fatal("expected explicit join result; transport failure is not PASS")}})
 }
 switch os.Getenv("HOJA_RELAY_PROBE_PHASE"){
 case "","private":
  expect("outsider",q.OutsiderJWT,q.Session,true,probeDenied)
  expect("wrong-auth-session",q.WrongSessionJWT,q.Session,true,probeDenied)
  expect("different-topic",q.BoardJWT,other,true,probeDenied)
  expect("anonymous","",q.Session,true,probeDenied)
 case "revocation-before":
  expect("same-board-approved-before-revocation",q.BoardJWT,q.Session,true,probeAllowed);return
 case "revocation-after":
  expect("same-board-denied-after-revocation",q.BoardJWT,q.Session,true,probeDenied);return
 case "membership-expiry-before":
  expect("same-p5-approved-before-membership-expiry",q.P5JWT,q.Session,true,probeAllowed);return
 case "membership-expiry-after":
  expect("same-p5-denied-after-membership-expiry",q.P5JWT,q.Session,true,probeDenied);return
 case "jwt-expiry-before","jwt-expiry":
  // Dedicated topic whose membership for this exact board Auth session
  // outlives the JWT, so the only change between before/after is the
  // token's own expiry (not membership expiry or revocation).
  phase:=os.Getenv("HOJA_RELAY_PROBE_PHASE")
  topic:=os.Getenv("HOJA_RELAY_JWT_TOPIC");if !hexN(topic,48)||topic==q.Session{t.Fatal("dedicated JWT expiry topic required")}
  path:=os.Getenv("HOJA_RELAY_EXPIRED_TOKEN_FILE")
  st,e:=os.Lstat(path);if e!=nil||!st.Mode().IsRegular()||st.Mode().Perm()&0077!=0||st.Size()>8192{t.Fatal("protected token file required")}
  b,e:=os.ReadFile(path);if e!=nil{t.Fatal("token file unavailable")};defer clear(b)
  jwt:=strings.TrimSpace(string(b));c,e:=readProbeClaims(jwt);if e!=nil{t.Fatal("invalid token file")}
  board,e:=readProbeClaims(q.BoardJWT);if e!=nil||c.Sub!=board.Sub{t.Fatal("token file must belong to the board test user")}
  if phase=="jwt-expiry-before"{
   if jwt!=q.BoardJWT||c.Exp<=time.Now().Add(time.Minute).Unix(){t.Fatal("before stage needs the current, still-valid board token of this probe file")}
   expect("same-board-session-approved-before-jwt-expiry",jwt,topic,true,probeAllowed);return
  }
  if c.Exp>=time.Now().Add(-time.Minute).Unix()||c.Session==board.Session{t.Fatal("after stage needs the earlier, genuinely expired board token")}
  expect("same-board-session-denied-after-jwt-expiry",jwt,topic,true,probeDenied);return
 case "isolation","forgery","presence":
  hostedExtraPhase(t,ctx,cfg,q,os.Getenv("HOJA_RELAY_PROBE_PHASE"));return
 case "public":
  expect("global-public-channel-disabled",q.BoardJWT,other,false,probeDenied);return
 default:t.Fatal("unknown test phase")
 }
 t.Run("approved-sealed-bidirectional",func(t *testing.T){
  a,ar,e:=openProbePeer(ctx,cfg,q.BoardJWT,q.Session,true);if e!=nil||ar!=probeAllowed{t.Fatal("board join not approved")};defer a.close()
  b,br,e:=openProbePeer(ctx,cfg,q.P5JWT,q.Session,true);if e!=nil||br!=probeAllowed{t.Fatal("P5 join not approved")};defer b.close()
  key:=make([]byte,32);if _,e=rand.Read(key);e!=nil{t.Fatal("random key unavailable")};defer clear(key)
  aad:=[]byte("HOJA-ISOLATED-REHEARSAL/"+q.Session)
  round:=func(sender,receiver *hostedProbePeer,event,direction string){
   id,e:=ID();if e!=nil{t.Fatal("random request unavailable")}
   cipher,e:=minimalCipher(key,direction);if e!=nil{t.Fatal("cipher unavailable")}
   wire,e:=minimalSeal(cipher,aad,[]byte(id));if e!=nil{t.Fatal("seal failed")}
   if sender.push("broadcast","2",realtimePacket(event,id,wire))!=nil||sender.ack("2")!=nil{t.Fatal("broadcast not acknowledged")}
   got,e:=receiver.receive(event,id);if e!=nil{t.Fatal("peer delivery not verified")}
   plain,e:=minimalOpen(cipher,aad,got);if e!=nil||string(plain)!=id{t.Fatal("sealed delivery not verified")}
  }
  round(a,b,realtimeRequestEvent,"board-to-p5");round(b,a,realtimeReplyEvent,"p5-to-board")
 })
}
