//go:build windows

package nativeboard

import (
 "encoding/json"
 "errors"
 "io"
 "os"
 "path/filepath"
 "runtime"
 "syscall"
 "unsafe"
)
var crypt32=syscall.NewLazyDLL("crypt32.dll")
var kernel32=syscall.NewLazyDLL("kernel32.dll")
var protect=crypt32.NewProc("CryptProtectData")
var unprotect=crypt32.NewProc("CryptUnprotectData")
var localFree=kernel32.NewProc("LocalFree")
var moveFile=kernel32.NewProc("MoveFileExW")
type dataBlob struct{Size uint32;Data *byte}
func dpapi(raw []byte,decrypt bool)([]byte,error){
 if len(raw)==0||len(raw)>65536{return nil,errors.New("invalid protected data")}
 in:=dataBlob{uint32(len(raw)),&raw[0]};var out dataBlob
 fn:=protect;if decrypt{fn=unprotect}
 // CRYPTPROTECT_UI_FORBIDDEN; no LOCAL_MACHINE flag => CurrentUser.
 ok,_,_:=fn.Call(uintptr(unsafe.Pointer(&in)),0,0,0,0,1,uintptr(unsafe.Pointer(&out)))
 runtime.KeepAlive(raw)
 if ok==0||out.Data==nil{return nil,errors.New("Windows credential protection failed")}
 defer localFree.Call(uintptr(unsafe.Pointer(out.Data)))
 if out.Size==0||out.Size>65536{return nil,errors.New("invalid protected credential")}
 buf:=unsafe.Slice(out.Data,int(out.Size));result:=append([]byte(nil),buf...);if decrypt{clear(buf)};return result,nil
}
func SaveCredential(path string,c Credential)error{
 if !validCredential(c,false){return errors.New("invalid credential")}
 raw,e:=json.Marshal(c);if e!=nil{return e};defer clear(raw)
 return saveProtected(path,raw)
}
func saveProtected(path string,raw []byte)error{
 encrypted,e:=dpapi(raw,false);if e!=nil{return e}
 if e=os.MkdirAll(filepath.Dir(path),0700);e!=nil{return e}
 f,e:=os.CreateTemp(filepath.Dir(path),".board-*.tmp");if e!=nil{return e};name:=f.Name();defer os.Remove(name)
 if _,e=f.Write(encrypted);e!=nil{f.Close();return e};if e=f.Sync();e!=nil{f.Close();return e};if e=f.Close();e!=nil{return e}
 src,e:=syscall.UTF16PtrFromString(name);if e!=nil{return e};dst,e:=syscall.UTF16PtrFromString(path);if e!=nil{return e}
 ok,_,_:=moveFile.Call(uintptr(unsafe.Pointer(src)),uintptr(unsafe.Pointer(dst)),9)
 runtime.KeepAlive(src);runtime.KeepAlive(dst);if ok==0{return errors.New("credential replace failed")};return nil
}
func loadProtected(path string)([]byte,error){
 f,e:=os.Open(path);if e!=nil{return nil,e};defer f.Close()
 raw,e:=io.ReadAll(io.LimitReader(f,65537));if e!=nil||len(raw)>65536{return nil,errors.New("invalid protected file")}
 return dpapi(raw,true)
}
func LoadCredential(path string)(Credential,error){
 var c Credential;raw,e:=loadProtected(path);if e!=nil{return c,e};defer clear(raw)
 if json.Unmarshal(raw,&c)!=nil||!validCredential(c,false){return Credential{},errors.New("invalid credential")};return c,nil
}
