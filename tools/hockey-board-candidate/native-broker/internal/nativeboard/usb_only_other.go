//go:build !windows

package nativeboard

import "io"

// Windows DPAPI/ADB owner checks are required; other platforms refuse.
func ProvisionUSBOnlyPair(string,io.Reader,io.Writer)error{return errUSBOnlyProfile}
func OpenUSBOnlyBroker(string)(*Broker,error){return nil,errUSBOnlyProfile}
