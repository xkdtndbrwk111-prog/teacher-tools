package policy

import auth "hoja.local/game-center-student-auth-candidate"

// Selected student cannot begin a new leisure game while a fresh invitation
// is available. Does not revoke an issued grant or infer a host result. The
// coordinator must separately handle in-flight charges and existing matches.
func teacherPriority(e entry,p auth.Principal,roster string,n int64)bool{
 v:=e.teacher.last
 if v==nil||v.Closed||v.Fence!=e.f||v.RosterRevision!=roster||n>=v.ValidUntil||n>=v.StartBy{return false}
 for _,id:=range v.Members{if id==p.StudentID{return true}}
 return false
}
