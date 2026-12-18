package nativeboard

import(
 "bytes"
 "context"
 "crypto/sha256"
 "crypto/x509"
 "encoding/hex"
 "encoding/json"
 "encoding/pem"
 "errors"
 "io"
 "net"
 "net/http"
 "net/netip"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "sync"
 "testing"
 "time"
)

type usbOnlyP5 struct{
 t *testing.T
 bin,dir,cfg,board,endpoint,admin,logical,pin string
 cmd *exec.Cmd
}
func startUSBOnlyP5(t *testing.T,bin string)*usbOnlyP5{
 t.Helper()
 addrs,e:=net.InterfaceAddrs();if e!=nil{t.Fatal(e)}
 ip:=""
 for _,a:=range addrs{p,e:=netip.ParsePrefix(a.String());if e==nil&&p.Addr().Is4()&&p.Addr().IsPrivate(){ip=p.Addr().String();break}}
 if ip==""{t.Fatal("private runner IP unavailable")}
 dir:=t.TempDir();write:=func(name string,data []byte)string{t.Helper();p:=filepath.Join(dir,name);if e:=os.WriteFile(p,data,0600);e!=nil{t.Fatal(e)};return p}
 enc:=func(v any)[]byte{b,_:=json.Marshal(v);return b}
 cert:=privateBoardTLS(t,ip,false);sum:=sha256.Sum256(cert.Certificate[0])
 key,e:=x509.MarshalPKCS8PrivateKey(cert.PrivateKey);if e!=nil{t.Fatal(e)}
 cp:=write("cert.pem",pem.EncodeToMemory(&pem.Block{Type:"CERTIFICATE",Bytes:cert.Certificate[0]}))
 kp:=write("key.pem",pem.EncodeToMemory(&pem.Block{Type:"PRIVATE KEY",Bytes:key}))
 p:=&usbOnlyP5{t:t,bin:bin,dir:dir,admin:strings.Repeat("a",64),logical:ip+":28864",pin:hex.EncodeToString(sum[:])}
 p.cfg=write("main.json",enc(map[string]any{"adminToken":p.admin,"allowLoopback":true,"servers":map[string]any{"synthetic":map[string]any{"network":"local","capacity":2,"qualified":false,"externalUsed":0,"games":map[string]int{"puzzle-bubble":2}}}}))
 p.board=write("board.json",enc(map[string]any{"bind":p.logical,"cert":cp,"key":kp,"usbLoopback":true,"dualTransport":true}))
 p.start();return p
}
func(p *usbOnlyP5)start(){
 t:=p.t;t.Helper()
 ln,e:=net.Listen("tcp4","127.0.0.1:0");if e!=nil{t.Fatal(e)};p.endpoint=ln.Addr().String();ln.Close()
 p.cmd=exec.Command(p.bin,"-listen",p.endpoint,"-config",p.cfg,"-state",filepath.Join(p.dir,"state.json"),"-board-config",p.board)
 var log bytes.Buffer;p.cmd.Stdout=&log;p.cmd.Stderr=&log
 if e=p.cmd.Start();e!=nil{t.Fatal(e)}
 until:=time.Now().Add(8*time.Second)
 for{
  c1,e1:=net.DialTimeout("tcp4",p.endpoint,200*time.Millisecond);c2,e2:=net.DialTimeout("tcp4","127.0.0.1:28866",200*time.Millisecond)
  if c1!=nil{c1.Close()};if c2!=nil{c2.Close()}
  if e1==nil&&e2==nil{return}
  if time.Now().After(until){t.Fatal("P5 did not start")};time.Sleep(50*time.Millisecond)
 }
}
func(p *usbOnlyP5)stop(){if p.cmd!=nil{_ = p.cmd.Process.Kill();_ = p.cmd.Wait();p.cmd=nil}}
func(p *usbOnlyP5)local(ctx context.Context,path string,v any,out any)error{
 b,_:=json.Marshal(v)
 q,e:=http.NewRequestWithContext(ctx,"POST","http://"+p.endpoint+path,bytes.NewReader(b));if e!=nil{return e}
 q.Header.Set("Authorization","Bearer "+p.admin);q.Header.Set("Content-Type","application/json")
 res,e:=(&http.Client{Timeout:3*time.Second,Transport:&http.Transport{Proxy:nil}}).Do(q);if e!=nil{return e};defer res.Body.Close()
 if res.StatusCode!=200{return &HTTPError{res.StatusCode}}
 if out==nil{return nil}
 return json.NewDecoder(io.LimitReader(res.Body,4096)).Decode(out)
}
type memoryCommit struct{mu sync.Mutex;n int;c Credential;p usbOnlyProfile}
func(m *memoryCommit)commit(c Credential,p usbOnlyProfile)error{m.mu.Lock();defer m.mu.Unlock();m.n++;m.c=c;m.p=p;return nil}

// Actual pinned P5 process with dual/usb-loopback board config, the exact
// configuration usbadmin3 serves on the phone. The injected stream reaches
// the fixed 127.0.0.1:28866 listener only; no device, ADB daemon, Supabase
// or school network. Exercises pairing commit, re-pairing the same board ID
// after token loss, rejection paths, loss/return, epoch fencing, P5 restart.
func TestPinnedP5ProcessUSBOnly(t *testing.T){
 bin:=os.Getenv("HOJA_SYNTHETIC_P5_BIN")
 if bin==""{t.Skip("opt-in P5 process integration")}
 if !filepath.IsAbs(bin){t.Fatal("absolute pinned P5 binary required")}
 p:=startUSBOnlyP5(t,bin);defer p.stop()
 ctx,cancel:=context.WithTimeout(context.Background(),150*time.Second);defer cancel()
 link:=&testBoardLink{server:"127.0.0.1:28866"}
 board:=strings.Repeat("b",48);class:="field-class";label:="Synthetic"
 adb:=pairADB{4242,5037,filepath.Join(os.TempDir(),"adb.exe"),strings.Repeat("c",64),"R3CYA04D3LK"}
 input:=func(code string)usbOnlyPairInput{return usbOnlyPairInput{p.logical,p.pin,board,class,code,adb}}
 open:=func(classID string)string{t.Helper();var v struct{Code string `json:"code"`};if e:=p.local(ctx,"/v1/board/pair/open",map[string]string{"classId":classID,"classLabel":label},&v);e!=nil{t.Fatal("pair open",e)};return v.Code}
 approveLater:=func(boardID,classID string,expectOK bool)func(string){
  return func(req string){go func(){
   time.Sleep(2500*time.Millisecond) // claims before approval must be refused, not consumed
   e:=p.local(ctx,"/v1/board/pair/approve",map[string]string{"requestId":req,"boardId":boardID,"classId":classID},nil)
   if (e==nil)!=expectOK{t.Error("approval outcome",e)}
  }()}
 }

 // 1. Wrong pin: TLS refuses before any pairing request reaches P5.
 code:=open(class);bad:=input(code);bad.Pin=strings.Repeat("f",64);mc:=&memoryCommit{};var out bytes.Buffer
 if _,e:=pairUSBOnly(ctx,bad,link,mc.commit,&out,nil);e==nil||mc.n!=0{t.Fatal("wrong pin paired")}
 // 2. Normal approved pairing, explicit existing board ID; commit precedes use.
 out.Reset();first,e:=pairUSBOnly(ctx,input(code),link,mc.commit,&out,approveLater(board,class,true))
 if e!=nil||mc.n!=1||mc.c!=first||first.ClassID!=class||first.BoardID!=board{t.Fatal("pairing",e,mc.n)}
 lines:=strings.Split(strings.TrimSpace(out.String()),"\n")
 if len(lines)!=3||!strings.HasPrefix(lines[0],"USB_ONLY_PAIR_REQUESTED boardId="+board)||lines[1]!="USB_ONLY_PAIR_COMMITTED classId="+class||lines[2]!="USB_ONLY_PAIR_VERIFIED"{t.Fatal("stage output",out.String())}
 for _,secret:=range []string{first.Token,first.Pin,code}{if strings.Contains(out.String(),secret){t.Fatal("secret in output")}}
 // 3. A different board ID cannot take the bound class.
 other:=input(open(class));other.BoardID=strings.Repeat("e",48);mc2:=&memoryCommit{}
 short,c2:=context.WithTimeout(ctx,8*time.Second)
 if _,e=pairUSBOnly(short,other,link,mc2.commit,io.Discard,approveLater(other.BoardID,class,false));e==nil||mc2.n!=0{c2();t.Fatal("other board took class")}
 c2();_ = p.local(ctx,"/v1/board/revoke",map[string]string{"boardId":other.BoardID},nil)
 // 4. Expected class mismatch: issued token is refused, never committed.
 wrong:=input(open(class));wrong.ClassID="other-class";mc3:=&memoryCommit{}
 if _,e=pairUSBOnly(ctx,wrong,link,mc3.commit,io.Discard,approveLater(board,class,true));e==nil||mc3.n!=0{t.Fatal("class mismatch committed")}
 // 5. Token-loss recovery: same board/class re-pair; previous token revoked.
 mc4:=&memoryCommit{}
 cred,e:=pairUSBOnly(ctx,input(open(class)),link,mc4.commit,io.Discard,approveLater(board,class,true))
 if e!=nil||mc4.n!=1||cred.Token==first.Token||cred.BoardID!=board{t.Fatal("re-pair",e)}
 old,_:=newBoardLinkClient(first,link);if _,e=old.Me(ctx);e==nil{t.Fatal("previous token still valid")};old.Close()

 observe:=func(c Credential)usbObserver{
  return func(ctx context.Context)usbHealth{
   if link.offline.Load(){return usbHealth{kind:usbUnavailable}}
   cl,e:=newBoardLinkClient(c,link);if e!=nil{return usbHealth{kind:usbUnverified}}
   s,e:=cl.readTransportState(ctx);if e!=nil{cl.Close();return usbHealth{kind:usbUnverified}}
   return usbHealth{kind:usbAvailable,client:cl,state:s}
  }
 }
 // 6. Wrong token / other board identity is not available at open.
 badTok:=cred;badTok.Token=strings.Repeat("9",64)
 if h:=observe(badTok)(ctx);h.kind==usbAvailable{t.Fatal("wrong token authenticated")}
 badBoard:=cred;badBoard.BoardID=strings.Repeat("e",48)
 if h:=observe(badBoard)(ctx);h.kind==usbAvailable{t.Fatal("other board authenticated")}
 badClass:=cred;badClass.ClassID="other-class"
 if h:=observe(badClass)(ctx);h.kind==usbAvailable{t.Fatal("other class authenticated")}
 // 7. Restore from the committed credential (restart after host stdin EOF).
 restored:=mc4.c
 openBroker:=func()(*Broker,*usbOnlyCoordinator,*memoryJournal){
  t.Helper();j:=&memoryJournal{}
  h:=observe(restored)(ctx);if h.kind!=usbAvailable{t.Fatal("restored credential unavailable")}
  m,e:=openUSBOnlyManager(ctx,h,j);if e!=nil{t.Fatal("open",e)}
  a,e:=newUSBOnlyCoordinator(m,observe(restored));if e!=nil{t.Fatal(e)}
  return &Broker{credential:restored,manager:m,client:h.client,usbOnly:a},a,j
 }
 // First board launch with the cable absent, then actual authenticated P5
 // over the injected local link. No physical ADB/Windows hardware here.
 b:=&Broker{credential:restored};j:=&memoryJournal{}
 var a *usbOnlyCoordinator
 b.usbStartup=&usbOnlyStartup{observe:observe(restored),activate:func(ctx context.Context,h usbHealth)error{
  m,e:=openUSBOnlyManager(ctx,h,j);if e!=nil{return e}
  a,e=newUSBOnlyCoordinator(m,observe(restored));if e!=nil{return e}
  b.manager=m;b.client=h.client;b.usbOnly=a;return nil
 }}
 call:=func(b *Broker,op,args string)(any,error){return b.run(ctx,pipeRequest{1,op,json.RawMessage(args)})}
 link.offline.Store(true)
 for i:=0;i<3;i++{v,e:=call(b,"identity","{}");if e!=nil||v.(map[string]bool)["usbWaiting"]!=true{t.Fatal("cold waiting",v,e)}}
 if _,e:=call(b,"current","{}");e==nil||b.manager!=nil||j.i!=nil{t.Fatal("cold-start command/read gate")}
 link.offline.Store(false)
 if v,e:=call(b,"identity","{}");e!=nil||v.(Identity).ClassID!=class||a==nil||b.usbStartup!=nil{t.Fatal("cold-start identity",v,e)}
 t.Log("PASS cold USB startup wait then actual P5 identity and single fence")
 if v,e:=call(b,"current","{}");e!=nil||v.(SafeState).Kind!="native-board-state-v1"{t.Fatal("current",v,e)}
 // 8. Uncertain/failed mutation: intent retained, no automatic resend, new
 //    commands blocked until the teacher's explicit recover.
 if _,e=call(b,"open",`{"game":"puzzle-bubble","seats":2,"durationMs":30000}`);e==nil||j.i==nil{t.Fatal("expected unavailable host with retained intent")}
 if _,e=call(b,"open",`{"game":"puzzle-bubble","seats":2,"durationMs":30000}`);e==nil{t.Fatal("second command while unresolved")}
 link.offline.Store(true)
 // F2: the first loss observation blocks at once; the second confirms it.
 if v,_:=a.step(ctx);v!="checking"{t.Fatal("first loss not blocked",v)}
 if _,e=call(b,"current","{}");e==nil{t.Fatal("unconfirmed-loss read allowed")}
 if v,_:=a.step(ctx);v!="offline"{t.Fatal("loss not detected",v)}
 if _,e=call(b,"current","{}");e==nil{t.Fatal("offline read allowed")}
 if _,e=call(b,"recover","{}");e==nil{t.Fatal("offline recover allowed")}
 link.offline.Store(false)
 if v,e:=a.step(ctx);e!=nil||v!="usb"{t.Fatal("return",v,e)}
 if v,e:=call(b,"current","{}");e!=nil||!v.(SafeState).Unresolved||v.(SafeState).Recovery!="missing"{t.Fatal("unresolved after return",v,e)}
 if v,e:=call(b,"recover","{}");e!=nil||v.(SafeState).Unresolved||j.i!=nil{t.Fatal("explicit recover",v,e)}
 // 9. A second broker instance fences out the first (no parallel senders).
 b2,a2,_:=openBroker()
 if v,_:=a.step(ctx);v!="hold"{t.Fatal("stale instance not fenced",v)}
 if _,e=call(b,"current","{}");e==nil{t.Fatal("stale instance read")}
 a.m.mu.Lock();a.m.net=&fencedUSBTransport{client:b2.client,fence:a.fence};a.m.mu.Unlock()
 if _,e=a.m.net.Current(ctx);e==nil{t.Fatal("P5 accepted superseded epoch")}
 if v,e:=call(b2,"current","{}");e!=nil{t.Fatal("current instance",v,e)}
 // 10. P5 restart (F3): same pinned identity, new boot and the server fence
 //     still exactly ours => fresh epoch on the new boot, nothing re-sent.
 before:=a2.fence
 p.stop();p.start()
 if v,e:=a2.step(ctx);e!=nil||v!="usb"||a2.fence.Boot==before.Boot||a2.fence.Epoch!=before.Epoch+1{t.Fatal("verified P5 restart not recovered",v,e,a2.fence)}
 if v,e:=call(b2,"current","{}");e!=nil||v.(SafeState).P5Boot!=a2.fence.Boot{t.Fatal("current after restart",v,e)}
 if j.i!=nil{t.Fatal("journal changed by restart recovery")}
 t.Log("PASS F3 P5 restart recovered with fresh epoch, no resend")
 b3,_,_:=openBroker()
 if v,e:=call(b3,"current","{}");e!=nil||v.(SafeState).P5Boot==before.Boot{t.Fatal("re-verified broker after restart",v,e)}
 // 11. Clean EOF on the pipe; credential unaffected and reusable.
 var pipe bytes.Buffer
 if e=b3.Serve(strings.NewReader(`{"id":1,"op":"identity","args":{}}`+"\n"),&pipe);e!=nil||!strings.Contains(pipe.String(),`"ok":true`){t.Fatal("pipe",e,pipe.String())}
 if strings.Contains(pipe.String(),restored.Token){t.Fatal("token on pipe")}
 if h:=observe(restored)(ctx);h.kind!=usbAvailable{t.Fatal("credential lost after EOF")}
 if errors.Is(ctx.Err(),context.DeadlineExceeded){t.Fatal("timeout")}
}
