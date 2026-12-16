package main
import("crypto/sha256";"encoding/hex";"encoding/json";"errors";"regexp")
const boundGame="puzzle-bubble"
const stairsGame="infinite-stairs"
const hockeyGameID="air-hockey"
func hockeySeats(n int)bool{return n>=2&&n<=22&&n%2==0}
func isBoundGame(game string)bool{return game==boundGame||game==stairsGame||isCoopGame(game)||hockeyClassEnabled&&game==hockeyGameID}
func validPrivateGameConfig(game,mode string,seats,duration int)bool{return mode=="individual"&&(game==boundGame&&seats>=2&&seats<=150&&duration>=10000&&duration<=300000||game==stairsGame&&seats>=2&&seats<=30&&duration==40000||coopGameSeats(game,seats)&&duration==coopDuration(game)||hockeyClassEnabled&&game==hockeyGameID&&hockeySeats(seats)&&duration==90000)}
var hex48re=regexp.MustCompile("^[a-f0-9]{48}$")
var hex64re=regexp.MustCompile("^[a-f0-9]{64}$")
func hex48(s string)bool{return hex48re.MatchString(s)}
func hex64(s string)bool{return hex64re.MatchString(s)}
// Durable intent BEFORE setup; one reservation, one process, one game.
type GameBinding struct {
 PriorSessionID string `json:"priorSessionId"`
 SetupDigest string `json:"setupDigest"`
 GameSessionID string `json:"gameSessionId,omitempty"`
}
type bindingProof struct{Server,Boot,Session string}
func validStoredBinding(r Room)bool {
 if !isBoundGame(r.Game){return r.Binding==nil}
 if !hex48(r.ID){return false}
 b:=r.Binding
 if b==nil{return !r.Active&&!r.Complete}
 if !hex48(b.PriorSessionID)||b.PriorSessionID==r.ID||!hex64(b.SetupDigest){return false}
 if b.GameSessionID==""{return !r.Active&&!r.Complete}
 return hex48(b.GameSessionID)&&b.GameSessionID!=b.PriorSessionID&&b.GameSessionID!=r.ID
}
func checkBinding(r Room,proof []bindingProof)bool{
 if !isBoundGame(r.Game){return true}
 return r.Binding!=nil&&hex48(r.Binding.GameSessionID)&&len(proof)==1&&proof[0].Server==r.Server&&proof[0].Boot==r.ServerBoot&&proof[0].Session==r.Binding.GameSessionID
}
func(m *Main) boundRoom(d *persisted,id,server,boot string)(Room,error){
 r,ok:=d.Rooms[id]
 if !ok||!isBoundGame(r.Game)||r.Server!=server||r.ServerBoot!=boot||r.Complete||prebindCancelled(r)||!m.eligibleLocked(server)||m.sessions[server].Epoch!=r.ServerEpoch{return Room{},errors.New("game reservation unavailable")}
 return r,nil
}
func(m *Main) bindIntent(id,server,boot,prior,digest string)error{
 return m.change(func(d *persisted)(bool,error){
  r,e:=m.boundRoom(d,id,server,boot);if e!=nil{return false,e}
  if !hex48(prior)||prior==id||!hex64(digest){return false,errors.New("invalid setup intent")}
  if r.Binding!=nil{if r.Binding.PriorSessionID==prior&&r.Binding.SetupDigest==digest{return false,nil};return false,errors.New("setup intent conflict")}
  if r.Active{return false,errors.New("active reservation")}
  r.Binding=&GameBinding{PriorSessionID:prior,SetupDigest:digest};d.Rooms[id]=r;return true,nil
 })
}
func(m *Main) bindGame(id,server,boot,session,digest string)error{
 return m.change(func(d *persisted)(bool,error){
  r,e:=m.boundRoom(d,id,server,boot);if e!=nil{return false,e}
  if r.Binding==nil||r.Binding.SetupDigest!=digest||!hex48(session)||session==id||session==r.Binding.PriorSessionID{return false,errors.New("invalid game binding")}
  if r.Binding.GameSessionID!=""{if r.Binding.GameSessionID==session{return false,nil};return false,errors.New("game binding conflict")}
  for _,other:=range d.Rooms{if other.ID!=id&&other.Binding!=nil&&other.Binding.GameSessionID==session{return false,errors.New("game session already bound")}}
  b:=*r.Binding;b.GameSessionID=session;r.Binding=&b;d.Rooms[id]=r;return true,nil
 })
}
// Preserve original record text; P5 canonicalization must not reorder the nested result.
func validGameResult(room Room,rid string,p json.RawMessage)bool{
 if room.Binding==nil||!hex48(room.Binding.GameSessionID){return false}
 var envelope struct{Schema int `json:"schema"`; Reservation string `json:"reservationId"`; RecordJSON string `json:"recordJson"`}
 if json.Unmarshal(p,&envelope)!=nil||envelope.Schema!=1||envelope.Reservation!=room.ID||len(envelope.RecordJSON)>100000{return false}
 var r struct{Schema int `json:"schema"`; ID string `json:"resultId"`; Session string `json:"sessionId"`; Game string `json:"gameId"`; Round int `json:"round"`; Rules string `json:"rulesBuild"`; Digest string `json:"digest"`; Result json.RawMessage `json:"result"`}
 if json.Unmarshal([]byte(envelope.RecordJSON),&r)!=nil||r.Schema!=1||r.ID!=rid||r.Session!=room.Binding.GameSessionID||r.Game!=room.Game||!isBoundGame(room.Game)||r.Round!=1||r.ID!=r.Session+"-1"||!hex64(r.Rules)||!hex64(r.Digest){return false}
 var result struct{Round int `json:"round"`;Reason string `json:"reason"`;Rows []json.RawMessage `json:"rows"`}
 if json.Unmarshal(r.Result,&result)!=nil||result.Round!=1||len(result.Rows)<2||len(result.Rows)>room.Seats{return false}
 if room.BoardRoom!=nil&&room.BoardRoom.Roster!=nil{seen:=map[int]bool{};for _,raw:=range result.Rows{var row struct{Number int;ClassID string};if json.Unmarshal(raw,&row)!=nil||row.ClassID!="A"||!roomRosterHasNumber(room,row.Number)||seen[row.Number]{return false};seen[row.Number]=true}}
 if (room.Game==stairsGame||isCoopGame(room.Game))&&room.StudentGate!=nil&&room.StudentGate.Admission!=nil&&!exactExtraScopedResultRows(room,result.Rows){return false}
 if room.Game==hockeyGameID{_,ok:=parseHockeyClassRecord([]byte(envelope.RecordJSON),r.Session,room.Seats,hockeyRosterNumbers(room)...);return hockeyClassEnabled&&ok}
 if room.Game==stairsGame{if _,ok:=parseStairsOutcome(r.Result,room.Seats,extraFrozenNumbers(room)...);!ok{return false}}else if isCoopGame(room.Game){if _,ok:=parseCoopOutcome(r.Result,room.Game,room.Seats,extraFrozenNumbers(room)...);!ok{return false}}else{switch result.Reason{case "last-player","last-class","all-eliminated","time-limit":default:return false}}
 raw,e:=json.Marshal(r.Result);if e!=nil{return false};sum:=sha256.Sum256(raw);return hex.EncodeToString(sum[:])==r.Digest
}
func storedGameDigest(room Room,rid string,p json.RawMessage)(string,bool){
	if !validGameResult(room,rid,p){return "",false}
	var envelope struct{RecordJSON string `json:"recordJson"`}
	if json.Unmarshal(p,&envelope)!=nil{return "",false}
	var record struct{Digest string `json:"digest"`}
	if json.Unmarshal([]byte(envelope.RecordJSON),&record)!=nil||!hex64(record.Digest){return "",false}
	return record.Digest,true
}
