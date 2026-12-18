package nativeboard
import("bytes";"encoding/json";"strings";"testing")
func TestPipeSchemaAndSecretNonDisclosure(t *testing.T){
 b:=&Broker{};var out bytes.Buffer
 e:=b.Serve(strings.NewReader("{\"id\":1,\"op\":\"identity\",\"args\":{}}\n{\"id\":2,\"op\":\"pair-claim\",\"args\":{}}\n"),&out);if e!=nil{t.Fatal(e)}
 lines:=strings.Split(strings.TrimSpace(out.String()),"\n");if len(lines)!=2{t.Fatal("responses")}
 var first,second map[string]any;_ = json.Unmarshal([]byte(lines[0]),&first);_ = json.Unmarshal([]byte(lines[1]),&second)
 if first["ok"]!=true||second["ok"]!=false||strings.Contains(out.String(),"token")||strings.Contains(out.String(),"claim"){t.Fatal("unsafe response")}
 for _,bad:=range []string{`{"id":1,"id":2,"op":"identity","args":{}}`,`{"ID":1,"op":"identity","args":{}}`,`{"id":1,"op":"identity","args":null}`}{if e=b.Serve(strings.NewReader(bad+"\n"),&bytes.Buffer{});e==nil{t.Fatal("malformed frame accepted")}}
}
func TestSafeStateOnlyProjectsOwnClass(t *testing.T){
 id:=strings.Repeat("a",48);c:=Credential{BoardID:id,ClassID:"c1",ClassLabel:"1반"}
 s:=State{Current:Current{P5Boot:id,Revision:1,ControlReady:true,Room:json.RawMessage(`{"roomId":"`+id+`","hostBoardId":"`+id+`","scope":"private","game":"puzzle-bubble","mode":"individual","durationMs":90000,"seats":25,"classes":[{"classId":"c1","boardId":"`+id+`","classLabel":"1반","seats":25}],"phase":"waiting","available":true,"canStart":true,"joined":0,"connected":0,"token":"hidden","adminToken":"hidden"}`)}}
 v,e:=safeState(s,c);if e!=nil{t.Fatal(e)};raw,_:=json.Marshal(v);if bytes.Contains(raw,[]byte("hidden"))||bytes.Contains(raw,[]byte("token")){t.Fatal("secret projection")}
 c.ClassID="c2";if _,e=safeState(s,c);e==nil{t.Fatal("wrong class accepted")}
}

func TestSingleStreamLeadingUTF8Preamble(t *testing.T){
 b:=&Broker{};var out bytes.Buffer
 if e:=b.Serve(strings.NewReader("\xef\xbb\xbf{\"id\":1,\"op\":\"identity\",\"args\":{}}\n"),&out);e!=nil{t.Fatal(e)}
 if !strings.Contains(out.String(),"\"paired\":false"){t.Fatal("identity missing")}
 for _,raw:=range []string{"\xef\xbb\xbf\xef\xbb\xbf{\"id\":1,\"op\":\"identity\",\"args\":{}}\n","{\"id\":1,\"op\":\"identity\",\"args\":{}}\n\xef\xbb\xbf{\"id\":2,\"op\":\"identity\",\"args\":{}}\n"}{if e:=b.Serve(strings.NewReader(raw),&bytes.Buffer{});e==nil{t.Fatal("unexpected BOM accepted")}}
}

func TestStairsNativeRules(t *testing.T){
 for _,q:=range []struct{game string;seats,duration int;ok bool}{{"infinite-stairs",30,40000,true},{"infinite-stairs",31,40000,false},{"infinite-stairs",2,39999,false},{"puzzle-bubble",150,300000,true},{"dance",2,40000,false},{"dance",2,63000,true},{"fish-bread",4,120000,true},{"fish-bread",3,120000,false}}{if validOpenGame(q.game,q.seats,q.duration)!=q.ok{t.Fatal(q)}}
 id:=strings.Repeat("a",48);c:=Credential{BoardID:id,ClassID:"c1",ClassLabel:"1반"}
 prefix:=`{"roomId":"`+id+`","hostBoardId":"`+id+`","scope":"private","game":"infinite-stairs","mode":"individual","durationMs":40000,"seats":3,"classes":[{"classId":"c1","boardId":"`+id+`","classLabel":"1반","seats":3}],"available":true,`
 check:=func(tail string,ok bool){t.Helper();s:=State{Current:Current{P5Boot:id,Revision:1,ControlReady:true,Room:json.RawMessage(prefix+tail+"}")}};_,e:=safeState(s,c);if (e==nil)!=ok{t.Fatalf("expected %v: %v",ok,e)}}
 check(`"phase":"playing","joined":2,"connected":2,"remainingMs":1000,"liveStudents":[{"number":1,"score":12,"connected":true,"status":"racing"},{"number":2,"score":4,"connected":true,"status":"racing"}]`,true)
 check(`"phase":"playing","joined":1,"connected":1,"remainingMs":1000,"liveStudents":[{"number":1,"score":12,"connected":true,"status":"alive"}]`,false)
 final:=`"phase":"results","resultId":"r","final":{"reason":"race-complete","winnerNumber":null,"students":[{"number":1,"score":5,"rank":3,"status":"finished"},{"number":2,"score":8,"rank":1,"status":"finished"},{"number":3,"score":8,"rank":1,"status":"finished"}]}`
 check(final,true);check(strings.Replace(final,`"rank":3`,`"rank":2`,1),false)
}

func TestCoopNativeProjection(t *testing.T){
 id:=strings.Repeat("a",48);c:=Credential{BoardID:id,ClassID:"c1",ClassLabel:"1반"}
 prefix:=`{"roomId":"`+id+`","hostBoardId":"`+id+`","scope":"private","game":"dance","mode":"individual","durationMs":63000,"seats":2,"classes":[{"classId":"c1","boardId":"`+id+`","classLabel":"1반","seats":2}],"available":true,`
 check:=func(tail string,ok bool){t.Helper();s:=State{Current:Current{P5Boot:id,Revision:1,ControlReady:true,Room:json.RawMessage(prefix+tail+"}")}};_,e:=safeState(s,c);if (e==nil)!=ok{t.Fatalf("expected %v: %v",ok,e)}}
 live:=`"phase":"playing","joined":2,"connected":1,"remainingMs":1000,"sharedMetrics":{"score":5,"combo":2,"miss":0},"liveStudents":[{"number":1,"score":0,"connected":true,"status":"cooperating"},{"number":2,"score":0,"connected":false,"status":"cooperating"}]`
 check(live,true);check(strings.Replace(live,`"number":1,"score":0`,`"number":1,"score":5`,1),false);check(strings.Replace(live,`"miss":0`,`"miss":null`,1),false)
 final:=`"phase":"results","resultId":"r","final":{"reason":"cooperative-complete","winnerNumber":null,"sharedMetrics":{"score":5,"combo":2,"miss":0},"students":[{"number":1,"score":null,"status":"finished"},{"number":2,"score":null,"status":"finished"}]}`
 check(final,true);check(strings.Replace(final,`"score":null`,`"score":5`,1),false);check(strings.Replace(final,`"number":2`,`"number":2,"rank":1`,1),false)
}
