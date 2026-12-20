package main

import (
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
 "time"
 auth "hoja.local/game-center-student-auth-candidate"
)

func fencedRequest(token,op,body string,scope ...string)*http.Request{
 r:=httptest.NewRequest("POST",admissionOrigin+"/candidate/v1/"+op,strings.NewReader(body))
 r.Header.Set("Origin",admissionOrigin)
 r.Header.Set("Content-Type","application/json")
 r.AddCookie(&http.Cookie{Name:"__Host-hoja-student",Value:token})
 for _,s:=range scope{r.Header.Add(recoveryScopeHeader,s)}
 return r
}
func TestStudentGenerationFencedEndpoint(t *testing.T){
 m:=&Main{}
 s,_,tokens:=registeredAdmissionFixture(t,m,"fixture-room","bubble",7,12)
 a:=&unifiedFixtureAuthority{}
 h,_,e:=newFencedStudentPhoneEndpointParts(s,a,fixtureAdmissionAuthority{map[auth.Principal]admissionGrant{}},m,admissionOrigin,time.Now);if e!=nil{t.Fatal(e)}
 call:=func(token,op,body string,scope ...string)*httptest.ResponseRecorder{w:=httptest.NewRecorder();h.ServeHTTP(w,fencedRequest(token,op,body,scope...));return w}
 getScope:=func(token string)string{w:=call(token,"getRecoveryScope",`{"version":1}`);var b struct{Scope string};if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&b)!=nil||!hex64(b.Scope){t.Fatal("scope discovery",w.Code)};return b.Scope}
 first,other:=getScope(tokens[0]),getScope(tokens[1]);if first==other{t.Fatal("aliased scope")}
 for _,op:=range []string{"bootstrap","getContext","listRooms","createRoom","requestStart","admission","reportEnd","getHostOutcome"}{
  for _,headers:=range [][]string{nil,{first,first},{other},{"invalid"}}{
   if w:=call(tokens[0],op,`{"version":1}`,headers...);w.Code!=401{t.Fatal("unbound/cross-document/malformed",op,w.Code)}
  }
 }
 if a.calls!=0{t.Fatal("unfenced authority")}
 if w:=call(tokens[0],"getContext",`{"version":1}`,first);w.Code!=200{t.Fatal("bound context",w.Code)}
 if w:=call(tokens[1],"getContext",`{"version":1}`,other);w.Code!=200{t.Fatal("other context",w.Code)}
 teacher:=auth.Teacher{Scope:auth.Scope{School:"school1",Class:"class1"},Verified:true}
 if e=s.Revoke(teacher,"s1");e!=nil{t.Fatal(e)}
 if w:=call(tokens[0],"getContext",`{"version":1}`,first);w.Code!=401{t.Fatal("old cookie after revoke",w.Code)}
 qr,e:=s.OpenRegistration(teacher,time.Minute);if e!=nil{t.Fatal(e)}
 newToken,revision,choices,e:=s.Begin(qr);if e!=nil{t.Fatal(e)}
 var pick string;for _,c:=range choices{if c.Number==7{pick=c.SelectionID}}
 if pick==""{t.Fatal("expected reopened seat")}
 if _,e=s.Confirm(newToken,pick,revision,true);e!=nil{t.Fatal(e)}
 fresh:=getScope(newToken);if fresh==first||fresh==other{t.Fatal("did not rotate")}
 for _,op:=range []string{"getRecoveryScope","bootstrap","getContext","listRooms","createRoom","requestStart","admission","started","reportEnd","getHostOutcome","getSettlement"}{
  if w:=call(newToken,op,`{"version":1}`,first);w.Code!=401{t.Fatal("stale document/new cookie",op,w.Code)}
  if w:=call(tokens[1],op,`{"version":1}`,first);w.Code!=401{t.Fatal("stale document/other cookie",op,w.Code)}
 }
 if a.calls!=2{t.Fatal("stale context reached authority")}
 if w:=call(newToken,"getContext",`{"version":1}`,fresh);w.Code!=200||a.calls!=3{t.Fatal("new document",w.Code)}
 if w:=call(fresh,"getContext",`{"version":1}`,fresh);w.Code!=401{t.Fatal("scope became bearer",w.Code)}
 t.Log("GENERATION_FENCE_COOKIE_REPLACEMENT_PASS stale/missing/duplicate/malformed scope rejected; current cookie and new document scope accepted")
}
func TestStudentGenerationFenceRevocationLinearization(t *testing.T){
 s,_,tokens:=registeredAdmissionFixture(t,&Main{},"fixture-room","bubble",7,12)
 scope,e:=s.RecoveryScope(tokens[0]);if e!=nil{t.Fatal(e)}
 entered,release,done,revoked:=make(chan struct{}),make(chan struct{}),make(chan int,1),make(chan error,1)
 next:=http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  close(entered);<-release
  if _,_,e:=s.Authenticate(tokens[0]);e!=nil{w.WriteHeader(409);return}
  w.WriteHeader(200)
 })
 h:=fenceStudentPhoneEndpoint(s,next,admissionOrigin)
 go func(){w:=httptest.NewRecorder();h.ServeHTTP(w,fencedRequest(tokens[0],"createRoom",`{"version":1}`,scope));done<-w.Code}()
 select{case <-entered:case <-time.After(time.Second):t.Fatal("did not enter old-generation request")}
 started:=make(chan struct{})
 go func(){close(started);revoked<-s.Revoke(auth.Teacher{Scope:auth.Scope{School:"school1",Class:"class1"},Verified:true},"s1")}()
 <-started
 select{case err:=<-revoked:close(release);t.Fatal("revoked during synchronous request",err);case <-time.After(50*time.Millisecond):}
 close(release)
 select{case code:=<-done:if code!=200{t.Fatal("old request before revocation",code)};case <-time.After(time.Second):t.Fatal("request deadlock")}
 select{case e:=<-revoked:if e!=nil{t.Fatal(e)};case <-time.After(time.Second):t.Fatal("revocation deadlock")}
 w:=httptest.NewRecorder();h.ServeHTTP(w,fencedRequest(tokens[0],"createRoom",`{"version":1}`,scope));if w.Code!=401{t.Fatal("revoked request entered mutation",w.Code)}
 t.Log("GENERATION_FENCE_SYNCHRONOUS_REVOCATION_PASS in-flight accepted callback finishes before revoke and later attempts fail closed")
}
