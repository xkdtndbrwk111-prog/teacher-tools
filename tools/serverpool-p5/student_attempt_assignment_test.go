package main
import(
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "strings"
 "reflect"
 "testing"
 "time"
 auth "hoja.local/game-center-student-auth-candidate"
)
func TestStudentAttemptAssignment(t *testing.T){
 m,_,_,path,cfg,addr,ident,_:=newControlFixture(t,func(q controlRequest)testControlReply{return testControlReply{"rejected",json.RawMessage(`{}`),false}})
 room:=strings.Repeat("3",48)
 if e:=m.reserveStudent(Room{ID:room,Server:"s1",Game:boundGame,Seats:2},"match1",true);e!=nil{t.Fatal(e)}
 s,_,tokens:=registeredAdmissionFixture(t,m,room,boundGame,3,25)
 var bridge frozenStudentLobby
 pa:=preparationAuthority{m,func(p auth.Principal,r Room)bool{return bridge.fresh(r)}}
 h,l,e:=newStudentPhoneEndpointParts(s,&unifiedFixtureAuthority{},pa,m,admissionOrigin,time.Now);if e!=nil{t.Fatal(e)}
 bridge=frozenStudentLobby{m,l}
 call:=func(i int,op string,q map[string]any)(int,map[string]any){
  q["version"]=1;raw,_:=json.Marshal(q);r:=httptest.NewRequest("POST",admissionOrigin+"/candidate/v1/"+op,strings.NewReader(string(raw)));r.Header.Set("Origin",admissionOrigin);r.Header.Set("Content-Type","application/json");r.AddCookie(&http.Cookie{Name:"__Host-hoja-student",Value:tokens[i]})
  w:=httptest.NewRecorder();h.ServeHTTP(w,r);var v map[string]any;_ = json.Unmarshal(w.Body.Bytes(),&v);return w.Code,v
 }
 code,v:=call(0,"createRoom",map[string]any{"requestId":"create","gameId":"bubble","capacity":2});if code!=200{t.Fatal(code,v)}
 id:=v["room"].(map[string]any)["roomId"].(string)
 if code,_:=call(1,"joinRoom",map[string]any{"requestId":"join","roomId":id,"expectedRevision":1});code!=200{t.Fatal(code)}
 verify:=func(p auth.Principal,n int,name string)bool{
  for _,token:=range tokens{who,self,e:=s.Authenticate(token);if e==nil&&who==p&&self.Number==n&&self.Name==name{return true}};return false
 }
 if e=bridge.assign(room,id,2,verify);e==nil{t.Fatal("unready roster assigned")}
 for i:=0;i<2;i++{if code,_:=call(i,"ready",map[string]any{"requestId":"ready","roomId":id,"expectedRevision":i+2,"ready":true});code!=200{t.Fatal(code)}}
 if e=bridge.assign(room,id,4,func(auth.Principal,int,string)bool{return false});e==nil{t.Fatal("unverified assignment")}
 if e=bridge.assign(room,id,4,verify);e!=nil{t.Fatal(e)}
 a:=m.data.Rooms[room].StudentGate.Admission
 if len(a.Members)!=2||!hex48(a.Members[0].AttemptID)||a.Members[0].AttemptID==a.Members[1].AttemptID{t.Fatal("invalid assignment")}
 if e=bridge.assign(room,id,4,verify);e!=nil{t.Fatal("retry",e)}
 if !reflect.DeepEqual(a,m.data.Rooms[room].StudentGate.Admission){t.Fatal("changed allocation")}
 if c,v:=call(0,"getRoomPreparation",map[string]any{"roomId":id});c!=200||v["state"]!="denied"{t.Fatal("unprepared",c,v)}
 prior,session,digest:=strings.Repeat("4",48),strings.Repeat("5",48),strings.Repeat("6",64)
 if e=m.bindIntent(room,"s1",ident.Boot,prior,digest);e!=nil{t.Fatal(e)}
 if e=m.bindGame(room,"s1",ident.Boot,session,digest);e!=nil{t.Fatal(e)}
 if e=m.prepareStudentAdmission(room,4,"policy1",m.now().UnixMilli()+60000,true);e!=nil{t.Fatal(e)}
 for i:=0;i<2;i++{code,v:=call(i,"getRoomPreparation",map[string]any{"roomId":id});if code!=200||v["attemptId"]!=a.Members[i].AttemptID||v["state"]!="ready"{t.Fatal("own allocation",code,v)}
  if c,w:=call(i,"getAdmissionPreparation",map[string]any{"attemptId":a.Members[1-i].AttemptID});c!=200||w["state"]!="denied"{t.Fatal("foreign attempt")}
 }
 if c,_:=call(0,"getRoomPreparation",map[string]any{"roomId":id,"attemptId":"fake"});c!=400{t.Fatal("extra field")}
 m,e=openMain(path,cfg);if e!=nil{t.Fatal(e)};if e=m.discover("s1",addr);e!=nil{t.Fatal(e)}
 bridge.m=m;pa.m=m
 if e=bridge.assign(room,id,4,verify);e!=nil{t.Fatal("reopened assignment",e)}
 if !reflect.DeepEqual(a,m.data.Rooms[room].StudentGate.Admission){t.Fatal("restart changed allocation")}
 if e=s.Revoke(auth.Teacher{Scope:prepPrincipal("s1").Scope,Verified:true},"s1");e!=nil{t.Fatal(e)}
 if e=bridge.assign(room,id,4,verify);e==nil{t.Fatal("revoked roster")}
}
