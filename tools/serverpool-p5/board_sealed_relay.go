package main

import (
 "bytes"
 "crypto/aes"
 "crypto/cipher"
 "crypto/hmac"
 "crypto/rand"
 "crypto/sha256"
 "encoding/json"
 "errors"
 "io"
 "unicode/utf8"
)

// Synthetic-only application adapter. No network listener, credential
// provisioning, Supabase topic, or production activation is provided here.
const relayPlainLimit = 2048
var errRelayDenied = errors.New("minimal relay denied")
type sealedBoardRelay struct {
 m *Main
 board, token, boot, session string
 inbound, outbound cipher.AEAD
}
type sealedRelayRequest struct {
 Kind string `json:"kind"`
 ID string `json:"id"`
 Epoch *uint64 `json:"epoch"`
 Revision uint64 `json:"revision,omitempty"`
 Room string `json:"roomId,omitempty"`
 Command string `json:"commandId,omitempty"`
 Action string `json:"action,omitempty"`
}
type sealedRelayReply struct {
 ID string `json:"id"`
 Status string `json:"status"`
 Fence *boardTransportFence `json:"fence,omitempty"`
 State *boardMinimalState `json:"state,omitempty"`
 Receipt map[string]string `json:"receipt,omitempty"`
}
func relayCipher(key []byte, direction string) (cipher.AEAD,error) {
 mac:=hmac.New(sha256.New,key)
 mac.Write([]byte("HOJA-P5-SEALED-RELAY-V2/"+direction))
 block,e:=aes.NewCipher(mac.Sum(nil));if e!=nil{return nil,e}
 return cipher.NewGCM(block)
}
func newSealedBoardRelay(m *Main,board,token,boot,session string,key []byte)(*sealedBoardRelay,error){
 if m==nil||len(key)!=32||!hex48(board)||!hex64(token)||!hex48(boot)||!hex48(session)||boot!=m.boardBoot{return nil,errRelayDenied}
 m.mu.RLock();_,auth:=m.boardAuthLocked(board,token);m.mu.RUnlock()
 if !auth{return nil,errRelayDenied}
 in,e:=relayCipher(key,"board-to-p5");if e!=nil{return nil,e}
 out,e:=relayCipher(key,"p5-to-board");if e!=nil{return nil,e}
 return &sealedBoardRelay{m,board,token,boot,session,in,out},nil
}
func(s *sealedBoardRelay) aad()[]byte{return []byte("HOJA-P5-SEALED-RELAY-V2/"+s.board+"/"+s.boot+"/"+s.session)}
func sealRelay(a cipher.AEAD,aad,plain []byte)([]byte,error){
 if len(plain)==0||len(plain)>relayPlainLimit{return nil,errRelayDenied}
 nonce:=make([]byte,a.NonceSize());if _,e:=io.ReadFull(rand.Reader,nonce);e!=nil{return nil,e}
 return a.Seal(nonce,nonce,plain,aad),nil
}
func openRelay(a cipher.AEAD,aad,wire []byte)([]byte,error){
 n:=a.NonceSize();if len(wire)<=n+a.Overhead()||len(wire)>relayPlainLimit+n+a.Overhead(){return nil,errRelayDenied}
 return a.Open(nil,wire[:n],wire[n:],aad)
}
func parseSealedRelay(raw []byte)(sealedRelayRequest,error){
 var q sealedRelayRequest
 if len(raw)==0||len(raw)>relayPlainLimit||!utf8.Valid(raw)||uniqueControlJSON(raw)!=nil||json.Unmarshal(raw,&q)!=nil||!hex48(q.ID)||q.Epoch==nil{return q,errRelayDenied}
 var f map[string]json.RawMessage
 if json.Unmarshal(raw,&f)!=nil{return q,errRelayDenied}
 allowed:=[]string{"kind","id","epoch"}
 switch q.Kind{
 case "activate":
 case "ready":
  if *q.Epoch==0{return q,errRelayDenied}
 case "state":
  if *q.Epoch==0{return q,errRelayDenied}
 case "receipt":
  allowed=append(allowed,"commandId");if *q.Epoch==0||!hex48(q.Command){return q,errRelayDenied}
 case "command":
  allowed=append(allowed,"commandId","roomId","revision","action")
  if *q.Epoch==0||!hex48(q.Command)||!hex48(q.Room)||q.Revision==0{return q,errRelayDenied}
  switch q.Action{case "setup","ready","start":default:return q,errRelayDenied}
 default:return q,errRelayDenied
 }
 if len(f)!=len(allowed){return q,errRelayDenied}
 for _,k:=range allowed{v,ok:=f[k];if !ok||bytes.Equal(bytes.TrimSpace(v),[]byte("null")){return q,errRelayDenied}}
 return q,nil
}
// The caller may only pass bytes from an independently approved relay session.
// The authenticated context, not any packet property, determines board/boot/path.
// An already-recorded command is read-only, even if its receipt is pending.
// Cloud opening is deliberately absent until the roster/admission contract is
// resolved; silently opening without an existing roster is forbidden.
func(s *sealedBoardRelay) handle(wire []byte)([]byte,error){
 raw,e:=openRelay(s.inbound,s.aad(),wire);if e!=nil{return nil,errRelayDenied}
 q,e:=parseSealedRelay(raw);if e!=nil{return nil,errRelayDenied}
 reply:=sealedRelayReply{ID:q.ID,Status:"denied"}
 switch q.Kind{
 case "ready":
  // Read-only challenge: confirm this exact live boot/epoch, never activate.
  f,e:=s.m.boardTransportState(s.board,s.token)
  if e==nil&&f.Boot==s.boot&&f.Epoch==*q.Epoch&&f.Path=="usb"{reply.Status="ok";reply.Fence=&f}
 case "activate":
  f,e:=s.m.activateBoardTransport(s.board,s.token,s.boot,"supabase",q.ID,*q.Epoch)
  if e==nil{reply.Status="ok";reply.Fence=&f}
 case "state":
  v,e:=s.m.boardMinimalTransition(s.board,s.token,s.boot,*q.Epoch)
  if e==nil{reply.Status="ok";reply.State=&v}
 case "receipt","command":
  e=s.m.withBoardTransport(s.board,s.token,s.boot,"supabase",*q.Epoch,func()error{
   receipt,e:=s.m.boardReceiptState(s.board,s.token,q.Command);if e!=nil{return e}
   if q.Kind=="command" {
    if receipt["state"]=="missing" {
     // Never execute a new command while another durable intent is unresolved.
     s.m.mu.RLock()
     blocked:=false
     for _,r:=range s.m.data.BoardReceipts{if r.BoardID==s.board&&r.Pending{blocked=true;break}}
     s.m.mu.RUnlock()
     if blocked{return errRelayDenied}
     _,e=s.m.boardRoomCommand(s.board,s.token,q.Action,boardRoomCommand{CommandID:q.Command,ExpectedRevision:q.Revision,RoomID:q.Room})
     // Even if the reply was lost, consult the durable receipt; never retry.
     receipt,e2:=s.m.boardReceiptState(s.board,s.token,q.Command)
     if e2!=nil{return e2}
     if e!=nil&&receipt["state"]=="missing"{return errRelayDenied}
     reply.Receipt=receipt;return nil
    }
    if receipt["state"]!="abandoned"&&(receipt["action"]!=q.Action||receipt["roomId"]!=q.Room){return errRelayDenied}
   }
   reply.Receipt=receipt;return nil
  })
  if e==nil{reply.Status="ok"}else{reply.Receipt=nil}
 }
 out,e:=json.Marshal(reply);if e!=nil{return nil,e}
 return sealRelay(s.outbound,s.aad(),out)
}
