package main
import("testing";"encoding/json";"strings";"net/http/httptest";"bytes")
func TestBoardRosterFreeze(t *testing.T){
 q:=&boardRosterSnapshot{"class-a",[]boardRosterSeat{{25,"동명이인"},{3,"동명이인"}}}
 f,e:=freezeBoardRoster(q,2);if e!=nil||f.Students[0].Number!=3||f.Students[1].Number!=25{t.Fatal("sparse roster",e)}
 if q.Students[0].Number!=25||!validFrozenBoardRoster(f,"class-a",2)||validFrozenBoardRoster(f,"class-b",2)||validFrozenBoardRoster(q,"class-a",2){t.Fatal("immutable canonical class binding")}
 for _,bad:=range [][]boardRosterSeat{nil,{{3,"A"},{3,"B"}},{{3,""},{25,"B"}},{{3," A"},{25,"B"}},{{3,"A\u202e"},{25,"B"}},{{3,"A"},{151,"B"}}}{if _,e=freezeBoardRoster(&boardRosterSnapshot{"class-a",bad},2);e==nil{t.Fatal("invalid roster accepted")}}
}
func TestBoardRosterDecode(t *testing.T){
 base:=`{"commandId":"a","expectedRevision":1,"game":"puzzle-bubble","mode":"individual","scope":"private","seats":2,"durationMs":30000`
 for _,suffix:=range []string{"}",`,"roster":{"classId":"class-a","students":[{"number":3,"name":"가"},{"number":8,"name":"나"}]}}`}{r:=httptest.NewRequest("POST","/",strings.NewReader(base+suffix));r.Header.Set("Content-Type","application/json");var q boardOpen;if !decodeBoardOpen(httptest.NewRecorder(),r,&q){t.Fatal("valid request rejected")}}
 for _,suffix:=range []string{`,"roster":null}`,`,"roster":{"classId":"a","students":null}}`,`,"roster":{"classId":"a","students":[{"number":1,"name":"A","evil":1}]}}`,`,"roster":{"classId":"a","classId":"b","students":[]}}`,`,"extra":true}`}{r:=httptest.NewRequest("POST","/",strings.NewReader(base+suffix));r.Header.Set("Content-Type","application/json");var q boardOpen;if decodeBoardOpen(httptest.NewRecorder(),r,&q){t.Fatal("bad request accepted")}}
}
func TestBoardRosterDurablePrivateReservation(t *testing.T){
 m,_,_,path,cfg,addr,_,_:=newControlFixture(t,func(q controlRequest)testControlReply{if q.Action=="capabilities"{return testControlReply{"ok",json.RawMessage(`{"schema":1,"games":["puzzle-bubble"],"modes":{"individual":true},"maxSeats":30,"maxClasses":2,"maxRounds":1,"formats":["single"],"linkedRoster":true}`),false}};return testControlReply{"rejected",json.RawMessage(`{}`),false}})
 pair:=func(id,class string)string{code,e:=m.startBoardPairing(class,class);if e!=nil{t.Fatal(e)};rid,claim,e:=m.requestBoardPairing(code,id);if e!=nil{t.Fatal(e)};if e=m.approveBoardPairing(rid,id,class);e!=nil{t.Fatal(e)};token,_,e:=m.claimBoardPairing(rid,claim);if e!=nil{t.Fatal(e)};return token}
 a,b:=strings.Repeat("a",48),strings.Repeat("b",48);ta,tb:=pair(a,"class-a"),pair(b,"class-b")
 q:=boardOpen{CommandID:strings.Repeat("c",48),ExpectedRevision:m.revision,Game:boundGame,Mode:"individual",Scope:"private",Seats:2,DurationMS:30000,Roster:&boardRosterSnapshot{"class-b",[]boardRosterSeat{{25,"가상학생"},{3,"가상학생"}}}}
 if _,e:=m.openPrivateBoardRoom(a,ta,q);e==nil{t.Fatal("wrong class accepted")}
 q.Roster.ClassID="class-a";out,e:=m.openPrivateBoardRoom(a,ta,q);if e!=nil{t.Fatal(e)};id:=out["roomId"].(string)
 r:=m.data.Rooms[id];if !validFrozenBoardRoster(r.BoardRoom.Roster,"class-a",2){t.Fatal("roster missing")}
 setup:=boardRoomSetup(r);if !bytes.Contains(setup,[]byte("가상학생"))||!bytes.Contains(setup,[]byte(`"number":25`)){t.Fatal("setup lost roster")}
 for _,v:=range []any{m.snapshot(),func()any{x,_:=m.boardRooms(b,tb);return x}(),func()any{x,_:=m.boardCurrent(b,tb);return x}()}{raw,_:=json.Marshal(v);if bytes.Contains(raw,[]byte("가상학생")){t.Fatal("room roster leaked")}}
 q.Roster.Students[0].Name="다른이름";if _,e=m.openPrivateBoardRoom(a,ta,q);e==nil{t.Fatal("receipt changed")}
 n,e:=openMain(path,cfg);if e!=nil{t.Fatal(e)};if e=n.discover("s1",addr);e!=nil{t.Fatal(e)};if !bytes.Equal(setup,boardRoomSetup(n.data.Rooms[id])){t.Fatal("roster not durable")}
 if _,e=n.controlSetup(id,json.RawMessage(`{"mode":"individual","classes":[{"label":"class-a","capacity":2}],"durationMs":30000,"expected":null}`));e==nil{t.Fatal("silent unlinked setup accepted")}
}
