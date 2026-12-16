package phoneapi
import(
 "testing"
 "time"
 auth "hoja.local/game-center-student-auth-candidate"
)
func TestRestoreClosedFriends(t *testing.T){
 s:=New(nil,nil,time.Now)
 owner:=auth.Principal{Scope:auth.Scope{School:"school",Class:"class"},StudentID:"s1"}
 other:=auth.Principal{Scope:owner.Scope,StudentID:"s2"}
 members:=[]FrozenMember{{Principal:owner,Self:Self{Number:25,DisplayName:"one"}},{Principal:other,Self:Self{Number:3,DisplayName:"two"}}}
 if e:=s.RestoreClosedFriends("room","match","bubble",4,owner);e!=nil{t.Fatal(e)}
 if e:=s.RestoreClosedFriends("room","match","bubble",4,owner);e!=nil{t.Fatal("repeat",e)}
 if r:=s.rooms["room"];r.State!="closed"||r.Revision!=5||len(r.Members)!=0||r.Owner!=owner{t.Fatal("wrong tombstone")}
 if e:=s.RestoreFrozenFriends("room","match","bubble",4,owner,members);e==nil{t.Fatal("reopened terminal")}
 if e:=s.RestoreClosedFriends("room","match","bubble",4,other);e==nil{t.Fatal("wrong owner")}
 if e:=s.RestoreClosedFriends("another","match","bubble",4,owner);e==nil{t.Fatal("duplicate match")}
 if e:=s.RestoreFrozenFriends("newroom","newmatch","bubble",4,owner,members);e!=nil{t.Fatal("terminal holds seats",e)}
 if e:=s.RestoreClosedFriends("newroom","newmatch","bubble",4,owner);e!=nil{t.Fatal("existing frozen close",e)}
 if e:=s.RestoreClosedFriends("newroom","newmatch","bubble",4,owner);e!=nil{t.Fatal("repeat close",e)}
}
