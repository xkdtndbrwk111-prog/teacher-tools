package nativeboard
import("context";"crypto/sha256";"encoding/hex";"encoding/json";"net/http";"net/http/httptest";"strings";"testing")
func TestPinnedTransportAndBoardScope(t *testing.T){
 id,token:=strings.Repeat("a",48),strings.Repeat("b",64)
 s:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.Header.Get("Authorization")!="Bearer "+token||r.Header.Get("X-Hoja-Board-ID")!=id{http.Error(w,"forbidden",403);return}
  switch r.URL.Path{
  case "/board/v1/me":_ = json.NewEncoder(w).Encode(Identity{id,"class-1","1반"})
  case "/board/v1/current":_ = json.NewEncoder(w).Encode(map[string]any{"kind":"board-current-v1","p5Boot":id,"revision":1,"expectedRevision":1,"controlReady":true,"room":nil,"rooms":[]any{},"pending":[]any{}})
  default:http.Redirect(w,r,"/board/v1/me",307)
  }
 }));defer s.Close()
 sum:=sha256.Sum256(s.Certificate().Raw);cred:=Credential{strings.TrimPrefix(s.URL,"https://"),hex.EncodeToString(sum[:]),id,token,"class-1","1반"}
 if _,e:=New(cred);e==nil{t.Fatal("production accepted loopback")}
 c,e:=newClient(cred,true);if e!=nil{t.Fatal(e)};defer c.Close()
 if _,e=c.Me(context.Background());e!=nil{t.Fatal(e)}
 if _,e=c.Current(context.Background());e!=nil{t.Fatal(e)}
 var out any;if e=c.call(context.Background(),"redirect",nil,true,&out);e==nil{t.Fatal("redirect accepted")}
 cred.Pin=strings.Repeat("0",64);bad,e:=newClient(cred,true);if e!=nil{t.Fatal(e)};defer bad.Close()
 if _,e=bad.Me(context.Background());e==nil{t.Fatal("wrong pin accepted")}
}
