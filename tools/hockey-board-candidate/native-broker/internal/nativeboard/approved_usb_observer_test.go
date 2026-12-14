package nativeboard
import("context";"errors";"strings";"testing")
func TestApprovedObserverNoDeviceVersusTrustFailure(t *testing.T){
 o:=&approvedUSBObserver{serial:"TESTPHONE",serverPort:5037,check:func(context.Context,int)error{return nil}}
 for _,x:=range []struct{listing string;want usbHealthKind}{
 {"List of devices attached\n",usbUnavailable},
 {"TESTPHONE unauthorized transport_id:1\n",usbUnverified},
 {"FOREIGN device transport_id:1\n",usbUnverified},
 {"TESTPHONE device\nFOREIGN device\n",usbUnverified},
 {"bad\n",usbUnverified},
 }{
 o.run=func(_ context.Context,args ...string)(string,error){if strings.Join(args," ")!="devices -l"{t.Fatal("unexpected ADB operation")};return x.listing,nil}
 if v:=o.observe(context.Background());v.kind!=x.want{t.Fatal(x,v.kind)}
 }
 o.check=func(context.Context,int)error{return errApprovedADBStopped}
 if v:=o.observe(context.Background());v.kind!=usbUnavailable{t.Fatal("known server exit not loss")}
 o.check=func(context.Context,int)error{return errors.New("owner mismatch")}
 if v:=o.observe(context.Background());v.kind!=usbUnverified{t.Fatal("owner mismatch fell back")}
}
