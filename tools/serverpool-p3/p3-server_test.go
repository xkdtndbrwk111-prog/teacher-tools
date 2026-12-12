package main

import (
	"bytes"
	"encoding/json"
	"hoja-relay-lab/legacygame"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func TestRoundCapacityAndRoomTokenIsolation(t *testing.T) {
	h := &harness{}
	post := func(v any) (int, map[string]json.RawMessage) {
		b, _ := json.Marshal(v)
		r := httptest.NewRequest("POST", "/p3", bytes.NewReader(b))
		w := httptest.NewRecorder()
		h.serve(w, r)
		m := map[string]json.RawMessage{}
		_ = json.Unmarshal(w.Body.Bytes(), &m)
		return w.Code, m
	}
	if s, _ := post(request{Op: "reset", Count: 40}); s != 200 {
		t.Fatal(s)
	}
	s, a := post(request{Op: "join", Room: 0, Number: 1})
	if s != 200 {
		t.Fatal(s)
	}
	var j struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(a["reply"], &j)
	if j.Token == "" {
		t.Fatal("missing token")
	}
	if s, _ = post(request{Op: "join", Room: 0, Number: 31}); s != 400 {
		t.Fatalf("overflow accepted: %d", s)
	}
	if s, _ = post(request{Op: "join", Room: 1, Number: 11}); s != 400 {
		t.Fatalf("room capacity ignored: %d", s)
	}
	if s, _ = post(request{Op: "start", Room: 0}); s != 200 {
		t.Fatal(s)
	}
	if s, _ = post(request{Op: "legacy-input", Room: 1, Number: 1, Token: j.Token}); s != 403 {
		t.Fatalf("cross-room token accepted: %d", s)
	}
	if s, _ = post(request{Op: "legacy-input", Room: 0, Number: 2, Token: j.Token}); s != 403 {
		t.Fatalf("wrong slot accepted: %d", s)
	}
	if s, _ = post(request{Op: "legacy-input", Room: 0, Number: 1, Token: j.Token}); s != 200 {
		t.Fatalf("valid token refused: %d", s)
	}
	g := h.engines[0]
	before := g.players[0].X
	legacygame.Step(&g.players, &g.enemies, time.Now(), .1)
	if g.players[0].X <= before {
		t.Fatal("legacy physics did not advance")
	}
}

func TestDurableFinalRecoveryAfterProcessLoss(t *testing.T) {
	old, e := os.Getwd()
	if e != nil {
		t.Fatal(e)
	}
	if e = os.Chdir(t.TempDir()); e != nil {
		t.Fatal(e)
	}
	defer os.Chdir(old)
	h := &harness{}
	post := func(v any) (int, map[string]json.RawMessage) {
		b, _ := json.Marshal(v)
		w := httptest.NewRecorder()
		h.serve(w, httptest.NewRequest("POST", "/p3", bytes.NewReader(b)))
		m := map[string]json.RawMessage{}
		_ = json.Unmarshal(w.Body.Bytes(), &m)
		return w.Code, m
	}
	if s, _ := post(request{Op: "reset", Count: 2}); s != 200 {
		t.Fatal(s)
	}
	s, a := post(request{Op: "join", Room: 0, Number: 1})
	if s != 200 {
		t.Fatal(s)
	}
	var j struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(a["reply"], &j)
	if s, _ = post(request{Op: "join", Room: 0, Number: 2}); s != 200 {
		t.Fatal(s)
	}
	if s, _ = post(request{Op: "durable", Room: 0}); s != 200 {
		t.Fatal(s)
	}
	if s, _ = post(request{Op: "start", Room: 0}); s != 200 {
		t.Fatal(s)
	}
	if s, _ = post(map[string]any{"op": "state", "room": 0, "token": j.Token, "state": map[string]any{"seed": 12345, "stage": 1, "progress": 0.5, "score": 123, "correct": 1, "answered": 1, "done": true}}); s != 200 {
		t.Fatal(s)
	}
	// A new harness has no in-memory rounds; only the already fsynced final survives.
	h = &harness{}
	s, recovered := post(request{Op: "recover"})
	if s != 200 {
		t.Fatal(s)
	}
	var interrupted bool
	var results []struct {
		Score int `json:"score"`
	}
	_ = json.Unmarshal(recovered["interrupted"], &interrupted)
	_ = json.Unmarshal(recovered["results"], &results)
	if !interrupted || len(results) != 1 || results[0].Score != 123 {
		t.Fatalf("unexpected recovered result: %+v", results)
	}
}

func TestPowerResponseFiltersResourceInternals(t *testing.T) {
	old, e := os.Getwd()
	if e != nil {
		t.Fatal(e)
	}
	if e = os.Chdir(t.TempDir()); e != nil {
		t.Fatal(e)
	}
	defer os.Chdir(old)
	if e = os.WriteFile("p3-telemetry.jsonl", []byte("{\"epoch_ms\":123,\"plugged\":0,\"battery_status\":3,\"interactive\":false,\"wake_lock_held\":true,\"app_stat\":\"private\"}\n{partial"), 0600); e != nil {
		t.Fatal(e)
	}
	b, _ := json.Marshal(request{Op: "power"})
	w := httptest.NewRecorder()
	(&harness{}).serve(w, httptest.NewRequest("POST", "/p3", bytes.NewReader(b)))
	var v map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &v)
	if w.Code != 200 || v["plugged"] != float64(0) || v["app_stat"] != nil {
		t.Fatal("invalid filtered power response")
	}
}
