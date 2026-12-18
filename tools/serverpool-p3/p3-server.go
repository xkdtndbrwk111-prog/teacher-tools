// Test-only S25 LAN harness: genuine candidate serverpool proof + LIVE round
// adapter, plus an explicitly synthetic counter. No game rules or user data.
package main

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"hoja-relay-lab/legacygame"
	"hoja-relay-lab/live"
	"hoja-relay-lab/serverpool"
)

type config struct{ ID, Secret, Network, Build string }
type request struct {
	Op     string          `json:"op"`
	Room   int             `json:"room"`
	Number int             `json:"number"`
	Token  string          `json:"token"`
	State  *live.PeerState `json:"state"`
	Count  int             `json:"count"`
}
type harness struct {
	mu       sync.RWMutex
	rounds   []*live.Round
	engines  []*legacyRoom
	counters [2][30]int
	active   bool
}
type legacyRoom struct {
	mu      sync.Mutex
	players [legacygame.MaxPlayers]legacygame.Player
	enemies [legacygame.MaxPlayers][18]legacygame.Enemy
	enabled bool
}

func (h *harness) serve(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "method", 405)
		return
	}
	defer r.Body.Close()
	var q request
	d := json.NewDecoder(io.LimitReader(r.Body, 4097))
	d.DisallowUnknownFields()
	if d.Decode(&q) != nil || d.Decode(new(any)) != io.EOF {
		http.Error(w, "bad request", 400)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	respond := func(status int, v any) { w.WriteHeader(status); _ = json.NewEncoder(w).Encode(v) }
	if q.Op == "power" {
		b, err := os.ReadFile("p3-telemetry.jsonl")
		if err != nil || len(b) > 10<<20 {
			respond(503, map[string]string{"error": "telemetry unavailable"})
			return
		}
		var last map[string]any
		for _, line := range strings.Split(string(b), "\n") {
			var row map[string]any
			if json.Unmarshal([]byte(line), &row) == nil {
				last = row
			}
		}
		if last == nil {
			respond(503, map[string]string{"error": "no power sample"})
			return
		}
		out := map[string]any{}
		for _, k := range []string{"epoch_ms", "plugged", "battery_status", "battery_level", "temperature_tenths_c", "interactive", "wake_lock_held"} {
			out[k] = last[k]
		}
		respond(200, out)
		return
	}
	if q.Op == "recover" {
		st, err := live.OpenStore("p3-durable.json", "p3-test")
		if err != nil {
			respond(500, map[string]string{"error": "store"})
			return
		}
		b, err := st.Recover()
		if err != nil || b == nil {
			respond(409, map[string]string{"error": "no recoverable result"})
			return
		}
		respond(200, b)
		return
	}
	if q.Op == "reset" {
		if q.Count < 1 || q.Count > 60 {
			respond(400, map[string]string{"error": "invalid count"})
			return
		}
		rt := live.Runtime{Protocol: live.Protocol, Stages: 5, MaxCartridges: 1, FinalGraceSec: 30, ScoreMin: -100000, ScoreMax: 1000000}
		rounds := make([]*live.Round, 0, 2)
		engines := make([]*legacyRoom, 0, 2)
		for i := 0; i < (q.Count+29)/30; i++ {
			n := q.Count - i*30
			if n > 30 {
				n = 30
			}
			sp := live.OpenSpec{ClassID: "synthetic", RoundID: fmt.Sprintf("p3-%d", i), ContentID: "test", Version: "test", Cartridges: []string{"synthetic"}, QuestionSet: strings.Repeat("0", 64), TimeSec: 3600, Capacity: n, Seed: 12345}
			round, err := live.NewRound(rt, sp, nil)
			if err != nil {
				respond(500, map[string]string{"error": "round creation"})
				return
			}
			rounds = append(rounds, round)
			engine := &legacyRoom{}
			legacygame.ResetEnemies(&engine.enemies)
			engines = append(engines, engine)
		}
		h.mu.Lock()
		h.rounds = rounds
		h.engines = engines
		h.counters = [2][30]int{}
		h.active = true
		h.mu.Unlock()
		respond(200, map[string]any{"rooms": len(rounds), "maxPerRoom": live.MaxSlots})
		return
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	if !h.active || q.Room < 0 || q.Room >= len(h.rounds) {
		respond(404, map[string]string{"error": "room"})
		return
	}
	round := h.rounds[q.Room]
	switch q.Op {
	case "durable":
		st, err := live.OpenStore("p3-durable.json", "p3-test")
		if err != nil {
			respond(500, map[string]string{"error": "store"})
			return
		}
		if err = st.OpenRound(round.Spec()); err != nil {
			respond(409, map[string]string{"error": "store blocked"})
			return
		}
		round.SetHooks(st.AddFinal, st.Seal)
		respond(200, map[string]bool{"ok": true})
	case "join":
		v, s, e := round.Join(q.Number, q.Token)
		if s == 200 && q.Number > 0 {
			g := h.engines[q.Room]
			g.mu.Lock()
			p := &g.players[q.Number-1]
			p.Joined = true
			p.Seen = time.Now()
			legacygame.Spawn(p, q.Number-1, time.Now())
			g.mu.Unlock()
		}
		respond(s, map[string]any{"reply": v, "error": e})
	case "start":
		e := round.Start()
		if e != "" {
			respond(409, map[string]string{"error": e})
		} else {
			respond(200, map[string]string{"ok": "true"})
		}
	case "state":
		v, s, e := round.Update(q.Token, q.State)
		respond(s, map[string]any{"control": v, "error": e})
	case "legacy-start":
		g := h.engines[q.Room]
		g.mu.Lock()
		g.enabled = true
		g.mu.Unlock()
		respond(200, map[string]bool{"ok": true})
	case "legacy-input":
		// LIVE validates the test token; the existing legacy engine owns physics.
		j, s, e := round.Join(0, q.Token)
		if s != 200 || j.Slot != q.Number {
			respond(403, map[string]string{"error": e})
			return
		}
		if q.Number < 1 || q.Number > legacygame.MaxPlayers {
			respond(400, map[string]string{"error": "number"})
			return
		}
		g := h.engines[q.Room]
		g.mu.Lock()
		p := &g.players[q.Number-1]
		p.Seen = time.Now()
		p.InputAt = p.Seen
		p.Offline = false
		p.Move = 1
		x, y, score := p.X, p.Y, p.Score
		g.mu.Unlock()
		respond(200, map[string]any{"x": x, "y": y, "score": score})
	case "counter":
		// Lock counters independently of the round; no production game is represented.
		if q.Number < 1 || q.Number > 30 {
			respond(400, map[string]string{"error": "number"})
			return
		}
		h.mu.RUnlock()
		h.mu.Lock()
		h.counters[q.Room][q.Number-1]++
		n := h.counters[q.Room][q.Number-1]
		h.mu.Unlock()
		h.mu.RLock()
		respond(200, map[string]int{"count": n})
	default:
		respond(400, map[string]string{"error": "operation"})
	}
}
func main() {
	ip := flag.String("ip", "", "private Wi-Fi address")
	path := flag.String("config", "", "private config")
	flag.Parse()
	p := net.ParseIP(*ip)
	if p == nil || p.To4() == nil || !p.IsPrivate() {
		log.Fatal("invalid address")
	}
	b, e := os.ReadFile(*path)
	if e != nil {
		log.Fatal("config unavailable")
	}
	var c config
	if json.Unmarshal(b, &c) != nil {
		log.Fatal("bad config")
	}
	key, e := base64.StdEncoding.DecodeString(c.Secret)
	if e != nil || len(key) != 32 {
		log.Fatal("bad key")
	}
	var boot [12]byte
	if _, e = rand.Read(boot[:]); e != nil {
		log.Fatal("random unavailable")
	}
	identity := serverpool.Identity{ID: c.ID, Boot: hex.EncodeToString(boot[:]), Build: c.Build, Network: c.Network, Endpoint: serverpool.Endpoint{IP: *ip, Port: 28773}}
	adapter, e := serverpool.New(identity, key)
	if e != nil {
		log.Fatal("identity invalid")
	}
	h := &harness{}
	go func() {
		t := time.NewTicker(time.Second / 30)
		defer t.Stop()
		for now := range t.C {
			h.mu.RLock()
			for _, g := range h.engines {
				g.mu.Lock()
				if g.enabled {
					legacygame.Step(&g.players, &g.enemies, now, 1.0/30)
				}
				g.mu.Unlock()
			}
			h.mu.RUnlock()
		}
	}()
	mux := http.NewServeMux()
	mux.HandleFunc("/p3", func(w http.ResponseWriter, r *http.Request) {
		s, e := base64.StdEncoding.DecodeString(r.Header.Get("X-P3-Key"))
		if e != nil || subtle.ConstantTimeCompare(s, key) != 1 {
			http.Error(w, "forbidden", 403)
			return
		}
		h.serve(w, r)
	})
	srv := &http.Server{Addr: net.JoinHostPort(*ip, "28773"), Handler: adapter.Wrap(mux), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second}
	log.Fatal(srv.ListenAndServe())
}
