package nativeboard
import("context";"encoding/json";"strings";"testing";"bytes";"fmt")
func TestExtraLinkedNativeTrial(t *testing.T){
 for _,tc:=range []struct{game string;ms int}{{"infinite-stairs",40000},{"fish-bread",120000},{"dance",63000}}{t.Run(tc.game,func(t *testing.T){
  ctx:=context.Background();j:=&memoryJournal{};n:=&fakeNet{boot:strings.Repeat("a",48),room:strings.Repeat("b",48),receipt:"missing",lost:true};m,_:=newManager(n,j)
  r:=&RoomRoster{"c1",[]RosterSeat{{25,"가상학생"},{3,"가상학생"}}}
  _,e:=m.OpenLinkedGameRoom(ctx,tc.game,2,tc.ms,r)
  if !extraRosterTrial{if e==nil||j.i!=nil{t.Fatal("default linked mutation enabled")}}else{
   if e==nil||j.i==nil||n.last.Roster.Students[0].Number!=3{t.Fatal("journal not canonical",e)}
   first,_:=json.Marshal(n.last);r.Students[0].Name="변조";n.lost=false
   if _,e=m.Retry(ctx);e!=nil{t.Fatal(e)};again,_:=json.Marshal(n.last);if !bytes.Equal(first,again){t.Fatal("retry changed roster")}
  }
  id:=strings.Repeat("a",48);c:=Credential{BoardID:id,ClassID:"c1",ClassLabel:"1반"}
  raw:=fmt.Sprintf(`{"roomId":"%s","hostBoardId":"%s","scope":"private","game":"%s","mode":"individual","durationMs":%d,"seats":2,"classes":[{"classId":"c1","boardId":"%s","classLabel":"1반","seats":2}],"phase":"waiting","available":true,"joined":1,"connected":1,"liveStudents":[{"number":25,"status":"waiting","score":0,"connected":true}],"roster":{"classId":"c1","students":[{"number":3,"name":"가상학생"},{"number":25,"name":"가상학생"}]}}`,id,id,tc.game,tc.ms,id)
  project:=func(s string)(SafeState,error){return safeState(State{Current:Current{P5Boot:id,Revision:1,ControlReady:true,Room:json.RawMessage(s)}},c)}
  v,e:=project(raw);if !extraRosterTrial{if e==nil{t.Fatal("default linked projection enabled")};return}
  if e!=nil||v.Room.Roster.Students[1].Number!=25{t.Fatal("projection",e)}
  if _,e=project(strings.Replace(raw,`"number":25,"status"`,`"number":2,"status"`,1));e==nil{t.Fatal("foreign seat")}
  if _,e=project(strings.Replace(raw,`"roster":{"classId":"c1"`,`"roster":{"classId":"c2"`,1));e==nil{t.Fatal("foreign class")}
  var room map[string]any;if json.Unmarshal([]byte(raw),&room)!=nil{t.Fatal("fixture")}
  room["phase"]="results";room["resultId"]="test-result";room["joined"]=2;room["connected"]=2;room["liveStudents"]=nil
  rows:=[]any{};for _,number:=range []int{3,25}{p:=map[string]any{"number":number,"status":"finished","score":nil};if tc.game=="infinite-stairs"{p["score"]=7;p["rank"]=1};rows=append(rows,p)}
  final:=map[string]any{"reason":"race-complete","winnerNumber":nil,"students":rows}
  if isCoop(tc.game){final["reason"]="cooperative-complete";if tc.game=="fish-bread"{final["sharedMetrics"]=map[string]int{"earned":100,"served":1,"lost":0,"combo":1}}else{final["sharedMetrics"]=map[string]int{"score":100,"combo":1,"miss":0}}}
  room["final"]=final;b,_:=json.Marshal(room);if _,e=project(string(b));e!=nil{t.Fatal("final projection",e)}
  rows[1].(map[string]any)["number"]=26;b,_=json.Marshal(room);if _,e=project(string(b));e==nil{t.Fatal("foreign final seat")}
 })}
}
