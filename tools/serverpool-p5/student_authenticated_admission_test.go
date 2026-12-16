package main

import (
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "path/filepath"
 "strings"
 "testing"
 "time"
 auth "hoja.local/game-center-student-auth-candidate"
)
type fixtureAdmissionAuthority struct{ entries map[auth.Principal]admissionGrant }
func(f fixtureAdmissionAuthority)AdmissionFor(p auth.Principal,attempt,id string)(admissionGrant,error){
 v,ok:=f.entries[p];if !ok||v.AttemptID!=attempt||v.AdmissionID!=id{return admissionGrant{},http.ErrNoCookie};return v,nil
}
func registeredAdmissionFixture(t *testing.T,m *Main,room,game string,n1,n2 int)(*auth.Service,fixtureAdmissionAuthority,[]string){
 t.Helper();s,e:=auth.Open(filepath.Join(t.TempDir(),"registered.json"),true,time.Now);if e!=nil{t.Fatal(e)}
 scope:=auth.Scope{School:"school1",Class:"class1"};teacher:=auth.Teacher{Scope:scope,Verified:true}
 if e=s.SetRoster(teacher,strings.Repeat("a",64),[]auth.Student{{ID:"s1",Number:n1,Name:"가상"},{ID:"s2",Number:n2,Name:"가상"}});e!=nil{t.Fatal(e)}
 qr,e:=s.OpenRegistration(teacher,time.Minute);if e!=nil{t.Fatal(e)}
 tokens:=[]string{};a:=fixtureAdmissionAuthority{map[auth.Principal]admissionGrant{}}
 for i,n:=range []int{n1,n2}{
  token,rev,choices,e:=s.Begin(qr);if e!=nil{t.Fatal(e)}
  chosen:="";for _,c:=range choices{if c.Number==n{chosen=c.SelectionID}}
  if chosen==""{t.Fatal("choice missing")}
  if _,e=s.Confirm(token,chosen,rev,true);e!=nil{t.Fatal(e)}
  p,_,e:=s.Authenticate(token);if e!=nil{t.Fatal(e)}
  k:=string(rune('1'+i));a.entries[p]=admissionGrant{RoomID:room,AttemptID:"a"+k,AdmissionID:"ad"+k,MatchID:"match1",GameID:game,ExpiresAt:time.Now().Add(time.Minute).UnixMilli()}
  tokens=append(tokens,token)
 }
 return s,a,tokens
}
const admissionOrigin="https://phone.test"
func callAdmission(h http.Handler,token,body,origin string,secure bool)*httptest.ResponseRecorder{
 scheme:="https";if !secure{scheme="http"}
 r:=httptest.NewRequest("POST",scheme+"://phone.test/candidate/v1/admission",strings.NewReader(body));r.Header.Set("Origin",origin);r.Header.Set("Content-Type","application/json");if token!=""{r.AddCookie(&http.Cookie{Name:"__Host-hoja-student",Value:token})}
 w:=httptest.NewRecorder();h.ServeHTTP(w,r);return w
}
func admissionBody(i string)string{return `{"version":1,"attemptId":"a`+i+`","admissionId":"ad`+i+`"}`}
func checkRegisteredAdmission(t *testing.T,m *Main,room,game string,n1,n2 int)[]scopedSeatReply{
 t.Helper();s,a,tokens:=registeredAdmissionFixture(t,m,room,game,n1,n2)
 h,e:=newStudentPhoneEndpoint(s,&unifiedFixtureAuthority{},a,m,admissionOrigin,time.Now);if e!=nil{t.Fatal(e)}
 for _,x:=range []struct{token,body,origin string;secure bool;status int}{
  {"",admissionBody("1"),admissionOrigin,true,401},
  {tokens[0],admissionBody("2"),admissionOrigin,true,403},
  {tokens[0],admissionBody("1"),"https://wrong.test",true,403},
  {tokens[0],admissionBody("1"),admissionOrigin,false,403},
  {tokens[0],`{"version":1,"attemptId":"a1","admissionId":"ad1","number":3}`,admissionOrigin,true,400},
  {tokens[0],`{"version":1,"attemptId":"a1","attemptId":"a1","admissionId":"ad1"}`,admissionOrigin,true,400},
 }{w:=callAdmission(h,x.token,x.body,x.origin,x.secure);if w.Code!=x.status{t.Fatalf("denial %d want %d",w.Code,x.status)}}
 out:=[]scopedSeatReply{}
 for i,n:=range []int{n1,n2}{
  k:=string(rune('1'+i));w:=callAdmission(h,tokens[i],admissionBody(k),admissionOrigin,true)
  if w.Code!=200||w.Header().Get("Cache-Control")!="no-store"{t.Fatalf("admission %d",w.Code)}
  var v struct{Version int; State,AttemptID,AdmissionID,MatchID,SessionID,PlayerToken string}
  if json.Unmarshal(w.Body.Bytes(),&v)!=nil||v.Version!=1||v.State!="ready"||v.AttemptID!="a"+k||v.AdmissionID!="ad"+k||v.MatchID!="match1"||!hex48(v.SessionID)||!hex48(v.PlayerToken){t.Fatal("invalid handoff")}
  retry:=callAdmission(h,tokens[i],admissionBody(k),admissionOrigin,true);if retry.Code!=200||retry.Body.String()!=w.Body.String(){t.Fatal("admission retry mismatch")}
  out=append(out,scopedSeatReply{Number:n,Name:"가상",SessionID:v.SessionID,PlayerToken:v.PlayerToken})
 }
 if out[0].PlayerToken==out[1].PlayerToken{t.Fatal("shared credential")}
 if e=s.Revoke(auth.Teacher{Scope:auth.Scope{School:"school1",Class:"class1"},Verified:true},"s1");e!=nil{t.Fatal(e)}
 if w:=callAdmission(h,tokens[0],admissionBody("1"),admissionOrigin,true);w.Code!=401{t.Fatal("revoked registration still admitted")}
 return out
}
