// Isolated registration/session candidate; no HTTP, real board or APK integration.
// Authority is injected by the trusted caller. This is NOT an authentication boundary.
package studentauth

import (
 "crypto/rand"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "regexp"
 "sort"
 "sync"
 "time"
)

var (
 ErrDenied=errors.New("denied")
 ErrExpired=errors.New("expired")
 ErrConflict=errors.New("already registered")
 ErrStale=errors.New("roster stale")
 ErrStorage=errors.New("storage unavailable")
 validID=regexp.MustCompile("^[A-Za-z0-9_-]{1,160}$")
 validHash=regexp.MustCompile("^[0-9a-f]{64}$")
)
type Scope struct { School, Class string }
type Teacher struct { Scope Scope; Verified bool }
type Student struct { ID, Name string; Number int; Excluded bool }
type Choice struct { SelectionID, Name string; Number int }
type Self struct { Name string; Number int }
type Principal struct { Scope Scope; StudentID string }
type binding struct { Scope Scope; StudentID string; Hash string }
type disk struct { Version int; Bindings []binding }
type roster struct { Revision string; Students map[string]Student }
type window struct { Scope Scope; Revision, Hash string; Expires time.Time; Choices map[string]string }
type claim struct { Scope Scope; WindowHash, Revision string; Expires time.Time }
type Service struct {
 // Candidate generation fence: outer lifecycle gate; always acquire before mu.
 lifecycle sync.RWMutex
 mu sync.Mutex
 path string
 now func()time.Time
 data disk
 fault bool
 rosters map[Scope]roster
 windows map[Scope]window
 claims map[string]claim
}
func scopeOK(s Scope)bool{return validID.MatchString(s.School)&&validID.MatchString(s.Class)}
func teacherOK(t Teacher)bool{return t.Verified&&scopeOK(t.Scope)}
func hash(s string)string{v:=sha256.Sum256([]byte(s));return hex.EncodeToString(v[:])}
func secret()(string,error){b:=make([]byte,32);if _,e:=rand.Read(b);e!=nil{return "",e};return hex.EncodeToString(b),nil}
func validDisk(d disk)bool{
 if d.Version!=1{return false}
 seenHash:=map[string]bool{};seenStudent:=map[Principal]bool{}
 for _,b:=range d.Bindings{p:=Principal{b.Scope,b.StudentID};if !scopeOK(b.Scope)||!validID.MatchString(b.StudentID)||!validHash.MatchString(b.Hash)||seenHash[b.Hash]||seenStudent[p]{return false};seenHash[b.Hash]=true;seenStudent[p]=true}
 return true
}
// One service writer per file. Never open two active writers; no process-lock claim.
// Missing file is permitted ONLY with explicit initialization, to avoid reset on loss.
func Open(path string, init bool, now func()time.Time)(*Service,error){
 if now==nil{return nil,ErrDenied}
 s:=&Service{path:path,now:now,rosters:map[Scope]roster{},windows:map[Scope]window{},claims:map[string]claim{}}
 f,e:=os.Open(path)
 if os.IsNotExist(e)&&init{s.data=disk{Version:1,Bindings:[]binding{}};if e=s.save(s.data);e!=nil{return nil,e};return s,nil}
 if e!=nil{return nil,ErrStorage}
 defer f.Close()
 dec:=json.NewDecoder(io.LimitReader(f,4<<20));dec.DisallowUnknownFields()
 if dec.Decode(&s.data)!=nil||dec.Decode(new(any))!=io.EOF||!validDisk(s.data){return nil,ErrStorage}
 return s,nil
}
func(s *Service)save(d disk)error{
 // All writes are under mutex, except initialization before exposure.
 b,e:=json.Marshal(d);if e!=nil{return ErrStorage}
 f,e:=os.CreateTemp(filepath.Dir(s.path),".student-auth-");if e!=nil{return ErrStorage}
 name:=f.Name();defer os.Remove(name)
 if _,e=f.Write(b);e!=nil{f.Close();return ErrStorage}
 if e=f.Sync();e!=nil{f.Close();return ErrStorage}
 if e=f.Close();e!=nil{return ErrStorage}
 if e=os.Rename(name,s.path);e!=nil{return ErrStorage}
 dir,e:=os.Open(filepath.Dir(s.path));if e!=nil{s.fault=true;return ErrStorage}
 e=dir.Sync();dir.Close();if e!=nil{s.fault=true;return ErrStorage}
 s.data=d;return nil
}
// Trusted board roster sync. In production this must be fresh, authenticated,
// scoped and bound to transport epoch. No student calls this method.
func(s *Service)SetRoster(t Teacher, revision string, students []Student)error{
 s.lifecycle.Lock();defer s.lifecycle.Unlock()
 s.mu.Lock();defer s.mu.Unlock()
 if s.fault{return ErrStorage};if !teacherOK(t)||!validHash.MatchString(revision)||len(students)>150{return ErrDenied}
 m:=map[string]Student{};numbers:=map[int]bool{}
 for _,p:=range students{if !validID.MatchString(p.ID)||p.Name==""||len(p.Name)>160||p.Number<1||p.Number>150||numbers[p.Number]{return ErrDenied};if _,ok:=m[p.ID];ok{return ErrDenied};m[p.ID]=p;numbers[p.Number]=true}
 if old,ok:=s.rosters[t.Scope];ok&&old.Revision==revision{
  if len(old.Students)!=len(m){return ErrStale};for k,v:=range m{if old.Students[k]!=v{return ErrStale}}
 }else{s.close(t.Scope)}
 s.rosters[t.Scope]=roster{revision,m};return nil
}
func(s *Service)close(scope Scope){delete(s.windows,scope);for k,c:=range s.claims{if c.Scope==scope{delete(s.claims,k)}}}
func(s *Service)CloseRegistration(t Teacher)error{
 s.mu.Lock();defer s.mu.Unlock();if !teacherOK(t){return ErrDenied};s.close(t.Scope);return nil
}
// Shared QR is a short-lived class capability, NOT a student identity.
// Each browser exchanges it for a distinct, single-use confirmation claim.
func(s *Service)OpenRegistration(t Teacher, ttl time.Duration)(string,error){
 s.mu.Lock();defer s.mu.Unlock()
 if s.fault{return "",ErrStorage};if !teacherOK(t)||ttl<=0||ttl>5*time.Minute{return "",ErrDenied}
 r,ok:=s.rosters[t.Scope];if !ok{return "",ErrStale}
 token,e:=secret();if e!=nil{return "",ErrStorage}
 w:=window{Scope:t.Scope,Revision:r.Revision,Hash:hash(token),Expires:s.now().Add(ttl),Choices:map[string]string{}}
 for k,p:=range r.Students{if p.Excluded||s.registered(t.Scope,k){continue};v,e:=secret();if e!=nil{return "",ErrStorage};w.Choices[v]=k}
 s.close(t.Scope);s.windows[t.Scope]=w;return token,nil
}
func(s *Service)registered(scope Scope,id string)bool{for _,b:=range s.data.Bindings{if b.Scope==scope&&b.StudentID==id{return true}};return false}
func(s *Service)Begin(qr string)(string,string,[]Choice,error){
 s.mu.Lock();defer s.mu.Unlock()
 if s.fault{return "","",nil,ErrStorage};if !validHash.MatchString(qr){return "","",nil,ErrDenied}
 h:=hash(qr);var w window;found:=false
 for _,v:=range s.windows{if v.Hash==h{w=v;found=true;break}}
 if !found{return "","",nil,ErrDenied};if !s.now().Before(w.Expires){s.close(w.Scope);return "","",nil,ErrExpired}
 r,ok:=s.rosters[w.Scope];if !ok||r.Revision!=w.Revision{return "","",nil,ErrStale}
 for k,c:=range s.claims{if !s.now().Before(c.Expires){delete(s.claims,k)}}
 if len(s.claims)>=300{return "","",nil,ErrDenied}
 token,e:=secret();if e!=nil{return "","",nil,ErrStorage}
 s.claims[hash(token)]=claim{w.Scope,w.Hash,w.Revision,w.Expires}
 choices:=[]Choice{}
 for selection,id:=range w.Choices{p:=r.Students[id];if !p.Excluded&&!s.registered(w.Scope,id){choices=append(choices,Choice{selection,p.Name,p.Number})}}
 sort.Slice(choices,func(i,j int)bool{return choices[i].Number<choices[j].Number})
 return token,w.Revision,choices,nil
}
// claimToken must be placed in a protected browser session by the eventual HTTP layer.
// The same token becomes the session ONLY after successful explicit confirmation.
// A lost response is resolved via Authenticate; never claim another student's identity.
func(s *Service)Confirm(claimToken,selection,revision string,confirmed bool)(Self,error){
 s.lifecycle.Lock();defer s.lifecycle.Unlock()
 s.mu.Lock();defer s.mu.Unlock()
 if s.fault{return Self{},ErrStorage};if !confirmed||!validHash.MatchString(claimToken)||!validHash.MatchString(selection){return Self{},ErrDenied}
 h:=hash(claimToken);c,ok:=s.claims[h];if !ok{return Self{},ErrDenied}
 w,ok:=s.windows[c.Scope];if !ok||w.Hash!=c.WindowHash||!s.now().Before(c.Expires)||!s.now().Before(w.Expires){delete(s.claims,h);return Self{},ErrExpired}
 r,ok:=s.rosters[c.Scope];if !ok||r.Revision!=revision||c.Revision!=revision||w.Revision!=revision{return Self{},ErrStale}
 id,ok:=w.Choices[selection];if !ok{return Self{},ErrDenied}
 p,ok:=r.Students[id];if !ok||p.Excluded{return Self{},ErrDenied}
 if s.registered(c.Scope,id){return Self{},ErrConflict}
 d:=disk{Version:1,Bindings:append([]binding{},s.data.Bindings...)}
 d.Bindings=append(d.Bindings,binding{c.Scope,id,h})
 if e:=s.save(d);e!=nil{return Self{},e}
 delete(s.claims,h)
 return Self{p.Name,p.Number},nil
}
// Requires s.mu. Both projections use the identical current authenticated
// binding and roster checks; no lookup by browser-supplied student identity.
func(s *Service)authenticatedBinding(token string)(binding,Self,error){
 if s.fault{return binding{},Self{},ErrStorage};if !validHash.MatchString(token){return binding{},Self{},ErrDenied}
 h:=hash(token)
 for _,b:=range s.data.Bindings{if b.Hash==h{
  r,ok:=s.rosters[b.Scope];if !ok{return binding{},Self{},ErrStale}
  p,ok:=r.Students[b.StudentID];if !ok||p.Excluded{return binding{},Self{},ErrDenied}
  return b,Self{p.Name,p.Number},nil
 }}
 return binding{},Self{},ErrDenied
}
func(s *Service)Authenticate(token string)(Principal,Self,error){
 s.mu.Lock();defer s.mu.Unlock()
 b,self,e:=s.authenticatedBinding(token);if e!=nil{return Principal{},Self{},e}
 return Principal{b.Scope,b.StudentID},self,nil
}
// RecoveryScope is an opaque, NON-bearer browser-journal namespace candidate.
// Stable across service restart and same-ID roster renumbering, rotated by
// teacher revocation/re-registration. The persisted session hash and internal
// registration generation are not disclosed. A scope never authorizes reads,
// admissions or mutations; those must still independently authenticate.
func(s *Service)RecoveryScope(token string)(string,error){
 s.mu.Lock();defer s.mu.Unlock()
 b,_,e:=s.authenticatedBinding(token);if e!=nil{return "",e}
 return recoveryScope(b),nil
}
func recoveryScope(b binding)string{return hash("hoja-center-recovery-scope-v1:"+b.Scope.School+":"+b.Scope.Class+":"+b.StudentID+":"+b.Hash)}
// WithRecoveryScope checks the current cookie's generation against a document's
// non-bearer scope, then fences synchronous work against revocation,
// re-registration and roster replacement. It does not extend the session,
// authorize an operation, or roll back already accepted asynchronous effects.
// The callback must not call registration/roster/revocation writers or start
// work that waits on them; the trusted authority must not hold inverse locks.
func(s *Service)WithRecoveryScope(token,expected string,fn func())error{
 if fn==nil||!validHash.MatchString(expected){return ErrDenied}
 s.lifecycle.RLock();defer s.lifecycle.RUnlock()
 s.mu.Lock();b,_,err:=s.authenticatedBinding(token);s.mu.Unlock()
 if err!=nil{return err};if recoveryScope(b)!=expected{return ErrDenied}
 fn();return nil
}
// Teacher-only revocation; no balance or match record is deleted.
// Close the enrollment window to invalidate pending claims on changes.
func(s *Service)Revoke(t Teacher,id string)error{
 s.lifecycle.Lock();defer s.lifecycle.Unlock()
 s.mu.Lock();defer s.mu.Unlock()
 if s.fault{return ErrStorage};if !teacherOK(t)||!validID.MatchString(id){return ErrDenied}
 d:=disk{Version:1,Bindings:[]binding{}}
 for _,b:=range s.data.Bindings{if b.Scope!=t.Scope||b.StudentID!=id{d.Bindings=append(d.Bindings,b)}}
 if len(d.Bindings)!=len(s.data.Bindings){if e:=s.save(d);e!=nil{return e}}
 s.close(t.Scope);return nil
}
func(s *Service)RevokeAll(t Teacher)error{
 s.lifecycle.Lock();defer s.lifecycle.Unlock()
 s.mu.Lock();defer s.mu.Unlock()
 if s.fault{return ErrStorage};if !teacherOK(t){return ErrDenied}
 d:=disk{Version:1,Bindings:[]binding{}}
 for _,b:=range s.data.Bindings{if b.Scope!=t.Scope{d.Bindings=append(d.Bindings,b)}}
 if len(d.Bindings)!=len(s.data.Bindings){if e:=s.save(d);e!=nil{return e}}
 s.close(t.Scope);return nil
}
func(s Scope)String()string{return fmt.Sprintf("%s/%s",s.School,s.Class)}

// RegistrationEvidence is internal non-bearer evidence; never serialize to students or log.
type RegistrationEvidence struct { Self Self; RosterRevision, Generation string }
func(s *Service) RegistrationEvidence(p Principal)(RegistrationEvidence,error){
 s.mu.Lock();defer s.mu.Unlock()
 if s.fault{return RegistrationEvidence{},ErrStorage}
 r,ok:=s.rosters[p.Scope];if !ok{return RegistrationEvidence{},ErrStale}
 v,ok:=r.Students[p.StudentID];if !ok||v.Excluded{return RegistrationEvidence{},ErrDenied}
 for _,b:=range s.data.Bindings{if b.Scope==p.Scope&&b.StudentID==p.StudentID{
  return RegistrationEvidence{Self:Self{v.Name,v.Number},RosterRevision:r.Revision,Generation:hash("hoja-registration-generation-v1:"+b.Hash)},nil
 }}
 return RegistrationEvidence{},ErrDenied
}
