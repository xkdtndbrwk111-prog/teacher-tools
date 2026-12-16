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
