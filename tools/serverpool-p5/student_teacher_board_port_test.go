package main
import(
 "strings"
 "testing"
 auth "hoja.local/game-center-student-auth-candidate"
 "hoja.local/game-center-student-auth-candidate/policy"
)
func TestBoardTransportTeacherPublishFence(t *testing.T){
 m,id,token:=transportFixture(t)
 m.mu.Lock();d:=cloneState(m.data);binding:=d.Boards[id];binding.ClassID="class1";d.Boards[id]=binding;e:=m.persistAuxLocked(d);m.mu.Unlock();if e!=nil{t.Fatal(e)}
 reg,_,_:=registeredAdmissionFixture(t,m,"room","bubble",7,12)
 ps:=policy.New(func()int64{return m.now().UnixMilli()})
 p:=teacherBoardPort{studentTeacherInvitationAuthority{studentProjectionAuthority:studentProjectionAuthority{m:m},registration:reg,policy:ps},func(b BoardBinding)(auth.Scope,bool){return auth.Scope{School:"school1",Class:b.ClassID},true}}
 boot:=m.boardBoot
 if _,e=m.activateBoardTransport(id,token,boot,"usb",strings.Repeat("1",48),0);e!=nil{t.Fatal(e)}
 q:=teacherBoardSession{id,token,boot,"usb",1};f:=policy.Fence{Scope:auth.Scope{School:"school1",Class:"class1"},BoardID:id,PhoneBoot:boot,Epoch:1}
 n:=m.now().UnixMilli();v:=policy.TeacherOffer{Fence:f,Sequence:1,OfferID:"offer1",MatchID:"match1",GameID:"bubble",RosterRevision:strings.Repeat("a",64),Members:[]string{"s1","s2"},IssuedAt:n,ValidUntil:n+10000,StartBy:n+20000,StopAt:n+120000}
 wrong:=q;wrong.Token=strings.Repeat("c",64);if p.publish(wrong,v)==nil{t.Fatal("wrong token")}
 bad:=v;bad.Fence.Scope.School="other";if p.publish(q,bad)==nil{t.Fatal("wrong school")}
 bad=v;bad.Members=[]string{"s1","s3"};if p.publish(q,bad)==nil{t.Fatal("unregistered seat")}
 if e=p.publish(q,v);e!=nil{t.Fatal(e)}
 if _,e=ps.TeacherOfferFor(auth.Principal{Scope:f.Scope,StudentID:"s1"},v.RosterRevision);e!=nil{t.Fatal(e)}
 if _,e=m.activateBoardTransport(id,token,boot,"supabase",strings.Repeat("2",48),1);e!=nil{t.Fatal(e)}
 v.Sequence++;if p.publish(q,v)==nil{t.Fatal("old USB command")}
 q.Path="supabase";q.Epoch=2;v.Fence.Epoch=2;v.Sequence=1
 if e=p.publish(q,v);e!=nil{t.Fatal(e)}
 if _,e=ps.TeacherOfferSnapshot(f,v.OfferID);e==nil{t.Fatal("old epoch offer")}
 if _,e=p.start(q,v.Fence,"missing",v.OfferID,strings.Repeat("3",48),0);e==nil{t.Fatal("no allocation")}
}
