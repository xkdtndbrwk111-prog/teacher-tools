//go:build windows

package nativeboard

import("context";"encoding/json";"io";"os";"path/filepath";"strings";"time")

// Caller must already own the native profile lock. This is an explicit
// isolated trial setup, not an installer or pairing bypass. The imported
// credential must already have been teacher-approved on the same P5.
// Verify live pinned USB identity before writing any protected files.
func ProvisionDualProfile(profile string,in io.Reader)error{
 if !filepath.IsAbs(profile)||!strings.EqualFold(filepath.Base(profile),"dual-native-profile"){return errDualProfile}
 canonical,e:=filepath.EvalSymlinks(profile);if e!=nil||!strings.EqualFold(filepath.Clean(canonical),filepath.Clean(profile)){return errDualProfile}
 for _,name:=range []string{"board.dat","dual.dat","intent.dat","transition.dat"}{
  if _,e=os.Lstat(filepath.Join(profile,name));!os.IsNotExist(e){return errDualProfile}
 }
 c,d,e:=parseDualProvision(in,time.Now());if e!=nil{return e}
 ctx,cancel:=context.WithTimeout(context.Background(),20*time.Second);defer cancel()
 owner,e:=newApprovedWindowsOwner(ctx,d.ADBPort,d.ADBPath,d.ADBPin);if e!=nil{return errDualProfile};defer owner.close()
 runner,e:=newADBSocketRunner(d.ADBPort,owner.check);if e!=nil{return errDualProfile}
 o:=&approvedUSBObserver{credential:c,serial:d.Serial,serverPort:d.ADBPort,run:runner.run,check:owner.check}
 defer func(){cleanup,stop:=context.WithTimeout(context.Background(),3*time.Second);defer stop();o.close(cleanup)}()
 health:=o.observe(ctx)
 if health.kind!=usbAvailable||!hexN(health.state.Boot,48)||health.state.Fence.Epoch!=0&&(health.state.Fence.Path!="usb"||health.state.Fence.Boot!=health.state.Boot){return errDualProfile}
 // No room or epoch mutation in provisioning; the trial broker activates
 // the USB fence on startup. No export of credentials.
 raw,e:=json.Marshal(d);if e!=nil{return errDualProfile};defer clear(raw)
 if e=SaveCredential(filepath.Join(profile,"board.dat"),c);e!=nil{return errDualProfile}
 if e=saveProtected(filepath.Join(profile,"dual.dat"),raw);e!=nil{return errDualProfile}
 return nil
}
