package nativeboard
import("context";"errors";"strings";"testing")
func TestApprovedObserverNoDeviceVersusTrustFailure(t *testing.T){
 o:=&approvedUSBObserver{serial:"TESTPHONE",serverPort:5037,check:func(context.Context,int)error{return nil}}
 // F2: commonly transient device states block and are re-observed within a
 // bounded window; fallback is hold except for our own phone going offline.
 for _,x:=range []struct{listing string;want,fallback usbHealthKind}{
 {"List of devices attached\n",usbUnavailable,0},
 {"TESTPHONE unauthorized transport_id:1\n",usbTransient,usbUnverified},
 {"TESTPHONE offline transport_id:1\n",usbTransient,usbUnavailable},
 {"FOREIGN device transport_id:1\n",usbTransient,usbUnverified},
 {"TESTPHONE device\nFOREIGN device\n",usbTransient,usbUnverified},
 {"TESTPHONE bogus\n",usbUnverified,0},
 {"bad\n",usbUnverified,0},
 }{
 o.run=func(_ context.Context,args ...string)(string,error){if strings.Join(args," ")!="devices -l"{t.Fatal("unexpected ADB operation")};return x.listing,nil}
 if v:=o.observe(context.Background());v.kind!=x.want||v.kind==usbTransient&&v.fallback!=x.fallback{t.Fatal(x,v.kind,v.fallback)}
 }
 o.check=func(context.Context,int)error{return errApprovedADBStopped}
 if v:=o.observe(context.Background());v.kind!=usbUnavailable{t.Fatal("known server exit not loss")}
 o.check=func(context.Context,int)error{return errors.New("owner mismatch")}
 if v:=o.observe(context.Background());v.kind!=usbUnverified{t.Fatal("owner mismatch fell back")}
}
