package nativeboard

// P3 end-to-end F8 (result review) / F9 (linked roster) against the REAL P5
// candidate process (CI only, Linux, synthetic, NOT RELEASE).
//
//  - P5: HOJA_SYNTHETIC_P5_BIN (candidate ea3d3c3c, -tags windowsfieldpair),
//    HOJA_SYNTHETIC_P5_HOCKEY_BIN (same source, -tags "windowsfieldpair hockeyclass"),
//    HOJA_SYNTHETIC_P5_LEGACY_BIN (561c92c, no server review gate) for the
//    stuck-board upgrade scenario.
//  - Board: the shipped USB-only broker construction over the injected loopback
//    board link (127.0.0.1:28866), paired with the real 8-digit flow.
//  - Page frames: open-linked comes verbatim from
//    tools/broker-validation-e2e/contract-frames.json (the frames the real
//    page adapters emit; see contract-chain.test.cjs) and goes through
//    Broker.Serve exactly like the C# host writes it; confirm-result-review
//    is built with the same keys and also sent through Serve.
//  - Game: a test-local synthetic game host speaking P5's real discovery
//    (HMAC hello/prove) and pinned-TLS HMAC game-control protocol, which
//    receives the frozen roster in setup and returns an acked result.
// No device, ADB daemon, Supabase, school network, real names or ledgers.
// t.Fatal = harness error; findings are HOJA_RESULT lines (FAIL fails the test).

import(
 "bytes"
 "context"
 "crypto/hmac"
 "crypto/rand"
 "crypto/sha256"
 "crypto/tls"
 "crypto/x509"
 "encoding/base64"
 "encoding/hex"
 "encoding/json"
 "encoding/pem"
 "errors"
 "fmt"
 "io"
 "net"
 "net/http"
 "net/netip"
 "os"
 "path/filepath"
 "reflect"
 "sort"
 "strconv"
 "strings"
 "sync"
 "testing"
 "time"
)

// ---- synthetic game host ---------------------------------------------------

type e2eControlReq struct{
 Schema int `json:"schema"`
 ServerID string `json:"serverId"`
 HostBoot string `json:"hostBoot"`
 CommandID string `json:"commandId"`
 Nonce string `json:"nonce"`
 IssuedAt int64 `json:"issuedAt"`
 ExpiresAt int64 `json:"expiresAt"`
 Action string `json:"action"`
 ReservationID string `json:"reservationId"`
 Payload json.RawMessage `json:"payload"`
 PayloadSHA256 string `json:"payloadSha256"`
 MAC string `json:"mac"`
}
type e2eControlResp struct{
 Schema int `json:"schema"`
 ServerID string `json:"serverId"`
 HostBoot string `json:"hostBoot"`
 CommandID string `json:"commandId"`
 Status string `json:"status"`
 Payload json.RawMessage `json:"payload"`
 PayloadSHA256 string `json:"payloadSha256"`
 MAC string `json:"mac"`
 RequestMAC string `json:"requestMac"`
}
// P5 game result record (exactly 8 fields, as P5 hockeyDecode requires).
type e2eRecord struct{
 Schema int `json:"schema"`
 ResultID string `json:"resultId"`
 SessionID string `json:"sessionId"`
 GameID string `json:"gameId"`
 Round int `json:"round"`
 Rules string `json:"rulesBuild"`
 Digest string `json:"digest"`
 Result json.RawMessage `json:"result"`
}
type e2eHockeySeat struct{
 ID string `json:"id"`
 ClassID string `json:"classId"`
 Number int `json:"number"`
 Side int `json:"side"`
 Character string `json:"character"`
 Score int `json:"score"`
 Outcome string `json:"outcome"`
 Smash int `json:"smash"`
 Special int `json:"special"`
}

type e2eHost struct{
 game,id,boot string
 secret,control []byte
 student,controlAddr,pin string
 studentPort int
 mu sync.Mutex
 idle,resv,prior,setupDigest,session,phase string
 finished bool
 record,digest string
 numbers []int
 names []string
 acked map[string]bool
 calls map[string]int
 rejected int
}

func e2eRandHex(n int)string{b:=make([]byte,n);_,_ = rand.Read(b);return hex.EncodeToString(b)}

func newE2EHost(t *testing.T,game string)*e2eHost{
 t.Helper()
 sec,ctl:=make([]byte,32),make([]byte,32)
 if _,e:=rand.Read(sec);e!=nil{t.Fatal(e)}
 if _,e:=rand.Read(ctl);e!=nil{t.Fatal(e)}
 h:=&e2eHost{game:game,id:"synthetic",boot:e2eRandHex(24),secret:sec,control:ctl,idle:e2eRandHex(24),phase:"waiting",acked:map[string]bool{},calls:map[string]int{}}
 ls,e:=net.Listen("tcp4","127.0.0.1:0");if e!=nil{t.Fatal(e)}
 lc,e:=net.Listen("tcp4","127.0.0.1:0");if e!=nil{_ = ls.Close();t.Fatal(e)}
 h.student=ls.Addr().String();h.studentPort=ls.Addr().(*net.TCPAddr).Port;h.controlAddr=lc.Addr().String()
 cert:=privateBoardTLS(t,"127.0.0.1",false);sum:=sha256.Sum256(cert.Certificate[0]);h.pin=hex.EncodeToString(sum[:])
 srvS:=&http.Server{Handler:http.HandlerFunc(h.serveStudent),ReadHeaderTimeout:3*time.Second}
 srvC:=&http.Server{Handler:http.HandlerFunc(h.serveControl),ReadHeaderTimeout:3*time.Second,TLSConfig:&tls.Config{Certificates:[]tls.Certificate{cert},MinVersion:tls.VersionTLS12}}
 go func(){_ = srvS.Serve(ls)}()
 go func(){_ = srvC.ServeTLS(lc,"","")}()
 t.Cleanup(func(){_ = srvS.Close();_ = srvC.Close()})
 return h
}
func e2eWriteJSON(w http.ResponseWriter,v any){w.Header().Set("Content-Type","application/json");_ = json.NewEncoder(w).Encode(v)}

// Discovery wire format of P5 discovery.go (hello + one-use HMAC challenge).
func(h *e2eHost)serveStudent(w http.ResponseWriter,r *http.Request){
 switch{
 case r.Method=="GET"&&r.URL.Path=="/pool/v1/hello":
  e2eWriteJSON(w,map[string]any{"id":h.id,"boot":h.boot,"build":"e2e-synthetic-host","network":"local","endpoint":map[string]any{"ip":"127.0.0.1","port":h.studentPort}})
 case r.Method=="POST"&&r.URL.Path=="/pool/v1/prove":
  var c struct{
   ID string `json:"id"`
   Boot string `json:"boot"`
   Build string `json:"build"`
   Network string `json:"network"`
   Endpoint struct{IP string `json:"ip"`;Port int `json:"port"`} `json:"endpoint"`
   Nonce string `json:"nonce"`
   ExpiresAt int64 `json:"expiresAt"`
  }
  if json.NewDecoder(io.LimitReader(r.Body,4096)).Decode(&c)!=nil||c.ID!=h.id||c.Boot!=h.boot{http.Error(w,"bad challenge",400);return}
  raw,_:=json.Marshal([]any{"hoja-pool-discovery-v1",c.ID,c.Nonce,c.ExpiresAt,c.Endpoint.IP,c.Endpoint.Port,c.Boot,c.Build,c.Network})
  m:=hmac.New(sha256.New,h.secret);_,_ = m.Write(raw)
  e2eWriteJSON(w,map[string]string{"id":h.id,"proof":hex.EncodeToString(m.Sum(nil))})
 default:http.NotFound(w,r)
 }
}
// Game-control wire format of P5 game_control.go: request MAC verified,
// response signed with the same enrollment control key.
func(h *e2eHost)serveControl(w http.ResponseWriter,r *http.Request){
 if r.Method!="POST"||r.URL.Path!="/pool/v1/control"{http.NotFound(w,r);return}
 var q e2eControlReq
 if json.NewDecoder(io.LimitReader(r.Body,140000)).Decode(&q)!=nil{http.Error(w,"bad request",400);return}
 psum:=sha256.Sum256(q.Payload)
 canonical,_:=json.Marshal([]any{"hoja-pool-control-v1","POST","/pool/v1/control",q.Schema,q.ServerID,q.HostBoot,q.CommandID,q.Nonce,q.IssuedAt,q.ExpiresAt,q.Action,q.ReservationID,q.PayloadSHA256})
 mac:=hmac.New(sha256.New,h.control);_,_ = mac.Write(canonical)
 given,e:=hex.DecodeString(q.MAC)
 if q.Schema!=1||q.ServerID!=h.id||q.HostBoot!=h.boot||hex.EncodeToString(psum[:])!=q.PayloadSHA256||e!=nil||!hmac.Equal(given,mac.Sum(nil)){h.mu.Lock();h.rejected++;h.mu.Unlock();http.Error(w,"forbidden",403);return}
 status,payload:=h.act(q)
 rsum:=sha256.Sum256(payload);ps:=hex.EncodeToString(rsum[:])
 canonical,_=json.Marshal([]any{"hoja-pool-control-response-v1",1,h.id,h.boot,q.CommandID,status,ps,q.MAC})
 rm:=hmac.New(sha256.New,h.control);_,_ = rm.Write(canonical)
 e2eWriteJSON(w,e2eControlResp{1,h.id,h.boot,q.CommandID,status,payload,ps,hex.EncodeToString(rm.Sum(nil)),q.MAC})
}
func(h *e2eHost)act(q e2eControlReq)(string,[]byte){
 h.mu.Lock();defer h.mu.Unlock()
 h.calls[q.Action]++
 ok:=func(v any)(string,[]byte){b,_:=json.Marshal(v);return "ok",b}
 no:=func(s string)(string,[]byte){return s,[]byte("{}")}
 switch q.Action{
 case "capabilities":
  caps:=map[string]any{"schema":1,"games":[]string{h.game},"modes":map[string]bool{"individual":true},"maxSeats":2,"maxClasses":1,"maxRounds":1,"formats":[]string{"single"},"linkedRoster":true}
  if h.game=="air-hockey"{caps["durationMs"]=90000}
  return ok(caps)
 case "status":
  var res any;sess,joined:=h.idle,0
  if h.resv!=""{res=map[string]string{"reservationId":h.resv,"priorSessionId":h.prior,"setupDigest":h.setupDigest};sess,joined=h.session,2}
  return ok(map[string]any{"hostBoot":h.boot,"sessionId":sess,"reservation":res,"phase":h.phase,"startAt":nil,"admissionOpen":h.phase=="waiting","roster":[]any{},"joined":joined,"connected":joined})
 case "setup":
  var p struct{
   SessionID string `json:"sessionId"`
   ReservationID string `json:"reservationId"`
   Classes []struct{Roster []struct{Number int `json:"number"`;Name string `json:"name"`} `json:"roster"`} `json:"classes"`
  }
  if json.Unmarshal(q.Payload,&p)!=nil{return no("rejected")}
  if h.resv!=""{
   if h.resv==q.ReservationID&&h.setupDigest==q.PayloadSHA256{return ok(map[string]string{"reservationId":h.resv,"priorSessionId":h.prior,"setupDigest":h.setupDigest,"sessionId":h.session,"hostBoot":h.boot})}
   return no("rejected")
  }
  if p.SessionID!=h.idle||p.ReservationID!=q.ReservationID{return no("rejected")}
  h.numbers,h.names=[]int{1,2},nil
  if len(p.Classes)==1&&len(p.Classes[0].Roster)==2{h.numbers=nil;for _,s:=range p.Classes[0].Roster{h.numbers=append(h.numbers,s.Number);h.names=append(h.names,s.Name)}}
  h.resv,h.prior,h.setupDigest,h.session,h.phase,h.finished=q.ReservationID,h.idle,q.PayloadSHA256,e2eRandHex(24),"waiting",false
  return ok(map[string]string{"reservationId":h.resv,"priorSessionId":h.prior,"setupDigest":h.setupDigest,"sessionId":h.session,"hostBoot":h.boot})
 case "prepare":
  var p struct{SessionID string `json:"sessionId"`;DelayMS int `json:"delayMs"`}
  if json.Unmarshal(q.Payload,&p)!=nil||h.resv==""||q.ReservationID!=h.resv||p.SessionID!=h.session{return no("rejected")}
  if h.phase=="waiting"{h.phase="playing"}
  return ok(map[string]bool{"accepted":true})
 case "results":
  var p struct{ResultID string `json:"resultId"`}
  if json.Unmarshal(q.Payload,&p)!=nil||!h.finished||h.resv==""||q.ReservationID!=h.resv||p.ResultID!=h.session+"-1"{return no("not-ready")}
  return ok(map[string]string{"recordJson":h.record,"resultId":p.ResultID,"sessionId":h.session,"digest":h.digest})
 case "resultAck":
  var p struct{ResultID string `json:"resultId"`;Digest string `json:"digest"`}
  if json.Unmarshal(q.Payload,&p)!=nil{return no("rejected")}
  if h.acked[p.ResultID]{return ok(map[string]bool{"accepted":true})}
  if !h.finished||q.ReservationID!=h.resv||p.ResultID!=h.session+"-1"||p.Digest!=h.digest{return no("rejected")}
  h.acked[p.ResultID]=true
  h.resv,h.prior,h.setupDigest,h.session,h.phase,h.finished,h.record,h.digest="","","","","waiting",false,"",""
  h.idle=e2eRandHex(24)
  return ok(map[string]bool{"accepted":true})
 default:return no("unsupported")
 }
}
// Synthetic bubble round over the frozen roster numbers: first seat wins.
func e2eBubbleResult(nums []int)[]byte{
 a,b:=fmt.Sprintf("p-%d",nums[0]),fmt.Sprintf("p-%d",nums[1])
 raw,_:=json.Marshal(map[string]any{"round":1,"mode":"individual","reason":"last-player","winner":map[string]string{"playerId":a},"bots":[]any{},"rows":[]map[string]any{
  {"id":a,"classId":"A","number":nums[0],"status":"alive","score":120,"bot":false},
  {"id":b,"classId":"A","number":nums[1],"status":"out","score":80,"bot":false},
 }})
 return raw
}
// Synthetic hockey class aggregate (schema 3, one duel) over the roster numbers.
func e2eHockeyResult(nums []int,rules string)[]byte{
 a:=e2eHockeySeat{e2eRandHex(24),"A",nums[0],0,"HOJA",5,"win",0,0}
 b:=e2eHockeySeat{e2eRandHex(24),"A",nums[1],1,"HOJA",2,"loss",0,0}
 ra,_:=json.Marshal(a);rb,_:=json.Marshal(b);rows:=[]json.RawMessage{ra,rb}
 duel,_:=json.Marshal(map[string]any{"schema":2,"gameId":"air-hockey","round":1,"mode":"duel","reason":"score-5","decision":"final","stage":"basic","profile":map[string]int{"w":1440,"h":760},"winnerId":a.ID,"durationTicks":200,"bestRally":1,"pauses":0,"rewards":map[string]bool{"hallOfFame":false,"coins":false},"rows":rows})
 ds:=e2eRandHex(24);dsum:=sha256.Sum256(duel)
 match,_:=json.Marshal(e2eRecord{1,ds+"-1",ds,"air-hockey",1,rules,hex.EncodeToString(dsum[:]),duel})
 out,_:=json.Marshal(map[string]any{"schema":3,"gameId":"air-hockey","round":1,"mode":"class-duels","reason":"class-complete","rows":rows,"matches":[]json.RawMessage{match}})
 return out
}
func(h *e2eHost)finish()bool{
 h.mu.Lock();defer h.mu.Unlock()
 if h.resv==""||h.phase!="playing"{return false}
 nums:=h.numbers;if len(nums)!=2{nums=[]int{1,2}}
 rs:=sha256.Sum256([]byte("e2e-synthetic-rules-"+h.game));rules:=hex.EncodeToString(rs[:])
 var result []byte
 if h.game=="air-hockey"{result=e2eHockeyResult(nums,rules)}else{result=e2eBubbleResult(nums)}
 sum:=sha256.Sum256(result)
 rec,_:=json.Marshal(e2eRecord{1,h.session+"-1",h.session,h.game,1,rules,hex.EncodeToString(sum[:]),result})
 h.record,h.digest,h.phase,h.finished=string(rec),hex.EncodeToString(sum[:]),"finished",true
 return true
}
func(h *e2eHost)snapshot()(map[string]int,int,[]string){
 h.mu.Lock();defer h.mu.Unlock()
 out:=map[string]int{};for k,v:=range h.calls{out[k]=v}
 return out,h.rejected,append([]string(nil),h.names...)
}

// ---- P5 process ------------------------------------------------------------

func startE2EP5(t *testing.T,bin string,h *e2eHost)*usbOnlyP5{
 t.Helper()
 addrs,e:=net.InterfaceAddrs();if e!=nil{t.Fatal(e)}
 ip:=""
 for _,a:=range addrs{p,e:=netip.ParsePrefix(a.String());if e==nil&&p.Addr().Is4()&&p.Addr().IsPrivate(){ip=p.Addr().String();break}}
 if ip==""{t.Fatal("harness: private runner IP unavailable")}
 dir:=t.TempDir()
 write:=func(name string,data []byte)string{t.Helper();p:=filepath.Join(dir,name);if e:=os.WriteFile(p,data,0600);e!=nil{t.Fatal(e)};return p}
 enc:=func(v any)[]byte{b,_:=json.Marshal(v);return b}
 cert:=privateBoardTLS(t,ip,false);sum:=sha256.Sum256(cert.Certificate[0])
 key,e:=x509.MarshalPKCS8PrivateKey(cert.PrivateKey);if e!=nil{t.Fatal(e)}
 cp:=write("cert.pem",pem.EncodeToMemory(&pem.Block{Type:"CERTIFICATE",Bytes:cert.Certificate[0]}))
 kp:=write("key.pem",pem.EncodeToMemory(&pem.Block{Type:"PRIVATE KEY",Bytes:key}))
 p:=&usbOnlyP5{t:t,bin:bin,dir:dir,admin:strings.Repeat("a",64),logical:ip+":28864",pin:hex.EncodeToString(sum[:])}
 p.cfg=write("main.json",enc(map[string]any{"adminToken":p.admin,"allowLoopback":true,"servers":map[string]any{h.id:map[string]any{
  "secret":base64.StdEncoding.EncodeToString(h.secret),"network":"local","capacity":2,"qualified":true,"externalUsed":0,
  "games":map[string]int{h.game:2},"controlEndpoint":h.controlAddr,
  "controlSecret":base64.StdEncoding.EncodeToString(h.control),"controlPin":h.pin}}}))
 p.board=write("board.json",enc(map[string]any{"bind":p.logical,"cert":cp,"key":kp,"usbLoopback":true,"dualTransport":true}))
 p.start()
 return p
}
func e2eAdmin(ctx context.Context,p *usbOnlyP5,method,path string,body any)(int,[]byte,error){
 var rd io.Reader
 if body!=nil{b,_:=json.Marshal(body);rd=bytes.NewReader(b)}
 q,e:=http.NewRequestWithContext(ctx,method,"http://"+p.endpoint+path,rd);if e!=nil{return 0,nil,e}
 q.Header.Set("Authorization","Bearer "+p.admin)
 if body!=nil{q.Header.Set("Content-Type","application/json")}
 res,e:=(&http.Client{Timeout:6*time.Second,Transport:&http.Transport{Proxy:nil}}).Do(q);if e!=nil{return 0,nil,e}
 defer res.Body.Close()
 raw,_:=io.ReadAll(io.LimitReader(res.Body,1<<20))
 return res.StatusCode,raw,nil
}
func e2eDiscover(t *testing.T,ctx context.Context,p *usbOnlyP5,h *e2eHost){
 t.Helper()
 code,raw,e:=e2eAdmin(ctx,p,"POST","/v1/discover",map[string]string{"id":h.id,"endpoint":h.student})
 if e!=nil||code!=200{t.Fatalf("harness: discover synthetic host: %d %v %s",code,e,bytes.TrimSpace(raw))}
}
func e2eRestart(t *testing.T,ctx context.Context,p *usbOnlyP5,h *e2eHost,bin string){
 t.Helper();p.stop();p.bin=bin;p.start();e2eDiscover(t,ctx,p,h)
}

// Count-only P5 audit plus the stored result inventory (read-only checks).
type e2eAudit struct{
 Rooms int `json:"rooms"`
 FrozenRosters int `json:"frozenRosters"`
 FrozenSeats int `json:"frozenSeats"`
 Results int `json:"results"`
 Unacknowledged int `json:"unacknowledged"`
 UnreviewedCompleted int `json:"unreviewedCompleted"`
 DeletionAuthorized bool `json:"deletionAuthorized"`
}
func e2eInventory(t *testing.T,ctx context.Context,p *usbOnlyP5)(e2eAudit,[]byte){
 t.Helper()
 code,raw,e:=e2eAdmin(ctx,p,"GET","/v1/retention/audit",nil)
 var a e2eAudit
 if e!=nil||code!=200||json.Unmarshal(raw,&a)!=nil{t.Fatalf("harness: retention audit %d %v",code,e)}
 code,res,e:=e2eAdmin(ctx,p,"GET","/v1/results",nil)
 if e!=nil||code!=200{t.Fatalf("harness: results inventory %d %v",code,e)}
 return a,res
}
// P5 keeps no coin/ledger state; record that the state file has no such key.
func e2eStateHasLedger(p *usbOnlyP5)(bool,error){
 raw,e:=os.ReadFile(filepath.Join(p.dir,"state.json"));if e!=nil{return false,e}
 var top map[string]json.RawMessage;if e=json.Unmarshal(raw,&top);e!=nil{return false,e}
 for k:=range top{l:=strings.ToLower(k);if strings.Contains(l,"coin")||strings.Contains(l,"ledger")||strings.Contains(l,"wallet"){return true,nil}}
 return false,nil
}

// ---- board / broker --------------------------------------------------------

func e2ePair(t *testing.T,ctx context.Context,p *usbOnlyP5,link *testBoardLink,id Identity)Credential{
 t.Helper()
 var v struct{Code string `json:"code"`}
 if e:=p.local(ctx,"/v1/board/pair/open",map[string]string{"classId":id.ClassID,"classLabel":id.ClassLabel},&v);e!=nil{t.Fatal("harness: pair open",e)}
 adb:=pairADB{4242,5037,filepath.Join(os.TempDir(),"adb.exe"),strings.Repeat("c",64),"R3CYA04D3LK"}
 in:=usbOnlyPairInput{Endpoint:p.logical,Pin:p.pin,BoardID:id.BoardID,ClassID:id.ClassID,Code:v.Code,ADB:adb}
 mc:=&memoryCommit{};var approveErr error
 short,cancel:=context.WithTimeout(ctx,30*time.Second);defer cancel()
 cred,e:=pairUSBOnly(short,in,link,mc.commit,io.Discard,func(req string){
  approveErr=p.local(ctx,"/v1/board/pair/approve",map[string]string{"requestId":req,"boardId":id.BoardID,"classId":id.ClassID},nil)
 })
 mc.mu.Lock();n:=mc.n;mc.mu.Unlock()
 if e!=nil||approveErr!=nil||n!=1||cred.ClassID!=id.ClassID{t.Fatalf("harness: pairing %v approve=%v commits=%d",e,approveErr,n)}
 return cred
}
func e2eObserve(link *testBoardLink,c Credential)usbObserver{
 return func(ctx context.Context)usbHealth{
  cl,e:=newBoardLinkClient(c,link);if e!=nil{return usbHealth{kind:usbUnverified}}
  s,e:=cl.readTransportState(ctx);if e!=nil{cl.Close();return usbHealth{kind:usbUnverified}}
  return usbHealth{kind:usbAvailable,client:cl,state:s}
 }
}
// Same construction as the shipped USB-only broker after a (re)start: fresh
// server-issued USB epoch, intent journal, coordinator-routed pipe ops.
func e2eBroker(t *testing.T,ctx context.Context,link *testBoardLink,c Credential)(*Broker,*usbOnlyCoordinator,*memoryJournal){
 t.Helper()
 j:=&memoryJournal{}
 h:=e2eObserve(link,c)(ctx);if h.kind!=usbAvailable{t.Fatal("harness: credential unavailable over USB link")}
 m,e:=openUSBOnlyManager(ctx,h,j);if e!=nil{t.Fatal("harness: open USB-only manager",e)}
 a,e:=newUSBOnlyCoordinator(m,e2eObserve(link,c));if e!=nil{t.Fatal("harness: coordinator",e)}
 return &Broker{credential:c,manager:m,client:h.client,usbOnly:a},a,j
}
func e2eState(ctx context.Context,b *Broker,op,args string)(SafeState,error){
 v,e:=b.run(ctx,pipeRequest{ID:1,Op:op,Args:json.RawMessage(args)});if e!=nil{return SafeState{},e}
 s,ok:=v.(SafeState);if !ok{return SafeState{},errors.New("unexpected broker output type")}
 return s,nil
}
// Exactly what the C# host does: one JSON line on the broker's private pipe.
type e2ePipeReply struct{ID uint64 `json:"id"`;OK bool `json:"ok"`;Data json.RawMessage `json:"data"`;Error string `json:"error"`}
func e2eServe(b *Broker,op string,args json.RawMessage)(e2ePipeReply,error){
 line,e:=json.Marshal(map[string]any{"id":1,"op":op,"args":args});if e!=nil{return e2ePipeReply{},e}
 var out bytes.Buffer
 if e=b.Serve(bytes.NewReader(append(line,'\n')),&out);e!=nil{return e2ePipeReply{},e}
 var r e2ePipeReply
 if e=json.NewDecoder(&out).Decode(&r);e!=nil{return r,e}
 if r.ID!=1{return r,errors.New("pipe reply id mismatch")}
 return r,nil
}
func e2eServeState(b *Broker,op string,args json.RawMessage)(SafeState,error){
 r,e:=e2eServe(b,op,args);if e!=nil{return SafeState{},e}
 if !r.OK{return SafeState{},errors.New("pipe: "+r.Error)}
 var s SafeState;if e=json.Unmarshal(r.Data,&s);e!=nil{return SafeState{},e}
 return s,nil
}
func e2eConfirmArgs(room,rid,boot string)json.RawMessage{
 b,_:=json.Marshal(map[string]string{"roomId":room,"resultId":rid,"p5Boot":boot});return b
}
func e2eFenced(t *testing.T,ctx context.Context,a *usbOnlyCoordinator)(*fencedUSBTransport,context.Context){
 t.Helper()
 a.m.mu.Lock();u,ok:=a.m.net.(*fencedUSBTransport);a.m.mu.Unlock()
 if !ok{t.Fatal("harness: broker has no fenced USB transport")}
 f,e:=u.context(ctx);if e!=nil{t.Fatal("harness: fence context",e)}
 return u,f
}
// Raw board request (bypassing the broker) with the board's own credential on
// the fenced USB board API; returns the HTTP status and body text.
func e2eRaw(ctx context.Context,c *Client,path string,body any)(int,string,error){
 raw,e:=json.Marshal(body);if e!=nil{return 0,"",e}
 q,e:=http.NewRequestWithContext(ctx,"POST","https://"+c.credential.Endpoint+"/board/v1/"+path,bytes.NewReader(raw));if e!=nil{return 0,"",e}
 q.Header.Set("Content-Type","application/json")
 if boot,ok:=ctx.Value(bootContextKey{}).(string);ok{q.Header.Set("X-Hoja-P5-Boot",boot)}
 if ep,ok:=ctx.Value(transportEpochContextKey{}).(uint64);ok{q.Header.Set("X-Hoja-Transport-Epoch",strconv.FormatUint(ep,10))}
 q.Header.Set("Authorization","Bearer "+c.credential.Token);q.Header.Set("X-Hoja-Board-ID",c.credential.BoardID)
 r,e:=c.http.Do(q);if e!=nil{return 0,"",e}
 defer r.Body.Close()
 b,_:=io.ReadAll(io.LimitReader(r.Body,4096))
 return r.StatusCode,strings.TrimSpace(string(b)),nil
}
type e2eDirect struct{code int;body,receipt string;err error}
func(d e2eDirect)String()string{return fmt.Sprintf("HTTP %d %q receipt=%s err=%v",d.code,d.body,d.receipt,d.err)}
func(d e2eDirect)refused()bool{return d.err==nil&&d.code==409&&d.body=="result review required"&&d.receipt=="missing"}
func e2eDirectOpen(t *testing.T,ctx context.Context,a *usbOnlyCoordinator,game string,seats,duration int,roster *RoomRoster)e2eDirect{
 t.Helper()
 u,fctx:=e2eFenced(t,ctx,a)
 cur,e:=u.Current(ctx);if e!=nil{return e2eDirect{err:e}}
 cmd,e:=ID();if e!=nil{t.Fatal(e)}
 code,body,e:=e2eRaw(fctx,u.client,"rooms/open",Open{cmd,cur.ExpectedRevision,game,"individual","private",seats,duration,roster})
 out:=e2eDirect{code:code,body:body,err:e}
 if rs,re:=u.ReceiptState(ctx,cmd);re==nil{out.receipt=rs.State}else{out.receipt="unreadable:"+re.Error()}
 return out
}

// Drives one complete synthetic match through the real broker and P5.
func e2ePlay(t *testing.T,ctx context.Context,p *usbOnlyP5,h *e2eHost,b *Broker,open func()(SafeState,error))(string,string,*RoomRoster,*SafeFinal){
 t.Helper()
 s,e:=open()
 if e!=nil||s.Unresolved||s.Room==nil{cur,ce:=e2eState(ctx,b,"current","{}");t.Fatalf("harness: open: %v unresolved=%v current-room=%+v current-err=%v",e,s.Unresolved,cur.Room,ce)}
 room:=s.Room.RoomID;arg:=`{"roomId":"`+room+`"}`;var roster *RoomRoster
 for _,op:=range []string{"setup","ready","start"}{
  s,e=e2eState(ctx,b,op,arg)
  if e!=nil||s.Unresolved||s.Room==nil||s.Room.RoomID!=room{calls,rej,_:=h.snapshot();t.Fatalf("harness: %s via broker: %v unresolved=%v host=%v rejected=%d",op,e,s.Unresolved,calls,rej)}
  if op=="ready"{roster=s.Room.Roster}
 }
 if s.Room.Phase!="playing"{t.Fatalf("harness: phase after start %q",s.Room.Phase)}
 if !h.finish(){t.Fatal("harness: synthetic host was not playing")}
 deadline:=time.Now().Add(40*time.Second)
 for{
  _,_,_ = e2eAdmin(ctx,p,"POST","/v1/game/recover",map[string]string{"server":h.id})
  s,e=e2eState(ctx,b,"current","{}")
  if e==nil&&s.Room!=nil&&s.Room.RoomID==room&&s.Room.Phase=="results"&&s.Room.ReviewAvailable&&s.Room.Final!=nil{return room,s.Room.ResultID,roster,s.Room.Final}
  if time.Now().After(deadline){
   calls,rej,_:=h.snapshot();phase:="";if s.Room!=nil{phase=s.Room.Phase}
   t.Fatalf("harness: result did not settle: %v phase=%q host=%v rejected=%d",e,phase,calls,rej)
  }
  time.Sleep(500*time.Millisecond)
 }
}

func e2eBins(t *testing.T)(string,string,string){
 t.Helper()
 bin:=os.Getenv("HOJA_SYNTHETIC_P5_BIN")
 if bin==""{t.Skip("opt-in P5 process integration")}
 hockey,legacy:=os.Getenv("HOJA_SYNTHETIC_P5_HOCKEY_BIN"),os.Getenv("HOJA_SYNTHETIC_P5_LEGACY_BIN")
 for _,x:=range []string{bin,hockey,legacy}{if x==""||!filepath.IsAbs(x){t.Fatal("harness: absolute HOJA_SYNTHETIC_P5_BIN, _HOCKEY_BIN and _LEGACY_BIN required")}}
 return bin,hockey,legacy
}
func e2eRosterOf(t *testing.T,args json.RawMessage)RoomRoster{
 t.Helper()
 var v struct{Roster RoomRoster `json:"roster"`};if e:=json.Unmarshal(args,&v);e!=nil{t.Fatal(e)}
 return v.Roster
}
func e2eNumbers(r RoomRoster)[]int{out:=[]int{};for _,s:=range r.Students{out=append(out,s.Number)};return out}
func e2eNames(r RoomRoster)[]string{out:=[]string{};for _,s:=range r.Students{out=append(out,s.Name)};return out}
func e2eShort(s string)string{if len(s)>8{return s[:8]};return s}

// ---- F8 + F9 per game ------------------------------------------------------

func e2eGameFlow(t *testing.T,bin,game,tag,linkedID,plainID string){
 f:=loadE2EFixture(t)
 linked,plain:=f.frame(t,linkedID),f.frame(t,plainID)
 var plainArgs struct{Game string `json:"game"`;Seats int `json:"seats"`;DurationMS int `json:"durationMs"`}
 if e:=json.Unmarshal(plain.Args,&plainArgs);e!=nil{t.Fatal(e)}
 if plainArgs.Game==""{plainArgs.Game="puzzle-bubble"}
 want:=e2eRosterOf(t,linked.Args)
 h:=newE2EHost(t,game)
 p:=startE2EP5(t,bin,h);defer p.stop()
 ctx,cancel:=context.WithTimeout(context.Background(),240*time.Second);defer cancel()
 e2eDiscover(t,ctx,p,h)
 link:=&testBoardLink{server:"127.0.0.1:28866"}
 cred:=e2ePair(t,ctx,p,link,f.Identity)
 b,a,j:=e2eBroker(t,ctx,link,cred)
 before,_:=e2eInventory(t,ctx,p)
 pfx:="E2E-F8-"+tag+"-";rfx:="E2E-F9-"+tag+"-"

 // (a) the page's open-linked frame, verbatim, through the private pipe.
 var opened SafeState
 room,rid,projected,final:=e2ePlay(t,ctx,p,h,b,func()(SafeState,error){s,e:=e2eServeState(b,linked.Op,linked.Args);opened=s;return s,e})
 afterOpen,_:=e2eInventory(t,ctx,p)
 e2eResult(t,rfx+"OPEN-LINKED",opened.Room!=nil&&opened.Room.Game==game&&opened.Room.Seats==len(want.Students)&&afterOpen.FrozenRosters==before.FrozenRosters+1&&afterOpen.FrozenSeats==before.FrozenSeats+len(want.Students),
  "pipe frame %s opened room %s phase=%s; P5 frozen rosters %d->%d seats %d->%d",linked.ID,e2eShort(room),opened.Room.Phase,before.FrozenRosters,afterOpen.FrozenRosters,before.FrozenSeats,afterOpen.FrozenSeats)
 _,_,hostNames:=h.snapshot()
 e2eResult(t,rfx+"ROSTER-FROZEN",projected!=nil&&reflect.DeepEqual(*projected,want)&&reflect.DeepEqual(hostNames,e2eNames(want)),
  "broker projection roster equals page roster=%v; game host received frozen roster names=%v (count %d)",projected!=nil&&reflect.DeepEqual(*projected,want),reflect.DeepEqual(hostNames,e2eNames(want)),len(hostNames))

 // (b) result acked -> current reviewAvailable && !resultReviewed, final over roster numbers.
 // Final numbers: bubble in final.students, hockey per duel in final.hockey.matches (mirrored).
 nums:=[]int{}
 if final!=nil{
  // P5 mirrors hockey match students into final.students (board_final.go:11),
  // so count the per-duel list only for hockey, final.students otherwise.
  if final.Hockey!=nil{for _,m:=range final.Hockey.Matches{for _,s:=range m.Students{nums=append(nums,s.Number)}}}else{for _,s:=range final.Students{nums=append(nums,s.Number)}}
 }
 sort.Ints(nums);wantNums:=e2eNumbers(want);sort.Ints(wantNums)
 s,e:=e2eState(ctx,b,"current","{}")
 e2eResult(t,pfx+"RESULT-ACKED",e==nil&&s.Room!=nil&&s.Room.RoomID==room&&s.Room.ResultID==rid&&s.Room.ReviewAvailable&&!s.Room.ResultReviewed&&s.ControlReady&&reflect.DeepEqual(nums,wantNums),
  "room %s result %s phase=results reviewAvailable=true resultReviewed=false final-numbers=%v roster-numbers=%v err=%v",e2eShort(room),e2eShort(rid),nums,wantNums,e)
 boot1:=s.P5Boot

 // (c) broker pre-check: open/open-linked refused before journaling.
 _,eLinked:=b.run(ctx,pipeRequest{ID:1,Op:linked.Op,Args:linked.Args})
 _,ePlain:=b.run(ctx,pipeRequest{ID:1,Op:plain.Op,Args:plain.Args})
 pipeR,pipeErr:=e2eServe(b,linked.Op,linked.Args)
 e2eResult(t,pfx+"BROKER-OPEN-REFUSED",errors.Is(eLinked,errResultReviewRequired)&&errors.Is(ePlain,errResultReviewRequired)&&j.i==nil&&pipeErr==nil&&!pipeR.OK&&pipeR.Error=="operation-unavailable",
  "open-linked=%v open=%v journal-empty=%v pipe-ok=%v pipe-error=%q",eLinked,ePlain,j.i==nil,pipeR.OK,pipeR.Error)
 // (c) direct P5 API bypass with the board credential: 409 + no side effect.
 dPlain:=e2eDirectOpen(t,ctx,a,plainArgs.Game,plainArgs.Seats,plainArgs.DurationMS,nil)
 dLinked:=e2eDirectOpen(t,ctx,a,game,len(want.Students),plainArgs.DurationMS,&want)
 e2eResult(t,pfx+"P5-OPEN-REFUSED",dPlain.refused()&&dLinked.refused(),"direct rooms/open plain: %s; linked: %s",dPlain,dLinked)

 // (f) P5 restart after ack, before review: still required, still confirmable.
 e2eRestart(t,ctx,p,h,bin)
 b,a,j=e2eBroker(t,ctx,link,cred)
 s,e=e2eState(ctx,b,"current","{}")
 _,eAgain:=b.run(ctx,pipeRequest{ID:1,Op:linked.Op,Args:linked.Args})
 dAgain:=e2eDirectOpen(t,ctx,a,plainArgs.Game,plainArgs.Seats,plainArgs.DurationMS,nil)
 e2eResult(t,pfx+"RESTART-STILL-REQUIRED",e==nil&&s.P5Boot!=boot1&&s.Room!=nil&&s.Room.RoomID==room&&s.Room.ResultID==rid&&s.Room.ReviewAvailable&&!s.Room.ResultReviewed&&errors.Is(eAgain,errResultReviewRequired)&&j.i==nil&&dAgain.refused(),
  "new boot=%v same room/result=%v reviewable=%v broker-open=%v direct=%s err=%v",s.P5Boot!=boot1,s.Room!=nil&&s.Room.ResultID==rid,s.Room!=nil&&s.Room.ReviewAvailable&&!s.Room.ResultReviewed,eAgain,dAgain,e)
 boot2:=s.P5Boot
 stale,staleErr:=e2eServe(b,"confirm-result-review",e2eConfirmArgs(room,rid,boot1))
 s,e=e2eState(ctx,b,"current","{}")
 e2eResult(t,pfx+"STALE-BOOT-REFUSED",staleErr==nil&&!stale.OK&&e==nil&&s.Room!=nil&&!s.Room.ResultReviewed,"confirm with pre-restart p5Boot: ok=%v error=%q; still unreviewed=%v",stale.OK,stale.Error,s.Room!=nil&&!s.Room.ResultReviewed)

 // (d) exact confirm through the pipe; (g) ledger/result inventory unchanged.
 invA,resA:=e2eInventory(t,ctx,p)
 cr,ce:=e2eServe(b,"confirm-result-review",e2eConfirmArgs(room,rid,boot2))
 var reply map[string]any
 if ce==nil&&cr.OK{_ = json.Unmarshal(cr.Data,&reply)}
 s,e=e2eState(ctx,b,"current","{}")
 e2eResult(t,pfx+"CONFIRM",ce==nil&&cr.OK&&len(reply)==2&&reply["reviewed"]==true&&reply["deletionAuthorized"]==false&&e==nil&&s.Room!=nil&&s.Room.RoomID==room&&s.Room.ResultReviewed,
  "pipe confirm-result-review {roomId,resultId,p5Boot} reply=%v current.resultReviewed=%v err=%v/%v",reply,s.Room!=nil&&s.Room.ResultReviewed,ce,e)
 invB,resB:=e2eInventory(t,ctx,p)
 ledger,le:=e2eStateHasLedger(p)
 e2eResult(t,pfx+"NO-LEDGER-CHANGE",invA.Rooms==invB.Rooms&&invA.Results==invB.Results&&invA.FrozenRosters==invB.FrozenRosters&&invA.FrozenSeats==invB.FrozenSeats&&invB.UnreviewedCompleted==invA.UnreviewedCompleted-1&&invB.Unacknowledged==0&&!invA.DeletionAuthorized&&!invB.DeletionAuthorized&&bytes.Equal(resA,resB)&&le==nil&&!ledger,
  "rooms %d->%d results %d->%d frozen %d->%d unreviewed %d->%d deletionAuthorized=%v results-inventory-identical=%v p5-ledger-keys=%v(%v)",invA.Rooms,invB.Rooms,invA.Results,invB.Results,invA.FrozenRosters,invB.FrozenRosters,invA.UnreviewedCompleted,invB.UnreviewedCompleted,invB.DeletionAuthorized,bytes.Equal(resA,resB),ledger,le)

 // (f) receipt durable across another restart; then the next open succeeds.
 e2eRestart(t,ctx,p,h,bin)
 b,_,_=e2eBroker(t,ctx,link,cred)
 s,e=e2eState(ctx,b,"current","{}")
 e2eResult(t,pfx+"RECEIPT-DURABLE",e==nil&&s.Room!=nil&&s.Room.RoomID==room&&s.Room.ResultID==rid&&s.Room.ResultReviewed,"after P5 restart room %s reviewed=%v err=%v",e2eShort(room),s.Room!=nil&&s.Room.ResultReviewed,e)
 next,ne:=e2eServeState(b,linked.Op,linked.Args)
 e2eResult(t,rfx+"NEXT-OPEN",ne==nil&&next.Room!=nil&&next.Room.RoomID!=room&&next.Room.Phase=="reserved"&&!next.Unresolved,"open-linked after review: err=%v new-room=%v",ne,next.Room!=nil&&next.Room.RoomID!=room)
 if errors.Is(ctx.Err(),context.DeadlineExceeded){t.Fatal("harness: timeout")}
}

func TestP3E2EBubbleReviewAndLinkedRosterP5Process(t *testing.T){
 bin,_,_:=e2eBins(t)
 e2eGameFlow(t,bin,"puzzle-bubble","BUBBLE","BUBBLE-OPEN-LINKED","BUBBLE-OPEN-PLAIN")
}
func TestP3E2EHockeyReviewAndLinkedRosterP5Process(t *testing.T){
 _,hockey,_:=e2eBins(t)
 e2eGameFlow(t,hockey,"air-hockey","HOCKEY","HOCKEY-OPEN-LINKED","HOCKEY-OPEN-PLAIN")
}

// ---- (e) stuck board: legacy P5 (no server gate) -> candidate upgrade --------
//
// The real migration case: a board ran on P5 561c92c, opened a second room by a
// path that bypassed the (UI-only) review, reviewed only the newer room, and the
// older unreviewed result became invisible. After upgrading P5 in place (same
// state file), the candidate must project the oldest unreviewed result, refuse
// opens, settle it through the unchanged broker flow and delete nothing.
func TestP3E2EStuckBoardLegacyUpgradeP5Process(t *testing.T){
 bin,_,legacy:=e2eBins(t)
 f:=loadE2EFixture(t);linked:=f.frame(t,"BUBBLE-OPEN-LINKED")
 h:=newE2EHost(t,"puzzle-bubble")
 p:=startE2EP5(t,legacy,h);defer p.stop()
 ctx,cancel:=context.WithTimeout(context.Background(),240*time.Second);defer cancel()
 e2eDiscover(t,ctx,p,h)
 link:=&testBoardLink{server:"127.0.0.1:28866"}
 cred:=e2ePair(t,ctx,p,link,f.Identity)
 b,a,j:=e2eBroker(t,ctx,link,cred)
 roomA,ridA,_,_:=e2ePlay(t,ctx,p,h,b,func()(SafeState,error){return e2eServeState(b,linked.Op,linked.Args)})
 // The broker pre-check holds even on the legacy P5 (it projects review fields).
 _,eBroker:=b.run(ctx,pipeRequest{ID:1,Op:linked.Op,Args:linked.Args})
 brokerHeld:=errors.Is(eBroker,errResultReviewRequired)&&j.i==nil
 // Legacy P5 has no server gate: a direct API open bypasses the UI review.
 d:=e2eDirectOpen(t,ctx,a,"puzzle-bubble",2,60000,nil)
 if d.err!=nil||d.code!=200{t.Fatalf("harness: legacy P5 direct open expected to succeed (no server gate): %s",d)}
 roomB,ridB,_,_:=e2ePlay(t,ctx,p,h,b,func()(SafeState,error){return e2eState(ctx,b,"current","{}")})
 s,e:=e2eState(ctx,b,"current","{}")
 if e!=nil||s.Room==nil||s.Room.RoomID!=roomB{t.Fatalf("harness: legacy current %v",e)}
 cr,ce:=e2eServe(b,"confirm-result-review",e2eConfirmArgs(roomB,ridB,s.P5Boot))
 s,e=e2eState(ctx,b,"current","{}")
 hidden:=ce==nil&&cr.OK&&e==nil&&s.Room!=nil&&s.Room.RoomID==roomB&&s.Room.ResultReviewed
 e2eResult(t,"E2E-F8-STUCK-LEGACY-SETUP",brokerHeld&&hidden,"legacy P5: broker pre-check held=%v (%v); direct open bypass created room %s; newer room reviewed, older %s unreviewed and hidden from current=%v",brokerHeld,eBroker,e2eShort(roomB),e2eShort(roomA),hidden)
 invLegacy,resLegacy:=e2eInventory(t,ctx,p)

 // In-place upgrade: same state file, config and pairing; new binary.
 e2eRestart(t,ctx,p,h,bin)
 b,a,j=e2eBroker(t,ctx,link,cred)
 s,e=e2eState(ctx,b,"current","{}")
 e2eResult(t,"E2E-F8-STUCK-OLDEST-PROJECTED",e==nil&&s.Room!=nil&&s.Room.RoomID==roomA&&s.Room.ResultID==ridA&&s.Room.ReviewAvailable&&!s.Room.ResultReviewed&&s.ControlReady,
  "candidate P5 projects older room %s (reviewAvailable=%v reviewed=%v) instead of newer %s err=%v",e2eShort(roomA),s.Room!=nil&&s.Room.ReviewAvailable,s.Room!=nil&&s.Room.ResultReviewed,e2eShort(roomB),e)
 _,eBroker=b.run(ctx,pipeRequest{ID:1,Op:linked.Op,Args:linked.Args})
 d=e2eDirectOpen(t,ctx,a,"puzzle-bubble",2,60000,nil)
 e2eResult(t,"E2E-F8-STUCK-OPEN-REFUSED",errors.Is(eBroker,errResultReviewRequired)&&j.i==nil&&d.refused(),"broker=%v direct=%s",eBroker,d)
 cr,ce=e2eServe(b,"confirm-result-review",e2eConfirmArgs(roomA,ridA,s.P5Boot))
 s,e=e2eState(ctx,b,"current","{}")
 e2eResult(t,"E2E-F8-STUCK-SETTLED",ce==nil&&cr.OK&&e==nil&&s.Room!=nil&&s.Room.RoomID==roomB&&s.Room.ResultReviewed,"confirm older room ok=%v; current back to newer reviewed room=%v err=%v/%v",cr.OK,s.Room!=nil&&s.Room.RoomID==roomB&&s.Room.ResultReviewed,ce,e)
 invAfter,resAfter:=e2eInventory(t,ctx,p)
 next,ne:=e2eServeState(b,linked.Op,linked.Args)
 e2eResult(t,"E2E-F8-STUCK-NEXT-OPEN",ne==nil&&next.Room!=nil&&next.Room.RoomID!=roomA&&next.Room.RoomID!=roomB&&next.Room.Phase=="reserved","open-linked after settling: err=%v",ne)
 e2eResult(t,"E2E-F8-STUCK-NO-DELETION",invLegacy.Results==2&&invAfter.Results==2&&invAfter.Rooms==invLegacy.Rooms&&invAfter.UnreviewedCompleted==0&&!invAfter.DeletionAuthorized&&bytes.Equal(resLegacy,resAfter),
  "results %d->%d rooms %d->%d unreviewed-after=%d deletionAuthorized=%v results-inventory-identical=%v",invLegacy.Results,invAfter.Results,invLegacy.Rooms,invAfter.Rooms,invAfter.UnreviewedCompleted,invAfter.DeletionAuthorized,bytes.Equal(resLegacy,resAfter))
 if errors.Is(ctx.Err(),context.DeadlineExceeded){t.Fatal("harness: timeout")}
}
