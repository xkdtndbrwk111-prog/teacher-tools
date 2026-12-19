package nativeboard

import (
 "context"
 "errors"
 "fmt"
 "io"
 "net"
 "strconv"
 "strings"
 "time"
)

// An existing, explicitly approved local ADB server is required. This client
// cannot launch/kill/upgrade a server or accept raw services from callers. No
// automatic installation or binary distribution. The only device shell
// request is the single hard-coded permission grant below (PO approval
// 2026-12-18, first registration only): no argument comes from input.
type adbSocketRunner struct{port int; check adbListenerCheck}
func newADBSocketRunner(port int,check adbListenerCheck)(*adbSocketRunner,error){
 if port<1024||port>65535||check==nil{return nil,errors.New("invalid local ADB endpoint")}
 return &adbSocketRunner{port,check},nil
}
func adbPositiveID(s string)bool{n,e:=strconv.ParseUint(s,10,64);return e==nil&&n>0&&strconv.FormatUint(n,10)==s}
func adbLocalPort(s string)bool{
 if !strings.HasPrefix(s,"tcp:"){return false};v:=strings.TrimPrefix(s,"tcp:");n,e:=strconv.Atoi(v);return e==nil&&n>=1024&&n<=65535&&strconv.Itoa(n)==v
}
type adbRequest struct{transport,service string;forward,remove,shell bool}
// HOJA test package that receives the one-time USB-debugging auto ON/OFF
// permission during first registration. Build constant, never an input.
const hojaTestPackage="kr.hoja.classroom.usbrelayreviewlab"
const adbAppPresentService="shell:pm path "+hojaTestPackage
const adbAutoSetupService="shell:pm grant "+hojaTestPackage+" android.permission.WRITE_SECURE_SETTINGS"
func fixedADBRequest(args []string)(adbRequest,error){
 switch strings.Join(args," "){
 case "-d get-serialno":if len(args)==2&&args[0]=="-d"&&args[1]=="get-serialno"{return adbRequest{service:"host-usb:get-serialno"},nil}
 case "devices -l":if len(args)==2&&args[0]=="devices"&&args[1]=="-l"{return adbRequest{service:"host:devices-l"},nil}
 case "forward --list":if len(args)==2&&args[0]=="forward"&&args[1]=="--list"{return adbRequest{service:"host:list-forward"},nil}
 }
 if len(args)>=4&&args[0]=="-t"&&adbPositiveID(args[1])&&args[2]=="forward"{
  prefix:="host-transport-id:"+args[1]+":"
  if len(args)==6&&args[3]=="--no-rebind"&&args[4]=="tcp:0"&&args[5]==adbBoardRemote{return adbRequest{transport:"host:transport-id:"+args[1],service:prefix+"forward:norebind:tcp:0;"+adbBoardRemote,forward:true},nil}
  if len(args)==5&&args[3]=="--remove"&&adbLocalPort(args[4]){return adbRequest{transport:"host:transport-id:"+args[1],service:prefix+"killforward:"+args[4],forward:true,remove:true},nil}
 }
 // Fixed one-time grant on the verified USB transport (the shell service is
 // sent after switching to that transport, like the device forward above).
 if len(args)==3&&args[0]=="-t"&&adbPositiveID(args[1])&&args[2]=="grant-auto-usb-setting"{return adbRequest{transport:"host:transport-id:"+args[1],service:adbAutoSetupService,shell:true},nil}
 // Read-only HOJA app presence (USB auto-pairing notice, 2026-12-20): the
 // fixed package path query on the verified USB transport. No install, no
 // argument from any caller.
 if len(args)==3&&args[0]=="-t"&&adbPositiveID(args[1])&&args[2]=="hoja-app-present"{return adbRequest{transport:"host:transport-id:"+args[1],service:adbAppPresentService,shell:true},nil}
 return adbRequest{},errors.New("ADB request denied")
}
func adbSend(w io.Writer,s string)error{
 if len(s)==0||len(s)>1024{return errors.New("invalid ADB request")}
 payload:=fmt.Sprintf("%04x%s",len(s),s);n,e:=io.WriteString(w,payload);if e!=nil||n!=len(payload){return errors.New("ADB write failed")};return nil
}
func adbStatus(r io.Reader)error{
 var b [4]byte;if _,e:=io.ReadFull(r,b[:]);e!=nil||string(b[:])!="OKAY"{return errors.New("ADB service denied or unavailable")};return nil
}
func adbPayload(r io.Reader)(string,error){
 var b [4]byte;if _,e:=io.ReadFull(r,b[:]);e!=nil{return "",errors.New("ADB response incomplete")}
 for _,c:=range b{if !(c>='0'&&c<='9'||c>='a'&&c<='f'||c>='A'&&c<='F'){return "",errors.New("ADB length invalid")}}
 n,e:=strconv.ParseUint(string(b[:]),16,16);if e!=nil{return "",errors.New("ADB length invalid")}
 p:=make([]byte,int(n));if _,e=io.ReadFull(r,p);e!=nil{return "",errors.New("ADB response incomplete")}
 return string(p),nil
}
func(r *adbSocketRunner)run(ctx context.Context,args ...string)(string,error){
 q,e:=fixedADBRequest(args);if e!=nil{return "",e}
 limit:=2*time.Second;if q.shell{limit=10*time.Second}
 ctx,cancel:=context.WithTimeout(ctx,limit);defer cancel()
 if e=r.check(ctx,r.port);e!=nil{return "",errors.New("ADB server ownership unverified")}
 c,e:=(&net.Dialer{}).DialContext(ctx,"tcp4",net.JoinHostPort("127.0.0.1",strconv.Itoa(r.port)));if e!=nil{return "",errors.New("ADB server unavailable")}
 defer c.Close();stop:=context.AfterFunc(ctx,func(){_ = c.Close()});defer stop()
 deadline,_:=ctx.Deadline();if e=c.SetDeadline(deadline);e!=nil{return "",e}
 if e=r.check(ctx,r.port);e!=nil{return "",errors.New("ADB server changed")}
 if q.transport!=""{if e=adbSend(c,q.transport);e!=nil{return "",e};if e=adbStatus(c);e!=nil{return "",e}}
 if e=adbSend(c,q.service);e!=nil{return "",e};if e=adbStatus(c);e!=nil{return "",e}
 if q.forward{if e=adbStatus(c);e!=nil{return "",e}}
 var out string
 if q.shell{
  // Raw stream until the device closes it; bounded, never echoed to a log.
  raw,e:=io.ReadAll(io.LimitReader(c,4097));if e!=nil||len(raw)>4096{return "",errors.New("ADB shell response invalid")}
  out=string(raw)
 }else if q.remove{
  // AOSP removal has no payload (some builds may send a zero-length one).
  var v [1]byte;n,err:=c.Read(v[:]);if n!=0||err!=io.EOF{
   if n!=1||v[0]!='0'{return "",errors.New("ADB removal response uncertain")}
   var tail [3]byte;if _,e=io.ReadFull(c,tail[:]);e!=nil||string(tail[:])!="000"{return "",errors.New("ADB removal response uncertain")}
  }
 }else{out,e=adbPayload(c);if e!=nil{return "",e}}
 if e=r.check(ctx,r.port);e!=nil{return "",errors.New("ADB server changed; outcome unknown")}
 return out,nil
}
