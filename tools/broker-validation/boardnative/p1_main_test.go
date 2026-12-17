package main

// P1 validation (test-only): T01 argument and lock stages of the pinned
// cmd/boardnative entry point. Copied into the pinned package by CI only.

import(
 "fmt"
 "path/filepath"
 "runtime"
 "testing"

 "hoja-p5-main/internal/nativeboard"
)

func TestP1T01RunArguments(t *testing.T){
 abs:=filepath.Join(t.TempDir(),"profile")
 cases:=[]struct{id string;args []string;want string}{
  {"T01-no-profile",nil,"PROFILE_ARGUMENT"},
  {"T01-relative",[]string{"--profile","rel"},"PROFILE_ARGUMENT"},
  {"T01-two-modes",[]string{"--profile",abs,"--dual-trial","--usb-only-trial"},"PROFILE_ARGUMENT"},
  {"T01-positional",[]string{"--profile",abs,"extra"},"PROFILE_ARGUMENT"},
  {"T01-unknown-flag",[]string{"--profile",abs,"--bogus"},"PROFILE_ARGUMENT"},
 }
 if runtime.GOOS=="windows"{
  cases=append(cases,struct{id string;args []string;want string}{"T01-usb-only-unprovisioned",[]string{"--profile",abs,"--usb-only-trial"},"PROFILE_OPEN"})
 }
 for _,c:=range cases{
  got:=run(c.args);out:="PASS";if got!=c.want{out="FAIL"}
  t.Logf("HOJA_RESULT %s %s %s",c.id,out,fmt.Sprintf("got=%s want=%s",got,c.want))
 }
 if runtime.GOOS!="windows"{return}
 held:=filepath.Join(t.TempDir(),"usb-only-native-profile")
 release,e:=nativeboard.LockProfile(held);if e!=nil{t.Fatal("lock",e)}
 got:=run([]string{"--profile",held,"--usb-only-trial"});release()
 out:="PASS";if got!="PROFILE_LOCK"{out="FAIL"}
 t.Logf("HOJA_RESULT T01-locked %s got=%s want=PROFILE_LOCK",out,got)
}
