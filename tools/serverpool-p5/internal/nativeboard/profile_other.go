//go:build !windows
package nativeboard
import "errors"
func LockProfile(string)(func(),error){return nil,errors.New("Windows required")}
