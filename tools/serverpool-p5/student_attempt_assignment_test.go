package main
import(
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "strings"
 "reflect"
 "testing"
 "time"
 "hoja.local/game-center-student-auth-candidate/policy"
 api "hoja.local/game-center-student-auth-candidate/phoneapi"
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

func TestStudentFreshAuthority(t *testing.T){
 m,_,_,path,cfg,addr,ident,_:=newControlFixture(t,func(q controlRequest)testControlReply{
  if q.Action=="status"{raw,_:=json.Marshal(map[string]any{"hostBoot":strings.Repeat("a",48),"sessionId":strings.Repeat("5",48),"reservation":map[string]string{"reservationId":strings.Repeat("3",48),"setupDigest":strings.Repeat("6",64)},"phase":"waiting","round":1,"startAt":nil,"admissionOpen":true,"joined":2,"connected":2});return testControlReply{"ok",raw,false}}
  return testControlReply{"rejected",json.RawMessage(`{}`),false}
 })
 room:=strings.Repeat("3",48)
 if e:=m.reserveStudent(Room{ID:room,Server:"s1",Game:boundGame,Seats:2},"match1",true);e!=nil{t.Fatal(e)}
 s,_,tokens:=registeredAdmissionFixture(t,m,room,boundGame,25,3)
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
 for i:=0;i<2;i++{if code,_:=call(i,"ready",map[string]any{"requestId":"ready","roomId":id,"expectedRevision":i+2,"ready":true});code!=200{t.Fatal(code)}}
 now:=m.now().UnixMilli();clock:=now
 ps:=policy.New(func()int64{return clock})
 scope:=auth.Scope{School:"school1",Class:"class1"}
 fence:=policy.Fence{Scope:scope,BoardID:"board",PhoneBoot:"phone",Epoch:1}
 if e=ps.Bind(fence,true);e!=nil{t.Fatal(e)}
 snap:=policy.Snapshot{Fence:fence,Sequence:1,IssuedAt:now,ValidUntil:now+10000,RosterRevision:strings.Repeat("a",64),Available:true,Quotes:[]api.Quote{{GameID:"bubble",Mode:"friends",Coins:3}},WarningAt:now+20000,StopAt:now+50000}
 if e=ps.Publish(snap,true);e!=nil{t.Fatal(e)}
 bal:=40
 ctx:=ps.Context(auth.Principal{Scope:scope,StudentID:"s1"},snap.RosterRevision,&bal)
 authority:=&studentFreshAuthority{bridge:bridge,registration:s,policy:ps}
 if e=authority.assign(room,id,4);e!=nil{t.Fatal(e)}
 if e=authority.assign(room,id,4);e!=nil{t.Fatal("assignment retry",e)}
 prior,session,digest:=strings.Repeat("4",48),strings.Repeat("5",48),strings.Repeat("6",64)
 if e=m.bindIntent(room,"s1",ident.Boot,prior,digest);e!=nil{t.Fatal(e)}
 if e=m.bindGame(room,"s1",ident.Boot,session,digest);e!=nil{t.Fatal(e)}
 if e=m.prepareStudentAdmission(room,4,ctx.PolicyRevision,now+60000,true);e!=nil{t.Fatal(e)}
 r:=m.data.Rooms[room]
 plan:=studentStartPlan{Fee:3,WarningAt:snap.WarningAt,StopAt:snap.StopAt,StartBy:now+15000}
 if !authority.fresh(r,plan){t.Fatal("fresh authority denied")}
 bad:=plan;bad.Fee=0;if authority.fresh(r,bad){t.Fatal("changed fee")}
 bad=plan;bad.StopAt++;if authority.fresh(r,bad){t.Fatal("extended stop")}
 clock=now+10000;if authority.fresh(r,plan){t.Fatal("expired lease")}
 clock=now+10001;snap.Sequence=2;snap.IssuedAt=clock;snap.ValidUntil=clock+5000
 if e=ps.Publish(snap,true);e!=nil{t.Fatal(e)}
 if !authority.fresh(r,plan){t.Fatal("renewed policy denied")}
 // P5 restart with the same live lobby: exact durable proofs survive.
 before:=r.StudentGate.Admission
 if len(before.RegistrationProofs)!=2||!hex64(before.RegistrationRevision){t.Fatal("missing durable evidence")}
 for _,v:=range before.Members{ev,e:=s.RegistrationEvidence(auth.Principal{Scope:scope,StudentID:v.StudentID});if e!=nil||before.RegistrationProofs[v.StudentID]==ev.Generation{t.Fatal("raw generation stored")}}
 m,e=openMain(path,cfg);if e!=nil{t.Fatal(e)};if e=m.discover("s1",addr);e!=nil{t.Fatal(e)}
 bridge.m=m;r=m.data.Rooms[room]
 if !reflect.DeepEqual(before,r.StudentGate.Admission){t.Fatal("reopen changed evidence")}
 authority=&studentFreshAuthority{bridge:bridge,registration:s,policy:ps}
 if !authority.fresh(r,plan)||authority.assign(room,id,4)!=nil{t.Fatal("durable seal failed")}
 // A missing lobby or legacy/malformed allocation cannot authorize start.
 lostHandler,lostLobby,e:=newStudentPhoneEndpointParts(s,&unifiedFixtureAuthority{},preparationAuthority{m,func(auth.Principal,Room)bool{return true}},m,admissionOrigin,time.Now);if e!=nil{t.Fatal(e)}
 empty:=&studentFreshAuthority{bridge:frozenStudentLobby{m,lostLobby},registration:s,policy:ps}
 if empty.fresh(r,plan)||empty.assign(room,id,4)==nil{t.Fatal("missing lobby allowed")}
 if before.LobbyOwner!="s1"||!reflect.DeepEqual(before.LobbyOrder,[]string{"s1","s2"}){t.Fatal("lost owner or order")}
 clock=now+16000;if empty.restoreFrozen(room)==nil{t.Fatal("expired lease restored")};clock=now+16001;snap.Sequence=3;snap.IssuedAt=clock;snap.ValidUntil=clock+5000
 if e=ps.Publish(snap,true);e!=nil{t.Fatal(e)}
 plan.StartBy=now+19000
 if e=empty.restoreFrozen(room);e!=nil{t.Fatal("restore",e)}
 if e=empty.restoreFrozen(room);e!=nil||!empty.fresh(r,plan){t.Fatal("idempotent restore",e)}
 oldHandler:=h;h=lostHandler
 if code,v:=call(0,"listRooms",map[string]any{"gameId":"bubble","scope":"class"});code!=200||!v["rooms"].([]any)[0].(map[string]any)["owner"].(bool){t.Fatal("owner not restored",code,v)}
 if code,_:=call(1,"ready",map[string]any{"requestId":"alter","roomId":id,"expectedRevision":4,"ready":false});code!=409{t.Fatal("restored room mutable",code)}
 h=oldHandler
 if !reflect.DeepEqual(before,m.data.Rooms[room].StudentGate.Admission){t.Fatal("restore changed durable allocation")}
 for _,v:=range before.Members{if e=m.recordStudentConsent(room,auth.Principal{Scope:scope,StudentID:v.StudentID},v.AttemptID,"consent-"+v.StudentID,4,true);e!=nil{t.Fatal(e)}}
 // Existing durable charge intent must block any fresh restore; no debit port called.
 if _,dispatch,e:=m.beginStudentCharge(room,4,ctx.PolicyRevision,3,plan.WarningAt,plan.StopAt,plan.StartBy,true);e!=nil||!dispatch{t.Fatal("intent",e)}
 if empty.restoreFrozen(room)==nil{t.Fatal("charge intent restored")}
 // Simulate P5 and volatile phone endpoint loss after the debit dispatch
 // fence. Only a read of the original committed receipt is permitted.
 m,e=openMain(path,cfg);if e!=nil{t.Fatal(e)};if e=m.discover("s1",addr);e!=nil{t.Fatal(e)}
 bridge.m=m;authority.bridge=bridge
 _,lostChargeLobby,e:=newStudentPhoneEndpointParts(s,&unifiedFixtureAuthority{},preparationAuthority{m,func(auth.Principal,Room)bool{return true}},m,admissionOrigin,time.Now);if e!=nil{t.Fatal(e)}
 recovery:=&studentFreshAuthority{bridge:frozenStudentLobby{m,lostChargeLobby},registration:s,policy:ps}
 r=m.data.Rooms[room];charge:=*r.StudentGate.ChargeIntent;reads:=0
 receipt:=studentBoardCharge{State:"committed",MatchID:r.StudentGate.MatchID,TxID:charge.TxID,ReceiptID:"receipt1",RosterDigest:r.StudentGate.Admission.RosterDigest,PolicyRevision:ctx.PolicyRevision,Participants:2,Fee:3}
 read:=func(_ Room,c studentChargeIntent)(studentBoardCharge,error){reads++;if c!=charge{t.Fatal("changed charge")};return receipt,nil}
 wrong:=plan;wrong.Fee=0;if recovery.restoreCharged(room,wrong,read)==nil||reads!=0{t.Fatal("changed plan queried")}
 receipt.State="pending";if recovery.restoreCharged(room,plan,read)==nil||reads!=1||m.data.Rooms[room].StudentGate.Payment!=nil{t.Fatal("unknown debit accepted")}
 receipt.State="committed";receipt.TxID="wrong";if recovery.restoreCharged(room,plan,read)==nil||reads!=2{t.Fatal("foreign receipt accepted")}
 receipt.TxID=charge.TxID
 if e=recovery.restoreCharged(room,plan,read);e!=nil||reads!=3{t.Fatal("recover committed",e)}
 r=m.data.Rooms[room];if r.StudentGate.Payment==nil||r.StudentGate.Payment.TxID!=charge.TxID||!recovery.fresh(r,plan)||!reflect.DeepEqual(before,r.StudentGate.Admission){t.Fatal("changed recovered identity")}
 if e=recovery.restoreCharged(room,plan,read);e!=nil||reads!=4{t.Fatal("idempotent receipt recovery",e)}
 legacy:=cloneState(persisted{Rooms:map[string]Room{room:r}}).Rooms[room]
 legacy.StudentGate.Admission.RegistrationRevision="";legacy.StudentGate.Admission.RegistrationProofs=nil
 legacy.StudentGate.Admission.LobbyOwner="";legacy.StudentGate.Admission.LobbyOrder=nil
 if authority.fresh(legacy,plan){t.Fatal("legacy evidence allowed")}
 malformed:=cloneState(persisted{Rooms:map[string]Room{room:r}}).Rooms[room]
 delete(malformed.StudentGate.Admission.RegistrationProofs,"s1")
 if validScoped(malformed,*malformed.StudentGate.Admission)||authority.fresh(malformed,plan){t.Fatal("partial evidence allowed")}
 if e=bridge.assign(room,id,4,func(auth.Principal,int,string)bool{return true});e==nil{t.Fatal("legacy retry stripped evidence")}
 if e=s.Revoke(auth.Teacher{Scope:scope,Verified:true},"s1");e!=nil{t.Fatal(e)}
 if authority.fresh(r,plan)||recovery.restoreCharged(room,plan,read)==nil||reads!=4{t.Fatal("revoked seat accepted")}
 qr,e:=s.OpenRegistration(auth.Teacher{Scope:scope,Verified:true},time.Minute);if e!=nil{t.Fatal(e)}
 token,rev,choices,e:=s.Begin(qr);if e!=nil||len(choices)!=1{t.Fatal("registration",e)}
 if _,e=s.Confirm(token,choices[0].SelectionID,rev,true);e!=nil{t.Fatal(e)}
 if authority.fresh(r,plan)||authority.assign(room,id,4)==nil{t.Fatal("re-enrollment reused old seal")}
}

func TestStudentAttemptAssignmentPrebindClose(t *testing.T){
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
 if e=bridge.assignWithEvidence(room,id,4,verify,s.RegistrationEvidence);e!=nil{t.Fatal(e)}
 a:=m.data.Rooms[room].StudentGate.Admission
 if len(a.Members)!=2||!hex48(a.Members[0].AttemptID)||a.Members[0].AttemptID==a.Members[1].AttemptID{t.Fatal("invalid assignment")}
 if e=bridge.assignWithEvidence(room,id,4,verify,s.RegistrationEvidence);e!=nil{t.Fatal("retry",e)}
 if !reflect.DeepEqual(a,m.data.Rooms[room].StudentGate.Admission){t.Fatal("changed allocation")}
 if c,v:=call(0,"getRoomPreparation",map[string]any{"roomId":id});c!=200||v["state"]!="denied"{t.Fatal("unprepared",c,v)}
 if e=bridge.closePrebindCancelled(room);e==nil{t.Fatal("unverified close")}
 command:=studentPrebindCancel{CommandID:strings.Repeat("d",48),MatchID:"match1",RosterDigest:a.RosterDigest}
 if e=m.cancelBeforeBinding(room,command,func(Room,studentPrebindCancel)bool{return true});e!=nil{t.Fatal(e)}
 if e=bridge.closePrebindCancelled(room);e!=nil{t.Fatal(e)}
 if e=bridge.closePrebindCancelled(room);e!=nil{t.Fatal("idempotent close",e)}
 if c,v:=call(0,"listRooms",map[string]any{"gameId":"bubble","scope":"class"});c!=200||len(v["rooms"].([]any))!=0{t.Fatal("closed room leaked",c,v)}
 if c,_:=call(0,"ready",map[string]any{"requestId":"late","roomId":id,"expectedRevision":4,"ready":true});c==200{t.Fatal("old room reopened")}
 m,e=openMain(path,cfg);if e!=nil{t.Fatal(e)}
 if e=m.discover("s1",addr);e!=nil{t.Fatal(e)}
 h,l,e=newStudentPhoneEndpointParts(s,&unifiedFixtureAuthority{},preparationAuthority{m,func(auth.Principal,Room)bool{return true}},m,admissionOrigin,time.Now);if e!=nil{t.Fatal(e)}
 bridge=frozenStudentLobby{m,l}
 if e=bridge.closePrebindCancelled(room);e!=nil{t.Fatal("recover closed tombstone",e)}
 if c,v:=call(0,"createRoom",map[string]any{"requestId":"new-room","gameId":"bubble","capacity":2});c!=200||v["room"].(map[string]any)["roomId"]==id{t.Fatal("new room unavailable",c,v)}
 if c,_:=call(1,"joinRoom",map[string]any{"requestId":"late-join","roomId":id,"expectedRevision":5});c==200{t.Fatal("old tombstone join")}
 if e=m.bindIntent(room,"s1",ident.Boot,strings.Repeat("4",48),strings.Repeat("6",64));e==nil{t.Fatal("old host setup allowed")}
 if !cancelledBeforeBinding(m.data,m.data.Rooms[room])||len(m.data.Results)!=0||len(m.data.ControlReceipts)!=0{t.Fatal("fabricated result or control")}
}
