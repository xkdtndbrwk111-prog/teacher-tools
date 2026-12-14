package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// countingReceiver records relay connections; fail makes Run return at once.
type countingReceiver struct {
	opened, closed *atomic.Int64
	fail           bool
}

func (r countingReceiver) Run(ctx context.Context) error {
	r.opened.Add(1)
	defer r.closed.Add(1)
	if r.fail {
		return errors.New("relay unavailable")
	}
	<-ctx.Done()
	return nil
}

func standbyFixture(t *testing.T, fail *atomic.Bool) (*Main, string, string, *relayStandby, *atomic.Int64, *atomic.Int64) {
	t.Helper()
	m, id, token := transportFixture(t)
	opened, closed := new(atomic.Int64), new(atomic.Int64)
	s, e := newRelayStandby(m, true, &relayStandbyConfig{Mode: "probe"})
	if e != nil {
		t.Fatal(e)
	}
	s.factory = func(*Main, relayStandbyConfig) (relayReceiver, error) {
		return countingReceiver{opened, closed, fail != nil && fail.Load()}, nil
	}
	s.minGap, s.maxGap = 20*time.Millisecond, 80*time.Millisecond
	m.usbStandby = s
	s.start()
	t.Cleanup(s.close)
	return m, id, token, s, opened, closed
}

func eventually(t *testing.T, what string, f func() bool) {
	t.Helper()
	for end := time.Now().Add(3 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		if f() {
			return
		}
	}
	t.Fatal("timeout waiting for " + what)
}

func steady(t *testing.T, what string, f func() bool) {
	t.Helper()
	for end := time.Now().Add(150 * time.Millisecond); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		if !f() {
			t.Fatal(what)
		}
	}
}

func TestStandbyNoRelayWhileUSBStable(t *testing.T) {
	m, id, token, s, opened, _ := standbyFixture(t, nil)
	steady(t, "relay opened before any link report", func() bool { return opened.Load() == 0 })
	if e := s.report(usbLinkPresent, 1); e != nil {
		t.Fatal(e)
	}
	if _, e := m.activateBoardTransport(id, token, m.boardBoot, "usb", strings.Repeat("1", 48), 0); e != nil {
		t.Fatal(e)
	}
	steady(t, "relay opened while USB stable", func() bool { return opened.Load() == 0 && !s.status().Receiving })
}

func TestStandbyFailoverAndFailback(t *testing.T) {
	m, id, token, s, opened, closed := standbyFixture(t, nil)
	boot := m.boardBoot
	if _, e := m.activateBoardTransport(id, token, boot, "usb", strings.Repeat("1", 48), 0); e != nil {
		t.Fatal(e)
	}
	_ = s.report(usbLinkPresent, 1)
	// Cable pulled: receiver starts at once, before any board request.
	_ = s.report(usbLinkLost, 2)
	eventually(t, "receiver start on USB loss", func() bool { return opened.Load() == 1 && s.status().Receiving })
	if v := s.status(); v.LastStartMs < 0 || v.Starts != 1 {
		t.Fatal(v)
	}
	// Board moves to the relay.
	if _, e := m.activateBoardTransport(id, token, boot, "supabase", strings.Repeat("2", 48), 1); e != nil {
		t.Fatal(e)
	}
	// Cable back: the board is still on the relay, so keep receiving.
	_ = s.report(usbLinkPresent, 3)
	steady(t, "receiver stopped while board fence still on relay", func() bool { return s.status().Receiving && closed.Load() == 0 })
	// Board re-activates USB: receiver stops, no new connections.
	if _, e := m.activateBoardTransport(id, token, boot, "usb", strings.Repeat("3", 48), 2); e != nil {
		t.Fatal(e)
	}
	eventually(t, "receiver stop after USB fence", func() bool { return closed.Load() == 1 && !s.status().Receiving })
	steady(t, "relay reopened after failback", func() bool { return opened.Load() == 1 })
	if v := s.status(); v.Starts != 1 || v.Stops != 1 || v.CloudFence {
		t.Fatal(v)
	}
}

func TestStandbyBriefUnplugWithoutBoardSwitch(t *testing.T) {
	m, id, token, s, opened, closed := standbyFixture(t, nil)
	if _, e := m.activateBoardTransport(id, token, m.boardBoot, "usb", strings.Repeat("1", 48), 0); e != nil {
		t.Fatal(e)
	}
	_ = s.report(usbLinkLost, 1)
	eventually(t, "start", func() bool { return opened.Load() == 1 })
	// Board never switched; fence stayed usb. Link back: stop right away.
	_ = s.report(usbLinkPresent, 2)
	eventually(t, "stop", func() bool { return closed.Load() == 1 && !s.status().Receiving })
}

func TestStandbyRejectsStaleOrInvalidReports(t *testing.T) {
	_, _, _, s, opened, _ := standbyFixture(t, nil)
	if s.report(usbLinkLost, 5) != nil {
		t.Fatal("valid report rejected")
	}
	eventually(t, "start", func() bool { return opened.Load() == 1 })
	for _, c := range []struct {
		state string
		seq   uint64
	}{{usbLinkPresent, 5}, {usbLinkPresent, 4}, {usbLinkPresent, 0}, {"usb", 9}, {usbLinkUnknown, 9}, {"", 9}} {
		if s.report(c.state, c.seq) == nil {
			t.Fatal("accepted", c)
		}
	}
	if v := s.status(); v.USBLink != usbLinkLost || v.Seq != 5 || !v.Receiving {
		t.Fatal("stale report changed state", v)
	}
}

func TestStandbyRestartsWithBackoffOnRelayFailure(t *testing.T) {
	fail := new(atomic.Bool)
	fail.Store(true)
	_, _, _, s, opened, _ := standbyFixture(t, fail)
	_ = s.report(usbLinkLost, 1)
	time.Sleep(300 * time.Millisecond)
	// 20,40,80,80 ms backoff: a handful of attempts, never a tight loop.
	if n := opened.Load(); n < 2 || n > 8 {
		t.Fatal("unexpected attempt count", n)
	}
	fail.Store(false)
	eventually(t, "recovered receiver", func() bool { return s.status().Receiving })
	_ = s.report(usbLinkPresent, 2)
	eventually(t, "stopped", func() bool { return !s.status().Receiving })
	if s.status().Failures == 0 {
		t.Fatal("failures not counted")
	}
}

func TestStandbyRequiresDualAndKnownMode(t *testing.T) {
	m, _, _ := transportFixture(t)
	if s, e := newRelayStandby(m, false, &relayStandbyConfig{Mode: "probe"}); e == nil || s != nil {
		t.Fatal("standby without dual transport")
	}
	if _, e := newRelayStandby(m, true, &relayStandbyConfig{Mode: "public-broadcast"}); e == nil {
		t.Fatal("unknown relay mode accepted")
	}
	if s, e := newRelayStandby(m, true, nil); e != nil || s != nil {
		t.Fatal("absent relay config must stay disabled")
	}
	var nilStandby *relayStandby
	nilStandby.poke()
	if nilStandby.report(usbLinkLost, 1) == nil {
		t.Fatal("disabled standby accepted report")
	}
}

func TestStandbyAdminRoute(t *testing.T) {
	m, _, _, s, opened, _ := standbyFixture(t, nil)
	m.cfg.AdminToken = strings.Repeat("f", 48)
	h := m.handler()
	call := func(method, body, auth string) int {
		r := httptest.NewRequest(method, "/v1/usb-link", strings.NewReader(body))
		if body != "" {
			r.Header.Set("Content-Type", "application/json")
		}
		if auth != "" {
			r.Header.Set("Authorization", "Bearer "+auth)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	if c := call("POST", `{"state":"lost","seq":1}`, ""); c != http.StatusForbidden {
		t.Fatal("unauthenticated report", c)
	}
	steady(t, "unauthenticated report started relay", func() bool { return opened.Load() == 0 })
	for _, bad := range []string{`{"state":"lost"}`, `{"state":"lost","seq":1,"path":"supabase"}`, `{"state":"lost","seq":null}`, `{"state":"lost","seq":1,"seq":2}`} {
		if c := call("POST", bad, m.cfg.AdminToken); c != 400 {
			t.Fatal("accepted", bad, c)
		}
	}
	if c := call("POST", `{"state":"lost","seq":1}`, m.cfg.AdminToken); c != 200 {
		t.Fatal(c)
	}
	if c := call("POST", `{"state":"present","seq":1}`, m.cfg.AdminToken); c != 409 {
		t.Fatal("replayed seq", c)
	}
	if c := call("GET", "", m.cfg.AdminToken); c != 200 {
		t.Fatal(c)
	}
	eventually(t, "receiver via admin", func() bool { return s.status().Receiving })
	m.usbStandby = nil
	if c := call("GET", "", m.cfg.AdminToken); c != 409 {
		t.Fatal("disabled standby route", c)
	}
}

func TestStandbyLinkReportCannotMoveFence(t *testing.T) {
	m, id, token, s, _, _ := standbyFixture(t, nil)
	if _, e := m.activateBoardTransport(id, token, m.boardBoot, "usb", strings.Repeat("1", 48), 0); e != nil {
		t.Fatal(e)
	}
	_ = s.report(usbLinkLost, 1)
	eventually(t, "start", func() bool { return s.status().Receiving })
	f, e := m.boardTransportState(id, token)
	if e != nil || f.Path != "usb" || f.Epoch != 1 {
		t.Fatal("link report changed fence", f, e)
	}
}

func TestBoardConfigRelayField(t *testing.T) {
	base := `"bind":"192.168.1.2:28864","cert":"c","key":"k"`
	ok := `{` + base + `,"usbLoopback":true,"dualTransport":true,"relay":{"mode":"probe"}}`
	c, e := decodeBoardConfig([]byte(ok))
	if e != nil || c.Relay == nil || c.Relay.Mode != "probe" {
		t.Fatal(c, e)
	}
	for _, bad := range []string{
		`{` + base + `,"relay":{"mode":"probe"}}`,
		`{` + base + `,"usbLoopback":true,"dualTransport":true,"relay":{"mode":"probe","url":"x"}}`,
		`{` + base + `,"usbLoopback":true,"dualTransport":true,"relayx":{}}`,
	} {
		if _, e := decodeBoardConfig([]byte(bad)); e == nil {
			t.Fatal("accepted", bad)
		}
	}
	if c, e := decodeBoardConfig([]byte(`{` + base + `}`)); e != nil || c.Relay != nil {
		t.Fatal("legacy config changed", e)
	}
}
