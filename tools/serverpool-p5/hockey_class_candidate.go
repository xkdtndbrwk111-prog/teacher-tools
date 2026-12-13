package main

import (
 "bytes"
 "encoding/json"
 "io"
)

// Candidate only: validate an aggregate before enabling air-hockey in isBoundGame.
// One P5 room/session, 1–11 independent duels. No global ranking or winner.
type hockeyResultRecord struct {
 Schema int `json:"schema"`
 ResultID string `json:"resultId"`
 SessionID string `json:"sessionId"`
 GameID string `json:"gameId"`
 Round int `json:"round"`
 RulesBuild string `json:"rulesBuild"`
 Digest string `json:"digest"`
 Result json.RawMessage `json:"result"`
}
type hockeyResultSeat struct {
 ID string `json:"id"`
 ClassID string `json:"classId"`
 Number int `json:"number"`
 Side int `json:"side"`
 Character string `json:"character"`
 Score int `json:"score"`
 Outcome string `json:"outcome"`
 Smash int `json:"smash"`
 Special int `json:"special"`
}
type hockeyDuelOutcome struct {
 Schema int `json:"schema"`
 GameID string `json:"gameId"`
 Round int `json:"round"`
 Mode string `json:"mode"`
 Reason string `json:"reason"`
 Decision string `json:"decision"`
 Stage string `json:"stage"`
 Profile struct{W,H int} `json:"profile"`
 WinnerID *string `json:"winnerId"`
 DurationTicks int `json:"durationTicks"`
 BestRally int `json:"bestRally"`
 Pauses int `json:"pauses"`
 Rewards struct{HallOfFame,Coins *bool} `json:"rewards"`
 Rows []json.RawMessage `json:"rows"`
}
type hockeyClassProjection struct {
 Matches []hockeyMatchProjection `json:"matches"`
 Pending int `json:"pending"`
}
type hockeyMatchProjection struct {
 Slot int `json:"slot"`
 Decision string `json:"decision"`
 Reason string `json:"reason"`
 Students []hockeyStudentProjection `json:"students"`
}
type hockeyStudentProjection struct {
 Number int `json:"number"`
 Character string `json:"character"`
 Score int `json:"score"`
 Outcome string `json:"outcome"`
}
func hockeyDecode(raw []byte,v any,fields int)bool{
 if len(raw)==0||len(raw)>100000||uniqueControlJSON(raw)!=nil{return false}
 var object map[string]json.RawMessage;if json.Unmarshal(raw,&object)!=nil||len(object)!=fields{return false}
 d:=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields()
 return d.Decode(v)==nil&&d.Decode(new(any))==io.EOF
}
func validHockeyRecord(r hockeyResultRecord,session,rules string)bool{
 if r.Schema!=1||r.GameID!="air-hockey"||r.Round!=1||!hex48(r.SessionID)||r.SessionID!=session||r.ResultID!=session+"-1"||!hex64(r.RulesBuild)||r.RulesBuild!=rules||!hex64(r.Digest){return false}
 b,e:=json.Marshal(r.Result);return e==nil&&controlDigest(b)==r.Digest
}
func parseHockeyDuel(raw json.RawMessage,slot int,numbers ...int)(hockeyDuelOutcome,[]hockeyResultSeat,bool){
 if len(numbers)==0{numbers=[]int{(slot-1)*2+1,(slot-1)*2+2}};if len(numbers)!=2{return hockeyDuelOutcome{},nil,false}
 var v hockeyDuelOutcome
 if !hockeyDecode(raw,&v,14)||v.Schema!=2||v.GameID!="air-hockey"||v.Round!=1||v.Mode!="duel"||v.Stage!="basic"||v.Profile.W!=1440||v.Profile.H!=760||v.DurationTicks<1||v.BestRally<0||v.Pauses<0||len(v.Rows)!=2||v.Rewards.HallOfFame==nil||*v.Rewards.HallOfFame||v.Rewards.Coins==nil||*v.Rewards.Coins{return v,nil,false}
 chars:=map[string]bool{"HOJA":true,"NAHANSANG":true,"SUMAKSAE":true,"CHILJIDO_ELDER":true,"MURYEONG_KING":true,"BANGASAYUSANG":true,"GWANGGAETO_KING":true}
 seats:=make([]hockeyResultSeat,2)
 for i,r:=range v.Rows{p:=&seats[i];if !hockeyDecode(r,p,9)||!hex48(p.ID)||p.ClassID!="A"||p.Number!=numbers[i]||p.Side!=i||!chars[p.Character]||p.Score<0||p.Score>5||p.Smash<0||p.Special<0{return v,nil,false}}
 a,b:=seats[0],seats[1];if a.ID==b.ID{return v,nil,false}
 switch v.Reason{
 case "disconnect-timeout","teacher-stop":
  if v.Decision!="pending"||v.WinnerID!=nil||a.Outcome!="undecided"||b.Outcome!="undecided"{return v,nil,false}
 case "score-5","time","golden-goal":
  if v.Decision!="final"{return v,nil,false}
  if a.Score==b.Score{if v.Reason!="time"||v.WinnerID!=nil||a.Outcome!="draw"||b.Outcome!="draw"{return v,nil,false};return v,seats,true}
  if v.WinnerID==nil||v.Reason=="score-5"&&a.Score!=5&&b.Score!=5{return v,nil,false}
  if a.Score>b.Score{if *v.WinnerID!=a.ID||a.Outcome!="win"||b.Outcome!="loss"{return v,nil,false}}else if *v.WinnerID!=b.ID||a.Outcome!="loss"||b.Outcome!="win"{return v,nil,false}
 default:return v,nil,false
 };return v,seats,true
}
func parseHockeyClassRecord(raw []byte,session string,seats int,numbers ...int)(hockeyClassProjection,bool){
 var out hockeyClassProjection
 if seats<2||seats>22||seats%2!=0||!hex48(session){return out,false}
 if len(numbers)==0{numbers=make([]int,seats);for i:=range numbers{numbers[i]=i+1}};if len(numbers)!=seats{return out,false};last:=0;for _,n:=range numbers{if n<=last||n>150{return out,false};last=n}
 var rec hockeyResultRecord;if !hockeyDecode(raw,&rec,8)||!validHockeyRecord(rec,session,rec.RulesBuild){return out,false}
 var v struct {
 Schema,Round int
 GameID,Mode,Reason string
 Rows []json.RawMessage
 Matches []json.RawMessage
 }
 if !hockeyDecode(rec.Result,&v,7)||v.Schema!=3||v.Round!=1||v.GameID!="air-hockey"||v.Mode!="class-duels"||v.Reason!="class-complete"||len(v.Rows)!=seats||len(v.Matches)!=seats/2{return out,false}
 ids,sessions:=map[string]bool{},map[string]bool{session:true}
 for i,rawMatch:=range v.Matches{
  var m hockeyResultRecord
  if !hockeyDecode(rawMatch,&m,8)||sessions[m.SessionID]||!validHockeyRecord(m,m.SessionID,rec.RulesBuild){return hockeyClassProjection{},false};sessions[m.SessionID]=true
  d,ps,ok:=parseHockeyDuel(m.Result,i+1,numbers[i*2:i*2+2]...);if !ok{return hockeyClassProjection{},false}
  item:=hockeyMatchProjection{Slot:i+1,Decision:d.Decision,Reason:d.Reason,Students:[]hockeyStudentProjection{}}
  for j,p:=range ps{
   if ids[p.ID]{return hockeyClassProjection{},false};ids[p.ID]=true
   a,e:=json.Marshal(d.Rows[j]);if e!=nil{return hockeyClassProjection{},false};b,e:=json.Marshal(v.Rows[i*2+j]);if e!=nil||!bytes.Equal(a,b){return hockeyClassProjection{},false}
   item.Students=append(item.Students,hockeyStudentProjection{p.Number,p.Character,p.Score,p.Outcome})
  }
  if d.Decision=="pending"{out.Pending++};out.Matches=append(out.Matches,item)
 }
 return out,true
}
