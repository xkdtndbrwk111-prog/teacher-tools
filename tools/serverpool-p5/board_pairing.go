package main

import (
 "crypto/rand"
 "crypto/sha256"
 "crypto/subtle"
 "encoding/hex"
 "encoding/json"
 "errors"
 "fmt"
 "math/big"
 "strings"
 "time"
 "unicode"
 "unicode/utf8"
)

// Pairing state is shared by the local administrator and isolated LAN listener. All methods serialize on Main.mu, including claims.
type BoardBinding struct {
 BoardID string `json:"boardId"`
 ClassID string `json:"classId"`
 ClassLabel string `json:"classLabel"`
 TokenHash string `json:"tokenHash"`
}
type pairingWindow struct {
 Code string
 QRCommit string
 ClassID string
 ClassLabel string
 Expires time.Time
 Failures int
 BoardID string
 RequestID string
 ClaimHash string
 Approved bool
}
func validBoardLabel(s string)bool{
 if !utf8.ValidString(s)||s!=strings.TrimSpace(s)||utf8.RuneCountInString(s)<1||utf8.RuneCountInString(s)>40{return false}
 for _,r:=range s{if unicode.IsControl(r){return false}}
 return true
}
func validBoardBindings(rows map[string]BoardBinding)bool{
 if len(rows)>300{return false};classes:=map[string]bool{};tokens:=map[string]bool{}
 for id,b:=range rows{
  if id!=b.BoardID||!hex48(id)||!validID(b.ClassID)||!validBoardLabel(b.ClassLabel)||!hex64(b.TokenHash)||classes[b.ClassID]||tokens[b.TokenHash]{return false}
  classes[b.ClassID]=true;tokens[b.TokenHash]=true
 };return true
}
func boardSecret()(string,error){var b [32]byte;if _,e:=rand.Read(b[:]);e!=nil{return "",e};return hex.EncodeToString(b[:]),nil}
func boardHash(s string)string{h:=sha256.Sum256([]byte(s));return hex.EncodeToString(h[:])}
func equalBoardSecret(a,b string)bool{return subtle.ConstantTimeCompare([]byte(a),[]byte(b))==1}
func (m *Main) startBoardPairing(classID,label string)(string,error){
 m.mu.Lock();defer m.mu.Unlock()
 if m.storageFault||!validID(classID)||!validBoardLabel(label){return "",errors.New("invalid pairing scope")}
 if m.pairing!=nil&&m.pairing.QRCommit!=""&&m.now().Before(m.pairing.Expires){return "",errors.New("QR pairing in progress")}
 n,e:=rand.Int(rand.Reader,big.NewInt(100000000));if e!=nil{return "",e}
 code:=fmt.Sprintf("%08d",n.Int64())
 m.pairing=&pairingWindow{Code:code,ClassID:classID,ClassLabel:label,Expires:m.now().Add(120*time.Second)}
 return code,nil
}
func (m *Main) requestBoardPairing(code,boardID string)(string,string,error){
 m.mu.Lock();defer m.mu.Unlock()
 p:=m.pairing
 if m.storageFault||p==nil||!m.now().Before(p.Expires)||p.RequestID!=""||p.QRCommit!=""||p.Failures>=5{return "","",errors.New("pairing unavailable")}
 if !hex48(boardID)||!equalBoardSecret(code,p.Code){p.Failures++;if p.Failures>=5{m.pairing=nil};return "","",errors.New("pairing unavailable")}
 id,e:=randomControlID();if e!=nil{return "","",e};claim,e:=boardSecret();if e!=nil{return "","",e}
 p.RequestID=id;p.BoardID=boardID;p.ClaimHash=boardHash(claim);p.Code=""
 return id,claim,nil
}
// Local administrator must explicitly verify the board ID and preselected class.
func (m *Main) approveBoardPairing(requestID,boardID,classID string)error{
 m.mu.Lock();defer m.mu.Unlock();p:=m.pairing
 if m.storageFault||p==nil||!m.now().Before(p.Expires)||p.RequestID==""||p.RequestID!=requestID||p.BoardID!=boardID||p.ClassID!=classID{return errors.New("pairing unavailable")}
 for id,b:=range m.data.Boards{
  if (id==boardID&&b.ClassID!=classID)||(id!=boardID&&b.ClassID==classID){return errors.New("revoke existing binding before changing class")}
 }
 if !boardPairingSafe(m.data,p.BoardID,p.ClassID,p.ClassLabel){return errors.New("existing board history or unsettled room")}
 p.Approved=true;return nil
}
func (m *Main) claimBoardPairing(requestID,claim string)(string,BoardBinding,error){
 m.boardMu.Lock();defer m.boardMu.Unlock()
 m.mu.Lock();defer m.mu.Unlock();p:=m.pairing;var zero BoardBinding
 if m.storageFault||p==nil||!m.now().Before(p.Expires)||!p.Approved||p.RequestID!=requestID||!hex64(claim)||!equalBoardSecret(boardHash(claim),p.ClaimHash){return "",zero,errors.New("pairing unavailable")}
 d:=cloneState(m.data)
 for id,b:=range d.Boards{if (id==p.BoardID&&b.ClassID!=p.ClassID)||(id!=p.BoardID&&b.ClassID==p.ClassID){return "",zero,errors.New("binding conflict")}}
 if !boardPairingSafe(d,p.BoardID,p.ClassID,p.ClassLabel){return "",zero,errors.New("existing board history or unsettled room")}
 token,e:=boardSecret();if e!=nil{return "",zero,e}
 b:=BoardBinding{BoardID:p.BoardID,ClassID:p.ClassID,ClassLabel:p.ClassLabel,TokenHash:boardHash(token)}
 d.Boards[b.BoardID]=b;delete(d.BoardTransportFences,b.BoardID);if !validBoardBindings(d.Boards){return "",zero,errors.New("binding capacity or conflict")}
 if e=m.persistAuxLocked(d);e!=nil{return "",zero,e}
 m.pairing=nil
 b.TokenHash="" // never return even the token hash to a board
 return token,b,nil
}
func (m *Main) authenticateBoard(boardID,token string)(BoardBinding,error){
 m.mu.RLock();defer m.mu.RUnlock();b,ok:=m.data.Boards[boardID]
 if m.storageFault||!ok||!hex64(token)||!equalBoardSecret(boardHash(token),b.TokenHash){return BoardBinding{},errors.New("board unauthorized")}
 b.TokenHash="";return b,nil
}
func (m *Main) revokeBoard(boardID string)error{
 m.boardMu.Lock();defer m.boardMu.Unlock()
 m.mu.Lock();defer m.mu.Unlock();if m.storageFault{return errors.New("storage fault")}
 if !hex48(boardID){return errors.New("invalid board identity")}
 b,exists:=m.data.Boards[boardID]
 if !exists{if m.pairing!=nil&&m.pairing.BoardID==boardID{m.pairing=nil};return nil}
 if !boardSettledForDisconnect(m.data,boardID){return errors.New("unsettled board rooms")}
 d:=cloneState(m.data);delete(d.Boards,boardID);delete(d.BoardTransportFences,boardID)
 if e:=m.persistAuxLocked(d);e!=nil{return e}
 // Cancel even an unclaimed replacement pairing for the same class.
 if m.pairing!=nil&&(m.pairing.BoardID==boardID||m.pairing.ClassID==b.ClassID){m.pairing=nil}
 return nil
}

func(m *Main) pendingBoardPairing()(json.RawMessage,error){
 m.mu.RLock();defer m.mu.RUnlock();p:=m.pairing
 if m.storageFault||p==nil||!m.now().Before(p.Expires)||p.RequestID==""{return nil,errors.New("no pending pairing")}
 return json.Marshal(map[string]any{"requestId":p.RequestID,"boardId":p.BoardID,"classId":p.ClassID,"classLabel":p.ClassLabel,"approved":p.Approved})
}
