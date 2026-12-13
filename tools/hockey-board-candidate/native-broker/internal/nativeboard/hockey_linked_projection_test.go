package nativeboard
import("testing";"strings";"encoding/json")
func TestHockeySparseRosterProjection(t *testing.T){
 id:=strings.Repeat("a",48);c:=Credential{BoardID:id,ClassID:"c1",ClassLabel:"1반"}
 raw:=`{"roomId":"`+id+`","hostBoardId":"`+id+`","scope":"private","game":"air-hockey","mode":"individual","durationMs":90000,"seats":2,"classes":[{"classId":"c1","boardId":"`+id+`","classLabel":"1반","seats":2}],"phase":"playing","available":true,"joined":2,"connected":2,"remainingMs":1000,"liveStudents":[{"number":3,"status":"playing","score":0,"connected":true},{"number":25,"status":"playing","score":0,"connected":true}],"hockeyMatches":[{"slot":1,"state":"live","remainingMs":1000,"students":[{"number":3,"status":"playing","score":0,"connected":true},{"number":25,"status":"playing","score":0,"connected":true}]}],"roster":{"classId":"c1","students":[{"number":3,"name":"가상학생"},{"number":25,"name":"가상학생"}]}}`
 project:=func(raw string)(SafeState,error){return safeState(State{Current:Current{P5Boot:id,Revision:1,ControlReady:true,Room:json.RawMessage(raw)}},c)}
 v,e:=project(raw);if e!=nil||v.Room.Roster.Students[1].Number!=25{t.Fatal(e)}
 if _,e=project(strings.ReplaceAll(raw,`"number":25,"status"`,`"number":2,"status"`));e==nil{t.Fatal("wrong slot accepted")}
 if _,e=project(strings.Replace(raw,`"roster":{"classId":"c1"`,`"roster":{"classId":"c2"`,1));e==nil{t.Fatal("other class accepted")}
}
