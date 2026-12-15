package main

import (
 "crypto/ecdsa"
 "crypto/elliptic"
 "crypto/rand"
 "crypto/sha256"
 "crypto/tls"
 "crypto/x509"
 "encoding/hex"
 "fmt"
 "math/big"
 "net"
 "net/http"
 "os"
 "os/exec"
 "strings"
 "testing"
 "time"
)

// Test uses real frozen P5 handlers, TLS loopback listener, and pairing/state
// methods. No device, actual ADB, cloud, LAN bind or production state.
func TestOfflineUSBProbeAndMemoryHealth(t *testing.T) {
 m,_,_:=fixtureMain(t)
 key,e:=ecdsa.GenerateKey(elliptic.P256(),rand.Reader);if e!=nil{t.Fatal(e)}
 now:=time.Now()
 tmpl:=x509.Certificate{SerialNumber:big.NewInt(1),NotBefore:now.Add(-time.Hour),NotAfter:now.Add(time.Hour),IPAddresses:[]net.IP{net.ParseIP("192.168.1.2")},KeyUsage:x509.KeyUsageDigitalSignature|x509.KeyUsageCertSign,ExtKeyUsage:[]x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},BasicConstraintsValid:true,IsCA:true}
 der,e:=x509.CreateCertificate(rand.Reader,&tmpl,&tmpl,&key.PublicKey,key);if e!=nil{t.Fatal(e)}
 s:=&boardService{m:m,cfg:boardConfig{Bind:"192.168.1.2:28864",USBLoopback:true,DualTransport:true},clients:make(chan struct{},16),srv:&http.Server{TLSConfig:&tls.Config{Certificates:[]tls.Certificate{{Certificate:[][]byte{der},PrivateKey:key}},MinVersion:tls.VersionTLS12}}}
 if e=s.openUSBBoard();e!=nil{t.Fatal(e)}
 defer s.close()
 go s.usbSrv.ServeTLS(s.usbLn,"","")
 pin:=sha256.Sum256(der);p:=hex.EncodeToString(pin[:])
 py:=os.Getenv("HOJA_PYTHON");if py==""{py="python"}
 dir:=os.Getenv("HOJA_PROBE_DIR");if dir==""{t.Fatal("missing probe dir")}
 run:=func(want int, marker string,args ...string) {
  t.Helper()
  cmd:=exec.Command(py,append([]string{dir+"/HOJA_USB_Probe_V1.py","--port","28866"},args...)...)
  out,e:=cmd.CombinedOutput();rc:=0;if e!=nil{if ee,ok:=e.(*exec.ExitError);ok{rc=ee.ExitCode()}else{t.Fatal(e)}}
  if rc!=want||!strings.Contains(string(out),marker){t.Fatalf("probe rc=%d expected=%d output=%s",rc,want,out)}
 }
 run(0,"TRANSPORT ONLY")
 run(3,"PIN FAIL","--ip","192.168.1.2","--pin",strings.Repeat("0",64))
 run(4,"VERIFIED HTTPS FAIL","--ip","192.168.1.3","--pin",p)
 run(0,"P5 REACHABILITY PASS","--ip","192.168.1.2","--pin",p)
 code,e:=m.startBoardPairing("field-class","Test Class");if e!=nil{t.Fatal(e)}
 // Test-only auto approval invokes the actual local admin method in fixture.
 // The physical diagnostic requires manual local teacher approval.
 done:=make(chan struct{});defer close(done)
 go func(){tick:=time.NewTicker(10*time.Millisecond);defer tick.Stop();for{select{case <-done:return;case <-tick.C:
  m.mu.RLock();q:=m.pairing;var rid,id string;if q!=nil{rid,id=q.RequestID,q.BoardID};m.mu.RUnlock()
  if rid!=""&&id!=""{_ = m.approveBoardPairing(rid,id,"field-class")}
 }}}()
 script:=fmt.Sprintf("import sys,time;sys.path.insert(0,%q);from HOJA_USB_Health_Memory import Client,session;session(Client(28866,'192.168.1.2',%q),lambda:%q,lambda:(time.sleep(.5) or True),print,samples=3,interval=.05)",dir,p,code)
 out,e:=exec.Command(py,"-c",script).CombinedOutput()
 if e!=nil||!strings.Contains(string(out),"HEALTH 3/3 HTTP 200")||!strings.Contains(string(out),"USB AUTHENTICATED HEALTH PASS"){t.Fatalf("memory health failed: %v",e)}
 t.Log("real P5 handler: discovery, wrong pin, wrong SAN, expected 403, approved claim, identity, 3 health reads PASS")
}
