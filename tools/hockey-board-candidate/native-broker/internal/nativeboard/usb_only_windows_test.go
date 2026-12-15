//go:build windows

package nativeboard

import(
 "bytes"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

// Runner temp may be an 8.3 alias; production requires the canonical path.
func canonTemp(t *testing.T)string{t.Helper();p,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)};return p}

// DPAPI CurrentUser commit + restart restore of the USB-only profile. The
// token never appears in the files in plaintext, a second provisioning into
// the same profile is refused, and a profile bound to another board fails.
func TestUSBOnlyDPAPICommitRestoreAndRefusals(t *testing.T){
 dir:=filepath.Join(canonTemp(t),"usb-only-native-profile")
 if e:=os.Mkdir(dir,0700);e!=nil{t.Fatal(e)}
 adb:=filepath.Join(os.TempDir(),"adb.exe")
 cred:=Credential{"192.168.0.20:28864",strings.Repeat("a",64),strings.Repeat("b",48),strings.Repeat("c",64),"field-class","Synthetic"}
 p:=usbOnlyProfile{1,4242,5037,adb,strings.Repeat("d",64),"R3CYA04D3LK",cred.BoardID,cred.ClassID}
 if e:=usbOnlyProfileDir(dir);e!=nil{t.Fatal("profile dir",e)}
 if e:=usbOnlyProfileDir(filepath.Join(canonTemp(t),"dual-native-profile"));e==nil{t.Fatal("wrong profile name accepted")}
 if e:=commitUSBOnly(dir)(cred,p);e!=nil{t.Fatal(e)}
 for _,name:=range []string{"board.dat","usb.dat"}{
  raw,e:=os.ReadFile(filepath.Join(dir,name));if e!=nil{t.Fatal(e)}
  if bytes.Contains(raw,[]byte(cred.Token))||bytes.Contains(raw,[]byte(cred.BoardID))||bytes.Contains(raw,[]byte("adbPid")){t.Fatal(name,"plaintext")}
 }
 c,q,e:=loadUSBOnly(dir);if e!=nil||c!=cred||q!=p{t.Fatal("restore",e)}
 // Fresh profile only for provisioning: nothing is overwritten.
 if e=ProvisionUSBOnlyPair(dir,strings.NewReader("{}"),&bytes.Buffer{});e==nil{t.Fatal("re-provision into existing profile")}
 c2,_,e:=loadUSBOnly(dir);if e!=nil||c2!=cred{t.Fatal("existing profile changed")}
 // usb.dat bound to a different board is refused at open.
 other:=filepath.Join(canonTemp(t),"usb-only-native-profile");if e=os.Mkdir(other,0700);e!=nil{t.Fatal(e)}
 x:=p;x.Board=strings.Repeat("e",48)
 if e=commitUSBOnly(other)(cred,x);e==nil{t.Fatal("mismatched commit accepted")}
 if e=SaveCredential(filepath.Join(other,"board.dat"),cred);e!=nil{t.Fatal(e)}
 if _,_,e=loadUSBOnly(other);e==nil{t.Fatal("partial profile opened")}
 if _,e=OpenUSBOnlyBroker(other);e==nil{t.Fatal("broker opened partial profile")}
}
