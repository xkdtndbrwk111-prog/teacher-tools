package main

import (
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
)

func TestUSBEvidenceOwnerScope(t *testing.T) {
 m,id,_:=transportFixture(t)
 ask:=func(method,query,token string,want int) map[string]string {
  t.Helper()
  req:=httptest.NewRequest(method,"http://127.0.0.1:28780/v1/usb-session/scope"+query,nil)
  req.Header.Set("Authorization","Bearer "+token)
  w:=httptest.NewRecorder();m.handler().ServeHTTP(w,req)
  if w.Code!=want{t.Fatalf("scope got %d want %d",w.Code,want)}
  out:=map[string]string{};if want==200&&json.Unmarshal(w.Body.Bytes(),&out)!=nil{t.Fatal("invalid scope")};return out
 }
 ask("GET","",m.cfg.AdminToken,404)
 m.usbEvidenceEnabled=true
 ask("GET","","bad",403)
 ask("POST","",m.cfg.AdminToken,400)
 ask("GET","?boardId=x",m.cfg.AdminToken,400)
 ask("GET","",m.cfg.AdminToken,409)
 m.mu.Lock();row:=m.data.Boards[id];row.ClassID=usbEvidenceExpectedClass;m.data.Boards[id]=row;m.mu.Unlock()
 out:=ask("GET","",m.cfg.AdminToken,200)
 if len(out)!=3||out["boardId"]!=id||out["classId"]!=usbEvidenceExpectedClass||out["p5Boot"]!=m.boardBoot{t.Fatal("wrong scope")}
 m.mu.Lock();row=m.data.Boards[id];otherClass:="field-class";if usbEvidenceExpectedClass==otherClass{otherClass="win-field-20261216a"};row.ClassID=otherClass;m.data.Boards[id]=row;m.mu.Unlock()
 ask("GET","",m.cfg.AdminToken,409)
 m.mu.Lock();row.ClassID=usbEvidenceExpectedClass;m.data.Boards[id]=row;m.mu.Unlock()
 m.mu.Lock();other:=strings.Repeat("c",48);m.data.Boards[other]=BoardBinding{BoardID:other,ClassID:"class-2",TokenHash:boardHash(strings.Repeat("d",64))};m.mu.Unlock()
 ask(http.MethodGet,"",m.cfg.AdminToken,409)
 m.mu.Lock();delete(m.data.Boards,other);m.storageFault=true;m.mu.Unlock()
 ask("GET","",m.cfg.AdminToken,409)
}
