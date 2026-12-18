//go:build windows

package nativeboard

import (
 "context"
 "encoding/json"
 "io"
 "os"
 "path/filepath"
 "strings"
 "syscall"
 "time"
 "unsafe"
)

// Explicit non-inheriting ACL: this Windows user only. The P5 handoff file
// is plaintext for the approved app-local import, never printed or DPAPI
// exported. No automatic transfer, ADB shell, or cloud connection.
func writePairHandoff(path string,raw []byte)error{
 tok,e:=syscall.OpenCurrentProcessToken();if e!=nil{return errDualProfile};defer tok.Close()
 u,e:=tok.GetTokenUser();if e!=nil{return errDualProfile}
 sid,e:=u.User.Sid.String();if e!=nil{return errDualProfile}
 desc,e:=syscall.UTF16PtrFromString("D:P(A;;FA;;;"+sid+")");if e!=nil{return errDualProfile}
 adv:=syscall.NewLazyDLL("advapi32.dll").NewProc("ConvertStringSecurityDescriptorToSecurityDescriptorW")
 var sd uintptr
 ok,_,_:=adv.Call(uintptr(unsafe.Pointer(desc)),1,uintptr(unsafe.Pointer(&sd)),0)
 if ok==0||sd==0{return errDualProfile};defer localFree.Call(sd)
 sa:=syscall.SecurityAttributes{Length:uint32(unsafe.Sizeof(syscall.SecurityAttributes{})),SecurityDescriptor:sd}
 name,e:=syscall.UTF16PtrFromString(path);if e!=nil{return errDualProfile}
 h,e:=syscall.CreateFile(name,syscall.GENERIC_WRITE,0,&sa,syscall.CREATE_NEW,syscall.FILE_ATTRIBUTE_NORMAL,0);if e!=nil{return errDualProfile}
 f:=os.NewFile(uintptr(h),path);success:=false
 defer func(){f.Close();if !success{_ = os.Remove(path)}}()
 n,e:=f.Write(raw);if e!=nil||n!=len(raw)||f.Sync()!=nil||f.Close()!=nil{return errDualProfile}
 success=true;return nil
}

// Caller holds the same isolated native profile lock as --dual-provision.
// Pairing must already be approved; health observer independently checks
// logical TLS pin, Me/class identity, exact ADB owner and live P5 boot.
func ProvisionDualPair(profile string,in io.Reader)error{
 if !filepath.IsAbs(profile)||!strings.EqualFold(filepath.Base(profile),"dual-native-profile"){return errDualProfile}
 canonical,e:=filepath.EvalSymlinks(profile);if e!=nil||!strings.EqualFold(filepath.Clean(canonical),filepath.Clean(profile)){return errDualProfile}
 for _,name:=range []string{"board.dat","dual.dat","intent.dat","transition.dat","p5-session.json"}{if _,e=os.Lstat(filepath.Join(profile,name));!os.IsNotExist(e){return errDualProfile}}
 q,e:=parsePairProvision(in,time.Now());if e!=nil{return e}
 ctx,cancel:=context.WithTimeout(context.Background(),20*time.Second);defer cancel()
 a:=q.ADB
 owner,e:=newApprovedWindowsOwner(ctx,a.Port,a.Path,a.Pin);if e!=nil{return errDualProfile};defer owner.close()
 if owner.pid!=a.PID{return errDualProfile}
 runner,e:=newADBSocketRunner(a.Port,owner.check);if e!=nil{return errDualProfile}
 o:=&approvedUSBObserver{credential:q.Credential,serial:a.Serial,serverPort:a.Port,run:runner.run,check:owner.check}
 defer func(){cleanup,stop:=context.WithTimeout(context.Background(),3*time.Second);defer stop();o.close(cleanup)}()
 health:=o.observe(ctx);if health.kind!=usbAvailable{return errDualProfile}
 d,p,e:=q.makePair(health.state,time.Now());if e!=nil{return e}
 raw,e:=json.Marshal(d);if e!=nil{return errDualProfile};defer clear(raw)
 phone,e:=json.Marshal(p);if e!=nil{return errDualProfile};defer clear(phone)
 // The dual record is the startup commit point. If phone output or board
 // protection fails, the broker cannot start with a complete dual profile.
 handoff:=filepath.Join(profile,"p5-session.json")
 if writePairHandoff(handoff,phone)!=nil{return errDualProfile}
 committed:=false
 defer func(){if !committed{_ = os.Remove(handoff)}}()
 if SaveCredential(filepath.Join(profile,"board.dat"),q.Credential)!=nil||saveProtected(filepath.Join(profile,"dual.dat"),raw)!=nil{return errDualProfile}
 committed=true
 return nil
}
