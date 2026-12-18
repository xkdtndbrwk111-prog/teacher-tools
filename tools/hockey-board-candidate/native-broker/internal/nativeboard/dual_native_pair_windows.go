//go:build windows

package nativeboard

import (
 "context"
 "encoding/json"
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
 if !filepath.IsAbs(profile)||!strings.EqualFold(filepath.Base(profile),"dual-native-profile"){return errDualNativePair}
 canonical,e:=filepath.EvalSymlinks(profile);if e!=nil||!strings.EqualFold(filepath.Clean(canonical),filepath.Clean(profile)){return errDualNativePair}
 for _,name:=range []string{"board.dat","dual.dat","usb.dat","intent.dat","transition.dat","forward.dat","p5-session.json"}{if _,e=os.Lstat(filepath.Join(profile,name));!os.IsNotExist(e){return errDualNativePair}}
 q,e:=parseDualNativePair(in,time.Now());if e!=nil{return e}
 ctx,cancel:=context.WithTimeout(context.Background(),usbOnlyClaimWindow+60*time.Second);defer cancel()
 a:=q.ADB
 // Approved inventory digest, exact path and single loopback listener owner.
 owner,e:=newApprovedWindowsOwner(ctx,a.Port,a.Path,a.Pin);if e!=nil{return errDualNativePair};defer owner.close()
 q.ADB.PID=owner.pid
 runner,e:=newADBSocketRunner(a.Port,owner.check);if e!=nil{return errDualNativePair}
 // No serial supplied: exactly one authorized USB device of this approved
 // server (-d get-serialno + devices -l). The teacher still compares the
 // board ID on the phone before approving.
 if q.ADB.Serial==""{s,_,e:=adbUSBIdentity(ctx,runner.run);if e!=nil{return errDualNativePair};q.ADB.Serial=s}
 a=q.ADB
 link,e:=newADBBoardLink(ctx,a.Serial,runner.run,owner.check)
 closeLink:=func(){if link!=nil{cleanup,stop:=context.WithTimeout(context.Background(),3*time.Second);defer stop();_ = link.Close(cleanup);link=nil}}
 defer closeLink()
 if e!=nil||link==nil{return errDualNativePair}
 var o *approvedUSBObserver
 defer func(){if o!=nil{cleanup,stop:=context.WithTimeout(context.Background(),3*time.Second);defer stop();o.close(cleanup)}}()
 observe:=func(ctx context.Context,c Credential)usbHealth{
  // The pairing forward is removed before the observer allocates its own.
  closeLink()
  o=&approvedUSBObserver{credential:c,serial:a.Serial,serverPort:a.Port,run:runner.run,check:owner.check}
  return o.observe(ctx)
 }
 commit:=func(c Credential,d dualProfile,p p5PairCredentials)error{
  raw,e:=json.Marshal(d);if e!=nil{return errDualNativePair};defer clear(raw)
  phone,e:=json.Marshal(p);if e!=nil{return errDualNativePair};defer clear(phone)
  // Same commit order as --dual-provision-pair: the dual record is the
  // startup commit point; a partial commit leaves no startable profile.
  handoff:=filepath.Join(profile,"p5-session.json")
  if writePairHandoff(handoff,phone)!=nil{return errDualNativePair}
  if SaveCredential(filepath.Join(profile,"board.dat"),c)!=nil||saveProtected(filepath.Join(profile,"dual.dat"),raw)!=nil{_ = os.Remove(handoff);return errDualNativePair}
  return nil
 }
 _,e=pairDualNative(ctx,q,link,observe,commit,out,nil,time.Now)
 return e
}
