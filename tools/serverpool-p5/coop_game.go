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
// This validator is deliberately not a reservation/capability switch.
// Enable neither game in P5 until signed setup, exact roster start,
// shared live projection and result recovery pass end-to-end.
func parseCoopOutcome(raw json.RawMessage,game string,seats int)(coopOutcome,bool){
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
 if !coopGameSeats(game,seats)||json.Unmarshal(raw,&v)!=nil||v.Schema!=2||v.GameID!=game||v.Round!=1||v.Mode!="coop"||v.Reason!="cooperative-complete"||len(v.Rows)!=seats{return out,false}
 var envelope map[string]json.RawMessage
 if json.Unmarshal(raw,&envelope)!=nil||len(envelope)!=7{return out,false}
 ids:=map[string]bool{};nums:=map[int]bool{}
 for _,r:=range v.Rows{
  if len(r)!=3{return out,false}
  var p coopParticipant
  if json.Unmarshal(r["id"],&p.ID)!=nil||json.Unmarshal(r["classId"],&p.ClassID)!=nil||json.Unmarshal(r["number"],&p.Number)!=nil||p.ID==""||p.ClassID!="A"||p.Number<1||p.Number>seats||ids[p.ID]||nums[p.Number]{return out,false}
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
