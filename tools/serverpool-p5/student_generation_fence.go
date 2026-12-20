package main

import (
 "bytes"
 "encoding/json"
 "io"
 "net/http"
 "strings"
 "time"
 auth "hoja.local/game-center-student-auth-candidate"
 api "hoja.local/game-center-student-auth-candidate/phoneapi"
)

const recoveryScopeHeader = "X-Hoja-Recovery-Scope"

// Isolated opt-in constructor. Neither production nor the old candidate endpoint
// is mounted or silently upgraded. Synchronous authority callbacks must not
// perform registration writers or wait on them; lock-order and HTTP deadlines
// require separate production review.
func newFencedStudentPhoneEndpointParts(s *auth.Service,a api.Authority,g admissionAuthority,m *Main,origin string,now func()time.Time)(http.Handler,*api.Server,error){
 h,p,e:=newStudentPhoneEndpointParts(s,a,g,m,origin,now)
 if e!=nil{return nil,nil,e}
 return fenceStudentPhoneEndpoint(s,h,origin),p,nil
}
func fenceStudentPhoneEndpoint(s *auth.Service,next http.Handler,origin string)http.Handler{
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  deny:=func(status int){
   w.Header().Set("Cache-Control","no-store")
   w.Header().Set("Referrer-Policy","no-referrer")
   w.Header().Set("X-Content-Type-Options","nosniff")
   w.Header().Set("Content-Type","application/json")
   w.WriteHeader(status)
   _=json.NewEncoder(w).Encode(map[string]string{"state":"denied","reason":"AUTHORITY_UNAVAILABLE"})
  }
  if !strings.HasPrefix(r.URL.Path,"/candidate/v1/")||r.URL.RawPath!=""||r.URL.RawQuery!=""{deny(404);return}
  token,status:=studentPhoneToken(r,origin);if status!=0{deny(status);return}
  values:=r.Header.Values(recoveryScopeHeader)
  // Initial namespace discovery is the only unbound operation. It does not
  // disclose the name, roster, room or balance, nor grant an action.
  if r.URL.Path=="/candidate/v1/getRecoveryScope"&&len(values)==0{next.ServeHTTP(w,r);return}
  if len(values)!=1||!hex64(values[0]){deny(401);return}
  // Parse/cap the byte stream outside the lifecycle fence. On a real listener
  // bounded read/write deadlines are also necessary.
  raw,e:=io.ReadAll(http.MaxBytesReader(w,r.Body,16384));r.Body.Close()
  if e!=nil{deny(400);return}
  r.Body=io.NopCloser(bytes.NewReader(raw))
  if e=s.WithRecoveryScope(token,values[0],func(){next.ServeHTTP(w,r)});e!=nil{deny(401);return}
 })
}
