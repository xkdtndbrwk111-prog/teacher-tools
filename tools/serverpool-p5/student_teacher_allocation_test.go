package main
import(
 "encoding/json"
 "reflect"
 "strings"
 "testing"
 auth "hoja.local/game-center-student-auth-candidate"
 "hoja.local/game-center-student-auth-candidate/policy"
)
func TestStudentPreparationTeacherAllocation(t *testing.T){
 m,_,_,path,cfg,addr,ident,_:=newControlFixture(t,func(q controlRequest)testControlReply{return testControlReply{"rejected",json.RawMessage("{}"),false}})
 room:=strings.Repeat("3",48)
 reg,_,_:=registeredAdmissionFixture(t,m,room,"bubble",7,12)
 ps:=policy.New(func()int64{return m.now().UnixMilli()})
 f:=policy.Fence{Scope:auth.Scope{School:"school1",Class:"class1"},BoardID:"board1",PhoneBoot:"phone1",Epoch:1}
 if e:=ps.Bind(f,true);e!=nil{t.Fatal(e)}
 n:=m.now().UnixMilli();v:=policy.TeacherOffer{Fence:f,Sequence:1,OfferID:"offer1",MatchID:"teacher1",GameID:"bubble",RosterRevision:strings.Repeat("a",64),Members:[]string{"s1","s2"},IssuedAt:n,ValidUntil:n+25000,StartBy:n+60000,StopAt:n+120000}
 a:=studentTeacherInvitationAuthority{studentProjectionAuthority:studentProjectionAuthority{m:m},registration:reg,policy:ps}
 req:=Room{ID:room,Server:"s1",Game:boundGame,Seats:2}
 if e:=a.reserveTeacherOffer(req,f,v.OfferID);e==nil{t.Fatal("no offer")}
 if e:=ps.PublishTeacherOffer(v,true);e!=nil{t.Fatal(e)}
 if e:=a.reserveTeacherOffer(req,f,v.OfferID);e!=nil{t.Fatal(e)}
 before:=m.data.Rooms[room]
 if !validTeacherAllocation(before)||before.StudentGate.Payment!=nil||before.StudentGate.Preparation!=nil{t.Fatal("classification")}
 if e:=a.reserveTeacherOffer(req,f,v.OfferID);e!=nil||!reflect.DeepEqual(before,m.data.Rooms[room]){t.Fatal("retry",e)}
 if e:=m.reserveStudent(req,v.MatchID,true);e==nil{t.Fatal("paid reuse")}
 if _,e:=a.TeacherPreparation(prepPrincipal("s1"),v.OfferID);e==nil{t.Fatal("unprepared offer")}
 prior,session,digest:=strings.Repeat("4",48),strings.Repeat("5",48),strings.Repeat("6",64)
 if e:=m.bindIntent(room,"s1",ident.Boot,prior,digest);e!=nil{t.Fatal(e)}
 if e:=m.bindGame(room,"s1",ident.Boot,session,digest);e!=nil{t.Fatal(e)}
 if e:=a.prepareTeacherOffer(room);e==nil{t.Fatal("no signed waiting evidence")}
 // Contract-only preparation fixture. The actual setup/status integration is
 // a separate real-host test; this direct call never grants a start.
 if e:=m.prepareStudentAdmission(room,1,before.StudentGate.Teacher.OfferDigest,v.StartBy,true);e!=nil{t.Fatal(e)}
 g,e:=a.TeacherPreparation(prepPrincipal("s1"),v.OfferID);if e!=nil||!hex48(g.AttemptID)||!hex48(g.AdmissionID)||g.MatchID!=v.MatchID{t.Fatal(g,e)}
 y,e:=a.TeacherPreparation(prepPrincipal("s2"),v.OfferID);if e!=nil||y.AttemptID==g.AttemptID||y.AdmissionID==g.AdmissionID{t.Fatal(y,e)}
 if _,e=a.TeacherPreparation(prepPrincipal("s3"),v.OfferID);e==nil{t.Fatal("other student")}
 if _,e=a.TeacherPreparation(prepPrincipal("s1"),"other");e==nil{t.Fatal("wrong offer")}
 if e=m.recordStudentConsent(room,prepPrincipal("s1"),g.AttemptID,"request",1,true);e==nil{t.Fatal("paid consent")}
 if _,_,e=m.beginStudentCharge(room,1,before.StudentGate.Teacher.OfferDigest,0,v.StartBy,v.StartBy+30000,v.StartBy-1000,true);e==nil{t.Fatal("teacher debit")}
 if _,e=m.controlPrepare(room,json.RawMessage("{\"delayMs\":0}"));e==nil{t.Fatal("unapproved host start")}
 m,e=openMain(path,cfg);if e!=nil{t.Fatal(e)};a.m=m
 if _,e=a.TeacherPreparation(prepPrincipal("s1"),v.OfferID);e==nil{t.Fatal("offline host")}
 if e=m.discover("s1",addr);e!=nil{t.Fatal(e)}
 again,e:=a.TeacherPreparation(prepPrincipal("s1"),v.OfferID);if e!=nil||again!=g{t.Fatal("reopen",again,e)}
 if e=reg.Revoke(auth.Teacher{Scope:f.Scope,Verified:true},"s2");e!=nil{t.Fatal(e)}
 if _,e=a.TeacherPreparation(prepPrincipal("s1"),v.OfferID);e==nil{t.Fatal("roster evidence revoked")}
}
