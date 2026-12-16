package policy

import(
 "reflect"
 "sort"
 auth "hoja.local/game-center-student-auth-candidate"
)

// Candidate-only trusted board invitation, separate from leisure quotes and
// from a paid (even zero-fee) start. No grant, charge, host start or HTTP route.
// The caller must authenticate the board transport and current registered roster.
type TeacherOffer struct{
 Fence Fence
 Sequence uint64
 OfferID,MatchID,GameID,RosterRevision string
 Members []string
 IssuedAt,ValidUntil,StartBy,StopAt int64
 Closed bool
}
type teacherOfferState struct{
 last *TeacherOffer
 seen map[string]bool
}
type TeacherInvitation struct{
 OfferID,MatchID,GameID string
 StartBy,StopAt int64
}
func validTeacherOffer(v TeacherOffer,n int64)bool{
 if !validFence(v.Fence)||v.Sequence==0||!key.MatchString(v.OfferID)||!key.MatchString(v.MatchID)||!hash.MatchString(v.RosterRevision)||(v.GameID!="bubble"&&v.GameID!="hockey")||len(v.Members)<2||len(v.Members)>22||v.GameID=="hockey"&&len(v.Members)%2!=0{return false}
 if v.IssuedAt<0||v.IssuedAt>n||v.ValidUntil<=n||v.ValidUntil-v.IssuedAt>30000||v.StartBy<=0||v.StopAt<=v.StartBy||v.StopAt-v.StartBy>3600000{return false}
 if !v.Closed&&(n>=v.StartBy||v.ValidUntil>v.StartBy){return false}
 seen:=map[string]bool{}
 for _,id:=range v.Members{if !key.MatchString(id)||seen[id]{return false};seen[id]=true}
 return true
}
func teacherIdentity(v TeacherOffer)TeacherOffer{
 v.Sequence=0;v.IssuedAt=0;v.ValidUntil=0;v.Closed=false
 return v
}
// A same-epoch heartbeat may renew only the identical invitation; it cannot
// extend the start/stop deadlines, change the target list, or reopen a closed
// offer. A different invitation requires explicit closure of the prior one.
// A new verified transport epoch invalidates prior invitations automatically.
func(s *Store)PublishTeacherOffer(v TeacherOffer,verified bool)error{
 s.mu.Lock();defer s.mu.Unlock()
 n,clockOK:=s.now();e,found:=s.entries[v.Fence.Scope]
 if !verified||!clockOK||!found||e.f!=v.Fence||e.revision=="invalidated"||!validTeacherOffer(v,n){return ErrDenied}
 v.Members=append([]string(nil),v.Members...);sort.Strings(v.Members)
 old:=e.teacher.last
 if old!=nil{
  if v.Sequence<old.Sequence||v.IssuedAt<old.IssuedAt{return ErrDenied}
  if v.Sequence==old.Sequence{if reflect.DeepEqual(v,*old){return nil};return ErrDenied}
  if v.OfferID==old.OfferID{
   if !reflect.DeepEqual(teacherIdentity(v),teacherIdentity(*old))||old.Closed&&!v.Closed{return ErrDenied}
  }else if !old.Closed||v.Closed||e.teacher.seen["o:"+v.OfferID]||e.teacher.seen["m:"+v.MatchID]{return ErrDenied}
 }else if v.Closed{return ErrDenied}
 if e.teacher.seen==nil{e.teacher.seen=map[string]bool{}}
 if old==nil||v.OfferID!=old.OfferID{
  if len(e.teacher.seen)>=512{return ErrDenied}
  e.teacher.seen["o:"+v.OfferID]=true;e.teacher.seen["m:"+v.MatchID]=true
 }
 e.teacher.last=&v;s.entries[v.Fence.Scope]=e
 return nil
}
// Only exact currently registered principal and roster revision get a minimal
// invitation. No roster, board credentials, fee quote or launch grant.
func(s *Store)TeacherOfferFor(p auth.Principal,rosterRevision string)(TeacherInvitation,error){
 s.mu.Lock();defer s.mu.Unlock()
 n,clockOK:=s.now();e,found:=s.entries[p.Scope];v:=e.teacher.last
 if !clockOK||!found||e.revision=="invalidated"||v==nil||v.Fence!=e.f||v.Closed||v.RosterRevision!=rosterRevision||n>=v.ValidUntil||n>=v.StartBy{return TeacherInvitation{},ErrDenied}
 for _,id:=range v.Members{if id==p.StudentID{return TeacherInvitation{v.OfferID,v.MatchID,v.GameID,v.StartBy,v.StopAt},nil}}
 return TeacherInvitation{},ErrDenied
}

// Internal coordinator read, never exposed to student HTTP. Copy the selected
// member set so callers cannot change the active teacher offer.
func(s *Store)TeacherOfferSnapshot(f Fence,id string)(TeacherOffer,error){
 s.mu.Lock();defer s.mu.Unlock()
 n,ok:=s.now();e,found:=s.entries[f.Scope];v:=e.teacher.last
 if !ok||!found||e.f!=f||e.revision=="invalidated"||v==nil||v.Fence!=f||v.OfferID!=id||v.Closed||n>=v.ValidUntil||n>=v.StartBy{return TeacherOffer{},ErrDenied}
 out:=*v;out.Members=append([]string(nil),v.Members...);return out,nil
}
