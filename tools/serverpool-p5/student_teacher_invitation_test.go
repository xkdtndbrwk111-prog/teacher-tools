package main
import(
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
 "time"
 auth "hoja.local/game-center-student-auth-candidate"
 api "hoja.local/game-center-student-auth-candidate/phoneapi"
 "hoja.local/game-center-student-auth-candidate/policy"
)
func TestUnifiedStudentPhoneTeacherOffer(t *testing.T){
 m:=&Main{};s,ad,tokens:=registeredAdmissionFixture(t,m,"fixture-room","bubble",7,12)
 n:=time.Now().UnixMilli()
 ps:=policy.New(func()int64{return n})
 f:=policy.Fence{Scope:auth.Scope{School:"school1",Class:"class1"},BoardID:"board1",PhoneBoot:"phone1",Epoch:1}
 if e:=ps.Bind(f,true);e!=nil{t.Fatal(e)}
 a:=studentTeacherInvitationAuthority{studentProjectionAuthority:studentProjectionAuthority{m:m,context:func(p auth.Principal)(api.Context,error){
  return ps.Context(p,strings.Repeat("a",64),nil),nil
 }},registration:s,policy:ps}
 h,e:=newStudentPhoneEndpoint(s,a,ad,m,admissionOrigin,func()time.Time{return time.UnixMilli(n)});if e!=nil{t.Fatal(e)}
 call:=func(op,body,token,origin string)*httptest.ResponseRecorder{
  r:=httptest.NewRequest("POST",admissionOrigin+"/candidate/v1/"+op,strings.NewReader(body));r.Header.Set("Origin",origin);r.Header.Set("Content-Type","application/json")
  if token!=""{r.AddCookie(&http.Cookie{Name:"__Host-hoja-student",Value:token})}
  w:=httptest.NewRecorder();h.ServeHTTP(w,r);return w
 }
 read:=func(token,want string)map[string]any{
  t.Helper();w:=call("getTeacherOffer",`{"version":1}`,token,admissionOrigin);var v map[string]any
  if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&v)!=nil||v["state"]!=want||w.Header().Get("Cache-Control")!="no-store"{t.Fatal(w.Code,w.Body.String())}
  if want=="none"&&len(v)!=3||want=="offered"&&len(v)!=8{t.Fatal("unexpected fields",v)}
  return v
 }
 read(tokens[0],"none")
 v:=policy.TeacherOffer{Fence:f,Sequence:1,OfferID:"offer1",MatchID:"matchTeacher",GameID:"bubble",RosterRevision:strings.Repeat("a",64),Members:[]string{"s1","s3"},IssuedAt:n,ValidUntil:n+10000,StartBy:n+15000,StopAt:n+120000}
 if e=ps.PublishTeacherOffer(v,true);e!=nil{t.Fatal(e)}
 got:=read(tokens[0],"offered");if got["offerId"]!=v.OfferID||got["matchId"]!=v.MatchID||got["gameId"]!=v.GameID{t.Fatal(got)}
 read(tokens[1],"none")
 w:=call("getContext",`{"version":1}`,tokens[0],admissionOrigin);var ctx api.Context
 if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&ctx)!=nil||ctx.Available||ctx.CoinBalance!=nil{t.Fatal("leisure unlocked",w.Code)}
 for _,body:=range []string{`{"version":1,"studentId":"s1"}`,`{"version":1,"version":1}`,`{"version":2}`,`{"version":1} {}`}{if w=call("getTeacherOffer",body,tokens[0],admissionOrigin);w.Code!=400{t.Fatal("bad input",w.Code)}}
 if w=call("getTeacherOffer",`{"version":1}`,"",admissionOrigin);w.Code!=401{t.Fatal("anonymous",w.Code)}
 if w=call("getTeacherOffer",`{"version":1}`,tokens[0],"https://wrong.test");w.Code!=403{t.Fatal("origin",w.Code)}
 // A visible invitation cannot create a launch grant.
 w=call("requestStart",`{"version":1,"requestId":"r1","attemptId":"a1","gameId":"bubble","mode":"teacher","offerId":"offer1"}`,tokens[0],admissionOrigin)
 if strings.Contains(w.Body.String(),`"granted"`){t.Fatal("offer granted")}
 n+=10000;read(tokens[0],"none")
 v.Sequence++;v.IssuedAt=n;v.ValidUntil=n+4000;if e=ps.PublishTeacherOffer(v,true);e!=nil{t.Fatal(e)}
 read(tokens[0],"offered")
 if e=s.Revoke(auth.Teacher{Scope:f.Scope,Verified:true},"s1");e!=nil{t.Fatal(e)}
 if w=call("getTeacherOffer",`{"version":1}`,tokens[0],admissionOrigin);w.Code!=401{t.Fatal("revoked",w.Code)}
}
