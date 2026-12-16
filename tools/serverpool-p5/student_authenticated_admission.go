package main

import (
 "encoding/json"
 "errors"
 "io"
 "mime"
 "net/http"
 "net/url"
 "strings"
 "time"
 auth "hoja.local/game-center-student-auth-candidate"
)

// Candidate handler, intentionally not mounted on any existing listener.
// Transport must supply a private HTTPS origin and a pre-established registered
// browser credential. No production enrollment, cookie issue or host URL here.
type admissionSession interface{Authenticate(string)(auth.Principal,auth.Self,error)}
// Admission authorization is a pre-start reservation capability, NOT a paid launch grant.
// It can be issued before debit so the host can establish all connected seats.
type admissionGrant struct{RoomID,AttemptID,AdmissionID,MatchID,GameID string; ExpiresAt int64}
type admissionAuthority interface{
 AdmissionFor(auth.Principal,string,string)(admissionGrant,error)
}
type admissionEndpoint struct{
 sessions admissionSession
 grants admissionAuthority
 p5 *Main
 origin string
 now func()time.Time
}
func newAdmissionEndpoint(s admissionSession,a admissionAuthority,m *Main,origin string,now func()time.Time)(http.Handler,error){
 u,e:=url.Parse(origin)
 if e!=nil||u.Scheme!="https"||u.Host==""||u.User!=nil||u.Path!=""||u.RawQuery!=""||u.Fragment!=""||s==nil||a==nil||m==nil||now==nil{return nil,errors.New("admission transport unavailable")}
 return &admissionEndpoint{s,a,m,origin,now},nil
}
func admissionDenied(w http.ResponseWriter,status int){w.WriteHeader(status);_ = json.NewEncoder(w).Encode(map[string]any{"version":1,"state":"denied","reason":"ADMISSION_UNAVAILABLE"})}
func(e *admissionEndpoint)ServeHTTP(w http.ResponseWriter,r *http.Request){
 w.Header().Set("Cache-Control","no-store");w.Header().Set("Pragma","no-cache");w.Header().Set("Referrer-Policy","no-referrer");w.Header().Set("X-Content-Type-Options","nosniff");w.Header().Set("Content-Type","application/json")
 if r.Method!="POST"||r.URL.Path!="/candidate/v1/admission"||r.URL.RawQuery!=""||r.TLS==nil||"https://"+r.Host!=e.origin||r.Header.Get("Origin")!=e.origin||r.Header.Get("Authorization")!=""{admissionDenied(w,403);return}
 for k:=range r.Header{v:=strings.ToLower(k);if v=="forwarded"||strings.HasPrefix(v,"x-forwarded-"){admissionDenied(w,403);return}}
 if site:=r.Header.Get("Sec-Fetch-Site");site!=""&&site!="same-origin"{admissionDenied(w,403);return}
 // Exactly one cookie. The fixture creates it; actual browser issuance/revoke
 // and TLS trust are separate gates. Never accept identity in request JSON.
 count:=0;token:="";for _,c:=range r.Cookies(){if c.Name=="__Host-hoja-student"{count++;token=c.Value}}
 if count!=1||len(token)!=64{admissionDenied(w,401);return}
 p,self,err:=e.sessions.Authenticate(token);if err!=nil{admissionDenied(w,401);return}
 mt,_,err:=mime.ParseMediaType(r.Header.Get("Content-Type"));if err!=nil||mt!="application/json"{admissionDenied(w,400);return}
 raw,err:=io.ReadAll(http.MaxBytesReader(w,r.Body,4096));var fields map[string]json.RawMessage
 var q struct{Version int `json:"version"`;AttemptID string `json:"attemptId"`;AdmissionID string `json:"admissionId"`}
 if err!=nil||uniqueControlJSON(raw)!=nil||json.Unmarshal(raw,&fields)!=nil||len(fields)!=3||fields["version"]==nil||fields["attemptId"]==nil||fields["admissionId"]==nil||json.Unmarshal(raw,&q)!=nil||q.Version!=1||!validID(q.AttemptID)||!validID(q.AdmissionID){admissionDenied(w,400);return}
 g,err:=e.grants.AdmissionFor(p,q.AttemptID,q.AdmissionID)
 if err!=nil||g.AttemptID!=q.AttemptID||g.AdmissionID!=q.AdmissionID||!validID(g.MatchID)||g.ExpiresAt<=e.now().UnixMilli(){admissionDenied(w,403);return}
 principal:=scopedPrincipal{School:p.Scope.School,Class:p.Scope.Class,StudentID:p.StudentID,AttemptID:q.AttemptID}
 e.p5.mu.RLock()
 room,ok:=e.p5.data.Rooms[g.RoomID];member,found:=scopedMember(room,principal)
 authorized:=ok&&found&&room.StudentGate!=nil&&room.StudentGate.MatchID==g.MatchID&&room.Game==g.GameID&&member.Number==self.Number&&member.Name==self.Name
 e.p5.mu.RUnlock()
 if !authorized{admissionDenied(w,403);return}
 seat,err:=e.p5.scopedSeat(g.RoomID,principal,true);if err!=nil{admissionDenied(w,409);return}
 // Recheck revocation and authorization after the signed host round trip.
 after,afterSelf,err:=e.sessions.Authenticate(token);if err!=nil||after!=p||afterSelf!=self{admissionDenied(w,401);return}
 again,err:=e.grants.AdmissionFor(p,q.AttemptID,q.AdmissionID);if err!=nil||again!=g||again.ExpiresAt<=e.now().UnixMilli(){admissionDenied(w,403);return}
 if recorder,ok:=e.grants.(interface{recordAdmissionSession(auth.Principal,admissionGrant,scopedSeatReply)error});ok{
  if recorder.recordAdmissionSession(p,g,seat)!=nil{admissionDenied(w,409);return}
  after,afterSelf,err=e.sessions.Authenticate(token);if err!=nil||after!=p||afterSelf!=self{admissionDenied(w,401);return}
 }
 // Credential handoff envelope only; no host URL, redirect or raw roster.
 // A real protected game renderer transport remains unimplemented.
 _ = json.NewEncoder(w).Encode(map[string]any{"version":1,"state":"ready","attemptId":q.AttemptID,"admissionId":q.AdmissionID,"matchId":g.MatchID,"sessionId":seat.SessionID,"playerToken":seat.PlayerToken})
}
