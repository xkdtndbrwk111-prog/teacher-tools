package nativeboard

import("context";"errors";"fmt";"io";"net";"strconv";"strings";"testing";"time")
func TestFixedADBSocketRequests(t *testing.T){
 q,e:=fixedADBRequest([]string{"-s","TESTPHONE","grant-auto-usb-setting"})
 if e!=nil||!q.shell||q.transport!="host:transport:TESTPHONE"||q.service!="shell:pm grant kr.hoja.classroom.usbrelayreviewlab android.permission.WRITE_SECURE_SETTINGS"{t.Fatal("fixed grant request",q,e)}
 q,e=fixedADBRequest([]string{"-s","TESTPHONE","forward","--no-rebind","tcp:0",adbBoardRemote})
 if e!=nil||!q.forward||q.transport!=""||q.service!="host-serial:TESTPHONE:forward:norebind:tcp:0;tcp:28866"{t.Fatal("serial forward",q,e)}
 q,e=fixedADBRequest([]string{"-s","TESTPHONE","forward","--remove","tcp:5000"})
 if e!=nil||!q.remove||q.service!="host-serial:TESTPHONE:killforward:tcp:5000"{t.Fatal("serial remove",q,e)}
 for _,a:=range [][]string{{"shell","id"},{"kill-server"},{"connect","1.2.3.4"},{"-d","get-serialno"},{"-t","1","forward","--no-rebind","tcp:0",adbBoardRemote},{"-t","1","grant-auto-usb-setting"},{"-s","TESTPHONE","forward","--no-rebind","tcp:0","tcp:28780"},{"-s","TESTPHONE","forward","--remove","tcp:0"},{"forward","--remove-all"},{"devices -l"},{"-s","TESTPHONE","grant-auto-usb-setting","x"},{"-s","","grant-auto-usb-setting"},{"-s","emulator-5554","grant-auto-usb-setting"},{"-s","1.2.3.4:5555","hoja-app-present"},{"-s","A;B","hoja-app-present"},{"grant-auto-usb-setting"},{"-s","TESTPHONE","shell","pm","grant"}}{if _,e:=fixedADBRequest(a);e==nil{t.Fatal("unexpected request accepted",a)}}
}
func TestADBSocketActualLoopbackProtocol(t *testing.T){
 ln,e:=net.Listen("tcp4","127.0.0.1:0");if e!=nil{t.Fatal(e)};defer ln.Close()
 port:=ln.Addr().(*net.TCPAddr).Port
 done:=make(chan error,1)
 go func(){
  for _,item:=range []struct{requests []string;reply string}{
   {[]string{"host:devices-l"},fmt.Sprintf("OKAY%04x%s",len("OTHER device transport_id:16\nTESTPHONE device transport_id:17\n"),"OTHER device transport_id:16\nTESTPHONE device transport_id:17\n")},
   {[]string{"host-serial:TESTPHONE:forward:norebind:tcp:0;tcp:28866"},"OKAYOKAY000549152"},
   {[]string{"host:list-forward"},fmt.Sprintf("OKAY%04x%s",len("TESTPHONE tcp:49152 tcp:28866\n"),"TESTPHONE tcp:49152 tcp:28866\n")},
   {[]string{"host-serial:TESTPHONE:killforward:tcp:49152"},"OKAYOKAY"},
  }{
   c,e:=ln.Accept();if e!=nil{done<-e;return}
   _=c.SetDeadline(time.Now().Add(2*time.Second))
   for i,want:=range item.requests{
    var prefix [4]byte;if _,e=io.ReadFull(c,prefix[:]);e!=nil{c.Close();done<-e;return}
    n,e:=strconv.ParseUint(string(prefix[:]),16,16);if e!=nil||n>1024{c.Close();done<-errors.New("bad request length");return}
    p:=make([]byte,int(n));if _,e=io.ReadFull(c,p);e!=nil||string(p)!=want{c.Close();done<-errors.New("wrong request");return}
    if i+1<len(item.requests){_,e=io.WriteString(c,"OKAY");if e!=nil{c.Close();done<-e;return}}
   }
   _,e=io.WriteString(c,item.reply);c.Close();if e!=nil{done<-e;return}
  };done<-nil
 }()
 runner,e:=newADBSocketRunner(port,func(_ context.Context,p int)error{if p!=port{return errors.New("wrong port")};return nil});if e!=nil{t.Fatal(e)}
 ctx:=context.Background()
 serial,id,e:=adbUSBIdentity(ctx,runner.run,"TESTPHONE");if e!=nil||serial!="TESTPHONE"||id!="17"{t.Fatal("identity unavailable",e)}
 v,e:=runner.run(ctx,"-s","TESTPHONE","forward","--no-rebind","tcp:0",adbBoardRemote);if e!=nil||v!="49152"{t.Fatal(v,e)}
 v,e=runner.run(ctx,"forward","--list");if e!=nil||!strings.Contains(v,"tcp:49152 tcp:28866"){t.Fatal(v,e)}
 if _,e=runner.run(ctx,"-s","TESTPHONE","forward","--remove","tcp:49152");e!=nil{t.Fatal(e)}
 if e=<-done;e!=nil{t.Fatal(e)}
}
func TestADBSocketFailClosed(t *testing.T){
 r,e:=newADBSocketRunner(5037,func(context.Context,int)error{return errors.New("unowned")});if e!=nil{t.Fatal(e)}
 if _,e=r.run(context.Background(),"devices","-l");e==nil{t.Fatal("unowned server")}
 for _,s:=range []string{"FAIL","OK","NOPE"}{if e=adbStatus(strings.NewReader(s));e==nil{t.Fatal("status accepted")}}
 for _,s:=range []string{"zzzz","0004x"," 001a"}{if _,e=adbPayload(strings.NewReader(s));e==nil{t.Fatal("malformed accepted")}}
}

// The fixed grant: transport switch, then the hard-coded shell service; the
// raw response is read until the device closes the stream.
func TestADBSocketFixedGrantProtocol(t *testing.T){
 ln,e:=net.Listen("tcp4","127.0.0.1:0");if e!=nil{t.Fatal(e)};defer ln.Close()
 port:=ln.Addr().(*net.TCPAddr).Port
 done:=make(chan error,1)
 go func(){
  c,e:=ln.Accept();if e!=nil{done<-e;return};defer c.Close()
  _=c.SetDeadline(time.Now().Add(2*time.Second))
  for i,want:=range []string{"host:transport:TESTPHONE","shell:pm grant kr.hoja.classroom.usbrelayreviewlab android.permission.WRITE_SECURE_SETTINGS"}{
   var prefix [4]byte;if _,e=io.ReadFull(c,prefix[:]);e!=nil{done<-e;return}
   n,_:=strconv.ParseUint(string(prefix[:]),16,16);p:=make([]byte,int(n))
   if _,e=io.ReadFull(c,p);e!=nil||string(p)!=want{done<-errors.New("wrong request "+string(p));return}
   _,_=io.WriteString(c,"OKAY");_=i
  }
  done<-nil
 }()
 runner,_:=newADBSocketRunner(port,func(context.Context,int)error{return nil})
 out,e:=runner.run(context.Background(),"-s","TESTPHONE","grant-auto-usb-setting")
 if e!=nil||out!=""{t.Fatal(out,e)}
 if e=<-done;e!=nil{t.Fatal(e)}
}
