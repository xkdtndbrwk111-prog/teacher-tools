//go:build !windows

package nativeboard

import "io"

// Windows DPAPI/ADB owner checks are required; other platforms refuse.
func ProvisionDualNativePair(string,io.Reader,io.Writer)error{return errDualNativePair}
