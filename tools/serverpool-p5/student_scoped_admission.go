package main

import (
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "errors"
 "sort"
 "strings"
)

// Internal candidate input, populated only by a future authenticated phone
// coordinator. Stable IDs never go to the host, and secrets never go to disk.
type scopedStudent struct{
 StudentID string `json:"studentId"`
 AttemptID string `json:"attemptId"`
 Number int `json:"number"`
 Name string `json:"name"`
 RequestID string `json:"requestId"`
}
type scopedAdmission struct{
 LobbyRoomID string `json:"lobbyRoomId,omitempty"`
 LobbyRevision int `json:"lobbyRevision,omitempty"`
 School string `json:"school"`
 Class string `json:"class"`
 Members []scopedStudent `json:"members"`
 RosterDigest string `json:"rosterDigest"`
 RegistrationRevision string `json:"registrationRevision,omitempty"`
 RegistrationProofs map[string]string `json:"registrationProofs,omitempty"`
 LobbyOwner string `json:"lobbyOwner,omitempty"`
 LobbyOrder []string `json:"lobbyOrder,omitempty"`
}
type scopedPrincipal struct{School,Class,StudentID,AttemptID string}
type scopedSeatReply struct{
 ID string `json:"id"`
 SessionID string `json:"sessionId"`
 ClassSessionID string `json:"classSessionId,omitempty"`
 PlayerToken string `json:"playerToken"`
 Number int `json:"number"`
 Name string `json:"name"`
 ClassID string `json:"classId"`
}
func scopedDigest(m []scopedStudent)string{
 ids:=make([]string,len(m));for i,v:=range m{ids[i]=v.StudentID};sort.Strings(ids)
 raw,_:=json.Marshal(ids);x:=sha256.Sum256(raw);return hex.EncodeToString(x[:])
}
func validScoped(r Room,a scopedAdmission)bool{
 if (a.LobbyRoomID==""&&a.LobbyRevision!=0||a.LobbyRoomID!=""&&(!validID(a.LobbyRoomID)||a.LobbyRevision<1))|| (r.Game!=boundGame&&r.Game!=hockeyGameID)||r.Game==hockeyGameID&&r.Seats%2!=0||!validID(a.School)||!validID(a.Class)||len(a.Members)!=r.Seats||len(a.Members)<2||len(a.Members)>22||a.RosterDigest!=scopedDigest(a.Members){return false}
 ids,attempts,requests,numbers:=map[string]bool{},map[string]bool{},map[string]bool{},map[int]bool{}
 for _,v:=range a.Members{
  if !validID(v.StudentID)||!validID(v.AttemptID)||!hex48(v.RequestID)||v.Number<1||v.Number>150||strings.TrimSpace(v.Name)==""||len([]rune(v.Name))>64||ids[v.StudentID]||attempts[v.AttemptID]||requests[v.RequestID]||numbers[v.Number]{return false}
  ids[v.StudentID]=true;attempts[v.AttemptID]=true;requests[v.RequestID]=true;numbers[v.Number]=true
 };
 // Legacy allocations remain readable but cannot be restored as new rooms.
 if a.LobbyOwner!=""||len(a.LobbyOrder)>0{
  if !ids[a.LobbyOwner]||len(a.LobbyOrder)!=len(a.Members)||a.RegistrationRevision==""{return false}
  order:=map[string]bool{};for _,v:=range a.LobbyOrder{if !ids[v]||order[v]{return false};order[v]=true}
 }
 // Legacy candidates have neither field. Partial or extra evidence is invalid.
 if a.RegistrationRevision==""&&a.RegistrationProofs==nil{return true}
 if a.LobbyRoomID==""||!hex64(a.RegistrationRevision)||len(a.RegistrationProofs)!=len(a.Members){return false}
 for _,v:=range a.Members{if !hex64(a.RegistrationProofs[v.StudentID]){return false}}
 return true
}
func(m *Main) configureScopedAdmission(roomID string,a scopedAdmission,verified bool)error{
 if !verified{return errors.New("admission authority required")}
 a.Members=append([]scopedStudent(nil),a.Members...)
 a.LobbyOrder=append([]string(nil),a.LobbyOrder...)
 if a.RegistrationProofs!=nil{p:=map[string]string{};for k,v:=range a.RegistrationProofs{p[k]=v};a.RegistrationProofs=p}
 sort.Slice(a.Members,func(i,j int)bool{return a.Members[i].Number<a.Members[j].Number})
 return m.change(func(d *persisted)(bool,error){
  r,ok:=d.Rooms[roomID];if !ok||r.StudentGate==nil||!validScoped(r,a){return false,errors.New("invalid scoped roster")}
  if r.StudentGate.Admission!=nil{old,_:=json.Marshal(r.StudentGate.Admission);next,_:=json.Marshal(a);if bytes.Equal(old,next){return false,nil};return false,errors.New("scoped roster conflict")}
  if r.Binding!=nil||r.Active||r.Complete||r.Quarantined||r.StudentGate.Payment!=nil{return false,errors.New("scoped roster locked")}
  for _,other:=range d.Rooms{if other.ID==roomID||other.StudentGate==nil||other.StudentGate.Admission==nil{continue}
   prev:=other.StudentGate.Admission
   if studentModeConflict(*d,other,a,r.StudentGate.Teacher!=nil){return false,errors.New("student allocated to other mode")}
   if a.LobbyRoomID!=""&&prev.LobbyRoomID==a.LobbyRoomID{return false,errors.New("lobby assigned")}
   if a.LobbyRoomID==""{continue};for _,x:=range a.Members{for _,y:=range prev.Members{if x.AttemptID==y.AttemptID||x.RequestID==y.RequestID{return false,errors.New("seat assignment reused")}}}
  }
  g:=*r.StudentGate;g.Admission=&a;r.StudentGate=&g;d.Rooms[roomID]=r;return true,nil
 })
}
// Exact frozen linked roster. P5, not the requesting student, supplies names/numbers.
func scopedSetupMatches(r Room,raw json.RawMessage)bool{
 a:=r.StudentGate.Admission
 var v struct{Mode string `json:"mode"`;Classes []struct{Label string `json:"label"`;Capacity int `json:"capacity"`;Roster []struct{Number int `json:"number"`;Name string `json:"name"`} `json:"roster"`} `json:"classes"`;DurationMS int `json:"durationMs"`;Expected *int `json:"expected"`}
 if uniqueControlJSON(raw)!=nil||json.Unmarshal(raw,&v)!=nil||v.Mode!="individual"||len(v.Classes)!=1||v.Expected==nil||*v.Expected!=r.Seats||v.Classes[0].Capacity!=r.Seats||len(v.Classes[0].Roster)!=r.Seats{return false}
 for i,x:=range v.Classes[0].Roster{p:=a.Members[i];if x.Number!=p.Number||x.Name!=p.Name{return false}}
 return true
}
func scopedMember(r Room,p scopedPrincipal)(scopedStudent,bool){
 if r.StudentGate==nil||r.StudentGate.Admission==nil||r.Binding==nil||r.Complete||r.Quarantined{return scopedStudent{},false}
 a:=r.StudentGate.Admission;if p.School!=a.School||p.Class!=a.Class{return scopedStudent{},false}
 for _,x:=range a.Members{if p.StudentID==x.StudentID&&p.AttemptID==x.AttemptID{return x,true}}
 return scopedStudent{},false
}
func(m *Main) scopedSeat(roomID string,p scopedPrincipal,verified bool)(scopedSeatReply,error){
 var zero scopedSeatReply
 if !verified{return zero,errors.New("admission authority required")}
 m.mu.RLock();r,ok:=m.data.Rooms[roomID];x,member:=scopedMember(r,p);sess:=m.sessions[r.Server];live:=m.liveLocked(r.Server);m.mu.RUnlock()
 if !ok||!member||!live||sess.Boot!=r.ServerBoot||sess.Epoch!=r.ServerEpoch{return zero,errors.New("admission unavailable")}
 body,_:=json.Marshal(map[string]any{"sessionId":r.Binding.GameSessionID,"classId":"A","number":x.Number,"requestId":x.RequestID})
 // Signed TLS only. Deliberately not gameMutation: no bearer token in durable receipt.
 out,e:=m.callGameControl(r.Server,roomID,"scopedSeat",body,"",sess)
 if e!=nil||out.Status!="ok"{return zero,errors.New("admission unavailable")}
 var v scopedSeatReply
 if uniqueControlJSON(out.Payload)!=nil||json.Unmarshal(out.Payload,&v)!=nil||!hex48(v.ID)||!hex48(v.PlayerToken)||!scopedSessionMatches(r,v)||v.ClassID!="A"||v.Number!=x.Number||v.Name!=x.Name{return zero,errors.New("admission binding mismatch")}
 m.mu.RLock();defer m.mu.RUnlock();cur:=m.data.Rooms[roomID];again,ok:=scopedMember(cur,p)
 if !ok||again!=x||!scopedSessionMatches(cur,v)||!m.liveLocked(cur.Server)||m.sessions[cur.Server].Epoch!=sess.Epoch{return zero,errors.New("admission changed")}
 return v,nil
}

func scopedSessionMatches(r Room,v scopedSeatReply)bool{
 if r.Binding==nil{return false};if r.Game==hockeyGameID{return v.ClassSessionID==r.Binding.GameSessionID&&hex48(v.SessionID)&&v.SessionID!=v.ClassSessionID};return v.ClassSessionID==""&&v.SessionID==r.Binding.GameSessionID
}
