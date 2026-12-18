package main
import("testing";"context";"net/http";"net/http/httptest";"encoding/json";"strings")
func TestProvisioningOnly(t *testing.T){
 for _,op:=range []string{"start","open","end","setup","revoke","raw",""}{if _,_,e:=request(op,"","","","");e==nil{t.Fatal("allowed",op)}}
 for _,ep:=range []string{"8.8.8.8:28862","127.0.0.1:28862","192.168.0.2:80","[::1]:28862"}{if _,_,e:=request("discover",ep,"","","");e==nil{t.Fatal("accepted",ep)}}
 path,body,e:=request("discover","192.168.1.5:28862","","","");if e!=nil||path!="/v1/discover"||body["id"]!="field-game"{t.Fatal("invalid discover")}
 token:=strings.Repeat("a",48)
 srv:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){if r.Method!="POST"||r.Header.Get("Authorization")!="Bearer "+token||r.URL.Path!="/v1/discover"{t.Error("incorrect scope")};json.NewEncoder(w).Encode(map[string]any{"ok":true,"token":"do not expose"})}));defer srv.Close()
 raw,e:=call(context.Background(),srv.URL,token,path,body);if e!=nil{t.Fatal(e)};p,e:=project("discover",raw);if e!=nil{t.Fatal(e)};s,_:=json.Marshal(p);if string(s)!="{\"ok\":true}"{t.Fatal("leaked raw response")}
 raw=json.RawMessage(`[{"acked":true,"payload":{"studentName":"secret"}},{"acked":false}]`);p,e=project("results",raw);if e!=nil{t.Fatal(e)};s,_=json.Marshal(p);if string(s)!=`{"acked":1,"results":2}`{t.Fatal("result projection")}
}

func TestDualDiscoverFixedEndpoint(t *testing.T){p,b,e:=request("discover-hockey","192.168.1.5:28865","","","");if e!=nil||p!="/v1/discover"||b["id"]!="field-hockey"{t.Fatal("hockey discover")};if _,_,e=request("discover-hockey","192.168.1.5:28862","","","");e==nil{t.Fatal("wrong port")};if _,_,e=request("discover","192.168.1.5:28865","","","");e==nil{t.Fatal("crossed port")}}
