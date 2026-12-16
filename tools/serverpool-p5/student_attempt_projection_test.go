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
func TestStudentAttemptProjectionHTTP(t *testing.T){
 m,path,cfg,addr,room:=setupPreparationControl(t,func(q controlRequest)testControlReply{
  switch q.Action{
  case "scopedSeat":
   var qv struct{Number int};if json.Unmarshal(q.Payload,&qv)!=nil{return testControlReply{"rejected",json.RawMessage(`{}`),false}}
   id:="a";if qv.Number==25{id="b"}
   raw,_:=json.Marshal(map[string]any{"id":strings.Repeat(id,48),"sessionId":strings.Repeat("5",48),"playerToken":strings.Repeat(id,48),"number":qv.Number,"name":"가상","classId":"A"})
   return testControlReply{"ok",raw,false}
  case "status":
   raw,_:=json.Marshal(map[string]any{"hostBoot":strings.Repeat("a",48),"sessionId":strings.Repeat("5",48),"reservation":map[string]string{"reservationId":strings.Repeat("3",48),"setupDigest":strings.Repeat("6",64)},"phase":"waiting","round":1,"startAt":nil,"admissionOpen":true,"joined":2,"connected":2})
   return testControlReply{"ok",raw,false}
  case "prepare":return testControlReply{"ok",json.RawMessage(`{"round":1,"phase":"playing","startAt":null}`),false}
  case "resultAck":return testControlReply{"ok",json.RawMessage(`{"accepted":true}`),false}
  default:return testControlReply{"rejected",json.RawMessage(`{}`),false}
  }
 })
 now:=m.now().UnixMilli();if e:=m.prepareStudentAdmission(room,4,"policy1",now+60000,true);e!=nil{t.Fatal(e)}
 s,_,tokens:=registeredAdmissionFixture(t,m,room,boundGame,3,25)
 endpoint:=func()http.Handler{
  a:=studentProjectionAuthority{m:m,context:(&unifiedFixtureAuthority{}).Context}
  h,e:=newStudentPhoneEndpoint(s,a,preparationAuthority{m,func(auth.Principal,Room)bool{return true}},m,admissionOrigin,time.Now);if e!=nil{t.Fatal(e)};return h
 }
 h:=endpoint()
 pa:=preparationAuthority{m,func(auth.Principal,Room)bool{return true}}
 for i,x:=range []string{"1","2"}{g,e:=pa.lookup(prepPrincipal("s"+x),"a"+x);if e!=nil{t.Fatal(e)};raw,_:=json.Marshal(map[string]any{"version":1,"attemptId":"a"+x,"admissionId":g.AdmissionID});w:=callAdmission(h,tokens[i],string(raw),admissionOrigin,true);if w.Code!=200||!strings.Contains(w.Body.String(),`"state":"ready"`){t.Fatal("admission session mapping",w.Code)}}
 call:=func(i int,op,body string)(int,api.Attempt){
  r:=httptest.NewRequest("POST",admissionOrigin+"/candidate/v1/"+op,strings.NewReader(body));r.Header.Set("Origin",admissionOrigin);r.Header.Set("Content-Type","application/json");r.AddCookie(&http.Cookie{Name:"__Host-hoja-student",Value:tokens[i]})
  w:=httptest.NewRecorder();h.ServeHTTP(w,r);var v api.Attempt;_ = json.Unmarshal(w.Body.Bytes(),&v);return w.Code,v
 }
 read:=func(i int,attempt string)api.Attempt{code,v:=call(i,"getAttempt",`{"version":1,"attemptId":"`+attempt+`"}`);if code!=200{t.Fatal("lookup status",code)};return v}
 if v:=read(0,"a1");v.State!="pending"{t.Fatal("unpaid grant")}
 for _,x:=range []string{"1","2"}{if e:=m.recordStudentConsent(room,prepPrincipal("s"+x),"a"+x,"r"+x,4,true);e!=nil{t.Fatal(e)}}
 tx,ok,e:=m.beginStudentCharge(room,4,"policy1",3,now+20000,now+50000,now+10000,true);if e!=nil||!ok{t.Fatal(e)}
 if v:=read(0,"a1");v.State!="pending"{t.Fatal("intent grant")}
 l:=ledgerFixture{t.TempDir()};var init map[string]any;l.call(t,"init",map[string]any{"n":2,"fee":3,"matchId":"match1","txId":tx.TxID},&init)
 v:=l.proof(t,"charge",nil)
 pay:=fixtureStudentPayment(m,room,"match1");pay.TxID=v.TxID;pay.ReceiptID=v.ReceiptID;pay.RosterDigest=v.RosterDigest;pay.Fee=v.Fee;pay.PolicyRevision=v.PolicyRevision;pay.StartBy=tx.StartBy;pay.StopAt=tx.StopAt
 if e=m.confirmStudentPayment(room,pay,true);e!=nil{t.Fatal(e)}
 if v:=read(0,"a1");v.State!="pending"{t.Fatal("debit alone granted")}
 if _,e=m.controlPrepare(room,json.RawMessage(`{"delayMs":0}`));e!=nil{t.Fatal(e)}
 a,b:=read(0,"a1"),read(1,"a2")
 if a.Grant==nil||b.Grant==nil||a.Grant.GrantID==b.Grant.GrantID||a.Grant.MatchID!="match1"||a.Grant.GameID!="bubble"||a.Grant.Payment!="committed"{t.Fatal("projection")}
 if v:=read(1,"a1");v.State!="pending"{t.Fatal("foreign grant")}
 grantID:=a.Grant.GrantID
 outcome:=func(i int,match,grant string)(int,studentHostOutcome){
  raw,_:=json.Marshal(map[string]any{"version":1,"attemptId":"a1","matchId":match,"grantId":grant});r:=httptest.NewRequest("POST",admissionOrigin+"/candidate/v1/getHostOutcome",strings.NewReader(string(raw)));r.Header.Set("Origin",admissionOrigin);r.Header.Set("Content-Type","application/json");r.AddCookie(&http.Cookie{Name:"__Host-hoja-student",Value:tokens[i]});w:=httptest.NewRecorder();h.ServeHTTP(w,r);var v studentHostOutcome;_ = json.Unmarshal(w.Body.Bytes(),&v);return w.Code,v
 }
 if c,v:=outcome(0,"match1",grantID);c!=200||v.State!="pending"{t.Fatal("premature outcome",c,v)}
 if c,_:=call(0,"started",`{"version":1,"attemptId":"a1","grantId":"wrong"}`);c!=503{t.Fatal("bad started accepted",c)}
 if c,_:=call(0,"started",`{"version":1,"attemptId":"a1","grantId":"`+a.Grant.GrantID+`"}`);c!=200{t.Fatal("started",c)}
 if _,v:=call(0,"reportEnd",`{"version":1,"attemptId":"a1","matchId":"match1","reason":"normal"}`);v.State!="pending"{t.Fatal("client hint settled")}
 m,e=openMain(path,cfg);if e!=nil{t.Fatal(e)};h=endpoint()
 if v:=read(0,"a1");v.State!="pending"{t.Fatal("stale host grant")}
 if e=m.discover("s1",addr);e!=nil{t.Fatal(e)}
 if v:=read(0,"a1");v.Grant==nil||*v.Grant!=*a.Grant{t.Fatal("grant changed after restart")}
 putLedgerResult(t,m,room)
 if c,v:=outcome(0,"match1",grantID);c!=200||v.State!="confirmed"||v.Reason!="normal"||v.MatchID!="match1"||v.GrantID!=grantID{t.Fatal("verified outcome",c,v)}
 for _,q:=range []struct{i int;match,grant string}{{1,"match1",grantID},{0,"other",grantID},{0,"match1",strings.Repeat("9",64)}}{if c,v:=outcome(q.i,q.match,q.grant);c!=200||v.State!="pending"||v.MatchID!=""||v.GrantID!=""{t.Fatal("foreign outcome",c,v)}}
 if v:=read(0,"a1");v.State!="pending"{t.Fatal("unsettled result grant")}
 settler:=&studentMatchSettler{m:m,settle:func(_ Room,i studentSettlementIntent)(studentBoardCharge,error){
  v:=l.proof(t,"settle",map[string]any{"outcome":i.Outcome})
  return studentBoardCharge{State:v.State,MatchID:v.MatchID,TxID:v.TxID,ReceiptID:v.ReceiptID,RosterDigest:v.RosterDigest,PolicyRevision:v.PolicyRevision,Participants:v.Participants,Fee:v.Fee},nil
 }}
 if v,e:=settler.advance(room);e!=nil||v!="settled"{t.Fatal(v,e)}
 a,b=read(0,"a1"),read(1,"a2")
 if a.Receipt==nil||b.Receipt==nil||a.Receipt.ReceiptID!=b.Receipt.ReceiptID||a.Receipt.AttemptID==b.Receipt.AttemptID||a.Receipt.Status!="settled"{t.Fatal("terminal projection")}
 if v:=read(1,"a1");v.State!="pending"{t.Fatal("foreign receipt")}
 if e=s.Revoke(auth.Teacher{Scope:prepPrincipal("s1").Scope,Verified:true},"s1");e!=nil{t.Fatal(e)}
 if c,_:=call(0,"getAttempt",`{"version":1,"attemptId":"a1"}`);c!=401{t.Fatal("revoked read",c)}
 if c,_:=outcome(0,"match1",grantID);c!=401{t.Fatal("revoked outcome",c)}
 l.balance(t,2,37,37,2,0)
}
