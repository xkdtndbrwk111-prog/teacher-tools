package nativeboard

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestHockeyCandidateProjection(t *testing.T) {
	id := strings.Repeat("a", 48)
	c := Credential{BoardID: id, ClassID: "c1", ClassLabel: "1반"}
	prefix := `{"roomId":"` + id + `","hostBoardId":"` + id + `","scope":"private","game":"air-hockey","mode":"individual","durationMs":90000,"seats":2,"classes":[{"classId":"c1","boardId":"` + id + `","classLabel":"1반","seats":2,"ready":true}],"available":true,`
	check := func(tail string, ok bool) {
		t.Helper()
		s := State{Current: Current{P5Boot: id, Revision: 1, ControlReady: true, Room: json.RawMessage(prefix + tail + "}")}}
		_, e := safeState(s, c)
		if (e == nil) != ok {
			t.Fatalf("expected %v: %v", ok, e)
		}
	}
	live := `"phase":"playing","joined":2,"connected":2,"remainingMs":50000,"liveStudents":[{"number":1,"status":"playing","score":2,"connected":true},{"number":2,"status":"playing","score":1,"connected":true}],"hockeyMatches":[{"slot":1,"state":"live","remainingMs":50000,"students":[{"number":1,"status":"playing","score":2,"connected":true},{"number":2,"status":"playing","score":1,"connected":true}]}]`
	check(live, true)
	check(strings.Replace(live, `"score":2,`, "", 1), false)
	check(strings.Replace(live, `"score":2,`, "", 2), false)
	final := `"phase":"results","resultId":"r","final":{"reason":"class-complete","winnerNumber":null,"students":[{"number":1,"score":5,"status":"win"},{"number":2,"score":1,"status":"loss"}],"hockey":{"pending":0,"matches":[{"slot":1,"decision":"final","reason":"score-5","students":[{"number":1,"character":"HOJA","score":5,"outcome":"win"},{"number":2,"character":"SUMAKSAE","score":1,"outcome":"loss"}]}]}}`
	check(final, true)
	check(strings.Replace(final, `"outcome":"loss"`, `"outcome":"win"`, 1), false)
	check(strings.Replace(final, `"pending":0`, `"pending":1`, 1), false)
	check(strings.Replace(final, `"score":5,`, "", 1), false)
	for _, n := range []int{2, 4, 20, 22} {
		if !validOpenGame("air-hockey", n, 90000) {
			t.Fatal(n)
		}
	}
	for _, n := range []int{1, 3, 21, 23, 24} {
		if validOpenGame("air-hockey", n, 90000) {
			t.Fatal(n)
		}
	}
	if validOpenGame("air-hockey", 2, 30000) {
		t.Fatal("wrong duration")
	}
}
