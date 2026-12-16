// usb-health-test-client: TEST ONLY, NOT RELEASE, NOT the HOJA board.
//
// Stands in for the native board's 2 s USB health request so the P5
// "usbSilenceMs" (8 s) cold-standby trigger can be tested on a phone before
// GPT's automatic transition manager exists. It is deliberately separate
// from that manager and can do only three things over the existing P5 USB
// board listener (phone 127.0.0.1:28866, reached through an ADB forward that
// the device owner creates):
//
//	pair    POST /board/v1/pair/request + /board/v1/pair/claim (teacher approves on the phone)
//	health  GET  /board/v1/transport/state every -interval, optionally pausing
//	once    one GET /board/v1/transport/state
//	activate one GET transport/state, then one POST /board/v1/transport/activate
//	         (CAS on the current epoch; P5 derives path "usb" from the listener).
//	         Added 2026-12-16 for the Mac USB auto-lab run: P5 records
//	         USB session evidence only under a current "usb" fence.
//
// It never calls rooms, receipts, results or the admin API, never touches
// Supabase, and never runs adb itself.
package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"regexp"
	"strings"
	"time"
)

type target struct {
	Forward string `json:"forward"` // local end of the ADB forward, 127.0.0.1:<port>
	Host    string `json:"host"`    // logical P5 board endpoint <wifi-ip>:28864 (Host header + cert IP SAN)
	Pin     string `json:"pin"`     // SHA-256 of the P5 certificate DER, hex
}

type creds struct {
	target
	BoardID string `json:"boardId"`
	Token   string `json:"token"`
}

var (
	hex48re = regexp.MustCompile(`^[a-f0-9]{48}$`)
	hex64re = regexp.MustCompile(`^[a-f0-9]{64}$`)
	code8re = regexp.MustCompile(`^[0-9]{8}$`)
)

func (t target) validate() error {
	fh, _, e := net.SplitHostPort(t.Forward)
	if e != nil || fh != "127.0.0.1" {
		return errors.New("-forward must be 127.0.0.1:<port> (the ADB forward)")
	}
	lh, lp, e := net.SplitHostPort(t.Host)
	ip := net.ParseIP(lh)
	if e != nil || ip == nil || ip.To4() == nil || !ip.IsPrivate() || lp != "28864" {
		return errors.New("-host must be the phone's private Wi-Fi IPv4 with port 28864")
	}
	if !hex64re.MatchString(t.Pin) {
		return errors.New("-pin must be 64 lowercase hex (certificate SHA-256)")
	}
	return nil
}

// client dials only the forward, presents the logical host, and trusts only the pinned certificate.
func (t target) client() *http.Client {
	ip, _, _ := net.SplitHostPort(t.Host)
	want, _ := hex.DecodeString(t.Pin)
	tr := &http.Transport{
		Proxy: nil,
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			return (&net.Dialer{Timeout: 3 * time.Second}).DialContext(ctx, "tcp4", t.Forward)
		},
		TLSClientConfig: &tls.Config{
			MinVersion:         tls.VersionTLS12,
			ServerName:         ip,
			InsecureSkipVerify: true, // replaced by the exact pin check below
			VerifyPeerCertificate: func(raw [][]byte, _ [][]*x509.Certificate) error {
				if len(raw) == 0 {
					return errors.New("no certificate")
				}
				sum := sha256.Sum256(raw[0])
				if subtle.ConstantTimeCompare(sum[:], want) != 1 {
					return errors.New("certificate pin mismatch")
				}
				return nil
			},
		},
		DisableKeepAlives:     true, // one request per check, like a fresh health probe
		TLSHandshakeTimeout:   3 * time.Second,
		ResponseHeaderTimeout: 3 * time.Second,
	}
	return &http.Client{Transport: tr, Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

func (t target) do(c *http.Client, method, path string, body any, id, token string) (int, []byte, error) {
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, e := http.NewRequest(method, "https://"+t.Host+path, rd)
	if e != nil {
		return 0, nil, e
	}
	req.Host = t.Host
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("X-Hoja-Board-ID", id)
	}
	resp, e := c.Do(req)
	if e != nil {
		return 0, nil, e
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 16384))
	return resp.StatusCode, b, nil
}

func randomHex(n int) string {
	b := make([]byte, n)
	if _, e := rand.Read(b); e != nil {
		panic(e)
	}
	return hex.EncodeToString(b)
}

func pair(t target, code, out string, wait time.Duration, stdout io.Writer) error {
	if !code8re.MatchString(code) {
		return errors.New("-code must be the 8-digit code shown on the phone")
	}
	if _, e := os.Stat(out); e == nil {
		return errors.New("-out exists; refusing to overwrite credentials")
	}
	c := t.client()
	board := randomHex(24)
	st, b, e := t.do(c, "POST", "/board/v1/pair/request", map[string]string{"code": code, "boardId": board}, "", "")
	if e != nil || st != 200 {
		return fmt.Errorf("pair request failed (status %d): %v", st, e)
	}
	var r struct {
		RequestID string `json:"requestId"`
		Claim     string `json:"claim"`
	}
	if json.Unmarshal(b, &r) != nil || !hex48re.MatchString(r.RequestID) || !hex64re.MatchString(r.Claim) {
		return errors.New("unexpected pair request reply")
	}
	fmt.Fprintf(stdout, "Requested. On the phone: 교실 서버 관리 → 연결 요청 확인·승인. Board ID ends with %s\n", board[42:])
	deadline := time.Now().Add(wait)
	for time.Now().Before(deadline) {
		time.Sleep(2 * time.Second)
		st, b, e = t.do(c, "POST", "/board/v1/pair/claim", map[string]string{"requestId": r.RequestID, "claim": r.Claim}, "", "")
		if e != nil || st != 200 {
			continue // not approved yet
		}
		var cl struct {
			Token   string `json:"token"`
			BoardID string `json:"boardId"`
		}
		if json.Unmarshal(b, &cl) != nil || cl.BoardID != board || !hex64re.MatchString(cl.Token) {
			return errors.New("unexpected claim reply")
		}
		raw, _ := json.MarshalIndent(creds{t, board, cl.Token}, "", " ")
		if e := os.WriteFile(out, raw, 0600); e != nil {
			return e
		}
		fmt.Fprintf(stdout, "Paired. Credentials saved to %s (synthetic test board only; delete after the trial).\n", out)
		return nil
	}
	return errors.New("not approved within the wait time")
}

func loadCreds(path string) (creds, error) {
	var c creds
	st, e := os.Stat(path)
	if e != nil || !st.Mode().IsRegular() || st.Size() > 8192 {
		return c, errors.New("credentials file unavailable")
	}
	raw, e := os.ReadFile(path)
	if e != nil || json.Unmarshal(raw, &c) != nil || !hex48re.MatchString(c.BoardID) || !hex64re.MatchString(c.Token) {
		return c, errors.New("invalid credentials file")
	}
	return c, c.validate()
}

// One JSON line per health check: what the device owner records.
type record struct {
	Time      string `json:"time"`
	Seq       int    `json:"seq"`
	Phase     string `json:"phase"` // "sending" or "paused"
	Status    int    `json:"status,omitempty"`
	LatencyMs int64  `json:"latencyMs,omitempty"`
	Path      string `json:"fencePath,omitempty"`
	Epoch     uint64 `json:"fenceEpoch,omitempty"`
	BootMatch *bool  `json:"fenceBootMatchesP5,omitempty"` // fence boot == current P5 boot (values not printed)
	Error     string `json:"error,omitempty"`
}

func checkOnce(c creds, hc *http.Client, seq int) record {
	r := record{Time: time.Now().Format(time.RFC3339Nano), Seq: seq, Phase: "sending"}
	start := time.Now()
	st, b, e := c.do(hc, "GET", "/board/v1/transport/state", nil, c.BoardID, c.Token)
	r.LatencyMs = time.Since(start).Milliseconds()
	r.Status = st
	if e != nil {
		r.Error = "transport: " + shortErr(e)
		return r
	}
	var v struct {
		Boot  string `json:"p5Boot"`
		Fence struct {
			Epoch uint64 `json:"epoch"`
			Path  string `json:"path"`
			Boot  string `json:"boot"`
		} `json:"fence"`
	}
	if st == 200 && json.Unmarshal(b, &v) == nil {
		r.Path, r.Epoch = v.Fence.Path, v.Fence.Epoch
		m := v.Boot != "" && v.Boot == v.Fence.Boot
		r.BootMatch = &m
	} else if st != 200 {
		r.Error = "http " + http.StatusText(st)
	}
	return r
}

// activate moves this board's fence to the USB path with a compare-and-swap
// on the epoch just read. One attempt, no retry; prints one JSON line.
func activate(c creds, hc *http.Client, out io.Writer) error {
	st, b, e := c.do(hc, "GET", "/board/v1/transport/state", nil, c.BoardID, c.Token)
	if e != nil || st != 200 {
		return fmt.Errorf("transport/state failed (status %d)", st)
	}
	var v struct {
		Boot  string `json:"p5Boot"`
		Fence struct {
			Epoch uint64 `json:"epoch"`
			Path  string `json:"path"`
		} `json:"fence"`
	}
	if json.Unmarshal(b, &v) != nil || !hex48re.MatchString(v.Boot) {
		return errors.New("invalid transport/state reply")
	}
	body := map[string]any{"p5Boot": v.Boot, "requestId": randomHex(24), "expectedEpoch": v.Fence.Epoch}
	st, b, e = c.do(hc, "POST", "/board/v1/transport/activate", body, c.BoardID, c.Token)
	if e != nil {
		return errors.New("activate transport: " + shortErr(e))
	}
	var f struct {
		Epoch uint64 `json:"epoch"`
		Path  string `json:"path"`
	}
	_ = json.Unmarshal(b, &f)
	_ = json.NewEncoder(out).Encode(map[string]any{"time": time.Now().Format(time.RFC3339Nano), "status": st, "prevEpoch": v.Fence.Epoch, "prevPath": v.Fence.Path, "fenceEpoch": f.Epoch, "fencePath": f.Path})
	if st != 200 || f.Path != "usb" || f.Epoch != v.Fence.Epoch+1 {
		return fmt.Errorf("activate denied (status %d)", st)
	}
	return nil
}

func shortErr(e error) string {
	s := e.Error()
	if i := strings.LastIndex(s, ": "); i >= 0 {
		s = s[i+2:]
	}
	return s
}

type healthPlan struct {
	interval, duration, pauseAfter, pauseFor time.Duration
}

func (p healthPlan) validate() error {
	if p.interval < 500*time.Millisecond || p.interval > time.Minute || p.duration <= 0 || p.duration > 4*time.Hour || p.pauseAfter < 0 || p.pauseFor < 0 || (p.pauseFor > 0) != (p.pauseAfter > 0) {
		return errors.New("invalid -interval/-duration/-pause-after/-pause-for")
	}
	return nil
}

func health(ctx context.Context, c creds, p healthPlan, out io.Writer) error {
	hc := c.client()
	enc := json.NewEncoder(out)
	start := time.Now()
	tick := time.NewTicker(p.interval)
	defer tick.Stop()
	seq := 0
	pausedNoted := false
	for {
		elapsed := time.Since(start)
		if elapsed >= p.duration {
			return nil
		}
		paused := p.pauseFor > 0 && elapsed >= p.pauseAfter && elapsed < p.pauseAfter+p.pauseFor
		if paused {
			if !pausedNoted {
				_ = enc.Encode(record{Time: time.Now().Format(time.RFC3339Nano), Seq: seq, Phase: "paused"})
				pausedNoted = true
			}
		} else {
			seq++
			_ = enc.Encode(checkOnce(c, hc, seq))
		}
		select {
		case <-ctx.Done():
			return nil
		case <-tick.C:
		}
	}
}

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	fs := flag.NewFlagSet(os.Args[1], flag.ExitOnError)
	var t target
	fs.StringVar(&t.Forward, "forward", "", "local ADB forward, 127.0.0.1:<port> → phone tcp:28866")
	fs.StringVar(&t.Host, "host", "", "phone Wi-Fi IP with :28864, as shown on the phone")
	fs.StringVar(&t.Pin, "pin", "", "certificate SHA-256 (인증서 지문) shown on the phone")
	code := fs.String("code", "", "pair: 8-digit 연결 코드")
	out := fs.String("out", "usb-health-test-creds.json", "pair: credentials file to create (0600)")
	wait := fs.Duration("wait", 120*time.Second, "pair: time to wait for approval on the phone")
	credPath := fs.String("creds", "usb-health-test-creds.json", "health/once: credentials file")
	var p healthPlan
	fs.DurationVar(&p.interval, "interval", 2*time.Second, "health: check interval (trial spec 2s)")
	fs.DurationVar(&p.duration, "duration", 60*time.Second, "health: total run time")
	fs.DurationVar(&p.pauseAfter, "pause-after", 0, "health: stop sending after this long (simulated silent board)")
	fs.DurationVar(&p.pauseFor, "pause-for", 0, "health: how long to stay silent (use > 8s for the silence test)")
	_ = fs.Parse(os.Args[2:])
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	var err error
	switch os.Args[1] {
	case "pair":
		if err = t.validate(); err == nil {
			err = pair(t, *code, *out, *wait, os.Stdout)
		}
	case "health", "once", "activate":
		var c creds
		if c, err = loadCreds(*credPath); err == nil && t.Forward != "" {
			c.Forward = t.Forward // new ADB forward port after re-creating it
			err = c.validate()
		}
		if err == nil {
			if os.Args[1] == "activate" {
				err = activate(c, c.client(), os.Stdout)
			} else if os.Args[1] == "once" {
				err = json.NewEncoder(os.Stdout).Encode(checkOnce(c, c.client(), 1))
			} else if err = p.validate(); err == nil {
				err = health(ctx, c, p, os.Stdout)
			}
		}
	default:
		usage()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `usb-health-test-client (TEST ONLY)
  pair   -forward 127.0.0.1:PORT -host IP:28864 -pin SHA256 -code 12345678 [-out file]
  health [-creds file] [-forward 127.0.0.1:NEWPORT] [-interval 2s] [-duration 60s] [-pause-after 20s -pause-for 12s]
  once   [-creds file]
  activate [-creds file] [-forward 127.0.0.1:NEWPORT]   (one USB fence activation)`)
	os.Exit(2)
}
