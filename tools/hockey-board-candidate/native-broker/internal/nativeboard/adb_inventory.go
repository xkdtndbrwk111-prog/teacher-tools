package nativeboard

import("errors";"sync")

// Approved adb.exe SHA-256 inventory (PO 2026-12-18): the separately
// installed platform-tools adb.exe is trusted only when its file digest is
// listed here. Developer-managed; a new platform-tools version is added only
// after a separate explicit approval with its provenance recorded in the
// release notes. Never auto-installed or auto-learned from the machine
// (no trust-on-first-use). Intentionally empty in this candidate: no digest
// has been approved yet, so field use stays HOLD until one is added.
var approvedADBInventory=map[string]string{
 // "<64 lowercase hex sha256>": "platform-tools <version> (approved <date>, <approver>)",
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
