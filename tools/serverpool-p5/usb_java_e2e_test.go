package main

import (
 "bufio"
 "context"
 "encoding/json"
 "fmt"
 "net"
 "net/http"
 "net/http/httptest"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "sync/atomic"
 "testing"
 "time"
)

// Real Go handlers + real Java process and HTTP client. USB cable, Android
// writes, and clock are simulated. No relay network or production data.
func TestUSBJavaEvidenceE2E(t *testing.T) {
 if os.Getenv("HOJA_USB_JAVA_E2E")!="1" {t.Skip("explicit isolated cross-language test")}
 classes:=t.TempDir()
 files,e:=filepath.Glob("testdata/usb-java-e2e/*.java");if e!=nil||len(files)!=4{t.Fatal("pinned Java inputs missing")}
 args:=append([]string{"--release","17","-Xlint:all","-Werror","-d",classes},files...)
 if raw,e:=exec.Command("javac",args...).CombinedOutput();e!=nil{t.Fatalf("compile: %v %s",e,raw)}
 for _,mode:=range []string{"expiry","fence-change"}{
  t.Run(mode,func(t *testing.T){
   m,id,token:=transportFixture(t)
   m.cfg.AdminToken=strings.Repeat("e",48)
   m.usbEvidenceEnabled=true
   base:=time.Now();var clock atomic.Int64
   m.now=func()time.Time{return base.Add(time.Duration(clock.Load())*time.Millisecond)}
   ln,e:=net.Listen("tcp4","127.0.0.1:28780");if e!=nil{t.Fatal(e)}
   admin:=&http.Server{Handler:m.handler(),ReadHeaderTimeout:time.Second}
   go admin.Serve(ln)
   defer admin.Close()
   svc:=&boardService{m:m,cfg:boardConfig{Bind:"192.168.1.2:28864",USBLoopback:true,DualTransport:true},clients:make(chan struct{},16)}
   usb:=httptest.NewTLSServer(svc.fencedUSBHandler());defer usb.Close()
   lan:=httptest.NewTLSServer(svc.lanBoardHandler());defer lan.Close()
   call:=func(server *httptest.Server,method,path,tok,body string,want int){
    t.Helper()
    req,e:=http.NewRequest(method,server.URL+path,strings.NewReader(body));if e!=nil{t.Fatal(e)}
    req.Host=svc.cfg.Bind
    req.Header.Set("Authorization","Bearer "+tok);req.Header.Set("X-Hoja-Board-ID",id)
    if body!=""{req.Header.Set("Content-Type","application/json")}
    res,e:=server.Client().Do(req);if e!=nil{t.Fatal(e)}
    defer res.Body.Close()
    if res.StatusCode!=want{t.Fatalf("%s: got %d want %d",path,res.StatusCode,want)}
   }
   activateUSB:=func(expected uint64,reqID string){
    raw,_:=json.Marshal(map[string]any{"p5Boot":m.boardBoot,"requestId":strings.Repeat(reqID,48),"expectedEpoch":expected})
    call(usb,"POST","/board/v1/transport/activate",token,string(raw),200)
   }
   ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second);defer cancel()
   cmd:=exec.CommandContext(ctx,"java","-cp",classes,"kr.hoja.usbsession.EvidenceE2EDriver",m.boardBoot)
   stdin,e:=cmd.StdinPipe();if e!=nil{t.Fatal(e)}
   stdout,e:=cmd.StdoutPipe();if e!=nil{t.Fatal(e)}
   cmd.Stderr=os.Stderr
   if e=cmd.Start();e!=nil{t.Fatal(e)}
   defer func(){_ = stdin.Close();if cmd.ProcessState==nil{_ = cmd.Process.Kill();_ = cmd.Wait()}}()
   scan:=bufio.NewScanner(stdout)
   expect:=func(want string){t.Helper();if !scan.Scan()||scan.Text()!=want{t.Fatalf("got %q want %q (scan: %v)",scan.Text(),want,scan.Err())}}
   step:=func(now int64,op,want string){t.Helper();clock.Store(now);if _,e=fmt.Fprintf(stdin,"%s %d\n",op,now);e!=nil{t.Fatal(e)};expect(want);t.Log(want)}
   expect("READY")
   step(1000,"READ","READ 409 false WAIT_BOARD 0")
   clock.Store(2000);activateUSB(0,"1")
   call(usb,"GET","/board/v1/transport/state","bad","",403)
   call(lan,"GET","/board/v1/transport/state",token,"",403)
   step(2000,"READ","READ 409 false WAIT_BOARD 0")
   clock.Store(3000);call(usb,"GET","/board/v1/transport/state",token,"",200)
   step(3000,"READ","READ 200 true ACTIVE 0")
   step(4000,"READ","READ 200 false ACTIVE 0")
   if mode=="expiry"{
    step(11000,"READ","READ 409 false ACTIVE 0")
    step(18100,"TICK","TICK OFF_PENDING 1")
    step(18200,"CLEAR","CLEAR 200")
   }else{
    clock.Store(5000)
    if _,e=m.activateBoardTransport(id,token,m.boardBoot,"supabase",strings.Repeat("2",48),1);e!=nil{t.Fatal(e)}
    step(5000,"READ","READ 409 false ACTIVE 0")
    clock.Store(6000);activateUSB(2,"3")
    call(usb,"GET","/board/v1/transport/state",token,"",200)
    step(6000,"READ","READ 200 false OFF_PENDING 1")
    step(7100,"CLEAR","CLEAR 200")
   }
   if e=cmd.Wait();e!=nil{t.Fatal(e)}
   m.mu.RLock();defer m.mu.RUnlock()
   if m.usbEvidence.Attempt!=""||len(m.data.Rooms)!=0||len(m.data.BoardReceipts)!=0{t.Fatal("cleanup or mutation boundary")}
  })
 }
}
