package policy

import(
 "strings"
 "testing"
)
func TestTeacherOfferScopedWithoutLeisureOrBalance(t *testing.T){
 f:=setup(t)
 locked:=f.v;locked.Sequence++;locked.Available=false;locked.Reason="LESSON_LOCKED";locked.Quotes=nil;locked.WarningAt=0;locked.StopAt=0
 if e:=f.s.Publish(locked,true);e!=nil{t.Fatal(e)}
 v:=TeacherOffer{Fence:fence,Sequence:1,OfferID:"offer1",MatchID:"teacher1",GameID:"bubble",RosterRevision:roster,Members:[]string{"s2","s1"},IssuedAt:f.n,ValidUntil:11000,StartBy:20000,StopAt:120000}
 if f.s.PublishTeacherOffer(v,false)==nil{t.Fatal("unverified board")}
 if e:=f.s.PublishTeacherOffer(v,true);e!=nil{t.Fatal(e)}
 if f.context().Available{t.Fatal("teacher offer unlocked leisure")}
 if _,e:=f.s.Authorize(person,roster,f.context().PolicyRevision,"bubble","teacher");e==nil{t.Fatal("teacher invitation became paid permit")}
 got,e:=f.s.TeacherOfferFor(person,roster);if e!=nil||got.OfferID!=v.OfferID||got.MatchID!=v.MatchID||got.StartBy!=v.StartBy||got.StopAt!=v.StopAt{t.Fatal(got,e)}
 other:=person;other.StudentID="s3";if _,e=f.s.TeacherOfferFor(other,roster);e==nil{t.Fatal("unselected student")}
 other=person;other.Scope.Class="other";if _,e=f.s.TeacherOfferFor(other,roster);e==nil{t.Fatal("other class")}
 if _,e=f.s.TeacherOfferFor(person,strings.Repeat("b",64));e==nil{t.Fatal("stale roster")}
 v.Members[1]="s3";if _,e=f.s.TeacherOfferFor(person,roster);e!=nil{t.Fatal("caller mutation changed offer")}
}
func TestTeacherOfferReplayClosureAndEpoch(t *testing.T){
 f:=setup(t);v:=TeacherOffer{Fence:fence,Sequence:1,OfferID:"offer1",MatchID:"teacher1",GameID:"hockey",RosterRevision:roster,Members:[]string{"s1","s2"},IssuedAt:f.n,ValidUntil:11000,StartBy:20000,StopAt:120000}
 if e:=f.s.PublishTeacherOffer(v,true);e!=nil{t.Fatal(e)}
 if e:=f.s.PublishTeacherOffer(v,true);e!=nil{t.Fatal("idempotent",e)}
 changed:=v;changed.Sequence++;changed.StopAt++;if f.s.PublishTeacherOffer(changed,true)==nil{t.Fatal("deadline extension")}
 changed=v;changed.Sequence++;changed.Members=[]string{"s1","s3"};if f.s.PublishTeacherOffer(changed,true)==nil{t.Fatal("changed roster")}
 next:=v;next.Sequence++;next.OfferID="offer2";next.MatchID="teacher2";if f.s.PublishTeacherOffer(next,true)==nil{t.Fatal("superseded without close")}
 closed:=v;closed.Sequence++;closed.Closed=true;if e:=f.s.PublishTeacherOffer(closed,true);e!=nil{t.Fatal(e)}
 if _,e:=f.s.TeacherOfferFor(person,roster);e==nil{t.Fatal("closed offer visible")}
 replay:=v;replay.Sequence=3;if f.s.PublishTeacherOffer(replay,true)==nil{t.Fatal("reopen")}
 next.Sequence=3;if e:=f.s.PublishTeacherOffer(next,true);e!=nil{t.Fatal(e)}
 if f.s.PublishTeacherOffer(v,true)==nil{t.Fatal("old sequence")}
 f.n=11000;if _,e:=f.s.TeacherOfferFor(person,roster);e==nil{t.Fatal("expired lease")}
 next.Sequence++;next.IssuedAt=f.n;next.ValidUntil=19000;if e:=f.s.PublishTeacherOffer(next,true);e!=nil{t.Fatal("renew",e)}
 if _,e:=f.s.TeacherOfferFor(person,roster);e!=nil{t.Fatal(e)}
 if e:=f.s.Invalidate(fence,true);e!=nil{t.Fatal(e)}
 if _,e:=f.s.TeacherOfferFor(person,roster);e==nil{t.Fatal("invalidated")}
 if f.s.PublishTeacherOffer(next,true)==nil{t.Fatal("invalidated publish")}
 newFence:=fence;newFence.Epoch++;if e:=f.s.Bind(newFence,true);e!=nil{t.Fatal(e)}
 if _,e:=f.s.TeacherOfferFor(person,roster);e==nil{t.Fatal("old epoch offer")}
 if f.s.PublishTeacherOffer(next,true)==nil{t.Fatal("old epoch replay")}
}
