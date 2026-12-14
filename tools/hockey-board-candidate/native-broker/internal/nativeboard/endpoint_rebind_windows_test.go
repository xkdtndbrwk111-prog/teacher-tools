//go:build windows
package nativeboard
import("testing";"path/filepath";"strings";"errors";"os";"bytes")
func rebindFixture(t *testing.T)(string,Credential,Credential,*Journal){
 t.Helper();profile:=t.TempDir();old:=rebindOld();next,e:=rebindCredential(old,"10.0.1.4:28864",strings.Repeat("d",64));if e!=nil{t.Fatal(e)}
 if e=SaveCredential(filepath.Join(profile,"board.dat"),old);e!=nil{t.Fatal(e)}
 j,e:=NewJournal(filepath.Join(profile,"intent.dat"),old);if e!=nil{t.Fatal(e)}
 if e=j.Save(nil);e!=nil{t.Fatal(e)}
 return profile,old,next,j
}
func assertRebindReadable(t *testing.T,p string,want Credential){
 t.Helper();got,e:=LoadCredential(filepath.Join(p,"board.dat"));if e!=nil||got!=want{t.Fatal("credential mismatch",e)}
 j,e:=NewJournal(filepath.Join(p,"intent.dat"),got);if e!=nil{t.Fatal(e)};if v,e:=j.Load();e!=nil||v!=nil{t.Fatal("journal incompatible",e)}
}
func TestRebindTransactionInterruptedAndRetry(t *testing.T){
 p,old,next,j:=rebindFixture(t);before,e:=os.ReadFile(j.path);if e!=nil{t.Fatal(e)}
 stop:=errors.New("interrupted")
 if e=rehearseRebindCommit(p,old,next,func()error{return stop});!errors.Is(e,stop){t.Fatal("missing interruption",e)}
 assertRebindReadable(t,p,old)
 archives,_:=filepath.Glob(filepath.Join(p,"intent-rebind-*.dat"));if len(archives)!=1{t.Fatal("empty journal not archived")}
 raw,e:=os.ReadFile(archives[0]);if e!=nil||!bytes.Equal(raw,before){t.Fatal("archive changed",e)}
 if e=rehearseRebindCommit(p,old,next,nil);e!=nil{t.Fatal(e)}
 assertRebindReadable(t,p,next)
 if e=rehearseRebindCommit(p,old,next,nil);e==nil{t.Fatal("stale credential accepted")}
 if e=rehearseRebindCommit(p,next,old,nil);e!=nil{t.Fatal(e)}
 assertRebindReadable(t,p,old)
}
func TestRebindTransactionRejectsPendingOrOtherOwner(t *testing.T){
 p,old,next,j:=rebindFixture(t)
 unlock,e:=LockProfile(p);if e!=nil{t.Fatal(e)}
 if e=rehearseRebindCommit(p,old,next,nil);e==nil{t.Fatal("second profile owner")}
 unlock()
 i:=&Intent{Boot:strings.Repeat("e",48),Action:"open",Open:&Open{CommandID:strings.Repeat("f",48),ExpectedRevision:1,Game:"puzzle-bubble",Mode:"individual",Scope:"private",Seats:2,DurationMS:90000}}
 if e=j.Save(i);e!=nil{t.Fatal(e)}
 before,_:=os.ReadFile(j.path);if e=rehearseRebindCommit(p,old,next,nil);e==nil{t.Fatal("pending accepted")}
 after,_:=os.ReadFile(j.path);if !bytes.Equal(before,after){t.Fatal("pending journal changed")}
 c,e:=LoadCredential(filepath.Join(p,"board.dat"));if e!=nil||c!=old{t.Fatal("credential changed",e)}
 if e=j.Save(nil);e!=nil{t.Fatal(e)}
 next.Token=strings.Repeat("1",64);if e=rehearseRebindCommit(p,old,next,nil);e==nil{t.Fatal("token change accepted")}
}
