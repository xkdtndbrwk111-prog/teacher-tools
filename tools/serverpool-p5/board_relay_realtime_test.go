package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// fakeRT is a scripted Realtime server socket.
type fakeRT struct {
	mu      sync.Mutex
	pushes  []map[string]any
	in      chan []byte
	closed  chan struct{}
	once    sync.Once
	joinMsg string // phx_reply status for the join
}

func newFakeRT(status string) *fakeRT {
	return &fakeRT{in: make(chan []byte, 32), closed: make(chan struct{}), joinMsg: status}
}
func (f *fakeRT) Push(v any) error {
	b, _ := json.Marshal(v)
	var m map[string]any
	_ = json.Unmarshal(b, &m)
	f.mu.Lock()
	f.pushes = append(f.pushes, m)
	f.mu.Unlock()
	if m["event"] == "phx_join" {
		f.send(m["topic"].(string), "phx_reply", "1", map[string]any{"status": f.joinMsg, "response": map[string]any{}})
	}
	return nil
}
func (f *fakeRT) send(topic, event, ref string, payload any) {
	b, _ := json.Marshal(map[string]any{"topic": topic, "event": event, "ref": ref, "payload": payload})
	f.in <- b
}
func (f *fakeRT) Read() ([]byte, error) {
	select {
	case b := <-f.in:
		return b, nil
	case <-f.closed:
		return nil, errors.New("closed")
	}
}
func (f *fakeRT) Close() error { f.once.Do(func() { close(f.closed) }); return nil }
func (f *fakeRT) replies() []map[string]any {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []map[string]any
	for _, p := range f.pushes {
		if p["event"] == "broadcast" {
			out = append(out, p)
		}
	}
	return out
}

func fakeJWT(exp time.Time) string {
	b, _ := json.Marshal(map[string]any{"role": "authenticated", "sub": "synthetic-p5", "exp": exp.Unix()})
	return "e30." + base64.RawURLEncoding.EncodeToString(b) + ".synthetic"
}

func realtimeFixture(t *testing.T) (*Main, *realtimeReceiver, *sealedBoardRelay, string) {
	t.Helper()
	m, id, token := transportFixture(t)
	if _, e := m.activateBoardTransport(id, token, m.boardBoot, "usb", strings.Repeat("1", 48), 0); e != nil {
		t.Fatal(e)
	}
	key := []byte(strings.Repeat("k", 32))
	session := strings.Repeat("5", 48)
	s := realtimeSession{Endpoint: "https://abcdefghijklmnopqrst.supabase.co", Publishable: "sb_publishable_synthetic", JWT: fakeJWT(time.Now().Add(time.Hour)), Session: session, BoardID: id, BoardToken: token, Key: base64.StdEncoding.EncodeToString(key)}
	raw, _ := json.Marshal(s)
	path := filepath.Join(t.TempDir(), "relay-session.json")
	if e := os.WriteFile(path, raw, 0600); e != nil {
		t.Fatal(e)
	}
	r, e := newRealtimeReceiver(m, relayStandbyConfig{Mode: "private-realtime", SessionFile: path})
	if e != nil {
		t.Fatal(e)
	}
	board, e := newSealedBoardRelay(m, id, token, m.boardBoot, session, key)
	if e != nil {
		t.Fatal(e)
	}
	return m, r.(*realtimeReceiver), board, "realtime:hoja-p5-v2-" + session
}

func boardRequest(t *testing.T, board *sealedBoardRelay, kind, id string, epoch uint64) string {
	raw, _ := json.Marshal(sealedRelayRequest{Kind: kind, ID: id, Epoch: &epoch})
	wire, e := sealRelay(board.inbound, board.aad(), raw)
	if e != nil {
		t.Fatal(e)
	}
	return base64.StdEncoding.EncodeToString(wire)
}

func waitReplies(t *testing.T, f *fakeRT, n int) []map[string]any {
	t.Helper()
	for end := time.Now().Add(3 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		if r := f.replies(); len(r) >= n {
			return r
		}
	}
	t.Fatalf("want %d replies, have %d", n, len(f.replies()))
	return nil
}

func TestRealtimeReceiverWireAndActivation(t *testing.T) {
	m, r, board, topic := realtimeFixture(t)
	f := newFakeRT("ok")
	r.dial = func(context.Context, realtimeSession) (rtSocket, error) { return f, nil }
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- r.Run(ctx) }()
	waitJoined(t, f)
	ex := strings.Repeat("e", 48)
	req := map[string]any{"type": "broadcast", "event": rtRequestEvent, "payload": rtEnvelope{ex, boardRequest(t, board, "activate", strings.Repeat("2", 48), 1)}}
	// Ignored: other topic, replayed, extra envelope field, other event.
	f.send("realtime:other", "broadcast", "", req)
	f.send(topic, "broadcast", "", map[string]any{"type": "broadcast", "event": rtRequestEvent, "payload": req["payload"], "meta": map[string]any{"replayed": true}})
	f.send(topic, "broadcast", "", map[string]any{"type": "broadcast", "event": rtRequestEvent, "payload": map[string]any{"exchangeId": ex, "packet": "AA==", "roster": []any{}}})
	f.send(topic, "broadcast", "", map[string]any{"type": "broadcast", "event": rtReplyEvent, "payload": req["payload"]})
	f.send(topic, "broadcast", "", req)
	got := waitReplies(t, f, 1)
	f.send(topic, "broadcast", "", req) // duplicate delivery: same reply, no re-execution
	got = waitReplies(t, f, 2)
	cancel()
	if e := <-done; e != nil {
		t.Fatal(e)
	}
	if len(got) != 2 {
		t.Fatal("ignored messages produced replies", len(got))
	}
	join := f.pushes[0]
	cfg := join["payload"].(map[string]any)["config"].(map[string]any)
	if join["topic"] != topic || cfg["private"] != true || cfg["presence"].(map[string]any)["enabled"] != false || len(cfg["postgres_changes"].([]any)) != 0 || cfg["broadcast"].(map[string]any)["self"] != false || cfg["broadcast"].(map[string]any)["ack"] != true {
		t.Fatal("join differs from proposed wire", join)
	}
	p := got[0]["payload"].(map[string]any)
	env := p["payload"].(map[string]any)
	if got[0]["topic"] != topic || p["type"] != "broadcast" || p["event"] != rtReplyEvent || env["exchangeId"] != ex || len(env) != 2 {
		t.Fatal("reply envelope", got[0])
	}
	if got[1]["payload"].(map[string]any)["payload"].(map[string]any)["packet"] != env["packet"] {
		t.Fatal("duplicate re-executed instead of cached")
	}
	wire, _ := base64.StdEncoding.DecodeString(env["packet"].(string))
	plain, e := openRelay(board.outbound, board.aad(), wire)
	if e != nil {
		t.Fatal(e)
	}
	var reply sealedRelayReply
	if json.Unmarshal(plain, &reply) != nil || reply.Status != "ok" || reply.Fence == nil || reply.Fence.Path != "supabase" || reply.Fence.Epoch != 2 {
		t.Fatal("activation through relay", reply)
	}
	if !f.isClosed() {
		t.Fatal("socket left open")
	}
	_ = m
}

// waitJoined returns once the receiver pushed its join and had time to read the reply.
func waitJoined(t *testing.T, f *fakeRT) {
	t.Helper()
	for end := time.Now().Add(3 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		f.mu.Lock()
		n := len(f.pushes)
		f.mu.Unlock()
		if n > 0 && len(f.in) == 0 {
			time.Sleep(30 * time.Millisecond)
			return
		}
	}
	t.Fatal("no join")
}

func (f *fakeRT) isClosed() bool {
	select {
	case <-f.closed:
		return true
	default:
		return false
	}
}

func TestRealtimeReceiverFailsClosed(t *testing.T) {
	_, r, board, topic := realtimeFixture(t)
	for name, script := range map[string]func(f *fakeRT){
		"join denied": func(f *fakeRT) {},
		"channel error": func(f *fakeRT) {
			f.send(topic, "phx_error", "", map[string]any{})
		},
		"system error": func(f *fakeRT) { f.send(topic, "system", "", map[string]any{"status": "error"}) },
	} {
		status := "ok"
		if name == "join denied" {
			status = "error"
		}
		f := newFakeRT(status)
		r.dial = func(context.Context, realtimeSession) (rtSocket, error) { return f, nil }
		done := make(chan error, 1)
		go func() { done <- r.Run(context.Background()) }()
		script(f)
		select {
		case e := <-done:
			if e == nil {
				t.Fatal(name, "accepted")
			}
		case <-time.After(3 * time.Second):
			t.Fatal(name, "hung")
		}
		if len(f.replies()) != 0 || !f.isClosed() {
			t.Fatal(name, "replied or left open")
		}
	}
	// Request before join confirmation is ignored.
	f := newFakeRT("ok")
	f.joinMsg = "pending"
	f.in = make(chan []byte, 32)
	r.dial = func(context.Context, realtimeSession) (rtSocket, error) { return f, nil }
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- r.Run(ctx) }()
	_ = board
	time.Sleep(50 * time.Millisecond)
	cancel()
	<-done
}

func TestRealtimeSessionValidation(t *testing.T) {
	m, _, _, _ := realtimeFixture(t)
	good := realtimeSession{Endpoint: "https://abcdefghijklmnopqrst.supabase.co", Publishable: "sb_publishable_x", JWT: fakeJWT(time.Now().Add(time.Hour)), Session: strings.Repeat("5", 48)}
	if _, ok := good.jwtExpiry(time.Now()); !ok {
		t.Fatal("good session rejected")
	}
	for _, mut := range []func(*realtimeSession){
		func(s *realtimeSession) { s.Endpoint = "http://abcdefghijklmnopqrst.supabase.co" },
		func(s *realtimeSession) { s.Endpoint = "https://abcdefghijklmnopqrst.example.com" },
		func(s *realtimeSession) { s.Publishable = "sb_secret_x" },
		func(s *realtimeSession) { s.JWT = fakeJWT(time.Now().Add(30 * time.Second)) },
		func(s *realtimeSession) { s.Session = "short" },
	} {
		c := good
		mut(&c)
		if _, ok := c.jwtExpiry(time.Now()); ok {
			t.Fatal("accepted", c)
		}
	}
	dir := t.TempDir()
	loose := filepath.Join(dir, "s.json")
	raw, _ := json.Marshal(good)
	_ = os.WriteFile(loose, raw, 0644)
	if _, e := newRealtimeReceiver(m, relayStandbyConfig{Mode: "private-realtime", SessionFile: loose}); e == nil {
		t.Fatal("world-readable session file accepted")
	}
	if _, e := newRealtimeReceiver(m, relayStandbyConfig{Mode: "private-realtime", SessionFile: "relative.json"}); e == nil {
		t.Fatal("relative session path accepted")
	}
	if _, e := newRelayStandby(m, true, &relayStandbyConfig{Mode: "private-realtime"}); e == nil {
		t.Fatal("private-realtime without session file")
	}
	if _, e := newRelayStandby(m, true, &relayStandbyConfig{Mode: "probe", SessionFile: loose}); e == nil {
		t.Fatal("probe with session file")
	}
}

func TestRealtimeReceiverJWTExpiryRestarts(t *testing.T) {
	_, r, _, _ := realtimeFixture(t)
	r.expiry = time.Now().Add(61 * time.Second)
	f := newFakeRT("ok")
	r.dial = func(context.Context, realtimeSession) (rtSocket, error) { return f, nil }
	done := make(chan error, 1)
	go func() { done <- r.Run(context.Background()) }()
	select {
	case e := <-done:
		if e == nil {
			t.Fatal("expiring JWT kept the join")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("hung on expiry")
	}
	r.expiry = time.Now().Add(30 * time.Second)
	if r.Run(context.Background()) == nil {
		t.Fatal("expired JWT dialed")
	}
}

func TestRealtimeReceiverHeartbeat(t *testing.T) {
	_, r, _, _ := realtimeFixture(t)
	r.beat = 20 * time.Millisecond
	f := newFakeRT("ok")
	r.dial = func(context.Context, realtimeSession) (rtSocket, error) { return f, nil }
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- r.Run(ctx) }()
	time.Sleep(90 * time.Millisecond)
	cancel()
	<-done
	f.mu.Lock()
	defer f.mu.Unlock()
	beats := 0
	for _, p := range f.pushes {
		if p["topic"] == "phoenix" && p["event"] == "heartbeat" {
			beats++
		}
	}
	if beats < 2 || beats > 6 {
		t.Fatal("heartbeat count", beats)
	}
}

func TestStandbyUSBSilenceWhileCableAttached(t *testing.T) {
	m, id, token := transportFixture(t)
	opened, closed := new(atomic.Int64), new(atomic.Int64)
	s, e := newRelayStandby(m, true, &relayStandbyConfig{Mode: "probe", USBSilenceMs: 3000})
	if e != nil {
		t.Fatal(e)
	}
	s.factory = func(*Main, relayStandbyConfig) (relayReceiver, error) {
		return countingReceiver{opened, closed, false}, nil
	}
	s.silence = 100 * time.Millisecond // before start: the loop reads it
	m.usbStandby = s
	s.start()
	t.Cleanup(s.close)
	if _, e := m.activateBoardTransport(id, token, m.boardBoot, "usb", strings.Repeat("1", 48), 0); e != nil {
		t.Fatal(e)
	}
	_ = s.report(usbLinkPresent, 1)
	// No USB board contact seen yet: never infer silence (no relay).
	time.Sleep(250 * time.Millisecond)
	s.poke()
	steady(t, "silence before any USB contact", func() bool { return opened.Load() == 0 })
	s.touchUSB()
	time.Sleep(150 * time.Millisecond)
	s.poke()
	eventually(t, "receiver on USB silence", func() bool { return opened.Load() == 1 && s.status().USBSilent })
	// Board talks over USB again: stop.
	s.touchUSB()
	eventually(t, "stop after USB contact", func() bool { return closed.Load() == 1 && !s.status().Receiving })
}

func TestStandbySilenceConfigBounds(t *testing.T) {
	m, _, _ := transportFixture(t)
	for _, ms := range []int{-1, 1, 2999, 600001} {
		if _, e := newRelayStandby(m, true, &relayStandbyConfig{Mode: "probe", USBSilenceMs: ms}); e == nil {
			t.Fatal("accepted silence", ms)
		}
	}
	if _, e := newRelayStandby(m, true, &relayStandbyConfig{Mode: "probe", USBSilenceMs: 20000}); e != nil {
		t.Fatal(e)
	}
}
