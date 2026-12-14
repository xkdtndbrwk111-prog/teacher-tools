package nativeboard

import("bufio";"context";"encoding/base64";"encoding/json";"errors";"fmt";"io";"os";"os/exec";"strings";"testing")

type fixtureExchange struct{fn func([]byte)([]byte,error)}
func(f *fixtureExchange)Exchange(_ context.Context,w []byte)([]byte,error){return f.fn(w)}
func(f *fixtureExchange)Close()error{return nil}
func TestMinimalClientReplyValidation(t *testing.T){
 cred:=Credential{"192.168.1.2:28864",strings.Repeat("a",64),strings.Repeat("b",48),strings.Repeat("c",64),"class-a","Synthetic"}
 boot,session:=strings.Repeat("d",48),strings.Repeat("e",48)
 link:=&fixtureExchange{};c,e:=newMinimalClient(cred,boot,session,[]byte(strings.Repeat("k",32)),link);if e!=nil{t.Fatal(e)}
 link.fn=func(w []byte)([]byte,error){
  raw,e:=minimalOpen(c.send,c.aad(),w);if e!=nil{return nil,e}
  var q minimalRequest;if e=json.Unmarshal(raw,&q);e!=nil{return nil,e}
  out,_:=json.Marshal(minimalReply{ID:q.ID,Status:"ok",Fence:&transportFence{2,"supabase",boot,q.ID}})
  return minimalSeal(c.recv,c.aad(),out)
 }
 if f,e:=c.activate(context.Background(),strings.Repeat("1",48),1);e!=nil||f.Epoch!=2{t.Fatal(f,e)}
 link.fn=func(w []byte)([]byte,error){return w,nil}
 if _,e=c.activate(context.Background(),strings.Repeat("1",48),1);e==nil{t.Fatal("reflected request accepted")}
 for _,raw:=range []string{`{"id":"x","id":"y","status":"ok"}`,`{"id":"x","status":"ok","roster":[]}`,`{"id":"x","status":"ok","state":{"phase":"idle","phase":"started"}}`}{var out minimalReply;if minimalDecode([]byte(raw),&out)==nil{t.Fatal("accepted invalid reply")}}
}
type peerExchange struct{in io.WriteCloser;out *bufio.Scanner}
func(p *peerExchange)Exchange(_ context.Context,w []byte)([]byte,error){
 if _,e:=fmt.Fprintln(p.in,base64.StdEncoding.EncodeToString(w));e!=nil{return nil,e}
 if !p.out.Scan(){return nil,errors.New("peer closed")}
 return base64.StdEncoding.DecodeString(p.out.Text())
}
func(p *peerExchange)Close()error{return p.in.Close()}
func TestPinnedP5SealedPeer(t *testing.T){
 bin:=os.Getenv("HOJA_SEALED_P5_TEST_BIN");if bin==""{t.Skip("pinned P5 fixture not provided")}
 proc:=exec.Command(bin,"-test.run=^TestNativeSealedPeer$")
 in,e:=proc.StdinPipe();if e!=nil{t.Fatal(e)};stdout,e:=proc.StdoutPipe();if e!=nil{t.Fatal(e)};proc.Stderr=os.Stderr
 if e=proc.Start();e!=nil{t.Fatal(e)};defer func(){in.Close();proc.Process.Kill();proc.Wait()}()
 scanner:=bufio.NewScanner(stdout);if !scanner.Scan(){t.Fatal("missing peer boot")}
 var hello struct{Boot,Board,Token,Session,Room,Command string}
 if e=json.Unmarshal(scanner.Bytes(),&hello);e!=nil{t.Fatal(e,scanner.Text())}
 cred:=Credential{"192.168.1.2:28864",strings.Repeat("a",64),hello.Board,hello.Token,"class-a","Synthetic"}
 link:=&peerExchange{in,scanner};c,e:=newMinimalClient(cred,hello.Boot,hello.Session,[]byte(strings.Repeat("k",32)),link);if e!=nil{t.Fatal(e)}
 ctx:=context.Background()
 if e=c.waitReady(ctx,transportFence{1,"usb",hello.Boot,strings.Repeat("1",48)});e!=nil{t.Fatal(e)}
 f,e:=c.activate(ctx,strings.Repeat("2",48),1);if e!=nil||f.Epoch!=2{t.Fatal(f,e)}
 s,e:=c.state(ctx,2);if e!=nil||s.Room!=hello.Room||s.Phase!="reserved"||s.NextAction!="setup"{t.Fatal(s,e)}
 r,e:=c.receipt(ctx,2,hello.Command);if e!=nil||r.State!="committed"||r.RoomID!=hello.Room{t.Fatal(r,e)}
 // Test-only fixture signal, never an application or cloud command.
 if _,e=fmt.Fprintln(in,"return-usb");e!=nil{t.Fatal(e)}
 if !scanner.Scan()||scanner.Text()!="usb-ok"{t.Fatal("peer failed USB return")}
 if _,e=c.state(ctx,2);e==nil{t.Fatal("stale cloud state accepted")}
 if _,e=c.receipt(ctx,2,hello.Command);e==nil{t.Fatal("stale cloud receipt accepted")}
 if e=link.Close();e!=nil{t.Fatal(e)}
 for scanner.Scan(){}
 if e=proc.Wait();e!=nil{t.Fatal(e)}
}
