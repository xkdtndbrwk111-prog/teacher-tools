//go:build !windows

package nativeboard

func ProbeUSBPhone(int)string{return USBPhoneNone}
