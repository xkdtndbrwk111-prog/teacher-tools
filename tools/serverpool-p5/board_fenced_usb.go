package main

import (
 "net/http"
 "strconv"
 "strings"
)

// Opt-in candidate. No parallel legacy LAN bypass in dual mode. The
// existing non-dual LAN/USB contracts are unchanged.
func(s *boardService)lanBoardHandler()http.Handler{
 if !s.cfg.DualTransport{return s.handler()}
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){http.Error(w,"dual transport requires approved path",403)})
}
func(s *boardService)fencedUSBHandler()http.Handler{
 legacy:=s.handler()
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  w.Header().Set("Cache-Control","no-store");w.Header().Set("X-Content-Type-Options","nosniff")
  if !s.cfg.DualTransport||!s.cfg.USBLoopback||r.TLS==nil||r.Host!=s.cfg.Bind||r.URL.RawQuery!=""||r.Header.Get("Origin")!=""{http.Error(w,"forbidden",403);return}
  for k:=range r.Header{l:=strings.ToLower(k);if l=="forwarded"||strings.HasPrefix(l,"x-forwarded-"){http.Error(w,"forbidden",403);return}}
  ticket:=s.m.captureUSBEvidence()
  // Pairing/identity bootstrap is USB-only; existing explicit local approval.
  switch r.Method+" "+r.URL.Path{
  case "POST /board/v1/pair/request","POST /board/v1/pair/claim","GET /board/v1/me":
   legacy.ServeHTTP(w,r);return
  case "POST /board/v1/pair/usb-request":
   // USB auto-pairing: only on this loopback listener (never the Wi-Fi LAN one).
   s.usbPairRequestHandler(w,r);return
  }
  if r.Method=="GET"&&strings.HasPrefix(r.URL.Path,usbPairStatusPrefix){s.usbPairStatusHandler(w,r);return}
  id,token,ok:=boardCredentials(r);if !ok{http.Error(w,"forbidden",403);return}
  switch r.Method+" "+r.URL.Path{
  case "GET /board/v1/transport/state":
   f,e:=s.m.boardTransportState(id,token);if e!=nil{http.Error(w,"forbidden",403);return}
   s.m.usbStandby.touchUSB()
   s.m.recordUSBEvidence(ticket,id,token,f.Epoch)
   boardJSON(w,map[string]any{"p5Boot":s.m.boardBoot,"fence":f});return
  case "POST /board/v1/relay/provision":
   // Automatic relay credentials (relay_auto_issue_p5.go). USB only.
   s.relayProvisionHandler(w,r,id,token);return
  case "GET /board/v1/relay/status":
   s.relayStatusHandler(w,id,token);return
  case "POST /board/v1/transport/activate":
   var q struct{Boot string `json:"p5Boot"`;RequestID string `json:"requestId"`;Expected *uint64 `json:"expectedEpoch"`}
   if !boardDecode(w,r,[]string{"p5Boot","requestId","expectedEpoch"},&q)||q.Expected==nil{http.Error(w,"invalid request",400);return}
   // Never accept caller-supplied path; this listener represents USB.
   f,e:=s.m.activateBoardTransport(id,token,q.Boot,"usb",q.RequestID,*q.Expected);if e!=nil{http.Error(w,"transition denied",409);return}
   s.m.usbStandby.touchUSB()
   boardJSON(w,f);return
  case "GET /board/v1/current","GET /board/v1/rooms","POST /board/v1/receipt","POST /board/v1/receipt/abandon","POST /board/v1/rooms/open","POST /board/v1/rooms/setup","POST /board/v1/rooms/ready","POST /board/v1/rooms/start","POST /board/v1/rooms/cancel","POST /board/v1/rooms/invitation","POST /board/v1/result/review","POST /board/v1/result/confirm":
   boot,epochs:=r.Header.Values("X-Hoja-P5-Boot"),r.Header.Values("X-Hoja-Transport-Epoch")
   if len(boot)!=1||len(epochs)!=1{http.Error(w,"transport fence required",409);return}
   epoch,e:=strconv.ParseUint(epochs[0],10,64);if e!=nil||epoch==0||strconv.FormatUint(epoch,10)!=epochs[0]{http.Error(w,"transport fence required",409);return}
   e=s.m.withBoardTransport(id,token,boot[0],"usb",epoch,func()error{
    if e:=r.Context().Err();e!=nil{return e}
    s.m.usbStandby.touchUSB()
    if r.Method=="GET"&&r.URL.Path=="/board/v1/current"{s.m.recordUSBEvidence(ticket,id,token,epoch)}
    legacy.ServeHTTP(w,r);return nil
   })
   if e!=nil{http.Error(w,"transport fence denied",409)}
   return
  default:http.NotFound(w,r)
  }
 })
}
