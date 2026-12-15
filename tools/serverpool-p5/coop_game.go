package main

import (
 "encoding/json"
 "sort"
)

const fishGame = "fish-bread"
const danceGame = "dance"

// A cooperative outcome belongs to one group. Students identify the
// participants only; they do not receive a duplicated score or a rank.
type coopParticipant struct {
 ID string `json:"id"`
 ClassID string `json:"classId"`
 Number int `json:"number"`
}
type coopOutcome struct {
 Schema int `json:"schema"`
 GameID string `json:"gameId"`
 Round int `json:"round"`
 Mode string `json:"mode"`
 Reason string `json:"reason"`
 Rows []coopParticipant `json:"rows"`
 Metrics map[string]int `json:"metrics"`
}
func coopGameSeats(game string,seats int)bool{
 return game==fishGame&&(seats==2||seats==4)||game==danceGame&&seats==2
}
func coopMetricKeys(game string)[]string{
 switch game{
 case fishGame:return []string{"earned","served","lost","combo"}
 case danceGame:return []string{"score","combo","miss"}
 default:return nil
 }
}
// Shared outcome validation for explicit signed candidate hosts.
func parseCoopOutcome(raw json.RawMessage,game string,seats int,numbers ...int)(coopOutcome,bool){
 var out coopOutcome
 var v struct{
  Schema int `json:"schema"`
  GameID string `json:"gameId"`
  Round int `json:"round"`
  Mode string `json:"mode"`
  Reason string `json:"reason"`
  Rows []map[string]json.RawMessage `json:"rows"`
  Metrics map[string]*int `json:"metrics"`
 }
 if !validExtraSeatSet(seats,numbers)||!coopGameSeats(game,seats)||uniqueControlJSON(raw)!=nil||json.Unmarshal(raw,&v)!=nil||v.Schema!=2||v.GameID!=game||v.Round!=1||v.Mode!="coop"||v.Reason!="cooperative-complete"||len(v.Rows)!=seats{return out,false}
 var envelope map[string]json.RawMessage
 if json.Unmarshal(raw,&envelope)!=nil||len(envelope)!=7{return out,false}
 ids:=map[string]bool{};nums:=map[int]bool{}
 for _,r:=range v.Rows{
  if len(r)!=3{return out,false}
  var p coopParticipant
  if json.Unmarshal(r["id"],&p.ID)!=nil||json.Unmarshal(r["classId"],&p.ClassID)!=nil||json.Unmarshal(r["number"],&p.Number)!=nil||p.ID==""||p.ClassID!="A"||!extraSeatAllowed(p.Number,seats,numbers)||ids[p.ID]||nums[p.Number]{return out,false}
  ids[p.ID]=true;nums[p.Number]=true;out.Rows=append(out.Rows,p)
 }
 keys:=coopMetricKeys(game)
 if len(v.Metrics)!=len(keys){return out,false}
 out.Metrics=map[string]int{}
 for _,key:=range keys{n:=v.Metrics[key];if n==nil||*n<0||*n>1000000000{return coopOutcome{},false};out.Metrics[key]=*n}
 sort.Slice(out.Rows,func(i,j int)bool{return out.Rows[i].Number<out.Rows[j].Number})
 out.Schema=v.Schema;out.GameID=v.GameID;out.Round=v.Round;out.Mode=v.Mode;out.Reason=v.Reason
 return out,true
}

func isCoopGame(game string)bool{return game==fishGame||game==danceGame}
func coopDuration(game string)int{switch game{case fishGame:return 120000;case danceGame:return 63000};return 0}
func requiredStudents(r Room,joined,connected int)bool{
 if r.Game==hockeyGameID{return hockeyClassEnabled&&hockeySeats(r.Seats)&&joined==r.Seats&&connected==r.Seats}
 if isCoopGame(r.Game){return coopGameSeats(r.Game,r.Seats)&&joined==r.Seats&&connected==r.Seats}
 return joined>=2&&connected>=2
}
func coopMetrics(game string,raw map[string]*int)(map[string]int,bool){
 keys:=coopMetricKeys(game);if len(keys)==0||len(raw)!=len(keys){return nil,false}
 out:=map[string]int{}
 for _,k:=range keys{n:=raw[k];if n==nil||*n<0||*n>1000000000{return nil,false};out[k]=*n}
 return out,true
}
func validCoopDisplay(g gameDisplay,r Room)bool{
 if !coopGameSeats(r.Game,r.Seats)||len(g.Classes)!=1||g.RemainingMS!=nil&&(*g.RemainingMS<0||*g.RemainingMS>coopDuration(r.Game)){return false}
 c:=g.Classes[0];if c.Slot!=1||c.Capacity!=r.Seats||c.Joined<0||c.Joined>r.Seats||c.Connected<0||c.Connected>c.Joined||len(c.Students)!=c.Joined||c.Score!=0||c.Alive!=0||c.Support!=0||c.Out!=0{return false}
 status:="waiting"
 if g.Phase=="waiting"{if g.Metrics!=nil||g.RemainingMS!=nil{return false}}else{if c.Joined!=r.Seats||g.RemainingMS==nil{return false};if _,ok:=coopMetrics(r.Game,g.Metrics);!ok{return false};status="cooperating";if g.Phase=="finished"{status="finished"}}
 numbers:=extraRosterNumbers(r);if !validExtraSeatSet(r.Seats,numbers){return false}
 last,connected:=0,0
 for _,p:=range c.Students{if p.Number<=last||!extraSeatAllowed(p.Number,r.Seats,numbers)||p.Status!=status||p.Score!=0{return false};last=p.Number;if p.Connected{connected++}}
 return connected==c.Connected
}
func coopFinal(record []byte,game string,seats int,numbers ...int)*boardFinal{
 var rec struct{Result json.RawMessage};if json.Unmarshal(record,&rec)!=nil{return nil};v,ok:=parseCoopOutcome(rec.Result,game,seats,numbers...);if !ok{return nil}
 f:=&boardFinal{Reason:v.Reason,SharedMetrics:v.Metrics,Students:[]boardFinalStudent{}}
 for _,p:=range v.Rows{f.Students=append(f.Students,boardFinalStudent{Number:p.Number,Status:"finished"})}
 return f
}
