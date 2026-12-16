package policy
import(
 "testing"
 "strings"
 auth "hoja.local/game-center-student-auth-candidate"
 api "hoja.local/game-center-student-auth-candidate/phoneapi"
)
var scope=auth.Scope{School:"school1",Class:"class1"}
var person=auth.Principal{Scope:scope,StudentID:"s1"}
var roster=strings.Repeat("a",64)
var fence=Fence{scope,"board1","boot1",1}
type fixture struct{s *Store;n int64;v Snapshot}
func setup(t *testing.T)*fixture{
 t.Helper();f:=&fixture{n:1000};f.s=New(func()int64{return f.n})
 f.v=Snapshot{Fence:fence,Sequence:1,IssuedAt:1000,ValidUntil:11000,RosterRevision:roster,Available:true,Quotes:[]api.Quote{{GameID:"bubble",Mode:"solo",Coins:0},{GameID:"bubble",Mode:"friends",Coins:3}},WarningAt:60000,StopAt:90000}
 if e:=f.s.Bind(fence,true);e!=nil{t.Fatal(e)};if e:=f.s.Publish(f.v,true);e!=nil{t.Fatal(e)};return f
}
func(f *fixture)context()api.Context{b:=40;return f.s.Context(person,roster,&b)}
func TestPolicyContextAndZeroFee(t *testing.T){f:=setup(t);c:=f.context();if !c.Available||*c.CoinBalance!=40||c.Quotes[0].Coins!=0{t.Fatal(c)};p,e:=f.s.Authorize(person,roster,c.PolicyRevision,"bubble","solo");if e!=nil||p.Fee!=0{t.Fatal(p,e)}}
func TestExpiryAndMissingBalanceFailClosed(t *testing.T){f:=setup(t);if f.s.Context(person,roster,nil).Available{t.Fatal("balance")};f.n=11000;if f.context().Available{t.Fatal("expiry")}}
func TestScopeRosterAndUnknownGame(t *testing.T){f:=setup(t);b:=40;p:=person;p.Scope.Class="other";if f.s.Context(p,roster,&b).Available||f.s.Context(person,strings.Repeat("b",64),&b).Available{t.Fatal("scope")};if _,e:=f.s.Authorize(person,roster,f.context().PolicyRevision,"other","solo");e==nil{t.Fatal("game")}}
func TestHeartbeatStableRevisionAndPriceChange(t *testing.T){f:=setup(t);old:=f.context().PolicyRevision;f.n=2000;v:=f.v;v.Sequence++;v.IssuedAt=2000;v.ValidUntil=12000;if e:=f.s.Publish(v,true);e!=nil{t.Fatal(e)};if f.context().PolicyRevision!=old{t.Fatal("heartbeat changed")};v.Sequence++;v.Quotes=[]api.Quote{{GameID:"bubble",Mode:"solo",Coins:4}};if e:=f.s.Publish(v,true);e!=nil{t.Fatal(e)};if _,e:=f.s.Authorize(person,roster,old,"bubble","solo");e==nil{t.Fatal("stale quote")}}
func TestSequenceReplayAndConflict(t *testing.T){f:=setup(t);if e:=f.s.Publish(f.v,true);e!=nil{t.Fatal(e)};v:=f.v;v.Sequence=2;if e:=f.s.Publish(v,true);e!=nil{t.Fatal(e)};if e:=f.s.Publish(f.v,true);e==nil{t.Fatal("old")};v.ValidUntil++;if e:=f.s.Publish(v,true);e==nil{t.Fatal("collision")}}
func TestEpochAndInvalidation(t *testing.T){f:=setup(t);if e:=f.s.Invalidate(fence,true);e!=nil{t.Fatal(e)};if f.context().Available{t.Fatal("invalidated")};v:=f.v;v.Sequence++;if f.s.Publish(v,true)==nil{t.Fatal("same epoch replay")};newF:=fence;newF.Epoch++;if e:=f.s.Bind(newF,true);e!=nil{t.Fatal(e)};if f.context().Available||f.s.Publish(v,true)==nil{t.Fatal("old epoch")};v.Fence=newF;v.Sequence=1;if e:=f.s.Publish(v,true);e!=nil{t.Fatal(e)};if !f.context().Available{t.Fatal("new epoch")}}
func TestUnverifiedOrBadBoot(t *testing.T){f:=setup(t);v:=f.v;v.Sequence++;if f.s.Publish(v,false)==nil{t.Fatal("unverified")};newF:=fence;newF.PhoneBoot="boot2";if f.s.Bind(newF,true)==nil{t.Fatal("boot")}}
func TestLockedPolicyAndNoNewStarts(t *testing.T){f:=setup(t);v:=f.v;v.Sequence++;v.Available=false;v.Reason="ROUTINE_LOCKED";v.Quotes=nil;v.WarningAt=0;v.StopAt=0;if e:=f.s.Publish(v,true);e!=nil{t.Fatal(e)};if c:=f.context();c.Available||c.CoinBalance!=nil||*c.Reason!="ROUTINE_LOCKED"{t.Fatal(c)}}
func TestInvalidLeaseAndQuote(t *testing.T){f:=setup(t);for _,v:=range []Snapshot{func()Snapshot{v:=f.v;v.Sequence++;v.ValidUntil=32000;return v}(),func()Snapshot{v:=f.v;v.Sequence++;v.IssuedAt=1001;return v}(),func()Snapshot{v:=f.v;v.Sequence++;v.Quotes=append(v.Quotes,v.Quotes[0]);return v}()}{if f.s.Publish(v,true)==nil{t.Fatal("invalid")}}}
func TestClockRollbackFailsClosed(t *testing.T){f:=setup(t);f.n=900;if f.context().Available{t.Fatal("rollback")};f.n=2000;if f.context().Available{t.Fatal("clock fault")}}
func TestDeadlineOnlyTightens(t *testing.T){f:=setup(t);g:=api.Grant{StartBy:50000,WarningAt:70000,StopAt:100000};x,ok:=Tighten(g,f.context());if !ok||x.WarningAt!=60000||x.StopAt!=90000{t.Fatal(x,ok)};if _,ok=Tighten(x,api.Context{Available:false});ok{t.Fatal("invented stop")};if _,ok=Tighten(x,f.context());ok{t.Fatal("same")}}
