package nativeboard
import("context";"errors";"fmt";"net";"strings";"testing")
type fakeADB struct{serial,transport,local,remote string;allocated bool;calls []string;unauthorized bool;others string}
func(f *fakeADB)run(_ context.Context,args ...string)(string,error){
 cmd:=strings.Join(args," ");f.calls=append(f.calls,cmd)
 switch cmd{
 case "devices -l":state:="device";if f.unauthorized{state="unauthorized"};return "List of devices attached\n"+f.others+f.serial+" "+state+" transport_id:"+f.transport+"\n",nil
 case "-s "+f.serial+" forward --no-rebind tcp:0 "+adbBoardRemote:f.allocated=true;return strings.TrimPrefix(f.local,"tcp:"),nil
 case "forward --list":if f.allocated{return f.serial+" "+f.local+" "+f.remote+"\n",nil};return "",nil
 case "-s "+f.serial+" forward --remove "+f.local:f.allocated=false;return "",nil
 }
 return "",errors.New("unexpected command")
}
func TestADBBoardFixedLink(t *testing.T){
 ctx:=context.Background();ln,e:=net.Listen("tcp4","127.0.0.1:0");if e!=nil{t.Fatal(e)};defer ln.Close()
 port:=ln.Addr().(*net.TCPAddr).Port
 f:=&fakeADB{serial:"TESTPHONE",transport:"17",local:fmt.Sprintf("tcp:%d",port),remote:adbBoardRemote}
 check:=func(_ context.Context,p int)error{if p!=port{return errors.New("wrong listener")};return nil}
 if _,e=newADBBoardLink(ctx,"WRONG",f.run,check);e==nil||f.allocated{t.Fatal("wrong device accepted")}
 f.unauthorized=true;if _,e=newADBBoardLink(ctx,f.serial,f.run,check);e==nil||f.allocated{t.Fatal("unauthorized accepted")};f.unauthorized=false
 link,e:=newADBBoardLink(ctx,f.serial,f.run,check);if e!=nil{t.Fatal(e)}
 done:=make(chan error,1);go func(){c,e:=ln.Accept();if c!=nil{_ = c.Close()};done<-e}()
 c,e:=link.OpenBoardStream(ctx);if e!=nil{t.Fatal(e)};c.Close();if e=<-done;e!=nil{t.Fatal(e)}
 f.remote="tcp:28780";if _,e=link.OpenBoardStream(ctx);e==nil{t.Fatal("foreign mapping accepted")}
 if e=link.Close(ctx);e==nil||!f.allocated{t.Fatal("removed foreign mapping")}
 f.remote=adbBoardRemote;if e=link.Close(ctx);e!=nil||f.allocated{t.Fatal("owned cleanup failed",e)}
 if _,e=link.OpenBoardStream(ctx);e==nil{t.Fatal("closed link accepted")}
}
func TestADBBoardRejectListenerAndReconnect(t *testing.T){
 ctx:=context.Background();f:=&fakeADB{serial:"TESTPHONE",transport:"17",local:"tcp:49152",remote:adbBoardRemote}
 link,e:=newADBBoardLink(ctx,f.serial,f.run,func(context.Context,int)error{return errors.New("public listener")})
 if e==nil||link==nil{t.Fatal("listener safety not checked or owner lost")}
 f.transport="18";if e=link.Close(ctx);e==nil||!f.allocated{t.Fatal("removed changed transport")}
 f.transport="17";if e=link.Close(ctx);e!=nil||f.allocated{t.Fatal("cleanup failed")}
}
func TestTeacherPathPriority(t *testing.T){
 for _,x:=range []struct{usb,approved,cloud bool;locked,want string}{
 {true,true,true,"","usb"},{false,true,true,"","supabase"},{false,false,true,"",""},
 {false,true,true,"usb",""},{true,true,true,"supabase","supabase"},{true,true,false,"supabase",""},
 }{got,e:=chooseTeacherPath(x.usb,x.approved,x.cloud,x.locked);if got!=x.want||(e==nil)!=(x.want!=""){t.Fatal("path selection mismatch",x,got,e)}}
}

// PO 2026-12-20: a second debugging phone on the same ADB server does not
// break the link, and every device request names the approved serial.
func TestADBBoardLinkSecondPhoneAndSerialTargeting(t *testing.T){
 ctx:=context.Background();ln,e:=net.Listen("tcp4","127.0.0.1:0");if e!=nil{t.Fatal(e)};defer ln.Close()
 port:=ln.Addr().(*net.TCPAddr).Port
 f:=&fakeADB{serial:"TESTPHONE",transport:"17",local:fmt.Sprintf("tcp:%d",port),remote:adbBoardRemote,
  others:"OTHERPHONE device usb:1-2 transport_id:18\nTHIRD unauthorized usb:1-3 transport_id:19\n"}
 check:=func(context.Context,int)error{return nil}
 link,e:=newADBBoardLink(ctx,f.serial,f.run,check);if e!=nil{p2Result(t,"ADB-SERIAL-TARGET","FAIL","second phone broke link");t.Fatal(e)}
 if e=link.Close(ctx);e!=nil||f.allocated{t.Fatal("cleanup",e)}
 if !grantAutoUSBSetting(ctx,func(c context.Context,a ...string)(string,error){
  f.calls=append(f.calls,strings.Join(a," "))
  if strings.Join(a," ")=="-s TESTPHONE grant-auto-usb-setting"{return "",nil}
  return f.run(c,a...)
 },"TESTPHONE"){t.Fatal("grant with a second phone")}
 for _,c:=range f.calls{
  if c=="devices -l"||c=="forward --list"||strings.HasPrefix(c,"-s TESTPHONE "){continue}
  p2Result(t,"ADB-SERIAL-TARGET","FAIL",c);t.Fatal("not serial-targeted:",c)
 }
 for _,bad:=range [][]string{{"-d","get-serialno"},{"-t","17","forward","--no-rebind","tcp:0",adbBoardRemote},{"-s","emulator-5554","hoja-app-present"},{"-s","10.0.0.2:5555","grant-auto-usb-setting"},{"-s","A B","hoja-app-present"},{"-s","TESTPHONE","shell","id"}}{
  if _,e:=fixedADBRequest(bad);e==nil{t.Fatal("accepted",bad)}
 }
 p2Result(t,"ADB-SERIAL-TARGET","PASS","second_phone_ignored_every_device_request_uses_-s_approved_serial_no_-d_or_-t")
}
