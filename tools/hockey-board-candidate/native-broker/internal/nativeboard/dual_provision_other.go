//go:build !windows
package nativeboard
import "io"
func ProvisionDualProfile(string,io.Reader)error{return errDualProfile}

func ProvisionDualPair(string,io.Reader)error{return errDualProfile}
