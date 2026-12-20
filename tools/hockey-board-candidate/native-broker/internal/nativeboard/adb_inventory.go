package nativeboard

import("errors";"sync")

// Approved adb.exe SHA-256 inventory (PO 2026-12-18): the separately
// installed platform-tools adb.exe is trusted only when its file digest is
// listed here. Developer-managed; a new platform-tools version is added only
// after a separate explicit approval with its provenance recorded in the
// release notes. Never auto-installed or auto-learned from the machine
// (no trust-on-first-use). H1 (PO approval 2026-12-18): one entry for the
// official Android SDK Platform-Tools 37.0.3 Windows adb.exe, downloaded by
// the PO from dl.google.com and Authenticode-signed by Google LLC; provenance
// in docs/HOJA_HOME_ARTIFACT_VERIFY_20261218.md (validation branch).
var approvedADBInventory=map[string]string{
 // "<64 lowercase hex sha256>": "platform-tools <version> (approved <date>, <approver>)",
 "bae5ce98846b19caa74a34900850caa8b21d01976932b2ad83baeb5de5651aee": "platform-tools 37.0.3 (approved 2026-12-18, PO)",
}
var approvedADBInventoryMu sync.RWMutex
var errADBNotApproved=errors.New("ADB digest is not in the approved inventory")
var errADBForeignOwner=errors.New("approved ADB port owned by an unapproved process")
var errProfileHold=errors.New("board profile requires operator review (HOLD)")
func adbHashApproved(pin string)bool{
 if !hexN(pin,64){return false}
 approvedADBInventoryMu.RLock();defer approvedADBInventoryMu.RUnlock()
 _,ok:=approvedADBInventory[pin];return ok
}
// ADBDigestApproved lets the launcher decide, before starting the kit's
// adb.exe server, that its file digest is in the approved inventory. The
// broker re-verifies the running owner independently in every mode.
func ADBDigestApproved(pin string)bool{return adbHashApproved(pin)}

// Fixed stage names for a paired broker that cannot open (field 2026-12-20:
// a foreign ADB server was reported only as PROFILE_OPEN). The launcher maps
// them to plain teacher text; nothing else about the error is printed.
const(
 BrokerStageADBForeign="ADB_FOREIGN"         // the ADB port belongs to a program the board cannot verify
 BrokerStageADBNotApproved="ADB_NOT_APPROVED" // a running adb.exe whose digest is not approved
 BrokerStageUSBHold="USB_HOLD"               // the phone connection could not be verified at start
 BrokerStageProfileOpen="PROFILE_OPEN"
)
var errUSBHeldAtStart=errors.New("USB connection held at start")
func BrokerOpenStage(e error)string{
 switch{
 case errors.Is(e,errADBForeignOwner):return BrokerStageADBForeign
 case errors.Is(e,errADBNotApproved):return BrokerStageADBNotApproved
 case errors.Is(e,errUSBHeldAtStart):return BrokerStageUSBHold
 }
 return BrokerStageProfileOpen
}
