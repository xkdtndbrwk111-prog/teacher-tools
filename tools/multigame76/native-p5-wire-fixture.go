// TEST ONLY: in-memory P5 board wire fixture. Not P5 or a game host.
package main
import("crypto/ecdsa";"crypto/elliptic";"crypto/rand";"crypto/sha256";"crypto/tls";"crypto/x509";"encoding/hex";"encoding/json";"fmt";"math/big";"net";"net/http";"net/netip";"os";"sync";"time")
func token(n int)string{b:=make([]byte,n);if _,e:=rand.Read(b);e!=nil{panic(e)};return hex.EncodeToString(b)}
func localIP()net.IP{addrs,_:=net.InterfaceAddrs();for _,a:=range addrs{ip,_,e:=net.ParseCIDR(a.String());if e!=nil{continue};v,ok:=netip.AddrFromSlice(ip.To4());if ok&&v.Is4()&&v.IsPrivate(){return ip.To4()}};panic("private test IPv4 required")}
func main(){
 if len(os.Args)!=2{os.Exit(2)};info:=os.Args[1];ip:=localIP();key,e:=ecdsa.GenerateKey(elliptic.P256(),rand.Reader);if e!=nil{panic(e)}
 tmpl:=x509.Certificate{SerialNumber:big.NewInt(1),NotBefore:time.Now().Add(-time.Minute),NotAfter:time.Now().Add(time.Hour),IPAddresses:[]net.IP{ip},KeyUsage:x509.KeyUsageDigitalSignature,ExtKeyUsage:[]x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
 der,e:=x509.CreateCertificate(rand.Reader,&tmpl,&tmpl,&key.PublicKey,key);if e!=nil{panic(e)};sum:=sha256.Sum256(der)
 ln,e:=net.Listen("tcp",net.JoinHostPort(ip.String(),"0"));if e!=nil{panic(e)};defer ln.Close()
 ep:=ln.Addr().String();boot,rid,session,entry,requestID,claim,boardToken:=token(24),token(24),token(24),token(24),token(24),token(32),token(32)
 const code="12734856";const classID="class-1";const label="시험 1반"
 var mu sync.Mutex;var board string;var paired,ready bool;phase:="";rev,mutation:=uint64(0),uint64(1);receipts:=map[string]map[string]any{}
 handler:=http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  mu.Lock();defer mu.Unlock();w.Header().Set("Content-Type","application/json");w.Header().Set("Cache-Control","no-store")
  reply:=func(v any){_ = json.NewEncoder(w).Encode(v)};deny:=func(){http.Error(w,"fixture rejected",403)}
  var q map[string]any;if r.Method=="POST"{if json.NewDecoder(http.MaxBytesReader(w,r.Body,4096)).Decode(&q)!=nil{deny();return}}
  switch r.URL.Path{
  case "/board/v1/pair/request":if paired||q["code"]!=code{deny();return};board,_=q["boardId"].(string);if len(board)!=48{deny();return};reply(map[string]any{"requestId":requestID,"claim":claim});return
  case "/board/v1/pair/claim":if paired||q["requestId"]!=requestID||q["claim"]!=claim{deny();return};if _,e:=os.Stat(info+".approved");e!=nil{deny();return};paired=true;reply(map[string]any{"boardId":board,"classId":classID,"classLabel":label,"token":boardToken});return
  }
  if !paired||r.Header.Get("Authorization")!="Bearer "+boardToken||r.Header.Get("X-Hoja-Board-ID")!=board{deny();return}
  switch r.URL.Path{
  case "/board/v1/me":reply(map[string]any{"boardId":board,"classId":classID,"classLabel":label})
  case "/board/v1/current":
   rev++;var room any
   if phase!=""{var joined,connected,liveStudents,remaining any;if phase!="reserved"{joined=2;connected=2};if phase=="playing"{remaining=87000;liveStudents=[]any{map[string]any{"number":1,"status":"alive","score":12,"connected":true},map[string]any{"number":2,"status":"out","score":3,"connected":true}}}
    room=map[string]any{"roomId":rid,"hostBoardId":board,"scope":"private","game":"puzzle-bubble","mode":"individual","durationMs":90000,"seats":25,"classes":[]any{map[string]any{"classId":classID,"boardId":board,"classLabel":label,"seats":25,"ready":ready}},"phase":phase,"available":true,"canStart":phase=="waiting"&&ready,"joined":joined,"connected":connected,"liveStudents":liveStudents,"remainingMs":remaining}}
   reply(map[string]any{"kind":"board-current-v1","p5Boot":boot,"revision":rev,"expectedRevision":mutation,"controlReady":true,"room":room,"rooms":[]any{},"pending":[]any{}})
  case "/board/v1/receipt":
   id,_:=q["commandId"].(string);if x,ok:=receipts[id];ok{reply(x)}else{reply(map[string]any{"p5Boot":boot,"commandId":id,"state":"missing"})}
  case "/board/v1/rooms/invitation":
   if phase!="waiting"&&phase!="playing"||q["roomId"]!=rid{deny();return};student:="http://"+net.JoinHostPort(ip.String(),"28862");reply(map[string]any{"roomId":rid,"classId":classID,"p5Boot":boot,"sessionId":session,"studentEndpoint":student,"entryToken":entry,"url":student+"/#entry="+entry,"rejoinOnly":phase=="playing"})
  case "/board/v1/rooms/open","/board/v1/rooms/setup","/board/v1/rooms/ready","/board/v1/rooms/start":
   id,_:=q["commandId"].(string);if len(id)!=48||r.Header.Get("X-Hoja-P5-Boot")!=boot||q["expectedRevision"]!=float64(mutation){deny();return}
   action:=r.URL.Path[len("/board/v1/rooms/"):]
   if action!="open"&&q["roomId"]!=rid{deny();return}
   switch action{case "open":if phase!=""||q["game"]!="puzzle-bubble"||q["scope"]!="private"||q["mode"]!="individual"||q["seats"]!=float64(25)||q["durationMs"]!=float64(90000){deny();return};phase="reserved"
   case "setup":if phase!="reserved"{deny();return};phase="waiting"
   case "ready":if phase!="waiting"{deny();return};ready=true
   case "start":if phase!="waiting"||!ready{deny();return};phase="playing"}
   mutation++;receipts[id]=map[string]any{"p5Boot":boot,"commandId":id,"state":"committed","roomId":rid,"action":action};out:=map[string]any{"commandId":id,"roomId":rid};if action!="open"{out["action"]=action};reply(out)
  default:deny()
  }
 })
 raw,_:=json.Marshal(map[string]string{"endpoint":ep,"pin":hex.EncodeToString(sum[:]),"code":code});if e=os.WriteFile(info,raw,0600);e!=nil{panic(e)}
 srv:=&http.Server{Handler:handler,ReadHeaderTimeout:3*time.Second,ReadTimeout:5*time.Second,WriteTimeout:5*time.Second,TLSConfig:&tls.Config{Certificates:[]tls.Certificate{{Certificate:[][]byte{der},PrivateKey:key}},MinVersion:tls.VersionTLS12}}
 fmt.Println("TEST_WIRE_FIXTURE_READY");if e=srv.ServeTLS(ln,"","");e!=nil{panic(e)}
}
