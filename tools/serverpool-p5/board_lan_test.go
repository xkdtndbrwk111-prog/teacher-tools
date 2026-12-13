package main
import("testing";"net/http";"net/http/httptest";"encoding/json";"strings";"io")
func TestBoardLANPairingRoutesAndIsolation(t *testing.T){
 m,_,_:=fixtureMain(t);s:=&boardService{m:m,cfg:boardConfig{Bind:"192.168.1.2:28864"},clients:make(chan struct{},16)}
 lan:=httptest.NewTLSServer(s.handler());defer lan.Close();admin:=httptest.NewServer(m.handler());defer admin.Close()
 call:=func(client *http.Client,base,path,method,body,host,token,id string,headers map[string]string)(int,map[string]any){
  t.Helper();q,e:=http.NewRequest(method,base+path,strings.NewReader(body));if e!=nil{t.Fatal(e)}
  if host!=""{q.Host=host};if token!=""{q.Header.Set("Authorization","Bearer "+token)};if id!=""{q.Header.Set("X-Hoja-Board-ID",id)}
  if body!=""{q.Header.Set("Content-Type","application/json")};for k,v:=range headers{q.Header.Set(k,v)}
  res,e:=client.Do(q);if e!=nil{t.Fatal(e)};defer res.Body.Close();raw,_:=io.ReadAll(res.Body);var result map[string]any;_ = json.Unmarshal(raw,&result);return res.StatusCode,result
 }
 local:=func(path,body string)(int,map[string]any){return call(admin.Client(),admin.URL,path,"POST",body,"",m.cfg.AdminToken,"",nil)}
 board:=func(path,method,body,token,id string)(int,map[string]any){return call(lan.Client(),lan.URL,path,method,body,s.cfg.Bind,token,id,nil)}
 status,v:=local("/v1/board/pair/open",`{"classId":"class-1","classLabel":"5학년 1반"}`);if status!=200{t.Fatal(status)}
 code:=v["code"].(string);id:=strings.Repeat("a",48)
 if st,_:=board("/v1/board/pair/open","POST",`{}`,m.cfg.AdminToken,id);st!=404{t.Fatal("local admin route exposed",st)}
 if st,_:=board("/board/v1/pair/request","POST",`{"Code":"x","boardId":"x"}`,"","");st!=400{t.Fatal("case variant accepted",st)}
 if st,_:=board("/board/v1/pair/request","POST",`{"code":"x","code":"y","boardId":"x"}`,"","");st!=400{t.Fatal("duplicate key accepted",st)}
 body,_:=json.Marshal(map[string]string{"code":code,"boardId":id});status,v=board("/board/v1/pair/request","POST",string(body),"","");if status!=200{t.Fatal(status)}
 rid,claim:=v["requestId"].(string),v["claim"].(string);claimBody,_:=json.Marshal(map[string]string{"requestId":rid,"claim":claim})
 if st,_:=board("/board/v1/pair/claim","POST",string(claimBody),"","");st!=403{t.Fatal("premature claim")}
 status,v=local("/v1/board/pair/pending",`{}`);if status!=200||v["boardId"]!=id||v["classId"]!="class-1"||v["claim"]!=nil{t.Fatal("pending projection",status)}
 approval,_:=json.Marshal(map[string]string{"requestId":rid,"boardId":id,"classId":"class-1"});status,_=local("/v1/board/pair/approve",string(approval));if status!=200{t.Fatal(status)}
 status,v=board("/board/v1/pair/claim","POST",string(claimBody),"","");if status!=200{t.Fatal(status)};token:=v["token"].(string)
 if st,v:=board("/board/v1/me","GET","",token,id);st!=200||v["classId"]!="class-1"||v["tokenHash"]!=nil||v["token"]!=nil{t.Fatal("identity projection",st)}
 if st,_:=board("/board/v1/me","GET","",token,strings.Repeat("b",48));st!=403{t.Fatal("cross-board auth")}
 if st,_:=board("/v1/snapshot","GET","",token,id);st!=404{t.Fatal("global snapshot exposed")}
 if st,_:=call(lan.Client(),lan.URL,"/board/v1/me","GET","","wrong",token,id,nil);st!=403{t.Fatal("wrong host")}
 if st,_:=call(lan.Client(),lan.URL,"/board/v1/me","GET","",s.cfg.Bind,token,id,map[string]string{"Origin":"https://example.test"});st!=403{t.Fatal("browser origin")}
 if st,_:=call(lan.Client(),lan.URL,"/board/v1/me","GET","",s.cfg.Bind,token,id,map[string]string{"X-Forwarded-For":"192.168.1.2"});st!=403{t.Fatal("proxy header")}
 if st,_:=board("/board/v1/rooms/open","POST",`{}`,token,id);st!=409{t.Fatal("missing boot fence",st)}
 revoke,_:=json.Marshal(map[string]string{"boardId":id});if st,_:=local("/v1/board/revoke",string(revoke));st!=200{t.Fatal(st)}
 if st,_:=board("/board/v1/me","GET","",token,id);st!=403{t.Fatal("revoked token accepted")}
}
