package nativeboard
import("context";"crypto/sha256";"crypto/tls";"encoding/hex";"encoding/json";"net/http";"net/http/httptest";"strings";"sync/atomic";"testing")
func TestFencedUSBClientHeadersAndOldEpoch(t *testing.T){
 ip:="192.168.72.3";cert:=privateBoardTLS(t,ip,false);sum:=sha256.Sum256(cert.Certificate[0])
 cred:=Credential{ip+":28864",hex.EncodeToString(sum[:]),strings.Repeat("a",48),strings.Repeat("b",64),"class-1","1반"}
 boot,request:=strings.Repeat("c",48),strings.Repeat("d",48)
 var active atomic.Uint64;var calls atomic.Int32
 srv:=httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.Header.Get("Authorization")!="Bearer "+cred.Token||r.Header.Get("X-Hoja-Board-ID")!=cred.BoardID{http.Error(w,"denied",403);return}
  switch r.URL.Path{
  case "/board/v1/me":_ = json.NewEncoder(w).Encode(Identity{cred.BoardID,cred.ClassID,cred.ClassLabel})
  case "/board/v1/transport/state":_ = json.NewEncoder(w).Encode(transportState{Boot:boot})
  case "/board/v1/transport/activate":
   var q struct{Boot string `json:"p5Boot"`;RequestID string `json:"requestId"`;Expected uint64 `json:"expectedEpoch"`}
   if json.NewDecoder(r.Body).Decode(&q)!=nil||q.Boot!=boot||q.RequestID!=request||q.Expected!=0{http.Error(w,"bad",400);return}
   active.Store(1);_ = json.NewEncoder(w).Encode(transportFence{1,"usb",boot,request})
  case "/board/v1/current":
   calls.Add(1);if r.Header.Get("X-Hoja-P5-Boot")!=boot||r.Header.Get("X-Hoja-Transport-Epoch")!="1"||active.Load()!=1{http.Error(w,"fenced",409);return}
   _ = json.NewEncoder(w).Encode(map[string]any{"kind":"board-current-v1","p5Boot":boot,"revision":1,"expectedRevision":1,"controlReady":true,"room":nil,"rooms":[]any{},"pending":[]any{}})
  default:http.NotFound(w,r)
  }
 }));srv.TLS=&tls.Config{Certificates:[]tls.Certificate{cert}};srv.StartTLS();defer srv.Close()
 c,e:=newBoardLinkClient(cred,&testBoardLink{server:srv.Listener.Addr().String()});if e!=nil{t.Fatal(e)};defer c.Close()
 ctx:=context.Background();state,e:=c.readTransportState(ctx);if e!=nil||state.Boot!=boot{t.Fatal(state,e)}
 tr,e:=c.activateUSB(ctx,boot,request,0);if e!=nil{t.Fatal(e)}
 if _,e=tr.Current(ctx);e!=nil{t.Fatal(e)}
 if _,e=tr.Current(context.WithValue(ctx,bootContextKey{},strings.Repeat("e",48)));e==nil||calls.Load()!=1{t.Fatal("wrong boot reached server")}
 active.Store(2);if _,e=tr.Current(ctx);e==nil{t.Fatal("old epoch accepted")}
}
