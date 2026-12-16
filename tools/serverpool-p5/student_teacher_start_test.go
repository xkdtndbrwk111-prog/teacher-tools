package main

import(
 "bytes"
 "encoding/json"
 "strings"
 "sync/atomic"
 "testing"
 auth "hoja.local/game-center-student-auth-candidate"
 "hoja.local/game-center-student-auth-candidate/policy"
)
func TestStudentPreparationTeacherStart(t *testing.T){
 for _,name:=range []string{"normal","lost-prepare","fault","cancel"}{lost:=name=="lost-prepare";t.Run(name,func(t *testing.T){
  var connected,prepares,acks atomic.Int32;connected.Store(1)
  room:=strings.Repeat("3",48);session,digest:=strings.Repeat("5",48),strings.Repeat("6",64)
  m,_,_,path,cfg,addr,ident,_:=newControlFixture(t,func(q controlRequest)testControlReply{
   if q.Action=="status"{raw,_:=json.Marshal(map[string]any{"hostBoot":strings.Repeat("a",48),"sessionId":session,"reservation":map[string]string{"reservationId":room,"setupDigest":digest},"phase":"waiting","round":1,"startAt":nil,"admissionOpen":true,"joined":2,"connected":connected.Load()});return testControlReply{"ok",raw,false}}
   if q.Action=="prepare"{prepares.Add(1);return testControlReply{"ok",json.RawMessage(`{"round":1,"phase":"playing","startAt":null}`),lost}}
   if q.Action=="resultAck"{return testControlReply{"ok",json.RawMessage(`{"accepted":true}`),acks.Add(1)==1}}
   return testControlReply{"rejected",json.RawMessage("{}"),false}
  })
  reg,_,_:=registeredAdmissionFixture(t,m,room,"bubble",7,12)
  ps:=policy.New(func()int64{return m.now().UnixMilli()});f:=policy.Fence{Scope:auth.Scope{School:"school1",Class:"class1"},BoardID:"board1",PhoneBoot:"phone1",Epoch:1}
  if e:=ps.Bind(f,true);e!=nil{t.Fatal(e)}
  n:=m.now().UnixMilli();v:=policy.TeacherOffer{Fence:f,Sequence:1,OfferID:"offer1",MatchID:"teacher1",GameID:"bubble",RosterRevision:strings.Repeat("a",64),Members:[]string{"s1","s2"},IssuedAt:n,ValidUntil:n+25000,StartBy:n+60000,StopAt:n+120000}
  if e:=ps.PublishTeacherOffer(v,true);e!=nil{t.Fatal(e)}
  a:=studentTeacherInvitationAuthority{studentProjectionAuthority:studentProjectionAuthority{m:m},registration:reg,policy:ps}
  if e:=a.reserveTeacherOffer(Room{ID:room,Server:"s1",Game:boundGame,Seats:2},f,v.OfferID);e!=nil{t.Fatal(e)}
  if e:=m.bindIntent(room,"s1",ident.Boot,strings.Repeat("4",48),digest);e!=nil{t.Fatal(e)}
  if e:=m.bindGame(room,"s1",ident.Boot,session,digest);e!=nil{t.Fatal(e)}
  if e:=a.prepareTeacherOffer(room);e!=nil{t.Fatal(e)}
  pa:=preparationAuthority{m,func(_ auth.Principal,r Room)bool{return a.teacherFresh(r)}}
  g1,e:=a.TeacherPreparation(prepPrincipal("s1"),v.OfferID);if e!=nil{t.Fatal(e)}
  r:=m.data.Rooms[room]
  p:=teacherStartApproval{CommandID:strings.Repeat("7",48),EvidenceDigest:strings.Repeat("8",64),OfferDigest:r.StudentGate.Teacher.OfferDigest,HostBoot:r.ServerBoot,HostEpoch:r.ServerEpoch,SessionID:session,SetupDigest:digest,IssuedAt:n,DispatchUntil:n+15000}
  verify:=func(_ Room,q teacherStartApproval)bool{return q==p}
  if _,e=a.startTeacherOffer(room,p,verify);e==nil{t.Fatal("before seat evidence")}
  // Contract-only signed mapping fixture, no bearer retained.
  for _,id:=range []string{"s1","s2"}{
   q:=prepPrincipal(id);g,e:=a.TeacherPreparation(q,v.OfferID);if e!=nil{t.Fatal(e)}
   ev,e:=reg.RegistrationEvidence(q);if e!=nil{t.Fatal(e)}
   if e=pa.recordAdmissionSession(q,g,scopedSeatReply{SessionID:session,Number:ev.Self.Number,Name:ev.Self.Name});e!=nil{t.Fatal(e)}
  }
  if _,e=a.startTeacherOffer(room,p,verify);e==nil||prepares.Load()!=0{t.Fatal("not all connected")}
  connected.Store(2)
  if _,e=a.startTeacherOffer(room,p,nil);e==nil{t.Fatal("missing teacher verification")}
  if _,e=m.controlPrepare(room,json.RawMessage(`{"delayMs":0}`));e==nil{t.Fatal("legacy direct start")}
  if x:=m.projectStudentAttempt(prepPrincipal("s1"),g1.AttemptID);x.State!="pending"{t.Fatal("early grant")}
  if name=="cancel"{
   r=m.data.Rooms[room];proof:=teacherAbortProof{EvidenceID:"cancel-proof",EvidenceDigest:strings.Repeat("c",64),OfferDigest:r.StudentGate.Teacher.OfferDigest,MatchID:v.MatchID,HostBoot:r.ServerBoot,HostEpoch:r.ServerEpoch,SessionID:session,SetupDigest:digest,Outcome:"confirmed-not-started"}
   if e=m.confirmTeacherAbort(room,proof,func(Room,teacherAbortProof)bool{return false});e==nil{t.Fatal("unverified cancel")}
   if e=m.confirmTeacherAbort(room,proof,func(_ Room,x teacherAbortProof)bool{return x==proof});e!=nil{t.Fatal(e)}
   if _,e=a.startTeacherOffer(room,p,verify);e==nil||prepares.Load()!=0{t.Fatal("cancelled start")}
   if z:=m.projectStudentAttempt(prepPrincipal("s1"),g1.AttemptID);z.Receipt==nil||z.Receipt.Status!="not-charged"{t.Fatal("cancel receipt",z)}
   if m.eligibleLocked("s1"){t.Fatal("cancel released host")};return
  }
  out,e:=a.startTeacherOffer(room,p,verify)
  if lost{if e==nil||out!="pending"{t.Fatal("unknown host accepted",out,e)}}else if e!=nil||out!="started"{t.Fatal(out,e)}
  if prepares.Load()!=1{t.Fatal("prepare count",prepares.Load())}
  m,e=openMain(path,cfg);if e!=nil{t.Fatal(e)};a.m=m
  if e=m.discover("s1",addr);e!=nil{t.Fatal(e)}
  out,e=a.startTeacherOffer(room,p,verify)
  if lost{if e==nil||out!="pending"{t.Fatal("unknown replay",out,e)}}else if e!=nil||out!="started"{t.Fatal(out,e)}
  if prepares.Load()!=1{t.Fatal("replayed host prepare")}
  r=m.data.Rooms[room];if r.StudentGate.Payment!=nil||r.StudentGate.ChargeIntent!=nil{t.Fatal("paid state")}
  x:=m.projectStudentAttempt(prepPrincipal("s1"),g1.AttemptID)
  if lost{if x.State!="pending"{t.Fatal("grant on unknown")}}else{if x.Grant==nil||x.Grant.Payment!="free"||x.Grant.Mode!="teacher"{t.Fatal(x)};if a.HostBarrier(prepPrincipal("s1"),g1.AttemptID,x.Grant.GrantID,session).State!="ready"{t.Fatal("no exact barrier")};if m.projectStudentAttempt(prepPrincipal("s2"),g1.AttemptID).State!="pending"{t.Fatal("foreign grant")}
   if name=="fault"{
    proof:=teacherAbortProof{EvidenceID:"fault-proof",EvidenceDigest:strings.Repeat("d",64),OfferDigest:r.StudentGate.Teacher.OfferDigest,MatchID:v.MatchID,HostBoot:r.ServerBoot,HostEpoch:r.ServerEpoch,SessionID:session,SetupDigest:digest,Outcome:"confirmed-fault"}
    wrong:=proof;wrong.Outcome="confirmed-not-started";if e=m.confirmTeacherAbort(room,wrong,func(Room,teacherAbortProof)bool{return true});e==nil{t.Fatal("active not started")}
    if e=m.confirmTeacherAbort(room,proof,func(Room,teacherAbortProof)bool{return false});e==nil{t.Fatal("unverified fault")}
    if e=m.confirmTeacherAbort(room,proof,func(_ Room,p teacherAbortProof)bool{return p==proof});e!=nil{t.Fatal(e)}
    saved:=*m.data.Rooms[room].StudentGate.TeacherAbort
    if z:=a.HostOutcome(prepPrincipal("s1"),g1.AttemptID,x.Grant.GrantID,v.MatchID);z.State!="confirmed"||z.Reason!="server-fault"{t.Fatal("fault outcome",z)}
    if m.eligibleLocked("s1")||m.confirmTeacherFreeResult(room)==nil{t.Fatal("fault reused or normal receipt")}
    m,e=openMain(path,cfg);if e!=nil{t.Fatal(e)};a.m=m
    if e=m.confirmTeacherAbort(room,proof,func(Room,teacherAbortProof)bool{return false});e!=nil||*m.data.Rooms[room].StudentGate.TeacherAbort!=saved{t.Fatal("fault recovery",e)}
    if z:=m.projectStudentAttempt(prepPrincipal("s1"),g1.AttemptID);z.Receipt==nil||z.Receipt.Status!="not-charged"||z.Receipt.ReceiptID!=saved.ReceiptID{t.Fatal("fault receipt",z)}
    replacement,ident2:=fixtureServer(t,bytes.Repeat([]byte{42},32));defer replacement.Close();ident2.Boot=strings.Repeat("b",48)
    nextAddr:=strings.TrimPrefix(replacement.URL,"http://")
    if e=m.discover("s1",nextAddr);e!=nil{t.Fatal(e)}
    s:=m.sessions["s1"]
    p:=studentHostRequalification{EvidenceID:"teacher-rearm",EvidenceDigest:strings.Repeat("e",64),AbortEvidenceDigest:proof.EvidenceDigest,ReceiptID:saved.ReceiptID,RoomID:room,Server:"s1",MatchID:v.MatchID,OldBoot:proof.HostBoot,OldEpoch:proof.HostEpoch,NewBoot:s.Boot,NewEpoch:s.Epoch}
    check:=func(_ Room,s Session,x studentHostRequalification)bool{return x==p&&s.Boot==p.NewBoot&&s.Epoch==p.NewEpoch}
    bad:=p;bad.TxID="paid";if e=m.recordTeacherHostRequalification(room,bad,check);e==nil{t.Fatal("paid requalification")}
    if e=m.recordTeacherHostRequalification(room,p,func(Room,Session,studentHostRequalification)bool{return false});e==nil{t.Fatal("unverified replacement")}
    if e=m.recordTeacherHostRequalification(room,p,check);e!=nil{t.Fatal(e)}
    if m.eligibleLocked("s1"){t.Fatal("proof alone released")}
    activation:=studentHostActivation{EvidenceID:"teacher-activate",EvidenceDigest:strings.Repeat("f",64),RequalificationDigest:p.EvidenceDigest}
    approve:=func(_ Room,s Session,x studentHostActivation)bool{return x==activation&&s.Boot==p.NewBoot&&s.Epoch==p.NewEpoch}
    if e=m.activateTeacherHost(room,activation,func(Room,Session,studentHostActivation)bool{return false});e==nil{t.Fatal("unverified activation")}
    if e=m.activateTeacherHost(room,activation,approve);e!=nil{t.Fatal(e)}
    m,e=openMain(path,cfg);if e!=nil{t.Fatal(e)};a.m=m
    if m.eligibleLocked("s1"){t.Fatal("offline successor eligible")}
    if e=m.discover("s1",nextAddr);e!=nil||!m.eligibleLocked("s1"){t.Fatal("replacement blocked",e)}
    old:=m.data.Rooms[room];if !old.Quarantined||*old.StudentGate.TeacherAbort!=saved{t.Fatal("old record changed")}
    if e=m.discover("s1",addr);e!=nil||m.eligibleLocked("s1"){t.Fatal("old host replay",e)}
    if e=m.discover("s1",nextAddr);e!=nil{t.Fatal(e)}
    if e=m.reserveStudent(Room{ID:strings.Repeat("9",48),Server:"s1",Game:boundGame,Seats:2},"next-match",true);e!=nil{t.Fatal("new match blocked",e)}
    return
   }
   if e=m.confirmTeacherFreeResult(room);e==nil{t.Fatal("free receipt without result")}
   rid:=controlResultID(session);result:=json.RawMessage(`{"round":1,"reason":"time-limit","rows":[{"id":"p1"},{"id":"p2"}]}`);rd:=controlDigest(result)
   record,_:=json.Marshal(map[string]any{"schema":1,"resultId":rid,"sessionId":session,"gameId":boundGame,"round":1,"rulesBuild":strings.Repeat("6",64),"digest":rd,"result":result})
   env,_:=json.Marshal(map[string]any{"schema":1,"reservationId":room,"recordJson":string(record)})
   if e=m.result("s1",room,rid,env,bindingProof{Server:"s1",Boot:r.ServerBoot,Session:session});e==nil{t.Fatal("direct result accepted")}
   if e=m.storeRecoveredResult("s1",room,rid,string(record),rd,m.sessions["s1"]);e!=nil{t.Fatal(e)}
   if e=m.ackRecoveredResult("s1",room,rid);e==nil||acks.Load()!=0{t.Fatal("ACK before free receipt")}
   if e=m.confirmTeacherFreeResult(room);e!=nil{t.Fatal(e)}
   receipt:=*m.data.Rooms[room].StudentGate.TeacherResult
   if v:=a.HostOutcome(prepPrincipal("s1"),g1.AttemptID,x.Grant.GrantID,v.MatchID);v.State!="confirmed"||v.Reason!="normal"{t.Fatal("no host outcome",v)}
   if m.projectStudentAttempt(prepPrincipal("s1"),g1.AttemptID).State!="pending"{t.Fatal("terminal before ACK")}
   if e=m.ackRecoveredResult("s1",room,rid);e==nil||acks.Load()!=1{t.Fatal("lost ACK",e)}
   m,e=openMain(path,cfg);if e!=nil{t.Fatal(e)};a.m=m;if e=m.discover("s1",addr);e!=nil{t.Fatal(e)}
   if e=m.confirmTeacherFreeResult(room);e!=nil||*m.data.Rooms[room].StudentGate.TeacherResult!=receipt{t.Fatal("receipt changed",e)}
   if e=m.ackRecoveredResult("s1",room,rid);e!=nil||acks.Load()!=2{t.Fatal("ACK retry",e)}
   if e=m.ackRecoveredResult("s1",room,rid);e!=nil||acks.Load()!=2{t.Fatal("duplicate ACK",e)}
   z:=m.projectStudentAttempt(prepPrincipal("s1"),g1.AttemptID);if z.Receipt==nil||z.Receipt.Status!="free"||z.Receipt.ReceiptID!=receipt.ReceiptID||!m.eligibleLocked("s1"){t.Fatal("free terminal",z)}
   if m.projectStudentAttempt(prepPrincipal("s2"),g1.AttemptID).State!="pending"{t.Fatal("foreign terminal")}
   if g:=m.data.Rooms[room].StudentGate;g.Payment!=nil||g.ChargeIntent!=nil||g.Settlement!=nil||g.SettlementIntent!=nil{t.Fatal("paid result state")}
  }
 })}
}
