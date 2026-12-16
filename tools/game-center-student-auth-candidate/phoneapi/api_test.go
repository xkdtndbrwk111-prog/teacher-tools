package phoneapi
import(
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
 "time"
 "errors"
 "path/filepath"
 auth "hoja.local/game-center-student-auth-candidate"
)
type fixtureAuthority struct{calls int; bad bool; ready bool; last Start; endCalls int}
func(a *fixtureAuthority)Context(p auth.Principal)(Context,error){b:=40;w:=int64(120000);s:=w+30000;return Context{CoinBalance:&b,Available:true,PolicyRevision:"p1",WarningAt:&w,StopAt:&s,Quotes:[]Quote{{"bubble","friends",1},{"bubble","solo",0}}},nil}
func(a *fixtureAuthority)Start(p auth.Principal,q Start)(Attempt,error){a.calls++;a.last=q;if !a.ready{return Attempt{State:"pending",AttemptID:q.AttemptID},nil};g:=&Grant{"grant-1","match-1",q.AttemptID,q.GameID,q.Mode,100000,120000,150000,"committed"};if a.bad{g.AttemptID="other"};return Attempt{State:"granted",Grant:g},nil}
func(a *fixtureAuthority)Lookup(p auth.Principal,id string)(Attempt,error){return Attempt{State:"pending",AttemptID:id},nil}
func(a *fixtureAuthority)Started(p auth.Principal,id,g string)error{if g!="grant-1"{return errors.New("bad grant")};return nil}
func(a *fixtureAuthority)EndHint(p auth.Principal,id,m,r string)(Attempt,error){a.endCalls++;return Attempt{State:"pending",AttemptID:id},nil}
func(a *fixtureAuthority)Settlement(p auth.Principal,id string)(Attempt,error){return Attempt{State:"pending",AttemptID:id},nil}
func fixture(t *testing.T)(*Server,*fixtureAuthority,map[string]string){
 t.Helper();now:=func()time.Time{return time.UnixMilli(1000)};a,e:=auth.Open(filepath.Join(t.TempDir(),"auth.json"),true,now);if e!=nil{t.Fatal(e)}
 tokens:=map[string]string{};rev:=strings.Repeat("a",64)
 for _,school:=range []string{"school1","school2"}{teacher:=auth.Teacher{Scope:auth.Scope{School:school,Class:"class1"},Verified:true};roster:=[]auth.Student{{ID:"s1",Name:"가상1",Number:1},{ID:"s2",Name:"가상2",Number:2}};if e=a.SetRoster(teacher,rev,roster);e!=nil{t.Fatal(e)}
 qr,e:=a.OpenRegistration(teacher,time.Minute);if e!=nil{t.Fatal(e)}
 for _,p:=range roster{token,revision,choices,e:=a.Begin(qr);if e!=nil{t.Fatal(e)};for _,c:=range choices{if c.Number==p.Number{if _,e=a.Confirm(token,c.SelectionID,revision,true);e!=nil{t.Fatal(e)};tokens[school+p.ID]=token}}}
 }
 fa:=&fixtureAuthority{};s:=New(func(r *http.Request)(auth.Principal,Self,error){p,x,e:=a.Authenticate(r.Header.Get("X-Fixture-Session"));return p,Self{x.Number,x.Name},e},fa,now);return s,fa,tokens
}
func call(s *Server,token,op,body string)(int,map[string]any){r:=httptest.NewRequest("POST","/candidate/v1/"+op,strings.NewReader(body));r.Header.Set("Content-Type","application/json");r.Header.Set("X-Fixture-Session",token);w:=httptest.NewRecorder();s.ServeHTTP(w,r);v:=map[string]any{};_ = json.Unmarshal(w.Body.Bytes(),&v);return w.Code,v}
func must(t *testing.T,s *Server,token,op,body string)map[string]any{t.Helper();code,v:=call(s,token,op,body);if code!=200{t.Fatalf("%s %d %v",op,code,v)};return v}
func roomOf(v map[string]any)map[string]any{return v["room"].(map[string]any)}
func enc(v any)string{b,_:=json.Marshal(v);return string(b)}
func create(t *testing.T,s *Server,token string)map[string]any{return roomOf(must(t,s,token,"createRoom",`{"version":1,"requestId":"c1","gameId":"bubble","capacity":2}`))}
func roomReq(id,req string,rev int,extra map[string]any)string{v:=map[string]any{"version":1,"roomId":id,"requestId":req,"expectedRevision":rev};for k,x:=range extra{v[k]=x};return enc(v)}
func TestActualRegistrationSessionAndContext(t *testing.T){s,_,tokens:=fixture(t);v:=must(t,s,tokens["school1s1"],"getContext",`{"version":1}`);if v["coinBalance"]!=float64(40)||v["self"].(map[string]any)["number"]!=float64(1)||v["available"]!=true{t.Fatal(v)};if c,_:=call(s,"bad","getContext",`{"version":1}`);c!=401{t.Fatal(c)}}
func TestClosedRequestSchema(t *testing.T){s,_,tokens:=fixture(t);for _,body:=range []string{`{"version":1,"studentId":"s2"}`,`{"version":1,"version":1}`,`{"version":2}`,`{"version":1} {}`}{if c,_:=call(s,tokens["school1s1"],"getContext",body);c!=400{t.Fatal(c,body)}}}
func TestNoAdminOrBoardRoute(t *testing.T){s,_,tokens:=fixture(t);if c,_:=call(s,tokens["school1s1"],"admin/snapshot",`{"version":1}`);c!=404{t.Fatal(c)}}
func TestRoomScopePrivacyAndReplay(t *testing.T){s,_,tokens:=fixture(t);x,y,z:=tokens["school1s1"],tokens["school1s2"],tokens["school2s1"];r:=create(t,s,x);id:=r["roomId"].(string);r2:=create(t,s,x);if r2["roomId"]!=id{t.Fatal(r2)}
 v:=must(t,s,y,"listRooms",`{"version":1,"gameId":"bubble","scope":"class"}`);if len(v["rooms"].([]any)[0].(map[string]any)["members"].([]any))!=0{t.Fatal(v)}
 v=must(t,s,z,"listRooms",`{"version":1,"gameId":"bubble","scope":"class"}`);if len(v["rooms"].([]any))!=0{t.Fatal(v)}
 if c,_:=call(s,z,"joinRoom",roomReq(id,"j1",1,nil));c!=409{t.Fatal(c)}
 if c,_:=call(s,x,"createRoom",`{"version":1,"requestId":"c1","gameId":"bubble","capacity":3}`);c!=409{t.Fatal(c)}
}
func TestRoomReadyRevisionAndOwnerLeave(t *testing.T){s,_,tokens:=fixture(t);x,y:=tokens["school1s1"],tokens["school1s2"];id:=create(t,s,x)["roomId"].(string)
 must(t,s,y,"joinRoom",roomReq(id,"j1",1,nil))
 if c,_:=call(s,x,"ready",roomReq(id,"r1",1,map[string]any{"ready":true}));c!=409{t.Fatal(c)}
 r:=roomOf(must(t,s,x,"ready",roomReq(id,"r1",2,map[string]any{"ready":true})));if r["members"].([]any)[0].(map[string]any)["ready"]!=true{t.Fatal(r)}
 must(t,s,x,"leaveRoom",roomReq(id,"l1",3,nil));if c,_:=call(s,y,"ready",roomReq(id,"r2",4,map[string]any{"ready":true}));c!=409{t.Fatal(c)}
}
func TestFriendsRequireFullReadyRoom(t *testing.T){s,a,tokens:=fixture(t);x,y:=tokens["school1s1"],tokens["school1s2"];id:=create(t,s,x)["roomId"].(string)
 request:=enc(map[string]any{"version":1,"requestId":"start1","attemptId":"attempt1","mode":"friends","gameId":"bubble","roomId":id})
 v:=must(t,s,x,"requestStart",request);if v["state"]!="denied"||a.calls!=0{t.Fatal(v)}
 must(t,s,y,"joinRoom",roomReq(id,"j1",1,nil));must(t,s,x,"ready",roomReq(id,"r1",2,map[string]any{"ready":true}));must(t,s,y,"ready",roomReq(id,"r2",3,map[string]any{"ready":true}))
 v=must(t,s,x,"requestStart",request);if v["state"]!="pending"||len(a.last.Members)!=2||a.last.RoomRevision!=4{t.Fatal(v,a.last)}
}
func TestStartRequiresAuthorityAndValidMatchingGrant(t *testing.T){s,a,tokens:=fixture(t);x:=tokens["school1s1"];req:=`{"version":1,"requestId":"start1","attemptId":"attempt1","gameId":"bubble","mode":"solo"}`
 if v:=must(t,s,x,"requestStart",req);v["state"]!="pending"{t.Fatal(v)}
 a.ready=true;a.bad=true;if v:=must(t,s,x,"requestStart",req);v["state"]!="pending"{t.Fatal(v)}
 a.bad=false;if v:=must(t,s,x,"requestStart",req);v["state"]!="granted"{t.Fatal(v)}
}
func TestStudentEndIsHintNotRefund(t *testing.T){s,a,tokens:=fixture(t);x:=tokens["school1s1"];v:=must(t,s,x,"reportEnd",`{"version":1,"attemptId":"attempt1","matchId":"match1","reason":"server-fault"}`);if v["state"]!="pending"||a.endCalls!=1{t.Fatal(v)}
 if c,_:=call(s,x,"reportEnd",`{"version":1,"attemptId":"attempt1","matchId":"match1","reason":"server-fault","refund":true}`);c!=400{t.Fatal(c)}
}
func TestSchoolScopeNotEnabledAndStartedAck(t *testing.T){s,_,tokens:=fixture(t);x:=tokens["school1s1"];if c,_:=call(s,x,"listRooms",`{"version":1,"gameId":"bubble","scope":"school"}`);c!=409{t.Fatal(c)}
 if v:=must(t,s,x,"started",`{"version":1,"attemptId":"attempt1","grantId":"grant-1"}`);v["ok"]!=true{t.Fatal(v)}
}

func TestLeaveResponseAndReplayPrivacy(t *testing.T){
 s,_,tokens:=fixture(t);x,y:=tokens["school1s1"],tokens["school1s2"];id:=create(t,s,x)["roomId"].(string)
 join:=roomReq(id,"join",1,nil);must(t,s,y,"joinRoom",join)
 ready:=roomReq(id,"ready",2,map[string]any{"ready":true});must(t,s,x,"ready",ready)
 leave:=roomReq(id,"leave",3,nil)
 for i:=0;i<2;i++{r:=roomOf(must(t,s,y,"leaveRoom",leave));if len(r["members"].([]any))!=0||r["memberCount"]!=float64(1){t.Fatal("leave leaked members",r)}}
 if c,_:=call(s,y,"joinRoom",join);c!=409{t.Fatal("former member replay",c)}
 if c,_:=call(s,x,"ready",ready);c!=409{t.Fatal("old peer replay",c)}
 r:=roomOf(must(t,s,x,"leaveRoom",roomReq(id,"owner-leave",4,nil)));if len(r["members"].([]any))!=0||r["state"]!="closed"{t.Fatal(r)}
}
