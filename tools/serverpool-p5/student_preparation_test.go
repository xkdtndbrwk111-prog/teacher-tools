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
func setupPreparation(t *testing.T)(*Main,string,Config,string,string){
 t.Helper()
 return setupPreparationControl(t,func(q controlRequest)testControlReply{return testControlReply{"rejected",json.RawMessage(`{}`),false}})
}
func setupPreparationControl(t *testing.T,reply testControlHandler)(*Main,string,Config,string,string){
 t.Helper()
 m,_,_,path,cfg,addr,ident,_:=newControlFixture(t,reply)
 room:=strings.Repeat("3",48)
 if e:=m.reserveStudent(Room{ID:room,Server:"s1",Game:boundGame,Seats:2},"match1",true);e!=nil{t.Fatal(e)}
 a:=scopedAdmission{School:"school1",Class:"class1",Members:[]scopedStudent{
  {StudentID:"s1",AttemptID:"a1",Number:3,Name:"가상",RequestID:strings.Repeat("a",48)},
  {StudentID:"s2",AttemptID:"a2",Number:25,Name:"가상",RequestID:strings.Repeat("b",48)},
 }}
 a.RosterDigest=scopedDigest(a.Members)
 if e:=m.configureScopedAdmission(room,a,true);e!=nil{t.Fatal(e)}
 prior,session,digest:=strings.Repeat("4",48),strings.Repeat("5",48),strings.Repeat("6",64)
 if e:=m.bindIntent(room,"s1",ident.Boot,prior,digest);e!=nil{t.Fatal(e)}
 if e:=m.bindGame(room,"s1",ident.Boot,session,digest);e!=nil{t.Fatal(e)}
 return m,path,cfg,addr,room
}
func prepPrincipal(id string)auth.Principal{return auth.Principal{Scope:auth.Scope{School:"school1",Class:"class1"},StudentID:id}}
func TestStudentPreparationDurableAndScoped(t *testing.T){
 m,path,cfg,addr,room:=setupPreparation(t);expires:=m.now().UnixMilli()+60000
 if m.prepareStudentAdmission(room,4,"policy1",expires,false)==nil{t.Fatal("unverified prepare")}
 if e:=m.prepareStudentAdmission(room,4,"policy1",expires,true);e!=nil{t.Fatal(e)}
 a:=preparationAuthority{m,func(auth.Principal,Room)bool{return true}}
 x,e:=a.lookup(prepPrincipal("s1"),"a1");if e!=nil||!hex48(x.AdmissionID)||x.MatchID!="match1"{t.Fatal("lookup",e)}
 y,e:=a.lookup(prepPrincipal("s2"),"a2");if e!=nil||y.AdmissionID==x.AdmissionID{t.Fatal("distinct admission",e)}
 if _,e=a.AdmissionFor(prepPrincipal("s2"),"a1",x.AdmissionID);e==nil{t.Fatal("other student")}
 z:=prepPrincipal("s1");z.Scope.School="other"
 if _,e=a.AdmissionFor(z,"a1",x.AdmissionID);e==nil{t.Fatal("other school")}
 if _,e=a.AdmissionFor(prepPrincipal("s1"),"a1",y.AdmissionID);e==nil{t.Fatal("wrong admission")}
 if e=m.prepareStudentAdmission(room,4,"policy1",expires,true);e!=nil{t.Fatal(e)}
 if e=m.prepareStudentAdmission(room,5,"policy1",expires,true);e==nil{t.Fatal("revision change")}
 if e=m.prepareStudentAdmission(room,4,"policy2",expires,true);e==nil{t.Fatal("policy change")}
 m,e=openMain(path,cfg);if e!=nil{t.Fatal(e)};a.m=m
 if _,e=a.lookup(prepPrincipal("s1"),"a1");e==nil{t.Fatal("host not rediscovered")}
 if e=m.discover("s1",addr);e!=nil{t.Fatal(e)}
 retry,e:=a.AdmissionFor(prepPrincipal("s1"),"a1",x.AdmissionID);if e!=nil||retry!=x{t.Fatal("recovery changed ID",e)}
 if m.data.Rooms[room].StudentGate.Payment!=nil{t.Fatal("preparation created payment")}
 if _,e=m.controlPrepare(room,json.RawMessage(`{"delayMs":0}`));e==nil{t.Fatal("unpaid host start")}
 a.fresh=func(auth.Principal,Room)bool{return false}
 if _,e=a.lookup(prepPrincipal("s1"),"a1");e==nil{t.Fatal("stale policy")}
}
func TestStudentPreparationCancelAndExpiry(t *testing.T){
 for _,kind:=range []string{"cancel","expire"}{t.Run(kind,func(t *testing.T){
  m,path,cfg,addr,room:=setupPreparation(t);expires:=m.now().UnixMilli()+60000
  if e:=m.prepareStudentAdmission(room,4,"policy1",expires,true);e!=nil{t.Fatal(e)}
  a:=preparationAuthority{m,func(auth.Principal,Room)bool{return true}}
  x,e:=a.lookup(prepPrincipal("s1"),"a1");if e!=nil{t.Fatal(e)}
  if kind=="cancel"{
   // Cancellation during freshness check must not return an old admission.
   a.fresh=func(auth.Principal,Room)bool{return m.cancelStudentPreparation(room,true)==nil}
   if _,e=a.lookup(prepPrincipal("s1"),"a1");e==nil{t.Fatal("cancel race")}
   if e=m.cancelStudentPreparation(room,true);e!=nil{t.Fatal(e)}
   m,e=openMain(path,cfg);if e!=nil{t.Fatal(e)};if e=m.discover("s1",addr);e!=nil{t.Fatal(e)};a.m=m
   if e=m.prepareStudentAdmission(room,4,"policy1",expires,true);e==nil{t.Fatal("cancelled preparation recreated")}
  }else{
   fake:=time.UnixMilli(expires);m.mu.Lock();m.now=func()time.Time{return fake};s:=m.sessions["s1"];s.Seen=expires;m.sessions["s1"]=s;m.mu.Unlock()
  }
  a.fresh=func(auth.Principal,Room)bool{return true}
  if _,e=a.AdmissionFor(prepPrincipal("s1"),"a1",x.AdmissionID);e==nil{t.Fatal("expired or cancelled")}
  p:=fixtureStudentPayment(m,room,"match1");p.RosterDigest=m.data.Rooms[room].StudentGate.Admission.RosterDigest
  if e=m.confirmStudentPayment(room,p,true);e==nil{t.Fatal("payment accepted")}
 })}
}
func TestStudentPreparationPaymentBinding(t *testing.T){
 m,_,_,_,room:=setupPreparation(t);expires:=m.now().UnixMilli()+60000
 if e:=m.prepareStudentAdmission(room,4,"policy1",expires,true);e!=nil{t.Fatal(e)}
 p:=fixtureStudentPayment(m,room,"match1");p.RosterDigest=m.data.Rooms[room].StudentGate.Admission.RosterDigest
 if m.confirmStudentPayment(room,p,true)==nil{t.Fatal("no consent or charge intent")}
 for _,x:=range []string{"1","2"}{if e:=m.recordStudentConsent(room,prepPrincipal("s"+x),"a"+x,"consent"+x,4,true);e!=nil{t.Fatal(e)}}
 intent,dispatch,e:=m.beginStudentCharge(room,4,"policy1",p.Fee,p.StopAt-30000,p.StopAt,p.StartBy,true);if e!=nil||!dispatch{t.Fatal("intent",e)};p.TxID=intent.TxID
 bad:=p;bad.PolicyRevision="policy2";if m.confirmStudentPayment(room,bad,true)==nil{t.Fatal("wrong policy")}
 bad=p;bad.StartBy=expires+1;bad.StopAt=bad.StartBy+30000;if m.confirmStudentPayment(room,bad,true)==nil{t.Fatal("outside preparation window")}
 if e:=m.confirmStudentPayment(room,p,true);e!=nil{t.Fatal(e)}
 if m.cancelStudentPreparation(room,true)==nil{t.Fatal("paid room silently cancelled")}
}

func TestStudentPreparationReadEndpoint(t *testing.T){
 m,_,_,_,room:=setupPreparation(t);expires:=m.now().UnixMilli()+60000
 if e:=m.prepareStudentAdmission(room,4,"policy1",expires,true);e!=nil{t.Fatal(e)}
 s,_,tokens:=registeredAdmissionFixture(t,m,room,boundGame,3,25)
 a:=preparationAuthority{m,func(auth.Principal,Room)bool{return true}}
 h,e:=newStudentPhoneEndpoint(s,&unifiedFixtureAuthority{},a,m,admissionOrigin,time.Now);if e!=nil{t.Fatal(e)}
 call:=func(token,body string)(int,map[string]any){
  r:=httptest.NewRequest("POST",admissionOrigin+"/candidate/v1/getAdmissionPreparation",strings.NewReader(body));r.Header.Set("Origin",admissionOrigin);r.Header.Set("Content-Type","application/json")
  if token!=""{r.AddCookie(&http.Cookie{Name:"__Host-hoja-student",Value:token})}
  w:=httptest.NewRecorder();h.ServeHTTP(w,r);var v map[string]any
  if json.Unmarshal(w.Body.Bytes(),&v)!=nil{t.Fatal("invalid response")};return w.Code,v
 }
 body:=`{"version":1,"attemptId":"a1"}`
 code,v:=call(tokens[0],body);if code!=200||v["state"]!="ready"||v["matchId"]!="match1"||v["attemptId"]!="a1"||len(v)!=7{t.Fatal("preparation read",code,v)}
 id,ok:=v["admissionId"].(string);if !ok||!hex48(id){t.Fatal("admission id")}
 code,v=call(tokens[0],body);if code!=200||v["admissionId"]!=id{t.Fatal("retry changed id")}
 code,v=call(tokens[1],body);if code!=200||v["state"]!="denied"||len(v)!=3{t.Fatal("foreign attempt",code,v)}
 for _,bad:=range []string{`{"version":1,"attemptId":"a1","studentId":"s1"}`,`{"version":1,"attemptId":"a1","attemptId":"a1"}`}{if c,_:=call(tokens[0],bad);c!=400{t.Fatal("bad schema",c)}}
 if c,_:=call("",body);c!=401{t.Fatal("missing session",c)}
 if e=s.Revoke(auth.Teacher{Scope:prepPrincipal("s1").Scope,Verified:true},"s1");e!=nil{t.Fatal(e)}
 if c,_:=call(tokens[0],body);c!=401{t.Fatal("revoked session",c)}
 if m.data.Rooms[room].StudentGate.Payment!=nil{t.Fatal("read charged coins")}
}
