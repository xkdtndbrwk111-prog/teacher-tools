package main
import("net/http";"net/http/httptest";"strings";"testing";"encoding/json")
func TestLocalGUI(t *testing.T){
 a:=&app{token:"private-test-token",host:"127.0.0.1:12345",exit:make(chan struct{})}
 call:=func(method,path,host,origin,body string)*httptest.ResponseRecorder{
  r:=httptest.NewRequest(method,"http://"+host+path,strings.NewReader(body));r.Header.Set("Origin",origin);r.Header.Set("Content-Type","application/json")
  w:=httptest.NewRecorder();a.ServeHTTP(w,r);return w
 }
 if w:=call("GET","/"+a.token,a.host,"","");w.Code!=200||!strings.Contains(w.Body.String(),"유선망 시험"){t.Fatal("page",w.Code)}
 if w:=call("GET","/"+a.token,"evil.test","","");w.Code!=403{t.Fatal("host")}
 if w:=call("GET","/wrong",a.host,"","");w.Code!=404{t.Fatal("token")}
 p:="/"+a.token+"/action"
 if w:=call("POST",p,a.host,"https://evil.test","{\"Action\":\"key\"}");w.Code!=403{t.Fatal("origin")}
 w:=call("POST",p,a.host,"http://"+a.host,"{\"Action\":\"key\"}");var r reply
 if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&r)!=nil||!r.OK||len(r.Message)!=64{t.Fatal("key generation")}
 if w:=call("POST",p,a.host,"http://"+a.host,"{\"Action\":\"scan\",\"IP\":\"127.0.0.1\",\"Key\":\"bad\"}");w.Code!=200||!strings.Contains(w.Body.String(),"64"){t.Fatal("reject invalid key")}
 if w:=call("POST",p,a.host,"http://"+a.host,"{\"Action\":\"exit\"}");w.Code!=200{t.Fatal("exit")}
 select{case <-a.exit:default:t.Fatal("exit not signalled")}
 _=http.MethodGet
}
