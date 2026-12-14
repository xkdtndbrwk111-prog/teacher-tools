package nativeboard

import(
 "context"
 "crypto/ecdsa"
 "crypto/elliptic"
 "crypto/rand"
 "crypto/sha256"
 "crypto/tls"
 "crypto/x509"
 "encoding/hex"
 "encoding/json"
 "errors"
 "math/big"
 "net"
 "net/http"
 "net/http/httptest"
 "strings"
 "sync/atomic"
 "testing"
 "time"
)

// Test-only substitution: local TLS server with a private-IP SAN different
// from its real loopback listener. A native stream is the only connection.
// No USB hardware or school-network traffic in this test.
type testBoardLink struct{server string;opens atomic.Int32;offline atomic.Bool}
func(l *testBoardLink)OpenBoardStream(ctx context.Context)(net.Conn,error){
 l.opens.Add(1);if l.offline.Load(){return nil,errors.New("disconnected")}
 return (&net.Dialer{}).DialContext(ctx,"tcp",l.server)
}
func privateBoardTLS(t *testing.T,ip string,expired bool)tls.Certificate{
 t.Helper();key,e:=ecdsa.GenerateKey(elliptic.P256(),rand.Reader);if e!=nil{t.Fatal(e)}
 now:=time.Now();end:=now.Add(time.Hour);if expired{end=now.Add(-time.Minute)}
 tmpl:=x509.Certificate{SerialNumber:big.NewInt(1),NotBefore:now.Add(-2*time.Hour),NotAfter:end,IPAddresses:[]net.IP{net.ParseIP(ip)},KeyUsage:x509.KeyUsageDigitalSignature,ExtKeyUsage:[]x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
 der,e:=x509.CreateCertificate(rand.Reader,&tmpl,&tmpl,&key.PublicKey,key);if e!=nil{t.Fatal(e)}
 return tls.Certificate{Certificate:[][]byte{der},PrivateKey:key}
}
func TestBoardLinkPinnedAndNoFallback(t *testing.T){
 const ip="192.168.72.3"
 cert:=privateBoardTLS(t,ip,false);digest:=sha256.Sum256(cert.Certificate[0])
 cred:=Credential{ip+":28864",hex.EncodeToString(digest[:]),strings.Repeat("a",48),strings.Repeat("b",64),"class-1","1반"}
 var requests atomic.Int32
 var revision atomic.Uint64
 var wrongClass atomic.Bool
 s:=httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  requests.Add(1)
  if r.Header.Get("Authorization")!="Bearer "+cred.Token||r.Header.Get("X-Hoja-Board-ID")!=cred.BoardID{http.Error(w,"denied",403);return}
  switch r.URL.Path{
  case "/board/v1/me":class:=cred.ClassID;if wrongClass.Load(){class="wrong"};_ = json.NewEncoder(w).Encode(Identity{cred.BoardID,class,cred.ClassLabel})
  case "/board/v1/current":n:=revision.Add(1);_ = json.NewEncoder(w).Encode(map[string]any{"kind":"board-current-v1","p5Boot":cred.BoardID,"revision":n,"expectedRevision":n,"controlReady":true,"admissionOpen":true,"room":nil,"rooms":[]any{},"pending":[]any{}})
  default:http.Redirect(w,r,"https://192.168.72.4:28864/board/v1/me",307)
  }
 }));s.TLS=&tls.Config{Certificates:[]tls.Certificate{cert}};s.StartTLS();defer s.Close()
 l:=&testBoardLink{server:s.Listener.Addr().String()}
 c,e:=newBoardLinkClient(cred,l);if e!=nil{t.Fatal(e)};defer c.Close()
 ctx:=context.Background()
 if _,e=c.Me(ctx);e!=nil{t.Fatal(e)};if _,e=c.Current(ctx);e!=nil{t.Fatal(e)}
 if l.opens.Load()!=2||requests.Load()!=2{t.Fatal("stream not opened independently")}
 for _,change:=range []func(*Credential){func(c *Credential){c.Pin=strings.Repeat("0",64)},func(c *Credential){c.Endpoint="192.168.72.4:28864"}}{
  bad:=cred;change(&bad);b,e:=newBoardLinkClient(bad,l);if e!=nil{t.Fatal(e)};if _,e=b.Me(ctx);e==nil{t.Fatal("bad TLS accepted")};b.Close()
 }
 if requests.Load()!=2{t.Fatal("HTTP reached before verified TLS")}
 var out any
 if c.call(ctx,"redirect",nil,true,&out)==nil{t.Fatal("redirect accepted")}
 if requests.Load()!=3{t.Fatal("redirect followed")}
 if _,e=c.transport.DialContext(ctx,"tcp","192.168.72.4:28864");e==nil{t.Fatal("arbitrary target accepted")}
 if _,e=c.transport.DialContext(ctx,"udp",cred.Endpoint);e==nil{t.Fatal("arbitrary transport accepted")}
 l.offline.Store(true);before:=requests.Load()
 if _,e=c.Me(ctx);e==nil{t.Fatal("offline accepted")};if requests.Load()!=before{t.Fatal("unexpected fallback")}
 l.offline.Store(false)
 wrongClass.Store(true);if _,e=c.Me(ctx);e==nil{t.Fatal("different class accepted")}
 wrongClass.Store(false);if _,e=c.Me(ctx);e!=nil{t.Fatal("fresh link failed",e)}
 for _,ep:=range []string{"127.0.0.1:28864","8.8.8.8:28864",ip+":28780"}{bad:=cred;bad.Endpoint=ep;if _,e=newBoardLinkClient(bad,l);e==nil{t.Fatal("unsafe endpoint",ep)}}
}
func TestBoardLinkExpiredCert(t *testing.T){
 cert:=privateBoardTLS(t,"192.168.72.3",true);sum:=sha256.Sum256(cert.Certificate[0]);c:=Credential{"192.168.72.3:28864",hex.EncodeToString(sum[:]),strings.Repeat("a",48),strings.Repeat("b",64),"class-1","1반"}
 var n atomic.Int32;s:=httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){n.Add(1)}));s.TLS=&tls.Config{Certificates:[]tls.Certificate{cert}};s.StartTLS();defer s.Close()
 link:=&testBoardLink{server:s.Listener.Addr().String()};client,e:=newBoardLinkClient(c,link);if e!=nil{t.Fatal(e)};defer client.Close()
 if _,e=client.Me(context.Background());e==nil||n.Load()!=0{t.Fatal("expired cert accepted")}
}

func TestBoardLinkLostMutationReplyKeepsOriginalIntent(t *testing.T){
 const ip="192.168.72.3"
 cert:=privateBoardTLS(t,ip,false);sum:=sha256.Sum256(cert.Certificate[0])
 cred:=Credential{ip+":28864",hex.EncodeToString(sum[:]),strings.Repeat("a",48),strings.Repeat("b",64),"class-1","1반"}
 boot,room:=strings.Repeat("c",48),strings.Repeat("d",48)
 var calls atomic.Int32
 var revision atomic.Uint64
 var committed atomic.Bool
 var id atomic.Value
 s:=httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.Header.Get("Authorization")!="Bearer "+cred.Token||r.Header.Get("X-Hoja-Board-ID")!=cred.BoardID{http.Error(w,"denied",403);return}
  switch r.URL.Path{
  case "/board/v1/current":
   n:=revision.Add(1);var active any;if committed.Load(){active=map[string]string{"roomId":room}}
   _=json.NewEncoder(w).Encode(map[string]any{"kind":"board-current-v1","p5Boot":boot,"revision":n,"expectedRevision":n,"controlReady":true,"admissionOpen":true,"room":active,"rooms":[]any{},"pending":[]any{}})
  case "/board/v1/rooms/open":
   var q Open;if r.Method!="POST"||r.Header.Get("X-Hoja-P5-Boot")!=boot||json.NewDecoder(r.Body).Decode(&q)!=nil||!hexN(q.CommandID,48){http.Error(w,"bad",400);return}
   calls.Add(1);id.Store(q.CommandID);committed.Store(true)
   // Simulate loss of cable after commit but before the HTTP response.
   h,ok:=w.(http.Hijacker);if !ok{http.Error(w,"test unavailable",500);return};conn,_,e:=h.Hijack();if e==nil{_ = conn.Close()}
  case "/board/v1/receipt":
   var q struct{CommandID string `json:"commandId"`};if json.NewDecoder(r.Body).Decode(&q)!=nil||!committed.Load()||q.CommandID!=id.Load(){http.Error(w,"bad",400);return}
   _=json.NewEncoder(w).Encode(ReceiptState{P5Boot:boot,CommandID:q.CommandID,State:"committed",RoomID:room,Action:"open"})
  default:http.NotFound(w,r)
  }
 }));s.TLS=&tls.Config{Certificates:[]tls.Certificate{cert}};s.StartTLS();defer s.Close()
 link:=&testBoardLink{server:s.Listener.Addr().String()};c,e:=newBoardLinkClient(cred,link);if e!=nil{t.Fatal(e)};defer c.Close()
 j:=&memoryJournal{};m,e:=newManager(c,j);if e!=nil{t.Fatal(e)}
 ctx:=context.Background()
 if _,e=m.OpenRoom(ctx,22,90000);e==nil||j.i==nil||calls.Load()!=1{t.Fatal("lost reply failed to retain intent",e)}
 first:=j.i.id();if first!=id.Load(){t.Fatal("wrong persisted command")}
 link.offline.Store(true)
 if _,e=m.Refresh(ctx);e==nil||j.i==nil{t.Fatal("offline discarded intent")}
 if _,e=m.OpenRoom(ctx,22,90000);e==nil||calls.Load()!=1{t.Fatal("second mutation allowed")}
 link.offline.Store(false)
 // Restart manager with same journal and unchanged board credential.
 m,e=newManager(c,j);if e!=nil{t.Fatal(e)}
 state,e:=m.Refresh(ctx);if e!=nil||state.Unresolved||j.i!=nil||calls.Load()!=1||id.Load()!=first{t.Fatal("committed command was not reconciled",e)}
}
