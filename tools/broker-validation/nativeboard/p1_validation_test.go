package nativeboard

// P1 validation (2026-12-17, test-only). Copied into the pinned e65a10f
// package by CI; never part of a product build. Outcome lines use
// "HOJA_RESULT <ID> <OUTCOME> <detail>". A failing Go test (t.Fatal) means
// a harness/CI error, never a defect outcome.

import(
 "context"
 "io"
 "os"
 "path/filepath"
 "strings"
 "testing"
 "time"
)

func p1Result(t *testing.T,id,outcome,detail string){t.Helper();t.Logf("HOJA_RESULT %s %s %s",id,outcome,detail)}

// D3 precondition with the actual pinned P5 process: a phone-app restart
// issues a new boot while the existing board registration still
// authenticates. The dual profile stores the old boot (dual_broker_windows.go).
func TestP1D3RealP5BootRestart(t *testing.T){
 bin:=os.Getenv("HOJA_SYNTHETIC_P5_BIN")
 if bin==""{t.Skip("opt-in P5 process integration")}
 if !filepath.IsAbs(bin){t.Fatal("absolute pinned P5 binary required")}
 p:=startUSBOnlyP5(t,bin);defer p.stop()
 ctx,cancel:=context.WithTimeout(context.Background(),120*time.Second);defer cancel()
 link:=&testBoardLink{server:"127.0.0.1:28866"}
 board:=strings.Repeat("b",48);class:="field-class";label:="Synthetic"
 var opened struct{Code string `json:"code"`}
 if e:=p.local(ctx,"/v1/board/pair/open",map[string]string{"classId":class,"classLabel":label},&opened);e!=nil{t.Fatal("pair open",e)}
 adb:=pairADB{4242,5037,filepath.Join(os.TempDir(),"adb.exe"),strings.Repeat("c",64),"R3CYA04D3LK"}
 approve:=func(req string){go func(){
  time.Sleep(2500*time.Millisecond)
  if e:=p.local(ctx,"/v1/board/pair/approve",map[string]string{"requestId":req,"boardId":board,"classId":class},nil);e!=nil{t.Error("approve",e)}
 }()}
 mc:=&memoryCommit{}
 cred,e:=pairUSBOnly(ctx,usbOnlyPairInput{p.logical,p.pin,board,class,opened.Code,adb},link,mc.commit,io.Discard,approve)
 if e!=nil||mc.n!=1{t.Fatal("pair",e)}
 read:=func()transportState{
  t.Helper()
  c,e:=newBoardLinkClient(cred,link);if e!=nil{t.Fatal(e)};defer c.Close()
  s,e:=c.readTransportState(ctx);if e!=nil{t.Fatal("authenticated transport state",e)}
  return s
 }
 s1:=read()
 p.stop();p.start()
 s2:=read() // includes /me with the unchanged credential
 if s1.Boot!=s2.Boot{
  p1Result(t,"D3-REAL","REPRODUCED","actual P5 restart issued a new boot; the same board credential still authenticated (registration survives, dual.dat boot pin goes stale)")
 }else{
  p1Result(t,"D3-REAL","NOT_REPRODUCED","boot unchanged across actual P5 process restart")
 }
}
