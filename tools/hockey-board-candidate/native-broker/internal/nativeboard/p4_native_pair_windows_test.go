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
 // Canonical (long-name) temp root: the entry point refuses a profile path
 // that differs from its canonical form before any other check.
 root,e0:=filepath.EvalSymlinks(t.TempDir());if e0!=nil{t.Fatal(e0)}
 wrong:=filepath.Join(root,"usb-only-native-profile");if e:=os.Mkdir(wrong,0700);e!=nil{t.Fatal(e)}
 if ProvisionDualNativePair(wrong,input(),&bytes.Buffer{})==nil{p2Result(t,"P4-NATIVE-PAIR-PROFILE","FAIL","misnamed profile");t.Fatal("misnamed")}
 used:=filepath.Join(root,"a","dual-native-profile");if e:=os.MkdirAll(used,0700);e!=nil{t.Fatal(e)}
 if e:=os.WriteFile(filepath.Join(used,"board.dat"),[]byte("x"),0600);e!=nil{t.Fatal(e)}
 if e:=ProvisionDualNativePair(used,input(),&bytes.Buffer{});e==nil||PairStage(e)!=PairStageAlready{p2Result(t,"P4-NATIVE-PAIR-PROFILE","FAIL","existing profile overwritten");t.Fatal("existing",e)}
 if b,_:=os.ReadFile(filepath.Join(used,"board.dat"));string(b)!="x"{t.Fatal("existing board.dat changed")}
 p2Result(t,"P4-NATIVE-PAIR-PROFILE","PASS","fresh_dual_native_profile_only")

 // The fixture adb.exe digest is not in the approved inventory, so pairing holds.
 fresh:=filepath.Join(root,"b","dual-native-profile");if e:=os.MkdirAll(fresh,0700);e!=nil{t.Fatal(e)}
 var out bytes.Buffer
 if e:=ProvisionDualNativePair(fresh,input(),&out);e==nil||PairStage(e)!=PairStageADBNotApproved{p2Result(t,"P4-NATIVE-PAIR-UNAPPROVED-ADB","FAIL","paired or wrong stage");t.Fatal("unapproved adb",e)}
 entries,_:=os.ReadDir(fresh)
 if len(entries)!=0||out.Len()!=0{p2Result(t,"P4-NATIVE-PAIR-UNAPPROVED-ADB","FAIL","files or output");t.Fatal("wrote",len(entries),out.String())}
 if strings.Contains(out.String(),"REQUESTED"){t.Fatal("request sent")}
 p2Result(t,"P4-NATIVE-PAIR-UNAPPROVED-ADB","PASS","unapproved_digest_hold_no_files_no_request")

 // Teacher UX: code-only input (automatic ADB and USB identity). Without an
 // approved ADB server listening (none on the runner, or an unapproved one)
 // the entry point stops at the ADB stage: no files, no output, no request.
 auto:=filepath.Join(root,"c","dual-native-profile");if e:=os.MkdirAll(auto,0700);e!=nil{t.Fatal(e)}
 b,_:=json.Marshal(uxAutoFixture(t,time.Now()));out.Reset()
 e:=ProvisionDualNativePair(auto,bytes.NewReader(b),&out)
 if st:=PairStage(e);e==nil||(st!=PairStageADBStopped&&st!=PairStageADBNotApproved&&st!=PairStageADBForeign){p2Result(t,"UX-PAIR-AUTO-ADB-HOLD","FAIL",st);t.Fatal("auto adb",e)}
 entries,_=os.ReadDir(auto)
 if len(entries)!=0||out.Len()!=0{p2Result(t,"UX-PAIR-AUTO-ADB-HOLD","FAIL","files or output");t.Fatal("wrote",len(entries),out.String())}
 p2Result(t,"UX-PAIR-AUTO-ADB-HOLD","PASS","no_approved_adb_server_stage_"+PairStage(e)+"_no_files_no_request")
}

// Admin diagnostics: technical fields only, never the token, key or JWT.
func TestUXDescribeProfileNoSecrets(t *testing.T){
 dir:=filepath.Join(t.TempDir(),"dual-native-profile");if e:=os.Mkdir(dir,0700);e!=nil{t.Fatal(e)}
 token:=strings.Repeat("7",64);key:=strings.Repeat("9",64);jwt:="eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiJ4In0.c2ln"
 c:=Credential{"192.168.1.2:28864",strings.Repeat("a",64),strings.Repeat("b",48),token,"class-a","1반"}
 if e:=SaveCredential(filepath.Join(dir,"board.dat"),c);e!=nil{t.Fatal(e)}
 raw,_:=json.Marshal(map[string]any{"version":2,"adbPort":5037,"adbPath":`C:\platform-tools\adb.exe`,"adbPin":strings.Repeat("d",64),"serial":"R5CX","key":key,"jwt":jwt,"session":"s"})
 if e:=saveProtected(filepath.Join(dir,"dual.dat"),raw);e!=nil{t.Fatal(e)}
 lines:=strings.Join(DescribeProfile(dir),"\n")
 for _,want:=range []string{"boardId="+c.BoardID,"endpoint=192.168.1.2:28864","pin="+c.Pin,"classId=class-a",`adbPath=C:\platform-tools\adb.exe`,"adbSha256="+strings.Repeat("d",64),"adbApproved=false","usbSerial=R5CX"}{
  if !strings.Contains(lines,want){p2Result(t,"UX-DIAG-NO-SECRET","FAIL","missing "+want);t.Fatal(lines)}
 }
 for _,secret:=range []string{token,key,jwt}{if strings.Contains(lines,secret){p2Result(t,"UX-DIAG-NO-SECRET","FAIL","secret shown");t.Fatal("secret")}}
 p2Result(t,"UX-DIAG-NO-SECRET","PASS","technical_fields_only")
}

// Commit order (2026-12-19): board.dat, then dual.dat (startup commit
// point). No phone handoff file is written. A failed dual record leaves no
// board.dat, so the teacher can register again; a profile carrying a stored
// JWT (old relay input) is refused.
func TestUXCommitOrderDualNativePair(t *testing.T){
 c:=Credential{"192.168.1.2:28864",strings.Repeat("a",64),strings.Repeat("b",48),strings.Repeat("7",64),"class-a","1반"}
 d,p,e:=makeAutoPair(c,pairADB{0,5037,`C:\platform-tools\adb.exe`,strings.Repeat("d",64),"R5CX"},transportState{Boot:strings.Repeat("e",48)})
 if e!=nil{t.Fatal(e)}
 ok:=filepath.Join(t.TempDir(),"dual-native-profile");if e:=os.Mkdir(ok,0700);e!=nil{t.Fatal(e)}
 if e:=commitDualNativePair(ok,c,d,p);e!=nil{p2Result(t,"UX-PAIR-COMMIT-ORDER","FAIL","commit");t.Fatal(e)}
 for _,n:=range []string{"board.dat","dual.dat"}{if _,e:=os.Stat(filepath.Join(ok,n));e!=nil{t.Fatal("missing",n)}}
 if _,e:=os.Stat(filepath.Join(ok,"p5-session.json"));!os.IsNotExist(e){p2Result(t,"UX-PAIR-COMMIT-ORDER","FAIL","handoff written");t.Fatal("handoff written")}
 if back,e:=LoadCredential(filepath.Join(ok,"board.dat"));e!=nil||back!=c{t.Fatal("board.dat round trip")}
 if back,e:=loadDualProfile(filepath.Join(ok,"dual.dat"),c);e!=nil||back!=d||!back.automaticRelay(){t.Fatal("dual.dat round trip",e)}
 // The relay manager of a fresh profile is pending (no relay.dat yet).
 if s,isMgr:=openRelayGrantSource(ok,c,d).(*relayTokenSource);!isMgr||s.Status().State!=relayStatePending{t.Fatal("pending manager expected")}
 // dual.dat cannot be written: no startable profile and no board.dat left.
 bad:=filepath.Join(t.TempDir(),"dual-native-profile");if e:=os.MkdirAll(filepath.Join(bad,"dual.dat","x"),0700);e!=nil{t.Fatal(e)}
 if commitDualNativePair(bad,c,d,p)==nil{t.Fatal("partial commit accepted")}
 if _,e:=os.Stat(filepath.Join(bad,"board.dat"));!os.IsNotExist(e){p2Result(t,"UX-PAIR-COMMIT-ORDER","FAIL","board.dat left after failed commit");t.Fatal("board.dat left")}
 // Old-style profile with a stored JWT is refused by the new commit.
 old:=d;old.JWT="e30.e30.x"
 if commitDualNativePair(filepath.Join(t.TempDir()),c,old,p)==nil{t.Fatal("stored JWT profile committed")}
 p2Result(t,"UX-PAIR-COMMIT-ORDER","PASS","board_then_dual_no_handoff_failed_commit_not_startable")
}
