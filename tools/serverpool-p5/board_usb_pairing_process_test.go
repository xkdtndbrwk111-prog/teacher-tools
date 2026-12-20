package main
import(
 "bytes";"crypto/ecdsa";"crypto/elliptic";"crypto/rand";"crypto/tls";"crypto/x509";"crypto/x509/pkix";"encoding/json";"encoding/pem"
 "io";"math/big";"net";"net/http";"net/netip";"os";"os/exec";"path/filepath";"strings";"testing";"time"
)

// Process e2e: the real P5 binary with the phone's dual/usb-loopback board
// config. Board side over 127.0.0.1:28866 (what the ADB forward reaches),
// phone side over the loopback admin API. Set HOJA_P5_PROCESS_BIN.
func TestUSBPairingP5Process(t *testing.T){
 bin:=os.Getenv("HOJA_P5_PROCESS_BIN");if bin==""{t.Skip("HOJA_P5_PROCESS_BIN not set")}
 addrs,e:=net.InterfaceAddrs();if e!=nil{t.Fatal(e)};ip:=""
 for _,a:=range addrs{p,e:=netip.ParsePrefix(a.String());if e==nil&&p.Addr().Is4()&&p.Addr().IsPrivate(){ip=p.Addr().String();break}}
 if ip==""{t.Skip("private runner IP unavailable")}
 dir:=t.TempDir();write:=func(name string,data []byte)string{p:=filepath.Join(dir,name);if e:=os.WriteFile(p,data,0600);e!=nil{t.Fatal(e)};return p}
 k,_:=ecdsa.GenerateKey(elliptic.P256(),rand.Reader)
 tpl:=&x509.Certificate{SerialNumber:big.NewInt(1),Subject:pkix.Name{CommonName:"synthetic"},NotBefore:time.Now().Add(-time.Hour),NotAfter:time.Now().Add(24*time.Hour),IPAddresses:[]net.IP{net.ParseIP(ip)},KeyUsage:x509.KeyUsageDigitalSignature,ExtKeyUsage:[]x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
 der,e:=x509.CreateCertificate(rand.Reader,tpl,tpl,&k.PublicKey,k);if e!=nil{t.Fatal(e)}
 kd,_:=x509.MarshalPKCS8PrivateKey(k)
 cp:=write("cert.pem",pem.EncodeToMemory(&pem.Block{Type:"CERTIFICATE",Bytes:der}));kp:=write("key.pem",pem.EncodeToMemory(&pem.Block{Type:"PRIVATE KEY",Bytes:kd}))
 adminToken:=strings.Repeat("a",64);logical:=ip+":28864"
 enc:=func(v any)[]byte{b,_:=json.Marshal(v);return b}
 cfg:=write("main.json",enc(map[string]any{"adminToken":adminToken,"allowLoopback":true,"servers":map[string]any{"synthetic":map[string]any{"network":"local","capacity":2,"qualified":false,"externalUsed":0,"games":map[string]int{"puzzle-bubble":2}}}}))
 board:=write("board.json",enc(map[string]any{"bind":logical,"cert":cp,"key":kp,"usbLoopback":true,"dualTransport":true}))
 ln,_:=net.Listen("tcp4","127.0.0.1:0");endpoint:=ln.Addr().String();ln.Close()
 cmd:=exec.Command(bin,"-listen",endpoint,"-config",cfg,"-state",filepath.Join(dir,"state.json"),"-board-config",board)
 var log bytes.Buffer;cmd.Stdout=&log;cmd.Stderr=&log
 if e=cmd.Start();e!=nil{t.Fatal(e)};defer func(){_ = cmd.Process.Kill();_ = cmd.Wait()}()
 for until:=time.Now().Add(10*time.Second);;{
  c1,e1:=net.DialTimeout("tcp4",endpoint,200*time.Millisecond);c2,e2:=net.DialTimeout("tcp4","127.0.0.1:28866",200*time.Millisecond)
  if c1!=nil{c1.Close()};if c2!=nil{c2.Close()};if e1==nil&&e2==nil{break}
  if time.Now().After(until){t.Fatal("P5 did not start: ",log.String())};time.Sleep(50*time.Millisecond)
 }
 hc:=&http.Client{Timeout:3*time.Second,Transport:&http.Transport{Proxy:nil,TLSClientConfig:&tls.Config{InsecureSkipVerify:true}}} // synthetic self-signed
 boardCall:=func(addr,method,path,body string,hdr map[string]string)(int,string){
  t.Helper();q,_:=http.NewRequest(method,"https://"+addr+path,strings.NewReader(body));q.Host=logical
  if body!=""{q.Header.Set("Content-Type","application/json")};for k,v:=range hdr{q.Header.Set(k,v)}
  r,e:=hc.Do(q);if e!=nil{t.Fatal(e)};defer r.Body.Close();raw,_:=io.ReadAll(r.Body);return r.StatusCode,strings.TrimSpace(string(raw))
 }
 usb:=func(method,path,body string)(int,string){return boardCall("127.0.0.1:28866",method,path,body,nil)}
 admin:=func(path,body string)(int,string){
  t.Helper();q,_:=http.NewRequest("POST","http://"+endpoint+path,strings.NewReader(body));q.Header.Set("Authorization","Bearer "+adminToken);q.Header.Set("Content-Type","application/json")
  r,e:=(&http.Client{Timeout:3*time.Second,Transport:&http.Transport{Proxy:nil}}).Do(q);if e!=nil{t.Fatal(e)};defer r.Body.Close();raw,_:=io.ReadAll(r.Body);return r.StatusCode,strings.TrimSpace(string(raw))
 }
 type reqOut struct{RequestID,Claim,State string}
 request:=func(board string)reqOut{t.Helper();st,b:=usb("POST","/board/v1/pair/usb-request",`{"boardId":"`+board+`"}`);if st!=200{t.Fatal("usb-request",st,b)};var o reqOut;_ = json.Unmarshal([]byte(b),&o);return o}
 state:=func(id string)string{_,b:=usb("GET","/board/v1/pair/usb-request/"+id,"");return b}
 A,C:=strings.Repeat("a",48),strings.Repeat("c",48)
 // The Wi-Fi LAN listener never routes it.
 if st,_:=boardCall(logical,"POST","/board/v1/pair/usb-request",`{"boardId":"`+A+`"}`,nil);st!=403{t.Fatal("LAN listener routed usb-request",st)}
 attest:=func(id string)(int,string){return admin("/v1/board/pair/usb-attest",`{"requestId":"`+id+`"}`)}
 approveBody:=func(id string,replace bool)string{r:="false";if replace{r="true"};return `{"requestId":"`+id+`","classId":"win-field-20261216a","classLabel":"Windows 시험 학급","replace":`+r+`}`}
 // Unattested: cannot be approved, does not block a new request (replaced).
 r0:=request(C)
 if st,b:=admin("/v1/board/pair/usb-approve",approveBody(r0.RequestID,false));st!=409||b!=`{"error":"pairing unavailable"}`{t.Fatal("unattested approved",st,b)}
 r1:=request(A)
 if s:=state(r0.RequestID);s!=`{"state":"expired"}`{t.Fatal("replaced unattested request",s)}
 if st,b:=attest(r0.RequestID);st!=409{t.Fatal("attest of a replaced id",st,b)}
 if st,b:=attest(strings.Repeat("9",48));st!=409{t.Fatal("attest of an unknown id",st,b)}
 if st,b:=attest(r1.RequestID);st!=200{t.Fatal("attest",st,b)}
 // Attested -> busy -> reject -> rejected, no claim.
 if st,b:=usb("POST","/board/v1/pair/usb-request",`{"boardId":"`+C+`"}`);st!=409||b!="pairing busy"{t.Fatal("second request",st,b)}
 if st,b:=admin("/v1/board/pair/pending","{}");st!=200||!strings.Contains(b,`"origin":"usb-loopback"`)||!strings.Contains(b,r1.RequestID){t.Fatal("pending",st,b)}
 if st,b:=admin("/v1/board/pair/usb-reject",`{"requestId":"`+r1.RequestID+`"}`);st!=200{t.Fatal(st,b)}
 if s:=state(r1.RequestID);s!=`{"state":"rejected"}`{t.Fatal(s)}
 if st,_:=usb("POST","/board/v1/pair/claim",`{"requestId":"`+r1.RequestID+`","claim":"`+r1.Claim+`"}`);st!=403{t.Fatal("claim after reject",st)}
 // Request -> approve -> claim -> me.
 r2:=request(A);if st,b:=attest(r2.RequestID);st!=200{t.Fatal(st,b)}
 if s:=state(r2.RequestID);s!=`{"state":"waiting-phone"}`{t.Fatal(s)}
 if st,b:=admin("/v1/board/pair/usb-approve",`{"requestId":"`+r2.RequestID+`","classId":"win-field-20261216a","classLabel":"Windows 시험 학급","replace":false}`);st!=200{t.Fatal(st,b)}
 if s:=state(r2.RequestID);s!=`{"state":"approved"}`{t.Fatal(s)}
 st,b:=usb("POST","/board/v1/pair/claim",`{"requestId":"`+r2.RequestID+`","claim":"`+r2.Claim+`"}`);if st!=200{t.Fatal("claim",st,b)}
 var tok struct{Token string};_ = json.Unmarshal([]byte(b),&tok)
 me:=func(id,token string)int{st,_:=boardCall("127.0.0.1:28866","GET","/board/v1/me","",map[string]string{"Authorization":"Bearer "+token,"X-Hoja-Board-ID":id});return st}
 if me(A,tok.Token)!=200{t.Fatal("paired board")}
 // New PC for the same class: without replace A11-P01 body; with replace the old board is revoked.
 r3:=request(C);if st,b:=attest(r3.RequestID);st!=200{t.Fatal(st,b)}
 if st,b:=admin("/v1/board/pair/usb-approve",`{"requestId":"`+r3.RequestID+`","classId":"win-field-20261216a","classLabel":"Windows 시험 학급","replace":false}`);st!=409||b!=`{"error":"revoke existing binding before changing class"}`{t.Fatal(st,b)}
 if me(A,tok.Token)!=200{t.Fatal("old board lost without replace")}
 if st,b:=admin("/v1/board/pair/usb-approve",`{"requestId":"`+r3.RequestID+`","classId":"win-field-20261216a","classLabel":"Windows 시험 학급","replace":true}`);st!=200{t.Fatal(st,b)}
 if me(A,tok.Token)!=403{t.Fatal("old board survived replace")}
 st,b=usb("POST","/board/v1/pair/claim",`{"requestId":"`+r3.RequestID+`","claim":"`+r3.Claim+`"}`);if st!=200{t.Fatal("replace claim",st,b)}
 _ = json.Unmarshal([]byte(b),&tok);if me(C,tok.Token)!=200{t.Fatal("new board")}
 // Expiry and unsettled rooms: unit tests (no 2 min wait in a process test).
 t.Log("PASS USB pairing process e2e: LAN refuses, unattested not approvable and replaced, attest, busy, reject, approve+claim, replace")
}
