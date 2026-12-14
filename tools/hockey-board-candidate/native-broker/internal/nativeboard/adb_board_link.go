package nativeboard

import (
 "context"
 "errors"
 "net"
 "strconv"
 "strings"
 "sync"
)

// Rehearsal-only ADB command lifecycle. Only a trusted native executor may
// supply run/verifyListener. No UI, shell, device install, arbitrary forwarding,
// actual adb binary or execution is wired in this candidate.
// Executor must be an approved, pinned local ADB build/server, and verifyListener
// must establish that the assigned port belongs to that server on loopback only.
const adbBoardRemote="tcp:28866"
type adbRun func(context.Context,...string)(string,error)
type adbListenerCheck func(context.Context,int)error

type adbBoardLink struct {
 mu sync.Mutex
 run adbRun
 verifyListener adbListenerCheck
 serial,transport,local string
 port int
 closed bool
}
func adbSafeSerial(s string)bool {
 if len(s)<1||len(s)>128{return false}
 for _,c:=range s{if !(c>='a'&&c<='z'||c>='A'&&c<='Z'||c>='0'&&c<='9'||c=='-'||c=='_'){return false}}
 return !strings.HasPrefix(s,"emulator-")
}
func adbUSBIdentity(ctx context.Context,run adbRun)(string,string,error){
 fail:=errors.New("approved single USB device unavailable")
 raw,e:=run(ctx,"-d","get-serialno");serial:=strings.TrimSpace(raw)
 if e!=nil||!adbSafeSerial(serial){return "","",fail}
 raw,e=run(ctx,"devices","-l");if e!=nil||len(raw)>65536{return "","",fail}
 var transport string;matches:=0
 for _,line:=range strings.Split(raw,"\n"){
  fields:=strings.Fields(line);if len(fields)<2||fields[0]!=serial{continue}
  matches++;if fields[1]!="device"{return "","",fail}
  for _,field:=range fields[2:]{
   if !strings.HasPrefix(field,"transport_id:"){continue}
   if transport!=""{return "","",fail}
   v:=strings.TrimPrefix(field,"transport_id:");n,e:=strconv.ParseUint(v,10,64)
   if e!=nil||n==0||strconv.FormatUint(n,10)!=v{return "","",fail};transport=v
  }
 }
 if matches!=1||transport==""{return "","",fail};return serial,transport,nil
}
func newADBBoardLink(ctx context.Context,approvedSerial string,run adbRun,check adbListenerCheck)(*adbBoardLink,error){
 fail:=errors.New("USB board connection unavailable")
 if !adbSafeSerial(approvedSerial)||run==nil||check==nil{return nil,fail}
 serial,transport,e:=adbUSBIdentity(ctx,run);if e!=nil||serial!=approvedSerial{return nil,fail}
 raw,e:=run(ctx,"-t",transport,"forward","--no-rebind","tcp:0",adbBoardRemote)
 if e!=nil{return nil,fail}
 raw=strings.TrimSpace(raw);port,e:=strconv.Atoi(raw)
 if e!=nil||port<1024||port>65535||strconv.Itoa(port)!=raw{return nil,errors.New("ADB allocation outcome unknown; inspect owned forward")}
 l:=&adbBoardLink{run:run,verifyListener:check,serial:serial,transport:transport,local:"tcp:"+raw,port:port}
 if e=l.validate(ctx);e!=nil{
  // Return the owner handle even on failure so caller can clean up only
  // this verified mapping; never remove-all or assume allocation failed.
  return l,e
 }
 return l,nil
}
func(l *adbBoardLink)ownsMapping(ctx context.Context)error{
 fail:=errors.New("USB forward identity changed")
 serial,transport,e:=adbUSBIdentity(ctx,l.run);if e!=nil||serial!=l.serial||transport!=l.transport{return fail}
 raw,e:=l.run(ctx,"forward","--list");if e!=nil||len(raw)>65536{return fail}
 count:=0
 for _,line:=range strings.Split(raw,"\n"){f:=strings.Fields(line);if len(f)!=3||f[1]!=l.local{continue};if f[0]!=l.serial||f[2]!=adbBoardRemote{return fail};count++}
 if count!=1{return fail};return nil
}
func(l *adbBoardLink)validate(ctx context.Context)error{
 if e:=l.ownsMapping(ctx);e!=nil{return e}
 return l.verifyListener(ctx,l.port)
}
func(l *adbBoardLink)OpenBoardStream(ctx context.Context)(net.Conn,error){
 l.mu.Lock();defer l.mu.Unlock()
 if l.closed{return nil,errors.New("USB link closed")}
 if e:=l.validate(ctx);e!=nil{return nil,errors.New("USB link unavailable")}
 c,e:=(&net.Dialer{}).DialContext(ctx,"tcp4",net.JoinHostPort("127.0.0.1",strconv.Itoa(l.port)));if e!=nil{return nil,errP5Reachability};return c,nil
}
func(l *adbBoardLink)Close(ctx context.Context)error{
 l.mu.Lock();defer l.mu.Unlock()
 l.closed=true
 if e:=l.ownsMapping(ctx);e!=nil{return e}
 _,e:=l.run(ctx,"-t",l.transport,"forward","--remove",l.local)
 if e!=nil{return errors.New("USB forward cleanup unconfirmed")}
 return nil
}

// Selection occurs before a match. USB is preferred only after successful
// authenticated P5 readiness, and cloud requires explicit allowed fallback.
// The selected path is immutable while a room or unresolved command exists.
func chooseTeacherPath(usbReady,cloudApproved,cloudReady bool,locked string)(string,error){
 if locked!=""{
  switch locked{case "usb":if usbReady{return locked,nil};case "supabase":if cloudApproved&&cloudReady{return locked,nil}}
  return "",errors.New("existing connection unavailable; recover same path")
 }
 if usbReady{return "usb",nil}
 if cloudApproved&&cloudReady{return "supabase",nil}
 return "",errors.New("no approved connection ready")
}
