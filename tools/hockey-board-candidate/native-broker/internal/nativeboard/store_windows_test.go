//go:build windows

package nativeboard
import("testing";"strings";"os";"path/filepath";"bytes")
func TestCurrentUserDPAPIRoundTripAndReplacement(t *testing.T){
 path:=filepath.Join(t.TempDir(),"board.dat")
 c:=Credential{"192.168.1.2:28864",strings.Repeat("a",64),strings.Repeat("b",48),strings.Repeat("c",64),"class-1","1반"}
 if e:=SaveCredential(path,c);e!=nil{t.Fatal(e)}
 raw,e:=os.ReadFile(path);if e!=nil||bytes.Contains(raw,[]byte(c.Token)){t.Fatal("plaintext token")}
 got,e:=LoadCredential(path);if e!=nil||got!=c{t.Fatal("round trip",e)}
 c.Token=strings.Repeat("d",64);if e=SaveCredential(path,c);e!=nil{t.Fatal(e)}
 got,e=LoadCredential(path);if e!=nil||got!=c{t.Fatal("replacement",e)}
 raw,e=os.ReadFile(path);if e!=nil{t.Fatal(e)};raw[len(raw)/2]^=1;if e=os.WriteFile(path,raw,0600);e!=nil{t.Fatal(e)}
 if _,e=LoadCredential(path);e==nil{t.Fatal("tampered blob accepted")}
}

func TestDPAPIJournalSurvivesNativeRestartAndRejectsDifferentOwner(t *testing.T){
 path:=filepath.Join(t.TempDir(),"intent.dat")
 c:=Credential{"192.168.1.2:28864",strings.Repeat("a",64),strings.Repeat("b",48),strings.Repeat("c",64),"class-1","1반"}
 j,e:=NewJournal(path,c);if e!=nil{t.Fatal(e)}
 if got,e:=j.Load();e!=nil||got!=nil{t.Fatal("initial journal",e)}
 i:=Intent{Boot:strings.Repeat("e",48),Action:"open",Open:&Open{CommandID:strings.Repeat("f",48),ExpectedRevision:42,Game:"puzzle-bubble",Mode:"individual",Scope:"private",Seats:22,DurationMS:90000}}
 if e=j.Save(&i);e!=nil{t.Fatal(e)}
 raw,e:=os.ReadFile(path);if e!=nil||bytes.Contains(raw,[]byte(i.Open.CommandID)){t.Fatal("plaintext intent")}
 j,e=NewJournal(path,c);if e!=nil{t.Fatal(e)}
 got,e:=j.Load();if e!=nil||got==nil||got.Open==nil||*got.Open!=*i.Open||got.Boot!=i.Boot{t.Fatal("lost intent",e)}
 other:=c;other.Token=strings.Repeat("d",64);wrong,e:=NewJournal(path,other);if e!=nil{t.Fatal(e)};if _,e=wrong.Load();e==nil{t.Fatal("different owner accepted")}
 if e=j.Save(nil);e!=nil{t.Fatal(e)};if got,e=j.Load();e!=nil||got!=nil{t.Fatal("clear not durable",e)}
}
