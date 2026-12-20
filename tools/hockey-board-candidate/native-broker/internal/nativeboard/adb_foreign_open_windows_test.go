//go:build windows

package nativeboard

import (
 "context"
 "crypto/sha256"
 "encoding/hex"
 "errors"
 "os"
 "path/filepath"
 "strings"
 "testing"
 "time"
)

// Field 2026-12-20 (home PC round 4): the ADB server was started by hand from
// another copy of the same approved adb.exe. The paired broker adopts it after
// full verification instead of failing; an unapproved copy stays refused and
// is never stopped.
func TestADBOwnerAdoptsApprovedServerAtOtherPath(t *testing.T){
 a:=p1StartADB(t,1);withApprovedADB(t,a.pin)
 ctx,cancel:=context.WithTimeout(context.Background(),20*time.Second);defer cancel()
 // The profile recorded a different location of the same approved file.
 other:=filepath.Join(canonTemp(t),"kit","platform-tools");if e:=os.MkdirAll(other,0700);e!=nil{t.Fatal(e)}
 raw,e:=os.ReadFile(a.exe);if e!=nil{t.Fatal(e)}
 recorded:=filepath.Join(other,"adb.exe");if e=os.WriteFile(recorded,raw,0700);e!=nil{t.Fatal(e)}
 if _,e=newApprovedWindowsOwner(ctx,a.port,recorded,a.pin);!errors.Is(e,errADBForeignOwner){t.Fatal("strict pin should refuse other path",e)}
 o,e:=openApprovedWindowsOwner(ctx,a.port,recorded,a.pin)
 if e!=nil||o==nil||o.pid!=a.pid()||!strings.EqualFold(o.path,a.exe){p2Result(t,"ADB-ADOPT-APPROVED-OTHER-PATH","FAIL",BrokerOpenStage(e));t.Fatal(e)}
 if e=o.check(ctx,a.port);e!=nil{t.Fatal("adopted owner check",e)}
 o.close()
 p2Result(t,"ADB-ADOPT-APPROVED-OTHER-PATH","PASS","same_approved_digest_other_location_adopted_after_owner_path_digest_listener_checks")
 // A running adb.exe whose digest is not approved: named stage, process untouched.
 approvedADBInventoryMu.Lock();delete(approvedADBInventory,a.pin);approvedADBInventoryMu.Unlock()
 fake:=strings.Repeat("ab",32);withApprovedADB(t,fake)
 _,e=openApprovedWindowsOwner(ctx,a.port,recorded,fake)
 st:=BrokerOpenStage(e)
 if (st!=BrokerStageADBNotApproved&&st!=BrokerStageADBForeign)||adbPIDExited(a.pid()){p2Result(t,"ADB-FOREIGN-NAMED","FAIL",st);t.Fatal(e,st)}
 sum:=sha256.Sum256(raw);if hex.EncodeToString(sum[:])!=a.pin{t.Fatal("fixture")}
 p2Result(t,"ADB-FOREIGN-NAMED","PASS","unapproved_running_adb_named_"+st+"_not_killed")
}
