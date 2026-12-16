package main

import (
 "encoding/json"
 "errors"
 "net/http"
 "strings"
 "time"
 auth "hoja.local/game-center-student-auth-candidate"
 api "hoja.local/game-center-student-auth-candidate/phoneapi"
)

// Candidate composition only. Do not mount on any production listener.
// The two authorities must be supplied explicitly; no default permissive authority.
// Registration/cookie issuance, room freeze and host start/settlement wiring are
// separate gates. This composes existing authenticated API and admission handlers.
func newStudentPhoneEndpoint(s admissionSession, a api.Authority, g admissionAuthority, m *Main, origin string, now func()time.Time)(http.Handler,error){
 if a==nil{return nil,errors.New("student authority required")}
 admission,e:=newAdmissionEndpoint(s,g,m,origin,now);if e!=nil{return nil,e}
 session:=func(r *http.Request)(auth.Principal,api.Self,error){
  token,status:=studentPhoneToken(r,origin)
  if status!=0{return auth.Principal{},api.Self{},errors.New("student session unavailable")}
  p,x,e:=s.Authenticate(token)
  return p,api.Self{Number:x.Number,DisplayName:x.Name},e
 }
 phone:=api.New(session,a,now)
 allowed:=map[string]bool{"getContext":true,"listRooms":true,"createRoom":true,"joinRoom":true,"ready":true,"leaveRoom":true,"requestStart":true,"getAttempt":true,"getSettlement":true,"started":true,"reportEnd":true}
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  w.Header().Set("Cache-Control","no-store")
  w.Header().Set("Referrer-Policy","no-referrer")
  w.Header().Set("X-Content-Type-Options","nosniff")
  w.Header().Set("Content-Type","application/json")
  deny:=func(status int,reason string){w.WriteHeader(status);_ = json.NewEncoder(w).Encode(map[string]string{"state":"denied","reason":reason})}
  const prefix="/candidate/v1/"
  if !strings.HasPrefix(r.URL.Path,prefix)||r.URL.RawPath!=""||r.URL.RawQuery!=""{deny(404,"NOT_FOUND");return}
  op:=strings.TrimPrefix(r.URL.Path,prefix)
  if op!="admission"&&!allowed[op]{deny(404,"NOT_FOUND");return}
  if _,status:=studentPhoneToken(r,origin);status!=0{deny(status,"AUTHORITY_UNAVAILABLE");return}
  if op=="admission"{admission.ServeHTTP(w,r);return}
  phone.ServeHTTP(w,r)
 }),nil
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
