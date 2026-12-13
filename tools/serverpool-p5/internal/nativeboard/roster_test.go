package nativeboard
import("context";"encoding/json";"strings";"testing";"bytes")
func TestLinkedNativeIntentAndSafeProjection(t *testing.T){
 ctx:=context.Background();j:=&memoryJournal{};n:=&fakeNet{boot:strings.Repeat("a",48),room:strings.Repeat("b",48),receipt:"missing",lost:true};m,_:=newManager(n,j)
 r:=&RoomRoster{"c1",[]RosterSeat{{25,"가상학생"},{3,"가상학생"}}}
 if _,e:=m.OpenLinkedGameRoom(ctx,"puzzle-bubble",2,90000,r);e==nil||j.i==nil||n.last.Roster.Students[0].Number!=3{t.Fatal("journal missing or unordered",e)}
 first,_:=json.Marshal(n.last);r.Students[0].Name="변조";n.lost=false
 if _,e:=m.Retry(ctx);e!=nil{t.Fatal(e)};again,_:=json.Marshal(n.last);if !bytes.Equal(first,again){t.Fatal("retry altered roster")}
 for _,bad:=range []string{`null`,`{"classId":"c1","students":[{"number":3,"number":4,"name":"A"},{"number":25,"name":"B"}]}`,`{"classId":"c1","students":[{"number":3,"name":"A","studentId":"secret"},{"number":25,"name":"B"}]}`}{if _,e:=decodeRoomRoster([]byte(bad),2);e==nil{t.Fatal("bad roster accepted")}}
 id:=strings.Repeat("a",48);c:=Credential{BoardID:id,ClassID:"c1",ClassLabel:"1반"}
 raw:=`{"roomId":"`+id+`","hostBoardId":"`+id+`","scope":"private","game":"puzzle-bubble","mode":"individual","durationMs":90000,"seats":2,"classes":[{"classId":"c1","boardId":"`+id+`","classLabel":"1반","seats":2}],"phase":"waiting","available":true,"joined":1,"connected":1,"liveStudents":[{"number":25,"status":"waiting","score":0,"connected":true}],"roster":{"classId":"c1","students":[{"number":3,"name":"가상학생"},{"number":25,"name":"가상학생"}]}}`
 project:=func(s string)(SafeState,error){return safeState(State{Current:Current{P5Boot:id,Revision:1,ControlReady:true,Room:json.RawMessage(s)}},c)}
 v,e:=project(raw);if e!=nil||v.Room.Roster.Students[1].Name!="가상학생"{t.Fatal("projection",e)}
 if _,e=project(strings.Replace(raw,`"number":25,"status"`,`"number":2,"status"`,1));e==nil{t.Fatal("unknown number projected")}
 if _,e=project(strings.Replace(raw,`"roster":{"classId":"c1"`,`"roster":{"classId":"c2"`,1));e==nil{t.Fatal("wrong class projected")}
}
