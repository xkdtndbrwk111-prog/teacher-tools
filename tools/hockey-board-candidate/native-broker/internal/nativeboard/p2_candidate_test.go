package nativeboard

// P2 candidate (F0/F2/F4/F6) portable unit tests. Results are also emitted as
// HOJA_RESULT lines for the candidate workflow annotations.

import(
 "bytes"
 "encoding/base64"
 "context"
 "encoding/json"
 "errors"
 "fmt"
 "net/http"
 "os"
 "path/filepath"
 "strings"
 "testing"
 "time"
)

func p2Result(t *testing.T,id,outcome,detail string){t.Helper();t.Logf("HOJA_RESULT %s %s %s",id,outcome,detail);fmt.Printf("HOJA_RESULT %s %s %s\n",id,outcome,detail)}

type memFiles struct{m map[string][]byte;writes []string;failSave map[string]bool;unreadable map[string]bool}
func newMemFiles()*memFiles{return &memFiles{m:map[string][]byte{},failSave:map[string]bool{},unreadable:map[string]bool{}}}
func(f *memFiles)files()protectedFiles{
 return protectedFiles{
  load:func(p string)([]byte,error){if f.unreadable[p]{return nil,errors.New("dpapi failure")};v,ok:=f.m[p];if !ok{return nil,os.ErrNotExist};return bytes.Clone(v),nil},
  save:func(p string,raw []byte)error{f.writes=append(f.writes,p);if f.failSave[p]{return errors.New("disk full")};f.m[p]=bytes.Clone(raw);delete(f.unreadable,p);return nil},
 }
}
func withApprovedADB(t *testing.T,pin string){
 t.Helper()
 approvedADBInventoryMu.Lock();approvedADBInventory[pin]="synthetic test digest";approvedADBInventoryMu.Unlock()
 t.Cleanup(func(){approvedADBInventoryMu.Lock();delete(approvedADBInventory,pin);approvedADBInventoryMu.Unlock()})
}
func p2Cred()Credential{return Credential{"192.168.1.2:28864",strings.Repeat("a",64),strings.Repeat("b",48),strings.Repeat("c",64),"class-a","Synthetic"}}
func p2USBv1(c Credential,pin string)[]byte{
 b,_:=json.Marshal(usbOnlyProfileV1{1,4242,5037,filepath.Join(os.TempDir(),"adb.exe"),pin,"R3CYA04D3LK",c.BoardID,c.ClassID});return b
}

func TestP2F0USBOnlyMigration(t *testing.T){
 c:=p2Cred();pin:=strings.Repeat("e",64);path:="profile/usb.dat"
 // Unapproved digest: HOLD, nothing written, original intact.
 f:=newMemFiles();orig:=p2USBv1(c,pin);f.m[path]=bytes.Clone(orig)
 if _,e:=usbOnlyMigration(path,c,f.files()).run();!errors.Is(e,errProfileHold)||len(f.writes)!=0||!bytes.Equal(f.m[path],orig){t.Fatal("unapproved digest migrated",e,f.writes)}
 withApprovedADB(t,pin)
 out,e:=usbOnlyMigration(path,c,f.files()).run();if e!=nil{t.Fatal(e)}
 var p usbOnlyProfile
 if !strictObject(out,usbOnlyProfileKeys,&p)||p.Version!=2||!p.valid(c)||bytes.Contains(out,[]byte("adbPid")){t.Fatal("v2 shape",string(out))}
 if !bytes.Equal(f.m[path+".v1.bak"],orig)||!bytes.Equal(f.m[path],out){t.Fatal("backup or live wrong")}
 for _,w:=range f.writes{if w!=path&&w!=path+".v1.bak"{t.Fatal("touched other file",w)}}
 // Idempotent: a second run reads v2 and writes nothing.
 n:=len(f.writes);if again,e:=usbOnlyMigration(path,c,f.files()).run();e!=nil||!bytes.Equal(again,out)||len(f.writes)!=n{t.Fatal("not idempotent",e)}
 p2Result(t,"F0-MIGRATE-USB","PASS","v1->v2 backup verified, idempotent, only usb.dat(.v1.bak) written")

 // Crash after backup, before live replace: resumes.
 f=newMemFiles();f.m[path]=bytes.Clone(orig);f.m[path+".v1.bak"]=bytes.Clone(orig)
 if out,e=usbOnlyMigration(path,c,f.files()).run();e!=nil||!bytes.Equal(f.m[path],out){t.Fatal("resume after backup",e)}
 // v2 write fails: HOLD, live v1 untouched, backup kept.
 f=newMemFiles();f.m[path]=bytes.Clone(orig);f.failSave[path]=true
 if _,e=usbOnlyMigration(path,c,f.files()).run();!errors.Is(e,errProfileHold)||!bytes.Equal(f.m[path],orig)||!bytes.Equal(f.m[path+".v1.bak"],orig){t.Fatal("failed write",e)}
 // ... and the next start with storage healthy completes.
 f.failSave[path]=false
 if _,e=usbOnlyMigration(path,c,f.files()).run();e!=nil{t.Fatal("retry after failed write",e)}
 // Live unreadable (torn/foreign DPAPI) with intact backup: rebuilt.
 f=newMemFiles();f.m[path+".v1.bak"]=bytes.Clone(orig);f.m[path]=[]byte("garbage");f.unreadable[path]=true
 if _,e=usbOnlyMigration(path,c,f.files()).run();e!=nil{t.Fatal("rebuild from backup",e)}
 // Live unreadable, no backup: HOLD.
 f=newMemFiles();f.m[path]=[]byte("x");f.unreadable[path]=true
 if _,e=usbOnlyMigration(path,c,f.files()).run();!errors.Is(e,errProfileHold){t.Fatal("unreadable without backup",e)}
 // Backup differs from live v1: ambiguous -> HOLD, nothing written.
 f=newMemFiles();f.m[path]=bytes.Clone(orig);f.m[path+".v1.bak"]=p2USBv1(c,strings.Repeat("f",64))
 if _,e=usbOnlyMigration(path,c,f.files()).run();!errors.Is(e,errProfileHold)||len(f.writes)!=0{t.Fatal("differing backup",e)}
 // Other board / unknown version / malformed: HOLD.
 other:=c;other.BoardID=strings.Repeat("9",48)
 f=newMemFiles();f.m[path]=bytes.Clone(orig)
 if _,e=usbOnlyMigration(path,other,f.files()).run();!errors.Is(e,errProfileHold)||len(f.writes)!=0{t.Fatal("foreign board",e)}
 f=newMemFiles();f.m[path]=[]byte(`{"version":3}`)
 if _,e=usbOnlyMigration(path,c,f.files()).run();!errors.Is(e,errProfileHold){t.Fatal("unknown version",e)}
 // Not provisioned: ordinary refusal, not HOLD, nothing created.
 f=newMemFiles()
 if _,e=usbOnlyMigration(path,c,f.files()).run();e==nil||errors.Is(e,errProfileHold)||len(f.writes)!=0{t.Fatal("missing profile",e)}
 p2Result(t,"F0-RECOVERY","PASS","crash-after-backup, failed write, unreadable live, differing backup, foreign board, unknown version")
}

func TestP2F0DualMigrationKeepsExpiredRelay(t *testing.T){
 c:=p2Cred();pin:=strings.Repeat("e",64);withApprovedADB(t,pin);path:="profile/dual.dat"
 rt:=fakeRealtimeConfig()
 claims,_:=json.Marshal(map[string]any{"role":"authenticated","sub":"synthetic","exp":time.Now().Add(-time.Hour).Unix()})
 expired:="e30."+base64.RawURLEncoding.EncodeToString(claims)+".sig"
 v1:=dualProfileV1{1,4242,5037,filepath.Join(os.TempDir(),"adb.exe"),pin,"R3CYA04D3LK",rt.Endpoint,rt.Publishable,expired,rt.Session,c.BoardID,strings.Repeat("d",48),strings.Repeat("1",64)}
 raw,_:=json.Marshal(v1)
 f:=newMemFiles();f.m[path]=bytes.Clone(raw)
 out,e:=dualMigration(path,c,f.files()).run();if e!=nil{t.Fatal(e)}
 d,e:=parseDualProfile(out,c);if e!=nil||d.Version!=2||bytes.Contains(out,[]byte(`"boot"`))||bytes.Contains(out,[]byte("adbPid")){t.Fatal("dual v2",e,string(out))}
 if d.relayUsable(time.Now()){t.Fatal("expired relay reported usable")}
 if _,e=d.makeCloud(c,strings.Repeat("d",48));!errors.Is(e,errRelayExpired){t.Fatal("expired relay dialled",e)}
 if !bytes.Equal(f.m[path+".v1.bak"],raw){t.Fatal("backup")}
 p2Result(t,"F0-MIGRATE-DUAL","PASS","boot/adbPid dropped, expired relay kept but unusable (F4)")
}

func TestP2F2HealthFilter(t *testing.T){
 now:=time.Unix(1000,0);f:=newHealthFilter(defaultTransportTuning);f.now=func()time.Time{return now}
 lost:=usbHealth{kind:usbUnavailable};ok:=usbHealth{kind:usbAvailable}
 if f.classify(lost)!=decSuspend||f.classify(lost)!=decLost{t.Fatal("loss confirmation")}
 if f.classify(ok)!=decAvailable||f.classify(lost)!=decSuspend||f.classify(ok)!=decAvailable{t.Fatal("flap must not confirm")}
 tr:=transientHealth(usbUnverified)
 for i:=1;i<5;i++{now=now.Add(time.Second);if f.classify(tr)!=decSuspend{t.Fatal("transient early",i)}}
 now=now.Add(time.Second);if f.classify(tr)!=decHold{t.Fatal("5th transient observation must hold")}
 f.reset();now=time.Unix(2000,0)
 if f.classify(transientHealth(usbUnavailable))!=decSuspend{t.Fatal("first")}
 now=now.Add(10*time.Second);if f.classify(transientHealth(usbUnavailable))!=decLost{t.Fatal("10 s window must apply lost fallback")}
 if f.classify(usbHealth{kind:usbUnverified})!=decHold{t.Fatal("security failure must hold at once")}
 for _,bad:=range []string{`{}`,`{"version":1,"lossConfirm":0,"transientWindowMs":10000,"transientMaxObservations":5}`,`{"version":1,"lossConfirm":2,"transientWindowMs":100,"transientMaxObservations":5}`,`{"version":1,"lossConfirm":2,"transientWindowMs":10000,"transientMaxObservations":5,"x":1}`}{
  if _,e:=parseTransportTuning([]byte(bad));e==nil{t.Fatal("bad tuning accepted",bad)}
 }
 if v,e:=parseTransportTuning([]byte(`{"version":1,"lossConfirm":3,"transientWindowMs":15000,"transientMaxObservations":7}`));e!=nil||v.LossConfirm!=3{t.Fatal(e)}
 if v,e:=loadTransportTuning(filepath.Join(t.TempDir(),"none.json"));e!=nil||v!=defaultTransportTuning{t.Fatal("default tuning",e)}
 bad:=filepath.Join(t.TempDir(),"t.json");_ = os.WriteFile(bad,[]byte("{"),0600)
 if _,e:=loadTransportTuning(bad);e==nil{t.Fatal("invalid tuning file must fail closed")}
 p2Result(t,"F2-FILTER","PASS","2-observation loss, 5-obs/10 s transient window, security hold immediate, tuning fail-closed")
}

// F4: expired backup credential => waiting-usb with commands blocked, a single
// cloud attempt per loss episode, USB untouched and restored on exact return.
func TestP2F4CloudExpiryKeepsUSB(t *testing.T){
 ctx:=context.Background();c:=p2Cred();boot:=strings.Repeat("d",48)
 usb:=&Client{credential:c,transport:&http.Transport{}}
 fence:=transportFence{1,"usb",boot,strings.Repeat("1",48)}
 m,e:=newManager(&fencedUSBTransport{client:usb,fence:fence},&memoryJournal{});if e!=nil{t.Fatal(e)}
 health:=usbHealth{kind:usbUnavailable};calls:=0
 a,e:=newAutomaticCoordinator(m,func(context.Context)usbHealth{return health},func(context.Context)(*minimalClient,error){calls++;return nil,errRelayExpired});if e!=nil{t.Fatal(e)}
 if v,_:=a.step(ctx);v.Mode!="checking"||calls!=0{t.Fatal(v)}
 v,e:=a.step(ctx);if v.Mode!="waiting-usb"||!errors.Is(e,errRelayExpired)||calls!=1{t.Fatal("expiry not surfaced",v,e)}
 for i:=0;i<5;i++{if v,_=a.step(ctx);v.Mode!="waiting-usb"{t.Fatal(v)}}
 if calls!=1{t.Fatal("cloud auth retried silently",calls)}
 if _,e=m.Refresh(ctx);e==nil{t.Fatal("commands allowed while USB lost")}
 health=usbHealth{kind:usbAvailable,client:usb,state:transportState{Boot:boot,Fence:fence}}
 if v,e=a.step(ctx);e!=nil||v.Mode!="usb"{t.Fatal("USB not restored",v,e)}
 m.mu.Lock();u,ok:=m.net.(*fencedUSBTransport);m.mu.Unlock()
 if !ok||u.fence!=fence{t.Fatal("USB fence changed")}
 // Next loss episode may try cloud once more (no infinite retry).
 health=usbHealth{kind:usbUnavailable};a.step(ctx);a.step(ctx)
 if calls!=2{t.Fatal("per-episode attempt",calls)}
 p2Result(t,"D4-F4","PASS","expired relay: waiting-usb, 1 attempt per episode, USB fence intact and restored")
}

// F6 + D1b: stale owned forward removed only when it is this profile's
// recorded leftover; a request error racing an ADB exit is loss.
func TestP2F6ForwardCleanupAndD1bRace(t *testing.T){
 ctx:=context.Background();var log []string;forwards:="R3CYA04D3LK tcp:40001 tcp:28866\n"
 recorded:="tcp:40001"
 run:=func(_ context.Context,args ...string)(string,error){
  q:=strings.Join(args," ");log=append(log,q)
  switch{
  case q=="devices -l":return "List of devices attached\nR3CYA04D3LK device usb:1 transport_id:7\n",nil
  case q=="forward --list":return forwards,nil
  case q=="-s R3CYA04D3LK forward --remove tcp:40001":forwards="";return "",nil
  case strings.HasPrefix(q,"-s R3CYA04D3LK forward --no-rebind tcp:0"):return "",errors.New("synthetic stop here")
  }
  return "",errors.New("unexpected "+q)
 }
 o:=&approvedUSBObserver{credential:p2Cred(),serial:"R3CYA04D3LK",serverPort:5037,run:run,check:func(context.Context,int)error{return nil},staleLocal:recorded,recordForward:func(l string)error{recorded=l;return nil}}
 o.observe(ctx)
 if !strings.Contains(strings.Join(log,"|"),"-s R3CYA04D3LK forward --remove tcp:40001")||recorded!=""||o.staleLocal!=""{t.Fatal("owned leftover not removed",log)}
 // Unrecorded mapping for our serial (made by hand or another tool): never
 // removed, and ignored (field 2026-12-20 B1): the board goes on to its own
 // tcp:0 forward (here the synthetic stop) instead of holding on it.
 forwards="R3CYA04D3LK tcp:40002 tcp:28866\n";log=nil
 o.observe(ctx)
 joined:=strings.Join(log,"|")
 if strings.Contains(joined,"--remove")||!strings.Contains(joined,"-s R3CYA04D3LK forward --no-rebind tcp:0"){t.Fatal("foreign leftover touched or blocked",log)}
 p2Result(t,"D8-F6","PASS","recorded leftover removed on verified transport; unrecorded mapping left alone and ignored")
 // D1b: the request fails and the owner re-check now reports a clean exit.
 stopped:=false
 o2:=&approvedUSBObserver{serial:"R3CYA04D3LK",serverPort:5037,
  run:func(context.Context,...string)(string,error){stopped=true;return "",errors.New("connection reset")},
  check:func(context.Context,int)error{if stopped{return errApprovedADBStopped};return nil}}
 if v:=o2.observe(ctx);v.kind!=usbUnavailable{t.Fatal("D1b race classified as",v.kind)}
 p2Result(t,"D1b-RACE","PASS","request error then approved exit = ordinary loss, not hold")
 // F1: approved exit + verified replacement adopts; unverified replacement holds.
 state:="stopped"
 o3:=&approvedUSBObserver{serial:"R3CYA04D3LK",serverPort:5037,
  run:func(context.Context,...string)(string,error){return "List of devices attached\n",nil},
  check:func(context.Context,int)error{if state=="stopped"{return errApprovedADBStopped};return nil},
  reacquire:func(context.Context)error{switch state{case "stopped":return errApprovedADBStopped;case "foreign":return errADBForeignOwner};return nil}}
 if v:=o3.observe(ctx);v.kind!=usbUnavailable{t.Fatal("no server yet must be loss",v.kind)}
 state="foreign";checks:=o3.check;o3.check=func(c context.Context,p int)error{return errApprovedADBStopped}
 if v:=o3.observe(ctx);v.kind!=usbUnverified{t.Fatal("unverified replacement accepted",v.kind)}
 state="ok";o3.check=func(c context.Context,p int)error{if state=="ok"{state="adopted";return errApprovedADBStopped};return checks(c,p)}
 if v:=o3.observe(ctx);v.kind!=usbUnavailable{t.Fatal("verified replacement not adopted (device absent => loss)",v.kind)}
 p2Result(t,"D1-F1-OBSERVER","PASS","exit=loss, unverified replacement=hold, verified replacement adopted")
}

type reviewStub struct{blockedTransport;room string;opens int;rev uint64}
func(r *reviewStub)Current(context.Context)(Current,error){
 r.rev++
 return Current{Kind:"board-current-v1",P5Boot:strings.Repeat("d",48),Revision:r.rev,ExpectedRevision:r.rev,ControlReady:true,Room:json.RawMessage(r.room)},nil
}
func(r *reviewStub)Open(context.Context,Open)(Receipt,error){r.opens++;return Receipt{},errors.New("stub")}
func TestP3F8BrokerRefusesOpenBeforeReview(t *testing.T){
 ctx:=context.Background();j:=&memoryJournal{}
 st:=&reviewStub{room:`{"phase":"results","reviewAvailable":true,"resultReviewed":false}`}
 m,e:=newManager(st,j);if e!=nil{t.Fatal(e)}
 if _,e=m.OpenGameRoom(ctx,"puzzle-bubble",2,30000);!errors.Is(e,errResultReviewRequired)||st.opens!=0||j.i!=nil{t.Fatal("open before review",e,st.opens,j.i)}
 st.room=`{"phase":"results","reviewAvailable":true,"resultReviewed":true}`
 _,_ = m.OpenGameRoom(ctx,"puzzle-bubble",2,30000)
 if st.opens!=1{t.Fatal("reviewed result must allow the open attempt",st.opens)}
 p2Result(t,"F8-BROKER","PASS","unreviewed result: open refused before journaling; after review the open proceeds to P5")
}
