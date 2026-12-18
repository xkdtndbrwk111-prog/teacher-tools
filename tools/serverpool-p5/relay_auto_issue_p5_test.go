package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

const (
	p5TestEndpoint = "https://abcdefghijklmnopqrst.supabase.co"
	p5TestKey      = "sb_publishable_synthetic_key"
)

func p5JWT(sid string, exp time.Time) string {
	b, _ := json.Marshal(map[string]any{"role": "authenticated", "sub": "00000000-0000-4000-8000-0000000000c1", "session_id": sid, "exp": exp.Unix()})
	return "e30." + base64.RawURLEncoding.EncodeToString(b) + ".synthetic"
}

type fakeP5API struct {
	mu       sync.Mutex
	session  string
	claimErr error
	claims   []string
	revoked  []string
	refresh  int
	exp      time.Time
}

func (f *fakeP5API) Claim(_ context.Context, ticket, binding string) (p5RelayGrant, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.claims = append(f.claims, ticket+"|"+binding)
	if f.claimErr != nil {
		return p5RelayGrant{}, f.claimErr
	}
	return p5RelayGrant{1, p5TestEndpoint, p5TestKey, f.session, "p5", p5JWT("sid-"+f.session[:4], time.Now().Add(15*time.Minute)), "refresh-0001", time.Now().Add(14 * 24 * time.Hour).Unix(), time.Now().Unix()}, nil
}
func (f *fakeP5API) Refresh(_ context.Context, g p5RelayGrant) (p5RelayGrant, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.refresh++
	c, _ := p5Claims(g.AccessToken)
	g.AccessToken = p5JWT(c.Session, f.exp)
	g.RefreshToken = "refresh-" + strings.Repeat("7", 4+f.refresh)
	return g, nil
}
func (f *fakeP5API) Renew(context.Context, p5RelayGrant) (int64, error) {
	return time.Now().Add(14 * 24 * time.Hour).Unix(), nil
}
func (f *fakeP5API) Revoke(_ context.Context, g p5RelayGrant) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.revoked = append(f.revoked, g.Session)
	return nil
}

func TestP5RelayBindingMatchesBroker(t *testing.T) {
	// Fixed vector shared with the broker test suite (TestRelayBindingHidesBoardID).
	if p5RelayBinding(strings.Repeat("c", 48)) != "96e05adc60e6eda97c2b766b0b164c5247ee13da8008f19c2ca17d20242338ec" {
		t.Fatal("binding differs from broker")
	}
}

func TestP5ProvisionWritesOwnerOnlyFilesAndRevokesOldPairing(t *testing.T) {
	m, id, token := transportFixture(t)
	dir := t.TempDir()
	file := filepath.Join(dir, "p5-session.json")
	api := &fakeP5API{session: strings.Repeat("a", 48)}
	q := p5RelayProvision{p5TestEndpoint, p5TestKey, strings.Repeat("a", 48), strings.Repeat("9", 64), strings.Repeat("e", 64)}
	if e := m.provisionRelay(context.Background(), api, file, id, token, q); e != nil {
		t.Fatal(e)
	}
	if len(api.claims) != 1 || api.claims[0] != q.Ticket+"|"+p5RelayBinding(id) {
		t.Fatal("claim binding", api.claims)
	}
	for _, f := range []string{file, filepath.Join(dir, p5RelayAuthFile)} {
		info, e := os.Lstat(f)
		if e != nil || info.Mode().Perm() != 0600 {
			t.Fatal("not owner-only", f, e)
		}
	}
	raw, _ := os.ReadFile(file)
	var c privateReceiverCredentials
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(&c) != nil || c.Boot != m.boardBoot || c.Board != id || c.Token != token || c.Key != q.Key || c.Session != q.Session {
		t.Fatal("session file", string(raw))
	}
	rec, e := readPrivateReceiver(m, file)
	if e != nil || rec.src == nil {
		t.Fatal("receiver from provisioned file", e)
	}
	// Re-paired with a new board: the previous pairing is revoked.
	api2 := &fakeP5API{session: strings.Repeat("b", 48)}
	q.Session, q.Ticket = api2.session, strings.Repeat("f", 64)
	if e := m.provisionRelay(context.Background(), api2, file, id, token, q); e != nil {
		t.Fatal(e)
	}
	if len(api2.revoked) != 1 || api2.revoked[0] != strings.Repeat("a", 48) {
		t.Fatal("old pairing not revoked", api2.revoked)
	}
	if g, ok := loadP5RelayGrant(file); !ok || g.Session != api2.session {
		t.Fatal("grant not replaced")
	}
}

func TestP5ProvisionRefusals(t *testing.T) {
	m, id, token := transportFixture(t)
	dir := t.TempDir()
	file := filepath.Join(dir, "p5-session.json")
	q := p5RelayProvision{p5TestEndpoint, p5TestKey, strings.Repeat("a", 48), strings.Repeat("9", 64), strings.Repeat("e", 64)}
	api := &fakeP5API{session: strings.Repeat("a", 48), claimErr: errP5RelayDenied}
	if e := m.provisionRelay(context.Background(), api, file, id, token, q); !errors.Is(e, errP5RelayDenied) {
		t.Fatal("denied claim", e)
	}
	if _, e := os.Lstat(file); !os.IsNotExist(e) {
		t.Fatal("file written after refused claim")
	}
	// Cloud answers for a different session than the board sent: refuse + revoke.
	api = &fakeP5API{session: strings.Repeat("c", 48)}
	if e := m.provisionRelay(context.Background(), api, file, id, token, q); e == nil || len(api.revoked) != 1 {
		t.Fatal("session mismatch accepted", e)
	}
	bad := q
	bad.Publishable = "sb_secret_synthetic"
	if e := m.provisionRelay(context.Background(), &fakeP5API{session: q.Session}, file, id, token, bad); e == nil {
		t.Fatal("secret key accepted")
	}
	if e := m.provisionRelay(context.Background(), &fakeP5API{session: q.Session}, "relative.json", id, token, q); e == nil {
		t.Fatal("relative path accepted")
	}
}

func TestP5ProvisionHandlerAsyncAndStatus(t *testing.T) {
	m, id, token := transportFixture(t)
	file := filepath.Join(t.TempDir(), "p5-session.json")
	s := &boardService{m: m, cfg: boardConfig{Relay: &relayStandbyConfig{Mode: "private-realtime-v2", CredentialsFile: file}}}
	api := &fakeP5API{session: strings.Repeat("a", 48)}
	old := p5RelayAPIFor
	p5RelayAPIFor = func(string, string) p5RelayAPI { return api }
	defer func() { p5RelayAPIFor = old }()
	body, _ := json.Marshal(p5RelayProvision{p5TestEndpoint, p5TestKey, strings.Repeat("a", 48), strings.Repeat("9", 64), strings.Repeat("e", 64)})
	req := httptest.NewRequest("POST", "/board/v1/relay/provision", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	s.relayProvisionHandler(w, req, id, token)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"pending"`) {
		t.Fatal("provision not accepted", w.Code)
	}
	deadline := time.Now().Add(3 * time.Second)
	for {
		w = httptest.NewRecorder()
		s.relayStatusHandler(w, id, token)
		var v map[string]string
		_ = json.Unmarshal(w.Body.Bytes(), &v)
		if v["relay"] == "ready" && v["session"] == strings.Repeat("a", 48) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("never ready", v)
		}
		time.Sleep(20 * time.Millisecond)
	}
	// Wrong board token: no state, no provisioning.
	w = httptest.NewRecorder()
	s.relayStatusHandler(w, id, strings.Repeat("c", 64))
	if w.Code != 403 {
		t.Fatal("status without board auth")
	}
	req = httptest.NewRequest("POST", "/board/v1/relay/provision", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	s.relayProvisionHandler(w, req, id, strings.Repeat("c", 64))
	if w.Code != 403 {
		t.Fatal("provision without board auth")
	}
	// Extra field refused.
	var extra map[string]any
	_ = json.Unmarshal(body, &extra)
	extra["jwt"] = "x"
	b2, _ := json.Marshal(extra)
	req = httptest.NewRequest("POST", "/board/v1/relay/provision", bytes.NewReader(b2))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	s.relayProvisionHandler(w, req, id, token)
	if w.Code != 400 {
		t.Fatal("extra field accepted", w.Code)
	}
}

func TestP5ReceiverPushesFreshAccessToken(t *testing.T) {
	m, id, token := transportFixture(t)
	boot := m.boardBoot
	session := strings.Repeat("b", 48)
	sealed, e := newSealedBoardRelay(m, id, token, boot, session, []byte(strings.Repeat("k", 32)))
	if e != nil {
		t.Fatal(e)
	}
	old := relayTokenCheckEvery
	relayTokenCheckEvery = 30 * time.Millisecond
	defer func() { relayTokenCheckEvery = old }()
	first := privateRelayConfig{p5TestEndpoint, p5TestKey, p5JWT("sid-1", time.Now().Add(time.Hour)), session}
	second := first
	second.JWT = p5JWT("sid-1", time.Now().Add(2*time.Hour))
	src := &stepSource{cfgs: []privateRelayConfig{second}}
	f := &receiverFixture{in: make(chan []byte, 16), out: make(chan map[string]any, 16), done: make(chan struct{})}
	rec := &privateReceiver{cfg: first, src: src, handle: sealed.handle, dial: func(context.Context, privateRelayConfig) (privateRelaySocket, error) { return f, nil }}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	finished := make(chan error, 1)
	go func() { finished <- rec.Run(ctx) }()
	next := func() map[string]any {
		select {
		case v := <-f.out:
			return v
		case <-time.After(3 * time.Second):
			t.Fatal("no outgoing frame")
			return nil
		}
	}
	topic := "realtime:hoja-p5-v2-" + session
	join := next()
	if join["payload"].(map[string]any)["access_token"] != first.JWT {
		t.Fatal("join token")
	}
	b, _ := json.Marshal(map[string]any{"topic": topic, "event": "phx_reply", "ref": "1", "join_ref": "1", "payload": map[string]string{"status": "ok"}})
	f.in <- b
	for {
		v := next()
		if v["event"] == "access_token" {
			if v["topic"] != topic || v["payload"].(map[string]any)["access_token"] != second.JWT {
				t.Fatal("access_token push", v)
			}
			break
		}
	}
	cancel()
	select {
	case <-finished:
	case <-time.After(3 * time.Second):
		t.Fatal("receiver did not stop")
	}
}

type stepSource struct {
	mu   sync.Mutex
	cfgs []privateRelayConfig
}

func (s *stepSource) Config(context.Context) (privateRelayConfig, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cfgs[0], nil
}

func TestP5TokenSourceRefreshesAhead(t *testing.T) {
	api := &fakeP5API{session: strings.Repeat("a", 48), exp: time.Now().Add(15 * time.Minute)}
	g, _ := api.Claim(context.Background(), strings.Repeat("e", 64), strings.Repeat("1", 64))
	g.AccessToken = p5JWT("sid-aaaa", time.Now().Add(time.Minute))
	var saved []p5RelayGrant
	s := &p5TokenSource{g: g, api: api, now: time.Now, save: func(n p5RelayGrant) error { saved = append(saved, n); return nil }}
	c, e := s.Config(context.Background())
	if e != nil || api.refresh != 1 || len(saved) != 1 || saved[0].AccessToken != c.JWT {
		t.Fatal("refresh ahead", e, api.refresh)
	}
}

func TestP5RelayHTTPClaimStrict(t *testing.T) {
	rt := func(body string, status int) p5RelayHTTP {
		return p5RelayHTTP{Endpoint: p5TestEndpoint, Publishable: p5TestKey, Client: &http.Client{Transport: p5RT(func(r *http.Request) (*http.Response, error) {
			b, _ := io.ReadAll(r.Body)
			if r.Header.Get("apikey") != p5TestKey || !bytes.Contains(b, []byte(`"action":"claim"`)) {
				status = 400
			}
			w := httptest.NewRecorder()
			w.WriteHeader(status)
			_, _ = w.Write([]byte(body))
			return w.Result(), nil
		})}}
	}
	good := `{"v":1,"session":"` + strings.Repeat("a", 48) + `","leaseUntil":"2027-01-01T00:00:00Z","p5":{"accessToken":"` + p5JWT("sid", time.Now().Add(15*time.Minute)) + `","refreshToken":"refresh-0001","expiresAt":1}}`
	if g, e := rt(good, 200).Claim(context.Background(), strings.Repeat("e", 64), strings.Repeat("1", 64)); e != nil || g.Side != "p5" {
		t.Fatal("claim", e)
	}
	if _, e := rt(good, 403).Claim(context.Background(), strings.Repeat("e", 64), strings.Repeat("1", 64)); !errors.Is(e, errP5RelayDenied) {
		t.Fatal("403 not denied", e)
	}
	if _, e := rt(strings.Replace(good, `"v":1,`, `"v":1,"x":1,`, 1), 200).Claim(context.Background(), strings.Repeat("e", 64), strings.Repeat("1", 64)); e == nil {
		t.Fatal("extra key accepted")
	}
}

type p5RT func(*http.Request) (*http.Response, error)

func (f p5RT) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestP5RebindAfterRestart(t *testing.T) {
	m, id, token := transportFixture(t)
	file := filepath.Join(t.TempDir(), "p5-session.json")
	s := &boardService{m: m, cfg: boardConfig{Relay: &relayStandbyConfig{Mode: "private-realtime-v2", CredentialsFile: file}}}
	api := &fakeP5API{session: strings.Repeat("a", 48)}
	q := p5RelayProvision{p5TestEndpoint, p5TestKey, strings.Repeat("a", 48), strings.Repeat("9", 64), strings.Repeat("e", 64)}
	if e := m.provisionRelay(context.Background(), api, file, id, token, q); e != nil {
		t.Fatal(e)
	}
	status := func() map[string]string {
		w := httptest.NewRecorder()
		s.relayStatusHandler(w, id, token)
		var v map[string]string
		_ = json.Unmarshal(w.Body.Bytes(), &v)
		return v
	}
	if v := status(); v["relay"] != "ready" {
		t.Fatal("not ready", v)
	}
	// Simulated phone/P5 restart: new boot, in-memory state gone.
	m.boardBoot = strings.Repeat("7", 48)
	p5ProvisionState.Lock()
	delete(p5ProvisionState.m, id)
	p5ProvisionState.Unlock()
	if v := status(); v["relay"] != "rebind" || v["session"] != q.Session {
		t.Fatal("stale boot reported ready", v)
	}
	if _, e := readPrivateReceiver(m, file); e == nil {
		t.Fatal("stale boot accepted by receiver")
	}
	// Board re-sends the key without a ticket: no cloud call, file rebound.
	q.Ticket = ""
	body, _ := json.Marshal(q)
	req := httptest.NewRequest("POST", "/board/v1/relay/provision", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	s.relayProvisionHandler(w, req, id, token)
	if w.Code != 200 || status()["relay"] != "ready" || len(api.claims) != 1 {
		t.Fatal("rebind", w.Code, w.Body.String())
	}
	if _, e := readPrivateReceiver(m, file); e != nil {
		t.Fatal("receiver after rebind", e)
	}
	// Rebind for an unknown session is refused (board then fetches a ticket).
	q.Session = strings.Repeat("d", 48)
	body, _ = json.Marshal(q)
	req = httptest.NewRequest("POST", "/board/v1/relay/provision", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	s.relayProvisionHandler(w, req, id, token)
	if w.Code != 409 {
		t.Fatal("rebind of foreign session", w.Code)
	}
}
