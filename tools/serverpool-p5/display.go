package main

import (
 "bytes"
 "context"
 "crypto/hmac"
 "crypto/rand"
 "crypto/sha256"
 "crypto/subtle"
 "crypto/tls"
 "encoding/base64"
 "encoding/hex"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "net"
 "net/http"
 "net/netip"
 "os"
 "sort"
 "strconv"
 "sync"
 "time"
)

// Display is a deliberately separate, aggregate-only read model. No reservations,
// mutations, names, player IDs, admin keys, game tokens or result ACKs on this listener.
type displayConfig struct {
 Bind string `json:"bind"`
 Cert string `json:"cert"`
 Key string `json:"key"`
 ReadToken string `json:"readToken"`
 Sources map[string]string `json:"sources"`
}
type displayStudent struct {
 Number int `json:"number"`
 Status string `json:"status"`
 Score int `json:"score"`
 Connected bool `json:"connected"`
}
type displayClass struct {
 Slot int `json:"slot"`
 Capacity int `json:"capacity"`
 Joined int `json:"joined"`
 Connected int `json:"connected"`
 Alive int `json:"alive"`
 Support int `json:"support"`
 Out int `json:"out"`
 Score int `json:"score"`
 Students []displayStudent `json:"students"`
}
type gameDisplay struct {
 Schema int `json:"schema"`
 GameID string `json:"gameId,omitempty"`
 Metrics map[string]*int `json:"metrics,omitempty"`
 HockeyMatches []hockeyLiveMatch `json:"hockeyMatches,omitempty"`
 ReservationID string `json:"reservationId"`
 SessionID string `json:"sessionId"`
 HostBoot string `json:"hostBoot"`
 Phase string `json:"phase"`
 Round int `json:"round"`
 RemainingMS *int `json:"remainingMs"`
 Classes []displayClass `json:"classes"`
}
type displayQuery struct {
 ID string `json:"id"`
 Boot string `json:"boot"`
 Nonce string `json:"nonce"`
 ExpiresAt int64 `json:"expiresAt"`
 MAC string `json:"mac"`
}
type displayCache struct{value gameDisplay; epoch string; received time.Time}
type publicMatch struct {
 Slot int `json:"slot"`
 Status string `json:"status"`
 MatchKey string `json:"matchKey,omitempty"`
 Phase string `json:"phase,omitempty"`
 Round int `json:"round,omitempty"`
 RemainingMS *int `json:"remainingMs"`
 Classes []displayClass `json:"classes,omitempty"`
}
type displayService struct {
 m *Main; cfg displayConfig; ids []string; ln net.Listener; srv *http.Server
 mu sync.RWMutex; cache map[string]displayCache; clients chan struct{}
 client *http.Client
}
func exactPrivate(s string)bool{
 h,p,e:=net.SplitHostPort(s);if e!=nil{return false}
 ip,e:=netip.ParseAddr(h);n,err:=strconv.Atoi(p)
 return e==nil&&ip.Is4()&&ip.IsPrivate()&&h==ip.String()&&err==nil&&n>=1024&&n<=65535&&strconv.Itoa(n)==p
}
func newDisplay(m *Main,c displayConfig)(*displayService,error){
 if !exactPrivate(c.Bind)||!hex48(c.ReadToken)||c.ReadToken==m.cfg.AdminToken||len(c.Sources)<1||len(c.Sources)>10||c.Cert==""||c.Key==""{return nil,errors.New("invalid isolated display config")}
 ids:=[]string{};seen:=map[string]bool{}
 for id,ep:=range c.Sources{en,ok:=m.cfg.Servers[id];key,e:=base64.StdEncoding.DecodeString(en.Secret);if !ok||!validID(id)||!exactPrivate(ep)||ep==c.Bind||seen[ep]||e!=nil||len(key)!=32{return nil,errors.New("invalid display source")};seen[ep]=true;ids=append(ids,id)}
 sort.Strings(ids)
 return &displayService{m:m,cfg:c,ids:ids,cache:map[string]displayCache{},clients:make(chan struct{},10),client:&http.Client{Timeout:2*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return errors.New("redirect denied")},Transport:&http.Transport{Proxy:nil,DisableKeepAlives:true}}},nil
}
func openDisplay(m *Main,file string)(*displayService,error){
 b,e:=os.ReadFile(file);if e!=nil||len(b)>16384{return nil,errors.New("display config unavailable")}
 var c displayConfig;dec:=json.NewDecoder(bytes.NewReader(b));dec.DisallowUnknownFields();if dec.Decode(&c)!=nil||dec.Decode(new(any))!=io.EOF{return nil,errors.New("invalid display config")}
 d,e:=newDisplay(m,c);if e!=nil{return nil,e}
 pair,e:=tls.LoadX509KeyPair(c.Cert,c.Key);if e!=nil{return nil,errors.New("display TLS certificate unavailable")}
 d.ln,e=net.Listen("tcp4",c.Bind);if e!=nil{return nil,errors.New("display listener unavailable")}
 d.srv=&http.Server{Handler:d.handler(),TLSConfig:&tls.Config{Certificates:[]tls.Certificate{pair},MinVersion:tls.VersionTLS12},ReadHeaderTimeout:3*time.Second,ReadTimeout:5*time.Second,IdleTimeout:10*time.Second,MaxHeaderBytes:8192}
 return d,nil
}
func(d *displayService)close(){if d.srv!=nil{d.srv.Close()};if d.ln!=nil{d.ln.Close()}}
func(d *displayService)start(ctx context.Context){
 for _,id:=range d.ids{go func(id string){t:=time.NewTicker(time.Second);defer t.Stop();for{if ctx.Err()!=nil{return};_ = d.collect(ctx,id);select{case <-ctx.Done():return;case <-t.C:}}}(id)}
 go func(){if e:=d.srv.ServeTLS(d.ln,"","");e!=nil&&e!=http.ErrServerClosed{fmt.Fprintln(os.Stderr,"DISPLAY_LISTENER_FAILED")}}()
 fmt.Println("DISPLAY_READY",d.ln.Addr().String())
}
func displayMAC(key []byte,items ...any)[]byte{raw,_:=json.Marshal(items);mac:=hmac.New(sha256.New,key);mac.Write(raw);return mac.Sum(nil)}
func validGameDisplay(g gameDisplay,r Room)bool{
 if (r.Game!=boundGame&&(g.Schema!=2||g.GameID!=r.Game)||r.Game==boundGame&&(g.Schema!=1||g.GameID!=""))||r.Binding==nil||g.ReservationID!=r.ID||g.SessionID!=r.Binding.GameSessionID||g.HostBoot!=r.ServerBoot||g.Round!=1||(g.Phase!="waiting"&&g.Phase!="playing"&&g.Phase!="finished")||len(g.Classes)<1||len(g.Classes)>2{return false}
 if g.RemainingMS!=nil&&(*g.RemainingMS<0||*g.RemainingMS>300000){return false}
 if g.Phase=="playing"&&g.RemainingMS==nil{return false}
 if r.Game==hockeyGameID{return hockeyClassEnabled&&validHockeyDisplay(g,r)}
 if g.HockeyMatches!=nil{return false}
 if isCoopGame(r.Game){return validCoopDisplay(g,r)}
 if g.Metrics!=nil{return false}
 if r.Game==stairsGame{return validRaceDisplay(g,r)}
 capacity:=0
 for i,c:=range g.Classes{
  if c.Slot!=i+1||c.Capacity<1||c.Capacity>150||c.Joined<0||c.Joined>c.Capacity||c.Connected<0||c.Connected>c.Joined||c.Alive<0||c.Support<0||c.Out<0||c.Alive>c.Joined||c.Support>c.Joined||c.Out>c.Joined||c.Alive+c.Support+c.Out>c.Joined||c.Score<0||c.Score>1000000000{return false}
  if g.Phase!="waiting"&&c.Alive+c.Support+c.Out!=c.Joined{return false}
  if len(c.Students)!=c.Joined{return false}
  connected,alive,support,out,score,last:=0,0,0,0,0,0
  for _,p:=range c.Students{
   if r.BoardRoom!=nil&&r.BoardRoom.Roster!=nil&&!roomRosterHasNumber(r,p.Number){return false}
   if p.Number<=last||p.Number>150||p.Score<0||p.Score>1000000000-score{return false};last=p.Number;score+=p.Score
   if p.Connected{connected++}
   switch p.Status{case "alive":alive++;case "support":support++;case "out":out++;case "waiting":if g.Phase!="waiting"{return false};default:return false}
  }
  if connected!=c.Connected||alive!=c.Alive||support!=c.Support||out!=c.Out||score!=c.Score{return false}
  capacity+=c.Capacity
 }
 return capacity==r.Seats
}
func(d *displayService)collect(ctx context.Context,id string)error{
 ep:=d.cfg.Sources[id]
 d.m.mu.RLock();s:=d.m.sessions[id];need:=!d.m.liveLocked(id)||s.Endpoint!=ep||d.m.now().UnixMilli()-s.Seen>=5000;d.m.mu.RUnlock()
 if need{if e:=d.m.discover(id,ep);e!=nil{return e}}
 d.m.mu.RLock();s=d.m.sessions[id];eligible:=d.m.eligibleLocked(id);d.m.mu.RUnlock()
 if !eligible||s.Endpoint!=ep||!hex48(s.Boot){return errors.New("unverified game")}
 key,_:=base64.StdEncoding.DecodeString(d.m.cfg.Servers[id].Secret)
 g,e:=fetchGameDisplay(ctx,id,ep,s,key,d.client);if e!=nil{return e}
 d.m.mu.RLock();r,ok:=d.m.data.Rooms[g.ReservationID];same:=ok&&r.Server==id&&r.ServerEpoch==s.Epoch&&d.m.sessions[id].Epoch==s.Epoch&&d.m.eligibleLocked(id)&&validGameDisplay(g,r);d.m.mu.RUnlock()
 if !same{return errors.New("display does not match durable reservation")}
 d.mu.Lock();d.cache[id]=displayCache{g,s.Epoch,time.Now()};d.mu.Unlock();return nil
}
func(d *displayService)projection()[]publicMatch{
 out:=make([]publicMatch,0,len(d.ids))
 for i,id:=range d.ids{
  d.mu.RLock();v,ok:=d.cache[id];d.mu.RUnlock()
  p:=publicMatch{Slot:i+1,Status:"unavailable"}
  d.m.mu.RLock();s:=d.m.sessions[id];r,bound:=d.m.data.Rooms[v.value.ReservationID];valid:=ok&&bound&&r.Server==id&&r.ServerEpoch==s.Epoch&&v.epoch==s.Epoch&&d.m.eligibleLocked(id)&&validGameDisplay(v.value,r);d.m.mu.RUnlock()
  if valid&&r.Game==boundGame&&time.Since(v.received)<=4*time.Second{p.Status="live";sum:=sha256.Sum256([]byte(v.value.SessionID));p.MatchKey=hex.EncodeToString(sum[:]);p.Phase=v.value.Phase;p.Round=v.value.Round;p.RemainingMS=v.value.RemainingMS;p.Classes=v.value.Classes}
  out=append(out,p)
 }
 return out
}
func(d *displayService)handler()http.Handler{
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  w.Header().Set("Cache-Control","no-store");w.Header().Set("X-Content-Type-Options","nosniff")
  if r.TLS==nil||r.Host!=d.cfg.Bind||r.Header.Get("Origin")!=""||r.Header.Get("Forwarded")!=""||r.Header.Get("X-Forwarded-Host")!=""||r.Header.Get("X-Forwarded-Proto")!=""||subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")),[]byte("Bearer "+d.cfg.ReadToken))!=1{http.Error(w,"forbidden",403);return}
  if r.Method!="GET"||r.URL.Path!="/display/v1/events"{http.NotFound(w,r);return}
  hz:=1.0;if len(r.URL.Query())>0{q:=r.URL.Query();if len(q)!=1||len(q["hz"])!=1{http.Error(w,"bad rate",400);return};var e error;hz,e=strconv.ParseFloat(q.Get("hz"),64);if e!=nil||(hz!=2&&hz!=1&&hz!=.5&&hz!=.2){http.Error(w,"bad rate",400);return}}
  select{case d.clients<-struct{}{}:defer func(){<-d.clients}();default:http.Error(w,"display capacity",503);return}
  w.Header().Set("Content-Type","text/event-stream");w.Header().Set("X-Accel-Buffering","no")
  controller:=http.NewResponseController(w);ticker:=time.NewTicker(time.Duration(float64(time.Second)/hz));defer ticker.Stop()
  heartbeat:=time.NewTicker(5*time.Second);defer heartbeat.Stop()
  var previous []byte
  send:=func(force bool)bool{b,e:=json.Marshal(map[string]any{"schema":1,"matches":d.projection()});if e!=nil{return false};if !force&&bytes.Equal(b,previous){return true};previous=b;_ = controller.SetWriteDeadline(time.Now().Add(2*time.Second));_,e=fmt.Fprintf(w,"data: %s\n\n",b);return e==nil&&controller.Flush()==nil}
  if !send(true){return}
  for{select{case <-r.Context().Done():return;case <-ticker.C:if !send(false){return};case <-heartbeat.C:_ = controller.SetWriteDeadline(time.Now().Add(2*time.Second));if _,e:=fmt.Fprint(w,": heartbeat\n\n");e!=nil||controller.Flush()!=nil{return}}}
 })
}

// Shared request/response authentication for a single enrolled host. No public listener required.
func fetchGameDisplay(ctx context.Context,id,ep string,s Session,key []byte,client *http.Client)(gameDisplay,error){
 if len(key)!=32||!exactPrivate(ep)||!hex48(s.Boot){return gameDisplay{},errors.New("invalid display source")}
 var nonce [24]byte;if _,e:=rand.Read(nonce[:]);e!=nil{return gameDisplay{},e}
 q:=displayQuery{ID:id,Boot:s.Boot,Nonce:hex.EncodeToString(nonce[:]),ExpiresAt:time.Now().Add(5*time.Second).UnixMilli()}
 q.MAC=hex.EncodeToString(displayMAC(key,"hoja-display-request-v1",q.ID,q.Boot,q.Nonce,q.ExpiresAt))
 body,_:=json.Marshal(q);req,e:=http.NewRequestWithContext(ctx,"POST","http://"+ep+"/pool/v1/display",bytes.NewReader(body));if e!=nil{return gameDisplay{},e};req.Header.Set("Content-Type","application/json")
 res,e:=client.Do(req);if e!=nil{return gameDisplay{},e};defer res.Body.Close()
 raw,e:=io.ReadAll(io.LimitReader(res.Body,65537));if e!=nil||len(raw)>65536||res.StatusCode!=200||time.Now().UnixMilli()>=q.ExpiresAt{return gameDisplay{},errors.New("display response unavailable")}
 var env struct{Payload string `json:"payload"`;MAC string `json:"mac"`}
 if json.Unmarshal(raw,&env)!=nil||len(env.Payload)>32768{return gameDisplay{},errors.New("invalid display envelope")}
 sum:=sha256.Sum256([]byte(env.Payload));sig,e:=hex.DecodeString(env.MAC);if e!=nil||!hmac.Equal(sig,displayMAC(key,"hoja-display-response-v1",q.ID,q.Boot,q.Nonce,q.ExpiresAt,hex.EncodeToString(sum[:]))){return gameDisplay{},errors.New("display MAC mismatch")}
 var g gameDisplay;dec:=json.NewDecoder(bytes.NewReader([]byte(env.Payload)));dec.DisallowUnknownFields();if dec.Decode(&g)!=nil||dec.Decode(new(any))!=io.EOF{return gameDisplay{},errors.New("invalid display payload")}
 return g,nil
}

func roomRosterHasNumber(r Room,number int)bool{if r.BoardRoom==nil||r.BoardRoom.Roster==nil{return true};for _,p:=range r.BoardRoom.Roster.Students{if p.Number==number{return true}};return false}
