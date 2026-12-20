package main

import (
 "encoding/json"
 "fmt"
 "strings"
 "testing"
)

// Test-only projection for the isolated game host's g5-probe-v1. Not a signed
// durable result schema and never registered in P5 settlement or teacher APIs.
func parseG5ProbeMixed(raw []byte, number int)(hockeyStudentProjection,bool){
 var v struct{
  Schema,GameID,Decision,Reason string
  WinnerID *string
  Rows []json.RawMessage
  Bot json.RawMessage
  Rewards json.RawMessage
  EligibleForHumanRank *bool
 }
 var out hockeyStudentProjection
 if !hockeyDecode(raw,&v,9)||v.Schema!="g5-probe-v1"||v.GameID!="air-hockey"||len(v.Rows)!=1||v.EligibleForHumanRank==nil||*v.EligibleForHumanRank{return out,false}
 var reward struct{HallOfFame,Coins *bool}
 if !hockeyDecode(v.Rewards,&reward,2)||reward.HallOfFame==nil||*reward.HallOfFame||reward.Coins==nil||*reward.Coins{return out,false}
 var h struct{Kind string;hockeyResultSeat}
 if !hockeyDecode(v.Rows[0],&h,10)||h.Kind!="human"||!hex48(h.ID)||h.ClassID!="A"||h.Number!=number||number<1||number>150||h.Side!=0||h.Smash<0||h.Special<0{return out,false}
 var b struct{Kind,ID,Outcome,Character string;Side,Score int}
 if !hockeyDecode(v.Bot,&b,6)||b.Kind!="bot"||!strings.HasPrefix(b.ID,"bot:")||!hex48(strings.TrimPrefix(b.ID,"bot:"))||b.Side!=1{return out,false}
 chars:=map[string]bool{"HOJA":true,"NAHANSANG":true,"SUMAKSAE":true,"CHILJIDO_ELDER":true,"MURYEONG_KING":true,"BANGASAYUSANG":true,"GWANGGAETO_KING":true}
 if !chars[h.Character]||!chars[b.Character]||h.Score<0||h.Score>5||b.Score<0||b.Score>5{return out,false}
 switch v.Reason{
 case "disconnect-timeout","teacher-stop":
  if v.Decision!="pending"||v.WinnerID!=nil||h.Outcome!="undecided"||b.Outcome!="undecided"{return out,false}
 case "time","score-5","golden-goal":
  if v.Decision!="final"{return out,false}
  if h.Score==b.Score{if v.WinnerID!=nil||v.Reason!="time"||h.Outcome!="draw"||b.Outcome!="draw"{return out,false}
  }else{
   if v.WinnerID==nil||v.Reason=="score-5"&&h.Score!=5&&b.Score!=5{return out,false}
   if h.Score>b.Score{if *v.WinnerID!=h.ID||h.Outcome!="win"||b.Outcome!="loss"{return out,false}
   }else if *v.WinnerID!=b.ID||h.Outcome!="loss"||b.Outcome!="win"{return out,false}
  }
 default:return out,false
 }
 return hockeyStudentProjection{h.Number,h.Character,h.Score,h.Outcome},true
}

func TestG5P5MixedProjectionBoundary(t *testing.T){
 id:=func(n int)string{return fmt.Sprintf("%048x",n)}
 human:=map[string]any{"kind":"human","id":id(21),"classId":"A","number":41,"side":0,"character":"HOJA","score":0,"outcome":"loss","smash":0,"special":0}
 bot:=map[string]any{"kind":"bot","id":"bot:"+id(99),"side":1,"character":"SUMAKSAE","score":5,"outcome":"win"}
 reward:=map[string]any{"hallOfFame":false,"coins":false}
 mixed:=map[string]any{"schema":"g5-probe-v1","gameId":"air-hockey","decision":"final","reason":"score-5","winnerId":bot["id"],"rows":[]any{human},"bot":bot,"rewards":reward,"eligibleForHumanRank":false}
 raw:=func()[]byte{b,_:=json.Marshal(mixed);return b}
 out,ok:=parseG5ProbeMixed(raw(),41);if !ok||out.Number!=41||out.Outcome!="loss"{t.Fatal("missing human-only projection",out,ok)}
 if _,_,ok:=parseHockeyDuel(raw(),11,41,43);ok{t.Fatal("current production candidate unexpectedly accepts unsupported mixed schema")}
 reject:=func(){if _,ok:=parseG5ProbeMixed(raw(),41);ok{t.Fatal("invalid mixed result accepted",string(raw()))}}
 bot["number"]=43;reject();delete(bot,"number")
 bot["classId"]="A";reject();delete(bot,"classId")
 bot["playerToken"]=id(100);reject();delete(bot,"playerToken")
 old:=bot["id"];bot["id"]=id(99);reject();bot["id"]=old
 reward["coins"]=true;reject();reward["coins"]=false
 reward["hallOfFame"]=true;reject();reward["hallOfFame"]=false
 mixed["eligibleForHumanRank"]=true;reject();mixed["eligibleForHumanRank"]=false
 mixed["winnerId"]=human["id"];reject();mixed["winnerId"]=bot["id"]
 human["number"]=43;reject();human["number"]=41
 mixed["rows"]=[]any{human,human};reject();mixed["rows"]=[]any{human}
 mixed["decision"]="pending";mixed["reason"]="teacher-stop";mixed["winnerId"]=nil;human["outcome"]="undecided";bot["outcome"]="undecided"
 if out,ok:=parseG5ProbeMixed(raw(),41);!ok||out.Outcome!="undecided"{t.Fatal("pending result rejected")}
 mixed["winnerId"]=bot["id"];reject()
}

func TestG5P5CurrentAggregateHumanBoundary(t *testing.T){
 id:=func(n int)string{return fmt.Sprintf("%048x",n)}
 rules:=fmt.Sprintf("%064x",123)
 rec:=func(s string,v any)hockeyResultRecord{b,_:=json.Marshal(v);return hockeyResultRecord{1,s+"-1",s,"air-hockey",1,rules,controlDigest(b),b}}
 nums:=[]int{}
 rows:=[]json.RawMessage{}
 matches:=[]hockeyResultRecord{}
 for i:=0;i<11;i++{
  pair:=[]json.RawMessage{}
  for j:=0;j<2;j++{n:=4*i+2*j+1;nums=append(nums,n);p:=hockeyResultSeat{id(100+2*i+j),"A",n,j,"HOJA",2,"draw",0,0};b,_:=json.Marshal(p);pair=append(pair,b);rows=append(rows,b)}
  v:=map[string]any{"schema":2,"gameId":"air-hockey","round":1,"mode":"duel","reason":"time","decision":"final","stage":"basic","profile":map[string]int{"w":1440,"h":760},"winnerId":nil,"durationTicks":10800,"bestRally":1,"pauses":0,"rewards":map[string]bool{"hallOfFame":false,"coins":false},"rows":pair}
  matches=append(matches,rec(id(10+i),v))
 }
 aggregate:=map[string]any{"schema":3,"gameId":"air-hockey","round":1,"mode":"class-duels","reason":"class-complete","rows":rows,"matches":matches}
 raw:=func()[]byte{b,_:=json.Marshal(rec(id(1),aggregate));return b}
 if p,ok:=parseHockeyClassRecord(raw(),id(1),22,nums...);!ok||len(p.Matches)!=11{t.Fatal("existing 22 humans rejected")}
 aggregate["rows"]=rows[:21]
 if _,ok:=parseHockeyClassRecord(raw(),id(1),21,nums[:21]...);ok{t.Fatal("old parser silently accepts odd count")}
 if _,ok:=parseHockeyClassRecord(raw(),id(1),22,nums...);ok{t.Fatal("old parser silently pads missing human")}
 aggregate["rows"]=rows
 // Even with recomputed digests, explicit bot marker in human row must fail.
 var duel map[string]any;if err:=json.Unmarshal(matches[10].Result,&duel);err!=nil{t.Fatal(err)}
 pair:=duel["rows"].([]any);botFake:=pair[1].(map[string]any);botFake["kind"]="bot"
 b,_:=json.Marshal(botFake);rows[21]=b
 matches[10]=rec(id(20),duel)
 if _,ok:=parseHockeyClassRecord(raw(),id(1),22,nums...);ok{t.Fatal("old parser accepts fake student bot")}
 t.Log("G5_P5_BOUNDARY_PASS 22 human result accepted; odd/short/fake bot result rejected")
}
