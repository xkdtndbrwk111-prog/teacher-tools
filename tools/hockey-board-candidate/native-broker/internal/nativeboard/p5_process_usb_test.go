package nativeboard

import (
 "bytes"
 "context"
 "crypto/sha256"
 "crypto/x509"
 "encoding/hex"
 "encoding/json"
 "encoding/pem"
 "io"
 "net"
 "net/http"
 "net/netip"
 "os"
 "os/exec"
 "path/filepath"
 "runtime"
 "strings"
 "testing"
 "time"
)

// Only the explicitly pinned CI P5 binary is launched. No device, ADB daemon,
// actual Supabase or school network. The injected board stream is loopback.
func TestPinnedP5ProcessUSB(t *testing.T){
 bin:=os.Getenv("HOJA_SYNTHETIC_P5_BIN")
 if bin==""{t.Skip("opt-in P5 process integration")}
 if runtime.GOOS!="linux"||!filepath.IsAbs(bin){t.Fatal("isolated Linux runner required")}
 addrs,e:=net.InterfaceAddrs();if e!=nil{t.Fatal(e)}
 ip:=""
 for _,a:=range addrs{p,e:=netip.ParsePrefix(a.String());if e==nil&&p.Addr().Is4()&&p.Addr().IsPrivate(){ip=p.Addr().String();break}}
 if ip==""{t.Fatal("private runner IP unavailable")}
 dir:=t.TempDir();write:=func(name string,data []byte)string{t.Helper();p:=filepath.Join(dir,name);if e:=os.WriteFile(p,data,0600);e!=nil{t.Fatal(e)};return p}
 enc:=func(v any)[]byte{t.Helper();b,e:=json.Marshal(v);if e!=nil{t.Fatal(e)};return b}
 cert:=privateBoardTLS(t,ip,false);sum:=sha256.Sum256(cert.Certificate[0])
 key,e:=x509.MarshalPKCS8PrivateKey(cert.PrivateKey);if e!=nil{t.Fatal(e)}
 cp:=write("cert.pem",pem.EncodeToMemory(&pem.Block{Type:"CERTIFICATE",Bytes:cert.Certificate[0]}))
 kp:=write("key.pem",pem.EncodeToMemory(&pem.Block{Type:"PRIVATE KEY",Bytes:key}))
 admin:=strings.Repeat("a",64);id:=strings.Repeat("b",48)
 cfg:=write("main.json",enc(map[string]any{"adminToken":admin,"allowLoopback":true,"servers":map[string]any{"synthetic":map[string]any{"network":"local","capacity":2,"qualified":false,"externalUsed":0,"games":map[string]int{"puzzle-bubble":2}}}}))
 logical:=ip+":28864"
 board:=write("board.json",enc(map[string]any{"bind":logical,"cert":cp,"key":kp,"usbLoopback":true,"dualTransport":true}))
 ln,e:=net.Listen("tcp4","127.0.0.1:0");if e!=nil{t.Fatal(e)}
 endpoint:=ln.Addr().String();ln.Close()
 ctx,cancel:=context.WithTimeout(context.Background(),35*time.Second);defer cancel()
 cmd:=exec.CommandContext(ctx,bin,"-listen",endpoint,"-config",cfg,"-state",filepath.Join(dir,"state.json"),"-board-config",board)
 var log bytes.Buffer;cmd.Stdout=&log;cmd.Stderr=&log
 if e=cmd.Start();e!=nil{t.Fatal(e)}
 defer func(){_ = cmd.Process.Kill();_ = cmd.Wait()}()
 client:=&http.Client{Timeout:2*time.Second,Transport:&http.Transport{Proxy:nil}}
 local:=func(path string,v any,out any)error{
  q,e:=http.NewRequestWithContext(ctx,"POST","http://"+endpoint+path,bytes.NewReader(enc(v)));if e!=nil{return e}
  q.Header.Set("Authorization","Bearer "+admin);q.Header.Set("Content-Type","application/json")
  res,e:=client.Do(q);if e!=nil{return e};defer res.Body.Close()
  if res.StatusCode!=200{return &HTTPError{res.StatusCode}}
  return json.NewDecoder(io.LimitReader(res.Body,4096)).Decode(out)
 }
 until:=time.Now().Add(8*time.Second)
 for {c,e:=(&net.Dialer{}).DialContext(ctx,"tcp4",endpoint);if e==nil{c.Close();break};if time.Now().After(until){t.Fatal("P5 did not start")};time.Sleep(50*time.Millisecond)}
 var pair struct{Code string `json:"code"`}
 if e=local("/v1/board/pair/open",map[string]string{"classId":"synthetic-class","classLabel":"Synthetic"},&pair);e!=nil{t.Fatal("pair open",e)}
 link:=&testBoardLink{server:"127.0.0.1:28866"}
 cred:=Credential{Endpoint:logical,Pin:hex.EncodeToString(sum[:]),BoardID:id}
 c,e:=newBoardLinkClient(cred,link);if e!=nil{t.Fatal(e)}
 req,e:=c.RequestPair(ctx,pair.Code);if e!=nil{t.Fatal(e)}
 var approval map[string]any
 if e=local("/v1/board/pair/approve",map[string]string{"requestId":req.RequestID,"boardId":id,"classId":"synthetic-class"},&approval);e!=nil{t.Fatal("approve",e)}
 cred,e=c.ClaimPair(ctx,req);c.Close();if e!=nil{t.Fatal(e)}
 c,e=newBoardLinkClient(cred,link);if e!=nil{t.Fatal(e)};defer c.Close()
 state,e:=c.readTransportState(ctx);if e!=nil||state.Fence.Epoch!=0{t.Fatal("initial state",e)}
 first,e:=c.activateUSB(ctx,state.Boot,strings.Repeat("c",48),0);if e!=nil{t.Fatal(e)}
 v,e:=first.Current(ctx);if e!=nil||v.P5Boot!=state.Boot||v.Revision==0{t.Fatal("first projection",e)}
 link.offline.Store(true);if _,e=first.Current(ctx);e==nil{t.Fatal("offline accepted")}
 link.offline.Store(false)
 state,e=c.readTransportState(ctx);if e!=nil||state.Fence.Epoch!=1{t.Fatal("reconnect state",e)}
 second,e:=c.activateUSB(ctx,state.Boot,strings.Repeat("d",48),1);if e!=nil{t.Fatal(e)}
 if _,e=first.Current(ctx);e==nil{t.Fatal("old epoch accepted")}
 if _,e=second.Current(ctx);e!=nil{t.Fatal("fresh epoch denied",e)}
 if _,e=c.activateUSB(ctx,state.Boot,strings.Repeat("c",48),0);e==nil{t.Fatal("stale activation accepted")}
 j:=&memoryJournal{};m,e:=newManager(second,j);if e!=nil{t.Fatal(e)}
 if _,e=m.Refresh(ctx);e!=nil{t.Fatal("manager refresh",e)}
 // No qualified game host in this fixture: room open must be denied and
 // original journal retained, rather than claiming a successful game.
 if _,e=m.OpenRoom(ctx,2,30000);e==nil||j.i==nil{t.Fatal("expected unavailable host and retained intent")}
 receipt,e:=second.ReceiptState(ctx,j.i.id());if e!=nil||receipt.State!="missing"{t.Fatal("uncommitted receipt mismatch",e)}
 // LAN interface is blocked even with the same valid native credentials.
 direct,e:=New(cred);if e!=nil{t.Fatal(e)};defer direct.Close()
 if _,e=direct.Me(ctx);e==nil{t.Fatal("legacy LAN bypass")}
}
