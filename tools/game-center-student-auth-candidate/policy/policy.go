// Isolated phone-side policy lease. No transport, real board or P5 activation.
package policy
import(
 "errors"
 "regexp"
 "sync"
 "reflect"
 "strconv"
 "sort"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 auth "hoja.local/game-center-student-auth-candidate"
 api "hoja.local/game-center-student-auth-candidate/phoneapi"
)
var key=regexp.MustCompile("^[A-Za-z0-9_-]{1,96}$")
var hash=regexp.MustCompile("^[a-f0-9]{64}$")
var ErrDenied=errors.New("policy authority denied")
type Fence struct{Scope auth.Scope; BoardID, PhoneBoot string; Epoch uint64}
type Snapshot struct{
 Fence Fence; Sequence uint64; IssuedAt,ValidUntil int64; RosterRevision string
 Available bool; Reason string; Quotes []api.Quote; WarningAt,StopAt int64
}
type entry struct{f Fence; last *Snapshot; revision string; teacher teacherOfferState}
type Store struct{mu sync.Mutex; entries map[auth.Scope]entry; clock func()int64; lastNow int64; clockFault bool}
func New(clock func()int64)*Store{return &Store{entries:map[auth.Scope]entry{},clock:clock,lastNow:-1}}
func validFence(f Fence)bool{return key.MatchString(f.Scope.School)&&key.MatchString(f.Scope.Class)&&key.MatchString(f.BoardID)&&key.MatchString(f.PhoneBoot)&&f.Epoch>0}
func(s *Store)now()(int64,bool){if s.clock==nil||s.clockFault{return 0,false};n:=s.clock();if n<0||n<s.lastNow{s.clockFault=true;return 0,false};s.lastNow=n;return n,true}
// Only trusted existing transport coordinator may call Bind. No student route.
// New epoch invalidates all prior policy leases, even on same board.
func(s *Store)Bind(f Fence,verified bool)error{
 s.mu.Lock();defer s.mu.Unlock()
 if !verified||!validFence(f){return ErrDenied}
 if old,ok:=s.entries[f.Scope];ok{
  if old.f==f{return nil}
  if f.PhoneBoot==old.f.PhoneBoot&&f.Epoch<=old.f.Epoch{return ErrDenied}
  // Boot change requires a new service instance / verified recovery, not a packet.
  if f.PhoneBoot!=old.f.PhoneBoot{return ErrDenied}
 }
 s.entries[f.Scope]=entry{f:f};return nil
}
func valid(v Snapshot,n int64)bool{
 if v.Sequence==0||!hash.MatchString(v.RosterRevision)||v.IssuedAt<0||v.IssuedAt>n||v.ValidUntil<=n||v.ValidUntil-v.IssuedAt>30000||len(v.Quotes)>100{return false}
 if !v.Available{return v.Reason!=""&&len(v.Reason)<=96&&len(v.Quotes)==0&&v.WarningAt==0&&v.StopAt==0}
 if v.Reason!=""||v.WarningAt<=n||v.StopAt<v.WarningAt||v.StopAt-v.WarningAt!=30000||len(v.Quotes)==0{return false}
 seen:=map[string]bool{}
 for _,q:=range v.Quotes{ k:=q.GameID+":"+q.Mode;if !key.MatchString(q.GameID)||(q.Mode!="solo"&&q.Mode!="friends")||q.Coins<0||seen[k]{return false};seen[k]=true}
 return true
}
func clone(v Snapshot)Snapshot{v.Quotes=append([]api.Quote(nil),v.Quotes...);return v}
func revision(v Snapshot)string{
 // Semantic revision stable across identical heartbeat renewals. Fence and
 // roster changes, prices, allowed modes, deadlines and lock reason alter it.
 q:=append([]api.Quote(nil),v.Quotes...);sort.Slice(q,func(i,j int)bool{return q[i].GameID+":"+q[i].Mode<q[j].GameID+":"+q[j].Mode})
 b,_:=json.Marshal(struct{F Fence;R string;A bool;Reason string;Q []api.Quote;W,S int64}{v.Fence,v.RosterRevision,v.Available,v.Reason,q,v.WarningAt,v.StopAt})
 x:=sha256.Sum256(b);return hex.EncodeToString(x[:])
}
func(s *Store)Publish(v Snapshot,verified bool)error{
 s.mu.Lock();defer s.mu.Unlock()
 n,ok:=s.now();e,exists:=s.entries[v.Fence.Scope]
 if !verified||!ok||!exists||e.f!=v.Fence||e.revision=="invalidated"||!valid(v,n){return ErrDenied}
 v=clone(v)
 if e.last!=nil{
  if v.Sequence<e.last.Sequence||v.IssuedAt<e.last.IssuedAt{return ErrDenied}
  if v.Sequence==e.last.Sequence{if reflect.DeepEqual(v,*e.last){return nil};return ErrDenied}
 }
 e.last=&v;e.revision=revision(v);s.entries[v.Fence.Scope]=e;return nil
}
func(s *Store)Invalidate(f Fence,verified bool)error{
 s.mu.Lock();defer s.mu.Unlock();e,ok:=s.entries[f.Scope];if !verified||!ok||e.f!=f{return ErrDenied}
 // Keep high-water mark, but forbid reuse of the old policy. A new epoch bind is required.
 e.last=nil;e.revision="invalidated";e.teacher=teacherOfferState{};s.entries[f.Scope]=e;return nil
}
func(s *Store)current(p auth.Principal,rosterRevision string)(entry,int64,bool){
 n,ok:=s.now();e,exists:=s.entries[p.Scope]
 return e,n,ok&&exists&&e.last!=nil&&e.revision!="invalidated"&&e.last.RosterRevision==rosterRevision&&n<e.last.ValidUntil
}
func locked(reason string,n int64,rev string)api.Context{if rev==""{rev="unknown"};return api.Context{Version:1,Available:false,Reason:&reason,PolicyRevision:rev,ServerNowMs:n,Quotes:[]api.Quote{}}}
// Balance is injected from the board's authoritative per-student read; never cached here.
func(s *Store)Context(p auth.Principal,rosterRevision string,balance *int)api.Context{
 s.mu.Lock();defer s.mu.Unlock();e,n,ok:=s.current(p,rosterRevision)
 if !ok||balance==nil{return locked("AUTHORITY_UNAVAILABLE",n,e.revision)}
 v:=e.last;if !v.Available{return locked(v.Reason,n,e.revision)}
 if teacherPriority(e,p,rosterRevision,n){return locked("TEACHER_PRIORITY",n,e.revision)}
 if n>=v.WarningAt{return locked("LESSON_LOCKED",n,e.revision)}
 b,w,stop:=*balance,v.WarningAt,v.StopAt
 return api.Context{Version:1,Available:true,CoinBalance:&b,PolicyRevision:e.revision,ServerNowMs:n,WarningAt:&w,StopAt:&stop,Quotes:append([]api.Quote{},v.Quotes...)}
}
type Permit struct{Revision string; Fence Fence; RosterRevision string; Fee int; WarningAt,StopAt int64}
func(s *Store)Authorize(p auth.Principal,rosterRevision,expectedRevision,game,mode string)(Permit,error){
 s.mu.Lock();defer s.mu.Unlock();e,n,ok:=s.current(p,rosterRevision)
 if !ok||!e.last.Available||n>=e.last.WarningAt||e.revision!=expectedRevision||teacherPriority(e,p,rosterRevision,n){return Permit{},ErrDenied}
 for _,q:=range e.last.Quotes{if q.GameID==game&&q.Mode==mode{return Permit{e.revision,e.f,rosterRevision,q.Coins,e.last.WarningAt,e.last.StopAt},nil}}
 return Permit{},ErrDenied
}
// Pure monotonic deadline intersection for already issued grants. No extension.
// Lock/no schedule yields no invented stop; caller must enforce existing issued
// deadline and apply separate authenticated explicit stop policy if approved.
func Tighten(g api.Grant,c api.Context)(api.Grant,bool){
 if !c.Available||c.WarningAt==nil||c.StopAt==nil||*c.WarningAt<0||*c.StopAt-*c.WarningAt!=30000{return g,false}
 if *c.WarningAt>=g.WarningAt||*c.StopAt>=g.StopAt{return g,false}
 g.WarningAt=*c.WarningAt;g.StopAt=*c.StopAt;if g.StartBy>g.WarningAt{g.StartBy=g.WarningAt};return g,true
}
func(f Fence)String()string{return f.BoardID+":"+f.PhoneBoot+":"+strconv.FormatUint(f.Epoch,10)}
