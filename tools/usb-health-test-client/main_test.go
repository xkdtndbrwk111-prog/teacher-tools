package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// fake P5 USB board listener: only the routes the client may use.
func fakeP5(t *testing.T, approvedAfter int32) (*httptest.Server, target, *atomic.Int32, *atomic.Int32) {
	host := "192.168.77.5:28864"
	claims, states := new(atomic.Int32), new(atomic.Int32)
	board := ""
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != host {
			http.Error(w, "forbidden", 403)
			return
		}
		switch r.Method + " " + r.URL.Path {
		case "POST /board/v1/pair/request":
			var q map[string]string
			_ = json.NewDecoder(r.Body).Decode(&q)
			board = q["boardId"]
			if q["code"] != "12345678" || len(board) != 48 {
				http.Error(w, "no", 403)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]string{"requestId": strings.Repeat("a", 48), "claim": strings.Repeat("b", 64)})
		case "POST /board/v1/pair/claim":
			if claims.Add(1) <= approvedAfter {
				http.Error(w, "pairing unavailable", 403)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]string{"token": strings.Repeat("c", 64), "boardId": board})
		case "GET /board/v1/transport/state":
			if r.Header.Get("Authorization") != "Bearer "+strings.Repeat("c", 64) {
				http.Error(w, "forbidden", 403)
				return
			}
			states.Add(1)
			_ = json.NewEncoder(w).Encode(map[string]any{"p5Boot": strings.Repeat("d", 48), "fence": map[string]any{"epoch": 1, "path": "usb"}})
		case "POST /board/v1/transport/activate":
			var q map[string]any
			_ = json.NewDecoder(r.Body).Decode(&q)
			id, _ := q["requestId"].(string)
			if r.Header.Get("Authorization") != "Bearer "+strings.Repeat("c", 64) || q["p5Boot"] != strings.Repeat("d", 48) || q["expectedEpoch"] != float64(1) || len(id) != 48 || len(q) != 3 {
				http.Error(w, "transition denied", 409)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"epoch": 2, "path": "usb", "boot": strings.Repeat("d", 48), "requestId": id})
		default:
			t.Errorf("client used a forbidden route: %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	sum := sha256.Sum256(srv.Certificate().Raw)
	tg := target{Forward: strings.TrimPrefix(srv.URL, "https://"), Host: host, Pin: hex.EncodeToString(sum[:])}
	return srv, tg, claims, states
}

func TestTargetValidation(t *testing.T) {
	good := target{"127.0.0.1:41000", "192.168.0.10:28864", strings.Repeat("a", 64)}
	if good.validate() != nil {
		t.Fatal("good target rejected")
	}
	for _, b := range []target{
		{"0.0.0.0:41000", good.Host, good.Pin},
		{"192.168.0.2:41000", good.Host, good.Pin},
		{good.Forward, "8.8.8.8:28864", good.Pin},
		{good.Forward, "192.168.0.10:28866", good.Pin},
		{good.Forward, good.Host, "ABC"},
	} {
		if b.validate() == nil {
			t.Fatal("accepted", b)
		}
	}
}

func TestPairHealthAndPause(t *testing.T) {
	srv, tg, claims, states := fakeP5(t, 1)
	defer srv.Close()
	out := filepath.Join(t.TempDir(), "creds.json")
	var log bytes.Buffer
	if e := pair(tg, "12345678", out, 10*time.Second, &log); e != nil {
		t.Fatal(e, log.String())
	}
	if claims.Load() != 2 {
		t.Fatal("expected one unapproved claim then success", claims.Load())
	}
	st, _ := os.Stat(out)
	if st.Mode().Perm() != 0600 {
		t.Fatal("credentials not 0600")
	}
	if e := pair(tg, "12345678", out, time.Second, &log); e == nil {
		t.Fatal("overwrote credentials")
	}
	c, e := loadCreds(out)
	if e != nil {
		t.Fatal(e)
	}
	var buf bytes.Buffer
	// 50 ms interval, 1 s run, silent from 300 ms for 400 ms.
	if e := health(context.Background(), c, healthPlan{50 * time.Millisecond, time.Second, 300 * time.Millisecond, 400 * time.Millisecond}, &buf); e != nil {
		t.Fatal(e)
	}
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	paused, ok := 0, 0
	for _, l := range lines {
		var r record
		if json.Unmarshal([]byte(l), &r) != nil {
			t.Fatal(l)
		}
		if r.Phase == "paused" {
			paused++
		} else if r.Status == 200 && r.Path == "usb" && r.Epoch == 1 {
			ok++
		}
	}
	if paused != 1 || ok < 8 || ok > 14 || int(states.Load()) != ok {
		t.Fatal("unexpected schedule", paused, ok, states.Load())
	}
}

func TestPinMismatchSendsNothing(t *testing.T) {
	srv, tg, _, states := fakeP5(t, 0)
	defer srv.Close()
	tg.Pin = strings.Repeat("0", 64)
	c := creds{tg, strings.Repeat("e", 48), strings.Repeat("c", 64)}
	r := checkOnce(c, c.client(), 1)
	if r.Error == "" || states.Load() != 0 {
		t.Fatal("pin mismatch accepted", r)
	}
}

func TestPlanBounds(t *testing.T) {
	for _, p := range []healthPlan{{100 * time.Millisecond, time.Minute, 0, 0}, {2 * time.Second, 0, 0, 0}, {2 * time.Second, time.Minute, time.Second, 0}} {
		if p.validate() == nil {
			t.Fatal("accepted", p)
		}
	}
	if (healthPlan{2 * time.Second, time.Minute, 20 * time.Second, 12 * time.Second}).validate() != nil {
		t.Fatal("trial plan rejected")
	}
}

func TestActivateCAS(t *testing.T) {
	srv, tg, _, states := fakeP5(t, 0)
	defer srv.Close()
	c := creds{target: tg, BoardID: strings.Repeat("e", 48), Token: strings.Repeat("c", 64)}
	var out bytes.Buffer
	if e := activate(c, c.client(), &out); e != nil {
		t.Fatal(e, out.String())
	}
	if states.Load() != 1 || !strings.Contains(out.String(), `"fenceEpoch":2`) {
		t.Fatal(out.String())
	}
	c.Token = strings.Repeat("f", 64)
	if e := activate(c, c.client(), &out); e == nil {
		t.Fatal("bad token accepted")
	}
}
