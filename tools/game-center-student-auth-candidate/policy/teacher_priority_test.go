package policy
import "testing"
func TestTeacherOfferPriorityOnlySelectedNewLeisureStarts(t *testing.T){
 f:=setup(t);old:=f.context().PolicyRevision
 v:=TeacherOffer{Fence:fence,Sequence:1,OfferID:"offer1",MatchID:"teacher1",GameID:"bubble",RosterRevision:roster,Members:[]string{"s1","s2"},IssuedAt:f.n,ValidUntil:5000,StartBy:10000,StopAt:120000}
 if e:=f.s.PublishTeacherOffer(v,true);e!=nil{t.Fatal(e)}
 c:=f.context();if c.Available||c.Reason==nil||*c.Reason!="TEACHER_PRIORITY"||c.CoinBalance!=nil||len(c.Quotes)!=0{t.Fatal(c)}
 for _,mode:=range []string{"solo","friends"}{if _,e:=f.s.Authorize(person,roster,old,"bubble",mode);e==nil{t.Fatal("new leisure start",mode)}}
 other:=person;other.StudentID="s3";balance:=40
 if !f.s.Context(other,roster,&balance).Available{t.Fatal("unselected student locked")}
 if _,e:=f.s.Authorize(other,roster,old,"bubble","friends");e!=nil{t.Fatal(e)}
 if _,e:=f.s.TeacherOfferFor(person,roster);e!=nil{t.Fatal(e)}
 f.n=5000;if !f.context().Available{t.Fatal("expired invitation retained priority")}
 v.Sequence++;v.IssuedAt=f.n;v.ValidUntil=9000;if e:=f.s.PublishTeacherOffer(v,true);e!=nil{t.Fatal(e)}
 if f.context().Available{t.Fatal("renewal not enforced")}
 v.Sequence++;v.Closed=true;if e:=f.s.PublishTeacherOffer(v,true);e!=nil{t.Fatal(e)}
 if !f.context().Available{t.Fatal("closed invitation retained priority")}
}
