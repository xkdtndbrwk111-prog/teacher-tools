package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

type deniedRefreshAPI struct{ *fakeP5API }

func (deniedRefreshAPI) Refresh(context.Context, p5RelayGrant) (p5RelayGrant, error) {
	return p5RelayGrant{}, errP5RelayDenied
}

type flakyRevokeAPI struct {
	*fakeP5API
	mu    sync.Mutex
	fails int
	calls int
}

func (f *flakyRevokeAPI) Revoke(ctx context.Context, g p5RelayGrant) error {
	f.mu.Lock()
	f.calls++
	fail := f.calls <= f.fails
	f.mu.Unlock()
	if fail {
		return errP5RelayUnavailable
	}
	return f.fakeP5API.Revoke(ctx, g)
}

type hangingClaimAPI struct {
	*fakeP5API
	release chan struct{}
}

func (h hangingClaimAPI) Claim(ctx context.Context, ticket, binding string) (p5RelayGrant, error) {
	select {
	case <-h.release:
	case <-ctx.Done():
	}
	return p5RelayGrant{}, errP5RelayUnavailable
}

// The provision state map is per process; tests start from a clean entry.
func p5ResetState(t *testing.T, id string) {
	reset := func() {
		p5ProvisionState.Lock()
		delete(p5ProvisionState.m, id)
		p5ProvisionState.Unlock()
	}
	reset()
	t.Cleanup(reset)
}

func p5StatusOf(s *boardService, id, token string) map[string]string {
	w := httptest.NewRecorder()
	s.relayStatusHandler(w, id, token)
	var v map[string]string
	_ = json.Unmarshal(w.Body.Bytes(), &v)
	return v
}

// P5's own cloud session refused: status says "lost" (the board then hands a
// fresh ticket over USB); a successful claim clears it.
func TestP5RelayLostReportedAndClearedByNewTicket(t *testing.T) {
	m, id, token := transportFixture(t)
	p5ResetState(t, id)
	file := filepath.Join(t.TempDir(), "p5-session.json")
	s := &boardService{m: m, cfg: boardConfig{Relay: &relayStandbyConfig{Mode: "private-realtime-v2", CredentialsFile: file}}}
	api := &fakeP5API{session: strings.Repeat("4", 48)}
	q := p5RelayProvision{p5TestEndpoint, p5TestKey, api.session, strings.Repeat("9", 64), strings.Repeat("e", 64)}
	if e := m.provisionRelay(context.Background(), api, file, id, token, q); e != nil {
		t.Fatal(e)
	}
	if v := p5StatusOf(s, id, token); v["relay"] != "ready" {
		t.Fatal("not ready", v)
	}
	g, _ := loadP5RelayGrant(file)
	g.AccessToken = p5JWT("sid-4444", time.Now().Add(time.Minute)) // due for refresh
	ts := &p5TokenSource{g: g, api: deniedRefreshAPI{api}, now: time.Now}
	if _, e := ts.Config(context.Background()); e == nil {
		t.Fatal("refused session served")
	}
	if v := p5StatusOf(s, id, token); v["relay"] != "lost" || v["session"] != q.Session {
		t.Fatal("lost not reported", v)
	}
	q.Ticket = strings.Repeat("f", 64)
	if e := m.provisionRelay(context.Background(), api, file, id, token, q); e != nil {
		t.Fatal(e)
	}
	if v := p5StatusOf(s, id, token); v["relay"] != "ready" {
		t.Fatal("lost not cleared by a new ticket", v)
	}
	t.Log("HOJA_RESULT P5-RELAY-LOST PASS refused_session_reported_lost_cleared_by_ticket")
}

// Teacher unregisters / replaces the board on the phone: P5 removes that
// board's relay files at once and revokes its cloud pairing (tombstone).
// Offline: retried with backoff until the issuer confirms; also after a
// restart. Another board's relay is untouched.
func TestP5RelayRevokeBoardEndsItsCloudPairing(t *testing.T) {
	oldMin, oldMax := p5RevokeMin, p5RevokeMax
	p5RevokeMin, p5RevokeMax = 10*time.Millisecond, 40*time.Millisecond
	defer func() { p5RevokeMin, p5RevokeMax = oldMin, oldMax }()
	m, id, token := transportFixture(t)
	p5ResetState(t, id)
	dir := t.TempDir()
	file := filepath.Join(dir, "p5-session.json")
	base := &fakeP5API{session: strings.Repeat("3", 48)}
	api := &flakyRevokeAPI{fakeP5API: base, fails: 3}
	q := p5RelayProvision{p5TestEndpoint, p5TestKey, base.session, strings.Repeat("9", 64), strings.Repeat("e", 64)}
	if e := m.provisionRelay(context.Background(), base, file, id, token, q); e != nil {
		t.Fatal(e)
	}
	old := p5RelayAPIFor
	p5RelayAPIFor = func(string, string) p5RelayAPI { return api }
	defer func() { p5RelayAPIFor = old }()
	m.usbStandby = &relayStandby{cfg: relayStandbyConfig{Mode: "private-realtime-v2", CredentialsFile: file}}
	defer func() { m.usbStandby = nil }()

	// Another board's ID: nothing happens.
	endP5RelayForBoard(file, strings.Repeat("e", 48), p5RelayAPIFor)
	if _, ok := loadP5RelayGrant(file); !ok {
		t.Fatal("other board's revoke removed this relay")
	}
	if e := m.revokeBoard(id); e != nil {
		t.Fatal(e)
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		base.mu.Lock()
		n := len(base.revoked)
		base.mu.Unlock()
		if n == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("cloud revoke not retried to success")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if base.revoked[0] != q.Session {
		t.Fatal("revoked another session")
	}
	for _, f := range []string{file, filepath.Join(dir, p5RelayAuthFile)} {
		if _, e := os.Lstat(f); !os.IsNotExist(e) {
			t.Fatal("relay file left after revoke", f)
		}
	}
	for time.Now().Before(deadline) {
		if _, e := os.Lstat(p5RevokePath(file)); os.IsNotExist(e) {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if _, e := os.Lstat(p5RevokePath(file)); !os.IsNotExist(e) {
		t.Fatal("pending revoke not cleared")
	}

	// Pending revoke left by a restart is resumed.
	g := p5RelayGrant{1, p5TestEndpoint, p5TestKey, strings.Repeat("2", 48), "p5", p5JWT("sid-2222", time.Now().Add(15*time.Minute)), "refresh-0002", time.Now().Add(24 * time.Hour).Unix(), time.Now().Unix()}
	b, _ := json.Marshal(g)
	if e := p5WriteOwnerOnly(p5RevokePath(file), b); e != nil {
		t.Fatal(e)
	}
	resumeP5RelayRevoke(file)
	deadline = time.Now().Add(5 * time.Second)
	for {
		base.mu.Lock()
		n := len(base.revoked)
		base.mu.Unlock()
		if n == 2 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("pending revoke not resumed")
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Log("HOJA_RESULT P5-RELAY-REVOKE-ON-UNREGISTER PASS files_removed_cloud_revoke_retried_and_resumed")
}

// Cloud claim hanging (internet down on the phone): the USB provision call
// answers at once, board USB auth keeps working, status reports "retry"
// once the claim gives up.
func TestP5ProvisionWithIssuerDownNeverBlocksUSB(t *testing.T) {
	m, id, token := transportFixture(t)
	p5ResetState(t, id)
	file := filepath.Join(t.TempDir(), "p5-session.json")
	s := &boardService{m: m, cfg: boardConfig{Relay: &relayStandbyConfig{Mode: "private-realtime-v2", CredentialsFile: file}}}
	h := hangingClaimAPI{&fakeP5API{session: strings.Repeat("1", 48)}, make(chan struct{})}
	old := p5RelayAPIFor
	p5RelayAPIFor = func(string, string) p5RelayAPI { return h }
	defer func() { p5RelayAPIFor = old }()
	body, _ := json.Marshal(p5RelayProvision{p5TestEndpoint, p5TestKey, strings.Repeat("1", 48), strings.Repeat("9", 64), strings.Repeat("e", 64)})
	req := httptest.NewRequest("POST", "/board/v1/relay/provision", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	start := time.Now()
	s.relayProvisionHandler(w, req, id, token)
	if w.Code != 200 || time.Since(start) > 500*time.Millisecond {
		t.Fatal("provision blocked on the cloud", w.Code, time.Since(start))
	}
	for i := 0; i < 20; i++ {
		t0 := time.Now()
		if _, e := m.boardTransportState(id, token); e != nil || time.Since(t0) > 200*time.Millisecond {
			t.Fatal("USB board auth affected while the claim hangs", e)
		}
		if v := p5StatusOf(s, id, token); v["relay"] != "pending" {
			t.Fatal("status while claiming", v)
		}
	}
	close(h.release)
	deadline := time.Now().Add(3 * time.Second)
	for p5StatusOf(s, id, token)["relay"] != "retry" {
		if time.Now().After(deadline) {
			t.Fatal("offline claim not reported as retry")
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Log("HOJA_RESULT P5-RELAY-ISSUER-DOWN-USB PASS provision_async_usb_auth_unaffected_retry_reported")
}
