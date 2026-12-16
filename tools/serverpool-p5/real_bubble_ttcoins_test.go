package main

import (
 "bytes"
 "crypto/ecdsa"
 "crypto/elliptic"
 "crypto/rand"
 "crypto/sha256"
 "crypto/x509"
 "crypto/x509/pkix"
 "encoding/base64"
 "encoding/hex"
 "encoding/json"
 "encoding/pem"
 "fmt"
 "io"
 "math/big"
 "net"
 "net/http"
 "net/netip"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "testing"
 "time"
)

func TestRealBubbleTTCoins(t *testing.T){
 bin:=os.Getenv("HOJA_REAL_GAME");if bin==""{t.Skip("explicit real host binary required")}
 addresses,e:=net.InterfaceAddrs();if e!=nil{t.Fatal(e)}
 ip:="";for _,a:=range addresses{p,e:=netip.ParsePrefix(a.String());if e==nil&&p.Addr().Is4()&&p.Addr().IsPrivate(){ip=p.Addr().String();break}}
 if ip==""{t.Fatal("private runner IPv4 required")}
 port:=func()string{l,e:=net.Listen("tcp4",net.JoinHostPort(ip,"0"));if e!=nil{t.Fatal(e)};defer l.Close();return l.Addr().String()}
 student,control:=port(),port();for student==control{control=port()}
 dir:=t.TempDir();state:=filepath.Join(dir,"p5.json");resultDir:=filepath.Join(dir,"results")
 write:=func(p string,v any){b,e:=json.Marshal(v);if e!=nil{t.Fatal(e)};if e=os.WriteFile(p,b,0600);e!=nil{t.Fatal(e)}}
 k,e:=ecdsa.GenerateKey(elliptic.P256(),rand.Reader);if e!=nil{t.Fatal(e)}
 now:=time.Now();tmpl:=&x509.Certificate{SerialNumber:big.NewInt(1),Subject:pkix.Name{CommonName:"isolated CI"},NotBefore:now.Add(-time.Minute),NotAfter:now.Add(time.Hour),IPAddresses:[]net.IP{net.ParseIP(ip)},KeyUsage:x509.KeyUsageDigitalSignature,ExtKeyUsage:[]x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
 der,e:=x509.CreateCertificate(rand.Reader,tmpl,tmpl,&k.PublicKey,k);if e!=nil{t.Fatal(e)}
 kb,e:=x509.MarshalPKCS8PrivateKey(k);if e!=nil{t.Fatal(e)}
 certPath,keyPath:=filepath.Join(dir,"cert.pem"),filepath.Join(dir,"key.pem")
 if e=os.WriteFile(certPath,pem.EncodeToMemory(&pem.Block{Type:"CERTIFICATE",Bytes:der}),0600);e!=nil{t.Fatal(e)}
 if e=os.WriteFile(keyPath,pem.EncodeToMemory(&pem.Block{Type:"PRIVATE KEY",Bytes:kb}),0600);e!=nil{t.Fatal(e)}
 key:=make([]byte,32);secret:=make([]byte,32);if _,e=rand.Read(key);e!=nil{t.Fatal(e)};if _,e=rand.Read(secret);e!=nil{t.Fatal(e)}
 poolPath,controlPath:=filepath.Join(dir,"pool.json"),filepath.Join(dir,"control.json")
 poolSecret,controlSecret:=base64.StdEncoding.EncodeToString(secret),base64.StdEncoding.EncodeToString(key)
 write(poolPath,map[string]any{"id":"s1","network":"isolated","secret":poolSecret})
 write(controlPath,map[string]any{"bind":control,"cert":certPath,"key":keyPath,"controlSecret":controlSecret,"receiptDir":filepath.Join(dir,"receipts")})
 const seats=2
 cmd:=exec.Command(bin,"serve")
 cmd.Env=append(os.Environ(),"HOJA_STUDENT_BIND="+student,"HOJA_POOL_CONFIG="+poolPath,"HOJA_CONTROL_CONFIG="+controlPath,"HOJA_RESULT_DIR="+resultDir,"HOJA_HOST_SEATS=2","HOJA_HOST_GAME=puzzle-bubble","HOJA_HOCKEY_CLASS_POOL_CANDIDATE=","HOJA_EXTRA_POOL_CANDIDATE=","HOJA_REUSABLE_HOST_CANDIDATE=1")
 cmd.Stdout=io.Discard;cmd.Stderr=io.Discard
 if e=cmd.Start();e!=nil{t.Fatal(e)};defer func(){_ = cmd.Process.Kill();_ = cmd.Wait()}()
 pin:=sha256.Sum256(der);zero:=0
 cfg:=Config{AdminToken:strings.Repeat("A",32),Servers:map[string]Enrollment{"s1":{Secret:poolSecret,Network:"isolated",Capacity:seats,Qualified:true,Games:map[string]int{boundGame:seats},ExternalUsed:&zero,ControlEndpoint:control,ControlSecret:controlSecret,ControlPin:hex.EncodeToString(pin[:])}}}
 m,e:=openMain(state,cfg);if e!=nil{t.Fatal(e)}
 deadline:=time.Now().Add(25*time.Second)
 for{e=m.discover("s1",student);if e==nil{break};if time.Now().After(deadline){t.Fatal("host discovery",e)};time.Sleep(100*time.Millisecond)}
 room:=strings.Repeat("3",48)
 if e=m.reserveStudent(Room{ID:room,Server:"s1",Game:boundGame,Seats:seats},"match1",true);e!=nil{t.Fatal(e)}
 if _,e=m.controlSetup(room,json.RawMessage(`{"mode":"individual","classes":[{"label":"가상","capacity":2}],"durationMs":10000,"expected":2}`));e!=nil{t.Fatal("setup",e)}
 // Test-only signed control invitation, deliberately bypasses the P5 public
 // invitation denial. Not a student admission implementation.
 inv,e:=m.callGameControl("s1",room,"invitations",json.RawMessage(`{}`),"");if e!=nil||inv.Status!="ok"{t.Fatal("fixture invitation",e)}
 var v struct{Classes []struct{EntryToken string `json:"entryToken"`} `json:"classes"`}
 if json.Unmarshal(inv.Payload,&v)!=nil||len(v.Classes)!=1||v.Classes[0].EntryToken==""{t.Fatal("invalid invitation")}
 client:=&http.Client{Transport:&http.Transport{Proxy:nil},Timeout:3*time.Second}
 for i:=1;i<=seats;i++{b,_:=json.Marshal(map[string]any{"entryToken":v.Classes[0].EntryToken,"number":i,"name":fmt.Sprintf("가상%d",i)});resp,e:=client.Post("http://"+student+"/api/join","application/json",bytes.NewReader(b));if e!=nil{t.Fatal(e)};resp.Body.Close();if resp.StatusCode!=200{t.Fatal("join",resp.StatusCode)}}
 body:=json.RawMessage(`{"delayMs":0}`)
 if _,e=m.controlPrepare(room,body);e==nil{t.Fatal("unpaid real start")}
 l:=ledgerFixture{t.TempDir()};var ok map[string]any;l.call(t,"init",map[string]any{"n":seats,"fee":3,"matchId":"match1"},&ok)
 pay:=l.proof(t,"charge",nil);importLedgerPayment(t,m,room,pay);l.balance(t,2,37,37,2,0)
 raw,e:=m.controlPrepare(room,body);if e!=nil{t.Fatal("real prepare",e,string(raw))}
 if !m.data.Rooms[room].Active{t.Fatal("real start not recorded")}
 // Reopen P5 state while actual host continues; do not resend prepare.
 m,e=openMain(state,cfg);if e!=nil{t.Fatal(e)}
 if e=m.discover("s1",student);e!=nil{t.Fatal(e)}
 deadline=time.Now().Add(45*time.Second)
 var rid,digest string
 for time.Now().Before(deadline){
  if e=m.discover("s1",student);e!=nil{t.Fatal(e)}
  m.recoverServerResults("s1")
  r:=m.data.Rooms[room];if r.ResultID!=""{rid=r.ResultID;digest=r.ResultDigest;break}
  time.Sleep(250*time.Millisecond)
 }
 if rid==""||digest==""{t.Fatal("actual host result missing")}
 stored:=m.data.Results[rid]
 if stored.Acked||!m.data.Rooms[room].Quarantined||m.eligibleLocked("s1"){t.Fatal("unsettled real result released")}
 end:=l.proof(t,"settle",map[string]any{"outcome":"normal"})
 if end.State!="settled"||end.TxID!=pay.TxID||end.MatchID!=pay.MatchID{t.Fatal("settlement mismatch")}
 if e=m.confirmStudentSettlement(room,studentSettlement{MatchID:end.MatchID,ResultID:rid,ResultDigest:digest,ReceiptID:end.ReceiptID,Status:end.State},true);e!=nil{t.Fatal(e)}
 if e=m.ackRecoveredResult("s1",room,rid);e!=nil{t.Fatal("actual ACK",e)}
 if !m.data.Results[rid].Acked||!m.eligibleLocked("s1"){t.Fatal("actual result not released")}
 if e=m.ackRecoveredResult("s1",room,rid);e!=nil{t.Fatal("idempotent ACK",e)}
 l.balance(t,2,37,37,2,0)
 t.Log("REAL_BUBBLE_TTCOINS_PASS: actual Go host joins, start, timer result, durable P5 recovery, TTCoins settlement before ACK")
}
