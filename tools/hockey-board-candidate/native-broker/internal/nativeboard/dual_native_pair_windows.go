//go:build windows

package nativeboard

import (
 "context"
 "encoding/json"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "strings"
 "time"
)

// Launcher-owned native dual pairing (P4/R2). Caller holds the profile lock.
// Fresh dual-native-profile only; stdin is consumed up front; stdout carries
// fixed stage markers and the board ID for on-phone comparison only.
func ProvisionDualNativePair(profile string,in io.Reader,out io.Writer)error{
 if !filepath.IsAbs(profile)||!strings.EqualFold(filepath.Base(profile),"dual-native-profile"){return pairStage(PairStageInput)}
 canonical,e:=filepath.EvalSymlinks(profile);if e!=nil||!strings.EqualFold(filepath.Clean(canonical),filepath.Clean(profile)){return pairStage(PairStageInput)}
 for _,name:=range []string{"board.dat","dual.dat","usb.dat","intent.dat","transition.dat","forward.dat","p5-session.json"}{if _,e=os.Lstat(filepath.Join(profile,name));!os.IsNotExist(e){return pairStage(PairStageAlready)}}
 q,e:=parseDualNativePair(in,time.Now());if e!=nil{return e}
 ctx,cancel:=context.WithTimeout(context.Background(),usbOnlyClaimWindow+60*time.Second);defer cancel()
 // Automatic ADB: the running server's own executable, adopted only if its
 // digest is in the approved inventory (newApprovedWindowsOwner re-checks
 // path, digest and the single loopback listener). No TOFU, no scan.
 if q.autoADB(){
  path,pin,e:=approvedRunningADB(q.ADB.Port);if e!=nil{return pairStageOf(e,PairStageADBStopped)}
  q.ADB.Path,q.ADB.Pin=path,pin
 }
 a:=q.ADB
 // Approved inventory digest, exact path and single loopback listener owner.
 owner,e:=newApprovedWindowsOwner(ctx,a.Port,a.Path,a.Pin);if e!=nil{return pairStageOf(e,PairStageADBForeign)};defer owner.close()
 q.ADB.PID=owner.pid
 runner,e:=newADBSocketRunner(a.Port,owner.check);if e!=nil{return pairStageOf(e,PairStageADBStopped)}
 // No serial supplied: the only authorized USB phone of this approved
 // server, or with several, the only one with the HOJA classroom app; from
 // then on every request names that serial (-s). The teacher still approves
 // on the phone.
 if q.ADB.Serial==""{s,e:=adbSelectUSBDevice(ctx,runner.run);if e!=nil{return pairStageOf(e,PairStageUSBDevice)};q.ADB.Serial=s}
 a=q.ADB
 link,e:=newADBBoardLink(ctx,a.Serial,runner.run,owner.check)
 closeLink:=func(){if link!=nil{cleanup,stop:=context.WithTimeout(context.Background(),3*time.Second);defer stop();_ = link.Close(cleanup);link=nil}}
 defer closeLink()
 if e!=nil||link==nil{return pairStageOf(e,PairStageUSBDevice)}
 var o *approvedUSBObserver
 defer func(){if o!=nil{cleanup,stop:=context.WithTimeout(context.Background(),3*time.Second);defer stop();o.close(cleanup)}}()
 observe:=func(ctx context.Context,c Credential)usbHealth{
  // The pairing forward is removed before the observer allocates its own.
  closeLink()
  o=&approvedUSBObserver{credential:c,serial:a.Serial,serverPort:a.Port,run:runner.run,check:owner.check}
  return o.observe(ctx)
 }
 commit:=func(c Credential,d dualProfile,p p5PairCredentials)error{return commitDualNativePair(profile,c,d,p)}
 cloud:=func(ctx context.Context,c Credential,d dualProfile,cl *Client){
  save:=func(n relayGrant)error{return commitRelayGrant(profile,n)}
  var rl p5RelayLink;if cl!=nil{rl=cl}
  fmt.Fprintln(out,"DUAL_NATIVE_PAIR_CLOUD "+pairCloudSetup(ctx,c,d,rl,defaultRelayIssueHTTP(),save,pairCloudBudget))
 }
 serial:=a.Serial
 q.attest=func(ctx context.Context,id string)error{return attestUSBPairRequest(ctx,runner.run,serial,id)}
 _,e=pairDualNativeWith(ctx,q,link,observe,commit,cloud,out,nil,time.Now)
 if e!=nil{return e}
 // Registered. One fixed permission grant so the phone app can turn USB
 // debugging on/off by itself; the result is one non-secret line.
 grant,stop:=context.WithTimeout(context.Background(),15*time.Second);defer stop()
 if grantAutoUSBSetting(grant,runner.run,a.Serial){fmt.Fprintln(out,"DUAL_NATIVE_PAIR_AUTOSETUP ok")}else{fmt.Fprintln(out,"DUAL_NATIVE_PAIR_AUTOSETUP failed")}
 return nil
}
// Commit order: board.dat, then the dual record, which is the startup commit
// point. No phone handoff file any more (2026-12-19): P5 receives its relay
// share over the authenticated USB link (POST /board/v1/relay/provision).
// A failure removes board.dat, so a partial commit leaves no startable
// profile and the teacher can simply register again.
func commitDualNativePair(profile string,c Credential,d dualProfile,_ p5PairCredentials)error{
 if !d.automaticRelay(){return errDualNativePair}
 raw,e:=json.Marshal(d);if e!=nil{return errDualNativePair};defer clear(raw)
 board:=filepath.Join(profile,"board.dat")
 if SaveCredential(board,c)!=nil{_ = os.Remove(board);return errDualNativePair}
 if saveProtected(filepath.Join(profile,"dual.dat"),raw)!=nil{_ = os.Remove(board);return errDualNativePair}
 return nil
}
