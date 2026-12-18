package main
import("encoding/json";"strings";"testing")
func TestStairsOutcomeAndDisplayAreNotSurvival(t *testing.T){
 raw:=json.RawMessage(`{"schema":2,"gameId":"infinite-stairs","round":1,"mode":"race","reason":"race-complete","rows":[{"id":"p1","classId":"A","number":2,"score":8,"rank":1,"completedAt":null,"outcome":"timeup"},{"id":"p2","classId":"A","number":1,"score":8,"rank":1,"completedAt":null,"outcome":"timeup"},{"id":"p3","classId":"A","number":3,"score":5,"rank":3,"completedAt":null,"outcome":"timeup"}]}`)
 if _,ok:=parseStairsOutcome(raw,3);!ok{t.Fatal("valid tied race rejected")}
 for _,bad:=range []string{strings.Replace(string(raw),`"rank":3`,`"rank":2`,1),strings.Replace(string(raw),`"number":3`,`"number":1`,1),strings.Replace(string(raw),`"gameId":"infinite-stairs"`,`"gameId":"puzzle-bubble"`,1)}{if _,ok:=parseStairsOutcome(json.RawMessage(bad),3);ok{t.Fatal("invalid race accepted")}}
 rec,_:=json.Marshal(map[string]any{"result":raw});f:=stairsFinal(rec,3);if f==nil||f.Reason!="race-complete"||f.WinnerNumber!=nil||*f.Students[0].Rank!=1||*f.Students[2].Rank!=3{t.Fatal("wrong final")}
 ms:=20000;r:=Room{Game:stairsGame,Seats:3,ID:strings.Repeat("a",48),ServerBoot:strings.Repeat("b",48),Binding:&GameBinding{GameSessionID:strings.Repeat("c",48)}}
 g:=gameDisplay{Schema:2,GameID:stairsGame,ReservationID:r.ID,SessionID:r.Binding.GameSessionID,HostBoot:r.ServerBoot,Phase:"playing",Round:1,RemainingMS:&ms,Classes:[]displayClass{{Slot:1,Capacity:3,Joined:2,Connected:2,Score:4,Students:[]displayStudent{{Number:1,Status:"racing",Score:3,Connected:true},{Number:2,Status:"racing",Score:1,Connected:true}}}}}
 if !validGameDisplay(g,r){t.Fatal("valid race projection rejected")};g.Classes[0].Students[0].Status="alive";if validGameDisplay(g,r){t.Fatal("survival row accepted for race")}
}
