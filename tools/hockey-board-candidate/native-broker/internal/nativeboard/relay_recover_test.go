package nativeboard

// Integration candidate 2026-12-19: automatic recovery after USB
// re-verification, explicit end is final, bounded backoff, and the cloud
// issuer being down never touches the USB game path. No network: fakes and
// an in-process TLS board API only.

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const recBoard = "c0c0c0c0c0c0c0c0c0c0c0c0c0c0c0c0c0c0c0c0c0c0c0c0"

// Issuer fake: Issue/Ticket/Refresh behaviour switchable at run time.
type recoverAPI struct {
	mu         sync.Mutex
	issues     int
	tickets    int
	bindings   []string
	sessions   []string
	issueErr   error
	ticketErr  error
	refreshErr error
	hang       chan struct{} // non-nil: Issue blocks until closed or ctx done
	exp        time.Time
}

func (a *recoverAPI) Issue(ctx context.Context, binding, session string) (relayGrant, string, error) {
	a.mu.Lock()
	a.issues++
	a.bindings = append(a.bindings, binding)
	a.sessions = append(a.sessions, session)
	hang, err, n := a.hang, a.issueErr, a.issues
	a.mu.Unlock()
	if hang != nil {
		select {
		case <-hang:
			return relayGrant{}, "", errRelayIssueUnavailable
		case <-ctx.Done():
			return relayGrant{}, "", errRelayIssueUnavailable
		}
	}
	if err != nil {
		return relayGrant{}, "", err
	}
	g := relayGrant{1, testRelayEndpoint, testRelayKey, session, "board", testJWT(testSub, testSID, a.exp), "refresh-issued-" + strings.Repeat("1", n), time.Now().Add(60 * 24 * time.Hour).Unix(), time.Now().Unix()}
	return g, strings.Repeat(string("abcdef"[n%6]), 64), nil
}
func (a *recoverAPI) Refresh(_ context.Context, g relayGrant) (relayGrant, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.refreshErr != nil {
		return relayGrant{}, a.refreshErr
	}
	g.AccessToken = testJWT(testSub, testSID, a.exp)
	return g, nil
}
func (a *recoverAPI) Renew(context.Context, relayGrant) (int64, error) {
	return time.Now().Add(60 * 24 * time.Hour).Unix(), nil
}
func (a *recoverAPI) Ticket(context.Context, relayGrant) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.tickets++
	if a.ticketErr != nil {
		return "", a.ticketErr
	}
	return strings.Repeat("7", 64), nil
}
func (a *recoverAPI) Revoke(context.Context, relayGrant) error { return nil }
func (a *recoverAPI) counts() (int, int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.issues, a.tickets
}

func recProfile() dualProfile {
	return dualProfile{Endpoint: testRelayEndpoint, Publishable: testRelayKey, Session: strings.Repeat("5", 48), Key: strings.Repeat("9", 64)}
}

// Registered while offline: nothing issued yet. At the next authenticated
// USB contact the board issues for its own topic and hands P5 the ticket.
func TestRelayPendingIssuesAfterUSBReverification(t *testing.T) {
	d := recProfile()
	api := &recoverAPI{exp: time.Now().Add(15 * time.Minute)}
	var saved atomic.Int32
	s := newRelayManager(recBoard, d.Session, nil, api, func(relayGrant) error { saved.Add(1); return nil })
	if st := s.Status(); st.State != relayStatePending || !st.NeedsReissue {
		t.Fatal("fresh manager", st)
	}
	// Cloud path asks first: no network call, just "not available".
	if _, e := s.Config(context.Background()); !errors.Is(e, errRelayExpired) {
		t.Fatal("pending source served a config", e)
	}
	// USB re-verification fails (P5 does not accept this board): no issuance.
	if e := ensureP5Relay(context.Background(), &fakeP5Link{statusErr: HTTPError{403}}, s, d, "", time.Millisecond); e == nil {
		t.Fatal("unverified board recovered")
	}
	if n, _ := api.counts(); n != 0 {
		p2Result(t, "RELAY-RECOVER-NEEDS-USB", "FAIL", "issued without USB re-verification")
		t.Fatal("issued without USB re-verification")
	}
	p2Result(t, "RELAY-RECOVER-NEEDS-USB", "PASS", "no_issue_without_p5_authenticating_board")
	link := &fakeP5Link{statuses: []p5RelayStatusReply{{"none", ""}, {"pending", d.Session}, {"ready", d.Session}}}
	if e := ensureP5Relay(context.Background(), link, s, d, "", time.Millisecond); e != nil {
		t.Fatal("first issue", e)
	}
	if api.bindings[0] != relayBinding(recBoard) || api.sessions[0] != d.Session {
		t.Fatal("issued for another binding/topic")
	}
	if len(link.provided) != 1 || link.provided[0].Ticket == "" || link.provided[0].Session != d.Session || link.provided[0].Key != d.Key || saved.Load() != 1 {
		t.Fatal("ticket not delivered over USB", link.provided)
	}
	if st := s.Status(); st.State != relayStateReady || st.NeedsReissue {
		t.Fatal("not ready after issue", st)
	}
	p2Result(t, "RELAY-OFFLINE-REGISTRATION-COMPLETES", "PASS", "pending_manager_issues_and_delivers_at_next_usb_contact")
}

// Expired/lost board session: the cloud refuses the refresh; at the next USB
// contact the board re-issues for the SAME topic (P5's old session ended
// with it, so P5 gets the new ticket). No teacher action.
func TestRelayLostSessionRecoversAutomatically(t *testing.T) {
	d := recProfile()
	api := &recoverAPI{exp: time.Now().Add(15 * time.Minute), refreshErr: errRelayIssueDenied}
	g := testGrant(time.Now().Add(time.Minute), time.Now().Add(60*24*time.Hour))
	g.Session = d.Session
	s := newRelayManager(recBoard, d.Session, &g, api, func(relayGrant) error { return nil })
	if _, e := s.Config(context.Background()); !errors.Is(e, errRelayExpired) || s.Status().State != relayStateLost {
		t.Fatal("refused session not marked lost", s.Status())
	}
	api.mu.Lock()
	api.refreshErr = nil
	api.mu.Unlock()
	link := &fakeP5Link{statuses: []p5RelayStatusReply{{"ready", d.Session}, {"ready", d.Session}}}
	if e := ensureP5Relay(context.Background(), link, s, d, "", time.Millisecond); e != nil {
		t.Fatal("recovery", e)
	}
	if n, _ := api.counts(); n != 1 || api.sessions[0] != d.Session || len(link.provided) != 1 || link.provided[0].Ticket == "" {
		p2Result(t, "RELAY-RECOVER-LOST", "FAIL", "no same-topic reissue")
		t.Fatal("no same-topic re-issue", n, link.provided)
	}
	if _, e := s.Config(context.Background()); e != nil || s.Status().State != relayStateReady {
		t.Fatal("not usable after recovery", e)
	}
	p2Result(t, "RELAY-RECOVER-LOST", "PASS", "refused_session_reissued_same_topic_after_usb_p5_gets_new_ticket")

	// P5 lost its own session while the board is fine: a ticket only.
	link = &fakeP5Link{statuses: []p5RelayStatusReply{{"lost", d.Session}, {"ready", d.Session}}}
	if e := ensureP5Relay(context.Background(), link, s, d, "", time.Millisecond); e != nil {
		t.Fatal("P5 lost", e)
	}
	if n, tk := api.counts(); n != 1 || tk != 1 || link.provided[0].Ticket != strings.Repeat("7", 64) {
		t.Fatal("P5-only loss must use a ticket, not a re-issue", n, tk)
	}
	// The board's grant is refused while asking for a ticket: re-issue in the same round.
	api.mu.Lock()
	api.ticketErr = errRelayIssueDenied
	api.mu.Unlock()
	link = &fakeP5Link{statuses: []p5RelayStatusReply{{"none", ""}, {"ready", d.Session}}}
	if e := ensureP5Relay(context.Background(), link, s, d, "", time.Millisecond); e != nil {
		t.Fatal("ticket refused", e)
	}
	if n, _ := api.counts(); n != 2 || len(link.provided) != 1 {
		t.Fatal("refused ticket did not trigger re-issue", n)
	}
	p2Result(t, "RELAY-RECOVER-P5", "PASS", "p5_loss_ticket_board_loss_reissue")
}

// Explicit unregister / board replace / P5 re-pair: the issuer answers
// "revoked" (410). The board stops for good: no further issuance, no
// background loop, the cloud path stays off; USB is unaffected.
func TestRelayExplicitRevokeIsNeverRecovered(t *testing.T) {
	d := recProfile()
	api := &recoverAPI{exp: time.Now().Add(15 * time.Minute), refreshErr: errRelayIssueDenied, issueErr: errRelayIssueRevoked}
	g := testGrant(time.Now().Add(time.Minute), time.Now().Add(60*24*time.Hour))
	g.Session = d.Session
	s := newRelayManager(recBoard, d.Session, &g, api, func(relayGrant) error { return nil })
	_, _ = s.Config(context.Background())
	link := &fakeP5Link{statuses: []p5RelayStatusReply{{"ready", d.Session}}}
	if e := ensureP5Relay(context.Background(), link, s, d, "", time.Millisecond); !errors.Is(e, errRelayIssueRevoked) || s.Status().State != relayStateRevoked {
		t.Fatal("410 not final", e, s.Status())
	}
	for i := 0; i < 3; i++ {
		_ = ensureP5Relay(context.Background(), link, s, d, "", time.Millisecond)
		_, _ = s.Config(context.Background())
	}
	if n, _ := api.counts(); n != 1 || len(link.provided) != 0 {
		p2Result(t, "RELAY-REVOKE-FINAL", "FAIL", "retried after revoke")
		t.Fatal("retried after an explicit end", n)
	}
	// The background loop ends by itself.
	done := make(chan struct{})
	go func() {
		relayUpkeep(context.Background(), s, time.Hour, func(c context.Context) error { return ensureP5Relay(c, link, s, d, "", time.Millisecond) })
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("upkeep kept running after revoke")
	}
	if st := s.Status(); st.NeedsReissue || st.Ready {
		t.Fatal("status after revoke", st)
	}
	p2Result(t, "RELAY-REVOKE-FINAL", "PASS", "issuer_410_stops_recovery_and_upkeep")
}

// Issuer unavailable: attempts are spaced 1 min, 2 min, ... at most 1 h.
func TestRelayRecoverBackoffIsBounded(t *testing.T) {
	d := recProfile()
	api := &recoverAPI{issueErr: errRelayIssueUnavailable}
	s := newRelayManager(recBoard, d.Session, nil, api, func(relayGrant) error { return nil })
	now := time.Now()
	s.now = func() time.Time { return now }
	link := &fakeP5Link{statuses: []p5RelayStatusReply{{"none", ""}}}
	try := func() { _ = ensureP5Relay(context.Background(), link, s, d, "", time.Millisecond) }
	try()
	try() // within backoff: no call
	if n, _ := api.counts(); n != 1 {
		t.Fatal("no backoff", n)
	}
	var gaps []time.Duration
	for i := 0; i < 10; i++ {
		s.mu.Lock()
		next := s.nextTry
		s.mu.Unlock()
		gaps = append(gaps, next.Sub(now))
		now = next
		try()
	}
	if gaps[0] != time.Minute || gaps[1] != 2*time.Minute || gaps[len(gaps)-1] != time.Hour {
		p2Result(t, "RELAY-BACKOFF", "FAIL", "unbounded")
		t.Fatal("backoff", gaps)
	}
	for _, g := range gaps {
		if g > time.Hour {
			t.Fatal("backoff above 1 h", gaps)
		}
	}
	if n, _ := api.counts(); n != 11 {
		t.Fatal("attempts", n)
	}
	// Recovered issuer: the next attempt succeeds and resets the backoff.
	api.mu.Lock()
	api.issueErr = nil
	api.exp = time.Now().Add(15 * time.Minute)
	api.mu.Unlock()
	now = now.Add(time.Hour)
	link.statuses = []p5RelayStatusReply{{"none", ""}, {"ready", d.Session}}
	try()
	if st := s.Status(); st.State != relayStateReady {
		t.Fatal("no recovery after backoff", st)
	}
	p2Result(t, "RELAY-BACKOFF", "PASS", "1m_doubling_capped_1h_then_recovers")
}

// A hanging issuer never blocks Status() and never holds a caller longer
// than its own context.
func TestRelayHangingIssuerNeverBlocksCallers(t *testing.T) {
	d := recProfile()
	api := &recoverAPI{hang: make(chan struct{})}
	defer close(api.hang)
	s := newRelayManager(recBoard, d.Session, nil, api, nil)
	go func() {
		_ = ensureP5Relay(context.Background(), &fakeP5Link{statuses: []p5RelayStatusReply{{"none", ""}}}, s, d, "", time.Millisecond)
	}()
	deadline := time.Now().Add(2 * time.Second)
	for n, _ := api.counts(); n == 0; n, _ = api.counts() {
		if time.Now().After(deadline) {
			t.Fatal("issuer not called")
		}
		time.Sleep(5 * time.Millisecond)
	}
	start := time.Now()
	for i := 0; i < 100; i++ {
		_ = s.Status()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	_, e := s.Config(ctx)
	cancel()
	if !errors.Is(e, errRelayExpired) || time.Since(start) > time.Second {
		p2Result(t, "RELAY-NONBLOCKING", "FAIL", "caller blocked by issuer")
		t.Fatal("blocked", e, time.Since(start))
	}
	p2Result(t, "RELAY-NONBLOCKING", "PASS", "status_and_config_bounded_while_issuer_hangs")
}

// Registration's cloud step: ok when everything answers; "pending" within
// the budget when the issuer is down, slow, switched off or the pairing
// ended. The registration itself was committed before and is untouched.
func TestRelayPairCloudSetupNeverBlocksRegistration(t *testing.T) {
	d := recProfile()
	c := Credential{BoardID: recBoard}
	link := &fakeP5Link{statuses: []p5RelayStatusReply{{"none", ""}, {"ready", d.Session}}}
	var saved []relayGrant
	save := func(g relayGrant) error { saved = append(saved, g); return nil }
	if r := pairCloudSetup(context.Background(), c, d, link, &recoverAPI{exp: time.Now().Add(15 * time.Minute)}, save, time.Second); r != "ok" || len(saved) != 1 || len(link.provided) != 1 {
		t.Fatal("online pairing", r)
	}
	for name, api := range map[string]*recoverAPI{
		"offline":  {issueErr: errRelayIssueUnavailable},
		"disabled": {issueErr: errRelayIssueUnavailable},
		"revoked":  {issueErr: errRelayIssueRevoked},
		"hanging":  {hang: make(chan struct{})},
	} {
		saved = nil
		start := time.Now()
		r := pairCloudSetup(context.Background(), c, d, &fakeP5Link{statuses: []p5RelayStatusReply{{"none", ""}}}, api, save, 200*time.Millisecond)
		if r != "pending" || len(saved) != 0 || time.Since(start) > 2*time.Second {
			p2Result(t, "RELAY-PAIR-CLOUD-NONBLOCKING", "FAIL", name)
			t.Fatal(name, r, time.Since(start))
		}
		if api.hang != nil {
			close(api.hang)
		}
	}
	// No USB client (phone dropped right after the commit): pending.
	if r := pairCloudSetup(context.Background(), c, d, nil, &recoverAPI{}, save, time.Second); r != "pending" {
		t.Fatal("nil link", r)
	}
	p2Result(t, "RELAY-PAIR-CLOUD-NONBLOCKING", "PASS", "ok_online_pending_within_budget_offline_disabled_revoked_hanging")
}

// Issuer/network down during a USB game: an in-process TLS board API stands
// in for P5. While the relay upkeep is stuck on a hanging issuer, USB
// activation and the game's current-state polls keep answering promptly;
// once the issuer is back, the relay setup completes by itself.
func TestRelayIssuerDownDuringUSBGame(t *testing.T) {
	oldMin, oldMax := relayRecoverMin, relayRecoverMax
	relayRecoverMin, relayRecoverMax = 20*time.Millisecond, 100*time.Millisecond
	defer func() { relayRecoverMin, relayRecoverMax = oldMin, oldMax }()

	ip := "192.168.72.4"
	cert := privateBoardTLS(t, ip, false)
	sum := sha256.Sum256(cert.Certificate[0])
	cred := Credential{ip + ":28864", hex.EncodeToString(sum[:]), recBoard, strings.Repeat("b", 64), "class-1", "1반"}
	d := recProfile()
	d.Board = recBoard
	boot, request := strings.Repeat("c", 48), strings.Repeat("d", 48)
	var active atomic.Uint64
	var p5Ready atomic.Bool
	var p5Session atomic.Value
	p5Session.Store("")
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+cred.Token || r.Header.Get("X-Hoja-Board-ID") != cred.BoardID {
			http.Error(w, "denied", 403)
			return
		}
		switch r.URL.Path {
		case "/board/v1/transport/state":
			_ = json.NewEncoder(w).Encode(transportState{Boot: boot})
		case "/board/v1/transport/activate":
			active.Store(1)
			_ = json.NewEncoder(w).Encode(transportFence{1, "usb", boot, request})
		case "/board/v1/current":
			if active.Load() != 1 {
				http.Error(w, "fenced", 409)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"kind": "board-current-v1", "p5Boot": boot, "revision": 1, "expectedRevision": 1, "controlReady": true, "room": nil, "rooms": []any{}, "pending": []any{}})
		case "/board/v1/relay/status":
			st := "none"
			if p5Ready.Load() {
				st = "ready"
			}
			_ = json.NewEncoder(w).Encode(map[string]string{"relay": st, "session": p5Session.Load().(string)})
		case "/board/v1/relay/provision":
			var q p5RelayProvisionBody
			if json.NewDecoder(r.Body).Decode(&q) != nil || q.Ticket == "" || q.Session != d.Session || q.Key != d.Key {
				http.Error(w, "bad", 400)
				return
			}
			p5Session.Store(q.Session)
			p5Ready.Store(true)
			_ = json.NewEncoder(w).Encode(map[string]string{"relay": "pending"})
		default:
			http.NotFound(w, r)
		}
	}))
	srv.TLS = &tls.Config{Certificates: []tls.Certificate{cert}}
	srv.StartTLS()
	defer srv.Close()
	client, e := newBoardLinkClient(cred, &testBoardLink{server: srv.Listener.Addr().String()})
	if e != nil {
		t.Fatal(e)
	}
	defer client.Close()

	api := &recoverAPI{hang: make(chan struct{}), exp: time.Now().Add(15 * time.Minute)}
	s := newRelayManager(recBoard, d.Session, nil, api, func(relayGrant) error { return nil })
	ctx, cancel := context.WithCancel(context.Background())
	stopped := make(chan struct{})
	go func() {
		relayUpkeep(ctx, s, time.Hour, func(c context.Context) error { return ensureP5Relay(c, client, s, d, "", 5*time.Millisecond) })
		close(stopped)
	}()
	defer func() { cancel(); <-stopped }()
	deadline := time.Now().Add(3 * time.Second)
	for n, _ := api.counts(); n == 0; n, _ = api.counts() {
		if time.Now().After(deadline) {
			t.Fatal("upkeep did not reach the issuer")
		}
		time.Sleep(5 * time.Millisecond)
	}
	// The issuer hangs now. The USB game path: activate and poll.
	tr, e := client.activateUSB(context.Background(), boot, request, 0)
	if e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 20; i++ {
		op, stop := context.WithTimeout(context.Background(), time.Second)
		start := time.Now()
		_, e := tr.Current(op)
		stop()
		if e != nil || time.Since(start) > 900*time.Millisecond {
			p2Result(t, "RELAY-ISSUER-DOWN-USB-GAME", "FAIL", "usb call slowed or failed")
			t.Fatal("USB game call affected", i, e, time.Since(start))
		}
	}
	if s.Status().State == relayStateReady || p5Ready.Load() {
		t.Fatal("ready while issuer hangs")
	}
	// Network back: the next rounds (bounded backoff) finish the setup.
	api.mu.Lock()
	close(api.hang)
	api.hang = nil
	api.mu.Unlock()
	deadline = time.Now().Add(5 * time.Second)
	for !(s.Status().State == relayStateReady && p5Ready.Load()) {
		if time.Now().After(deadline) {
			t.Fatal("relay setup did not complete after the issuer came back", s.Status())
		}
		time.Sleep(10 * time.Millisecond)
	}
	p2Result(t, "RELAY-ISSUER-DOWN-USB-GAME", "PASS", "usb_activate_and_polls_prompt_while_issuer_hangs_then_auto_completes")
}
