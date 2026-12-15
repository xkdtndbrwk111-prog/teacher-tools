package main
import (
 "crypto/ecdsa";"crypto/elliptic";"crypto/rand";"crypto/sha256";"crypto/tls";"crypto/x509"
 "encoding/hex";"encoding/json";"fmt";"math/big";"net";"net/http";"net/http/httptest"
 "os";"os/exec";"strings";"sync";"testing";"time"
)
// Portable client contract fixture, NOT P5 or ADB. No real accounts or data.
func TestUSBClientPortable(t *testing.T){
 key,e:=ecdsa.GenerateKey(elliptic.P256(),rand.Reader);if e!=nil{t.Fatal(e)}
 now:=time.Now();cert:=x509.Certificate{SerialNumber:big.NewInt(1),NotBefore:now.Add(-time.Hour),NotAfter:now.Add(time.Hour),IPAddresses:[]net.IP{net.ParseIP("192.168.1.2")},KeyUsage:x509.KeyUsageDigitalSignature|x509.KeyUsageCertSign,ExtKeyUsage:[]x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},BasicConstraintsValid:true,IsCA:true}
 der,e:=x509.CreateCertificate(rand.Reader,&cert,&cert,&key.PublicKey,key);if e!=nil{t.Fatal(e)}
 var mu sync.Mutex;var board string;stage:=0;health:=0;token:=strings.Repeat("b",64);rid:=strings.Repeat("c",48);claim:=strings.Repeat("d",64)
 srv:=httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  mu.Lock();defer mu.Unlock()
  if r.Host!="192.168.1.2:28864"{t.Error("unexpected logical host");w.WriteHeader(403);return}
  auth:=board!=""&&r.Header.Get("X-Hoja-Board-ID")==board&&r.Header.Get("Authorization")=="Bearer "+token
  var q map[string]string
  reply:=func(v any){w.Header().Set("Content-Type","application/json");_ = json.NewEncoder(w).Encode(v)}
  switch r.Method+" "+r.URL.Path{
  case "GET /board/v1/me":
   if !auth{w.WriteHeader(403);return};reply(map[string]string{"boardId":board,"classId":"field-class"})
  case "POST /board/v1/pair/request":
   if stage!=0||json.NewDecoder(r.Body).Decode(&q)!=nil||q["code"]!="12345678"||len(q["boardId"])!=48{w.WriteHeader(403);return}
   board=q["boardId"];stage=1;reply(map[string]string{"requestId":rid,"claim":claim})
  case "POST /board/v1/pair/claim":
   if stage!=1||json.NewDecoder(r.Body).Decode(&q)!=nil||q["requestId"]!=rid||q["claim"]!=claim{w.WriteHeader(403);return}
   stage=2;reply(map[string]string{"boardId":board,"classId":"field-class","token":token})
  case "GET /board/v1/transport/state":
   if stage!=2||!auth{w.WriteHeader(403);return}
   health++;reply(map[string]any{"p5Boot":strings.Repeat("e",48),"fence":map[string]any{"epoch":0,"path":"","boot":"","requestId":""}})
  default:t.Error("unexpected route");w.WriteHeader(404)
  }
 }))
 srv.TLS=&tls.Config{Certificates:[]tls.Certificate{{Certificate:[][]byte{der},PrivateKey:key}},MinVersion:tls.VersionTLS12}
 srv.StartTLS();defer srv.Close()
 port:=srv.Listener.Addr().(*net.TCPAddr).Port
 h:=sha256.Sum256(der);pin:=hex.EncodeToString(h[:])
 dir:=os.Getenv("HOJA_PROBE_DIR");if dir==""{t.Fatal("missing probe dir")}
 py:=os.Getenv("HOJA_PYTHON");if py==""{py="python"}
 run:=func(want int,mark string,args ...string){t.Helper()
  cmd:=exec.Command(py,append([]string{dir+"/HOJA_USB_Probe_V1.py","--port",fmt.Sprint(port)},args...)...)
  out,e:=cmd.CombinedOutput();rc:=0;if e!=nil{if x,ok:=e.(*exec.ExitError);ok{rc=x.ExitCode()}else{t.Fatal(e)}}
  if rc!=want||!strings.Contains(string(out),mark){t.Fatalf("probe rc=%d want=%d output=%s",rc,want,out)}
 }
 run(0,"TRANSPORT ONLY")
 run(3,"PIN FAIL","--ip","192.168.1.2","--pin",strings.Repeat("0",64))
 run(4,"VERIFIED HTTPS FAIL","--ip","192.168.1.3","--pin",pin)
 run(0,"P5 REACHABILITY PASS","--ip","192.168.1.2","--pin",pin)
 script:=fmt.Sprintf("import sys;sys.path.insert(0,%q);from HOJA_USB_Health_Memory import Client,session;session(Client(%d,'192.168.1.2',%q),lambda:'12345678',lambda:True,print,samples=3,interval=.05)",dir,port,pin)
 out,e:=exec.Command(py,"-c",script).CombinedOutput()
 if e!=nil||!strings.Contains(string(out),"HEALTH 3/3 HTTP 200"){t.Fatalf("fixture client failed: %v",e)}
 mu.Lock();defer mu.Unlock();if health!=3||stage!=2{t.Fatal("unexpected fixture state")}
 t.Log("portable TLS/client contract PASS; fixture only, NOT actual P5/USB")
}
