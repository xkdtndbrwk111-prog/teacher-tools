package main

import (
 "bytes"
 "bufio"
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
 auth "hoja.local/game-center-student-auth-candidate"
)

func TestRealBubbleTTCoins(t *testing.T){realHostTTCoins(t,false,false)}
func TestRealHockeyTTCoins(t *testing.T){if !hockeyClassEnabled{t.Skip("hockeyclass build required")};realHostTTCoins(t,true,false)}
func TestRealScopedBubbleTTCoins(t *testing.T){if os.Getenv("HOJA_TEST_SCOPED")!="1"{t.Skip("scoped host required")};realHostTTCoins(t,false,true)}
func TestRealScopedHockeyTTCoins(t *testing.T){if !hockeyClassEnabled||os.Getenv("HOJA_TEST_SCOPED")!="1"{t.Skip("scoped hockey host required")};realHostTTCoins(t,true,true)}
func realHostTTCoins(t *testing.T,hockey,scoped bool){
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
 game,mode,duration,delay:=boundGame,"serve",10000,0
 hockeyFlag:=""
 if hockey{game,mode,duration,delay=hockeyGameID,"serve-hockey-class-pool",90000,500;hockeyFlag="1"}
 cmd:=exec.Command(bin,mode)
 cmd.Env=append(os.Environ(),"HOJA_STUDENT_BIND="+student,"HOJA_POOL_CONFIG="+poolPath,"HOJA_CONTROL_CONFIG="+controlPath,"HOJA_RESULT_DIR="+resultDir,"HOJA_HOST_SEATS=2","HOJA_HOST_GAME="+game,"HOJA_HOCKEY_CLASS_POOL_CANDIDATE="+hockeyFlag,"HOJA_EXTRA_POOL_CANDIDATE=","HOJA_REUSABLE_HOST_CANDIDATE=1")
 if scoped{cmd.Env=append(cmd.Env,"HOJA_SCOPED_ADMISSION_CANDIDATE=1")}
 cmd.Stdout=io.Discard;cmd.Stderr=io.Discard
 if e=cmd.Start();e!=nil{t.Fatal(e)};defer func(){_ = cmd.Process.Kill();_ = cmd.Wait()}()
 pin:=sha256.Sum256(der);zero:=0
 cfg:=Config{AdminToken:strings.Repeat("A",32),Servers:map[string]Enrollment{"s1":{Secret:poolSecret,Network:"isolated",Capacity:seats,Qualified:true,Games:map[string]int{game:seats},ExternalUsed:&zero,ControlEndpoint:control,ControlSecret:controlSecret,ControlPin:hex.EncodeToString(pin[:])}}}
 m,e:=openMain(state,cfg);if e!=nil{t.Fatal(e)}
 deadline:=time.Now().Add(25*time.Second)
 for{e=m.discover("s1",student);if e==nil{break};if time.Now().After(deadline){t.Fatal("host discovery",e)};time.Sleep(100*time.Millisecond)}
 room:=strings.Repeat("3",48)
 if e=m.reserveStudent(Room{ID:room,Server:"s1",Game:game,Seats:seats},"match1",true);e!=nil{t.Fatal(e)}
 setup:=json.RawMessage(fmt.Sprintf(`{"mode":"individual","classes":[{"label":"가상","capacity":2}],"durationMs":%d,"expected":2}`,duration))
 if scoped{
  a:=scopedAdmission{School:"school1",Class:"class1",Members:[]scopedStudent{{StudentID:"s1",AttemptID:"a1",Number:3,Name:"가상",RequestID:strings.Repeat("a",48)},{StudentID:"s2",AttemptID:"a2",Number:25,Name:"가상",RequestID:strings.Repeat("b",48)}}}
  if hockey{a.Members[0].Number=1;a.Members[1].Number=2}
  a.RosterDigest=scopedDigest(a.Members)
  if e=m.configureScopedAdmission(room,a,true);e!=nil{t.Fatal(e)}
  if _,e=m.controlSetup(room,setup);e==nil{t.Fatal("unlinked setup accepted")}
  setup=json.RawMessage(fmt.Sprintf(`{"mode":"individual","classes":[{"label":"가상","capacity":2,"roster":[{"number":%d,"name":"가상"},{"number":%d,"name":"가상"}]}],"durationMs":%d,"expected":2}`,a.Members[0].Number,a.Members[1].Number,duration))
 }
 if _,e=m.controlSetup(room,setup);e!=nil{t.Fatal("setup",e)}
 client:=&http.Client{Transport:&http.Transport{Proxy:nil},Timeout:3*time.Second}
 joins:=[]json.RawMessage{}
 if scoped{
  inv,e:=m.callGameControl("s1",room,"invitations",json.RawMessage(`{}`),"");if e==nil&&inv.Status=="ok"{t.Fatal("shared invitation leaked")}
  principal:=scopedPrincipal{School:"school1",Class:"class1",StudentID:"s1",AttemptID:"a1"}
  bad:=principal;bad.AttemptID="a2";if _,e=m.scopedSeat(room,bad,true);e==nil{t.Fatal("cross attempt")}
  if _,e=m.scopedSeat(room,principal,false);e==nil{t.Fatal("unverified principal")}
  n1,n2:=3,25;if hockey{n1,n2=1,2}
  first,e:=m.scopedSeat(room,principal,true);if e!=nil||first.Number!=n1{t.Fatal("seat1",e)}
  m,e=openMain(state,cfg);if e!=nil{t.Fatal(e)};if e=m.discover("s1",student);e!=nil{t.Fatal(e)}
  retry,e:=m.scopedSeat(room,principal,true);if e!=nil||retry!=first{t.Fatal("seat recovery mismatch",e)}
  second,e:=m.scopedSeat(room,scopedPrincipal{"school1","class1","s2","a2"},true);if e!=nil||second.Number!=n2||second.PlayerToken==first.PlayerToken{t.Fatal("seat2",e)}
  if hockey&&(first.SessionID!=second.SessionID||first.ClassSessionID!=m.data.Rooms[room].Binding.GameSessionID||first.SessionID==first.ClassSessionID){t.Fatal("duel binding mismatch")}
  registered:=checkRegisteredAdmission(t,m,room,game,n1,n2)
  if registered[0].PlayerToken!=first.PlayerToken||registered[1].PlayerToken!=second.PlayerToken{t.Fatal("registered identity did not reach frozen seat")}
  if e=m.prepareStudentAdmission(room,4,"policy1",m.now().UnixMilli()+60000,true);e!=nil{t.Fatal(e)}
  rs,_,rtokens:=registeredAdmissionFixture(t,m,room,game,n1,n2)
  pa:=preparationAuthority{m,func(auth.Principal,Room)bool{return true}}
  ep,e:=newStudentPhoneEndpoint(rs,studentProjectionAuthority{m:m},pa,m,admissionOrigin,time.Now);if e!=nil{t.Fatal(e)}
  for i,want:=range []scopedSeatReply{first,second}{
   attempt:=fmt.Sprintf("a%d",i+1);g,e:=pa.lookup(prepPrincipal(fmt.Sprintf("s%d",i+1)),attempt);if e!=nil{t.Fatal(e)}
   raw,_:=json.Marshal(map[string]any{"version":1,"attemptId":attempt,"admissionId":g.AdmissionID})
   w:=callAdmission(ep,rtokens[i],string(raw),admissionOrigin,true)
   var got struct{State,SessionID,PlayerToken string}
   if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&got)!=nil||got.State!="ready"||got.SessionID!=want.SessionID||got.PlayerToken!=want.PlayerToken{t.Fatal("durable registered seat binding")}
  }
  for _,p:=range []scopedSeatReply{first,second}{raw,_:=json.Marshal(p);joins=append(joins,raw)
   body,_:=json.Marshal(map[string]any{"sessionId":p.SessionID,"playerToken":p.PlayerToken,"number":150,"name":"위조"})
   resp,e:=client.Post("http://"+student+"/api/correct","application/json",bytes.NewReader(body));if e!=nil{t.Fatal(e)};resp.Body.Close();if resp.StatusCode==200{t.Fatal("identity correction accepted")}
   raw,e=os.ReadFile(state);if e!=nil||bytes.Contains(raw,[]byte(p.PlayerToken)){t.Fatal("secret in P5 state")}
   if e=filepath.WalkDir(filepath.Join(dir,"receipts"),func(path string,d os.DirEntry,e error)error{if e!=nil{return e};if !d.IsDir(){raw,e:=os.ReadFile(path);if e!=nil{return e};if bytes.Contains(raw,[]byte(p.PlayerToken)){return fmt.Errorf("secret in receipt")}};return nil});e!=nil{t.Fatal(e)}
  }
 }else{
  inv,e:=m.callGameControl("s1",room,"invitations",json.RawMessage(`{}`),"");if e!=nil||inv.Status!="ok"{t.Fatal("fixture invitation",e)}
  var v struct{Classes []struct{EntryToken string `json:"entryToken"`} `json:"classes"`}
  if json.Unmarshal(inv.Payload,&v)!=nil||len(v.Classes)!=1||v.Classes[0].EntryToken==""{t.Fatal("invalid invitation")}
  for i:=1;i<=seats;i++{b,_:=json.Marshal(map[string]any{"entryToken":v.Classes[0].EntryToken,"number":i,"name":fmt.Sprintf("가상%d",i)});resp,e:=client.Post("http://"+student+"/api/join","application/json",bytes.NewReader(b));if e!=nil{t.Fatal(e)};raw,e:=io.ReadAll(resp.Body);resp.Body.Close();if e!=nil||resp.StatusCode!=200||!json.Valid(raw){t.Fatal("join",resp.StatusCode,e)};joins=append(joins,json.RawMessage(raw))}
 }
 if hockey||scoped{payload,_:=json.Marshal(map[string]any{"student":"http://"+student,"joins":joins});peer:=exec.Command("node","real-hockey-peers.cjs");peer.Stdin=bytes.NewReader(payload);peer.Stderr=io.Discard;stdout,e:=peer.StdoutPipe();if e!=nil{t.Fatal(e)};if e=peer.Start();e!=nil{t.Fatal(e)};defer func(){_ = peer.Process.Kill();_ = peer.Wait()}();ready:=make(chan bool,1);go func(){s:=bufio.NewScanner(stdout);ready<-s.Scan()&&s.Text()=="READY";for s.Scan(){}}();select{case ok:=<-ready:if !ok{t.Fatal("WS not ready")};case <-time.After(15*time.Second):t.Fatal("WS timeout")}}
 body:=json.RawMessage(fmt.Sprintf(`{"delayMs":%d}`,delay))
 if _,e=m.controlPrepare(room,body);e==nil{t.Fatal("unpaid real start")}
 l:=ledgerFixture{t.TempDir()};var ok map[string]any;var pay ledgerProof
 if scoped{
  now:=m.now().UnixMilli()
  // Fixture only: actual registered seat test above is independent of consent.
  // Production consent must come from the live authenticated lobby authority.
  for _,x:=range []string{"1","2"}{if e=m.recordStudentConsent(room,prepPrincipal("s"+x),"a"+x,"consent"+x,4,true);e!=nil{t.Fatal(e)}}
  plan:=studentStartPlan{Fee:3,WarningAt:now+120000,StopAt:now+150000,StartBy:now+30000,DelayMS:delay}
  dispatches,reads:=0,0
  starter:=&studentMatchStarter{m:m,fresh:func(Room,studentStartPlan)bool{return true},charge:func(_ Room,tx studentChargeIntent,dispatch bool)(studentBoardCharge,error){
   if dispatch{dispatches++;l.call(t,"init",map[string]any{"n":seats,"fee":3,"matchId":"match1","gameId":game,"txId":tx.TxID},&ok);pay=l.proof(t,"charge",nil);return studentBoardCharge{},errStudentStartPending}
   reads++;pay=l.proof(t,"charge",map[string]any{"readOnly":true})
   return studentBoardCharge{State:pay.State,MatchID:pay.MatchID,TxID:pay.TxID,ReceiptID:pay.ReceiptID,RosterDigest:pay.RosterDigest,PolicyRevision:pay.PolicyRevision,Participants:pay.Participants,Fee:pay.Fee},nil
  }}
  if v,e:=starter.advance(room,plan);e==nil||v!="pending"||dispatches!=1||m.data.Rooms[room].Active{t.Fatal("lost charge reply did not block start",v,e,dispatches)}
  l.balance(t,2,37,37,2,0)
  m,e=openMain(state,cfg);if e!=nil{t.Fatal(e)};if e=m.discover("s1",student);e!=nil{t.Fatal(e)};starter.m=m
  if v,e:=starter.advance(room,plan);e!=nil||v!="started"||dispatches!=1||reads!=1{t.Fatal("recovered start",v,e,dispatches,reads)}
  if v,e:=starter.advance(room,plan);e!=nil||v!="started"||dispatches!=1||reads!=1{t.Fatal("duplicate start",v,e)}
  ga,gb:=m.projectStudentAttempt(prepPrincipal("s1"),"a1"),m.projectStudentAttempt(prepPrincipal("s2"),"a2")
  if ga.Grant==nil||gb.Grant==nil||ga.Grant.GrantID==gb.Grant.GrantID||ga.Grant.MatchID!="match1"||ga.Grant.GameID!=frozenGameID(game)||ga.Grant.Payment!="committed"||m.projectStudentAttempt(prepPrincipal("s2"),"a1").State!="pending"{t.Fatal("actual host grant projection")}
  for i,g:=range []string{ga.Grant.GrantID,gb.Grant.GrantID}{
   var seat scopedSeatReply;if json.Unmarshal(joins[i],&seat)!=nil{t.Fatal("seat decode")}
   attempt:=fmt.Sprintf("a%d",i+1);principal:=prepPrincipal(fmt.Sprintf("s%d",i+1))
   a:=studentProjectionAuthority{m:m}
   if v:=a.HostBarrier(principal,attempt,g,seat.SessionID);v.State!="ready"||v.SessionID!=seat.SessionID||v.GrantID!=g{t.Fatal("actual host barrier")}
   if v:=a.HostBarrier(principal,attempt,g,strings.Repeat("9",48));v.State!="pending"{t.Fatal("wrong session barrier")}
  }
  t.Log("SCOPED_HOST_BARRIER_PASS: actual signed admission session and accepted prepare after reopen")
  t.Log("SCOPED_GRANT_PROJECTION_PASS: distinct principal grants from actual signed host prepare and durable TTCoins")
  t.Log("SCOPED_CHARGE_START_PASS: signed all-seat host status, persisted transaction, lost debit response, reopen/read-only, actual prepare")
 }else{
  l.call(t,"init",map[string]any{"n":seats,"fee":3,"matchId":"match1","gameId":game},&ok)
  pay=l.proof(t,"charge",nil);importLedgerPayment(t,m,room,pay)
  raw,e:=m.controlPrepare(room,body);if e!=nil{t.Fatal("real prepare",e,string(raw))}
 }
 l.balance(t,2,37,37,2,0)
 if !m.data.Rooms[room].Active{t.Fatal("real start not recorded")}
 // Reopen P5 state while actual host continues; do not resend prepare.
 m,e=openMain(state,cfg);if e!=nil{t.Fatal(e)}
 if e=m.discover("s1",student);e!=nil{t.Fatal(e)}
 deadline=time.Now().Add(time.Duration(duration)*time.Millisecond+45*time.Second)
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
 if hockey{var envelope struct{RecordJSON string `json:"recordJson"`};if json.Unmarshal(stored.Payload,&envelope)!=nil{t.Fatal("hockey envelope")};v,ok:=parseHockeyClassRecord([]byte(envelope.RecordJSON),m.data.Rooms[room].Binding.GameSessionID,seats);if !ok||v.Pending!=0||len(v.Matches)!=1{t.Fatal("hockey result not final",v)}}
 if scoped{
  calls:=0
  settler:=&studentMatchSettler{m:m,settle:func(_ Room,i studentSettlementIntent)(studentBoardCharge,error){
   calls++;if i.TxID!=pay.TxID||i.MatchID!=pay.MatchID||i.ResultID!=rid||i.ResultDigest!=digest{t.Fatal("settlement intent mismatch")}
   end:=l.proof(t,"settle",map[string]any{"outcome":i.Outcome})
   if calls==1{return studentBoardCharge{},errStudentSettlementPending}
   return studentBoardCharge{State:end.State,MatchID:end.MatchID,TxID:end.TxID,ReceiptID:end.ReceiptID,RosterDigest:end.RosterDigest,PolicyRevision:end.PolicyRevision,Participants:end.Participants,Fee:end.Fee},nil
  }}
  if v,e:=settler.advance(room);e==nil||v!="pending"||m.data.Results[rid].Acked{t.Fatal("lost settlement reply released host",v,e)}
  m,e=openMain(state,cfg);if e!=nil{t.Fatal(e)};if e=m.discover("s1",student);e!=nil{t.Fatal(e)};settler.m=m
  if v,e:=settler.advance(room);e!=nil||v!="settled"||calls!=2{t.Fatal("recovered settlement",v,e,calls)}
  if v,e:=settler.advance(room);e!=nil||v!="settled"||calls!=2{t.Fatal("duplicate settlement",v,e,calls)}
  sa,sb:=m.projectStudentAttempt(prepPrincipal("s1"),"a1"),m.projectStudentAttempt(prepPrincipal("s2"),"a2")
  if sa.Receipt==nil||sb.Receipt==nil||sa.Receipt.Status!="settled"||sa.Receipt.ReceiptID!=sb.Receipt.ReceiptID||sa.Receipt.AttemptID==sb.Receipt.AttemptID||m.projectStudentAttempt(prepPrincipal("s2"),"a1").State!="pending"{t.Fatal("actual terminal projection")}
  t.Log("SCOPED_TERMINAL_PROJECTION_PASS: exact result settlement ACK, principal-specific receipt views")
  t.Log("SCOPED_SETTLEMENT_PASS: exact durable result/transaction, lost settlement reply, reopen, one terminal receipt, ACK/release")
 }else{
  end:=l.proof(t,"settle",map[string]any{"outcome":"normal"})
  if end.State!="settled"||end.TxID!=pay.TxID||end.MatchID!=pay.MatchID{t.Fatal("settlement mismatch")}
  if e=m.confirmStudentSettlement(room,studentSettlement{MatchID:end.MatchID,ResultID:rid,ResultDigest:digest,ReceiptID:end.ReceiptID,Status:end.State},true);e!=nil{t.Fatal(e)}
  if e=m.ackRecoveredResult("s1",room,rid);e!=nil{t.Fatal("actual ACK",e)}
 }
 if !m.data.Results[rid].Acked||!m.eligibleLocked("s1"){t.Fatal("actual result not released")}
 if e=m.ackRecoveredResult("s1",room,rid);e!=nil{t.Fatal("idempotent ACK",e)}
 l.balance(t,2,37,37,2,0)
 t.Logf("REAL_HOST_TTCOINS_PASS scoped=%t game=%s: joins, start, timer result, durable P5 recovery, TTCoins settlement before ACK",scoped,game)
}
