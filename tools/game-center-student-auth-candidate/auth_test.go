package studentauth
import(
 "errors"
 "os"
 "path/filepath"
 "strings"
 "sync"
 "testing"
 "time"
)
var a=Teacher{Scope:Scope{"school-a","class-a"},Verified:true}
var b=Teacher{Scope:Scope{"school-b","class-a"},Verified:true}
var rev=strings.Repeat("a",64)
var rosterA=[]Student{{"s1","가상학생",7,false},{"s2","가상학생",12,false},{"s3","제외",15,true}}
type fixture struct{s *Service; path string; now time.Time}
func newFixture(t *testing.T)*fixture{
 f:=&fixture{path:filepath.Join(t.TempDir(),"auth.json"),now:time.Date(2026,12,16,0,0,0,0,time.UTC)}
 var e error;f.s,e=Open(f.path,true,func()time.Time{return f.now});if e!=nil{t.Fatal(e)}
 if e=f.s.SetRoster(a,rev,rosterA);e!=nil{t.Fatal(e)}
 if e=f.s.SetRoster(b,rev,rosterA);e!=nil{t.Fatal(e)}
 return f
}
func qr(t *testing.T,s *Service,teacher Teacher)string{t.Helper();v,e:=s.OpenRegistration(teacher,time.Minute);if e!=nil{t.Fatal(e)};return v}
func begin(t *testing.T,s *Service,q string)(string,[]Choice){t.Helper();v,r,c,e:=s.Begin(q);if e!=nil||r!=rev{t.Fatalf("begin: %v %s",e,r)};return v,c}
func bind(t *testing.T,s *Service,q string,n int)string{t.Helper();v,c:=begin(t,s,q);for _,p:=range c{if p.Number==n{if _,e:=s.Confirm(v,p.SelectionID,rev,true);e!=nil{t.Fatal(e)};return v}};t.Fatal("choice missing");return ""}
func expect(t *testing.T,e,errorWant error){t.Helper();if !errors.Is(e,errorWant){t.Fatalf("got %v want %v",e,errorWant)}}
func TestSharedQRDistinctBrowserClaimsAndSparseNumbers(t *testing.T){
 f:=newFixture(t);q:=qr(t,f.s,a);x,c:=begin(t,f.s,q);y,d:=begin(t,f.s,q)
 if x==y||len(c)!=2||c[0].Number!=7||c[1].Number!=12||c[0].Name!=c[1].Name||c[0].SelectionID=="s1"{t.Fatal("bad choices")}
 if _,e:=f.s.Confirm(x,c[0].SelectionID,rev,true);e!=nil{t.Fatal(e)}
 if _,e:=f.s.Confirm(y,d[1].SelectionID,rev,true);e!=nil{t.Fatal(e)}
 p,self,e:=f.s.Authenticate(x);if e!=nil||p.StudentID!="s1"||self.Number!=7{t.Fatal(p,self,e)}
}
func TestDuplicateConcurrentRegistration(t *testing.T){
 f:=newFixture(t);q:=qr(t,f.s,a);x,c:=begin(t,f.s,q);y,d:=begin(t,f.s,q)
 var wg sync.WaitGroup;out:=make(chan error,2)
 for _,p:=range [][2]string{{x,c[0].SelectionID},{y,d[0].SelectionID}}{wg.Add(1);go func(p [2]string){defer wg.Done();_,e:=f.s.Confirm(p[0],p[1],rev,true);out<-e}(p)}
 wg.Wait();close(out);ok,conflict:=0,0;for e:=range out{if e==nil{ok++}else if errors.Is(e,ErrConflict){conflict++}}
 if ok!=1||conflict!=1{t.Fatal(ok,conflict)}
}
func TestExplicitConfirmationAndOneUse(t *testing.T){
 f:=newFixture(t);q:=qr(t,f.s,a);x,c:=begin(t,f.s,q)
 _,_,e:=f.s.Authenticate(q);expect(t,e,ErrDenied);_,_,e=f.s.Authenticate(x);expect(t,e,ErrDenied)
 _,e=f.s.Confirm(x,c[0].SelectionID,rev,false);expect(t,e,ErrDenied)
 if _,e=f.s.Confirm(x,c[0].SelectionID,rev,true);e!=nil{t.Fatal(e)}
 _,e=f.s.Confirm(x,c[1].SelectionID,rev,true);expect(t,e,ErrDenied)
 p,_,e:=f.s.Authenticate(x);if e!=nil||p.StudentID!="s1"{t.Fatal(p,e)}
}
func TestExpiryAndClose(t *testing.T){
 f:=newFixture(t);q:=qr(t,f.s,a);x,c:=begin(t,f.s,q);f.now=f.now.Add(time.Minute)
 _,e:=f.s.Confirm(x,c[0].SelectionID,rev,true);expect(t,e,ErrExpired)
 _,_,_,e=f.s.Begin(q);expect(t,e,ErrExpired)
 q=qr(t,f.s,a);x,c=begin(t,f.s,q);if e=f.s.CloseRegistration(a);e!=nil{t.Fatal(e)}
 _,e=f.s.Confirm(x,c[0].SelectionID,rev,true);expect(t,e,ErrDenied)
}
func TestWindowRotationInvalidatesOldClaim(t *testing.T){
 f:=newFixture(t);q:=qr(t,f.s,a);x,c:=begin(t,f.s,q);qr(t,f.s,a)
 _,e:=f.s.Confirm(x,c[0].SelectionID,rev,true);expect(t,e,ErrDenied)
 _,_,_,e=f.s.Begin(q);expect(t,e,ErrDenied)
}
func TestScopeIsolation(t *testing.T){
 f:=newFixture(t);qa,qb:=qr(t,f.s,a),qr(t,f.s,b);x,c:=begin(t,f.s,qa);_,d:=begin(t,f.s,qb)
 _,e:=f.s.Confirm(x,d[0].SelectionID,rev,true);expect(t,e,ErrDenied)
 if _,e=f.s.Confirm(x,c[0].SelectionID,rev,true);e!=nil{t.Fatal(e)}
 y:=bind(t,f.s,qb,7);if e=f.s.Revoke(b,"s1");e!=nil{t.Fatal(e)}
 _,_,e=f.s.Authenticate(y);expect(t,e,ErrDenied);if _,_,e=f.s.Authenticate(x);e!=nil{t.Fatal(e)}
}
func TestRosterRevisionInvalidatesClaimAndExcludedSession(t *testing.T){
 f:=newFixture(t);q:=qr(t,f.s,a);x:=bind(t,f.s,q,7);y,c:=begin(t,f.s,q)
 updated:=append([]Student{},rosterA...);updated[0].Excluded=true
 if e:=f.s.SetRoster(a,strings.Repeat("b",64),updated);e!=nil{t.Fatal(e)}
 _,e:=f.s.Confirm(y,c[0].SelectionID,rev,true);expect(t,e,ErrDenied)
 _,_,e=f.s.Authenticate(x);expect(t,e,ErrDenied)
}
func TestStableIDNotNumberOrName(t *testing.T){
 f:=newFixture(t);x:=bind(t,f.s,qr(t,f.s,a),7);updated:=append([]Student{},rosterA...);updated[0].Name="변경";updated[0].Number=30
 if e:=f.s.SetRoster(a,strings.Repeat("b",64),updated);e!=nil{t.Fatal(e)}
 p,self,e:=f.s.Authenticate(x);if e!=nil||p.StudentID!="s1"||self.Number!=30||self.Name!="변경"{t.Fatal(p,self,e)}
}
func TestReopenPersistentHashAndFreshRosterRequired(t *testing.T){
 f:=newFixture(t);q:=qr(t,f.s,a);x:=bind(t,f.s,q,7);raw,e:=os.ReadFile(f.path);if e!=nil||strings.Contains(string(raw),x)||strings.Contains(string(raw),q)||strings.Contains(string(raw),"가상학생"){t.Fatal("secret or name persisted")}
 f.s,e=Open(f.path,false,func()time.Time{return f.now});if e!=nil{t.Fatal(e)}
 _,_,e=f.s.Authenticate(x);expect(t,e,ErrStale)
 if e=f.s.SetRoster(a,rev,rosterA);e!=nil{t.Fatal(e)}
 if _,_,e=f.s.Authenticate(x);e!=nil{t.Fatal(e)}
 _,_,_,e=f.s.Begin(q);expect(t,e,ErrDenied)
}
func TestTeacherRevokeAndReregister(t *testing.T){
 f:=newFixture(t);x:=bind(t,f.s,qr(t,f.s,a),7)
 bad:=a;bad.Verified=false;expect(t,f.s.Revoke(bad,"s1"),ErrDenied)
 if _,_,e:=f.s.Authenticate(x);e!=nil{t.Fatal(e)}
 if e:=f.s.Revoke(a,"s1");e!=nil{t.Fatal(e)}
 y:=bind(t,f.s,qr(t,f.s,a),7);if x==y{t.Fatal("token reused")}
 _,_,e:=f.s.Authenticate(x);expect(t,e,ErrDenied)
 if _,_,e=f.s.Authenticate(y);e!=nil{t.Fatal(e)}
 if e=f.s.RevokeAll(a);e!=nil{t.Fatal(e)}
 f.s,e=Open(f.path,false,func()time.Time{return f.now});if e!=nil{t.Fatal(e)}
 if e=f.s.SetRoster(a,rev,rosterA);e!=nil{t.Fatal(e)}
 _,_,e=f.s.Authenticate(y);expect(t,e,ErrDenied)
}
func TestMissingAndCorruptStorageFailClosed(t *testing.T){
 f:=newFixture(t);if e:=os.Remove(f.path);e!=nil{t.Fatal(e)}
 _,e:=Open(f.path,false,time.Now);expect(t,e,ErrStorage)
 if e=os.WriteFile(f.path,[]byte("{"),0600);e!=nil{t.Fatal(e)}
 _,e=Open(f.path,true,time.Now);expect(t,e,ErrStorage)
}
func TestTeacherAndRosterValidation(t *testing.T){
 f:=newFixture(t);bad:=a;bad.Verified=false;_,e:=f.s.OpenRegistration(bad,time.Minute);expect(t,e,ErrDenied)
 _,e=f.s.OpenRegistration(a,6*time.Minute);expect(t,e,ErrDenied)
 updated:=append([]Student{},rosterA...);updated[0].Number=12;expect(t,f.s.SetRoster(a,rev,updated),ErrDenied)
 updated=append([]Student{},rosterA...);updated[0].Name="변경";expect(t,f.s.SetRoster(a,rev,updated),ErrStale)
}
func TestStorageWriteFailureNoRegistration(t *testing.T){
 f:=newFixture(t);q:=qr(t,f.s,a);x,c:=begin(t,f.s,q)
 f.s.path=filepath.Join(t.TempDir(),"missing","auth.json")
 _,e:=f.s.Confirm(x,c[0].SelectionID,rev,true);expect(t,e,ErrStorage)
 _,_,e=f.s.Authenticate(x);expect(t,e,ErrDenied)
}
