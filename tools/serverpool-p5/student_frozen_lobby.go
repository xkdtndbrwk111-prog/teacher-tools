package main

import (
 auth "hoja.local/game-center-student-auth-candidate"
 api "hoja.local/game-center-student-auth-candidate/phoneapi"
)

// Trusted candidate bridge. No lobby lock is held during a durable P5 write.
// Freeze precedes binding: interruption fails closed, never unfreezes or debits.
type frozenStudentLobby struct{m *Main;lobby *api.Server}
func frozenGameID(game string)string{
 switch game{case boundGame:return "bubble";case hockeyGameID:return "hockey"};return auth.ExtraScopedGameID(game)
}
func lobbyMembers(r Room)[]api.FrozenMember{
 if r.StudentGate==nil||r.StudentGate.Admission==nil{return nil}
 a:=r.StudentGate.Admission;out:=make([]api.FrozenMember,0,len(a.Members))
 for _,v:=range a.Members{
  out=append(out,api.FrozenMember{Principal:auth.Principal{Scope:auth.Scope{School:a.School,Class:a.Class},StudentID:v.StudentID},Self:api.Self{Number:v.Number,DisplayName:v.Name}})
 };return out
}
func(f frozenStudentLobby) bind(roomID,lobbyID string)error{
 if f.m==nil||f.lobby==nil||!validID(lobbyID){return errPreparation}
 m:=f.m;m.mu.RLock();r,ok:=m.data.Rooms[roomID];live:=ok&&m.preparationLiveLocked(r);m.mu.RUnlock()
 if !live||r.StudentGate.ChargeIntent!=nil||r.StudentGate.Payment!=nil{return errPreparation}
 p:=r.StudentGate.Preparation;if p.LobbyRoomID!=""&&p.LobbyRoomID!=lobbyID{return errPreparation}
 if e:=f.lobby.FreezeFriends(lobbyID,r.StudentGate.MatchID,frozenGameID(r.Game),p.RoomRevision,lobbyMembers(r));e!=nil{return e}
 return m.change(func(d *persisted)(bool,error){
  cur,ok:=d.Rooms[roomID];if !ok||!m.preparationLiveLocked(cur)||cur.StudentGate.ChargeIntent!=nil||cur.StudentGate.Payment!=nil{return false,errPreparation}
  g:=*cur.StudentGate;x:=*g.Preparation
  if x.RoomRevision!=p.RoomRevision||x.PolicyRevision!=p.PolicyRevision||x.RosterDigest!=p.RosterDigest||g.MatchID!=r.StudentGate.MatchID||x.SetupDigest!=p.SetupDigest||x.ExpiresAt!=p.ExpiresAt{return false,errPreparation}
  if x.LobbyRoomID==lobbyID{return false,nil};if x.LobbyRoomID!=""{return false,errPreparation}
  x.LobbyRoomID=lobbyID;g.Preparation=&x;cur.StudentGate=&g;d.Rooms[roomID]=cur;return true,nil
 })
}
func(f frozenStudentLobby) fresh(r Room)bool{
 if f.lobby==nil||r.StudentGate==nil||r.StudentGate.Preparation==nil{return false}
 p:=r.StudentGate.Preparation
 return p.LobbyRoomID!=""&&f.lobby.CheckFrozenFriends(p.LobbyRoomID,r.StudentGate.MatchID,frozenGameID(r.Game),p.RoomRevision,lobbyMembers(r))==nil
}
// Called with authenticated student and server-produced requestStart snapshot.
// Never authorizes payment itself; actual policy/registration/host readiness
// still belong to a trusted coordinator.
func(f frozenStudentLobby) consent(roomID string,p auth.Principal,q api.Start,verify func(auth.Principal,Room)bool)error{
 if f.m==nil||verify==nil||q.Mode!="friends"{return errPreparation}
 m:=f.m;m.mu.RLock();r,ok:=m.data.Rooms[roomID];live:=ok&&m.preparationLiveLocked(r);m.mu.RUnlock()
 if !live||!f.fresh(r)||!verify(p,r){return errPreparation}
 prep:=r.StudentGate.Preparation;members:=lobbyMembers(r)
 if q.RoomID!=prep.LobbyRoomID||q.RoomRevision!=prep.RoomRevision||q.GameID!=frozenGameID(r.Game)||len(q.Members)!=len(members){return errPreparation}
 seen:=map[auth.Principal]bool{};for _,x:=range q.Members{if seen[x]{return errPreparation};seen[x]=true}
 for _,x:=range members{if !seen[x.Principal]{return errPreparation}}
 return m.recordStudentConsent(roomID,p,q.AttemptID,q.RequestID,prep.RoomRevision,true)
}

func(f frozenStudentLobby) begin(roomID string,fee int,warning,stop,startBy int64,verify func(Room)bool)(studentChargeIntent,bool,error){
 if f.m==nil||verify==nil{return studentChargeIntent{},false,errPreparation}
 m:=f.m;m.mu.RLock();r,ok:=m.data.Rooms[roomID];m.mu.RUnlock()
 if !ok||r.StudentGate==nil||r.StudentGate.Preparation==nil||!f.fresh(r)||!verify(r){return studentChargeIntent{},false,errPreparation}
 p:=r.StudentGate.Preparation
 return m.beginStudentCharge(roomID,p.RoomRevision,p.PolicyRevision,fee,warning,stop,startBy,true)
}

func(f frozenStudentLobby) close(r Room)error{
 if f.m==nil||f.lobby==nil{return errPreparation}
 f.m.mu.RLock()
 current,ok:=f.m.data.Rooms[r.ID];result,found:=f.m.data.Results[current.ResultID]
 ready:=ok&&found&&current.Complete&&!current.Active&&!current.Quarantined&&result.Acked&&current.StudentGate!=nil&&current.StudentGate.Preparation!=nil&&studentACKAllowed(f.m.data,current,result.ID,result.GameDigest)
 f.m.mu.RUnlock()
 if !ready||current.StudentGate.Preparation.LobbyRoomID==""{return errPreparation}
 g:=current.StudentGate;a:=g.Admission
 // Legacy allocations have no recorded owner/order and cannot reconstruct
 // a missing room. Existing volatile terminal cleanup stays compatible.
 if a==nil||a.LobbyOwner==""||!validScoped(current,*a){return f.lobby.CloseFrozenFriends(g.Preparation.LobbyRoomID,g.MatchID)}
 owner:=auth.Principal{Scope:auth.Scope{School:a.School,Class:a.Class},StudentID:a.LobbyOwner}
 return f.lobby.RestoreClosedFriends(g.Preparation.LobbyRoomID,g.MatchID,frozenGameID(current.Game),g.Preparation.RoomRevision,owner)
}

// Confirmed fault/not-started terminal cleanup is independent of host rearm.
// A missing reply, result conflict, or unverified abort cannot release seats.
// Recover a closed tombstone even if the volatile API has been recreated.
func(f frozenStudentLobby) closeAborted(r Room)error{
 if f.m==nil||f.lobby==nil{return errPreparation}
 m:=f.m;m.mu.RLock()
 current,ok:=m.data.Rooms[r.ID]
 if !ok||m.storageFault||!studentAborted(current)||!validStudentAbort(current,*current.StudentGate.Abort)||current.StudentGate.Abort.Status==""{m.mu.RUnlock();return errPreparation}
 for _,x:=range m.data.Results{if x.Room==r.ID{m.mu.RUnlock();return errPreparation}}
 g:=current.StudentGate;a:=g.Admission
 if a==nil||!validScoped(current,*a)||g.Preparation.LobbyRoomID==""||!validStudentPreparation(current,*g.Preparation){m.mu.RUnlock();return errPreparation}
 current=cloneState(persisted{Rooms:map[string]Room{r.ID:current}}).Rooms[r.ID];m.mu.RUnlock()
 g=current.StudentGate;a=g.Admission
 if a.LobbyOwner==""{return f.lobby.CloseFrozenFriends(g.Preparation.LobbyRoomID,g.MatchID)}
 owner:=auth.Principal{Scope:auth.Scope{School:a.School,Class:a.Class},StudentID:a.LobbyOwner}
 return f.lobby.RestoreClosedFriends(g.Preparation.LobbyRoomID,g.MatchID,frozenGameID(current.Game),g.Preparation.RoomRevision,owner)
}

// Close a verified unbound cancellation without inventing a preparation,
// result, payment or refund. RestoreClosedFriends retains exact old lobby ID,
// match, revision and owner, including after API recreation.
func(f frozenStudentLobby) closePrebindCancelled(id string)error{
 if f.m==nil||f.lobby==nil{return errPreparation}
 m:=f.m;m.mu.RLock();defer m.mu.RUnlock()
 r,ok:=m.data.Rooms[id]
 if !ok||m.storageFault||!cancelledBeforeBinding(m.data,r)||r.StudentGate.Teacher!=nil{return errPreparation}
 g:=r.StudentGate;a:=g.Admission
 if a.LobbyRoomID==""||a.LobbyRevision<1||a.LobbyOwner==""||len(a.LobbyOrder)!=r.Seats{return errPreparation}
 owner:=auth.Principal{Scope:auth.Scope{School:a.School,Class:a.Class},StudentID:a.LobbyOwner}
 return f.lobby.RestoreClosedFriends(a.LobbyRoomID,g.MatchID,frozenGameID(r.Game),a.LobbyRevision,owner)
}
