package main
import("testing";"os";"path/filepath";"encoding/json";"bytes";"strings")
func TestOfflineAuditDoesNotWrite(t *testing.T){
 dir:=t.TempDir();cfg:=Config{AdminToken:strings.Repeat("a",48),Servers:map[string]Enrollment{"s1":{Secret:strings.Repeat("b",32),Network:"test",Capacity:2,Games:map[string]int{"puzzle-bubble":2}}}}
 c,p:=filepath.Join(dir,"main.json"),filepath.Join(dir,"state.json")
 raw,_:=json.Marshal(cfg);if e:=os.WriteFile(c,raw,0600);e!=nil{t.Fatal(e)}
 if _,e:=offlineStateAudit(c,p);e==nil{t.Fatal("missing state accepted")};if _,e:=os.Stat(p);!os.IsNotExist(e){t.Fatal("missing state created")}
 m,e:=openMain(p,cfg);if e!=nil{t.Fatal(e)}
 before,e:=os.ReadFile(p);if e!=nil{t.Fatal(e)}
 v,e:=offlineStateAudit(c,p);if e!=nil||!v.StateValid||!v.ReadOnly||v.RebindAuthorized||v.QuiescenceVerified||v.Retention.DeletionAuthorized{t.Fatal("invalid report",e)}
 after,_:=os.ReadFile(p);if !bytes.Equal(before,after){t.Fatal("offline audit changed state")}
 m.data.Rooms["r1"]=Room{ID:"r1",Server:"s1",ServerBoot:"boot",ServerEpoch:"epoch",Game:"test-game",Seats:2,Active:true,Roster:[]string{"private-student"}}
 if e=m.persist(m.data);e!=nil{t.Fatal(e)}
 before,_=os.ReadFile(p);v,e=offlineStateAudit(c,p);if e!=nil||v.Retention.Incomplete!=1||v.Retention.Active!=1||v.Retention.LocalReviewReady{t.Fatal("missing unsettled blockers",e)}
 report,_:=json.Marshal(v);if bytes.Contains(report,[]byte("private-student"))||bytes.Contains(report,[]byte(cfg.AdminToken)){t.Fatal("private data leaked")}
 after,_=os.ReadFile(p);if !bytes.Equal(before,after){t.Fatal("active state changed")}
 if e=os.WriteFile(p,[]byte("{invalid"),0600);e!=nil{t.Fatal(e)}
 if _,e=offlineStateAudit(c,p);e==nil{t.Fatal("corrupt state accepted")}
 after,_=os.ReadFile(p);if string(after)!="{invalid"{t.Fatal("corrupt state rewritten")}
}
