package coordinator
import(
 "testing"
 "time"
 "path/filepath"
 "strings"
 "bytes"
 "encoding/json"
 "os/exec"
 "net/http"
 "net/http/httptest"
 "errors"
 auth "hoja.local/game-center-student-auth-candidate"
 api "hoja.local/game-center-student-auth-candidate/phoneapi"
 policy "hoja.local/game-center-student-auth-candidate/policy"
)
var scope=auth.Scope{School:"school1",Class:"class1"}
var p=auth.Principal{Scope:scope,StudentID:"s1"}
var rev=strings.Repeat("a",64)
type worker struct{dir string; now *int64; lostCharge,lostSettle,dropCharge bool; charges int; invalidate func()}
func(w *worker)call(m map[string]any,out any)error{
 m["dir"]=w.dir;m["now"]=*w.now;b,_:=json.Marshal(m)
 c:=exec.Command("node","../../game-center-ledger-candidate/worker-fixture.cjs");c.Stdin=bytes.NewReader(b)
 raw,e:=c.Output();if e!=nil{return e};return json.Unmarshal(raw,out)
}
func(w *worker)Read(p auth.Principal)(BoardRead,error){var x BoardRead;e:=w.call(map[string]any{"op":"read","principal":p},&x);return x,e}
func(w *worker)Charge(i Intent,allow bool)(BoardResult,error){
 if allow{w.charges++;if w.dropCharge{w.dropCharge=false;return BoardResult{},errors.New("not delivered")}}
 var x BoardResult;e:=w.call(map[string]any{"op":"charge","intent":i,"allow":allow},&x)
 if w.invalidate!=nil&&allow{w.invalidate();w.invalidate=nil}
 if w.lostCharge&&allow{w.lostCharge=false;return BoardResult{},errors.New("lost")};return x,e
}
func(w *worker)Settle(i Intent,o string)(BoardResult,error){var x BoardResult;e:=w.call(map[string]any{"op":"settle","intent":i,"outcome":o},&x);if w.lostSettle{w.lostSettle=false;return BoardResult{},errors.New("lost")};return x,e}
type fixture struct{now int64;w *worker;pol *policy.Store;fence policy.Fence;v policy.Snapshot;s *Service;path string;token string;auth *auth.Service;h *api.Server}
func setup(t *testing.T,fee int)*fixture{
 t.Helper();f:=&fixture{now:1000,path:filepath.Join(t.TempDir(),"attempts.json")}
 f.w=&worker{dir:t.TempDir(),now:&f.now};var x any;if e:=f.w.call(map[string]any{"op":"init"},&x);e!=nil{t.Fatal(e)}
 f.pol=policy.New(func()int64{return f.now});f.fence=policy.Fence{Scope:scope,BoardID:"board1",PhoneBoot:"boot1",Epoch:1}
 f.v=policy.Snapshot{Fence:f.fence,Sequence:1,IssuedAt:1000,ValidUntil:20000,RosterRevision:rev,Available:true,Quotes:[]api.Quote{{GameID:"bubble",Mode:"solo",Coins:fee}},WarningAt:60000,StopAt:90000}
 if e:=f.pol.Bind(f.fence,true);e!=nil{t.Fatal(e)};if e:=f.pol.Publish(f.v,true);e!=nil{t.Fatal(e)}
 var e error;f.s,e=Open(f.path,true,func()int64{return f.now},f.pol,f.w);if e!=nil{t.Fatal(e)}
 now:=func()time.Time{return time.UnixMilli(f.now)}
 f.auth,e=auth.Open(filepath.Join(t.TempDir(),"auth.json"),true,now);if e!=nil{t.Fatal(e)}
 teacher:=auth.Teacher{Scope:scope,Verified:true};if e=f.auth.SetRoster(teacher,rev,[]auth.Student{{ID:"s1",Name:"가상학생1",Number:1},{ID:"s2",Name:"가상학생2",Number:2}});e!=nil{t.Fatal(e)}
 qr,e:=f.auth.OpenRegistration(teacher,time.Minute);if e!=nil{t.Fatal(e)};token,r,c,e:=f.auth.Begin(qr);if e!=nil{t.Fatal(e)}
 if _,e=f.auth.Confirm(token,c[0].SelectionID,r,true);e!=nil{t.Fatal(e)};f.token=token;f.handler();return f
}
func(f *fixture)handler(){f.h=api.New(func(r *http.Request)(auth.Principal,api.Self,error){p,x,e:=f.auth.Authenticate(r.Header.Get("X-Fixture-Session"));return p,api.Self{Number:x.Number,DisplayName:x.Name},e},f.s,func()time.Time{return time.UnixMilli(f.now)})}
func(f *fixture)reopen(t *testing.T){t.Helper();var e error;f.s,e=Open(f.path,false,func()int64{return f.now},f.pol,f.w);if e!=nil{t.Fatal(e)};f.handler()}
func(f *fixture)call(t *testing.T,op,body string)api.Attempt{t.Helper();r:=httptest.NewRequest("POST","/candidate/v1/"+op,strings.NewReader(body));r.Header.Set("Content-Type","application/json");r.Header.Set("X-Fixture-Session",f.token);w:=httptest.NewRecorder();f.h.ServeHTTP(w,r);if w.Code!=200{t.Fatal(w.Code,w.Body.String())};var a api.Attempt;if e:=json.Unmarshal(w.Body.Bytes(),&a);e!=nil{t.Fatal(e)};return a}
const start=`{"version":1,"requestId":"req1","attemptId":"attempt1","gameId":"bubble","mode":"solo"}`
const lookup=`{"version":1,"attemptId":"attempt1"}`
func(f *fixture)balance(t *testing.T,want int){t.Helper();b,e:=f.w.Read(p);if e!=nil||b.Balance!=want{t.Fatal(b,e,want)}}
func TestHTTPRegistrationPolicyTTCoinsGrantAndSettlement(t *testing.T){
 f:=setup(t,3);a:=f.call(t,"requestStart",start);if a.State!="granted"||a.Grant.Payment!="committed"{t.Fatal(a)};f.balance(t,37)
 b:=f.call(t,"requestStart",start);if b.Grant==nil||b.Grant.GrantID!=a.Grant.GrantID||f.w.charges!=1{t.Fatal(b)}
 if e:=f.s.Started(p,"attempt1",a.Grant.GrantID);e!=nil{t.Fatal(e)}
 v,e:=f.s.EndHint(p,"attempt1",a.Grant.MatchID,"normal");if e!=nil||v.State!="pending"{t.Fatal(v,e)}
 v,e=f.s.Finalize(p,"attempt1",a.Grant.MatchID,"normal",true);if e!=nil||v.Receipt.Status!="settled"{t.Fatal(v,e)}
 f.reopen(t);v2:=f.call(t,"getSettlement",lookup);if v2.Receipt==nil||v2.Receipt.ReceiptID!=v.Receipt.ReceiptID{t.Fatal(v2)};f.balance(t,37)
}
func TestLostChargeReopenReadOnlyRecovery(t *testing.T){
 f:=setup(t,3);f.w.lostCharge=true;a:=f.call(t,"requestStart",start);if a.State!="pending"{t.Fatal(a)};f.balance(t,37)
 f.reopen(t);a=f.call(t,"getAttempt",lookup);if a.State!="granted"||f.w.charges!=1{t.Fatal(a,f.w.charges)};f.balance(t,37)
}
func TestUnknownUndeliveredNeverReplayed(t *testing.T){
 f:=setup(t,3);f.w.dropCharge=true;if a:=f.call(t,"requestStart",start);a.State!="pending"{t.Fatal(a)}
 f.reopen(t);if a:=f.call(t,"getAttempt",lookup);a.State!="pending"||f.w.charges!=1{t.Fatal(a)};f.balance(t,40)
 r:=f.s.data.Records[0];a,e:=f.s.Finalize(p,"attempt1",r.Intent.MatchID,"confirmed-not-started",true);if e!=nil||a.Receipt.Status!="not-charged"{t.Fatal(a,e)}
}
func TestLostRefundAndLateNormal(t *testing.T){
 f:=setup(t,3);a:=f.call(t,"requestStart",start);if a.Grant==nil{t.Fatal(a)}
 f.w.lostSettle=true;v,e:=f.s.Finalize(p,"attempt1",a.Grant.MatchID,"confirmed-not-started",true);if e!=nil||v.State!="pending"{t.Fatal(v,e)};f.balance(t,40)
 f.reopen(t);v,e=f.s.Finalize(p,"attempt1",a.Grant.MatchID,"confirmed-not-started",true);if e!=nil||v.Receipt.Status!="refunded"{t.Fatal(v,e)}
 v2,e:=f.s.Finalize(p,"attempt1",a.Grant.MatchID,"normal",true);if e!=nil||v2.Receipt.ReceiptID!=v.Receipt.ReceiptID{t.Fatal(v2,e)};f.balance(t,40)
}
func TestPolicyLossBetweenDebitAndGrant(t *testing.T){
 f:=setup(t,3);f.w.invalidate=func(){if e:=f.pol.Invalidate(f.fence,true);e!=nil{t.Fatal(e)}}
 if a:=f.call(t,"requestStart",start);a.State!="pending"{t.Fatal(a)};f.balance(t,37)
 if a:=f.call(t,"getAttempt",lookup);a.State!="pending"{t.Fatal(a)}
 r:=f.s.data.Records[0];a,e:=f.s.Finalize(p,"attempt1",r.Intent.MatchID,"confirmed-not-started",true);if e!=nil||a.Receipt.Status!="refunded"{t.Fatal(a,e)};f.balance(t,40)
}
func TestZeroFeeDurableAndOtherStudentCannotRead(t *testing.T){
 f:=setup(t,0);a:=f.call(t,"requestStart",start);if a.Grant==nil{t.Fatal(a)};f.balance(t,40);f.reopen(t)
 other:=p;other.StudentID="s2";v,e:=f.s.Lookup(other,"attempt1");if e!=nil||v.State!="pending"||v.Grant!=nil{t.Fatal(v,e)}
 v,e=f.s.Finalize(p,"attempt1",a.Grant.MatchID,"confirmed-not-started",false);if e==nil||v.State!="pending"{t.Fatal(v,e)}
}
func TestExpiredGrantAndNoSecondAttempt(t *testing.T){
 f:=setup(t,3);a:=f.call(t,"requestStart",start);if a.Grant==nil{t.Fatal(a)}
 f.now=a.Grant.StartBy;if v:=f.call(t,"getAttempt",lookup);v.State!="pending"{t.Fatal(v)}
 if e:=f.s.Started(p,"attempt1",a.Grant.GrantID);e==nil{t.Fatal("expired")}
 v:=f.call(t,"requestStart",strings.ReplaceAll(strings.ReplaceAll(start,"req1","req2"),"attempt1","attempt2"));if v.State!="denied"{t.Fatal(v)}
 f.balance(t,37)
}
