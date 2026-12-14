package main
import("context";"crypto/ecdsa";"crypto/elliptic";"crypto/rand";"crypto/tls";"crypto/x509";"math/big";"net";"net/http";"strings";"testing";"time")
func TestUSBBoardLoopbackTLSIsolation(t *testing.T){
 m,_,_:=fixtureMain(t)
 key,e:=ecdsa.GenerateKey(elliptic.P256(),rand.Reader);if e!=nil{t.Fatal(e)}
 now:=time.Now();tmpl:=x509.Certificate{SerialNumber:big.NewInt(1),NotBefore:now.Add(-time.Hour),NotAfter:now.Add(time.Hour),IPAddresses:[]net.IP{net.ParseIP("192.168.1.2")},KeyUsage:x509.KeyUsageDigitalSignature,ExtKeyUsage:[]x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},BasicConstraintsValid:true,IsCA:true}
 der,e:=x509.CreateCertificate(rand.Reader,&tmpl,&tmpl,&key.PublicKey,key);if e!=nil{t.Fatal(e)}
 cert,e:=x509.ParseCertificate(der);if e!=nil{t.Fatal(e)}
 s:=&boardService{m:m,cfg:boardConfig{Bind:"192.168.1.2:28864"},clients:make(chan struct{},16),srv:&http.Server{TLSConfig:&tls.Config{Certificates:[]tls.Certificate{{Certificate:[][]byte{der},PrivateKey:key}},MinVersion:tls.VersionTLS12}}}
 defer s.close()
 if e=s.openUSBBoard();e==nil{t.Fatal("disabled USB enabled")}
 s.cfg.USBLoopback=true;if e=s.openUSBBoard();e!=nil{t.Fatal(e)}
 if s.usbLn.Addr().String()!=usbBoardBind{t.Fatal("non-loopback bind")}
 if e=s.openUSBBoard();e==nil{t.Fatal("duplicate listener")}
 go s.usbSrv.ServeTLS(s.usbLn,"","")
 roots:=x509.NewCertPool();roots.AddCert(cert)
 tr:=&http.Transport{Proxy:nil,DisableKeepAlives:true,TLSClientConfig:&tls.Config{RootCAs:roots,ServerName:"192.168.1.2",MinVersion:tls.VersionTLS12},DialContext:func(ctx context.Context,network,address string)(net.Conn,error){if address!="192.168.1.2:28864"{t.Error("logical endpoint changed")};return (&net.Dialer{}).DialContext(ctx,"tcp4",usbBoardBind)}}
 c:=&http.Client{Transport:tr,Timeout:3*time.Second};defer tr.CloseIdleConnections()
 call:=func(path,host,origin string,want int){t.Helper();q,e:=http.NewRequest("GET","https://192.168.1.2:28864"+path,nil);if e!=nil{t.Fatal(e)};q.Host=host;if origin!=""{q.Header.Set("Origin",origin)};q.Header.Set("Authorization","Bearer "+strings.Repeat("a",64));q.Header.Set("X-Hoja-Board-ID",strings.Repeat("b",48));resp,e:=c.Do(q);if e!=nil{t.Fatal(e)};defer resp.Body.Close();if resp.StatusCode!=want{t.Fatal(path,resp.StatusCode,want)}}
 call("/board/v1/me","192.168.1.2:28864","",403)
 call("/v1/snapshot","192.168.1.2:28864","",404)
 call("/board/v1/me","127.0.0.1:28866","",403)
 call("/board/v1/me","192.168.1.2:28864","https://example.test",403)
}
