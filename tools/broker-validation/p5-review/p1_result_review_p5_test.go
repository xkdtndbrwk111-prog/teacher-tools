package nativeboard

// P1 validation (CI only, NOT RELEASE). Copied at CI time into the pinned
// e65a10f nativeboard package; it reuses the package's unexported helpers
// (usbOnlyP5, testBoardLink, pairUSBOnly, memoryCommit, memoryJournal,
// openUSBOnlyManager, newUSBOnlyCoordinator, privateBoardTLS).
//
// Real flow: actual pinned P5 561c92c process + a test-local synthetic game
// host that speaks the real P5 discovery (HMAC hello/prove) and pinned-TLS
// HMAC game-control protocol. The board drives open/setup/ready/start through
// the real broker (USB-only fenced transport over the injected loopback link),
// P5 recovers and ACKs the result from the host, then the result review is
// exercised. All data is synthetic: no student names, no roster, no device,
// no ADB daemon, no Supabase, no school network.
//
// Output: one line per finding, `HOJA_RESULT <ID> <OUTCOME> <detail>`.
// t.Fatal is used only for harness/setup failures, so a FAILED test means a
// CI/harness error, never a defect outcome.

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// ---- synthetic game host ---------------------------------------------------

type rvControlReq struct {
	Schema        int             `json:"schema"`
	ServerID      string          `json:"serverId"`
	HostBoot      string          `json:"hostBoot"`
	CommandID     string          `json:"commandId"`
	Nonce         string          `json:"nonce"`
	IssuedAt      int64           `json:"issuedAt"`
	ExpiresAt     int64           `json:"expiresAt"`
	Action        string          `json:"action"`
	ReservationID string          `json:"reservationId"`
	Payload       json.RawMessage `json:"payload"`
	PayloadSHA256 string          `json:"payloadSha256"`
	MAC           string          `json:"mac"`
}
type rvControlResp struct {
	Schema        int             `json:"schema"`
	ServerID      string          `json:"serverId"`
	HostBoot      string          `json:"hostBoot"`
	CommandID     string          `json:"commandId"`
	Status        string          `json:"status"`
	Payload       json.RawMessage `json:"payload"`
	PayloadSHA256 string          `json:"payloadSha256"`
	MAC           string          `json:"mac"`
	RequestMAC    string          `json:"requestMac"`
}

type rvHost struct {
	id, boot, build      string
	secret, control      []byte
	student, controlAddr string
	studentPort          int
	pin                  string
	srvS, srvC           *http.Server

	mu          sync.Mutex
	idle        string // host session before setup (prior session)
	resv        string // current reservation (room) ID, "" when idle
	prior       string
	setupDigest string
	session     string
	phase       string
	finished    bool
	record      string
	digest      string
	acked       map[string]bool
	calls       map[string]int
	rejected    int
}

func rvRandHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func newRVHost(t *testing.T) *rvHost {
	t.Helper()
	sec := make([]byte, 32)
	ctl := make([]byte, 32)
	if _, e := rand.Read(sec); e != nil {
		t.Fatal(e)
	}
	if _, e := rand.Read(ctl); e != nil {
		t.Fatal(e)
	}
	h := &rvHost{id: "synthetic", boot: rvRandHex(24), build: "p1-synthetic-host", secret: sec, control: ctl, idle: rvRandHex(24), phase: "waiting", acked: map[string]bool{}, calls: map[string]int{}}
	ls, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	lc, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		_ = ls.Close()
		t.Fatal(e)
	}
	h.student = ls.Addr().String()
	h.studentPort = ls.Addr().(*net.TCPAddr).Port
	h.controlAddr = lc.Addr().String()
	cert := privateBoardTLS(t, "127.0.0.1", false)
	sum := sha256.Sum256(cert.Certificate[0])
	h.pin = hex.EncodeToString(sum[:])
	h.srvS = &http.Server{Handler: http.HandlerFunc(h.serveStudent), ReadHeaderTimeout: 3 * time.Second}
	h.srvC = &http.Server{Handler: http.HandlerFunc(h.serveControl), ReadHeaderTimeout: 3 * time.Second, TLSConfig: &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12}}
	go func() { _ = h.srvS.Serve(ls) }()
	go func() { _ = h.srvC.ServeTLS(lc, "", "") }()
	t.Cleanup(func() { _ = h.srvS.Close(); _ = h.srvC.Close() })
	return h
}

func rvWriteJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

// Discovery wire format of P5 discovery.go (hello + one-use HMAC challenge).
func (h *rvHost) serveStudent(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.Method == "GET" && r.URL.Path == "/pool/v1/hello":
		rvWriteJSON(w, map[string]any{"id": h.id, "boot": h.boot, "build": h.build, "network": "local", "endpoint": map[string]any{"ip": "127.0.0.1", "port": h.studentPort}})
	case r.Method == "POST" && r.URL.Path == "/pool/v1/prove":
		var c struct {
			ID       string `json:"id"`
			Boot     string `json:"boot"`
			Build    string `json:"build"`
			Network  string `json:"network"`
			Endpoint struct {
				IP   string `json:"ip"`
				Port int    `json:"port"`
			} `json:"endpoint"`
			Nonce     string `json:"nonce"`
			ExpiresAt int64  `json:"expiresAt"`
		}
		if json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&c) != nil || c.ID != h.id || c.Boot != h.boot {
			http.Error(w, "bad challenge", 400)
			return
		}
		raw, _ := json.Marshal([]any{"hoja-pool-discovery-v1", c.ID, c.Nonce, c.ExpiresAt, c.Endpoint.IP, c.Endpoint.Port, c.Boot, c.Build, c.Network})
		m := hmac.New(sha256.New, h.secret)
		_, _ = m.Write(raw)
		rvWriteJSON(w, map[string]string{"id": h.id, "proof": hex.EncodeToString(m.Sum(nil))})
	default:
		http.NotFound(w, r)
	}
}

// Game-control wire format of P5 game_control.go: request MAC verified,
// response signed with the same enrollment control key.
func (h *rvHost) serveControl(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" || r.URL.Path != "/pool/v1/control" {
		http.NotFound(w, r)
		return
	}
	var q rvControlReq
	if json.NewDecoder(io.LimitReader(r.Body, 140000)).Decode(&q) != nil {
		http.Error(w, "bad request", 400)
		return
	}
	psum := sha256.Sum256(q.Payload)
	canonical, _ := json.Marshal([]any{"hoja-pool-control-v1", "POST", "/pool/v1/control", q.Schema, q.ServerID, q.HostBoot, q.CommandID, q.Nonce, q.IssuedAt, q.ExpiresAt, q.Action, q.ReservationID, q.PayloadSHA256})
	mac := hmac.New(sha256.New, h.control)
	_, _ = mac.Write(canonical)
	given, e := hex.DecodeString(q.MAC)
	if q.Schema != 1 || q.ServerID != h.id || q.HostBoot != h.boot || hex.EncodeToString(psum[:]) != q.PayloadSHA256 || e != nil || !hmac.Equal(given, mac.Sum(nil)) {
		h.mu.Lock()
		h.rejected++
		h.mu.Unlock()
		http.Error(w, "forbidden", 403)
		return
	}
	status, payload := h.act(q)
	rsum := sha256.Sum256(payload)
	ps := hex.EncodeToString(rsum[:])
	canonical, _ = json.Marshal([]any{"hoja-pool-control-response-v1", 1, h.id, h.boot, q.CommandID, status, ps, q.MAC})
	rm := hmac.New(sha256.New, h.control)
	_, _ = rm.Write(canonical)
	rvWriteJSON(w, rvControlResp{1, h.id, h.boot, q.CommandID, status, payload, ps, hex.EncodeToString(rm.Sum(nil)), q.MAC})
}

func (h *rvHost) act(q rvControlReq) (string, []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.calls[q.Action]++
	ok := func(v any) (string, []byte) { b, _ := json.Marshal(v); return "ok", b }
	no := func(s string) (string, []byte) { return s, []byte("{}") }
	switch q.Action {
	case "capabilities":
		return ok(map[string]any{"schema": 1, "games": []string{"puzzle-bubble"}, "modes": map[string]bool{"individual": true}, "maxSeats": 2, "maxClasses": 1, "maxRounds": 1, "formats": []string{"single"}})
	case "status":
		// Host-global status, never tailored to the asking reservation.
		var res any
		sess, joined := h.idle, 0
		if h.resv != "" {
			res = map[string]string{"reservationId": h.resv, "priorSessionId": h.prior, "setupDigest": h.setupDigest}
			sess, joined = h.session, 2
		}
		return ok(map[string]any{"hostBoot": h.boot, "sessionId": sess, "reservation": res, "phase": h.phase, "startAt": nil, "admissionOpen": h.phase == "waiting", "roster": []any{}, "joined": joined, "connected": joined})
	case "setup":
		var p struct {
			SessionID     string `json:"sessionId"`
			ReservationID string `json:"reservationId"`
		}
		if json.Unmarshal(q.Payload, &p) != nil {
			return no("rejected")
		}
		if h.resv != "" {
			if h.resv == q.ReservationID && h.setupDigest == q.PayloadSHA256 {
				return ok(map[string]string{"reservationId": h.resv, "priorSessionId": h.prior, "setupDigest": h.setupDigest, "sessionId": h.session, "hostBoot": h.boot})
			}
			return no("rejected")
		}
		if p.SessionID != h.idle || p.ReservationID != q.ReservationID {
			return no("rejected")
		}
		h.resv, h.prior, h.setupDigest, h.session, h.phase, h.finished = q.ReservationID, h.idle, q.PayloadSHA256, rvRandHex(24), "waiting", false
		return ok(map[string]string{"reservationId": h.resv, "priorSessionId": h.prior, "setupDigest": h.setupDigest, "sessionId": h.session, "hostBoot": h.boot})
	case "prepare":
		var p struct {
			SessionID string `json:"sessionId"`
			DelayMS   int    `json:"delayMs"`
		}
		if json.Unmarshal(q.Payload, &p) != nil || h.resv == "" || q.ReservationID != h.resv || p.SessionID != h.session {
			return no("rejected")
		}
		if h.phase == "waiting" {
			h.phase = "playing"
		}
		return ok(map[string]bool{"accepted": true})
	case "results":
		var p struct {
			ResultID string `json:"resultId"`
		}
		if json.Unmarshal(q.Payload, &p) != nil || !h.finished || h.resv == "" || q.ReservationID != h.resv || p.ResultID != h.session+"-1" {
			return no("not-ready")
		}
		return ok(map[string]string{"recordJson": h.record, "resultId": p.ResultID, "sessionId": h.session, "digest": h.digest})
	case "resultAck":
		var p struct {
			ResultID string `json:"resultId"`
			Digest   string `json:"digest"`
		}
		if json.Unmarshal(q.Payload, &p) != nil {
			return no("rejected")
		}
		if h.acked[p.ResultID] {
			return ok(map[string]bool{"accepted": true})
		}
		if !h.finished || q.ReservationID != h.resv || p.ResultID != h.session+"-1" || p.Digest != h.digest {
			return no("rejected")
		}
		h.acked[p.ResultID] = true
		// Host is free again; a new idle session becomes the next prior session.
		h.resv, h.prior, h.setupDigest, h.session, h.phase, h.finished, h.record, h.digest = "", "", "", "", "waiting", false, "", ""
		h.idle = rvRandHex(24)
		return ok(map[string]bool{"accepted": true})
	default:
		return no("unsupported")
	}
}

// Synthetic puzzle-bubble round: two seats, numbers only, no names, no bots.
func (h *rvHost) finish() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.resv == "" || h.phase != "playing" {
		return false
	}
	result, _ := json.Marshal(map[string]any{"round": 1, "mode": "individual", "reason": "last-player", "winner": map[string]string{"playerId": "p-1"}, "bots": []any{}, "rows": []map[string]any{
		{"id": "p-1", "classId": "A", "number": 1, "status": "alive", "score": 120, "bot": false},
		{"id": "p-2", "classId": "A", "number": 2, "status": "out", "score": 80, "bot": false},
	}})
	sum := sha256.Sum256(result)
	rules := sha256.Sum256([]byte("p1-synthetic-rules"))
	rec, _ := json.Marshal(struct {
		Schema    int             `json:"schema"`
		ResultID  string          `json:"resultId"`
		SessionID string          `json:"sessionId"`
		GameID    string          `json:"gameId"`
		Round     int             `json:"round"`
		Rules     string          `json:"rulesBuild"`
		Digest    string          `json:"digest"`
		Result    json.RawMessage `json:"result"`
	}{1, h.session + "-1", h.session, "puzzle-bubble", 1, hex.EncodeToString(rules[:]), hex.EncodeToString(sum[:]), result})
	h.record, h.digest, h.phase, h.finished = string(rec), hex.EncodeToString(sum[:]), "finished", true
	return true
}

func (h *rvHost) snapshot() (map[string]int, int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := map[string]int{}
	for k, v := range h.calls {
		out[k] = v
	}
	return out, h.rejected
}

// ---- P5 process ------------------------------------------------------------

func startRVP5(t *testing.T, bin string, h *rvHost) *usbOnlyP5 {
	t.Helper()
	addrs, e := net.InterfaceAddrs()
	if e != nil {
		t.Fatal(e)
	}
	ip := ""
	for _, a := range addrs {
		p, e := netip.ParsePrefix(a.String())
		if e == nil && p.Addr().Is4() && p.Addr().IsPrivate() {
			ip = p.Addr().String()
			break
		}
	}
	if ip == "" {
		t.Fatal("private runner IP unavailable")
	}
	dir := t.TempDir()
	write := func(name string, data []byte) string {
		t.Helper()
		p := filepath.Join(dir, name)
		if e := os.WriteFile(p, data, 0600); e != nil {
			t.Fatal(e)
		}
		return p
	}
	enc := func(v any) []byte { b, _ := json.Marshal(v); return b }
	cert := privateBoardTLS(t, ip, false)
	sum := sha256.Sum256(cert.Certificate[0])
	key, e := x509.MarshalPKCS8PrivateKey(cert.PrivateKey)
	if e != nil {
		t.Fatal(e)
	}
	cp := write("cert.pem", pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert.Certificate[0]}))
	kp := write("key.pem", pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: key}))
	p := &usbOnlyP5{t: t, bin: bin, dir: dir, admin: strings.Repeat("a", 64), logical: ip + ":28864", pin: hex.EncodeToString(sum[:])}
	p.cfg = write("main.json", enc(map[string]any{"adminToken": p.admin, "allowLoopback": true, "servers": map[string]any{h.id: map[string]any{
		"secret": base64.StdEncoding.EncodeToString(h.secret), "network": "local", "capacity": 2, "qualified": true, "externalUsed": 0,
		"games": map[string]int{"puzzle-bubble": 2}, "controlEndpoint": h.controlAddr,
		"controlSecret": base64.StdEncoding.EncodeToString(h.control), "controlPin": h.pin}}}))
	p.board = write("board.json", enc(map[string]any{"bind": p.logical, "cert": cp, "key": kp, "usbLoopback": true, "dualTransport": true}))
	p.start()
	return p
}

func rvAdmin(ctx context.Context, p *usbOnlyP5, method, path string, body any) (int, []byte, error) {
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	q, e := http.NewRequestWithContext(ctx, method, "http://"+p.endpoint+path, rd)
	if e != nil {
		return 0, nil, e
	}
	q.Header.Set("Authorization", "Bearer "+p.admin)
	if body != nil {
		q.Header.Set("Content-Type", "application/json")
	}
	res, e := (&http.Client{Timeout: 6 * time.Second, Transport: &http.Transport{Proxy: nil}}).Do(q)
	if e != nil {
		return 0, nil, e
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	return res.StatusCode, raw, nil
}

func rvDiscover(t *testing.T, ctx context.Context, p *usbOnlyP5, h *rvHost) {
	t.Helper()
	code, raw, e := rvAdmin(ctx, p, "POST", "/v1/discover", map[string]string{"id": h.id, "endpoint": h.student})
	if e != nil || code != 200 {
		t.Fatalf("harness: discover synthetic host: %d %v %s", code, e, bytes.TrimSpace(raw))
	}
}

func rvRestart(t *testing.T, ctx context.Context, p *usbOnlyP5, h *rvHost) {
	t.Helper()
	p.stop()
	p.start()
	rvDiscover(t, ctx, p, h)
}

type rvStoredResult struct {
	ID         string `json:"id"`
	Room       string `json:"room"`
	Acked      bool   `json:"acked"`
	GameDigest string `json:"gameDigest"`
}

// Admin inventory: the acknowledged result record is still stored.
func rvResultStored(ctx context.Context, p *usbOnlyP5, room, rid string) bool {
	code, raw, e := rvAdmin(ctx, p, "GET", "/v1/results", nil)
	if e != nil || code != 200 {
		return false
	}
	var rows []rvStoredResult
	if json.Unmarshal(raw, &rows) != nil {
		return false
	}
	for _, r := range rows {
		if r.ID == rid && r.Room == room && r.Acked && len(r.GameDigest) == 64 {
			return true
		}
	}
	return false
}

// Durable review receipt read from the P5 state file itself.
func rvStoredReview(p *usbOnlyP5, room string) (bool, int) {
	raw, e := os.ReadFile(filepath.Join(p.dir, "state.json"))
	if e != nil {
		return false, -1
	}
	var d struct {
		Reviews map[string]json.RawMessage `json:"boardResultReviews"`
	}
	if json.Unmarshal(raw, &d) != nil {
		return false, -1
	}
	_, ok := d.Reviews[room]
	return ok, len(d.Reviews)
}

// ---- board / broker --------------------------------------------------------

type rvPair struct {
	cred       Credential
	approveErr error
	commits    int
	err        error
}

// The shipped 8-digit flow: admin opens, board requests over the USB link,
// admin approves the exact board ID and class, board claims and commits.
func rvPairBoard(ctx context.Context, p *usbOnlyP5, link *testBoardLink, board, class, label string, wait time.Duration) rvPair {
	var out rvPair
	var v struct {
		Code string `json:"code"`
	}
	if e := p.local(ctx, "/v1/board/pair/open", map[string]string{"classId": class, "classLabel": label}, &v); e != nil {
		out.err = fmt.Errorf("pair open: %v", e)
		return out
	}
	adb := pairADB{4242, 5037, filepath.Join(os.TempDir(), "adb.exe"), strings.Repeat("c", 64), "R3CYA04D3LK"}
	in := usbOnlyPairInput{Endpoint: p.logical, Pin: p.pin, BoardID: board, ClassID: class, Code: v.Code, ADB: adb}
	mc := &memoryCommit{}
	short, cancel := context.WithTimeout(ctx, wait)
	defer cancel()
	cred, e := pairUSBOnly(short, in, link, mc.commit, io.Discard, func(req string) {
		out.approveErr = p.local(ctx, "/v1/board/pair/approve", map[string]string{"requestId": req, "boardId": board, "classId": class}, nil)
	})
	mc.mu.Lock()
	out.commits = mc.n
	mc.mu.Unlock()
	out.cred, out.err = cred, e
	return out
}

func rvObserve(link *testBoardLink, c Credential) usbObserver {
	return func(ctx context.Context) usbHealth {
		cl, e := newBoardLinkClient(c, link)
		if e != nil {
			return usbHealth{kind: usbUnverified}
		}
		s, e := cl.readTransportState(ctx)
		if e != nil {
			cl.Close()
			return usbHealth{kind: usbUnverified}
		}
		return usbHealth{kind: usbAvailable, client: cl, state: s}
	}
}

// Same construction as the shipped USB-only broker after DPAPI restore:
// fresh server-issued USB epoch, intent journal, coordinator-routed pipe ops.
func rvBroker(t *testing.T, ctx context.Context, link *testBoardLink, c Credential) (*Broker, *usbOnlyCoordinator) {
	t.Helper()
	j := &memoryJournal{}
	h := rvObserve(link, c)(ctx)
	if h.kind != usbAvailable {
		t.Fatal("harness: committed credential unavailable over USB link")
	}
	m, e := openUSBOnlyManager(ctx, h, j)
	if e != nil {
		t.Fatal("harness: open USB-only manager", e)
	}
	a, e := newUSBOnlyCoordinator(m, rvObserve(link, c))
	if e != nil {
		t.Fatal("harness: coordinator", e)
	}
	return &Broker{credential: c, manager: m, client: h.client, usbOnly: a}, a
}

func rvCall(ctx context.Context, b *Broker, op, args string) (any, error) {
	return b.run(ctx, pipeRequest{ID: 1, Op: op, Args: json.RawMessage(args)})
}

func rvState(ctx context.Context, b *Broker, op, args string) (SafeState, error) {
	v, e := rvCall(ctx, b, op, args)
	if e != nil {
		return SafeState{}, e
	}
	s, ok := v.(SafeState)
	if !ok {
		return SafeState{}, errors.New("unexpected broker output type")
	}
	return s, nil
}

func rvFenced(t *testing.T, ctx context.Context, a *usbOnlyCoordinator) (*fencedUSBTransport, context.Context) {
	t.Helper()
	a.m.mu.Lock()
	u, ok := a.m.net.(*fencedUSBTransport)
	a.m.mu.Unlock()
	if !ok {
		t.Fatal("harness: broker has no fenced USB transport")
	}
	f, e := u.context(ctx)
	if e != nil {
		t.Fatal("harness: fence context", e)
	}
	return u, f
}

func rvTokenValid(ctx context.Context, link *testBoardLink, c Credential) bool {
	cl, e := newBoardLinkClient(c, link)
	if e != nil {
		return false
	}
	defer cl.Close()
	_, e = cl.Me(ctx)
	return e == nil
}

func rvStatus(e error) int {
	var he HTTPError
	if errors.As(e, &he) {
		return he.Status
	}
	return 0
}

func rvConfirm(room, rid, boot string) string {
	b, _ := json.Marshal(map[string]string{"roomId": room, "resultId": rid, "p5Boot": boot})
	return string(b)
}

// Drives one complete synthetic match through the real broker and P5.
func rvPlayGame(t *testing.T, ctx context.Context, p *usbOnlyP5, h *rvHost, b *Broker) (string, string) {
	t.Helper()
	s, e := rvState(ctx, b, "open", `{"game":"puzzle-bubble","seats":2,"durationMs":30000}`)
	if e != nil || s.Unresolved || s.Room == nil {
		t.Fatalf("harness: open via broker: %v unresolved=%v", e, s.Unresolved)
	}
	room := s.Room.RoomID
	arg := `{"roomId":"` + room + `"}`
	for _, op := range []string{"setup", "ready", "start"} {
		s, e = rvState(ctx, b, op, arg)
		if e != nil || s.Unresolved || s.Room == nil || s.Room.RoomID != room {
			calls, rej := h.snapshot()
			t.Fatalf("harness: %s via broker: %v unresolved=%v host=%v rejected=%d", op, e, s.Unresolved, calls, rej)
		}
	}
	if s.Room.Phase != "playing" {
		t.Fatalf("harness: phase after start %q", s.Room.Phase)
	}
	if !h.finish() {
		t.Fatal("harness: synthetic host was not playing")
	}
	deadline := time.Now().Add(40 * time.Second)
	for {
		_, _, _ = rvAdmin(ctx, p, "POST", "/v1/game/recover", map[string]string{"server": h.id})
		s, e = rvState(ctx, b, "current", "{}")
		if e == nil && s.Room != nil && s.Room.RoomID == room && s.Room.Phase == "results" && s.Room.ReviewAvailable && s.Room.Final != nil {
			return room, s.Room.ResultID
		}
		if time.Now().After(deadline) {
			calls, rej := h.snapshot()
			phase := ""
			if s.Room != nil {
				phase = s.Room.Phase
			}
			t.Fatalf("harness: result did not settle: %v phase=%q host=%v rejected=%d", e, phase, calls, rej)
		}
		time.Sleep(500 * time.Millisecond)
	}
}

func rvResultf(t *testing.T, id, outcome, format string, args ...any) {
	t.Helper()
	t.Logf("HOJA_RESULT %s %s %s", id, outcome, strings.Join(strings.Fields(fmt.Sprintf(format, args...)), " "))
}

func rvShort(s string) string {
	if len(s) > 8 {
		return s[:8]
	}
	return s
}

func rvEnv(t *testing.T) string {
	t.Helper()
	bin := os.Getenv("HOJA_SYNTHETIC_P5_BIN")
	if bin == "" {
		t.Skip("opt-in P5 process integration")
	}
	if !filepath.IsAbs(bin) {
		t.Fatal("absolute pinned P5 binary required")
	}
	return bin
}

const (
	rvClass      = "p1-review-class"
	rvLabel      = "P1Synthetic"
	rvOtherClass = "p1-other-class"
	rvOtherLabel = "P1Other"
)

// ---- R1, R2, R4, R5, R6 ----------------------------------------------------

func TestP1ResultReviewP5Process(t *testing.T) {
	bin := rvEnv(t)
	h := newRVHost(t)
	p := startRVP5(t, bin, h)
	defer p.stop()
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Second)
	defer cancel()
	rvDiscover(t, ctx, p, h)
	link := &testBoardLink{server: "127.0.0.1:28866"}
	board := strings.Repeat("b", 48)

	first := rvPairBoard(ctx, p, link, board, rvClass, rvLabel, 30*time.Second)
	if first.err != nil || first.approveErr != nil || first.commits != 1 {
		t.Fatalf("harness: initial pairing: %v approve=%v commits=%d", first.err, first.approveErr, first.commits)
	}
	cred := first.cred
	b, a := rvBroker(t, ctx, link, cred)
	room, rid := rvPlayGame(t, ctx, p, h, b)
	s, e := rvState(ctx, b, "current", "{}")
	if e != nil || s.Room == nil || s.Room.ResultReviewed || !s.Room.ReviewAvailable {
		t.Fatalf("harness: expected unreviewed results: %v", e)
	}
	calls, rej := h.snapshot()
	rvResultf(t, "R0", "SETUP", "real flow: broker open/setup/ready/start -> synthetic host prepare -> P5 results+resultAck; room=%s result=%s phase=results reviewAvailable=true resultReviewed=false host-calls=%v rejected=%d", rvShort(room), rvShort(rid), calls, rej)

	notRun := func(why string, ids ...string) {
		for _, id := range ids {
			rvResultf(t, id, "NOT_RUN", "%s", why)
		}
	}

	// R1: admin revoke while the result is unreviewed.
	code, raw, e := rvAdmin(ctx, p, "POST", "/v1/board/revoke", map[string]string{"boardId": board})
	if e != nil {
		t.Fatal("harness: revoke request", e)
	}
	valid := rvTokenValid(ctx, link, cred)
	if code == 409 && valid {
		rvResultf(t, "R1", "REPRODUCED", "admin /v1/board/revoke refused HTTP %d body=%s; board token still valid", code, bytes.TrimSpace(raw))
	} else {
		rvResultf(t, "R1", "NOT_REPRODUCED", "admin revoke HTTP %d body=%s tokenValid=%v", code, bytes.TrimSpace(raw), valid)
		if code == 200 {
			notRun("R1 revoke succeeded; board binding removed", "R2", "R4", "R5", "R6")
			return
		}
	}

	// R2: same-board-ID re-pair while the result is unreviewed.
	re := rvPairBoard(ctx, p, link, board, rvClass, rvLabel, 7*time.Second)
	valid = rvTokenValid(ctx, link, cred)
	if re.err != nil && re.approveErr != nil && re.commits == 0 && valid {
		rvResultf(t, "R2", "REPRODUCED", "same-ID re-pair: approve refused (%v); claim never issued; commits=0; existing token still valid", re.approveErr)
	} else {
		rvResultf(t, "R2", "NOT_REPRODUCED", "same-ID re-pair err=%v approve=%v commits=%d oldTokenValid=%v", re.err, re.approveErr, re.commits, valid)
		if re.err == nil && re.commits == 1 {
			cred = re.cred
			b, a = rvBroker(t, ctx, link, cred)
		}
	}

	// R4 (part): no result loss while unreviewed, including across P5 restart.
	r4 := map[string]bool{}
	s, e = rvState(ctx, b, "current", "{}")
	r4["before-restart"] = e == nil && s.Room != nil && s.Room.ResultID == rid && s.Room.Final != nil && !s.Room.ResultReviewed && rvResultStored(ctx, p, room, rid)
	rvRestart(t, ctx, p, h)
	b, a = rvBroker(t, ctx, link, cred)
	s, e = rvState(ctx, b, "current", "{}")
	r4["after-p5-restart"] = e == nil && s.Room != nil && s.Room.ResultID == rid && s.Room.Final != nil && s.Room.ReviewAvailable && !s.Room.ResultReviewed && rvResultStored(ctx, p, room, rid)
	if e != nil || s.Room == nil || s.Room.ResultID != rid || !s.Room.ReviewAvailable {
		rvResultf(t, "R4", "FAIL", "result not reviewable after P5 restart: %v %v", e, r4)
		notRun("result unavailable after restart", "R5", "R6")
		return
	}
	boot := s.P5Boot

	// R6 negatives before the real confirmation.
	neg := map[string]string{}
	refused := func(name string, e error) {
		if e != nil {
			neg[name] = "refused"
		} else {
			neg[name] = "ACCEPTED"
		}
	}
	refused409 := func(name string, e error) {
		if st := rvStatus(e); st == 409 {
			neg[name] = "refused-409"
		} else {
			neg[name] = fmt.Sprintf("UNEXPECTED(%d,%v)", st, e)
		}
	}
	_, e = rvCall(ctx, b, "confirm-result-review", rvConfirm(room, rid, strings.Repeat("0", 48)))
	refused("broker-wrong-p5Boot", e)
	_, e = rvCall(ctx, b, "confirm-result-review", rvConfirm(room, strings.Repeat("d", 48)+"-1", boot))
	refused("broker-wrong-resultId", e)
	u, fctx := rvFenced(t, ctx, a)
	var env resultReviewEnvelope
	if e = u.client.call(fctx, "result/review", map[string]string{"roomId": room}, true, &env); e != nil || env.Reviewed == nil || *env.Reviewed || !hexN(env.ReviewDigest, 64) || env.P5Boot != boot {
		rvResultf(t, "R6", "FAIL", "P5 result/review read failed for owner board: %v", e)
		notRun("review evidence unreadable", "R5")
		return
	}
	var out struct {
		Reviewed bool `json:"reviewed"`
	}
	direct := func(rm, rs, bt, dg string) map[string]string {
		return map[string]string{"roomId": rm, "resultId": rs, "p5Boot": bt, "reviewDigest": dg}
	}
	refused409("p5-wrong-p5Boot", u.client.call(fctx, "result/confirm", direct(room, rid, strings.Repeat("0", 48), env.ReviewDigest), true, &out))
	refused409("p5-wrong-resultId", u.client.call(fctx, "result/confirm", direct(room, strings.Repeat("d", 48)+"-1", boot, env.ReviewDigest), true, &out))
	refused409("p5-wrong-digest", u.client.call(fctx, "result/confirm", direct(room, rid, boot, strings.Repeat("0", 64)), true, &out))
	badTok := cred
	badTok.Token = strings.Repeat("9", 64)
	if cl, e := newBoardLinkClient(badTok, link); e == nil {
		refused409("p5-owner-id-wrong-token", cl.call(fctx, "result/confirm", direct(room, rid, boot, env.ReviewDigest), true, &out))
		cl.Close()
	} else {
		neg["p5-owner-id-wrong-token"] = "harness-client-error"
	}
	// A second, legitimately paired board of another class.
	other := rvPairBoard(ctx, p, link, strings.Repeat("e", 48), rvOtherClass, rvOtherLabel, 30*time.Second)
	if other.err != nil || other.commits != 1 {
		t.Fatalf("harness: second board pairing: %v approve=%v", other.err, other.approveErr)
	}
	cl2, e := newBoardLinkClient(other.cred, link)
	if e != nil {
		t.Fatal("harness: second board client", e)
	}
	st2, e := cl2.readTransportState(ctx)
	if e != nil {
		t.Fatal("harness: second board transport state", e)
	}
	rq, _ := ID()
	ft2, e := cl2.activateUSB(ctx, st2.Boot, rq, st2.Fence.Epoch)
	if e != nil {
		t.Fatal("harness: second board fence", e)
	}
	f2ctx, e := ft2.context(ctx)
	if e != nil {
		t.Fatal("harness: second board fence context", e)
	}
	var env2 resultReviewEnvelope
	refused409("p5-other-board-review-read", cl2.call(f2ctx, "result/review", map[string]string{"roomId": room}, true, &env2))
	refused409("p5-other-board-confirm", cl2.call(f2ctx, "result/confirm", direct(room, rid, boot, env.ReviewDigest), true, &out))
	cl2.Close()
	s, e = rvState(ctx, b, "current", "{}")
	stored, _ := rvStoredReview(p, room)
	noSideEffect := e == nil && s.Room != nil && !s.Room.ResultReviewed && !stored

	// R5 (a): the actual review via the broker's real pipe op.
	r5 := map[string]string{}
	v, e := rvCall(ctx, b, "confirm-result-review", rvConfirm(room, rid, boot))
	if m, ok := v.(map[string]bool); e == nil && ok && m["reviewed"] && !m["deletionAuthorized"] {
		r5["broker-confirm"] = "ok"
	} else {
		r5["broker-confirm"] = fmt.Sprintf("FAILED(%v)", e)
	}
	s, e = rvState(ctx, b, "current", "{}")
	r5["current-reviewed"] = fmt.Sprint(e == nil && s.Room != nil && s.Room.ResultReviewed)
	stored, count := rvStoredReview(p, room)
	r5["state-receipt"] = fmt.Sprintf("%v(count=%d)", stored, count)

	// R6 idempotency after the real confirmation.
	_, e = rvCall(ctx, b, "confirm-result-review", rvConfirm(room, rid, boot))
	if e == nil {
		neg["broker-double-confirm"] = "idempotent-ok"
	} else {
		neg["broker-double-confirm"] = fmt.Sprintf("ERROR(%v)", e)
	}
	u, fctx = rvFenced(t, ctx, a)
	if e = u.client.call(fctx, "result/confirm", direct(room, rid, boot, env.ReviewDigest), true, &out); e == nil && out.Reviewed {
		neg["p5-double-confirm"] = "idempotent-ok"
	} else {
		neg["p5-double-confirm"] = fmt.Sprintf("ERROR(%d,%v)", rvStatus(e), e)
	}
	_, count2 := rvStoredReview(p, room)
	negOK := noSideEffect && count2 == count && neg["broker-double-confirm"] == "idempotent-ok" && neg["p5-double-confirm"] == "idempotent-ok"
	for k, x := range neg {
		if strings.HasPrefix(k, "broker-wrong") && x != "refused" || strings.HasPrefix(k, "p5-") && !strings.Contains(k, "double") && x != "refused-409" {
			negOK = false
		}
	}
	outcome := "PASS"
	if !negOK {
		outcome = "FAIL"
	}
	rvResultf(t, "R6", outcome, "%v no-side-effect-before-confirm=%v receipts-before=%d after-double=%d", neg, noSideEffect, count, count2)

	// R5 (b): receipt survives P5 restart.
	rvRestart(t, ctx, p, h)
	b, a = rvBroker(t, ctx, link, cred)
	s, e = rvState(ctx, b, "current", "{}")
	r5["reviewed-after-p5-restart"] = fmt.Sprint(e == nil && s.Room != nil && s.Room.ResultID == rid && s.Room.ResultReviewed)
	r4["after-review"] = e == nil && s.Room != nil && s.Room.ResultID == rid && s.Room.Final != nil && rvResultStored(ctx, p, room, rid)

	// R5 (c): same-ID re-pair (token rotation) after review, without revoke.
	rp := rvPairBoard(ctx, p, link, board, rvClass, rvLabel, 30*time.Second)
	if rp.err == nil && rp.approveErr == nil && rp.commits == 1 && rp.cred.Token != cred.Token && rp.cred.BoardID == board {
		r5["same-id-repair"] = "ok"
		r5["old-token-revoked"] = fmt.Sprint(!rvTokenValid(ctx, link, cred))
		cred = rp.cred
	} else {
		r5["same-id-repair"] = fmt.Sprintf("FAILED(err=%v approve=%v commits=%d)", rp.err, rp.approveErr, rp.commits)
	}

	// R5 (d): admin revoke after review.
	code, raw, e = rvAdmin(ctx, p, "POST", "/v1/board/revoke", map[string]string{"boardId": board})
	if e == nil && code == 200 {
		r5["revoke"] = "ok"
		r5["token-invalid-after-revoke"] = fmt.Sprint(!rvTokenValid(ctx, link, cred))
	} else {
		r5["revoke"] = fmt.Sprintf("FAILED(%d %v %s)", code, e, bytes.TrimSpace(raw))
	}
	stored, _ = rvStoredReview(p, room)
	r4["after-revoke"] = rvResultStored(ctx, p, room, rid) && stored

	// R5 (e): same-ID re-pair after revoke (board replacement / reinstall path).
	rp = rvPairBoard(ctx, p, link, board, rvClass, rvLabel, 30*time.Second)
	if rp.err == nil && rp.approveErr == nil && rp.commits == 1 {
		r5["repair-after-revoke"] = "ok"
		b2, _ := rvBroker(t, ctx, link, rp.cred)
		s, e = rvState(ctx, b2, "current", "{}")
		r5["history-after-repair"] = fmt.Sprint(e == nil && s.Room != nil && s.Room.ResultID == rid && s.Room.ResultReviewed)
	} else {
		r5["repair-after-revoke"] = fmt.Sprintf("FAILED(err=%v approve=%v commits=%d)", rp.err, rp.approveErr, rp.commits)
	}
	outcome = "PASS"
	for k, x := range r5 {
		if x != "ok" && x != "true" && !(k == "state-receipt" && strings.HasPrefix(x, "true(")) {
			outcome = "FAIL"
		}
	}
	rvResultf(t, "R5", outcome, "%v", r5)

	outcome = "PASS"
	for _, ok := range r4 {
		if !ok {
			outcome = "FAIL"
		}
	}
	rvResultf(t, "R4", outcome, "result %s present (current projection + /v1/results acked + review receipt) %v", rvShort(rid), r4)
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		t.Fatal("harness: timeout")
	}
}

// ---- R3: opening a new room while the previous result is unreviewed -------

func TestP1ResultReviewP5ProcessNewRoom(t *testing.T) {
	bin := rvEnv(t)
	h := newRVHost(t)
	p := startRVP5(t, bin, h)
	defer p.stop()
	ctx, cancel := context.WithTimeout(context.Background(), 180*time.Second)
	defer cancel()
	rvDiscover(t, ctx, p, h)
	link := &testBoardLink{server: "127.0.0.1:28866"}
	board := strings.Repeat("b", 48)
	first := rvPairBoard(ctx, p, link, board, rvClass, rvLabel, 30*time.Second)
	if first.err != nil || first.approveErr != nil || first.commits != 1 {
		t.Fatalf("harness: initial pairing: %v approve=%v commits=%d", first.err, first.approveErr, first.commits)
	}
	b, a := rvBroker(t, ctx, link, first.cred)
	room, rid := rvPlayGame(t, ctx, p, h, b)
	s, e := rvState(ctx, b, "current", "{}")
	if e != nil || s.Room == nil || s.Room.ResultReviewed {
		t.Fatalf("harness: expected unreviewed results: %v", e)
	}
	boot := s.P5Boot

	s, e = rvState(ctx, b, "open", `{"game":"puzzle-bubble","seats":2,"durationMs":30000}`)
	if e != nil || s.Room == nil || s.Room.RoomID == room {
		cur, ce := rvState(ctx, b, "current", "{}")
		still := ce == nil && cur.Room != nil && cur.Room.RoomID == room && cur.Room.ReviewAvailable
		rvResultf(t, "R3", "BLOCKED", "new room open refused while result %s unreviewed: err=%v; previous result still current+reviewable=%v", rvShort(rid), e, still)
		return
	}
	newRoom := s.Room.RoomID
	hidden := s.Room.RoomID != room
	_, ce := rvCall(ctx, b, "confirm-result-review", rvConfirm(room, rid, boot))
	brokerOld := "accepted"
	if ce != nil {
		brokerOld = "refused"
	}
	u, fctx := rvFenced(t, ctx, a)
	var env resultReviewEnvelope
	readOld := "readable"
	if e = u.client.call(fctx, "result/review", map[string]string{"roomId": room}, true, &env); e != nil {
		readOld = fmt.Sprintf("unreadable(%d)", rvStatus(e))
	} else if env.Reviewed != nil && *env.Reviewed {
		readOld = "already-reviewed"
	}
	code, _, e := rvAdmin(ctx, p, "POST", "/v1/board/revoke", map[string]string{"boardId": board})
	if e != nil {
		t.Fatal("harness: revoke request", e)
	}
	rvResultf(t, "R3", "ALLOWED", "new room %s opened via broker while result %s unreviewed; current now phase=%s; old result hidden-from-current=%v; broker confirm-result-review(old room)=%s; P5 result/review(old room)=%s; admin revoke HTTP %d; stored=%v", rvShort(newRoom), rvShort(rid), s.Room.Phase, hidden, brokerOld, readOld, code, rvResultStored(ctx, p, room, rid))
}
