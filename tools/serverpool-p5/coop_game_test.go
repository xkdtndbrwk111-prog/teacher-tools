package main
import("encoding/json";"strings";"testing")
func TestCoopResultContract(t *testing.T){
 fish:=`{"schema":2,"gameId":"fish-bread","round":1,"mode":"coop","reason":"cooperative-complete","rows":[{"id":"p2","classId":"A","number":2},{"id":"p1","classId":"A","number":1}],"metrics":{"earned":12000,"served":5,"lost":2,"combo":3}}`
 dance:=`{"schema":2,"gameId":"dance","round":1,"mode":"coop","reason":"cooperative-complete","rows":[{"id":"p1","classId":"A","number":1},{"id":"p2","classId":"A","number":2}],"metrics":{"score":10,"combo":4,"miss":2}}`
 for _,q:=range []struct{raw,game string;seats int}{{fish,fishGame,2},{dance,danceGame,2},{strings.Replace(fish,`{"id":"p1","classId":"A","number":1}`,`{"id":"p1","classId":"A","number":1},{"id":"p3","classId":"A","number":3},{"id":"p4","classId":"A","number":4}`,1),fishGame,4}}{
  v,ok:=parseCoopOutcome(json.RawMessage(q.raw),q.game,q.seats);if !ok||v.Rows[0].Number!=1||len(v.Rows)!=q.seats{t.Fatal(q)}
 }
 for _,bad:=range []string{
  strings.Replace(fish,`"number":2`,`"number":2,"score":12000`,1),
  strings.Replace(fish,`"number":2`,`"number":2,"rank":null`,1),
  strings.Replace(fish,`"number":2`,`"number":1`,1),
  strings.Replace(fish,`"id":"p2"`,`"id":"p1"`,1),
  strings.Replace(fish,`"classId":"A"`,`"classId":"B"`,1),
  strings.Replace(fish,`"earned":12000`,`"earned":null`,1),
  strings.Replace(fish,`"earned":12000`,`"earned":-1`,1),
  strings.Replace(fish,`"earned":12000`,`"earned":1.5`,1),
  strings.Replace(fish,`"earned":12000`,`"score":12000`,1),
  strings.Replace(fish,`"mode":"coop"`,`"mode":"individual"`,1),
 }{if _,ok:=parseCoopOutcome(json.RawMessage(bad),fishGame,2);ok{t.Fatal("invalid outcome accepted",bad)}}
 if _,ok:=parseCoopOutcome(json.RawMessage(fish),fishGame,4);ok{t.Fatal("partial roster accepted")}
 if _,ok:=parseCoopOutcome(json.RawMessage(dance),danceGame,4);ok{t.Fatal("unsupported dance size accepted")}
 if !isBoundGame(fishGame)||!isBoundGame(danceGame){t.Fatal("signed candidate games missing")}
}

func TestCoopSignedDisplayAndReadiness(t *testing.T){
 r:=Room{Game:fishGame,Seats:4,ID:strings.Repeat("a",48),ServerBoot:strings.Repeat("b",48),Binding:&GameBinding{GameSessionID:strings.Repeat("c",48)}}
 if requiredStudents(r,3,3)||requiredStudents(r,4,3)||!requiredStudents(r,4,4){t.Fatal("partial cooperative start")}
 if !validPrivateGameConfig(fishGame,"individual",4,120000)||validPrivateGameConfig(fishGame,"individual",3,120000)||validPrivateGameConfig(danceGame,"individual",4,63000){t.Fatal("configuration")}
 var g gameDisplay
 raw:=`{"schema":2,"gameId":"fish-bread","reservationId":"`+r.ID+`","sessionId":"`+r.Binding.GameSessionID+`","hostBoot":"`+r.ServerBoot+`","phase":"playing","round":1,"remainingMs":1000,"metrics":{"earned":5,"served":1,"lost":0,"combo":1},"classes":[{"slot":1,"capacity":4,"joined":4,"connected":3,"score":0,"students":[{"number":1,"status":"cooperating","score":0,"connected":true},{"number":2,"status":"cooperating","score":0,"connected":true},{"number":3,"status":"cooperating","score":0,"connected":true},{"number":4,"status":"cooperating","score":0,"connected":false}]}]}`
 if json.Unmarshal([]byte(raw),&g)!=nil||!validGameDisplay(g,r){t.Fatal("valid cooperative display rejected")}
 g.Classes[0].Students[0].Score=5;if validGameDisplay(g,r){t.Fatal("duplicated individual score")}
}
