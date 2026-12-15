package main

import (
 "bytes"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
 "time"
)

func TestUSBEvidenceActualFencedHandler(t *testing.T) {
 m,id,token:=transportFixture(t)
 start:=time.Now(); elapsed:=time.Duration(0)
 m.now=func()time.Time{return start.Add(elapsed)}
 m.usbEvidenceEnabled=true
 s:=&boardService{m:m,cfg:boardConfig{Bind:"192.168.1.2:28864",USBLoopback:true,DualTransport:true},clients:make(chan struct{},16)}
 usb:=s.fencedUSBHandler()
 scope:=usbEvidenceScope{"11111111-1111-4111-8111-111111111111",id,m.data.Boards[id].ClassID,m.boardBoot}
 q:=func(path,tok,epoch string,h http.Handler)int{
  req:=httptest.NewRequest("GET","https://"+s.cfg.Bind+path,nil)
  req.Header.Set("Authorization","Bearer "+tok);req.Header.Set("X-Hoja-Board-ID",id)
  req.Header.Set("X-Hoja-P5-Boot",m.boardBoot);req.Header.Set("X-Hoja-Transport-Epoch",epoch)
  w:=httptest.NewRecorder();h.ServeHTTP(w,req);return w.Code
 }
 admin:=func(path,token string,body usbEvidenceScope)(int,[]byte){
  raw,_:=json.Marshal(body);req:=httptest.NewRequest("POST","http://127.0.0.1:28780/v1/usb-session/"+path,bytes.NewReader(raw))
  req.Header.Set("Content-Type","application/json");req.Header.Set("Authorization","Bearer "+token)
  w:=httptest.NewRecorder();m.handler().ServeHTTP(w,req);return w.Code,w.Body.Bytes()
 }
 must:=func(path,tok string,scope usbEvidenceScope,want int)[]byte{t.Helper();got,raw:=admin(path,tok,scope);if got!=want{t.Fatalf("%s: %d want %d",path,got,want)};return raw}
 must("arm","bad",scope,403)
 must("arm",m.cfg.AdminToken,scope,200)
 must("arm",m.cfg.AdminToken,scope,409)
 must("read",m.cfg.AdminToken,scope,409)
 if q("/board/v1/me",token,"",usb)!=200{t.Fatal("me")}
 must("read",m.cfg.AdminToken,scope,409)
 if _,e:=m.activateBoardTransport(id,token,m.boardBoot,"usb",strings.Repeat("1",48),0);e!=nil{t.Fatal(e)}
 if q("/board/v1/transport/state","bad","",usb)!=403{t.Fatal("bad token")}
 if q("/board/v1/current",token,"1",s.lanBoardHandler())!=403{t.Fatal("LAN accepted")}
 must("read",m.cfg.AdminToken,scope,409)
 elapsed=time.Second
 if q("/board/v1/transport/state",token,"",usb)!=200{t.Fatal("state")}
 var report usbEvidenceReport
 if e:=json.Unmarshal(must("read",m.cfg.AdminToken,scope,200),&report);e!=nil||report.Sequence!=1||report.Epoch!=1||report.Source!="authenticated-usb-loopback"{t.Fatal(report,e)}
 elapsed=2*time.Second
 if e:=json.Unmarshal(must("read",m.cfg.AdminToken,scope,200),&report);e!=nil||report.Sequence!=1||report.AgeMS!=1000{t.Fatal("read renewed evidence",report,e)}
 elapsed=3*time.Second
 if q("/board/v1/current",token,"1",usb)!=200{t.Fatal("current")}
 if e:=json.Unmarshal(must("read",m.cfg.AdminToken,scope,200),&report);e!=nil||report.Sequence!=2{t.Fatal(report,e)}
 elapsed=11*time.Second
 must("read",m.cfg.AdminToken,scope,409)
 elapsed=12*time.Second
 if q("/board/v1/current",token,"1",usb)!=200{t.Fatal("renew")}
 must("read",m.cfg.AdminToken,scope,200)
 if _,e:=m.activateBoardTransport(id,token,m.boardBoot,"supabase",strings.Repeat("2",48),1);e!=nil{t.Fatal(e)}
 must("read",m.cfg.AdminToken,scope,409)
 if q("/board/v1/current",token,"1",usb)!=409{t.Fatal("stale fence")}
 if q("/board/v1/transport/state",token,"",usb)!=200{t.Fatal("state read")}
 must("read",m.cfg.AdminToken,scope,409)
 if _,e:=m.activateBoardTransport(id,token,m.boardBoot,"usb",strings.Repeat("3",48),2);e!=nil{t.Fatal(e)}
 elapsed=13*time.Second
 if q("/board/v1/current",token,"3",usb)!=200{t.Fatal("new fence")}
 must("read",m.cfg.AdminToken,scope,200)
 stale:=m.captureUSBEvidence()
 must("clear",m.cfg.AdminToken,scope,200)
 scope.Attempt="22222222-2222-4222-8222-222222222222"
 must("arm",m.cfg.AdminToken,scope,200)
 m.recordUSBEvidence(stale,id,token,3)
 must("read",m.cfg.AdminToken,scope,409)
 elapsed=14*time.Second
 q("/board/v1/transport/state",token,"",usb)
 must("read",m.cfg.AdminToken,scope,200)
 // Existing binding rotation invalidates even unexpired evidence.
 m.mu.Lock();b:=m.data.Boards[id];b.TokenHash=boardHash(strings.Repeat("f",64));m.data.Boards[id]=b;m.mu.Unlock()
 must("read",m.cfg.AdminToken,scope,409)
}
func TestUSBEvidenceOptInAndScope(t *testing.T){
 m,id,_:=transportFixture(t)
 q:=usbEvidenceScope{"11111111-1111-4111-8111-111111111111",id,m.data.Boards[id].ClassID,m.boardBoot}
 if m.armUSBEvidence(q){t.Fatal("default enabled")}
 m.usbEvidenceEnabled=true
 bad:=q;bad.Class="another-class";if m.armUSBEvidence(bad){t.Fatal("wrong class")}
 bad=q;bad.Boot=strings.Repeat("a",48);if m.armUSBEvidence(bad){t.Fatal("wrong boot")}
 bad=q;bad.Attempt="not-uuid";if m.armUSBEvidence(bad){t.Fatal("invalid attempt")}
 if !m.armUSBEvidence(q){t.Fatal("valid scope")}
 if m.clearUSBEvidence(bad){t.Fatal("wrong scope cleared")}
 if !m.clearUSBEvidence(q){t.Fatal("clear")}
}
