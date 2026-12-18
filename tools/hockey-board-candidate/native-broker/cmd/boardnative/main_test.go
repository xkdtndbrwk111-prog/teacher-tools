package main

import (
 "os"
 "path/filepath"
 "runtime"
 "strings"
 "testing"
)

func withStdin(t *testing.T,data string,f func()){
 t.Helper()
 r,w,e:=os.Pipe();if e!=nil{t.Fatal(e)}
 old:=os.Stdin;os.Stdin=r
 defer func(){os.Stdin=old;r.Close()}()
 go func(){_,_ = w.WriteString(data);w.Close()}()
 f()
}

// Teacher UX: pairing failures carry a fixed PAIR_* stage instead of the
// single PROFILE_OPEN; the output format (NATIVE_BOARD_UNAVAILABLE <stage>)
// and the other modes are unchanged.
func TestNativePairStageOutput(t *testing.T){
 if runtime.GOOS!="windows"{t.Skip("profile lock and native pairing are Windows-only")}
 root,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
 used:=filepath.Join(root,"dual-native-profile");if e:=os.Mkdir(used,0700);e!=nil{t.Fatal(e)}
 if e:=os.WriteFile(filepath.Join(used,"board.dat"),[]byte("x"),0600);e!=nil{t.Fatal(e)}
 var got string
 withStdin(t,"{}",func(){got=run([]string{"--dual-native-pair","--profile",used})})
 if got!="PAIR_ALREADY_PAIRED"{t.Fatal("stage",got)}
 if b,_:=os.ReadFile(filepath.Join(used,"board.dat"));string(b)!="x"{t.Fatal("existing profile changed")}
 if run([]string{"--dual-native-pair"})!="PROFILE_ARGUMENT"||run([]string{"--dual-native-pair","--usb-only-pair","--profile",used})!="PROFILE_ARGUMENT"{t.Fatal("argument stage")}
 t.Log("HOJA_RESULT UX-BROKER-STAGE-OUTPUT PASS",got)
}

// The launcher asks only whether an adb.exe digest is in the approved
// inventory before starting the kit's ADB server; no profile, no process.
func TestADBApprovedCheck(t *testing.T){
 var got string
 withStdin(t,"bae5ce98846b19caa74a34900850caa8b21d01976932b2ad83baeb5de5651aee\n",func(){got=run([]string{"--adb-approved"})})
 if got!=""{t.Fatal("approved digest refused",got)}
 withStdin(t,strings.Repeat("d",64)+"\n",func(){got=run([]string{"--adb-approved"})})
 if got!="PAIR_ADB_NOT_APPROVED"{t.Fatal("unapproved digest",got)}
 withStdin(t,"",func(){got=run([]string{"--adb-approved"})})
 if got!="PAIR_ADB_NOT_APPROVED"{t.Fatal("empty digest",got)}
 if run([]string{"--adb-approved","--profile",t.TempDir()})!="PROFILE_ARGUMENT"||run([]string{"--adb-approved","--dual-trial"})!="PROFILE_ARGUMENT"{t.Fatal("adb-approved must stand alone")}
}

// Admin diagnostics on an unpaired profile: read-only, no lock, no secret.
func TestDiagnoseUnpaired(t *testing.T){
 dir:=filepath.Join(t.TempDir(),"dual-native-profile");if e:=os.Mkdir(dir,0700);e!=nil{t.Fatal(e)}
 if run([]string{"--diagnose","--profile",dir})!=""{t.Fatal("diagnose failed")}
 if run([]string{"--diagnose","--dual-trial","--profile",dir})!="PROFILE_ARGUMENT"{t.Fatal("diagnose must stand alone")}
 if entries,_:=os.ReadDir(dir);len(entries)!=0{t.Fatal("diagnose wrote files")}
}
