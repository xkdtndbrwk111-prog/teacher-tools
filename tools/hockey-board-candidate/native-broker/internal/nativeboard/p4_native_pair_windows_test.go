//go:build windows

package nativeboard

import (
 "bytes"
 "encoding/json"
 "os"
 "path/filepath"
 "strings"
 "testing"
 "time"
)

// Windows entry point: refuses non-fresh or misnamed profiles and an
// adb.exe digest outside the approved inventory, writing nothing.
func TestP4NativePairWindowsRefusals(t *testing.T){
 input:=func()*bytes.Reader{b,_:=json.Marshal(nativePairFixture(t,time.Now()));return bytes.NewReader(b)}
 root:=t.TempDir()
 wrong:=filepath.Join(root,"usb-only-native-profile");if e:=os.Mkdir(wrong,0700);e!=nil{t.Fatal(e)}
 if ProvisionDualNativePair(wrong,input(),&bytes.Buffer{})==nil{p2Result(t,"P4-NATIVE-PAIR-PROFILE","FAIL","misnamed profile");t.Fatal("misnamed")}
 used:=filepath.Join(root,"a","dual-native-profile");if e:=os.MkdirAll(used,0700);e!=nil{t.Fatal(e)}
 if e:=os.WriteFile(filepath.Join(used,"board.dat"),[]byte("x"),0600);e!=nil{t.Fatal(e)}
 if ProvisionDualNativePair(used,input(),&bytes.Buffer{})==nil{p2Result(t,"P4-NATIVE-PAIR-PROFILE","FAIL","existing profile overwritten");t.Fatal("existing")}
 if b,_:=os.ReadFile(filepath.Join(used,"board.dat"));string(b)!="x"{t.Fatal("existing board.dat changed")}
 p2Result(t,"P4-NATIVE-PAIR-PROFILE","PASS","fresh_dual_native_profile_only")

 // The fixture adb.exe digest is not in the approved inventory, so pairing holds.
 fresh:=filepath.Join(root,"b","dual-native-profile");if e:=os.MkdirAll(fresh,0700);e!=nil{t.Fatal(e)}
 var out bytes.Buffer
 if ProvisionDualNativePair(fresh,input(),&out)==nil{p2Result(t,"P4-NATIVE-PAIR-UNAPPROVED-ADB","FAIL","paired");t.Fatal("unapproved adb")}
 entries,_:=os.ReadDir(fresh)
 if len(entries)!=0||out.Len()!=0{p2Result(t,"P4-NATIVE-PAIR-UNAPPROVED-ADB","FAIL","files or output");t.Fatal("wrote",len(entries),out.String())}
 if strings.Contains(out.String(),"REQUESTED"){t.Fatal("request sent")}
 p2Result(t,"P4-NATIVE-PAIR-UNAPPROVED-ADB","PASS","unapproved_digest_hold_no_files_no_request")
}
