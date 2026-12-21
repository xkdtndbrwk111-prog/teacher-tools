package nativeboard

import (
 "bufio"
 "bytes"
 "context"
 "encoding/json"
 "errors"
 "io"
 "os"
 "path/filepath"
 "time"
 "unicode/utf8"
)

// Broker is a private-pipe child of the trusted Windows host, not a web server.
// Pairing inputs must come from native teacher controls, never arbitrary JS.
type Broker struct {
 path string
 journalPath string
 client *Client
 manager *Manager
 pending *PairRequest
 credential Credential
 dual *automaticCoordinator
 usbOnly *usbOnlyCoordinator
 usbStartup *usbOnlyStartup
 stopDual func()
}
func OpenBroker(profile string)(*Broker,error){
 b:=&Broker{path:filepath.Join(profile,"board.dat"),journalPath:filepath.Join(profile,"intent.dat")}
 c,e:=LoadCredential(b.path);if errors.Is(e,os.ErrNotExist){return b,nil};if e!=nil{return nil,e}
 if e=b.install(c);e!=nil{return nil,e};return b,nil
}
func(b *Broker)install(c Credential)error{
 client,e:=New(c);if e!=nil{return e}
 var manager *Manager
 if c.Token!=""{
  j,e:=NewJournal(b.journalPath,c);if e!=nil{client.Close();return e}
  manager,e=NewManager(client,j);if e!=nil{client.Close();return e}
 }
 if b.client!=nil{b.client.Close()}
 b.client=client;b.manager=manager;b.credential=c;return nil
}
func(b *Broker)Close(){if b.stopDual!=nil{b.stopDual();b.stopDual=nil};if b.client!=nil{b.client.Close()};b.pending=nil}
type pipeRequest struct {
 ID uint64 `json:"id"`
 Op string `json:"op"`
 Args json.RawMessage `json:"args"`
}
type pipeResponse struct{
 ID uint64 `json:"id"`
 OK bool `json:"ok"`
 Data any `json:"data,omitempty"`
 Error string `json:"error,omitempty"`
}
func strictObject(raw []byte,keys []string,out any)bool{
 d:=json.NewDecoder(bytes.NewReader(raw));t,e:=d.Token();if e!=nil||t!=json.Delim('{'){return false}
 seen:=map[string]bool{};allowed:=map[string]bool{};for _,k:=range keys{allowed[k]=true}
 for d.More(){key,e:=d.Token();k,ok:=key.(string);if e!=nil||!ok||seen[k]||!allowed[k]{return false};seen[k]=true;var v json.RawMessage;if d.Decode(&v)!=nil||bytes.Equal(bytes.TrimSpace(v),[]byte("null")){return false}}
 if t,e=d.Token();e!=nil||t!=json.Delim('}')||d.Decode(new(any))!=io.EOF||len(seen)!=len(keys){return false}
 return json.Unmarshal(raw,out)==nil
}
type pairArgs struct{Endpoint string `json:"endpoint"`;Pin string `json:"pin"`;Code string `json:"code"`}
func(b *Broker)requestPair(ctx context.Context,q pairArgs)(any,error){
 if b.manager!=nil{return nil,errors.New("already paired; native administrator required")}
 c:=b.credential
 if c.BoardID==""{id,e:=ID();if e!=nil{return nil,e};c=Credential{Endpoint:q.Endpoint,Pin:q.Pin,BoardID:id}}
 if c.Endpoint!=q.Endpoint||c.Pin!=q.Pin{return nil,errors.New("endpoint or pin changed; native administrator required")}
 if !validCredential(c,false){return nil,errors.New("invalid pairing endpoint")}
 if e:=SaveCredential(b.path,c);e!=nil{return nil,e}
 if e:=b.install(c);e!=nil{return nil,e}
 p,e:=b.client.RequestPair(ctx,q.Code);if e!=nil{return nil,e};b.pending=&p
 return map[string]string{"boardId":c.BoardID,"requestId":p.RequestID},nil
}
func(b *Broker)claimPair(ctx context.Context)(any,error){
 if b.pending==nil||b.client==nil||b.manager!=nil{return nil,errors.New("no pending pairing")}
 c,e:=b.client.ClaimPair(ctx,*b.pending);if e!=nil{return nil,e}
 // Do not emit the token or claim. If storage fails, no board is activated.
 if e=SaveCredential(b.path,c);e!=nil{return nil,e};b.pending=nil
 if e=b.install(c);e!=nil{return nil,e}
 return Identity{c.BoardID,c.ClassID,c.ClassLabel},nil
}
type SafeStudent struct{Number int `json:"number"`;Status string `json:"status"`;Score int `json:"score"`;Connected bool `json:"connected"`}
type SafeFinalStudent struct{Number int `json:"number"`;Status string `json:"status"`;Score *int `json:"score"`;Rank *int `json:"rank,omitempty"`}
type SafeFinal struct{Hockey *HockeyFinal `json:"hockey,omitempty"`;Reason string `json:"reason"`;WinnerNumber *int `json:"winnerNumber"`;Students []SafeFinalStudent `json:"students"`;SharedMetrics map[string]*int `json:"sharedMetrics,omitempty"`}
type SafeRoom struct{
 HockeyMatches []HockeyLiveMatch `json:"hockeyMatches,omitempty"`
 RoomID string `json:"roomId"`
 HostBoardID string `json:"hostBoardId"`
 Scope string `json:"scope"`
 Game string `json:"game"`
 Mode string `json:"mode"`
 DurationMS int `json:"durationMs"`
 Seats int `json:"seats"`
 Classes []struct{ClassID string `json:"classId"`;BoardID string `json:"boardId"`;ClassLabel string `json:"classLabel"`;Seats int `json:"seats"`;Ready bool `json:"ready"`} `json:"classes"`
 Phase string `json:"phase"`
 Available bool `json:"available"`
 CanStart bool `json:"canStart"`
 CanCancel bool `json:"canCancel,omitempty"`
 Joined *int `json:"joined"`
 Connected *int `json:"connected"`
 ResultID string `json:"resultId,omitempty"`
 ReviewAvailable bool `json:"reviewAvailable,omitempty"`
 ResultReviewed bool `json:"resultReviewed,omitempty"`
 LiveStudents []SafeStudent `json:"liveStudents"`
 RemainingMS *int `json:"remainingMs"`
 SharedMetrics map[string]*int `json:"sharedMetrics,omitempty"`
 Final *SafeFinal `json:"final"`
 Roster *RoomRoster `json:"roster,omitempty"`
}
type SafeState struct{
 Kind string `json:"kind"`
 P5Boot string `json:"p5Boot"`
 Revision uint64 `json:"revision"`
 ControlReady bool `json:"controlReady"`
 AdmissionOpen *bool `json:"admissionOpen,omitempty"`
 Unresolved bool `json:"unresolved"`
 Recovery string `json:"recovery,omitempty"`
 Room *SafeRoom `json:"room"`
}
func isCoop(game string)bool{return game=="fish-bread"||game=="dance"}
func validSharedMetrics(game string,v map[string]*int)bool{
 keys:=[]string{"score","combo","miss"};if game=="fish-bread"{keys=[]string{"earned","served","lost","combo"}}
 if !isCoop(game)||len(v)!=len(keys){return false};for _,k:=range keys{n:=v[k];if n==nil||*n<0||*n>1000000000{return false}};return true
}
func safeState(s State,c Credential)(SafeState,error){
 v:=s.Current;out:=SafeState{Kind:"native-board-state-v1",P5Boot:v.P5Boot,Revision:v.Revision,ControlReady:v.ControlReady&&!s.Unresolved,AdmissionOpen:v.AdmissionOpen,Unresolved:s.Unresolved}
 if s.Unresolved&&(s.Receipt=="missing"||s.Receipt=="pending"){out.Recovery=s.Receipt}
 if !hexN(v.P5Boot,48)||v.Revision==0||len(v.Room)==0{return SafeState{},errors.New("invalid state")}
 if bytes.Equal(bytes.TrimSpace(v.Room),[]byte("null")){return out,nil}
 var room SafeRoom;if json.Unmarshal(v.Room,&room)!=nil||!hexN(room.RoomID,48)||room.HostBoardID!=c.BoardID||room.Scope!="private"||!validOpenGame(room.Game,room.Seats,room.DurationMS)||room.Mode!="individual"||len(room.Classes)!=1{return SafeState{},errors.New("room scope invalid")}
 cl:=room.Classes[0];if cl.BoardID!=c.BoardID||cl.ClassID!=c.ClassID||cl.ClassLabel!=c.ClassLabel||cl.Seats!=room.Seats{return SafeState{},errors.New("class scope invalid")}
 // canCancel only for a room that has not started; a stale linked room
 // (unavailable) is shown without its roster so it can still be closed.
 if !cancelPhase(room.Phase){room.CanCancel=false}
 if room.Roster!=nil&&room.CanCancel&&room.Phase=="unavailable"{room.Roster=nil}
 if room.Roster!=nil{if (room.Game!="puzzle-bubble"&&room.Game!="air-hockey")||room.Roster.ClassID!=c.ClassID||!validRoomRoster(room.Roster,room.Seats){return SafeState{},errors.New("invalid roster binding")};if !room.Available||room.Phase=="reserved"||room.Phase=="result-pending"||room.Phase=="unavailable"{return SafeState{},errors.New("roster without verified room")}}
 switch room.Phase{case "reserved","waiting","countdown","playing","result-pending","results","unavailable":default:return SafeState{},errors.New("unknown room phase")}
 if room.Joined!=nil&&(*room.Joined<0||*room.Joined>room.Seats)||room.Connected!=nil&&(room.Joined==nil||*room.Connected<0||*room.Connected>*room.Joined){return SafeState{},errors.New("invalid room counts")}
 if room.Phase=="results"{if room.ResultID==""{return SafeState{},errors.New("result unavailable")}}else if room.ResultID!=""{return SafeState{},errors.New("unexpected result ID")}
 if room.ResultReviewed&&!room.ReviewAvailable||room.ReviewAvailable&&(room.Phase!="results"||!room.Available||room.Final==nil||room.Seats>22||(room.Game!="air-hockey"&&room.Game!="puzzle-bubble")||!validReviewResultID(room.ResultID)){return SafeState{},errors.New("invalid review readiness")}
 if room.Game=="air-hockey"{if !hockeyRawScoresPresent(v.Room){return SafeState{},errors.New("invalid hockey live fields")};if e:=validateHockeyRoom(&room,out.ControlReady&&(v.AdmissionOpen==nil||*v.AdmissionOpen));e!=nil{return SafeState{},e};out.Room=&room;return out,nil}
 coop:=isCoop(room.Game)
 if room.Phase!="waiting"||!room.Available||!out.ControlReady||(v.AdmissionOpen!=nil&&!*v.AdmissionOpen)||coop&&(room.Joined==nil||room.Connected==nil||*room.Joined!=room.Seats||*room.Connected!=room.Seats){room.CanStart=false}
 if !room.Available{out.ControlReady=false;room.Joined=nil;room.Connected=nil;room.LiveStudents=nil;room.RemainingMS=nil;room.SharedMetrics=nil}
 if room.LiveStudents!=nil{
  if room.Joined==nil||room.Connected==nil||len(room.LiveStudents)!=*room.Joined||(room.Phase!="waiting"&&room.Phase!="countdown"&&room.Phase!="playing"){return SafeState{},errors.New("invalid live students")}
  last,connected,total:=0,0,0
  for _,p:=range room.LiveStudents{if !rosterContains(room.Roster,p.Number)||p.Number<=last||p.Number>150||p.Score<0||p.Score>1000000000-total{return SafeState{},errors.New("invalid live student")};last=p.Number;total+=p.Score;if p.Connected{connected++}
   if coop{
    expected:="waiting";if room.Phase=="playing"{expected="cooperating"};if p.Number>room.Seats||p.Score!=0||p.Status!=expected{return SafeState{},errors.New("invalid cooperative student")}
   }else if room.Game=="infinite-stairs"{
    expected:="waiting";if room.Phase=="playing"{expected="racing"};if p.Number>room.Seats||p.Score>2000||p.Status!=expected||expected=="waiting"&&p.Score!=0{return SafeState{},errors.New("invalid race student")}
   }else{switch p.Status{case "alive","support","out":case "waiting":if room.Phase=="playing"{return SafeState{},errors.New("invalid player status")};default:return SafeState{},errors.New("invalid player status")}}
  }
  if connected!=*room.Connected{return SafeState{},errors.New("invalid live connection count")}
  if room.RemainingMS!=nil&&(*room.RemainingMS<0||*room.RemainingMS>room.DurationMS){return SafeState{},errors.New("invalid remaining time")}
  if room.Phase=="playing"&&room.RemainingMS==nil{return SafeState{},errors.New("missing remaining time")}
  if coop&&room.Phase=="playing"{if *room.Joined!=room.Seats||!validSharedMetrics(room.Game,room.SharedMetrics){return SafeState{},errors.New("invalid cooperative live metrics")}}else if room.SharedMetrics!=nil{return SafeState{},errors.New("unexpected shared metrics")}
 }else{room.RemainingMS=nil;if room.SharedMetrics!=nil{return SafeState{},errors.New("metrics without roster")}}
 if room.Final!=nil{
  f:=room.Final;if room.Phase!="results"||!room.Available||len(f.Students)<2||len(f.Students)>room.Seats{return SafeState{},errors.New("invalid final")};last,alive:=0,0;winner:=false
  if coop{
   if f.Reason!="cooperative-complete"||f.WinnerNumber!=nil||len(f.Students)!=room.Seats||!validSharedMetrics(room.Game,f.SharedMetrics){return SafeState{},errors.New("invalid cooperative final")}
   for _,p:=range f.Students{if p.Number<=last||p.Number>room.Seats||p.Status!="finished"||p.Score!=nil||p.Rank!=nil{return SafeState{},errors.New("invalid cooperative final row")};last=p.Number}
  }else if f.SharedMetrics!=nil{return SafeState{},errors.New("unexpected final metrics")}else if room.Game=="infinite-stairs"{
   if f.Reason!="race-complete"||f.WinnerNumber!=nil{return SafeState{},errors.New("invalid race outcome")}
   for _,p:=range f.Students{if p.Number<=last||p.Number>room.Seats||p.Status!="finished"||p.Score==nil||*p.Score<0||*p.Score>2000||p.Rank==nil{return SafeState{},errors.New("invalid race row")};last=p.Number}
   for _,p:=range f.Students{rank:=1;for _,other:=range f.Students{if *other.Score>*p.Score{rank++}};if *p.Rank!=rank{return SafeState{},errors.New("invalid race rank")}}
  }else{
  for _,p:=range f.Students{if !rosterContains(room.Roster,p.Number)||p.Number<=last||p.Number>150||p.Score!=nil&&(*p.Score<0||*p.Score>1000000000)||p.Status!="alive"&&p.Status!="out"||p.Rank!=nil{return SafeState{},errors.New("invalid final row")};last=p.Number;if p.Status=="alive"{alive++};if f.WinnerNumber!=nil&&*f.WinnerNumber==p.Number&&p.Status=="alive"{winner=true}}
  switch f.Reason{case "last-player":if !winner||alive!=1{return SafeState{},errors.New("invalid winner")};case "all-eliminated":if f.WinnerNumber!=nil||alive!=0{return SafeState{},errors.New("invalid outcome")};case "time-limit":if f.WinnerNumber!=nil{return SafeState{},errors.New("invalid outcome")};default:return SafeState{},errors.New("invalid result reason")}
  }
 }
 out.Room=&room;return out,nil
}
func(b *Broker)runLegacy(ctx context.Context,q pipeRequest)(any,error){
 if q.Op=="pair-request"{var a pairArgs;if !strictObject(q.Args,[]string{"endpoint","pin","code"},&a){return nil,errors.New("invalid arguments")};return b.requestPair(ctx,a)}
 if q.Op=="pair-claim"{var a struct{};if !strictObject(q.Args,nil,&a){return nil,errors.New("invalid arguments")};return b.claimPair(ctx)}
 if q.Op=="identity"{var a struct{};if !strictObject(q.Args,nil,&a){return nil,errors.New("invalid arguments")};if b.manager==nil{return map[string]bool{"paired":false},nil};id,e:=b.client.Me(ctx);if e!=nil{return nil,e};return id,nil}
 if b.manager==nil{return nil,errors.New("board unpaired")}
 var s State;var e error
 switch q.Op{
 case "current","retry","recover":
  var a struct{};if !strictObject(q.Args,nil,&a){return nil,errors.New("invalid arguments")}
  if q.Op=="current"{s,e=b.manager.Refresh(ctx)}else if q.Op=="recover"{s,e=b.manager.Recover(ctx)}else{s,e=b.manager.Retry(ctx)}
 case "open-linked":
  var a struct{Game string `json:"game"`;Seats int `json:"seats"`;DurationMS int `json:"durationMs"`;Roster json.RawMessage `json:"roster"`}
  if !strictObject(q.Args,[]string{"game","seats","durationMs","roster"},&a){return nil,errors.New("invalid arguments")}
  roster,e:=decodeRoomRoster(a.Roster,a.Seats);if e!=nil||roster.ClassID!=b.credential.ClassID{return nil,errors.New("invalid roster scope")}
  s,e=b.manager.OpenLinkedGameRoom(ctx,a.Game,a.Seats,a.DurationMS,roster);if e!=nil{return nil,e}
 case "open":
  var a struct{Game string `json:"game"`;Seats int `json:"seats"`;DurationMS int `json:"durationMs"`}
  if !strictObject(q.Args,[]string{"game","seats","durationMs"},&a){
   a.Game="puzzle-bubble";if !strictObject(q.Args,[]string{"seats","durationMs"},&a){return nil,errors.New("invalid arguments")}
  };s,e=b.manager.OpenGameRoom(ctx,a.Game,a.Seats,a.DurationMS)
 case "setup","ready","start":
  var a struct{RoomID string `json:"roomId"`};if !strictObject(q.Args,[]string{"roomId"},&a){return nil,errors.New("invalid arguments")};s,e=b.manager.RoomAction(ctx,q.Op,a.RoomID)
 case "cancel":
  var a struct{RoomID string `json:"roomId"`};if !strictObject(q.Args,[]string{"roomId"},&a)||!hexN(a.RoomID,48){return nil,errors.New("invalid arguments")};s,e=b.manager.CancelRoom(ctx,a.RoomID)
 case "confirm-result-review":
  var a struct{RoomID string `json:"roomId"`;ResultID string `json:"resultId"`;P5Boot string `json:"p5Boot"`}
  if !strictObject(q.Args,[]string{"roomId","resultId","p5Boot"},&a)||!hexN(a.RoomID,48)||!validReviewResultID(a.ResultID)||!hexN(a.P5Boot,48){return nil,errors.New("invalid review arguments")}
  current,e:=b.manager.Refresh(ctx);if e!=nil||current.Unresolved{return nil,errors.New("review state unavailable")}
  v,e:=safeState(current,b.credential);if e!=nil||!v.ControlReady||v.P5Boot!=a.P5Boot||v.Room==nil||v.Room.RoomID!=a.RoomID||v.Room.ResultID!=a.ResultID||!v.Room.ReviewAvailable||v.Room.Final==nil{return nil,errors.New("review scope unavailable")}
  if e=b.client.ConfirmReview(ctx,v,current.Current.Room);e!=nil{return nil,e}
  return map[string]bool{"reviewed":true,"deletionAuthorized":false},nil
 case "invitation":
  var a struct{RoomID string `json:"roomId"`;P5Boot string `json:"p5Boot"`};if !strictObject(q.Args,[]string{"roomId","p5Boot"},&a){return nil,errors.New("invalid arguments")}
  current,e:=b.manager.Refresh(ctx);if e!=nil||current.Unresolved{return nil,errors.New("state unavailable")}
  v,e:=safeState(current,b.credential);if e!=nil||!v.ControlReady||v.Room==nil||v.Room.RoomID!=a.RoomID||v.P5Boot!=a.P5Boot{return nil,errors.New("invitation scope invalid")}
  inv,e:=b.client.Invitation(ctx,a.RoomID,a.P5Boot);if e!=nil{return nil,e}
  return map[string]any{"roomId":inv.RoomID,"classId":inv.ClassID,"p5Boot":inv.P5Boot,"url":inv.URL,"rejoinOnly":inv.RejoinOnly},nil
 default:return nil,errors.New("unknown operation")
 }
 if e!=nil{return nil,e}
 return safeState(s,b.credential)
}
// No requests are logged. Only the sanitized response is written to the pipe.
func(b *Broker)Serve(in io.Reader,out io.Writer)error{
 sc:=bufio.NewScanner(in);sc.Buffer(make([]byte,4096),65536);enc:=json.NewEncoder(out);last:=uint64(0)
 for sc.Scan(){
  var q pipeRequest
  // Legacy .NET Framework Process.StandardInput may emit a UTF-8 preamble
  // before the first frame even when the caller writes to BaseStream.
  // Only one stream-leading preamble is permitted; later BOMs remain invalid.
  raw:=sc.Bytes();if last==0{raw=bytes.TrimPrefix(raw,[]byte{0xef,0xbb,0xbf})}
  if !utf8.Valid(raw)||!strictObject(raw,[]string{"id","op","args"},&q)||len(raw)>8192&&q.Op!="open-linked"||q.ID<=last||q.ID>9007199254740991{return errors.New("invalid pipe frame")}
  last=q.ID;ctx,cancel:=context.WithTimeout(context.Background(),40*time.Second);v,e:=b.run(ctx,q);cancel()
  res:=pipeResponse{ID:q.ID,OK:e==nil,Data:v}
  if e!=nil{res.Data=nil;res.Error="operation-unavailable"}
  if e=enc.Encode(res);e!=nil{return e}
 }
 return sc.Err()
}
