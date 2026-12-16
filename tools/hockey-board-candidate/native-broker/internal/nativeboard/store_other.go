//go:build !windows && !(darwin && macstandin)

package nativeboard
import "errors"
func SaveCredential(string,Credential)error{return errors.New("Windows DPAPI required")}
func LoadCredential(string)(Credential,error){return Credential{},errors.New("Windows DPAPI required")}

func saveProtected(string,[]byte)error{return errors.New("Windows DPAPI required")}
func loadProtected(string)([]byte,error){return nil,errors.New("Windows DPAPI required")}
