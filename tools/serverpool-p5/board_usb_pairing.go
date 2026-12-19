package main

import (
 "errors"
 "net/http"
 "strings"
 "time"
)

// USB auto-pairing (PO 2026-12-20). Replaces the two manual entries (8-digit
// code on the PC, board-ID tail on the phone) for the normal teacher path:
// PC "등록" -> phone "승인". Reuses the existing pairing window, claim secret,
// approve checks (one board per class, boardPairingSafe) and claim; the
// replace path reuses revokeBoard and its unsettled guard.
//
// Security:
//  - Only on the fenced USB loopback listener (127.0.0.1:28866, dual
//    transport); the Wi-Fi LAN listener never routes it.
//  - One window at a time: a live code window or a live USB request refuses
//    a new USB request ("pairing busy"); a rejected or expired one may be
//    replaced. 2 minute expiry, as the code window.
//  - The phone must approve explicitly (admin loopback API, bearer token);
//    nothing is auto-approved. The claim still needs the claim secret that
//    only the requesting connection received.
//  - The 8-digit code flow stays (admin diagnostics fallback) and cannot
//    approve or answer a USB window, and vice versa.
const usbPairOrigin="usb-loopback"
const usbPairStatusPrefix="/board/v1/pair/usb-request/"
const usbPairTTL=120*time.Second

func (m *Main) requestUSBBoardPairing(boardID string)(string,string,error){
 m.mu.Lock();defer m.mu.Unlock()
 if m.storageFault||!hex48(boardID){return "","",errors.New("pairing unavailable")}
 if p:=m.pairing;p!=nil&&m.now().Before(p.Expires)&&!p.Rejected{return "","",errors.New("pairing busy")}
 id,e:=randomControlID();if e!=nil{return "","",e};claim,e:=boardSecret();if e!=nil{return "","",e}
 m.pairing=&pairingWindow{Origin:usbPairOrigin,BoardID:boardID,RequestID:id,ClaimHash:boardHash(claim),Expires:m.now().Add(usbPairTTL)}
 return id,claim,nil
}

// State for the board's poll: waiting-phone, approved, rejected or expired.
func (m *Main) usbBoardPairingState(requestID string)string{
 m.mu.RLock();defer m.mu.RUnlock();p:=m.pairing
 if m.storageFault||p==nil||p.Origin!=usbPairOrigin||p.RequestID!=requestID||!m.now().Before(p.Expires){return "expired"}
 if p.Rejected{return "rejected"}
 if p.Approved{return "approved"}
 return "waiting-phone"
}

// Phone "승인". replace: the teacher confirmed replacing the class's current
// board; the existing revokeBoard (unsettled guard) runs first, exactly as
// pair/open replace. Without replace, a different bound board is refused with
// the existing A11-P01 text.
func (m *Main) approveUSBBoardPairing(requestID,classID,label string,replace bool)error{
 m.mu.RLock()
 p:=m.pairing;valid:=!m.storageFault&&validID(classID)&&validBoardLabel(label)
 live:=p!=nil&&p.Origin==usbPairOrigin&&p.RequestID==requestID&&!p.Rejected&&!p.Approved&&m.now().Before(p.Expires)
 board:="";if p!=nil{board=p.BoardID}
 bound:="";for id,b:=range m.data.Boards{if b.ClassID==classID&&id!=board{bound=id}}
 m.mu.RUnlock()
 if !valid{return errors.New("invalid pairing scope")}
 if !live{return errors.New("pairing unavailable")}
 if bound!=""{
  if !replace{return errors.New("revoke existing binding before changing class")}
  m.mu.RLock();settled:=boardSettledForDisconnect(m.data,bound);m.mu.RUnlock()
  if !settled{return errors.New("existing board history or unsettled room")}
  if e:=m.revokeBoard(bound);e!=nil{if e.Error()=="unsettled board rooms"{return errors.New("existing board history or unsettled room")};return e}
 }
 m.mu.Lock();defer m.mu.Unlock();p=m.pairing
 if m.storageFault||p==nil||p.Origin!=usbPairOrigin||p.RequestID!=requestID||p.Rejected||p.Approved||!m.now().Before(p.Expires){return errors.New("pairing unavailable")}
 for id,b:=range m.data.Boards{
  if (id==p.BoardID&&b.ClassID!=classID)||(id!=p.BoardID&&b.ClassID==classID){return errors.New("revoke existing binding before changing class")}
 }
 if !boardPairingSafe(m.data,p.BoardID,classID,label){return errors.New("existing board history or unsettled room")}
 p.ClassID=classID;p.ClassLabel=label;p.Approved=true
 return nil
}

// Phone "거절": the board sees "rejected" until expiry; a new USB request may follow.
func (m *Main) rejectUSBBoardPairing(requestID string)error{
 m.mu.Lock();defer m.mu.Unlock();p:=m.pairing
 if m.storageFault||p==nil||p.Origin!=usbPairOrigin||p.RequestID!=requestID||p.Approved||!m.now().Before(p.Expires){return errors.New("pairing unavailable")}
 p.Rejected=true;return nil
}

func(s *boardService)usbPairRequestHandler(w http.ResponseWriter,r *http.Request){
 var q struct{BoardID string `json:"boardId"`}
 if !boardDecode(w,r,[]string{"boardId"},&q){http.Error(w,"invalid request",400);return}
 id,claim,e:=s.m.requestUSBBoardPairing(q.BoardID)
 if e!=nil{if e.Error()=="pairing busy"{http.Error(w,"pairing busy",409);return};http.Error(w,"pairing unavailable",403);return}
 boardJSON(w,map[string]any{"requestId":id,"claim":claim,"state":"waiting-phone","expiresIn":int(usbPairTTL/time.Second)})
}

func(s *boardService)usbPairStatusHandler(w http.ResponseWriter,r *http.Request){
 id:=strings.TrimPrefix(r.URL.Path,usbPairStatusPrefix)
 if !hex48(id){http.Error(w,"invalid request",400);return}
 boardJSON(w,map[string]string{"state":s.m.usbBoardPairingState(id)})
}
