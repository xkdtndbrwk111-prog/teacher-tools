package main
import("encoding/json";"testing";"strings")
func TestExtraRosterTrialGate(t *testing.T){
 for _,g:=range []string{stairsGame,fishGame,danceGame}{if rosterGame(g)!=extraRosterTrial{t.Fatal("extra roster gate",g)}}
 if !rosterGame(boundGame)||!rosterGame(hockeyGameID){t.Fatal("existing games changed")}
}
func TestExtraRosterSparseOutcome(t *testing.T){
 nums:=[]int{3,25}
 race:=json.RawMessage(`{"schema":2,"gameId":"infinite-stairs","round":1,"mode":"race","reason":"race-complete","rows":[{"id":"p","classId":"A","number":25,"score":20,"rank":1,"completedAt":null,"outcome":"timeup"},{"id":"q","classId":"A","number":3,"score":20,"rank":1,"completedAt":null,"outcome":"timeup"}]}`)
 if _,ok:=parseStairsOutcome(race,2);ok{t.Fatal("unlinked sparse accepted")}
 if _,ok:=parseStairsOutcome(race,2,nums...);!ok{t.Fatal("linked sparse race rejected")}
 rec,_:=json.Marshal(map[string]any{"result":race});f:=stairsFinal(rec,2,nums...);if f==nil||len(f.Students)!=2||f.Students[0].Number!=3||f.Students[1].Number!=25||*f.Students[1].Rank!=1{t.Fatal("race projection")}
 for _,g:=range []string{fishGame,danceGame}{
  metrics:=`{"earned":500,"served":2,"lost":0,"combo":2}`;if g==danceGame{metrics=`{"score":500,"combo":2,"miss":0}`}
  raw:=json.RawMessage(`{"schema":2,"gameId":"`+g+`","round":1,"mode":"coop","reason":"cooperative-complete","rows":[{"id":"p","classId":"A","number":25},{"id":"q","classId":"A","number":3}],"metrics":`+metrics+`}`)
  if _,ok:=parseCoopOutcome(raw,g,2);ok{t.Fatal("unlinked sparse accepted",g)}
  if _,ok:=parseCoopOutcome(raw,g,2,nums...);!ok{t.Fatal("linked sparse coop rejected",g)}
  rec,_:=json.Marshal(map[string]any{"result":raw});f:=coopFinal(rec,g,2,nums...);if f==nil||len(f.Students)!=2||f.Students[0].Number!=3||f.Students[1].Number!=25||f.Students[0].Score!=nil||f.Students[0].Rank!=nil||f.WinnerNumber!=nil{t.Fatal("coop projection",g)}
  wrong:=json.RawMessage(strings.Replace(string(raw),`"number":25`,`"number":26`,1));if _,ok:=parseCoopOutcome(wrong,g,2,nums...);ok{t.Fatal("foreign seat accepted",g)}
  if _,ok:=parseCoopOutcome(raw,g,2,3,3);ok{t.Fatal("duplicate frozen seat",g)}
 }
 wrong:=json.RawMessage(strings.Replace(string(race),`"number":25`,`"number":26`,1));if _,ok:=parseStairsOutcome(wrong,2,nums...);ok{t.Fatal("foreign race seat")}
}

func TestExtraRosterSparseLiveDisplay(t *testing.T){
 ms:=1000
 for _,g:=range []string{stairsGame,fishGame,danceGame}{
  r:=Room{Game:g,Seats:2,ID:strings.Repeat("a",48),ServerBoot:strings.Repeat("b",48),Binding:&GameBinding{GameSessionID:strings.Repeat("c",48)},BoardRoom:&BoardRoom{Roster:&boardRosterSnapshot{"class-a",[]boardRosterSeat{{3,"가상"},{25,"가상"}}}}}
  state:="racing";score:=5;var metrics map[string]*int
  if isCoopGame(g){state="cooperating";score=0;metrics=map[string]*int{};for _,k:=range coopMetricKeys(g){v:=2;metrics[k]=&v}}
  d:=gameDisplay{Schema:2,GameID:g,ReservationID:r.ID,SessionID:r.Binding.GameSessionID,HostBoot:r.ServerBoot,Phase:"playing",Round:1,RemainingMS:&ms,Metrics:metrics,Classes:[]displayClass{{Slot:1,Capacity:2,Joined:2,Connected:1,Score:2*score,Students:[]displayStudent{{Number:3,Status:state,Score:score,Connected:true},{Number:25,Status:state,Score:score}}}}}
  if !validGameDisplay(d,r){t.Fatal("linked sparse display",g)}
  d.Classes[0].Students[1].Number=26;if validGameDisplay(d,r){t.Fatal("foreign live seat",g)}
  d.Classes[0].Students[1].Number=25;r.BoardRoom=nil;if validGameDisplay(d,r){t.Fatal("unlinked sparse live seat",g)}
 }
}
