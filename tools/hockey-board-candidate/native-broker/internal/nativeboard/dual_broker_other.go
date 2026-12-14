//go:build !windows
package nativeboard
func OpenDualBroker(string)(*Broker,error){return nil,errDualProfile}
