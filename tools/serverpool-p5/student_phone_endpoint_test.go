package main

import (
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
 "time"
 auth "hoja.local/game-center-student-auth-candidate"
 api "hoja.local/game-center-student-auth-candidate/phoneapi"
)
type unifiedFixtureAuthority struct{api.Authority; calls int}
func(a *unifiedFixtureAuthority)Context(p auth.Principal)(api.Context,error){
 a.calls++;b:=40;w:=time.Now().Add(time.Minute).UnixMilli();stop:=w+30000
 return api.Context{CoinBalance:&b,Available:true,PolicyRevision:"fixture",WarningAt:&w,StopAt:&stop,Quotes:[]api.Quote{{GameID:"bubble",Mode:"friends",Coins:2}}},nil
}
func TestUnifiedStudentPhoneBoundary(t *testing.T){
 m:=&Main{}
 s,_,tokens:=registeredAdmissionFixture(t,m,"fixture-room","bubble",7,12)
 a:=&unifiedFixtureAuthority{}
 h,e:=newStudentPhoneEndpoint(s,a,fixtureAdmissionAuthority{map[auth.Principal]admissionGrant{}},m,admissionOrigin,time.Now);if e!=nil{t.Fatal(e)}
 call:=func(op,body,token string,edit func(*http.Request))*httptest.ResponseRecorder{
  r:=httptest.NewRequest("POST",admissionOrigin+"/candidate/v1/"+op,strings.NewReader(body));r.Header.Set("Origin",admissionOrigin);r.Header.Set("Content-Type","application/json")
  if token!=""{r.AddCookie(&http.Cookie{Name:"__Host-hoja-student",Value:token})};if edit!=nil{edit(r)}
  w:=httptest.NewRecorder();h.ServeHTTP(w,r);return w
 }
 w:=call("getContext",`{"version":1}`,tokens[0],nil);var c api.Context
 if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&c)!=nil||c.Self.Number!=7||c.CoinBalance==nil||*c.CoinBalance!=40||w.Header().Get("Cache-Control")!="no-store"{t.Fatal("context",w.Code)}
 w=call("getContext",`{"version":1}`,tokens[1],nil);if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&c)!=nil||c.Self.Number!=12{t.Fatal("second identity",w.Code)}
 for _,edit:=range []func(*http.Request){
  func(r *http.Request){r.Header.Set("Origin","https://wrong.test")},
  func(r *http.Request){r.Header.Add("Origin",admissionOrigin)},
  func(r *http.Request){r.TLS=nil},
  func(r *http.Request){r.Header.Set("X-Forwarded-Host","phone.test")},
  func(r *http.Request){r.Header.Set("Authorization","not-allowed")},
  func(r *http.Request){r.Header.Set("Sec-Fetch-Site","cross-site")},
 }{for _,op:=range []string{"getContext","admission","bootstrap","getRecoveryScope"}{if w=call(op,`{"version":1}`,tokens[0],edit);w.Code!=403{t.Fatal("boundary",op,w.Code)}}}
 if a.calls!=2{t.Fatal("unauthorized context reached authority")}
 if w=call("admission",admissionBody("1"),tokens[0],nil);w.Code!=403{t.Fatal("missing admission authority",w.Code)}
 for i,token:=range tokens{
  w=call("bootstrap",`{"version":1}`,token,nil)
  var v struct{Version int;Registration string;ServerNowMs int64;Self api.Self}
  if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&v)!=nil||v.Version!=1||v.Registration!="registered"||v.ServerNowMs<=0||v.Self.Number!=[]int{7,12}[i]||w.Header().Get("Cache-Control")!="no-store"{t.Fatal("bootstrap",i,w.Code)}
 }

 var scopeA string
 for i,token:=range tokens{
  w=call("getRecoveryScope",`{"version":1}`,token,nil)
  var body map[string]json.RawMessage
  var scope string;var version int
  if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&body)!=nil||len(body)!=2||json.Unmarshal(body["scope"],&scope)!=nil||json.Unmarshal(body["version"],&version)!=nil||version!=1||!hex64(scope)||scope==token||w.Header().Get("Cache-Control")!="no-store"{t.Fatal("recovery scope shape",i,w.Code)}
  if i==0{scopeA=scope}else if scopeA==scope{t.Fatal("cross-student namespace alias")}
  if w=call("getRecoveryScope",`{"version":1}`,scope,nil);w.Code!=401{t.Fatal("non-bearer scope authenticated",w.Code)}
  if w=call("getRecoveryScope",`{"version":1}`,token,nil);w.Code!=200||!strings.Contains(w.Body.String(),scope){t.Fatal("unstable scope",w.Code)}
 }
 if w=call("getRecoveryScope",`{"version":1}`,"",nil);w.Code!=401{t.Fatal("missing recovery session",w.Code)}
 if w=call("getRecoveryScope",`{"version":1}`,tokens[0],func(r *http.Request){r.AddCookie(&http.Cookie{Name:"__Host-hoja-student",Value:tokens[1]})});w.Code!=401{t.Fatal("duplicate recovery session",w.Code)}
 for _,raw:=range []string{`{"version":1,"scope":"foreign"}`,`{"version":1,"studentId":"s2"}`,`{"version":1,"version":1}`,`{"version":2}`,`{}`}{if w=call("getRecoveryScope",raw,tokens[0],nil);w.Code!=400{t.Fatal("invalid scope request accepted",w.Code)}}
 for _,raw:=range []string{`{"version":1,"studentId":"s2"}`,`{"version":1,"version":1}`,`{"version":2}`,`{}`}{if w=call("bootstrap",raw,tokens[0],nil);w.Code!=400{t.Fatal("invalid bootstrap accepted",w.Code)}}
 if w=call("bootstrap",`{"version":1}`,"",nil);w.Code!=401{t.Fatal("missing bootstrap session",w.Code)}
 for _,op:=range []string{"admin/snapshot","registrationConfirm","events"}{if w=call(op,`{"version":1}`,tokens[0],nil);w.Code!=404{t.Fatal("unapproved route",op,w.Code)}}
 if e=s.Revoke(auth.Teacher{Scope:auth.Scope{School:"school1",Class:"class1"},Verified:true},"s1");e!=nil{t.Fatal(e)}
 for _,op:=range []string{"getContext","admission","bootstrap","getRecoveryScope"}{if w=call(op,`{"version":1}`,tokens[0],nil);w.Code!=401{t.Fatal("revocation",op,w.Code)}}
 if a.calls!=2{t.Fatal("revoked authority")}
}
