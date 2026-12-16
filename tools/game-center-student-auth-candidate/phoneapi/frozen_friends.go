package phoneapi

import (
 "errors"
 studentauth "hoja.local/game-center-student-auth-candidate"
)

// Trusted internal coordinator port. No student HTTP route is added.
// The lobby remains volatile. Losing it on restart makes freshness checks
// fail closed; the durable P5 preparation and transaction are not replayed.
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
 s.mu.Lock();defer s.mu.Unlock()
 r:=s.rooms[roomID]
 if r==nil{return nil,errors.New("room unavailable")}
 out:=make([]FrozenMember,0,len(r.Members))
 for _,v:=range r.Members{out=append(out,FrozenMember{Principal:v.Principal,Self:v.Self})}
 if e:=s.frozenFriendsLocked(roomID, "snapshot",game,revision,out,false);e!=nil{
  // Already frozen rooms may be inspected by the coordinator for retries.
  if r.FrozenMatch==""||s.frozenFriendsLocked(roomID,r.FrozenMatch,game,revision,out,true)!=nil{return nil,errors.New("room unavailable")}
 }
 return out,nil
}
