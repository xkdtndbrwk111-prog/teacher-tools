//go:build windows

package nativeboard

import (
 "context"
 "crypto/sha256"
 "encoding/binary"
 "encoding/hex"
 "errors"
 "io"
 "os"
 "path/filepath"
 "strings"
 "sync"
 "syscall"
 "unsafe"
)

var adbIPHelper=syscall.NewLazyDLL("iphlpapi.dll")
var adbTCPTable=adbIPHelper.NewProc("GetExtendedTcpTable")
var adbKernel=syscall.NewLazyDLL("kernel32.dll")
var adbProcessImage=adbKernel.NewProc("QueryFullProcessImageNameW")
var adbWaitProcess=adbKernel.NewProc("WaitForSingleObject")

// Own the process handle for its entire lifetime; never attach to a replacement
// PID automatically. This verifies local listener ownership, not device trust.
type adbWindowsOwner struct{
 mu sync.Mutex
 handle syscall.Handle
 pid uint32
 serverPort int
}
func adbTCPRows(family uintptr)([]byte,error){
 var size uint32
 rc,_,_:=adbTCPTable.Call(0,uintptr(unsafe.Pointer(&size)),0,family,3,0)
 if rc!=122||size<4||size>8*1024*1024{return nil,errors.New("TCP ownership table unavailable")}
 for attempt:=0;attempt<3;attempt++{
  if size<4||size>8*1024*1024{return nil,errors.New("TCP table exceeds bound")}
  buf:=make([]byte,size);rc,_,_:=adbTCPTable.Call(uintptr(unsafe.Pointer(&buf[0])),uintptr(unsafe.Pointer(&size)),0,family,3,0)
  if rc==0&&size>=4&&int(size)<=len(buf){return buf[:size],nil}
  if rc!=122{return nil,errors.New("TCP ownership table unavailable")}
 }
 return nil,errors.New("TCP ownership table unstable")
}
func adbCheckTCPRows(buf []byte,ipv6 bool,port int,pid uint32)(int,error){
 if len(buf)<4{return 0,errors.New("invalid TCP table")}
 rowSize,portOff,pidOff:=24,8,20
 if ipv6{rowSize,portOff,pidOff=56,20,52}
 n:=uint64(binary.LittleEndian.Uint32(buf[:4]))
 if n>uint64((len(buf)-4)/rowSize){return 0,errors.New("invalid TCP table")}
 matched:=0
 for i:=0;i<int(n);i++{
  row:=buf[4+i*rowSize:4+(i+1)*rowSize]
  if int(binary.BigEndian.Uint16(row[portOff:portOff+2]))!=port{continue}
  if binary.LittleEndian.Uint32(row[pidOff:pidOff+4])!=pid{return 0,errors.New("foreign TCP listener")}
  if ipv6{
   for j:=0;j<15;j++{if row[j]!=0{return 0,errors.New("non-loopback listener")}}
   if row[15]!=1{return 0,errors.New("non-loopback listener")}
  }else if row[4]!=127||row[5]!=0||row[6]!=0||row[7]!=1{return 0,errors.New("non-loopback listener")}
  matched++
 }
 return matched,nil
}
func(o *adbWindowsOwner)checkPort(port int)error{
 if port<1024||port>65535{return errors.New("invalid TCP listener")}
 v4,e:=adbTCPRows(2);if e!=nil{return e}
 n,e:=adbCheckTCPRows(v4,false,port,o.pid);if e!=nil||n!=1{return errors.New("required IPv4 loopback owner not verified")}
 v6,e:=adbTCPRows(23);if e!=nil{return e}
 _,e=adbCheckTCPRows(v6,true,port,o.pid);return e
}
func(o *adbWindowsOwner)check(ctx context.Context,port int)error{
 o.mu.Lock();defer o.mu.Unlock()
 if e:=ctx.Err();e!=nil{return e}
 if o.handle==0{return errors.New("ADB owner closed")}
 rc,_,_:=adbWaitProcess.Call(uintptr(o.handle),0)
 if rc==0{return errApprovedADBStopped};if rc!=258{return errors.New("approved ADB process state unknown")}
 if e:=o.checkPort(o.serverPort);e!=nil{return e}
 if port!=o.serverPort{if e:=o.checkPort(port);e!=nil{return e}}
 return ctx.Err()
}
func(o *adbWindowsOwner)close(){o.mu.Lock();defer o.mu.Unlock();if o.handle!=0{_ = syscall.CloseHandle(o.handle);o.handle=0}}

// The native provisioning layer supplies explicit approved PID, absolute
// executable path and independently obtained expected digest. It is not a
// trust-on-first-use scan or a path from WebView/remote input.
func newPinnedWindowsOwner(ctx context.Context,pid uint32,port int,path,pin string)(*adbWindowsOwner,error){
 fail:=errors.New("approved local process unverified")
 if pid==0||port<1024||port>65535||!filepath.IsAbs(path)||!hexN(pin,64){return nil,fail}
 canonical,e:=filepath.EvalSymlinks(path);if e!=nil{return nil,errors.New("approved process path unavailable")}
 if !strings.EqualFold(filepath.Clean(path),filepath.Clean(canonical)){return nil,errors.New("approved process path is not canonical")}
 h,e:=syscall.OpenProcess(0x1000|0x00100000,false,pid);if e!=nil{return nil,fail}
 o:=&adbWindowsOwner{handle:h,pid:pid,serverPort:port}
 passed:=false;defer func(){if !passed{o.close()}}()
 buf:=make([]uint16,32768);n:=uint32(len(buf))
 rc,_,_:=adbProcessImage.Call(uintptr(h),0,uintptr(unsafe.Pointer(&buf[0])),uintptr(unsafe.Pointer(&n)))
 if rc==0||n==0||int(n)>=len(buf){return nil,errors.New("approved process image unavailable")}
 image:=syscall.UTF16ToString(buf[:n]);resolved,e:=filepath.EvalSymlinks(image);if e!=nil||!strings.EqualFold(filepath.Clean(resolved),filepath.Clean(canonical)){return nil,errors.New("approved process image path mismatch")}
 f,e:=os.Open(path);if e!=nil{return nil,fail};defer f.Close()
 info,e:=f.Stat();if e!=nil||!info.Mode().IsRegular()||info.Size()<1||info.Size()>64*1024*1024{return nil,fail}
 hash:=sha256.New();read,e:=io.Copy(hash,io.LimitReader(f,64*1024*1024+1))
 if e!=nil||read!=info.Size()||hex.EncodeToString(hash.Sum(nil))!=pin{return nil,errors.New("approved process digest mismatch")}
 if e=o.check(ctx,port);e!=nil{return nil,e}
 passed=true;return o,nil
}
func newApprovedWindowsADBLink(ctx context.Context,pid uint32,port int,path,pin,serial string)(*adbWindowsOwner,*adbBoardLink,error){
 if !strings.EqualFold(filepath.Base(path),"adb.exe")||!adbSafeSerial(serial){return nil,nil,errors.New("approved ADB configuration required")}
 owner,e:=newPinnedWindowsOwner(ctx,pid,port,path,pin);if e!=nil{return nil,nil,e}
 runner,e:=newADBSocketRunner(port,owner.check);if e!=nil{owner.close();return nil,nil,e}
 link,e:=newADBBoardLink(ctx,serial,runner.run,owner.check)
 // On a post-allocation error return the owner/link for exact cleanup.
 // Unknown allocation without a handle is HOLD; never remove-all.
 if link==nil{owner.close();return nil,nil,e}
 return owner,link,e
}
