//go:build windows

package nativeboard

import (
 "context"
 "time"
)

// The running server is adopted only if its digest is in the approved
// inventory and it owns the single loopback listener (no TOFU).
func ProbeUSBPhone(port int)string{
 ctx,cancel:=context.WithTimeout(context.Background(),20*time.Second);defer cancel()
 path,pin,e:=approvedRunningADB(port);if e!=nil{return USBPhoneNone}
 owner,e:=newApprovedWindowsOwner(ctx,port,path,pin);if e!=nil{return USBPhoneNone};defer owner.close()
 runner,e:=newADBSocketRunner(port,owner.check);if e!=nil{return USBPhoneNone}
 return classifyUSBPhone(ctx,runner.run)
}
