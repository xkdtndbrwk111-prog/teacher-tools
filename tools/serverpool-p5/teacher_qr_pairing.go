package main

import ("errors";"net/http";"time")

const teacherQRPrefix = "hoja:teacher-enroll:v1:"
const teacherQRWindow = 90 * time.Second
const teacherQRBootLimit = 256
var errTeacherQR = errors.New("QR pairing unavailable")

// Optical payload is a public commitment, not a bearer credential. Proof is
// a separate random 32-byte board-held value sent only via pinned native USB.
// The commitment binds exact board ID, approved class, and current P5 boot.
func teacherQRCommit(proof,board,class,boot string) string {
 return boardHash(teacherQRPrefix+proof+":"+board+":"+class+":"+boot)
}
func (m *Main) openTeacherQR(class,label,payload string) error {
 m.mu.Lock();defer m.mu.Unlock()
 if !m.teacherQREnabled||m.storageFault||!validID(class)||len(class)>64||!validBoardLabel(label)||
 len(payload)!=len(teacherQRPrefix)+64||payload[:len(teacherQRPrefix)]!=teacherQRPrefix||!hex64(payload[len(teacherQRPrefix):]){return errTeacherQR}
 commit:=payload[len(teacherQRPrefix):]
 // Never replace a live legacy/QR attempt, or reopen a used offer this boot.
 if m.pairing!=nil&&m.now().Before(m.pairing.Expires)||m.teacherQRSeen[commit]||len(m.teacherQRSeen)>=teacherQRBootLimit{return errTeacherQR}
 if m.teacherQRSeen==nil{m.teacherQRSeen=make(map[string]bool)}
 m.teacherQRSeen[commit]=true
 m.pairing=&pairingWindow{QRCommit:commit,ClassID:class,ClassLabel:label,Expires:m.now().Add(teacherQRWindow)}
 return nil
}
func(m *Main) requestTeacherQR(proof,board,class,boot string)(string,string,error){
 m.mu.Lock();defer m.mu.Unlock();p:=m.pairing
 if !m.teacherQREnabled||m.storageFault||p==nil||p.QRCommit==""||p.RequestID!=""||!m.now().Before(p.Expires)||p.Failures>=5{return "","",errTeacherQR}
 if !hex64(proof)||!hex48(board)||class!=p.ClassID||!hex48(boot)||boot!=m.boardBoot||
 !equalBoardSecret(teacherQRCommit(proof,board,class,boot),p.QRCommit){
 p.Failures++;if p.Failures>=5{m.pairing=nil};return "","",errTeacherQR
 }
 id,e:=randomControlID();if e!=nil{return "","",errTeacherQR}
 claim,e:=boardSecret();if e!=nil{return "","",errTeacherQR}
 p.RequestID=id;p.BoardID=board;p.ClaimHash=boardHash(claim)
 // Existing local approval and single durable claim follow unchanged.
 return id,claim,nil
}
// Existing admin bearer and origin checks run before this local handler.
func(m *Main) serveTeacherQRAdmin(w http.ResponseWriter,r *http.Request)bool{
 if r.URL.Path!="/v1/board/pair/qr/open"&&r.URL.Path!="/v1/board/pair/qr/setup"{return false}
 if !m.teacherQREnabled{http.NotFound(w,r);return true}
 // Initial boot identity is readable only at the authenticated phone-local
 // administrator boundary, before any binding exists. This is not an
 // approval, pairing window, credential, or network discovery mechanism.
 if r.URL.Path=="/v1/board/pair/qr/setup"{
  if r.Method!="GET"||r.URL.RawQuery!=""||r.ContentLength!=0||len(r.TransferEncoding)!=0{http.Error(w,"invalid request",400);return true}
  m.mu.RLock();defer m.mu.RUnlock()
  if m.storageFault||!hex48(m.boardBoot){http.Error(w,"QR setup unavailable",409);return true}
  boardJSON(w,map[string]string{"p5Boot":m.boardBoot});return true
 }
 if r.Method!="POST"||r.URL.RawQuery!=""{http.Error(w,"invalid request",400);return true}
 var q struct{ClassID string `json:"classId"`;ClassLabel string `json:"classLabel"`;Payload string `json:"payload"`}
 if !boardDecode(w,r,[]string{"classId","classLabel","payload"},&q){http.Error(w,"invalid request",400);return true}
 if e:=m.openTeacherQR(q.ClassID,q.ClassLabel,q.Payload);e!=nil{http.Error(w,"QR pairing unavailable",409);return true}
 boardJSON(w,map[string]any{"ok":true,"expiresIn":90});return true
}
// Only the existing fenced USB TLS handler calls this after identity checks.
func(s *boardService) serveTeacherQRRequest(w http.ResponseWriter,r *http.Request){
 if !s.cfg.TeacherQR||!s.m.teacherQREnabled{http.NotFound(w,r);return}
 select{case s.clients<-struct{}{}:defer func(){<-s.clients}();default:http.Error(w,"busy",503);return}
 var q struct{Proof string `json:"proof"`;BoardID string `json:"boardId"`;ClassID string `json:"classId"`;Boot string `json:"p5Boot"`}
 if !boardDecode(w,r,[]string{"proof","boardId","classId","p5Boot"},&q){http.Error(w,"invalid request",400);return}
 id,claim,e:=s.m.requestTeacherQR(q.Proof,q.BoardID,q.ClassID,q.Boot)
 if e!=nil{http.Error(w,"QR pairing unavailable",403);return}
 boardJSON(w,map[string]string{"requestId":id,"claim":claim})
}
