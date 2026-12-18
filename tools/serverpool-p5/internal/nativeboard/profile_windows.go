//go:build windows
package nativeboard
import("os";"path/filepath";"syscall")
func LockProfile(path string)(func(),error){
 if e:=os.MkdirAll(path,0700);e!=nil{return nil,e}
 p,e:=syscall.UTF16PtrFromString(filepath.Join(path,"native-owner.lock"));if e!=nil{return nil,e}
 h,e:=syscall.CreateFile(p,syscall.GENERIC_READ|syscall.GENERIC_WRITE,0,nil,syscall.OPEN_ALWAYS,syscall.FILE_ATTRIBUTE_NORMAL,0)
 if e!=nil{return nil,e}
 return func(){_ = syscall.CloseHandle(h)},nil
}
