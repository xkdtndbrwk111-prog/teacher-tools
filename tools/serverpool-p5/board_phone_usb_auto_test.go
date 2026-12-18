package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// Phone USB debugging auto-management state: phone -> P5 admin, P5 -> board /current.
// Display only: it must not move the fence or start the relay receiver.
func TestPhoneUSBAutoStateReachesBoard(t *testing.T) {
	m, id, token, s, opened, _ := standbyFixture(t, nil)
	m.cfg.AdminToken = strings.Repeat("f", 48)
	admin := m.handler()
	post := func(body string) int {
		r := httptest.NewRequest("POST", "/v1/usb-auto", strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Authorization", "Bearer "+m.cfg.AdminToken)
		w := httptest.NewRecorder()
		admin.ServeHTTP(w, r)
		return w.Code
	}
	if s.autoState() != "unknown" {
		t.Fatal("initial state")
	}
	for _, bad := range []string{`{"state":"on","x":1}`, `{}`, `{"state":"on","state":"ready"}`} {
		if c := post(bad); c != 400 {
			t.Fatal("accepted", bad, c)
		}
	}
	if c := post(`{"state":"granted"}`); c != 409 {
		t.Fatal("unknown state accepted", c)
	}
	r := httptest.NewRequest("POST", "/v1/usb-auto", strings.NewReader(`{"state":"on"}`))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	admin.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatal("unauthenticated report", w.Code)
	}
	for _, st := range []string{"not-ready", "adopted", "ready", "on", "paused", "manual-off"} {
		if c := post(`{"state":"` + st + `"}`); c != 200 || s.autoState() != st || s.status().PhoneUSBAuto != st {
			t.Fatal("state", st, c)
		}
	}
	if s.cloudFence() || opened.Load() != 0 {
		t.Fatal("display state moved fence or receiver")
	}
	// Board sees it on the existing /current poll.
	b := &boardService{m: m, cfg: boardConfig{Bind: "192.168.1.2:28864"}, clients: make(chan struct{}, 4)}
	lan := httptest.NewTLSServer(b.handler())
	defer lan.Close()
	current := func() map[string]any {
		q, _ := http.NewRequest("GET", lan.URL+"/board/v1/current", nil)
		q.Host = b.cfg.Bind
		q.Header.Set("Authorization", "Bearer "+token)
		q.Header.Set("X-Hoja-Board-ID", id)
		res, e := lan.Client().Do(q)
		if e != nil {
			t.Fatal(e)
		}
		defer res.Body.Close()
		raw, _ := io.ReadAll(res.Body)
		if res.StatusCode != 200 {
			t.Fatal("current", res.StatusCode, string(raw))
		}
		var v map[string]any
		_ = json.Unmarshal(raw, &v)
		return v
	}
	if v := current(); v["phoneUsbAuto"] != "manual-off" {
		t.Fatal("board projection", v["phoneUsbAuto"])
	}
	s.mu.Lock()
	s.autoAt = s.autoAt.Add(-16 * time.Second) // no clock swap: the standby loop reads s.now concurrently
	s.mu.Unlock()
	if v := current(); v["phoneUsbAuto"] != "unknown" {
		t.Fatal("stale phone state not reported as unknown", v["phoneUsbAuto"])
	}
}
