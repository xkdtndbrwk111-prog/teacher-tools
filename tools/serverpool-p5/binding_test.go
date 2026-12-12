package main
import("crypto/sha256";"encoding/hex";"encoding/json";"strings";"testing";"time")
func TestDurableGameBinding(t *testing.T){
 m,srv,path:=fixtureMain(t);c:=m.cfg.Servers["s1"];c.Games[boundGame]=30;m.cfg.Servers["s1"]=c
 addr:=strings.TrimPrefix(srv.URL,"http://");if e:=m.discover("s1",addr);e!=nil{t.Fatal(e)}
 id,prior,session,digest:=strings.Repeat("a",48),strings.Repeat("b",48),strings.Repeat("c",48),strings.Repeat("d",64)
 r:=Room{ID:id,Server:"s1",Game:boundGame,Seats:2}
 if e:=m.reserve(r);e!=nil{t.Fatal(e)}
 if e:=m.reserve(Room{ID:strings.Repeat("e",48),Server:"s1",Game:boundGame,Seats:2});e==nil{t.Fatal("second game accepted")}
 if e:=m.start(id);e==nil{t.Fatal("unbound start")}
 if e:=m.bindIntent(id,"s1","bad",prior,digest);e==nil{t.Fatal("wrong boot accepted")}
 if e:=m.bindIntent(id,"s1","boot1",prior,digest);e!=nil{t.Fatal(e)}
 if e:=m.releasePending(id);e==nil{t.Fatal("intent released")}
 if e:=m.bindGame(id,"s1","boot1",prior,digest);e==nil{t.Fatal("same session accepted")}
 n,e:=openMain(path,m.cfg);if e!=nil{t.Fatal(e)}
 if e=n.bindGame(id,"s1","boot1",session,digest);e==nil{t.Fatal("offline bind accepted")}
 if e=n.discover("s1",addr);e!=nil{t.Fatal(e)}
 if e=n.bindIntent(id,"s1","boot1",prior,digest);e!=nil{t.Fatal(e)}
 if e=n.bindGame(id,"s1","boot1",session,digest);e!=nil{t.Fatal(e)}
 if e=n.bindGame(id,"s1","boot1",session,digest);e!=nil{t.Fatal(e)}
 if e=n.bindGame(id,"s1","boot1",strings.Repeat("f",48),digest);e==nil{t.Fatal("replacement accepted")}
 proof:=bindingProof{"s1","boot1",session}
 if e=n.start(id,bindingProof{"s1","boot2",session});e==nil{t.Fatal("wrong boot start")}
 if e=n.start(id,proof);e!=nil{t.Fatal(e)}
 if e=n.roster("s1",id,[]string{"p1","p2"},10,1);e==nil{t.Fatal("unbound roster accepted")}
 if e=n.roster("s1",id,[]string{"p1","p2"},10,1,proof);e!=nil{t.Fatal(e)}
 now:=n.now();n.now=func()time.Time{return now.Add(16*time.Second)}
 if n.snapshot()["rooms"].([]Room)[0].Score!=nil{t.Fatal("offline score visible")}
 if e=n.discover("s1",addr);e!=nil{t.Fatal(e)}
 if n.snapshot()["rooms"].([]Room)[0].Score!=nil{t.Fatal("stale score reappeared")}
 if e=n.roster("s1",id,[]string{"p1","p2"},10,1,proof);e==nil{t.Fatal("old seq accepted")}
 if e=n.roster("s1",id,[]string{"p1","p2"},11,2,proof);e!=nil{t.Fatal(e)}
 raw:=json.RawMessage(`{"round":1,"reason":"time-limit","rows":[{"id":"p1"},{"id":"p2"}]}`)
 sum:=sha256.Sum256(raw);gd:=hex.EncodeToString(sum[:])
 record,_:=json.Marshal(map[string]any{"schema":1,"resultId":session+"-1","sessionId":session,"gameId":boundGame,"round":1,"rulesBuild":digest,"digest":gd,"result":raw})
 payload,_:=json.Marshal(map[string]any{"schema":1,"reservationId":id,"recordJson":string(record)})
 if e=n.result("s1",id,session+"-1",json.RawMessage(`{"score":11}`),proof);e==nil{t.Fatal("invented result accepted")}
 if e=n.result("s1",id,session+"-1",payload,proof);e!=nil{t.Fatal(e)}
 if e=n.result("s1",id,session+"-1",payload,proof);e!=nil{t.Fatal(e)}
 again,e:=openMain(path,m.cfg);if e!=nil{t.Fatal(e)}
 got:=again.data.Results[session+"-1"];if !again.data.Rooms[id].Complete||got.Digest==gd{t.Fatal("durable result or separate digest missing")}
 if e=again.result("s1",id,session+"-1",payload,proof);e!=nil{t.Fatal("idempotent replay",e)}
}
