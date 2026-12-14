package nativeboard

import (
 "bytes"
 "context"
 "crypto/aes"
 "crypto/cipher"
 "crypto/hmac"
 "crypto/rand"
 "crypto/sha256"
 "encoding/json"
 "errors"
 "io"
 "time"
)

// Native-only v2 sealed P5 wire client. Exchange is a trusted injected
// request/reply channel, not a Supabase implementation or WebView API.
// The provisioner must verify the private channel, peer, key and expiry.
type minimalExchange interface {
 Exchange(context.Context, []byte)([]byte,error)
 Close()error
}
const minimalPlainLimit=2048
var errMinimal=errors.New("minimal relay unavailable or unverified")
// Only an acknowledged delivery with no peer response by deadline qualifies.
var errRelayNoPeer=errors.New("relay peer did not respond")
type minimalClient struct {
 cred Credential
 boot,session string
 send,recv cipher.AEAD
 link minimalExchange
}
type minimalRequest struct{
 Kind string `json:"kind"`
 ID string `json:"id"`
 Epoch *uint64 `json:"epoch"`
 Revision uint64 `json:"revision,omitempty"`
 Room string `json:"roomId,omitempty"`
 Command string `json:"commandId,omitempty"`
 Action string `json:"action,omitempty"`
}
type minimalState struct{
 Boot string `json:"p5Boot"`
 Epoch uint64 `json:"epoch"`
 Revision uint64 `json:"expectedRevision"`
 Room string `json:"roomId,omitempty"`
 Phase string `json:"phase"`
 Pending []string `json:"pending"`
 NextAction string `json:"nextAction,omitempty"`
}
type minimalReply struct{
 ID string `json:"id"`
 Status string `json:"status"`
 Fence *transportFence `json:"fence,omitempty"`
 State *minimalState `json:"state,omitempty"`
 Receipt *ReceiptState `json:"receipt,omitempty"`
}
func minimalCipher(key []byte,direction string)(cipher.AEAD,error){
 mac:=hmac.New(sha256.New,key);mac.Write([]byte("HOJA-P5-SEALED-RELAY-V2/"+direction))
 b,e:=aes.NewCipher(mac.Sum(nil));if e!=nil{return nil,e};return cipher.NewGCM(b)
}
func newMinimalClient(c Credential,boot,session string,key []byte,link minimalExchange)(*minimalClient,error){
 if !validCredential(c,false)||c.Token==""||!hexN(boot,48)||!hexN(session,48)||len(key)!=32||link==nil{return nil,errMinimal}
 send,e:=minimalCipher(key,"board-to-p5");if e!=nil{return nil,e}
 recv,e:=minimalCipher(key,"p5-to-board");if e!=nil{return nil,e}
 return &minimalClient{c,boot,session,send,recv,link},nil
}
func(c *minimalClient)aad()[]byte{return []byte("HOJA-P5-SEALED-RELAY-V2/"+c.cred.BoardID+"/"+c.boot+"/"+c.session)}
func minimalSeal(a cipher.AEAD,aad,plain []byte)([]byte,error){
 if len(plain)==0||len(plain)>minimalPlainLimit{return nil,errMinimal}
 n:=make([]byte,a.NonceSize());if _,e:=io.ReadFull(rand.Reader,n);e!=nil{return nil,e}
 return a.Seal(n,n,plain,aad),nil
}
func minimalOpen(a cipher.AEAD,aad,wire []byte)([]byte,error){
 n:=a.NonceSize();if len(wire)<=n+a.Overhead()||len(wire)>minimalPlainLimit+n+a.Overhead(){return nil,errMinimal}
 return a.Open(nil,wire[:n],wire[n:],aad)
}
// Reject duplicate keys at every object level, unknown reply fields and
// trailing content. No generic passthrough response or student state.
func minimalUnique(d *json.Decoder,depth int)error{
 if depth>12{return errMinimal}
 t,e:=d.Token();if e!=nil{return errMinimal}
 switch t{
 case json.Delim('{'):
  keys:=map[string]bool{}
  for d.More(){k,e:=d.Token();s,ok:=k.(string);if e!=nil||!ok||keys[s]{return errMinimal};keys[s]=true;if e=minimalUnique(d,depth+1);e!=nil{return e}}
  t,e=d.Token();if e!=nil||t!=json.Delim('}'){return errMinimal}
 case json.Delim('['):
  for d.More(){if e=minimalUnique(d,depth+1);e!=nil{return e}}
  t,e=d.Token();if e!=nil||t!=json.Delim(']'){return errMinimal}
 case json.Delim('}'),json.Delim(']'):return errMinimal
 }
 return nil
}
func minimalDecode(raw []byte,out *minimalReply)error{
 d:=json.NewDecoder(bytes.NewReader(raw));d.UseNumber()
 if minimalUnique(d,0)!=nil||d.Decode(new(any))!=io.EOF{return errMinimal}
 d=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields()
 if d.Decode(out)!=nil||d.Decode(new(any))!=io.EOF{return errMinimal};return nil
}
func(c *minimalClient)call(ctx context.Context,q minimalRequest)(minimalReply,error){
 var out minimalReply
 if !hexN(q.ID,48)||q.Epoch==nil{return out,errMinimal}
 raw,e:=json.Marshal(q);if e!=nil{return out,errMinimal}
 wire,e:=minimalSeal(c.send,c.aad(),raw);if e!=nil{return out,errMinimal}
 resp,e:=c.link.Exchange(ctx,wire);if e!=nil{if q.Kind=="ready"&&errors.Is(e,errRelayNoPeer){return out,errRelayNoPeer};return out,errMinimal}
 plain,e:=minimalOpen(c.recv,c.aad(),resp);if e!=nil{return out,errMinimal}
 if minimalDecode(plain,&out)!=nil||out.ID!=q.ID||out.Status!="ok"{return minimalReply{},errMinimal}
 switch q.Kind{
 case "activate","ready":if out.Fence==nil||out.State!=nil||out.Receipt!=nil{return minimalReply{},errMinimal}
 case "state":if out.State==nil||out.Fence!=nil||out.Receipt!=nil{return minimalReply{},errMinimal}
 case "receipt","command":if out.Receipt==nil||out.Fence!=nil||out.State!=nil{return minimalReply{},errMinimal}
 default:return minimalReply{},errMinimal
 }
 return out,nil
}
// Only read-only challenges are eligible for bounded retries. A new random
// challenge ID is used every attempt; authentication/shape/fence failures
// never retry. The exact previously authenticated USB fence must match.
func(c *minimalClient)waitReady(ctx context.Context,previous transportFence)error{
 if previous.Path!="usb"||previous.Boot!=c.boot||previous.Epoch==0||!hexN(previous.RequestID,48){return errMinimal}
 epoch:=previous.Epoch
 for attempt:=0;attempt<3;attempt++{
  if ctx.Err()!=nil{return errMinimal}
  id,e:=ID();if e!=nil{return e}
  probe,cancel:=context.WithTimeout(ctx,5*time.Second)
  v,e:=c.call(probe,minimalRequest{Kind:"ready",ID:id,Epoch:&epoch});cancel()
  if e==nil{if *v.Fence!=previous{return errMinimal};return nil}
  if !errors.Is(e,errRelayNoPeer)||attempt==2{return e}
  timer:=time.NewTimer(500*time.Millisecond)
  select{case <-ctx.Done():timer.Stop();return errMinimal;case <-timer.C:}
 }
 return errMinimal
}
func(c *minimalClient)activate(ctx context.Context,request string,expected uint64)(transportFence,error){
 if expected==^uint64(0){return transportFence{},errMinimal}
 v,e:=c.call(ctx,minimalRequest{Kind:"activate",ID:request,Epoch:&expected})
 if e!=nil{return transportFence{},e}
 f:=*v.Fence;if f.Boot!=c.boot||f.Path!="supabase"||f.RequestID!=request||f.Epoch!=expected+1{return transportFence{},errMinimal};return f,nil
}
func(c *minimalClient)state(ctx context.Context,epoch uint64)(minimalState,error){
 id,e:=ID();if e!=nil||epoch==0{return minimalState{},errMinimal}
 v,e:=c.call(ctx,minimalRequest{Kind:"state",ID:id,Epoch:&epoch});if e!=nil{return minimalState{},e}
 s:=*v.State
 if s.Boot!=c.boot||s.Epoch!=epoch||s.Revision==0||s.Pending==nil{return minimalState{},errMinimal}
 switch s.Phase{case "idle":if s.Room!=""||len(s.Pending)!=0{return minimalState{},errMinimal}
 case "reserved","prepared","started","complete","unavailable":if !hexN(s.Room,48){return minimalState{},errMinimal}
 default:return minimalState{},errMinimal}
 if s.NextAction!=""&&(len(s.Pending)>0||!((s.Phase=="reserved"&&s.NextAction=="setup")||(s.Phase=="prepared"&&(s.NextAction=="ready"||s.NextAction=="start")))){return minimalState{},errMinimal}
 seen:=map[string]bool{};for _,id:=range s.Pending{if !hexN(id,48)||seen[id]{return minimalState{},errMinimal};seen[id]=true};return s,nil
}
func(c *minimalClient)receipt(ctx context.Context,epoch uint64,command string)(ReceiptState,error){
 id,e:=ID();if e!=nil||epoch==0||!hexN(command,48){return ReceiptState{},errMinimal}
 v,e:=c.call(ctx,minimalRequest{Kind:"receipt",ID:id,Epoch:&epoch,Command:command});if e!=nil{return ReceiptState{},e};return c.validateReceipt(*v.Receipt,command)
}
func(c *minimalClient)validateReceipt(r ReceiptState,command string)(ReceiptState,error){
 if r.P5Boot!=c.boot||r.CommandID!=command{return ReceiptState{},errMinimal}
 switch r.State{
 case "missing","abandoned":if r.RoomID!=""||r.Action!=""{return ReceiptState{},errMinimal}
 case "pending","committed":if !hexN(r.RoomID,48){return ReceiptState{},errMinimal};switch r.Action{case "open","setup","ready","start":default:return ReceiptState{},errMinimal}
 default:return ReceiptState{},errMinimal
 };return r,nil
}
func(c *minimalClient)command(ctx context.Context,epoch uint64,action string,q Command)(ReceiptState,error){
 switch action{case "setup","ready","start":default:return ReceiptState{},errMinimal}
 id,e:=ID();if e!=nil||epoch==0||!hexN(q.CommandID,48)||!hexN(q.RoomID,48)||q.ExpectedRevision==0{return ReceiptState{},errMinimal}
 v,e:=c.call(ctx,minimalRequest{Kind:"command",ID:id,Epoch:&epoch,Command:q.CommandID,Room:q.RoomID,Revision:q.ExpectedRevision,Action:action});if e!=nil{return ReceiptState{},e}
 r,e:=c.validateReceipt(*v.Receipt,q.CommandID);if e!=nil{return ReceiptState{},e}
 if r.State!="abandoned"&&(r.RoomID!=q.RoomID||r.Action!=action){return ReceiptState{},errMinimal};return r,nil
}
