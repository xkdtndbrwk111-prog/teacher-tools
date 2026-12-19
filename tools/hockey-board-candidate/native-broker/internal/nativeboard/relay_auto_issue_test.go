package nativeboard

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const (
	testRelayEndpoint = "https://abcdefghijklmnopqrst.supabase.co"
	testRelayKey      = "sb_publishable_synthetic_key"
	testSub           = "00000000-0000-4000-8000-0000000000b1"
	testSID           = "00000000-0000-4000-8000-0000000000a1"
)

func testJWT(sub, sid string, exp time.Time) string {
	b, _ := json.Marshal(map[string]any{"role": "authenticated", "sub": sub, "session_id": sid, "exp": exp.Unix()})
	return "e30." + base64.RawURLEncoding.EncodeToString(b) + ".synthetic"
}

func testGrant(exp time.Time, lease time.Time) relayGrant {
	return relayGrant{1, testRelayEndpoint, testRelayKey, strings.Repeat("a", 48), "board", testJWT(testSub, testSID, exp), "refresh-0001", lease.Unix(), time.Now().Unix()}
}

// Routes the client to an in-process handler; no network.
type relayRoundTrip func(*http.Request) (*http.Response, error)

func (f relayRoundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func relayFakeHTTP(h http.HandlerFunc) relayIssueHTTP {
	rt := relayRoundTrip(func(r *http.Request) (*http.Response, error) {
		w := httptest.NewRecorder()
		h(w, r)
		return w.Result(), nil
	})
	return relayIssueHTTP{Endpoint: testRelayEndpoint, Publishable: testRelayKey, Client: &http.Client{Transport: rt}}
}

func TestRelayGrantStrict(t *testing.T) {
	g := testGrant(time.Now().Add(10*time.Minute), time.Now().Add(14*24*time.Hour))
	raw, _ := json.Marshal(g)
	if _, e := parseRelayGrant(raw); e != nil {
		t.Fatal("valid grant refused", e)
	}
	bad := []func(*relayGrant){
		func(g *relayGrant) { g.Version = 2 },
		func(g *relayGrant) { g.Side = "outsider" },
		func(g *relayGrant) { g.RefreshToken = "short" },
		func(g *relayGrant) { g.RefreshToken = strings.Repeat("a", 20) + "\"" },
		func(g *relayGrant) { g.Publishable = "sb_secret_synthetic_key" },
		func(g *relayGrant) { g.Endpoint = "http://abcdefghijklmnopqrst.supabase.co" },
		func(g *relayGrant) { g.Session = "xyz" },
		func(g *relayGrant) { g.LeaseUntil = 0 },
	}
	for i, f := range bad {
		b := g
		f(&b)
		raw, _ := json.Marshal(b)
		if _, e := parseRelayGrant(raw); e == nil {
			t.Fatal("invalid grant accepted", i)
		}
	}
	var m map[string]any
	_ = json.Unmarshal(raw, &m)
	m["serviceRole"] = "x"
	extra, _ := json.Marshal(m)
	if _, e := parseRelayGrant(extra); e == nil {
		t.Fatal("unknown key accepted")
	}
}

func TestRelayBindingHidesBoardID(t *testing.T) {
	id := strings.Repeat("c", 48)
	b := relayBinding(id)
	// Fixed vector shared with the P5 suite (TestP5RelayBindingMatchesBroker).
	if b != "96e05adc60e6eda97c2b766b0b164c5247ee13da8008f19c2ca17d20242338ec" || strings.Contains(b, id) || b == relayBinding(strings.Repeat("d", 48)) {
		t.Fatal("binding")
	}
}

func TestRelayIssueHTTPFlow(t *testing.T) {
	exp := time.Now().Add(15 * time.Minute)
	var seen []string
	api := relayFakeHTTP(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		seen = append(seen, r.URL.Path+"?"+r.URL.RawQuery)
		if r.Method != "POST" || r.Header.Get("apikey") != testRelayKey || r.Header.Get("Content-Type") != "application/json" {
			w.WriteHeader(400)
			return
		}
		if strings.Contains(string(body), "service_role") || strings.Contains(r.Header.Get("Authorization"), "sb_") {
			w.WriteHeader(400)
			return
		}
		var q map[string]string
		_ = json.Unmarshal(body, &q)
		switch {
		case r.URL.Path == relayIssuePath && q["action"] == "issue":
			if q["binding"] != relayBinding(strings.Repeat("c", 48)) || q["session"] != strings.Repeat("b", 48) || len(q) != 3 || r.Header.Get("Authorization") != "" {
				w.WriteHeader(400)
				return
			}
			tmpl := `{"v":1,"session":"%s","leaseUntil":"2027-01-01T00:00:00.000Z","board":{"accessToken":"%s","refreshToken":"refresh-0001","expiresAt":%d},"p5Ticket":"%s"}`
			_, _ = w.Write([]byte(fmt.Sprintf(tmpl, strings.Repeat("b", 48), testJWT(testSub, testSID, exp), exp.Unix(), strings.Repeat("e", 64))))
		case r.URL.Path == "/auth/v1/token" && r.URL.RawQuery == "grant_type=refresh_token":
			if q["refresh_token"] == "refresh-0001" {
				_, _ = w.Write([]byte(`{"access_token":"` + testJWT(testSub, testSID, exp.Add(15*time.Minute)) + `","refresh_token":"refresh-0002","user":{}}`))
			} else if q["refresh_token"] == "refresh-other" {
				_, _ = w.Write([]byte(`{"access_token":"` + testJWT(testSub, "00000000-0000-4000-8000-0000000000ff", exp) + `","refresh_token":"refresh-0003"}`))
			} else {
				w.WriteHeader(400)
			}
		case r.URL.Path == relayIssuePath && q["action"] == "renew":
			if !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer e30.") {
				w.WriteHeader(401)
				return
			}
			_, _ = w.Write([]byte(`{"v":1,"leaseUntil":"2027-02-01T00:00:00Z"}`))
		case r.URL.Path == relayIssuePath && q["action"] == "ticket":
			_, _ = w.Write([]byte(`{"v":1,"p5Ticket":"` + strings.Repeat("f", 64) + `"}`))
		case r.URL.Path == relayIssuePath && q["action"] == "revoke":
			w.WriteHeader(403)
		default:
			w.WriteHeader(404)
		}
	})
	p, e := ObtainRelayForPairing(context.Background(), api, strings.Repeat("c", 48), strings.Repeat("b", 48))
	if e != nil || p.Board.Side != "board" || p.Board.Session != strings.Repeat("b", 48) || p.P5Ticket != strings.Repeat("e", 64) || p.Board.LeaseUntil != time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC).Unix() {
		t.Fatal("issue", e, p)
	}
	n, e := api.Refresh(context.Background(), p.Board)
	if e != nil || n.RefreshToken != "refresh-0002" || n.AccessToken == p.Board.AccessToken {
		t.Fatal("refresh", e)
	}
	other := p.Board
	other.RefreshToken = "refresh-other"
	if _, e = api.Refresh(context.Background(), other); e == nil {
		t.Fatal("refresh into a different Auth session accepted")
	}
	gone := p.Board
	gone.RefreshToken = "refresh-gone"
	if _, e = api.Refresh(context.Background(), gone); !errors.Is(e, errRelayIssueDenied) {
		t.Fatal("dead refresh token must mean re-issue", e)
	}
	if l, e := api.Renew(context.Background(), n); e != nil || l != time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC).Unix() {
		t.Fatal("renew", e)
	}
	if tk, e := api.Ticket(context.Background(), n); e != nil || tk != strings.Repeat("f", 64) {
		t.Fatal("ticket", e)
	}
	p5 := n
	p5.Side = "p5"
	if _, e := api.Ticket(context.Background(), p5); e == nil {
		t.Fatal("P5 grant asked for a ticket")
	}
	if e := api.Revoke(context.Background(), n); !errors.Is(e, errRelayIssueDenied) {
		t.Fatal("403 must map to denied", e)
	}
	if _, e := ObtainRelayForPairing(context.Background(), api, "not-a-board-id", strings.Repeat("b", 48)); e == nil {
		t.Fatal("bad board id")
	}
	if _, e := ObtainRelayForPairing(context.Background(), api, strings.Repeat("c", 48), "short"); e == nil {
		t.Fatal("bad topic")
	}
}

func TestRelayIssueRefusesOddReplies(t *testing.T) {
	for i, body := range []string{
		`{"v":1}`,
		`{"v":1,"session":"short","leaseUntil":"2027-01-01T00:00:00Z","board":{"accessToken":"a.b.c","refreshToken":"refresh-0001","expiresAt":1},"p5Ticket":"` + strings.Repeat("e", 64) + `"}`,
		`{"v":1,"session":"` + strings.Repeat("b", 48) + `","leaseUntil":"2027-01-01T00:00:00Z","board":{"accessToken":"a.b.c","refreshToken":"refresh-0001","expiresAt":1,"secret":"x"},"p5Ticket":"` + strings.Repeat("e", 64) + `"}`,
		strings.Repeat(" ", relayIssueMaxReply+10),
		// Another topic than the one asked for.
		`{"v":1,"session":"` + strings.Repeat("d", 48) + `","leaseUntil":"2027-01-01T00:00:00Z","board":{"accessToken":"` + testJWT(testSub, testSID, time.Now().Add(time.Hour)) + `","refreshToken":"refresh-0001","expiresAt":1},"p5Ticket":"` + strings.Repeat("e", 64) + `"}`,
	} {
		api := relayFakeHTTP(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(body)) })
		if _, _, e := api.Issue(context.Background(), strings.Repeat("a", 64), strings.Repeat("b", 48)); e == nil {
			t.Fatal("odd reply accepted", i)
		}
	}
	for _, st := range []int{429, 503, 500} {
		api := relayFakeHTTP(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(st) })
		if _, _, e := api.Issue(context.Background(), strings.Repeat("a", 64), strings.Repeat("b", 48)); !errors.Is(e, errRelayIssueUnavailable) {
			t.Fatal("status", st, e)
		}
	}
	// 410 is the distinct "ended for good" status; 401/403 mean re-issue.
	gone := relayFakeHTTP(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(410) })
	if _, _, e := gone.Issue(context.Background(), strings.Repeat("a", 64), strings.Repeat("b", 48)); !errors.Is(e, errRelayIssueRevoked) {
		t.Fatal("410 must map to revoked", e)
	}
	bad := relayIssueHTTP{Endpoint: "https://evil.example", Publishable: testRelayKey}
	if _, _, e := bad.Issue(context.Background(), strings.Repeat("a", 64), strings.Repeat("b", 48)); e == nil {
		t.Fatal("foreign endpoint")
	}
}

type fakeRelayAPI struct {
	refreshes, renews int
	refreshErr, renewErr error
	exp                  time.Time
}

func (f *fakeRelayAPI) Issue(context.Context, string, string) (relayGrant, string, error) {
	return relayGrant{}, "", errRelayIssueUnavailable
}
func (f *fakeRelayAPI) Refresh(_ context.Context, g relayGrant) (relayGrant, error) {
	f.refreshes++
	if f.refreshErr != nil {
		return relayGrant{}, f.refreshErr
	}
	g.AccessToken = testJWT(testSub, testSID, f.exp)
	g.RefreshToken = "refresh-" + strings.Repeat("9", f.refreshes+4)
	return g, nil
}
func (f *fakeRelayAPI) Renew(context.Context, relayGrant) (int64, error) {
	f.renews++
	return time.Now().Add(14 * 24 * time.Hour).Unix(), f.renewErr
}
func (f *fakeRelayAPI) Ticket(context.Context, relayGrant) (string, error) { return "", nil }
func (f *fakeRelayAPI) Revoke(context.Context, relayGrant) error          { return nil }

func TestRelayTokenSourceRefreshSavesFirst(t *testing.T) {
	now := time.Now()
	api := &fakeRelayAPI{exp: now.Add(15 * time.Minute)}
	var saved []relayGrant
	s := newRelayTokenSource(testGrant(now.Add(2*time.Minute), now.Add(14*24*time.Hour)), api, func(g relayGrant) error { saved = append(saved, g); return nil })
	c, e := s.Config(context.Background())
	if e != nil || api.refreshes != 1 || len(saved) != 1 || saved[0].AccessToken != c.JWT || saved[0].RefreshToken == "refresh-0001" {
		t.Fatal("refresh then save", e, api.refreshes, len(saved))
	}
	// Still fresh: no network.
	if _, e = s.Config(context.Background()); e != nil || api.refreshes != 1 || api.renews != 0 {
		t.Fatal("unneeded refresh/renew")
	}
	if st := s.Status(); !st.Ready || st.NeedsReissue || st.Unsaved {
		t.Fatal("status", st)
	}
}

func TestRelayTokenSourceOfflineAndDenied(t *testing.T) {
	now := time.Now()
	// Offline but the current token is still valid: keep using it.
	api := &fakeRelayAPI{refreshErr: errRelayIssueUnavailable}
	s := newRelayTokenSource(testGrant(now.Add(3*time.Minute), now.Add(14*24*time.Hour)), api, nil)
	if _, e := s.Config(context.Background()); e != nil {
		t.Fatal("valid token refused while offline", e)
	}
	// Offline and expired: cloud backup unavailable, nothing else.
	s = newRelayTokenSource(testGrant(now.Add(10*time.Second), now.Add(14*24*time.Hour)), api, nil)
	if _, e := s.Config(context.Background()); !errors.Is(e, errRelayExpired) {
		t.Fatal("expired token used", e)
	}
	// Cloud refused (revoked/replaced): stop asking, mark re-issue.
	api = &fakeRelayAPI{refreshErr: errRelayIssueDenied}
	s = newRelayTokenSource(testGrant(now.Add(3*time.Minute), now.Add(14*24*time.Hour)), api, nil)
	if _, e := s.Config(context.Background()); !errors.Is(e, errRelayExpired) || !s.Status().NeedsReissue {
		t.Fatal("denied pairing kept in use", e)
	}
	if _, e := s.Config(context.Background()); e == nil || api.refreshes != 1 {
		t.Fatal("denied pairing retried")
	}
}

func TestRelayTokenSourceLeaseRenewal(t *testing.T) {
	now := time.Now()
	api := &fakeRelayAPI{exp: now.Add(15 * time.Minute)}
	saves := 0
	s := newRelayTokenSource(testGrant(now.Add(14*time.Minute), now.Add(3*24*time.Hour)), api, func(relayGrant) error { saves++; return nil })
	if _, e := s.Config(context.Background()); e != nil || api.renews != 1 || saves != 1 || s.Status().LeaseUntil < now.Add(13*24*time.Hour).Unix() {
		t.Fatal("lease not renewed", e, api.renews, saves)
	}
	// Renewal failures are retried only after a gap.
	api.renewErr = errRelayIssueUnavailable
	s.g.LeaseUntil = now.Add(24 * time.Hour).Unix()
	s.lastRenew = now
	if _, e := s.Config(context.Background()); e != nil || api.renews != 1 {
		t.Fatal("renew retried too soon")
	}
	// Unsaved rotation is visible to diagnostics.
	s2 := newRelayTokenSource(testGrant(now.Add(time.Minute), now.Add(14*24*time.Hour)), api, func(relayGrant) error { return errors.New("disk") })
	if _, e := s2.Config(context.Background()); e != nil || !s2.Status().Unsaved {
		t.Fatal("unsaved rotation hidden")
	}
}

type staticRelaySource struct{ c privateRelayConfig }

func (s staticRelaySource) Config(context.Context) (privateRelayConfig, error) { return s.c, nil }

func TestPrivateRealtimeUsesFreshTokenFromSource(t *testing.T) {
	stored := fakeRealtimeConfig()
	// The stored JWT is already expired; the source has a fresh one.
	b, _ := json.Marshal(map[string]any{"role": "authenticated", "sub": "synthetic-user", "exp": time.Now().Add(-time.Minute).Unix()})
	stored.JWT = "e30." + base64.RawURLEncoding.EncodeToString(b) + ".old"
	if _, e := newPrivateRealtimeExchange(stored); e == nil {
		t.Fatal("expired stored JWT accepted without source")
	}
	fresh := fakeRealtimeConfig()
	x, e := newPrivateRealtimeExchangeFrom(stored, staticRelaySource{fresh})
	if e != nil {
		t.Fatal(e)
	}
	f := &realtimeFixture{}
	var dialed privateRelayConfig
	x.dial = func(_ context.Context, c privateRelayConfig) (privateRelaySocket, error) { dialed = c; return f, nil }
	if _, e = x.Exchange(context.Background(), bytes.Repeat([]byte{1}, 40)); e != nil || dialed.JWT != fresh.JWT || f.pushes[0]["payload"].(map[string]any)["access_token"] != fresh.JWT {
		t.Fatal("fresh token not used", e)
	}
	// A source that drifts to another session is refused.
	other := fresh
	other.Session = strings.Repeat("b", 48)
	x, _ = newPrivateRealtimeExchangeFrom(stored, staticRelaySource{other})
	x.dial = func(context.Context, privateRelayConfig) (privateRelaySocket, error) { t.Fatal("dialled"); return nil, nil }
	if _, e = x.Exchange(context.Background(), bytes.Repeat([]byte{1}, 40)); e == nil {
		t.Fatal("foreign session accepted")
	}
}

func TestRelayUpkeepStopsWithContext(t *testing.T) {
	now := time.Now()
	api := &fakeRelayAPI{exp: now.Add(15 * time.Minute)}
	var saves atomic.Int32
	s := newRelayTokenSource(testGrant(now.Add(time.Minute), now.Add(14*24*time.Hour)), api, func(relayGrant) error { saves.Add(1); return nil })
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { relayUpkeep(ctx, s, time.Hour, nil); close(done) }()
	deadline := time.Now().Add(2 * time.Second)
	for {
		if saves.Load() == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("upkeep did not run")
		}
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("upkeep did not stop")
	}
}


type fakeP5Link struct {
	statuses  []p5RelayStatusReply
	provided  []p5RelayProvisionBody
	statusErr error
}

func (f *fakeP5Link) p5RelayStatus(context.Context) (p5RelayStatusReply, error) {
	if f.statusErr != nil {
		return p5RelayStatusReply{}, f.statusErr
	}
	v := f.statuses[0]
	if len(f.statuses) > 1 {
		f.statuses = f.statuses[1:]
	}
	return v, nil
}
func (f *fakeP5Link) provisionP5Relay(_ context.Context, q p5RelayProvisionBody) error {
	f.provided = append(f.provided, q)
	return nil
}

type ticketAPI struct {
	fakeRelayAPI
	tickets int
}

func (a *ticketAPI) Ticket(context.Context, relayGrant) (string, error) {
	a.tickets++
	return strings.Repeat("f", 64), nil
}

func TestEnsureP5RelayDeliversTicketOverUSB(t *testing.T) {
	now := time.Now()
	g := testGrant(now.Add(14*time.Minute), now.Add(14*24*time.Hour))
	d := dualProfile{Endpoint: g.Endpoint, Publishable: g.Publishable, Session: g.Session, Key: strings.Repeat("9", 64)}
	api := &ticketAPI{}
	src := newRelayTokenSource(g, api, nil)
	// Already ready for this session: nothing sent, no cloud call.
	link := &fakeP5Link{statuses: []p5RelayStatusReply{{"ready", g.Session}}}
	if e := ensureP5Relay(context.Background(), link, src, d, "", time.Millisecond); e != nil || len(link.provided) != 0 || api.tickets != 0 {
		t.Fatal("ready P5 re-provisioned", e)
	}
	// Ready for an OLD session (board replaced / re-paired): new ticket, provision, wait.
	link = &fakeP5Link{statuses: []p5RelayStatusReply{{"ready", strings.Repeat("c", 48)}, {"pending", g.Session}, {"ready", g.Session}}}
	if e := ensureP5Relay(context.Background(), link, src, d, "", time.Millisecond); e != nil || api.tickets != 1 || len(link.provided) != 1 {
		t.Fatal("provision", e, api.tickets)
	}
	p := link.provided[0]
	if p.Session != g.Session || p.Key != d.Key || p.Ticket != strings.Repeat("f", 64) || p.Endpoint != g.Endpoint || p.Publishable != g.Publishable {
		t.Fatal("provision body", p)
	}
	// First ticket from pairing is used as is.
	link = &fakeP5Link{statuses: []p5RelayStatusReply{{"none", ""}, {"ready", g.Session}}}
	if e := ensureP5Relay(context.Background(), link, src, d, strings.Repeat("e", 64), time.Millisecond); e != nil || api.tickets != 1 || link.provided[0].Ticket != strings.Repeat("e", 64) {
		t.Fatal("first ticket", e)
	}
	// P5 offline/refused: not ready, retried at next contact.
	link = &fakeP5Link{statuses: []p5RelayStatusReply{{"none", ""}, {"refused", g.Session}}}
	if e := ensureP5Relay(context.Background(), link, src, d, "", time.Millisecond); !errors.Is(e, errP5RelayNotReady) {
		t.Fatal("refused treated as ready", e)
	}
	// P5 restarted (new boot): ticketless rebind, no cloud call.
	link = &fakeP5Link{statuses: []p5RelayStatusReply{{"rebind", g.Session}}}
	before := api.tickets
	if e := ensureP5Relay(context.Background(), link, src, d, "", time.Millisecond); e != nil || api.tickets != before || len(link.provided) != 1 || link.provided[0].Ticket != "" || link.provided[0].Key != d.Key {
		t.Fatal("rebind", e)
	}
	// USB call failure is returned, nothing provisioned.
	link = &fakeP5Link{statusErr: errors.New("usb")}
	if e := ensureP5Relay(context.Background(), link, src, d, "", time.Millisecond); e == nil || len(link.provided) != 0 {
		t.Fatal("usb failure")
	}
}
