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
