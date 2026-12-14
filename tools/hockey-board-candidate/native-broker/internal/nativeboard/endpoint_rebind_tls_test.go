package nativeboard
import("context";"crypto/sha256";"encoding/hex";"encoding/json";"net/http";"net/http/httptest";"strings";"testing")
func TestRebindProbePinnedHTTPS(t *testing.T){
 old:=rebindOld();hits:=0
 server:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  hits++
  if r.Method!="GET"||r.Header.Get("Authorization")!="Bearer "+old.Token||r.Header.Get("X-Hoja-Board-ID")!=old.BoardID{http.Error(w,"denied",403);return}
  switch r.URL.Path{case "/board/v1/me":json.NewEncoder(w).Encode(Identity{old.BoardID,old.ClassID,old.ClassLabel})
  case "/board/v1/current":json.NewEncoder(w).Encode(map[string]any{"kind":"board-current-v1","p5Boot":strings.Repeat("e",48),"revision":1,"expectedRevision":3,"controlReady":true,"admissionOpen":false,"room":nil,"rooms":[]any{},"pending":[]any{}})
  default:http.Error(w,"unexpected",400)}
 }));defer server.Close()
 c:=old;c.Endpoint=strings.TrimPrefix(server.URL,"https://");h:=sha256.Sum256(server.Certificate().Raw);c.Pin=hex.EncodeToString(h[:])
 client,e:=newClient(c,true);if e!=nil{t.Fatal(e)};defer client.Close()
 if e=checkRebindProjection(context.Background(),client,c);e!=nil||hits!=2{t.Fatal("authenticated read-only probe",e,hits)}
 c.Pin=strings.Repeat("0",64);bad,e:=newClient(c,true);if e!=nil{t.Fatal(e)};defer bad.Close()
 if e=checkRebindProjection(context.Background(),bad,c);e==nil||hits!=2{t.Fatal("wrong pin sent credential",e,hits)}
}
