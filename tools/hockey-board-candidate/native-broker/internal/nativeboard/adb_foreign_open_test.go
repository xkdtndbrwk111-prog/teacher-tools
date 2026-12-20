package nativeboard

import (
 "fmt"
 "testing"
)

// Field 2026-12-20: a paired broker that cannot verify the ADB server reports
// a named stage (launcher shows plain text) instead of PROFILE_OPEN.
func TestBrokerOpenStageNames(t *testing.T){
 for _,x:=range []struct{e error;want string}{
  {errADBForeignOwner,BrokerStageADBForeign},
  {fmt.Errorf("open: %w",errADBForeignOwner),BrokerStageADBForeign},
  {errADBNotApproved,BrokerStageADBNotApproved},
  {errUSBHeldAtStart,BrokerStageUSBHold},
  {errDualProfile,BrokerStageProfileOpen},
  {errProfileHold,BrokerStageProfileOpen},
 }{if got:=BrokerOpenStage(x.e);got!=x.want{p2Result(t,"BROKER-OPEN-STAGE","FAIL",got);t.Fatal(x.e,got)}}
 p2Result(t,"BROKER-OPEN-STAGE","PASS","foreign_and_unapproved_adb_named_other_open_failures_unchanged")
}
