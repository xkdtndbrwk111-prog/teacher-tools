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
 "time"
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
 path,pin string // set for inventory-approved owners that may be re-acquired
 closed bool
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
 if o.handle==0{if !o.closed&&o.path!=""{return errApprovedADBStopped};return errors.New("ADB owner closed")}
 rc,_,_:=adbWaitProcess.Call(uintptr(o.handle),0)
 if rc==0{return errApprovedADBStopped};if rc!=258{return errors.New("approved ADB process state unknown")}
 if e:=o.checkPort(o.serverPort);e!=nil{return e}
 if port!=o.serverPort{if e:=o.checkPort(port);e!=nil{return e}}
 return ctx.Err()
}
func(o *adbWindowsOwner)close(){o.mu.Lock();defer o.mu.Unlock();o.closed=true;if o.handle!=0{_ = syscall.CloseHandle(o.handle);o.handle=0}}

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
 owner,e:=newApprovedWindowsOwner(ctx,port,path,pin);if e!=nil{return nil,nil,e}
 if owner.pid!=pid{owner.close();return nil,nil,errADBForeignOwner}
 runner,e:=newADBSocketRunner(port,owner.check);if e!=nil{owner.close();return nil,nil,e}
 link,e:=newADBBoardLink(ctx,serial,runner.run,owner.check)
 // On a post-allocation error return the owner/link for exact cleanup.
 // Unknown allocation without a handle is HOLD; never remove-all.
 if link==nil{owner.close();return nil,nil,e}
 return owner,link,e
}

// The single IPv4 127.0.0.1 listener owner of the approved ADB port. Any
// non-loopback, duplicate or split ownership is not an ordinary state.
func adbListenerOwner(port int)(uint32,error){
 if port<1024||port>65535{return 0,errors.New("invalid TCP listener")}
 buf,e:=adbTCPRows(2);if e!=nil{return 0,e}
 if len(buf)<4{return 0,errors.New("invalid TCP table")}
 n:=uint64(binary.LittleEndian.Uint32(buf[:4]))
 if n>uint64((len(buf)-4)/24){return 0,errors.New("invalid TCP table")}
 var pid uint32;found:=0
 for i:=0;i<int(n);i++{
  row:=buf[4+i*24:4+(i+1)*24]
  if int(binary.BigEndian.Uint16(row[8:10]))!=port{continue}
  if row[4]!=127||row[5]!=0||row[6]!=0||row[7]!=1{return 0,errADBForeignOwner}
  p:=binary.LittleEndian.Uint32(row[20:24]);if found>0&&p!=pid{return 0,errADBForeignOwner};pid=p;found++
 }
 if found==0{return 0,errApprovedADBStopped}
 if found!=1||pid==0{return 0,errADBForeignOwner}
 return pid,nil
}
// PID-independent approval (D1): the PID is discovered from the actual port
// owner, then path, file SHA-256 (which must be in the approved inventory)
// and listener ownership are verified independently. Device identity is
// verified separately by the observer (serial + USB transport).
func newApprovedWindowsOwner(ctx context.Context,port int,path,pin string)(*adbWindowsOwner,error){
 if !adbHashApproved(pin){return nil,errADBNotApproved}
 if !strings.EqualFold(filepath.Base(path),"adb.exe"){return nil,errors.New("approved ADB configuration required")}
 // The TCP table can briefly still list a terminating server. A listener
 // whose process has exited is not an owner; retry (bounded) instead of
 // treating it as foreign. A LIVE process that fails path/digest checks
 // while still owning the port is a foreign owner (security hold).
 last:=errApprovedADBStopped
 for attempt:=0;attempt<4;attempt++{
  if attempt>0{select{case <-ctx.Done():return nil,errApprovedADBStopped;case <-time.After(200*time.Millisecond):}}
  pid,e:=adbListenerOwner(port)
  if errors.Is(e,errApprovedADBStopped){return nil,e}
  if e!=nil{last=errADBForeignOwner;continue}
  o,e:=newPinnedWindowsOwner(ctx,pid,port,path,pin)
  if e==nil{o.path,o.pin=path,pin;return o,nil}
  if errors.Is(e,errApprovedADBStopped)||adbPIDExited(pid){last=errApprovedADBStopped;continue}
  if again,e2:=adbListenerOwner(port);e2==nil&&again==pid&&!adbPIDExited(pid){return nil,errADBForeignOwner}
  last=errADBForeignOwner
 }
 return nil,last
}
func adbPIDExited(pid uint32)bool{
 h,e:=syscall.OpenProcess(0x00100000,false,pid);if e!=nil{return true}
 defer syscall.CloseHandle(h)
 rc,_,_:=adbWaitProcess.Call(uintptr(h),0);return rc==0
}
// After the approved server exited (reboot, adb kill-server, crash), adopt
// a replacement only after full independent re-verification. No listener yet
// keeps ordinary loss; a listener that fails verification is a trust failure.
func(o *adbWindowsOwner)reacquire(ctx context.Context)error{
 o.mu.Lock();h,path,pin,port,closed:=o.handle,o.path,o.pin,o.serverPort,o.closed;o.mu.Unlock()
 if closed{return errors.New("ADB owner closed")}
 if path==""||pin==""{return errApprovedADBStopped}
 if h!=0{
  rc,_,_:=adbWaitProcess.Call(uintptr(h),0)
  if rc==258{return nil};if rc!=0{return errors.New("approved ADB process state unknown")}
 }
 n,e:=adoptApprovedWindowsOwner(ctx,port,path,pin);if e!=nil{return e}
 o.mu.Lock();defer o.mu.Unlock()
 if o.closed{n.close();return errors.New("ADB owner closed")}
 if o.handle!=0{_ = syscall.CloseHandle(o.handle)}
 o.handle,o.pid,o.path,o.pin=n.handle,n.pid,n.path,n.pin;n.handle=0
 return nil
}
// Start before the approved ADB server is running (school PC boot): the
// owner holds no process yet, reports ordinary loss, and adopts a server
// only through reacquire's full verification.
func newDeferredWindowsOwner(port int,path,pin string)(*adbWindowsOwner,error){
 if !adbHashApproved(pin){return nil,errADBNotApproved}
 if port<1024||port>65535||!filepath.IsAbs(path)||!strings.EqualFold(filepath.Base(path),"adb.exe"){return nil,errors.New("approved ADB configuration required")}
 return &adbWindowsOwner{serverPort:port,path:path,pin:pin},nil
}
func openApprovedWindowsOwner(ctx context.Context,port int,path,pin string)(*adbWindowsOwner,error){
 o,e:=adoptApprovedWindowsOwner(ctx,port,path,pin)
 if errors.Is(e,errApprovedADBStopped){return newDeferredWindowsOwner(port,path,pin)}
 return o,e
}
// Field 2026-12-20 (home PC, round 4): a server started by hand from another
// copy of the same approved adb.exe (e.g. the kit's platform-tools) failed
// the recorded-path pin and the board did not start. The approved inventory
// digest is the trust root (pairing already adopts any approved-digest
// listener), so such a server is adopted after the same full verification:
// listener owner, image path, file digest in the inventory, single loopback
// listener. Anything else stays a foreign owner; nothing is killed.
func adoptApprovedWindowsOwner(ctx context.Context,port int,path,pin string)(*adbWindowsOwner,error){
 o,e:=newApprovedWindowsOwner(ctx,port,path,pin)
 if !errors.Is(e,errADBForeignOwner){return o,e}
 running,runningPin,e2:=approvedRunningADB(port)
 if e2!=nil{if errors.Is(e2,errADBNotApproved){return nil,errADBNotApproved};return nil,e}
 if strings.EqualFold(filepath.Clean(running),filepath.Clean(path))&&runningPin==pin{return nil,e}
 return newApprovedWindowsOwner(ctx,port,running,runningPin)
}
// Automatic ADB selection for pairing (teacher UX 2026-12-18): the running
// single loopback listener's own executable. Returns its canonical path and
// file digest only when that digest is in the approved inventory; callers
// still pass both to newApprovedWindowsOwner, which re-verifies the owner,
// path, digest and listener. Nothing is learned or trusted on first use.
func approvedRunningADB(port int)(string,string,error){
 pid,e:=adbListenerOwner(port);if e!=nil{return "","",e}
 h,e:=syscall.OpenProcess(0x1000,false,pid);if e!=nil{return "","",errApprovedADBStopped}
 defer syscall.CloseHandle(h)
 buf:=make([]uint16,32768);n:=uint32(len(buf))
 rc,_,_:=adbProcessImage.Call(uintptr(h),0,uintptr(unsafe.Pointer(&buf[0])),uintptr(unsafe.Pointer(&n)))
 if rc==0||n==0||int(n)>=len(buf){return "","",errADBForeignOwner}
 canonical,e:=filepath.EvalSymlinks(syscall.UTF16ToString(buf[:n]));if e!=nil{return "","",errADBForeignOwner}
 canonical=filepath.Clean(canonical)
 if !filepath.IsAbs(canonical)||!strings.EqualFold(filepath.Base(canonical),"adb.exe"){return "","",errADBForeignOwner}
 f,e:=os.Open(canonical);if e!=nil{return "","",errADBForeignOwner};defer f.Close()
 info,e:=f.Stat();if e!=nil||!info.Mode().IsRegular()||info.Size()<1||info.Size()>64*1024*1024{return "","",errADBForeignOwner}
 hash:=sha256.New();read,e:=io.Copy(hash,io.LimitReader(f,64*1024*1024+1))
 if e!=nil||read!=info.Size(){return "","",errADBForeignOwner}
 pin:=hex.EncodeToString(hash.Sum(nil))
 if !adbHashApproved(pin){return "","",errADBNotApproved}
 return canonical,pin,nil
}
