package main

import("bytes";"encoding/json";"io";"net/http";"net/http/httptest";"os";"strings";"sync";"testing";"time")
func qrFixture(t *testing.T)(*Main,string,string,string){
 t.Helper();m,_,_:=fixtureMain(t);m.teacherQREnabled=true
 proof:=strings.Repeat("a",64);board:=strings.Repeat("b",48)
 return m,proof,board,teacherQRPrefix+teacherQRCommit(proof,board,"class-1",m.boardBoot)
}
func TestTeacherQRBinding(t *testing.T){
 m,proof,board,payload:=qrFixture(t)
 if e:=m.openTeacherQR("class-1","1반",payload);e!=nil{t.Fatal(e)}
 if _,e:=m.startBoardPairing("class-1","1반");e==nil{t.Fatal("legacy replaced QR")}
 if _,_,e:=m.requestBoardPairing("",board);e==nil{t.Fatal("legacy used QR")}
 if _,_,e:=m.requestTeacherQR(payload[len(teacherQRPrefix):],board,"class-1",m.boardBoot);e==nil{t.Fatal("commit as proof")}
 if _,_,e:=m.requestTeacherQR(proof,strings.Repeat("c",48),"class-1",m.boardBoot);e==nil{t.Fatal("wrong board")}
 if _,_,e:=m.requestTeacherQR(proof,board,"class-2",m.boardBoot);e==nil{t.Fatal("wrong class")}
 if _,_,e:=m.requestTeacherQR(proof,board,"class-1",strings.Repeat("d",48));e==nil{t.Fatal("wrong boot")}
 rid,claim,e:=m.requestTeacherQR(proof,board,"class-1",m.boardBoot);if e!=nil{t.Fatal(e)}
 if _,_,e=m.claimBoardPairing(rid,claim);e==nil{t.Fatal("unapproved claim")}
 if e=m.approveBoardPairing(rid,board,"class-2");e==nil{t.Fatal("wrong class approval")}
 if e=m.approveBoardPairing(rid,board,"class-1");e!=nil{t.Fatal(e)}
 if _,_,e=m.requestTeacherQR(proof,board,"class-1",m.boardBoot);e==nil{t.Fatal("request replay")}
 var wg sync.WaitGroup;results:=make(chan string,16)
 for i:=0;i<16;i++{wg.Add(1);go func(){defer wg.Done();tok,_,e:=m.claimBoardPairing(rid,claim);if e==nil{results<-tok}}()};wg.Wait();close(results)
 var tokens []string;for tok:=range results{tokens=append(tokens,tok)};if len(tokens)!=1{t.Fatalf("claims=%d",len(tokens))}
 raw,e:=os.ReadFile(m.path);if e!=nil{t.Fatal(e)}
 for _,secret:=range []string{tokens[0],claim,proof,payload}{if bytes.Contains(raw,[]byte(secret)){t.Fatal("pair material persisted")}}
 n,e:=openMain(m.path,m.cfg);if e!=nil{t.Fatal(e)}
 if _,e=n.authenticateBoard(board,tokens[0]);e!=nil{t.Fatal("binding lost")}
 if e=m.openTeacherQR("class-1","1반",payload);e==nil{t.Fatal("reopened offer")}
 n.teacherQREnabled=true
 if e=n.openTeacherQR("class-1","1반",payload);e!=nil{t.Fatal(e)}
 if _,_,e=n.requestTeacherQR(proof,board,"class-1",n.boardBoot);e==nil{t.Fatal("old boot commitment")}
}
func TestTeacherQRGates(t *testing.T){
 m,proof,board,payload:=qrFixture(t);m.teacherQREnabled=false
 if e:=m.openTeacherQR("class-1","1반",payload);e==nil{t.Fatal("disabled")}
 m.teacherQREnabled=true
 for _,bad:=range []string{"",payload+"\n","HJ1-"+strings.Repeat("x",43),strings.ToUpper(payload)}{if e:=m.openTeacherQR("class-1","1반",bad);e==nil{t.Fatal("bad format")}}
 code,e:=m.startBoardPairing("class-1","1반");if e!=nil{t.Fatal(e)}
 if e=m.openTeacherQR("class-1","1반",payload);e==nil{t.Fatal("QR replaced legacy")}
 if _,_,e=m.requestBoardPairing(code,board);e!=nil{t.Fatal("legacy regression",e)}
 now:=m.now().Add(121*time.Second);m.now=func()time.Time{return now}
 if e=m.openTeacherQR("class-1","1반",payload);e!=nil{t.Fatal(e)}
 now=now.Add(90*time.Second)
 if _,_,e=m.requestTeacherQR(proof,board,"class-1",m.boardBoot);e==nil{t.Fatal("expired")}
 if e=m.openTeacherQR("class-1","1반",payload);e==nil{t.Fatal("expired replay")}
 other:=teacherQRPrefix+teacherQRCommit(strings.Repeat("c",64),board,"class-1",m.boardBoot)
 if e=m.openTeacherQR("class-1","1반",other);e!=nil{t.Fatal(e)}
 for i:=0;i<5;i++{if _,_,e=m.requestTeacherQR(proof,board,"class-1",m.boardBoot);e==nil{t.Fatal("wrong proof")}}
 if _,_,e=m.requestTeacherQR(strings.Repeat("c",64),board,"class-1",m.boardBoot);e==nil{t.Fatal("attempt limit")}
}
func TestTeacherQRHTTP(t *testing.T){
 m,proof,board,payload:=qrFixture(t)
 s:=&boardService{m:m,cfg:boardConfig{Bind:"192.168.1.2:28864",USBLoopback:true,DualTransport:true,TeacherQR:true},clients:make(chan struct{},16)}
 admin:=httptest.NewServer(m.handler());defer admin.Close()
 usb:=httptest.NewTLSServer(s.fencedUSBHandler());defer usb.Close()
 lan:=httptest.NewTLSServer(s.lanBoardHandler());defer lan.Close()
 call:=func(server *httptest.Server,path string,body any,auth bool,host string,want int)map[string]any{
  t.Helper();b,_:=json.Marshal(body);req,e:=http.NewRequest("POST",server.URL+path,bytes.NewReader(b));if e!=nil{t.Fatal(e)}
  if host!=""{req.Host=host};if auth{req.Header.Set("Authorization","Bearer "+m.cfg.AdminToken)}
  req.Header.Set("Content-Type","application/json");res,e:=server.Client().Do(req);if e!=nil{t.Fatal(e)};defer res.Body.Close();raw,_:=io.ReadAll(res.Body)
  if res.StatusCode!=want{t.Fatalf("%s status %d want %d",path,res.StatusCode,want)}
  var out map[string]any;_ = json.Unmarshal(raw,&out);return out
 }
 open:=map[string]string{"classId":"class-1","classLabel":"1반","payload":payload}
 request:=map[string]string{"proof":proof,"boardId":board,"classId":"class-1","p5Boot":m.boardBoot}
 call(admin,"/v1/board/pair/qr/open",open,false,"",403)
 call(usb,"/v1/board/pair/qr/open",open,true,s.cfg.Bind,403)
 call(admin,"/v1/board/pair/qr/open",open,true,"",200)
 call(lan,"/board/v1/pair/qr/request",request,false,s.cfg.Bind,403)
 call(usb,"/board/v1/pair/qr/request",request,false,"wrong",403)
 x:=call(usb,"/board/v1/pair/qr/request",request,false,s.cfg.Bind,200)
 rid:=x["requestId"].(string);claim:=x["claim"].(string)
 claimBody:=map[string]string{"requestId":rid,"claim":claim}
 call(usb,"/board/v1/pair/claim",claimBody,false,s.cfg.Bind,403)
 pending:=call(admin,"/v1/board/pair/pending",map[string]string{},true,"",200)
 if pending["boardId"]!=board||pending["claim"]!=nil||pending["proof"]!=nil{t.Fatal("pending projection")}
 call(admin,"/v1/board/pair/approve",map[string]string{"requestId":rid,"boardId":board,"classId":"class-1"},true,"",200)
 call(usb,"/board/v1/pair/claim",claimBody,false,s.cfg.Bind,200)
 call(usb,"/board/v1/pair/claim",claimBody,false,s.cfg.Bind,403)
}
