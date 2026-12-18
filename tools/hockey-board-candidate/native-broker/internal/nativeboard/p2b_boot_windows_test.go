//go:build windows

package nativeboard

// P2 follow-up: PC reboot ordering. The board starts BEFORE the separately
// installed ADB server is running (deferred approved owner). When ADB comes
// up later (new PID) the broker re-verifies inventory digest, path, port
// owner and device identity and recovers WITHOUT re-pairing: board.dat and
// the v2 profile are not rewritten, no pairing op is used, and no P5 request
// is made before USB is verified. Test-only, CI runner only.
import(
 "bytes"
 "fmt"
 "os"
 "path/filepath"
 "testing"
 "time"
)

func p2bSnapshot(t *testing.T,dir string,names ...string)map[string][]byte{
 t.Helper();m:=map[string][]byte{}
 for _,n:=range names{b,e:=os.ReadFile(filepath.Join(dir,n));if e!=nil{t.Fatal(n,e)};m[n]=b}
 return m
}
func p2bSame(a,b map[string][]byte)bool{
 if len(a)!=len(b){return false}
 for k,v:=range a{if !bytes.Equal(v,b[k]){return false}}
 return true
}
// identity until activated (Identity) or a terminal error.
func p2bIdentityUntil(b *Broker,d time.Duration)(ok bool,waits int,last error){
 until:=time.Now().Add(d)
 for time.Now().Before(until){
  v,e:=p1Call(b,"identity")
  if e!=nil{return false,waits,e}
  if _,id:=v.(Identity);id{return true,waits,nil}
  if w,_:=v.(map[string]bool);w["usbWaiting"]{waits++}
  time.Sleep(700*time.Millisecond)
 }
 return false,waits,fmt.Errorf("timeout")
}

func TestP2BBootBeforeADBUSBOnly(t *testing.T){
 p:=p1StartP5(t);a:=p1StartADB(t,p.port())
 dir:=p1USBProfile(t,p,a)
 // Previous school day: activated once (also performs the v1->v2 migration).
 b1:=p1ActivateUSBOnly(t,dir);b1.Close()
 files:=[]string{"board.dat","usb.dat"}
 before:=p2bSnapshot(t,dir,files...);e0:=p.epoch()
 // PC reboot: ADB server is not running yet when the board starts.
 a.kill()
 b,e:=OpenUSBOnlyBroker(dir)
 if e!=nil{p2Check(t,"D1-BOOT-USB",false,fmt.Sprintf("open before ADB: %v",e));return}
 defer b.Close()
 h0:=p.hits.Load()
 v,e1:=p1Call(b,"identity");w,_:=v.(map[string]bool)
 _,e2:=p1Call(b,"current");_,e3:=p1Call(b,"open")
 early:=e1==nil&&w["usbWaiting"]&&e2!=nil&&e3!=nil&&p.hits.Load()==h0
 // ADB starts late with a new PID; the phone is briefly authorizing.
 a.set("state","authorizing");a.start()
 time.Sleep(1500*time.Millisecond)
 v,ea:=p1Call(b,"identity");wa,_:=v.(map[string]bool)
 _,eca:=p1Call(b,"current")
 authorizingWaits:=ea==nil&&wa["usbWaiting"]&&eca!=nil
 a.set("state","device")
 ok,waits,el:=p2bIdentityUntil(b,20*time.Second)
 m:=p1Mode(b);_,ce:=p1Call(b,"current")
 after:=p2bSnapshot(t,dir,files...)
 p2Check(t,"D1-BOOT-USB",early&&ok&&m=="usb"&&ce==nil&&p2bSame(before,after)&&p.epoch()>e0,
  fmt.Sprintf("start before ADB: waitingBeforeADB=%v recovered=%v waits=%d err=%v mode=%s currentErr=%v profileUnchanged=%v epoch %d->%d",early,ok,waits,el,m,ce,p2bSame(before,after),e0,p.epoch()))
 p2Check(t,"D1-BOOT-AUTHORIZING",authorizingWaits,fmt.Sprintf("phone authorizing right after ADB start keeps the wait: err=%v waiting=%v currentRefused=%v",ea,wa["usbWaiting"],eca!=nil))
}

func TestP2BBootBeforeADBDual(t *testing.T){
 p:=p1StartP5(t);a:=p1StartADB(t,p.port())
 dir:=p1DualProfile(t,p,a,p.currentBoot(),time.Now().Add(time.Hour))
 b1:=p1OpenDual(t,dir);b1.Close()
 files:=[]string{"board.dat","dual.dat"}
 before:=p2bSnapshot(t,dir,files...)
 a.kill()
 b,e:=OpenDualBroker(dir)
 if e!=nil{p2Check(t,"D1-BOOT-DUAL",false,fmt.Sprintf("dual open before ADB: %v",e));return}
 defer b.Close()
 h0:=p.hits.Load()
 v,e1:=p1Call(b,"identity");w,_:=v.(map[string]bool)
 _,e2:=p1Call(b,"current")
 early:=e1==nil&&w["usbWaiting"]&&e2!=nil&&p.hits.Load()==h0
 a.start()
 ok,waits,el:=p2bIdentityUntil(b,20*time.Second)
 m:=p1Mode(b)
 after:=p2bSnapshot(t,dir,files...)
 p2Check(t,"D1-BOOT-DUAL",early&&ok&&m=="usb"&&p2bSame(before,after),
  fmt.Sprintf("dual start before ADB: waitingBeforeADB=%v recovered=%v waits=%d err=%v mode=%s profileUnchanged=%v",early,ok,waits,el,m,p2bSame(before,after)))
}

// The startup wait is bounded like the running filter: a phone that stays
// unauthorized beyond the window is a hold, never an endless silent wait.
func TestP2BBootUnauthorizedPersistsHolds(t *testing.T){
 p:=p1StartP5(t);a:=p1StartADB(t,p.port())
 dir:=p1USBProfile(t,p,a)
 b1:=p1ActivateUSBOnly(t,dir);b1.Close()
 a.set("state","unauthorized")
 b,e:=OpenUSBOnlyBroker(dir)
 if e!=nil{p2Check(t,"D1-BOOT-PERSIST",false,fmt.Sprintf("open: %v",e));return}
 defer b.Close()
 ok,waits,el:=p2bIdentityUntil(b,25*time.Second)
 _,again:=p1Call(b,"identity")
 a.set("state","device")
 p2Check(t,"D1-BOOT-PERSIST",!ok&&waits>=1&&el!=nil&&el.Error()!="timeout"&&again!=nil,
  fmt.Sprintf("unauthorized at startup beyond window: activated=%v waits=%d terminal=%v stillHeld=%v",ok,waits,el,again!=nil))
}
