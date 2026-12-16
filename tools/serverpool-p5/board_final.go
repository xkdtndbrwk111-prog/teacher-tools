package main
import("encoding/json";"sort";"crypto/sha256";"encoding/hex")
type boardFinalStudent struct{Number int `json:"number"`;Status string `json:"status"`;Score *int `json:"score"`;Rank *int `json:"rank,omitempty"`}
type boardFinal struct{Reason string `json:"reason"`;WinnerNumber *int `json:"winnerNumber"`;Students []boardFinalStudent `json:"students"`;SharedMetrics map[string]int `json:"sharedMetrics,omitempty"`;Hockey *hockeyClassProjection `json:"hockey,omitempty"`}
// Only the immutable acknowledged result is authoritative, never the last live score.
func ownFinal(r Room,res Result)*boardFinal{
 if r.BoardRoom==nil||r.BoardRoom.Scope!="private"||r.BoardRoom.Mode!="individual"||len(r.BoardRoom.Classes)!=1||!r.Complete||r.Quarantined||!res.Acked||res.Room!=r.ID||res.ID!=r.ResultID||!validGameResult(r,res.ID,res.Payload){return nil}
 sum:=sha256.Sum256(res.Payload);if hex.EncodeToString(sum[:])!=res.Digest{return nil}
 gd,ok:=storedGameDigest(r,res.ID,res.Payload);if !ok||gd!=res.GameDigest{return nil}
 var env struct{RecordJSON string `json:"recordJson"`};if json.Unmarshal(res.Payload,&env)!=nil{return nil}
 if r.Game==hockeyGameID{v,ok:=parseHockeyClassRecord([]byte(env.RecordJSON),r.Binding.GameSessionID,r.Seats,hockeyRosterNumbers(r)...);if !ok||!hockeyClassEnabled{return nil};f:=&boardFinal{Reason:"class-complete",Students:[]boardFinalStudent{},Hockey:&v};for _,match:=range v.Matches{for _,p:=range match.Students{score:=p.Score;f.Students=append(f.Students,boardFinalStudent{Number:p.Number,Status:p.Outcome,Score:&score})}};return f}
 if r.Game==stairsGame{return stairsFinal([]byte(env.RecordJSON),r.Seats,extraFrozenNumbers(r)...)}
 if isCoopGame(r.Game){return coopFinal([]byte(env.RecordJSON),r.Game,r.Seats,extraFrozenNumbers(r)...)}
 var rec struct{Result struct{
  Mode string `json:"mode"`;Reason string `json:"reason"`;Winner json.RawMessage `json:"winner"`;Bots []json.RawMessage `json:"bots"`
  Rows []struct{ID string `json:"id"`;ClassID string `json:"classId"`;Number int `json:"number"`;Status string `json:"status"`;Score *int `json:"score"`;Bot bool `json:"bot"`} `json:"rows"`
 } `json:"result"`};if json.Unmarshal([]byte(env.RecordJSON),&rec)!=nil{return nil};v:=rec.Result
 if v.Mode!=""&&v.Mode!="individual"||len(v.Bots)!=0||len(v.Winner)==0{return nil}
 switch v.Reason{case "last-player","all-eliminated","time-limit":default:return nil}
 out:=&boardFinal{Reason:v.Reason,Students:[]boardFinalStudent{}};ids:=map[string]bool{};nums:=map[int]bool{};alive:=0
 var winner struct{PlayerID string `json:"playerId"`};hasWinner:=string(v.Winner)!="null"
 if hasWinner&&(json.Unmarshal(v.Winner,&winner)!=nil||winner.PlayerID==""){return nil}
 for _,p:=range v.Rows{if p.ID==""||ids[p.ID]||p.ClassID!="A"||p.Number<1||p.Number>150||nums[p.Number]||p.Bot||p.Status!="alive"&&p.Status!="out"||p.Score!=nil&&(*p.Score<0||*p.Score>1000000000){return nil};ids[p.ID]=true;nums[p.Number]=true;if p.Status=="alive"{alive++};if hasWinner&&p.ID==winner.PlayerID{if p.Status!="alive"{return nil};num:=p.Number;out.WinnerNumber=&num};out.Students=append(out.Students,boardFinalStudent{Number:p.Number,Status:p.Status,Score:p.Score})}
 if hasWinner!=(out.WinnerNumber!=nil)||v.Reason=="last-player"&&(!hasWinner||alive!=1)||v.Reason!="last-player"&&hasWinner||v.Reason=="all-eliminated"&&alive!=0{return nil}
 sort.Slice(out.Students,func(i,j int)bool{return out.Students[i].Number<out.Students[j].Number});return out
}
