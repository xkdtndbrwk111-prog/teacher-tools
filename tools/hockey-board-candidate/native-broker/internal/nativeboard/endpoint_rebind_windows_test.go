//go:build windows
package nativeboard
import("testing";"path/filepath";"encoding/json";"strings")
func TestRebindJournalV1EmptyMigration(t *testing.T){
 old:=rebindOld();next,e:=rebindCredential(old,"10.0.1.4:28864",strings.Repeat("d",64));if e!=nil{t.Fatal(e)}
 path:=filepath.Join(t.TempDir(),"intent.dat");j,e:=NewJournal(path,old);if e!=nil{t.Fatal(e)}
 raw,_:=json.Marshal(journalData{1,j.owner,nil});if e=saveProtected(path,raw);e!=nil{t.Fatal(e)}
 if e=prepareEmptyRebindJournal(j,old,next);e!=nil{t.Fatal(e)}
 for _,c:=range []Credential{old,next}{n,e:=NewJournal(path,c);if e!=nil{t.Fatal(e)};if v,e:=n.Load();e!=nil||v!=nil{t.Fatal("empty journal unusable",e)}}
 wrong:=next;wrong.Token=strings.Repeat("f",64);n,_:=NewJournal(path,wrong);if _,e=n.Load();e==nil{t.Fatal("foreign token accepted")}
 intent:=&Intent{Boot:strings.Repeat("e",48),Action:"open",Open:&Open{CommandID:strings.Repeat("f",48),ExpectedRevision:1,Game:"puzzle-bubble",Mode:"individual",Scope:"private",Seats:2,DurationMS:90000}}
 raw,_=json.Marshal(journalData{1,j.owner,intent});if e=saveProtected(path,raw);e!=nil{t.Fatal(e)}
 if e=prepareEmptyRebindJournal(j,old,next);e==nil{t.Fatal("pending v1 migrated")}
 n,_=NewJournal(path,next);if _,e=n.Load();e==nil{t.Fatal("pending v1 opened under new endpoint")}
 if v,e:=j.Load();e!=nil||v==nil||v.id()!=intent.id(){t.Fatal("pending intent changed",e)}
}
