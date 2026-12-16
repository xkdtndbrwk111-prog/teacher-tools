//go:build darwin && macstandin

package nativeboard

// TEST-ONLY macOS stand-in storage (NOT RELEASE). Windows uses CurrentUser
// DPAPI; here records are plain owner-only (0600) files inside an owner-only
// (0700) directory on an unsynced local disk. This is weaker than DPAPI and
// is acceptable only for the synthetic Mac field rehearsal.

import (
 "encoding/json"
 "errors"
 "io"
 "os"
 "path/filepath"
 "syscall"
)

func macPrivateDir(dir string)error{
 st,e:=os.Lstat(dir);if e!=nil{return e}
 sys,ok:=st.Sys().(*syscall.Stat_t)
 if !st.IsDir()||!ok||int(sys.Uid)!=os.Getuid()||st.Mode().Perm()&0o077!=0{return errors.New("owner-only directory required")}
 return nil
}
func saveProtected(path string,raw []byte)error{
 if len(raw)==0||len(raw)>65536{return errors.New("invalid protected data")}
 dir:=filepath.Dir(path);if e:=macPrivateDir(dir);e!=nil{return e}
 f,e:=os.CreateTemp(dir,".rec-*.tmp");if e!=nil{return e};name:=f.Name();defer os.Remove(name)
 if e=f.Chmod(0o600);e!=nil{f.Close();return e}
 if _,e=f.Write(raw);e!=nil{f.Close();return e};if e=f.Sync();e!=nil{f.Close();return e};if e=f.Close();e!=nil{return e}
 return os.Rename(name,path)
}
func loadProtected(path string)([]byte,error){
 if e:=macPrivateDir(filepath.Dir(path));e!=nil{return nil,e}
 fd,e:=syscall.Open(path,syscall.O_RDONLY|syscall.O_NOFOLLOW,0);if e!=nil{if errors.Is(e,syscall.ENOENT){return nil,os.ErrNotExist};return nil,e}
 f:=os.NewFile(uintptr(fd),path);defer f.Close()
 st,e:=f.Stat();if e!=nil{return nil,e}
 sys,ok:=st.Sys().(*syscall.Stat_t)
 if !st.Mode().IsRegular()||!ok||int(sys.Uid)!=os.Getuid()||st.Mode().Perm()&0o077!=0{return nil,errors.New("owner-only regular file required")}
 raw,e:=io.ReadAll(io.LimitReader(f,65537));if e!=nil||len(raw)>65536{return nil,errors.New("invalid protected file")}
 return raw,nil
}
func SaveCredential(path string,c Credential)error{
 if !validCredential(c,false){return errors.New("invalid credential")}
 raw,e:=json.Marshal(c);if e!=nil{return e};defer clear(raw);return saveProtected(path,raw)
}
func LoadCredential(path string)(Credential,error){
 var c Credential;raw,e:=loadProtected(path);if e!=nil{return c,e};defer clear(raw)
 if json.Unmarshal(raw,&c)!=nil||!validCredential(c,false){return Credential{},errors.New("invalid credential")};return c,nil
}
