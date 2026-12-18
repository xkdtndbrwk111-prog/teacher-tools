package nativeboard

// P3 E2E contract chain, Go end (CI only, synthetic, NOT RELEASE).
// tools/broker-validation-e2e/contract-frames.json is the single source of the
// frames the real page adapters emit (asserted by contract-chain.test.cjs) and
// the C# host accepts (PipeHarness.cs, HOJA_CONTRACT_FIXTURE). Here every frame
// is framed exactly like Serve and fed to the real Broker.run decoders
// (strictObject, decodeRoomRoster/freezeRoomRoster, review argument checks).
// No network, no P5: an in-memory transport records what would reach P5.

import(
 "bytes"
 "context"
 "encoding/json"
 "fmt"
 "os"
 "path/filepath"
 "reflect"
 "strings"
 "testing"
 "unicode/utf8"
)

type e2eFixtureFrame struct{
 ID string `json:"id"`
 Lineage string `json:"lineage"`
 Op string `json:"op"`
 Allow string `json:"allow"`
 Args json.RawMessage `json:"args"`
}
type e2eFixture struct{
 Schema int `json:"schema"`
 Purpose string `json:"purpose"`
 Identity Identity `json:"identity"`
 P5Boot string `json:"p5Boot"`
 Frames []e2eFixtureFrame `json:"frames"`
}

func loadE2EFixture(t *testing.T)e2eFixture{
 t.Helper()
 raw,e:=os.ReadFile(filepath.Join("..","..","..","..","broker-validation-e2e","contract-frames.json"))
 if e!=nil{t.Fatal("harness: contract-frames.json",e)}
 var f e2eFixture
 d:=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields()
 if e=d.Decode(&f);e!=nil||f.Schema!=1||len(f.Frames)==0||!hexN(f.Identity.BoardID,48)||f.Identity.ClassID==""||f.Identity.ClassLabel==""{t.Fatal("harness: fixture schema",e)}
 return f
}
func(f e2eFixture)frame(t *testing.T,id string)e2eFixtureFrame{
 t.Helper()
 for _,x:=range f.Frames{if x.ID==id{return x}}
 t.Fatal("harness: fixture frame missing",id)
 return e2eFixtureFrame{}
}

// One line per finding: HOJA_RESULT <ID> PASS|FAIL <detail>. FAIL also fails the test.
func e2eResult(t *testing.T,id string,ok bool,format string,args ...any){
 t.Helper()
 outcome:="PASS";if !ok{outcome="FAIL"}
 line:="HOJA_RESULT "+id+" "+outcome+" "+strings.Join(strings.Fields(fmt.Sprintf(format,args...))," ")
 fmt.Println(line);t.Log(line)
 if !ok{t.Error(id+" failed")}
}

// Exactly the Serve frame gate: UTF-8, strict {id,op,args}, 8 KiB except open-linked.
func e2eFrame(id uint64,op string,args json.RawMessage)([]byte,pipeRequest,bool){
 line,e:=json.Marshal(map[string]any{"id":id,"op":op,"args":args})
 var q pipeRequest
 if e!=nil{return nil,q,false}
 ok:=utf8.Valid(line)&&strictObject(line,[]string{"id","op","args"},&q)&&!(len(line)>8192&&q.Op!="open-linked")&&q.ID==id
 return line,q,ok
}

func e2eContractBroker(t *testing.T,c Credential)(*Broker,*fakeNet,*memoryJournal){
 t.Helper()
 n:=&fakeNet{boot:strings.Repeat("b",48)};j:=&memoryJournal{}
 m,e:=newManager(n,j);if e!=nil{t.Fatal(e)}
 return &Broker{credential:c,manager:m},n,j
}

func TestP3ContractChainFixtureDecodesInBroker(t *testing.T){
 f:=loadE2EFixture(t)
 cred:=Credential{Endpoint:"192.168.0.10:28864",Pin:strings.Repeat("1",64),BoardID:f.Identity.BoardID,Token:strings.Repeat("2",64),ClassID:f.Identity.ClassID,ClassLabel:f.Identity.ClassLabel}
 ctx:=context.Background()
 for i,fr:=range f.Frames{
  _,q,framed:=e2eFrame(uint64(i+1),fr.Op,fr.Args)
  id:="E2E-CHAIN-GO-"+fr.ID
  switch fr.Op{
  case "open-linked","open":
   var want struct{Game string `json:"game"`;Seats int `json:"seats"`;DurationMS int `json:"durationMs"`;Roster *RoomRoster `json:"roster"`}
   if e:=json.Unmarshal(fr.Args,&want);e!=nil{t.Fatal("harness: fixture args",e)}
   if want.Game==""{want.Game="puzzle-bubble"} // legacy plain open form defaults to bubble in runLegacy
   b,n,j:=e2eContractBroker(t,cred)
   _,runErr:=b.run(ctx,q)
   ok:=framed&&n.calls==1&&n.last.Game==want.Game&&n.last.Seats==want.Seats&&n.last.DurationMS==want.DurationMS&&n.last.Mode=="individual"&&n.last.Scope=="private"&&hexN(n.last.CommandID,48)&&reflect.DeepEqual(n.last.Roster,want.Roster)&&j.i!=nil&&j.i.Open!=nil&&reflect.DeepEqual(j.i.Open.Roster,want.Roster)
   if fr.Op=="open-linked"{ok=ok&&want.Roster!=nil&&want.Roster.ClassID==cred.ClassID&&validRoomRoster(n.last.Roster,want.Seats)}else{ok=ok&&n.last.Roster==nil}
   e2eResult(t,id,ok,"op=%s framed=%v reached-transport=%d game=%s seats=%d duration=%d roster-equal=%v journaled=%v post-open=%v",fr.Op,framed,n.calls,n.last.Game,n.last.Seats,n.last.DurationMS,reflect.DeepEqual(n.last.Roster,want.Roster),j.i!=nil,runErr)
  case "confirm-result-review":
   // Valid arguments pass the decoder and stop only at the live review scope
   // (no current room here); invalid arguments stop at the argument check.
   b,n,j:=e2eContractBroker(t,cred)
   _,runErr:=b.run(ctx,q)
   accepted:=runErr!=nil&&runErr.Error()=="review scope unavailable"
   e2eResult(t,id,framed&&accepted&&n.calls==0&&j.i==nil,"op=%s framed=%v decoder-accepted=%v broker-stop=%v sent=%d",fr.Op,framed,accepted,runErr,n.calls)
  default:
   e2eResult(t,id,false,"unexpected fixture op %q",fr.Op)
  }
 }
}

// Controls: the same decoders refuse near-miss variants of the fixture frames,
// so a PASS above is not a permissive decoder.
func TestP3ContractChainStrictControls(t *testing.T){
 f:=loadE2EFixture(t)
 cred:=Credential{Endpoint:"192.168.0.10:28864",Pin:strings.Repeat("1",64),BoardID:f.Identity.BoardID,Token:strings.Repeat("2",64),ClassID:f.Identity.ClassID,ClassLabel:f.Identity.ClassLabel}
 ctx:=context.Background()
 linked:=f.frame(t,"BUBBLE-OPEN-LINKED");confirm:=f.frame(t,"BUBBLE-CONFIRM")
 mutate:=func(raw json.RawMessage,edit func(map[string]any))json.RawMessage{
  var v map[string]any;if e:=json.Unmarshal(raw,&v);e!=nil{t.Fatal(e)};edit(v);out,e:=json.Marshal(v);if e!=nil{t.Fatal(e)};return out
 }
 roster:=func(v map[string]any)map[string]any{return v["roster"].(map[string]any)}
 student:=func(v map[string]any,i int)map[string]any{return roster(v)["students"].([]any)[i].(map[string]any)}
 cases:=[]struct{name,op string;args json.RawMessage}{
  {"linked-extra-key","open-linked",mutate(linked.Args,func(v map[string]any){v["school"]="x"})},
  {"roster-extra-key","open-linked",mutate(linked.Args,func(v map[string]any){roster(v)["school"]="x"})},
  {"student-id-leak","open-linked",mutate(linked.Args,func(v map[string]any){student(v,0)["studentId"]="s1"})},
  {"other-class","open-linked",mutate(linked.Args,func(v map[string]any){roster(v)["classId"]="other-class"})},
  {"duplicate-number","open-linked",mutate(linked.Args,func(v map[string]any){student(v,1)["number"]=student(v,0)["number"]})},
  {"untrimmed-name","open-linked",mutate(linked.Args,func(v map[string]any){student(v,0)["name"]=" 학생03"})},
  {"seat-mismatch","open-linked",mutate(linked.Args,func(v map[string]any){v["seats"]=3})},
  {"review-extra-key","confirm-result-review",mutate(confirm.Args,func(v map[string]any){v["coins"]=1})},
  {"review-result-suffix","confirm-result-review",mutate(confirm.Args,func(v map[string]any){v["resultId"]=strings.TrimSuffix(v["resultId"].(string),"-1")+"-2"})},
  {"review-upper-boot","confirm-result-review",mutate(confirm.Args,func(v map[string]any){v["p5Boot"]=strings.ToUpper(v["p5Boot"].(string))})},
 }
 refused:=map[string]string{}
 for i,c:=range cases{
  _,q,framed:=e2eFrame(uint64(i+1),c.op,c.args)
  if !framed{t.Fatal("harness: control frame",c.name)}
  b,n,j:=e2eContractBroker(t,cred)
  _,e:=b.run(ctx,q)
  msg:="nil";if e!=nil{msg=e.Error()}
  if e==nil||n.calls!=0||j.i!=nil||msg=="review scope unavailable"{refused[c.name]="ACCEPTED("+msg+")"}else{refused[c.name]="refused"}
 }
 ok:=true;for _,v:=range refused{if v!="refused"{ok=false}}
 e2eResult(t,"E2E-CHAIN-GO-STRICT-CONTROLS",ok,"%v",refused)
}
