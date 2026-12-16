package main

import("testing";"encoding/json")
func TestStudentPreparationExtraScopedResultRoster(t *testing.T){
 r:=Room{Game:stairsGame,Seats:2,StudentGate:&studentResultGate{Admission:&scopedAdmission{Members:[]scopedStudent{{Number:3},{Number:25}}}}}
 rows:=func(s string)[]json.RawMessage{var out []json.RawMessage;if json.Unmarshal([]byte(s),&out)!=nil{t.Fatal("test JSON")};return out}
 if !exactExtraScopedResultRows(r,rows(`[{"number":25,"classId":"A"},{"number":3,"classId":"A"}]`)){t.Fatal("sparse roster")}
 for _,bad:=range []string{`[{"number":25,"classId":"A"}]`,`[{"number":25,"classId":"A"},{"number":25,"classId":"A"}]`,`[{"number":25,"classId":"A"},{"number":1,"classId":"A"}]`,`[{"number":25,"classId":"B"},{"number":3,"classId":"A"}]`}{
  if exactExtraScopedResultRows(r,rows(bad)){t.Fatal("mismatched roster",bad)}
 }
}

// Reproduce the actual CI failure: exact roster check passed but the legacy
// per-game parser still assumed number <= capacity.
func TestStudentPreparationExtraSparseFullResult(t *testing.T){
 for _,g:=range []string{stairsGame,fishGame,danceGame}{
  r:=Room{Game:g,Seats:2,StudentGate:&studentResultGate{Admission:&scopedAdmission{Members:[]scopedStudent{{Number:3},{Number:25}}}}}
  var raw json.RawMessage
  if g==stairsGame{raw=json.RawMessage(`{"schema":2,"gameId":"infinite-stairs","round":1,"mode":"race","reason":"race-complete","rows":[{"id":"p1","classId":"A","number":25,"score":8,"rank":1,"completedAt":null,"outcome":"timeup"},{"id":"p2","classId":"A","number":3,"score":8,"rank":1,"completedAt":null,"outcome":"timeup"}]}`)}else{
   metrics:=map[string]int{};for _,k:=range coopMetricKeys(g){metrics[k]=0}
   raw,_=json.Marshal(map[string]any{"schema":2,"gameId":g,"round":1,"mode":"coop","reason":"cooperative-complete","rows":[]map[string]any{{"id":"p1","classId":"A","number":25},{"id":"p2","classId":"A","number":3}},"metrics":metrics})
  }
  check:=func(numbers ...int)bool{if g==stairsGame{_,ok:=parseStairsOutcome(raw,2,numbers...);return ok};_,ok:=parseCoopOutcome(raw,g,2,numbers...);return ok}
  if check()||!check(extraFrozenNumbers(r)...)||check(3,24)||check(3)||check(25,25){t.Fatal("sparse validation",g)}
  rec,_:=json.Marshal(map[string]any{"result":raw});var f *boardFinal;if g==stairsGame{f=stairsFinal(rec,2,extraFrozenNumbers(r)...)}else{f=coopFinal(rec,g,2,extraFrozenNumbers(r)...)}
  if f==nil||len(f.Students)!=2||f.Students[0].Number!=3||f.Students[1].Number!=25{t.Fatal("sparse final",g)}
 }
}
