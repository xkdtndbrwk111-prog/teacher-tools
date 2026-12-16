package phoneapi

import (
 "errors"
 studentauth "hoja.local/game-center-student-auth-candidate"
)

// Trusted internal coordinator port. No student HTTP route is added.
// The lobby remains volatile. Recovery is a separate trusted exact-snapshot
// operation; ordinary student requests cannot reconstruct a frozen room.
type FrozenMember struct {Principal studentauth.Principal; Self Self}
func (s *Server) frozenFriendsLocked(roomID,match,game string,revision int,expected []FrozenMember,requireFrozen bool)error{
 r:=s.rooms[roomID]
 if r==nil||!id(match)||r.Game!=game||r.State!="open"||r.Revision!=revision||len(r.Members)!=r.Capacity||len(expected)!=r.Capacity{return errors.New("room changed")}
 if requireFrozen&&r.FrozenMatch!=match||!requireFrozen&&r.FrozenMatch!=""&&r.FrozenMatch!=match{return errors.New("room frozen")}
 seen:=map[studentauth.Principal]bool{}
 for _,x:=range expected{
  if seen[x.Principal]{return errors.New("duplicate member")};seen[x.Principal]=true
  n:=memberIndex(r,x.Principal);if n<0||!r.Members[n].Ready||r.Members[n].Self!=x.Self{return errors.New("room changed")}
 }
 return nil
}
func(s *Server) FreezeFriends(roomID,match,game string,revision int,expected []FrozenMember)error{
 s.mu.Lock();defer s.mu.Unlock()
 if e:=s.frozenFriendsLocked(roomID,match,game,revision,expected,false);e!=nil{return e}
 s.rooms[roomID].FrozenMatch=match;return nil
}
func(s *Server) CheckFrozenFriends(roomID,match,game string,revision int,expected []FrozenMember)error{
 s.mu.Lock();defer s.mu.Unlock();return s.frozenFriendsLocked(roomID,match,game,revision,expected,true)
}

// Trusted terminal cleanup. Keep a tombstone for idempotency and reject
// historical membership replay. No student-facing close route.
func(s *Server) CloseFrozenFriends(roomID,match string)error{
 s.mu.Lock();defer s.mu.Unlock()
 r:=s.rooms[roomID]
 if r==nil||!id(match)||r.FrozenMatch!=match{return errors.New("room unavailable")}
 if r.State=="closed"{return nil}
 if r.State!="open"{return errors.New("room unavailable")}
 r.State="closed";r.Members=nil;r.Revision++;return nil
}

// Internal read of a full ready roster. The subsequent FreezeFriends call
// compares this exact snapshot under the same lock before assignment.
func(s *Server) ReadyFriends(roomID,game string,revision int)([]FrozenMember,error){
 _,members,e:=s.ReadyFriendsSnapshot(roomID,game,revision);return members,e
}
func(s *Server) ReadyFriendsSnapshot(roomID,game string,revision int)(studentauth.Principal,[]FrozenMember,error){
 s.mu.Lock();defer s.mu.Unlock()
 r:=s.rooms[roomID]
 if r==nil{return studentauth.Principal{},nil,errors.New("room unavailable")}
 out:=make([]FrozenMember,0,len(r.Members))
 for _,v:=range r.Members{out=append(out,FrozenMember{Principal:v.P,Self:v.Self})}
 if e:=s.frozenFriendsLocked(roomID, "snapshot",game,revision,out,false);e!=nil{
  // Already frozen rooms may be inspected by the coordinator for retries.
  if r.FrozenMatch==""||s.frozenFriendsLocked(roomID,r.FrozenMatch,game,revision,out,true)!=nil{return studentauth.Principal{},nil,errors.New("room unavailable")}
 }
 return r.Owner,out,nil
}

func sameFrozenOrder(r *room,owner studentauth.Principal,expected []FrozenMember)bool{
 if r.Owner!=owner||len(r.Members)!=len(expected){return false}
 for i,v:=range expected{if r.Members[i].P!=v.Principal||r.Members[i].Self!=v.Self||!r.Members[i].Ready{return false}}
 return true
}
func(s *Server) FreezeFriendsSnapshot(roomID,match,game string,revision int,owner studentauth.Principal,expected []FrozenMember)error{
 s.mu.Lock();defer s.mu.Unlock()
 if e:=s.frozenFriendsLocked(roomID,match,game,revision,expected,false);e!=nil{return e}
 r:=s.rooms[roomID];if !sameFrozenOrder(r,owner,expected){return errors.New("room changed")}
 r.FrozenMatch=match;return nil
}
// Trusted internal only. The coordinator must establish durable P5,
// registration, policy, host and transaction evidence before calling.
// Never create an ordinary open/unfrozen room, alter an existing room,
// or overwrite a tombstone. Replays are not reconstructed from browser input.
func(s *Server) RestoreFrozenFriends(roomID,match,game string,revision int,owner studentauth.Principal,expected []FrozenMember)error{
 s.mu.Lock();defer s.mu.Unlock()
 if !id(roomID)||!id(match)||!id(game)||revision<1||len(expected)<2||len(expected)>22||!id(owner.Scope.School)||!id(owner.Scope.Class){return errors.New("invalid frozen snapshot")}
 seen:=map[studentauth.Principal]bool{};numbers:=map[int]bool{}
 members:=make([]internalMember,0,len(expected))
 for _,v:=range expected{
  if v.Principal.Scope!=owner.Scope||!id(v.Principal.StudentID)||seen[v.Principal]||v.Self.Number<1||v.Self.Number>150||numbers[v.Self.Number]||v.Self.DisplayName==""||len([]rune(v.Self.DisplayName))>100{return errors.New("invalid frozen member")}
  seen[v.Principal]=true;numbers[v.Self.Number]=true
  members=append(members,internalMember{v.Principal,v.Self,true})
 }
 if !seen[owner]{return errors.New("owner unavailable")}
 if r:=s.rooms[roomID];r!=nil{
  if e:=s.frozenFriendsLocked(roomID,match,game,revision,expected,true);e!=nil{return e}
  if !sameFrozenOrder(r,owner,expected){return errors.New("room changed")};return nil
 }
 if len(s.rooms)>=64{return errors.New("capacity")}
 for _,r:=range s.rooms{
  if r.FrozenMatch==match{return errors.New("match already assigned")}
  if r.State=="open"{for _,v:=range r.Members{if seen[v.P]{return errors.New("member already in room")}}}
 }
 s.rooms[roomID]=&room{ID:roomID,Game:game,Capacity:len(members),Revision:revision,Owner:owner,State:"open",Members:members,FrozenMatch:match}
 return nil
}

// Terminal recovery only after the coordinator has verified the original
// result, ledger settlement and durable host ACK. Does not reopen a room or
// reserve any student. Missing volatile state is rebuilt as a closed tombstone.
func(s *Server) RestoreClosedFriends(roomID,match,game string,revision int,owner studentauth.Principal)error{
 s.mu.Lock();defer s.mu.Unlock()
 if !id(roomID)||!id(match)||!id(game)||revision<1||revision==int(^uint(0)>>1)||!id(owner.Scope.School)||!id(owner.Scope.Class)||!id(owner.StudentID){return errors.New("invalid terminal snapshot")}
 if r:=s.rooms[roomID];r!=nil{
  if r.FrozenMatch!=match||r.Game!=game||r.Owner!=owner{return errors.New("terminal conflict")}
  if r.State=="closed"&&r.Revision==revision+1&&len(r.Members)==0{return nil}
  if r.State!="open"||r.Revision!=revision{return errors.New("terminal conflict")}
  r.State="closed";r.Members=nil;r.Revision++;return nil
 }
 if len(s.rooms)>=64{return errors.New("capacity")}
 for _,r:=range s.rooms{if r.FrozenMatch==match{return errors.New("match already assigned")}}
 s.rooms[roomID]=&room{ID:roomID,Game:game,Revision:revision+1,Owner:owner,State:"closed",FrozenMatch:match}
 return nil
}
