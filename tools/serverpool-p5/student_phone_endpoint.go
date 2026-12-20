package main

import (
 "encoding/json"
 "io"
 "mime"
 "errors"
 "net/http"
 "strings"
 "time"
 auth "hoja.local/game-center-student-auth-candidate"
 api "hoja.local/game-center-student-auth-candidate/phoneapi"
 "hoja.local/game-center-student-auth-candidate/policy"
)

// Candidate composition only. Do not mount on any production listener.
// The two authorities must be supplied explicitly; no default permissive authority.
// Registration/cookie issuance, room freeze and host start/settlement wiring are
// separate gates. This composes existing authenticated API and admission handlers.
func newStudentPhoneEndpoint(s admissionSession, a api.Authority, g admissionAuthority, m *Main, origin string, now func()time.Time)(http.Handler,error){
 h,_,e:=newStudentPhoneEndpointParts(s,a,g,m,origin,now);return h,e
}
// Internal composition exposes the same lobby to its trusted coordinator, never to HTTP.
func newStudentPhoneEndpointParts(s admissionSession,a api.Authority,g admissionAuthority,m *Main,origin string,now func()time.Time)(http.Handler,*api.Server,error){
 if a==nil{return nil,nil,errors.New("student authority required")}
 admission,e:=newAdmissionEndpoint(s,g,m,origin,now);if e!=nil{return nil,nil,e}
 session:=func(r *http.Request)(auth.Principal,api.Self,error){
  token,status:=studentPhoneToken(r,origin)
  if status!=0{return auth.Principal{},api.Self{},errors.New("student session unavailable")}
  p,x,e:=s.Authenticate(token)
  return p,api.Self{Number:x.Number,DisplayName:x.Name},e
 }
 phone:=api.New(session,a,now)
 allowed:=map[string]bool{"bootstrap":true,"getRecoveryScope":true,"getContext":true,"listRooms":true,"createRoom":true,"joinRoom":true,"ready":true,"leaveRoom":true,"requestStart":true,"getAttempt":true,"getSettlement":true,"started":true,"reportEnd":true}
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  w.Header().Set("Cache-Control","no-store")
  w.Header().Set("Referrer-Policy","no-referrer")
  w.Header().Set("X-Content-Type-Options","nosniff")
  w.Header().Set("Content-Type","application/json")
  deny:=func(status int,reason string){w.WriteHeader(status);_ = json.NewEncoder(w).Encode(map[string]string{"state":"denied","reason":reason})}
  const prefix="/candidate/v1/"
  if !strings.HasPrefix(r.URL.Path,prefix)||r.URL.RawPath!=""||r.URL.RawQuery!=""{deny(404,"NOT_FOUND");return}
  op:=strings.TrimPrefix(r.URL.Path,prefix)
  if op!="admission"&&op!="getAdmissionPreparation"&&op!="getRoomPreparation"&&op!="getHostBarrier"&&op!="getHostOutcome"&&op!="getTeacherOffer"&&op!="getTeacherPreparation"&&!allowed[op]{deny(404,"NOT_FOUND");return}
  if _,status:=studentPhoneToken(r,origin);status!=0{deny(status,"AUTHORITY_UNAVAILABLE");return}
  if op=="getRecoveryScope"{
   // Candidate-only, cookie-authenticated non-bearer namespace. No authority
   // accepts a scope in place of a registration credential. The optional
   // interface intentionally fails closed for sessions without this capability.
   reader,ok:=s.(interface{RecoveryScope(string)(string,error)})
   if !ok{deny(404,"NOT_FOUND");return}
   mt,_,e:=mime.ParseMediaType(r.Header.Get("Content-Type"));if e!=nil||mt!="application/json"{admissionDenied(w,400);return}
   raw,e:=io.ReadAll(http.MaxBytesReader(w,r.Body,4096));var keys map[string]json.RawMessage;var q struct{Version int `json:"version"`}
   if e!=nil||uniqueControlJSON(raw)!=nil||json.Unmarshal(raw,&keys)!=nil||len(keys)!=1||keys["version"]==nil||json.Unmarshal(raw,&q)!=nil||q.Version!=1{admissionDenied(w,400);return}
   token,_:=studentPhoneToken(r,origin);scope,e:=reader.RecoveryScope(token)
   if e!=nil||!hex64(scope){admissionDenied(w,401);return}
   _=json.NewEncoder(w).Encode(map[string]any{"version":1,"scope":scope});return
  }
  if op=="bootstrap"{
   // Read-only status for an already authenticated registration. Enrollment
   // and cookie issuance remain separate; never trust browser identity.
   mt,_,e:=mime.ParseMediaType(r.Header.Get("Content-Type"));if e!=nil||mt!="application/json"{admissionDenied(w,400);return}
   raw,e:=io.ReadAll(http.MaxBytesReader(w,r.Body,4096));var keys map[string]json.RawMessage;var q struct{Version int `json:"version"`}
   if e!=nil||uniqueControlJSON(raw)!=nil||json.Unmarshal(raw,&keys)!=nil||len(keys)!=1||keys["version"]==nil||json.Unmarshal(raw,&q)!=nil||q.Version!=1{admissionDenied(w,400);return}
   p,self,e:=session(r);if e!=nil||!validID(p.Scope.School)||!validID(p.Scope.Class)||!validID(p.StudentID)||self.Number<1||self.Number>150||self.DisplayName==""||len([]rune(self.DisplayName))>100{admissionDenied(w,401);return}
   _=json.NewEncoder(w).Encode(map[string]any{"version":1,"registration":"registered","serverNowMs":now().UnixMilli(),"self":self});return
  }
  if op=="admission"{admission.ServeHTTP(w,r);return}
  if op=="getTeacherPreparation"{
   reader,ok:=a.(interface{TeacherPreparation(auth.Principal,string)(admissionGrant,error)})
   if !ok{deny(404,"NOT_FOUND");return}
   token,_:=studentPhoneToken(r,origin);p,self,e:=s.Authenticate(token);if e!=nil{admissionDenied(w,401);return}
   mt,_,e:=mime.ParseMediaType(r.Header.Get("Content-Type"));if e!=nil||mt!="application/json"{admissionDenied(w,400);return}
   raw,e:=io.ReadAll(http.MaxBytesReader(w,r.Body,4096));var keys map[string]json.RawMessage;var q struct{Version int `json:"version"`;OfferID string `json:"offerId"`}
   if e!=nil||uniqueControlJSON(raw)!=nil||json.Unmarshal(raw,&keys)!=nil||len(keys)!=2||keys["version"]==nil||keys["offerId"]==nil||json.Unmarshal(raw,&q)!=nil||q.Version!=1||!validID(q.OfferID){admissionDenied(w,400);return}
   v,err:=reader.TeacherPreparation(p,q.OfferID)
   after,afterSelf,e:=s.Authenticate(token);if e!=nil||after!=p||afterSelf!=self{admissionDenied(w,401);return}
   if err!=nil||!hex48(v.AttemptID)||!hex48(v.AdmissionID)||!validID(v.MatchID)||!isBoundGame(v.GameID)||v.ExpiresAt<=now().UnixMilli(){admissionDenied(w,200);return}
   _=json.NewEncoder(w).Encode(map[string]any{"version":1,"state":"ready","offerId":q.OfferID,"attemptId":v.AttemptID,"admissionId":v.AdmissionID,"matchId":v.MatchID,"gameId":v.GameID,"expiresAt":v.ExpiresAt});return
  }
  if op=="getTeacherOffer"{
   reader,ok:=a.(interface{TeacherInvitation(auth.Principal)(policy.TeacherInvitation,error)})
   if !ok{deny(404,"NOT_FOUND");return}
   token,_:=studentPhoneToken(r,origin);p,self,e:=s.Authenticate(token);if e!=nil{admissionDenied(w,401);return}
   mt,_,e:=mime.ParseMediaType(r.Header.Get("Content-Type"));if e!=nil||mt!="application/json"{admissionDenied(w,400);return}
   raw,e:=io.ReadAll(http.MaxBytesReader(w,r.Body,4096));var keys map[string]json.RawMessage;var q struct{Version int `json:"version"`}
   if e!=nil||uniqueControlJSON(raw)!=nil||json.Unmarshal(raw,&keys)!=nil||len(keys)!=1||keys["version"]==nil||json.Unmarshal(raw,&q)!=nil||q.Version!=1{admissionDenied(w,400);return}
   v,err:=reader.TeacherInvitation(p)
   after,afterSelf,e:=s.Authenticate(token);if e!=nil||after!=p||afterSelf!=self{admissionDenied(w,401);return}
   n:=now().UnixMilli()
   if err!=nil||!validID(v.OfferID)||!validID(v.MatchID)||(v.GameID!="bubble"&&v.GameID!="hockey")||v.StartBy<=n||v.StopAt<=v.StartBy||v.StopAt-v.StartBy>3600000{
    _=json.NewEncoder(w).Encode(map[string]any{"version":1,"state":"none","serverNowMs":n});return
   }
   _=json.NewEncoder(w).Encode(map[string]any{"version":1,"state":"offered","serverNowMs":n,"offerId":v.OfferID,"matchId":v.MatchID,"gameId":v.GameID,"startBy":v.StartBy,"stopAt":v.StopAt});return
  }
  if op=="getHostBarrier"{
   reader,ok:=a.(interface{HostBarrier(auth.Principal,string,string,string)studentHostBarrier})
   if !ok{deny(404,"NOT_FOUND");return}
   token,_:=studentPhoneToken(r,origin);p,self,e:=s.Authenticate(token);if e!=nil{admissionDenied(w,401);return}
   mt,_,e:=mime.ParseMediaType(r.Header.Get("Content-Type"));if e!=nil||mt!="application/json"{admissionDenied(w,400);return}
   raw,e:=io.ReadAll(http.MaxBytesReader(w,r.Body,4096));var keys map[string]json.RawMessage
   var q struct{Version int `json:"version"`;AttemptID string `json:"attemptId"`;GrantID string `json:"grantId"`;SessionID string `json:"sessionId"`}
   if e!=nil||uniqueControlJSON(raw)!=nil||json.Unmarshal(raw,&keys)!=nil||len(keys)!=4||keys["version"]==nil||keys["attemptId"]==nil||keys["grantId"]==nil||keys["sessionId"]==nil||json.Unmarshal(raw,&q)!=nil||q.Version!=1||!validID(q.AttemptID)||!hex64(q.GrantID)||!hex48(q.SessionID){admissionDenied(w,400);return}
   v:=reader.HostBarrier(p,q.AttemptID,q.GrantID,q.SessionID)
   after,afterSelf,e:=s.Authenticate(token);if e!=nil||after!=p||afterSelf!=self{admissionDenied(w,401);return}
   _=json.NewEncoder(w).Encode(v);return
  }
  if op=="getHostOutcome"{
   reader,ok:=a.(interface{HostOutcome(auth.Principal,string,string,string)studentHostOutcome})
   if !ok{deny(404,"NOT_FOUND");return}
   token,_:=studentPhoneToken(r,origin);p,self,e:=s.Authenticate(token);if e!=nil{admissionDenied(w,401);return}
   mt,_,e:=mime.ParseMediaType(r.Header.Get("Content-Type"));if e!=nil||mt!="application/json"{admissionDenied(w,400);return}
   raw,e:=io.ReadAll(http.MaxBytesReader(w,r.Body,4096));var keys map[string]json.RawMessage
   var q struct{Version int `json:"version"`;AttemptID string `json:"attemptId"`;GrantID string `json:"grantId"`;MatchID string `json:"matchId"`}
   if e!=nil||uniqueControlJSON(raw)!=nil||json.Unmarshal(raw,&keys)!=nil||len(keys)!=4||keys["version"]==nil||keys["attemptId"]==nil||keys["grantId"]==nil||keys["matchId"]==nil||json.Unmarshal(raw,&q)!=nil||q.Version!=1||!validID(q.AttemptID)||!hex64(q.GrantID)||!validID(q.MatchID){admissionDenied(w,400);return}
   v:=reader.HostOutcome(p,q.AttemptID,q.GrantID,q.MatchID)
   after,afterSelf,e:=s.Authenticate(token);if e!=nil||after!=p||afterSelf!=self{admissionDenied(w,401);return}
   _=json.NewEncoder(w).Encode(v);return
  }
  if op=="getAdmissionPreparation"{
   // Optional candidate-only read port. No student mutation creates a reservation.
   reader,ok:=g.(interface{lookup(auth.Principal,string)(admissionGrant,error)})
   if !ok{deny(404,"NOT_FOUND");return}
   token,_:=studentPhoneToken(r,origin);principal,self,e:=s.Authenticate(token)
   if e!=nil{admissionDenied(w,401);return}
   mt,_,e:=mime.ParseMediaType(r.Header.Get("Content-Type"));if e!=nil||mt!="application/json"{admissionDenied(w,400);return}
   raw,e:=io.ReadAll(http.MaxBytesReader(w,r.Body,4096));var keys map[string]json.RawMessage
   var q struct{Version int `json:"version"`;AttemptID string `json:"attemptId"`}
   if e!=nil||uniqueControlJSON(raw)!=nil||json.Unmarshal(raw,&keys)!=nil||len(keys)!=2||keys["version"]==nil||keys["attemptId"]==nil||json.Unmarshal(raw,&q)!=nil||q.Version!=1||!validID(q.AttemptID){admissionDenied(w,400);return}
   v,e:=reader.lookup(principal,q.AttemptID)
   if e!=nil||v.AttemptID!=q.AttemptID||!hex48(v.AdmissionID)||!validID(v.MatchID)||!validID(v.GameID)||v.ExpiresAt<=now().UnixMilli(){admissionDenied(w,200);return}
   after,afterSelf,e:=s.Authenticate(token)
   if e!=nil||after!=principal||afterSelf!=self{admissionDenied(w,401);return}
   _=json.NewEncoder(w).Encode(map[string]any{"version":1,"state":"ready","attemptId":v.AttemptID,"admissionId":v.AdmissionID,"matchId":v.MatchID,"gameId":v.GameID,"expiresAt":v.ExpiresAt})
   return
  }
  if op=="getRoomPreparation"{
   // Optional candidate-only read port. No student mutation creates a reservation.
   reader,ok:=g.(interface{lookupRoom(auth.Principal,string)(admissionGrant,error)})
   if !ok{deny(404,"NOT_FOUND");return}
   token,_:=studentPhoneToken(r,origin);principal,self,e:=s.Authenticate(token)
   if e!=nil{admissionDenied(w,401);return}
   mt,_,e:=mime.ParseMediaType(r.Header.Get("Content-Type"));if e!=nil||mt!="application/json"{admissionDenied(w,400);return}
   raw,e:=io.ReadAll(http.MaxBytesReader(w,r.Body,4096));var keys map[string]json.RawMessage
   var q struct{Version int `json:"version"`;RoomID string `json:"roomId"`}
   if e!=nil||uniqueControlJSON(raw)!=nil||json.Unmarshal(raw,&keys)!=nil||len(keys)!=2||keys["version"]==nil||keys["roomId"]==nil||json.Unmarshal(raw,&q)!=nil||q.Version!=1||!validID(q.RoomID){admissionDenied(w,400);return}
   v,e:=reader.lookupRoom(principal,q.RoomID)
   if e!=nil||!hex48(v.AttemptID)||!hex48(v.AdmissionID)||!validID(v.MatchID)||!validID(v.GameID)||v.ExpiresAt<=now().UnixMilli(){admissionDenied(w,200);return}
   after,afterSelf,e:=s.Authenticate(token)
   if e!=nil||after!=principal||afterSelf!=self{admissionDenied(w,401);return}
   _=json.NewEncoder(w).Encode(map[string]any{"version":1,"state":"ready","attemptId":v.AttemptID,"admissionId":v.AdmissionID,"matchId":v.MatchID,"gameId":v.GameID,"expiresAt":v.ExpiresAt})
   return
  }
  phone.ServeHTTP(w,r)
 }),phone,nil
}

func studentPhoneToken(r *http.Request,origin string)(string,int){
 origins:=r.Header.Values("Origin")
 if r.Method!="POST"||r.TLS==nil||"https://"+r.Host!=origin||len(origins)!=1||origins[0]!=origin||len(r.Header.Values("Authorization"))!=0{return "",403}
 for k:=range r.Header{v:=strings.ToLower(k);if v=="forwarded"||strings.HasPrefix(v,"x-forwarded-"){return "",403}}
 sites:=r.Header.Values("Sec-Fetch-Site");if len(sites)>1||len(sites)==1&&sites[0]!="same-origin"{return "",403}
 n:=0;token:="";for _,c:=range r.Cookies(){if c.Name=="__Host-hoja-student"{n++;token=c.Value}}
 if n!=1||len(token)!=64{return "",401}
 for _,c:=range token{if !strings.ContainsRune("0123456789abcdef",c){return "",401}}
 return token,0
}
