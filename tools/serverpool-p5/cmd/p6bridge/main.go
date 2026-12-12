// Isolated trusted-controller candidate. No game packets traverse this service.
package main
import (
 "bytes";"crypto/sha256";"crypto/subtle";"encoding/hex";"encoding/json";"errors";"flag";"fmt";"io";"net";"net/http";"net/netip";"os";"regexp";"strconv";"sync";"time"
)
var hex48=regexp.MustCompile("^[a-f0-9]{48}$")
var hex64=regexp.MustCompile("^[a-f0-9]{64}$")
var safeID=regexp.MustCompile("^[a-zA-Z0-9_-]{1,80}$")
type Config struct {
 P5Endpoint string `json:"p5Endpoint"`
 P5Token string `json:"p5Token"`
 GameEndpoint string `json:"gameEndpoint"`
 GameToken string `json:"gameToken"`
 StudentEndpoint string `json:"studentEndpoint"`
 BoardToken string `json:"boardToken"`
 ServerID string `json:"serverId"`
 ReservationID string `json:"reservationId"`
}
type receipt struct { ReservationID string `json:"reservationId"`; PriorSessionID string `json:"priorSessionId"`; SetupDigest string `json:"setupDigest"` }
type teacherStatus struct {
 HostBoot string `json:"hostBoot"`; SessionID string `json:"sessionId"`; Reservation *receipt `json:"reservation"`; Phase string `json:"phase"`; Round int `json:"round"`; StartAt *float64 `json:"startAt"`; AdmissionOpen bool `json:"admissionOpen"`
 Roster []struct{ID string `json:"id"`} `json:"roster"`
 Scoreboard struct{Players []struct{ID string `json:"id"`;Score int `json:"score"`} `json:"players"`} `json:"scoreboard"`
}
type binding struct{PriorSessionID string `json:"priorSessionId"`;SetupDigest string `json:"setupDigest"`;GameSessionID string `json:"gameSessionId"`}
type room struct{ID string `json:"id"`;Server string `json:"server"`;ServerBoot string `json:"serverBoot"`;ServerEpoch string `json:"serverEpoch"`;Game string `json:"game"`;Seats int `json:"seats"`;Active bool `json:"active"`;Complete bool `json:"complete"`;Binding *binding `json:"binding"`}
type poolSnapshot struct{Rooms []room `json:"rooms"`;Servers []struct{ID string `json:"id"`;Boot string `json:"boot"`;Epoch string `json:"epoch"`;Online bool `json:"online"`;Eligible bool `json:"eligible"`} `json:"servers"`}
type gameRecord struct{Schema int `json:"schema"`;ResultID string `json:"resultId"`;SessionID string `json:"sessionId"`;GameID string `json:"gameId"`;Round int `json:"round"`;RulesBuild string `json:"rulesBuild"`;Digest string `json:"digest"`;Result json.RawMessage `json:"result"`}
type bridge struct{c Config; mu sync.Mutex; seq uint64; client *http.Client; lastDiscover time.Time}
func endpoint(s string,private bool)bool{h,p,e:=net.SplitHostPort(s);if e!=nil{return false};a,e:=netip.ParseAddr(h);n,ne:=strconv.Atoi(p);if e!=nil||!a.Is4()||ne!=nil||n<1024||n>65535||strconv.Itoa(n)!=p{return false};if private{return a.IsPrivate()};return h=="127.0.0.1"}
func newBridge(c Config)(*bridge,error){
 if !endpoint(c.P5Endpoint,false)||!endpoint(c.GameEndpoint,false)||!endpoint(c.StudentEndpoint,true)||c.P5Endpoint==c.GameEndpoint||!hex48.MatchString(c.P5Token)||!hex48.MatchString(c.GameToken)||!hex48.MatchString(c.BoardToken)||c.P5Token==c.GameToken||c.P5Token==c.BoardToken||c.GameToken==c.BoardToken||!safeID.MatchString(c.ServerID)||!hex48.MatchString(c.ReservationID){return nil,errors.New("invalid isolated config")}
 return &bridge{c:c,client:&http.Client{Timeout:2*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return errors.New("redirect denied")},Transport:&http.Transport{Proxy:nil,DisableKeepAlives:true}}},nil
}
func (b *bridge) call(ep,token,path string,body []byte)([]byte,error){
 method:="POST";if body==nil{method="GET"}
 r,e:=http.NewRequest(method,"http://"+ep+path,bytes.NewReader(body));if e!=nil{return nil,errors.New("request invalid")}
 r.Header.Set("Authorization","Bearer "+token);r.Header.Set("Content-Type","application/json")
 res,e:=b.client.Do(r);if e!=nil{return nil,errors.New("upstream unavailable")};defer res.Body.Close()
 raw,e:=io.ReadAll(io.LimitReader(res.Body,2097153));if e!=nil||len(raw)>2097152||res.StatusCode!=200||!json.Valid(raw){return nil,errors.New("upstream rejected or invalid response")};return raw,nil
}
func(b *bridge) game(op string,body []byte)([]byte,error){return b.call(b.c.GameEndpoint,b.c.GameToken,"/api/admin/"+op,body)}
func(b *bridge) p5(op string,v any)([]byte,error){var raw []byte;if v!=nil{var e error;raw,e=json.Marshal(v);if e!=nil{return nil,e}};return b.call(b.c.P5Endpoint,b.c.P5Token,"/v1/"+op,raw)}
func(b *bridge) status()(teacherStatus,[]byte,error){
 var s teacherStatus;raw,e:=b.game("teacher-status",[]byte("{}"));if e!=nil{return s,nil,e}
 if json.Unmarshal(raw,&s)!=nil||!hex48.MatchString(s.HostBoot)||!hex48.MatchString(s.SessionID)||s.Round!=1||(s.Phase!="waiting"&&s.Phase!="playing"&&s.Phase!="finished"){return s,nil,errors.New("invalid game status")}
 if s.Reservation!=nil&&(s.Reservation.ReservationID!=b.c.ReservationID||!hex48.MatchString(s.Reservation.PriorSessionID)||!hex64.MatchString(s.Reservation.SetupDigest)||s.SessionID==s.Reservation.PriorSessionID||s.SessionID==b.c.ReservationID){return s,nil,errors.New("reservation identity conflict")}
 return s,raw,nil
}
func(b *bridge) snapshot()(poolSnapshot,error){var s poolSnapshot;raw,e:=b.p5("snapshot",nil);if e!=nil{return s,e};if json.Unmarshal(raw,&s)!=nil{return s,errors.New("invalid pool snapshot")};return s,nil}
func(b *bridge) discover(s teacherStatus,force bool)error{
 if force||time.Since(b.lastDiscover)>=5*time.Second{
  if _,e:=b.p5("discover",map[string]any{"id":b.c.ServerID,"endpoint":b.c.StudentEndpoint});e!=nil{b.lastDiscover=time.Time{};return e};b.lastDiscover=time.Now()
 }
 snap,e:=b.snapshot();if e!=nil{b.lastDiscover=time.Time{};return e}
 for _,x:=range snap.Servers{if x.ID==b.c.ServerID&&x.Online&&x.Eligible&&x.Boot==s.HostBoot&&hex64.MatchString(x.Epoch){return nil}}
 b.lastDiscover=time.Time{};return errors.New("game process not authenticated by P5")
}
func(b *bridge) find(s teacherStatus)(room,error){snap,e:=b.snapshot();if e!=nil{return room{},e};for _,x:=range snap.Rooms{if x.ID==b.c.ReservationID{if x.Game!="puzzle-bubble"||x.Server!=b.c.ServerID||x.ServerBoot!=s.HostBoot||!hex64.MatchString(x.ServerEpoch){return room{},errors.New("reservation process mismatch")};return x,nil}};return room{},errors.New("reservation not found")}
func(b *bridge) proof(s teacherStatus)map[string]any{return map[string]any{"id":b.c.ReservationID,"server":b.c.ServerID,"serverBoot":s.HostBoot,"gameSessionId":s.SessionID}}
func(b *bridge) reconcile(s teacherStatus)(room,error){
 if s.Reservation==nil{return room{},errors.New("game receipt missing")}
 if e:=b.discover(s,false);e!=nil{return room{},e};r,e:=b.find(s);if e!=nil{return r,e}
 if r.Binding==nil||r.Binding.PriorSessionID!=s.Reservation.PriorSessionID||r.Binding.SetupDigest!=s.Reservation.SetupDigest{return r,errors.New("durable intent mismatch")}
 if r.Binding.GameSessionID==""&&!r.Complete{p:=b.proof(s);p["setupDigest"]=s.Reservation.SetupDigest;if _,e=b.p5("bind-game",p);e!=nil{return r,e};r,e=b.find(s);if e!=nil{return r,e}}
 if r.Binding.GameSessionID!=s.SessionID{return r,errors.New("game session mismatch")};return r,nil
}
func(b *bridge) setup(raw []byte)([]byte,error){
 var q map[string]json.RawMessage;if json.Unmarshal(raw,&q)!=nil||q==nil{return nil,errors.New("invalid setup")}
 // Board does not choose reservation or game process. Accept only one individual class.
 for k:=range q{switch k{case "sessionId","mode","classes","durationMs","expected":default:return nil,errors.New("invalid setup field")}}
 var v struct{SessionID string `json:"sessionId"`;Mode string `json:"mode"`;Classes []struct{Capacity int `json:"capacity"`} `json:"classes"`}
 if json.Unmarshal(raw,&v)!=nil||!hex48.MatchString(v.SessionID)||v.Mode!="individual"||len(v.Classes)!=1||v.Classes[0].Capacity<2||v.Classes[0].Capacity>30{return nil,errors.New("invalid single-class setup")}
 s,_,e:=b.status();if e!=nil{return nil,e};if e=b.discover(s,true);e!=nil{return nil,e}
 q["reservationId"],_=json.Marshal(b.c.ReservationID);body,e:=json.Marshal(q);if e!=nil{return nil,e};sum:=sha256.Sum256(body);digest:=hex.EncodeToString(sum[:])
 if s.Reservation==nil{
  if s.SessionID!=v.SessionID||s.Phase!="waiting"||s.StartAt!=nil||!s.AdmissionOpen||len(s.Roster)!=0{return nil,errors.New("setup locked")}
  if _,e=b.p5("reserve",map[string]any{"id":b.c.ReservationID,"server":b.c.ServerID,"game":"puzzle-bubble","seats":v.Classes[0].Capacity});e!=nil{return nil,e}
  r,e:=b.find(s);if e!=nil||r.Seats!=v.Classes[0].Capacity{return nil,errors.New("reservation mismatch")}
  if _,e=b.p5("bind-intent",map[string]any{"id":b.c.ReservationID,"server":b.c.ServerID,"serverBoot":s.HostBoot,"priorSessionId":v.SessionID,"setupDigest":digest});e!=nil{return nil,e}
  // No blind resend on a lost response; re-read the authoritative receipt.
  _,_=b.game("setup",body)
  s,_,e=b.status();if e!=nil{return nil,e}
 }
 if s.Reservation==nil||s.Reservation.PriorSessionID!=v.SessionID||s.Reservation.SetupDigest!=digest{return nil,errors.New("setup outcome uncertain or conflicts; hold reservation")}
 if _,e=b.reconcile(s);e!=nil{return nil,e};return json.Marshal(map[string]any{"sessionId":s.SessionID})
}
func(b *bridge) start(raw []byte)([]byte,error){
 var q struct{SessionID string `json:"sessionId"`;DelayMS int `json:"delayMs"`};if json.Unmarshal(raw,&q)!=nil||q.DelayMS!=3000{return nil,errors.New("invalid start")}
 s,_,e:=b.status();if e!=nil||s.SessionID!=q.SessionID{return nil,errors.New("game session mismatch")}
 r,e:=b.reconcile(s);if e!=nil||r.Complete{return nil,errors.New("reservation unavailable")}
 if s.Phase=="finished"||len(s.Roster)<2{return nil,errors.New("game not startable")}
 if _,e=b.p5("start",b.proof(s));e!=nil{return nil,e}
 if s.Phase=="waiting"&&s.StartAt==nil&&s.AdmissionOpen{_,_=b.game("prepare",raw)}
 s,_,e=b.status();if e!=nil||s.SessionID!=q.SessionID||!(s.Phase=="playing"||s.Phase=="finished"||s.StartAt!=nil){return nil,errors.New("start not confirmed; keep reservation")}
 return json.Marshal(map[string]any{"sessionId":s.SessionID,"startAt":s.StartAt,"phase":s.Phase})
}
func(b *bridge) sync()error{
 s,_,e:=b.status();if e!=nil||s.Reservation==nil{return e}
 r,e:=b.reconcile(s);if e!=nil||r.Complete{return e}
 p:=b.proof(s)
 if (s.Phase=="playing"||s.Phase=="finished"||s.StartAt!=nil)&&!r.Active{if _,e=b.p5("start",p);e!=nil{return e};r.Active=true}
 ids:=make([]string,0,len(s.Roster));seen:=map[string]bool{};for _,x:=range s.Roster{if !hex48.MatchString(x.ID)||seen[x.ID]{return errors.New("invalid roster")};seen[x.ID]=true;ids=append(ids,x.ID)}
 score:=0;for _,x:=range s.Scoreboard.Players{if !seen[x.ID]||x.Score<0||x.Score>100000000{return errors.New("invalid score")};score+=x.Score}
 if s.Phase!="finished"{n:=uint64(time.Now().UnixMicro());if n<=b.seq{n=b.seq+1};b.seq=n;p["students"]=ids;p["score"]=score;p["seq"]=n;_,e=b.p5("roster",p);return e}
 if !r.Active{return errors.New("result not started")}
 raw,e:=b.game("results",[]byte("{}"));if e!=nil{return e};var records struct{Results []gameRecord `json:"results"`};if json.Unmarshal(raw,&records)!=nil{return errors.New("invalid game result")}
 for _,x:=range records.Results{if x.SessionID==s.SessionID&&x.Round==1&&x.GameID=="puzzle-bubble"&&x.ResultID==s.SessionID+"-1"{record,e:=json.Marshal(x);if e!=nil{return e};q:=b.proof(s);q["resultId"]=x.ResultID;q["payload"]=map[string]any{"schema":1,"reservationId":b.c.ReservationID,"recordJson":string(record)};_,e=b.p5("result",q);return e}}
 return errors.New("final record not yet available")
}
func(b *bridge) handler(host string)http.Handler{
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  w.Header().Set("Content-Type","application/json");w.Header().Set("Cache-Control","no-store");w.Header().Set("X-Content-Type-Options","nosniff")
  fail:=func(code int){w.WriteHeader(code);fmt.Fprint(w,"{\"error\":\"isolated bridge rejected or unavailable\"}")}
  if r.Method!="POST"||r.Host!=host||r.Header.Get("Origin")!=""||subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")),[]byte("Bearer "+b.c.BoardToken))!=1{fail(403);return}
  raw,e:=io.ReadAll(http.MaxBytesReader(w,r.Body,65536));var obj map[string]json.RawMessage;if e!=nil||json.Unmarshal(raw,&obj)!=nil||obj==nil{fail(400);return}
  if !b.mu.TryLock(){fail(503);return};defer b.mu.Unlock()
  var result []byte
  switch r.URL.Path{
  case "/api/admin/teacher-status":
   _,v,err:=b.status();e=err;if e==nil{var out map[string]json.RawMessage;e=json.Unmarshal(v,&out);if e==nil{out["studentBase"],_=json.Marshal("http://"+b.c.StudentEndpoint+"/");result,e=json.Marshal(out)}}
  case "/api/admin/setup":result,e=b.setup(raw)
  case "/api/admin/prepare":result,e=b.start(raw)
  case "/api/admin/invitations","/api/admin/release","/api/admin/results":
   s,_,err:=b.status();e=err;if e==nil&&s.Reservation==nil{e=errors.New("reservation missing")};if e==nil{op:=r.URL.Path[len("/api/admin/"):];result,e=b.game(op,raw)}
  default:fail(404);return
  }
  if e!=nil{fail(503);return};w.Write(result)
 })
}
func main(){
 cfg:=flag.String("config","","private config JSON");listen:=flag.String("listen","127.0.0.1:28781","loopback only");flag.Parse()
 if !endpoint(*listen,false){panic("invalid listener")}
 raw,e:=os.ReadFile(*cfg);if e!=nil||len(raw)>8192{panic("config unavailable")};var c Config;if json.Unmarshal(raw,&c)!=nil{panic("invalid config")}
 b,e:=newBridge(c);if e!=nil||*listen==c.GameEndpoint||*listen==c.P5Endpoint{panic("invalid isolated config")}
 ln,e:=net.Listen("tcp4",*listen);if e!=nil{panic("listen failed")}
 go func(){tick:=time.NewTicker(time.Second);defer tick.Stop();for range tick.C{if b.mu.TryLock(){_ = b.sync();b.mu.Unlock()}}}()
 fmt.Println("P6_BRIDGE_READY",ln.Addr().String());s:=http.Server{Handler:b.handler(*listen),ReadHeaderTimeout:3*time.Second,ReadTimeout:5*time.Second,WriteTimeout:10*time.Second,IdleTimeout:15*time.Second,MaxHeaderBytes:8192};if s.Serve(ln)!=nil{os.Exit(1)}
}
