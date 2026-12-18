package main
import("encoding/json";"fmt";"testing")
func TestHockeyClassProjectionCandidate(t *testing.T){
 id:=func(n int)string{return fmt.Sprintf("%048x",n)};rules:=fmt.Sprintf("%064x",123)
 makeRec:=func(session string,v any)hockeyResultRecord{raw,_:=json.Marshal(v);return hockeyResultRecord{1,session+"-1",session,"air-hockey",1,rules,controlDigest(raw),raw}}
 rows:=[]json.RawMessage{};matches:=[]hockeyResultRecord{}
 for i:=0;i<2;i++{
  participants:=[]json.RawMessage{}
  for j:=0;j<2;j++{outcome:="loss";score:=0;if j==0{outcome="win";score=5};if i==1{outcome="undecided";score=0};p:=hockeyResultSeat{id(10+i*2+j),"A",i*2+j+1,j,"HOJA",score,outcome,0,0};raw,_:=json.Marshal(p);participants=append(participants,raw);rows=append(rows,raw)}
  reason,decision,winner:="score-5","final",any(id(10+i*2));if i==1{reason,decision,winner="disconnect-timeout","pending",nil}
  v:=map[string]any{"schema":2,"gameId":"air-hockey","round":1,"mode":"duel","reason":reason,"decision":decision,"stage":"basic","profile":map[string]int{"w":1440,"h":760},"winnerId":winner,"durationTicks":200,"bestRally":1,"pauses":0,"rewards":map[string]bool{"hallOfFame":false,"coins":false},"rows":participants}
  matches=append(matches,makeRec(id(2+i),v))
 }
 result:=map[string]any{"schema":3,"gameId":"air-hockey","round":1,"mode":"class-duels","reason":"class-complete","rows":rows,"matches":matches}
 raw:=func()[]byte{b,_:=json.Marshal(makeRec(id(1),result));return b}
 // Candidate parser is intentionally not wired into isBoundGame until signed host control.
 if isBoundGame("air-hockey")!=hockeyClassEnabled{t.Fatal("candidate build gate mismatch")}
 out,ok:=parseHockeyClassRecord(raw(),id(1),4);if !ok||len(out.Matches)!=2||out.Pending!=1||out.Matches[0].Students[0].Score!=5||out.Matches[1].Students[0].Outcome!="undecided"{t.Fatal(out,ok)}
 if _,ok=parseHockeyClassRecord(raw(),id(99),4);ok{t.Fatal("wrong class accepted")}
 if _,ok=parseHockeyClassRecord(raw(),id(1),6);ok{t.Fatal("missing duel accepted")}
 old:=rows[0];rows[0]=rows[1];if _,ok=parseHockeyClassRecord(raw(),id(1),4);ok{t.Fatal("flattened row mismatch accepted")};rows[0]=old
 oldMatch:=matches[1];matches[1]=matches[0];if _,ok=parseHockeyClassRecord(raw(),id(1),4);ok{t.Fatal("duplicate session accepted")};matches[1]=oldMatch
 matches[1].Digest=fmt.Sprintf("%064x",1);if _,ok=parseHockeyClassRecord(raw(),id(1),4);ok{t.Fatal("bad nested digest accepted")};matches[1]=oldMatch
 matches[1].RulesBuild=fmt.Sprintf("%064x",2);if _,ok=parseHockeyClassRecord(raw(),id(1),4);ok{t.Fatal("mixed rules build accepted")}
}

func TestHockeyTimeDrawCandidate(t *testing.T){
 rows:=[]hockeyResultSeat{{fmt.Sprintf("%048x",10),"A",1,0,"HOJA",2,"draw",0,0},{fmt.Sprintf("%048x",11),"A",2,1,"SUMAKSAE",2,"draw",0,0}}
 v:=map[string]any{"schema":2,"gameId":"air-hockey","round":1,"mode":"duel","reason":"time","decision":"final","stage":"basic","profile":map[string]int{"w":1440,"h":760},"winnerId":nil,"durationTicks":10800,"bestRally":1,"pauses":0,"rewards":map[string]bool{"hallOfFame":false,"coins":false},"rows":rows}
 raw,_:=json.Marshal(v);if _,_,ok:=parseHockeyDuel(raw,1);!ok{t.Fatal("canonical draw rejected")}
 v["winnerId"]=rows[0].ID;raw,_=json.Marshal(v);if _,_,ok:=parseHockeyDuel(raw,1);ok{t.Fatal("invented winner accepted")}
}
