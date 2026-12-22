package main
import("crypto/ecdsa";"crypto/elliptic";"crypto/rand";"crypto/x509";"encoding/pem";"math/big";"net";"os";"path/filepath";"testing";"time")
// Field 2026-12-22: the phone's Wi-Fi address changed (DHCP) after provisioning. The board keeps
// the provisioned logical endpoint (cert IP SAN, pinned) over USB; no LAN listener is opened.
func TestUSBOnlyBoardSkipsLANListener(t *testing.T){
 if _,e:=decodeBoardConfig([]byte(`{"bind":"192.0.2.10:28864","cert":"c","key":"k","usbOnly":true}`));e==nil{t.Fatal("usbOnly without USB loopback accepted")}
 if _,e:=decodeBoardConfig([]byte(`{"bind":"10.255.254.10:28864","cert":"c","key":"k","usbLoopback":true,"usbOnly":true}`));e!=nil{t.Fatal(e)}
 m,_,_:=fixtureMain(t)
 key,e:=ecdsa.GenerateKey(elliptic.P256(),rand.Reader);if e!=nil{t.Fatal(e)}
 now:=time.Now();logical:="10.255.254.10" // private, never assigned to this host
 tmpl:=x509.Certificate{SerialNumber:big.NewInt(2),NotBefore:now.Add(-time.Hour),NotAfter:now.Add(time.Hour),IPAddresses:[]net.IP{net.ParseIP(logical)},KeyUsage:x509.KeyUsageDigitalSignature,ExtKeyUsage:[]x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},BasicConstraintsValid:true,IsCA:true}
 der,e:=x509.CreateCertificate(rand.Reader,&tmpl,&tmpl,&key.PublicKey,key);if e!=nil{t.Fatal(e)}
 kd,e:=x509.MarshalPKCS8PrivateKey(key);if e!=nil{t.Fatal(e)}
 dir:=t.TempDir();cp,kp:=filepath.Join(dir,"cert.pem"),filepath.Join(dir,"key.pem")
 if os.WriteFile(cp,pem.EncodeToMemory(&pem.Block{Type:"CERTIFICATE",Bytes:der}),0600)!=nil||os.WriteFile(kp,pem.EncodeToMemory(&pem.Block{Type:"PRIVATE KEY",Bytes:kd}),0600)!=nil{t.Fatal("write")}
 write:=func(name,body string)string{p:=filepath.Join(dir,name);if os.WriteFile(p,[]byte(body),0600)!=nil{t.Fatal("write")};return p}
 esc:=func(p string)string{return filepath.ToSlash(p)}
 // Without usbOnly the unassigned logical address cannot be bound: the field failure.
 if _,e:=openBoard(m,write("lan.json",`{"bind":"`+logical+`:28864","cert":"`+esc(cp)+`","key":"`+esc(kp)+`"}`));e==nil{t.Fatal("bound an address this host does not have")}
 s,e:=openBoard(m,write("usb.json",`{"bind":"`+logical+`:28864","cert":"`+esc(cp)+`","key":"`+esc(kp)+`","usbLoopback":true,"usbOnly":true}`))
 if e!=nil{t.Fatal(e)}
 defer s.close()
 if s.ln!=nil{t.Fatal("LAN listener opened in USB-only mode")}
 if s.usbLn==nil||s.usbLn.Addr().String()!=usbBoardBind{t.Fatal("USB loopback listener missing")}
 // Identity is still checked against the logical endpoint: a wrong SAN is refused.
 if _,e:=openBoard(m,write("bad.json",`{"bind":"10.255.254.11:28864","cert":"`+esc(cp)+`","key":"`+esc(kp)+`","usbLoopback":true,"usbOnly":true}`));e==nil{t.Fatal("SAN mismatch accepted in USB-only mode")}
}
