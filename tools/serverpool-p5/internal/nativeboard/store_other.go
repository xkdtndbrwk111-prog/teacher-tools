//go:build !windows

package nativeboard
import "errors"
func SaveCredential(string,Credential)error{return errors.New("Windows DPAPI required")}
func LoadCredential(string)(Credential,error){return Credential{},errors.New("Windows DPAPI required")}
