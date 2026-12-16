// Isolated student-only HTTP contract candidate. No listener is started.
package phoneapi

import (
 "encoding/json"
 "errors"
 "io"
 "net/http"
 "regexp"
 "strings"
 "sync"
 "time"
 "crypto/rand"
 "encoding/hex"
 "sort"
 auth "hoja.local/game-center-student-auth-candidate"
)
var idRE=regexp.MustCompile("^[A-Za-z0-9_-]{1,96}$")
func id(v string)bool{return idRE.MatchString(v)}
type Self struct{Number int `json:"number"`; DisplayName string `json:"displayName"`}
type Quote struct{GameID string `json:"gameId"`;Mode string `json:"mode"`;Coins int `json:"coins"`}
type Context struct{
 Version int `json:"version"`;Self Self `json:"self"`;CoinBalance *int `json:"coinBalance"`;Available bool `json:"available"`;Reason *string `json:"reason"`;PolicyRevision string `json:"policyRevision"`;ServerNowMs int64 `json:"serverNowMs"`;WarningAt *int64 `json:"warningAt"`;StopAt *int64 `json:"stopAt"`;Quotes []Quote `json:"quotes"`
}
type Grant struct{GrantID string `json:"grantId"`;MatchID string `json:"matchId"`;AttemptID string `json:"attemptId"`;GameID string `json:"gameId"`;Mode string `json:"mode"`;StartBy int64 `json:"startBy"`;WarningAt int64 `json:"warningAt"`;StopAt int64 `json:"stopAt"`;Payment string `json:"payment"`}
type Receipt struct{ReceiptID string `json:"receiptId"`;MatchID string `json:"matchId"`;AttemptID string `json:"attemptId"`;Status string `json:"status"`}
type Attempt struct{State string `json:"state"`;AttemptID string `json:"attemptId,omitempty"`;Reason string `json:"reason,omitempty"`;Grant *Grant `json:"grant,omitempty"`;Receipt *Receipt `json:"receipt,omitempty"`}
type Start struct{RequestID,AttemptID,GameID,Mode,RoomID,OfferID string; Members []auth.Principal; RoomRevision int}
// Authority port: caller must implement durable attempt ownership, payment, host evidence,
// policy and idempotency. No default permissive implementation.
type Authority interface{
 Context(auth.Principal)(Context,error)
 Start(auth.Principal,Start)(Attempt,error)
 Lookup(auth.Principal,string)(Attempt,error)
 Started(auth.Principal,string,string)error
 EndHint(auth.Principal,string,string,string)(Attempt,error)
 Settlement(auth.Principal,string)(Attempt,error)
}
// Session verifies credential, Origin/CSRF and current roster in eventual transport.
// Here it is injected; no cookies or TLS infrastructure are claimed.
type Session func(*http.Request)(auth.Principal,Self,error)
type Room struct{RoomID string `json:"roomId"`;GameID string `json:"gameId"`;Capacity int `json:"capacity"`;MemberCount int `json:"memberCount"`;Revision int `json:"revision"`;State string `json:"state"`;Members []Member `json:"members"`;Owner bool `json:"owner"`}
type Member struct{Number int `json:"number"`;DisplayName string `json:"displayName"`;Ready bool `json:"ready"`;Self bool `json:"self"`}
type internalMember struct{P auth.Principal;Self Self;Ready bool}
type room struct{ID,Game string;Capacity,Revision int;Owner auth.Principal;State string;Members []internalMember;FrozenMatch string}
type replay struct{Fingerprint string;Value Room}
type Server struct{mu sync.Mutex;session Session;authority Authority;now func()time.Time;rooms map[string]*room;replays map[auth.Principal]map[string]replay}
func New(session Session,authority Authority,now func()time.Time)*Server{return &Server{session:session,authority:authority,now:now,rooms:map[string]*room{},replays:map[auth.Principal]map[string]replay{}}}
func newID()string{b:=make([]byte,16);if _,e:=rand.Read(b);e!=nil{return ""};return hex.EncodeToString(b)}
func write(w http.ResponseWriter,status int,v any){w.Header().Set("Content-Type","application/json");w.WriteHeader(status);_ = json.NewEncoder(w).Encode(v)}
func errOut(w http.ResponseWriter,status int,reason string){write(w,status,map[string]any{"state":"denied","reason":reason})}
func validMode(s string)bool{return s=="solo"||s=="friends"||s=="teacher"}
func hasQuote(c Context,g,m string)bool{for _,q:=range c.Quotes{if q.GameID==g&&q.Mode==m&&q.Coins>=0{return true}};return false}
func (s *Server)context(p auth.Principal,self Self)(Context,error){
 c,e:=s.authority.Context(p);if e!=nil{return Context{},e}
 c.Version=1;c.Self=self;c.ServerNowMs=s.now().UnixMilli()
 if !id(c.PolicyRevision)||len(c.Quotes)>100{return Context{},errors.New("policy")}
 if !c.Available||c.CoinBalance==nil||c.WarningAt==nil||c.StopAt==nil||*c.WarningAt<=c.ServerNowMs||*c.StopAt-*c.WarningAt!=30000{
  v:="POLICY_LOCKED";c.Available=false;c.Reason=&v;c.CoinBalance=nil;c.WarningAt=nil;c.StopAt=nil;c.Quotes=[]Quote{}
 }else{
  c.Reason=nil;if c.Quotes==nil{c.Quotes=[]Quote{}}
  seen:=map[string]bool{};for _,q:=range c.Quotes{k:=q.GameID+":"+q.Mode;if !id(q.GameID)||!validMode(q.Mode)||q.Coins<0||seen[k]{return Context{},errors.New("quote")};seen[k]=true}
 }
 return c,nil
}
func decode(w http.ResponseWriter,r *http.Request,allowed,required []string)(map[string]json.RawMessage,error){
 if !strings.HasPrefix(r.Header.Get("Content-Type"),"application/json"){return nil,errors.New("content")}
 d:=json.NewDecoder(http.MaxBytesReader(w,r.Body,16384))
 t,e:=d.Token();if e!=nil||t!=json.Delim('{'){return nil,errors.New("object")}
 m:=map[string]json.RawMessage{};okKeys:=map[string]bool{"version":true};for _,k:=range allowed{okKeys[k]=true}
 for d.More(){t,e=d.Token();if e!=nil{return nil,e};k,ok:=t.(string);if !ok||!okKeys[k]||m[k]!=nil{return nil,errors.New("field")};var v json.RawMessage;if e=d.Decode(&v);e!=nil{return nil,e};m[k]=v}
 if t,e=d.Token();e!=nil||t!=json.Delim('}')||d.Decode(new(any))!=io.EOF{return nil,errors.New("trailing")}
 var version int;if json.Unmarshal(m["version"],&version)!=nil||version!=1{return nil,errors.New("version")}
 for _,k:=range required{if m[k]==nil{return nil,errors.New("missing")}}
 return m,nil
}
func str(m map[string]json.RawMessage,k string)string{var v string;_ = json.Unmarshal(m[k],&v);return v}
func num(m map[string]json.RawMessage,k string)int{var v int;if json.Unmarshal(m[k],&v)!=nil{return -1};return v}
func boolean(m map[string]json.RawMessage,k string)(bool,bool){var v bool;raw:=m[k];if string(raw)!="true"&&string(raw)!="false"{return false,false};e:=json.Unmarshal(raw,&v);return v,e==nil}
func memberIndex(r *room,p auth.Principal)int{for i,m:=range r.Members{if m.P==p{return i}};return -1}
func view(r *room,p auth.Principal)Room{
 v:=Room{RoomID:r.ID,GameID:r.Game,Capacity:r.Capacity,MemberCount:len(r.Members),Revision:r.Revision,State:r.State,Owner:r.Owner==p,Members:[]Member{}}
 if r.State=="open"&&memberIndex(r,p)>=0{for _,m:=range r.Members{v.Members=append(v.Members,Member{m.Self.Number,m.Self.DisplayName,m.Ready,m.P==p})}};return v
}
func (s *Server)roomList(p auth.Principal,game,scope string) ([]Room,error){
 s.mu.Lock();defer s.mu.Unlock();if scope!="class"{return nil,errors.New("scope unavailable")}
 out:=[]Room{};for _,r:=range s.rooms{if r.Owner.Scope==p.Scope&&r.Game==game&&r.State=="open"{
  // List does not leak other students' names. Only members see their own room.
  v:=view(r,p);if memberIndex(r,p)<0{v.Members=[]Member{}};out=append(out,v)
 }};sort.Slice(out,func(i,j int)bool{return out[i].RoomID<out[j].RoomID});return out,nil
}
func (s *Server)mutate(p auth.Principal,self Self,op string,m map[string]json.RawMessage)(Room,error){
 s.mu.Lock();defer s.mu.Unlock()
 req:=str(m,"requestId");if !id(req){return Room{},errors.New("request")}
 raw,_:=json.Marshal(m);fp:=op+":"+string(raw)
 seen:=s.replays[p];if seen==nil{seen=map[string]replay{};s.replays[p]=seen}
 if v,ok:=seen[req];ok{
  if v.Fingerprint!=fp{return Room{},errors.New("conflict")}
  // Historical mutation snapshots must never reveal names after membership is lost.
  old:=v.Value;cur:=s.rooms[old.RoomID]
  if len(old.Members)>0&&(cur==nil||cur.State!="open"||memberIndex(cur,p)<0){return Room{},errors.New("room unavailable")}
  if len(old.Members)>0{for _,m:=range old.Members{found:=false;for _,n:=range cur.Members{if n.Self.Number==m.Number&&n.Self.DisplayName==m.DisplayName{found=true;break}};if !found{return Room{},errors.New("room changed")}}}
  return old,nil
 }
 if len(seen)>=256{return Room{},errors.New("capacity")}
 var r *room
 if op=="createRoom"{
  g,n:=str(m,"gameId"),num(m,"capacity");if !id(g)||n<2||n>22||len(s.rooms)>=64{return Room{},errors.New("invalid room")}
  for _,v:=range s.rooms{if memberIndex(v,p)>=0&&v.State=="open"{return Room{},errors.New("already in room")}}
  rid:=newID();if rid==""{return Room{},errors.New("entropy")};r=&room{ID:rid,Game:g,Capacity:n,Revision:1,Owner:p,State:"open",Members:[]internalMember{{p,self,false}}};s.rooms[rid]=r
 }else{
  r=s.rooms[str(m,"roomId")];if r==nil||r.Owner.Scope!=p.Scope||r.State!="open"||num(m,"expectedRevision")!=r.Revision{return Room{},errors.New("room unavailable")}
  if r.FrozenMatch!=""{return Room{},errors.New("room frozen")}
  i:=memberIndex(r,p)
  switch op{
  case "joinRoom":if i>=0||len(r.Members)>=r.Capacity{return Room{},errors.New("join")}
   for _,v:=range s.rooms{if memberIndex(v,p)>=0&&v.State=="open"{return Room{},errors.New("already in room")}}
   r.Members=append(r.Members,internalMember{p,self,false})
  case "ready":v,ok:=boolean(m,"ready");if i<0||!ok{return Room{},errors.New("ready")};r.Members[i].Ready=v
  case "leaveRoom":if i<0{return Room{},errors.New("leave")};r.Members=append(r.Members[:i],r.Members[i+1:]...);if p==r.Owner{r.State="closed"} 
  default:return Room{},errors.New("op")
  };r.Revision++
 }
 v:=view(r,p);seen[req]=replay{fp,v};return v,nil
}
func (s *Server)friendMembers(p auth.Principal,roomID,game string)([]auth.Principal,int,error){
 s.mu.Lock();defer s.mu.Unlock();r:=s.rooms[roomID];if r==nil||r.Owner.Scope!=p.Scope||r.Game!=game||r.State!="open"||memberIndex(r,p)<0||len(r.Members)!=r.Capacity{return nil,0,errors.New("room")}
 members:=[]auth.Principal{};for _,m:=range r.Members{if !m.Ready{return nil,0,errors.New("not ready")};members=append(members,m.P)}
 // Snapshot only; coordinator must fence revision and freeze atomically before any debit.
 return members,r.Revision,nil
}
func validAttempt(a Attempt,attempt string,allowed map[string]bool)bool{
 if !allowed[a.State]{return false}
 switch a.State{
 case "pending":return a.AttemptID==attempt&&a.Reason==""&&a.Grant==nil&&a.Receipt==nil
 case "denied":return a.AttemptID==attempt&&a.Reason!=""&&len(a.Reason)<=96&&a.Grant==nil&&a.Receipt==nil
 case "granted":g:=a.Grant;return a.AttemptID==""&&a.Reason==""&&a.Receipt==nil&&g!=nil&&g.AttemptID==attempt&&id(g.GrantID)&&id(g.MatchID)&&id(g.GameID)&&validMode(g.Mode)&&g.StartBy>=0&&g.StartBy<=g.WarningAt&&g.WarningAt<=g.StopAt&&((g.Mode=="teacher"&&g.Payment=="free")||(g.Mode!="teacher"&&g.Payment=="committed"&&g.StopAt-g.WarningAt==30000))
 case "terminal":v:=a.Receipt;return a.AttemptID==""&&a.Reason==""&&a.Grant==nil&&v!=nil&&v.AttemptID==attempt&&id(v.ReceiptID)&&id(v.MatchID)&&(v.Status=="settled"||v.Status=="refunded"||v.Status=="free"||v.Status=="not-charged")
 };return false
}
func (s *Server)ServeHTTP(w http.ResponseWriter,r *http.Request){
 w.Header().Set("Cache-Control","no-store");w.Header().Set("X-Content-Type-Options","nosniff")
 if r.Method!="POST"||r.URL.RawQuery!=""||!strings.HasPrefix(r.URL.Path,"/candidate/v1/"){errOut(w,404,"NOT_FOUND");return}
 if s.session==nil||s.authority==nil||s.now==nil{errOut(w,503,"AUTHORITY_UNAVAILABLE");return}
 p,self,e:=s.session(r);if e!=nil||!id(p.Scope.School)||!id(p.Scope.Class)||!id(p.StudentID)||self.Number<1||self.Number>150||self.DisplayName==""||len([]rune(self.DisplayName))>100{errOut(w,401,"UNREGISTERED");return}
 op:=strings.TrimPrefix(r.URL.Path,"/candidate/v1/")
 var keys,req []string
 switch op{
 case "getContext": 
 case "listRooms":keys=[]string{"gameId","scope"};req=keys
 case "createRoom":keys=[]string{"requestId","gameId","capacity"};req=keys
 case "joinRoom","leaveRoom":keys=[]string{"requestId","roomId","expectedRevision"};req=keys
 case "ready":keys=[]string{"requestId","roomId","expectedRevision","ready"};req=keys
 case "requestStart":keys=[]string{"requestId","attemptId","gameId","mode","roomId","offerId"};req=keys[:4]
 case "getAttempt","getSettlement":keys=[]string{"attemptId"};req=keys
 case "started":keys=[]string{"attemptId","grantId"};req=keys
 case "reportEnd":keys=[]string{"attemptId","matchId","reason"};req=keys
 default:errOut(w,404,"NOT_FOUND");return
 }
 m,e:=decode(w,r,keys,req);if e!=nil{errOut(w,400,"BAD_REQUEST");return}
 switch op{
 case "getContext":c,e:=s.context(p,self);if e!=nil{errOut(w,503,"AUTHORITY_UNAVAILABLE");return};write(w,200,c);return
 case "listRooms":if !id(str(m,"gameId")){errOut(w,400,"BAD_REQUEST");return};v,e:=s.roomList(p,str(m,"gameId"),str(m,"scope"));if e!=nil{errOut(w,409,"SCOPE_UNAVAILABLE");return};write(w,200,map[string]any{"version":1,"rooms":v});return
 case "createRoom","joinRoom","ready","leaveRoom":
  if op!="leaveRoom"{c,e:=s.context(p,self);game:=str(m,"gameId");if op!="createRoom"{s.mu.Lock();if v:=s.rooms[str(m,"roomId")];v!=nil&&v.Owner.Scope==p.Scope{game=v.Game};s.mu.Unlock()};if e!=nil||!c.Available||!hasQuote(c,game,"friends"){errOut(w,409,"POLICY_LOCKED");return}}
  v,e:=s.mutate(p,self,op,m);if e!=nil{errOut(w,409,"ROOM_CONFLICT");return};write(w,200,map[string]any{"version":1,"room":v});return
 }
 attempt:=str(m,"attemptId");if !id(attempt){errOut(w,400,"BAD_REQUEST");return}
 pending:=Attempt{State:"pending",AttemptID:attempt}
 var a Attempt;var allowed map[string]bool
 switch op{
 case "requestStart":
  q:=Start{RequestID:str(m,"requestId"),AttemptID:attempt,GameID:str(m,"gameId"),Mode:str(m,"mode"),RoomID:str(m,"roomId"),OfferID:str(m,"offerId")}
  if !id(q.RequestID)||!id(q.GameID)||!validMode(q.Mode)||(q.Mode=="solo"&&(m["roomId"]!=nil||m["offerId"]!=nil))||(q.Mode=="friends"&&(!id(q.RoomID)||m["offerId"]!=nil))||(q.Mode=="teacher"&&(!id(q.OfferID)||m["roomId"]!=nil)){errOut(w,400,"BAD_REQUEST");return}
  // Coordinator must resolve repeats BEFORE checking current policy and revalidate all members atomically.
  // No live paid or teacher grant may be produced by this handler itself.
  if q.Mode=="friends"{q.Members,q.RoomRevision,e=s.friendMembers(p,q.RoomID,q.GameID);if e!=nil{write(w,200,Attempt{State:"denied",AttemptID:attempt,Reason:"ROOM_NOT_READY"});return}}
  a,e=s.authority.Start(p,q);allowed=map[string]bool{"pending":true,"denied":true,"granted":true}
  if a.Grant!=nil&&(a.Grant.GameID!=q.GameID||a.Grant.Mode!=q.Mode||a.Grant.StartBy<=s.now().UnixMilli()){a=pending}
 case "getAttempt":a,e=s.authority.Lookup(p,attempt);allowed=map[string]bool{"pending":true,"denied":true,"granted":true,"terminal":true}
 case "getSettlement":a,e=s.authority.Settlement(p,attempt);allowed=map[string]bool{"pending":true,"terminal":true}
 case "started":g:=str(m,"grantId");if !id(g){errOut(w,400,"BAD_REQUEST");return};if s.authority.Started(p,attempt,g)!=nil{errOut(w,503,"AUTHORITY_UNAVAILABLE");return};write(w,200,map[string]bool{"ok":true});return
 case "reportEnd":match,reason:=str(m,"matchId"),str(m,"reason");if !id(match)||!map[string]bool{"normal":true,"time-limit":true,"voluntary":true,"server-fault":true,"start-failure":true,"unconfirmed":true,"teacher-priority":true}[reason]{errOut(w,400,"BAD_REQUEST");return}
  a,e=s.authority.EndHint(p,attempt,match,reason);allowed=map[string]bool{"pending":true,"terminal":true};if a.Receipt!=nil&&a.Receipt.MatchID!=match{a=pending}
 }
 if e!=nil||!validAttempt(a,attempt,allowed){a=pending}
 write(w,200,a)
}
