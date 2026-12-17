package nativeboard

// Bubble broker P1 process validation (test-only, 2026-12-17). CI copies this
// file into tools/serverpool-p5/internal/nativeboard at the pinned commit
// 94de67d93da9a783f8cd250651eab05e8af3b775. It is never part of a product
// build and no product file is modified.
//
// Outcome lines: "HOJA_RESULT <ID> <PASS|FAIL|OBSERVED> <detail>".
// A functional regression is logged as FAIL and the test keeps going (or
// returns); t.Fatal is reserved for harness errors (P5 binary missing or not
// starting, temp files, admin API setup).
//
// Seams used (all already exist in the pinned package; no product change):
//  1. P5 at 94de67d refuses a loopback board listener (board_lan.go uses
//     exactPrivate(bind)), so the board LAN API is bound to a private IPv4
//     that CI assigns to the loopback interface ("sudo ip addr add
//     <ip>/32 dev lo"). Traffic never leaves the host. The test refuses to
//     run if the address is not on a loopback-flagged interface. Because the
//     endpoint is private, the production client constructor New(c) (not the
//     newClient(c,true) loopback seam) is used throughout.
//  2. On non-Windows, SaveCredential/LoadCredential and the protected
//     journal (store_other.go) always fail. Broker.requestPair/claimPair and
//     NewManager therefore cannot complete here; that is recorded as
//     OBSERVED. Pairing is then completed with the same Client.RequestPair /
//     Client.ClaimPair calls the broker makes, and the broker is assembled as
//     &Broker{client,manager,credential} with the unexported
//     newManager(transport,intentStore) and an in-memory intentStore
//     (bubbleStore). Everything after pairing goes through Broker.run /
//     Broker.Serve, i.e. the pipeRequest path.
//  3. There is no game host in this harness (a verified host needs the
//     external game repository), so P5 refuses rooms/open with 409 ("no
//     verified compatible host"). That deterministically exercises the
//     durable intent, unresolved gating, retry (same command ID), explicit
//     recover (abandon) and P5-restart journal recovery paths. setup / ready
//     / start / invitation are only reachable as refusals (no current room).

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// bubbleStore is an in-memory intentStore (test seam for the DPAPI journal).
type bubbleStore struct {
	mu    sync.Mutex
	i     *Intent
	saves int
}

func (s *bubbleStore) Load() (*Intent, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.i == nil {
		return nil, nil
	}
	c := *s.i
	return &c, nil
}
func (s *bubbleStore) Save(i *Intent) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.saves++
	if i == nil {
		s.i = nil
		return nil
	}
	c := *i
	s.i = &c
	return nil
}
func (s *bubbleStore) get() (*Intent, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.i == nil {
		return nil, s.saves
	}
	c := *s.i
	return &c, s.saves
}

type bubbleLog struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *bubbleLog) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}
func (l *bubbleLog) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}

type bubbleP5 struct {
	t                                                 *testing.T
	bin, dir, cfg, boardCfg, state, admin, adminEP    string
	boardEP, pin                                      string
	cmd                                               *exec.Cmd
	done                                              chan struct{}
	log                                               *bubbleLog
}

func bubbleTail(s string) string {
	if len(s) > 800 {
		s = s[len(s)-800:]
	}
	return strings.ReplaceAll(s, "\n", " | ")
}

func bubbleErr(e error) string {
	if e == nil {
		return "err=nil"
	}
	var h HTTPError
	if errors.As(e, &h) {
		return "err=P5-HTTP-" + strconv.Itoa(h.Status)
	}
	return "err=" + strings.ReplaceAll(e.Error(), " ", "_")
}

func bubbleStatus(e error) int {
	var h HTTPError
	if e != nil && errors.As(e, &h) {
		return h.Status
	}
	return 0
}

// The board address must be a private IPv4 bound to a loopback interface.
func bubbleLoopbackPrivateIP(t *testing.T, ip string) bool {
	t.Helper()
	a, e := netip.ParseAddr(ip)
	if e != nil || !a.Is4() || !a.IsPrivate() {
		return false
	}
	want := net.ParseIP(ip)
	ifs, e := net.Interfaces()
	if e != nil {
		t.Fatal("HARNESS interfaces unavailable", e)
	}
	for _, i := range ifs {
		if i.Flags&net.FlagLoopback == 0 {
			continue
		}
		addrs, e := i.Addrs()
		if e != nil {
			continue
		}
		for _, x := range addrs {
			if n, ok := x.(*net.IPNet); ok && n.IP.Equal(want) {
				return true
			}
		}
	}
	return false
}

func bubbleFreeAddr(t *testing.T, host string) string {
	t.Helper()
	ln, e := net.Listen("tcp4", net.JoinHostPort(host, "0"))
	if e != nil {
		t.Fatal("HARNESS free port unavailable", e)
	}
	a := ln.Addr().String()
	_ = ln.Close()
	return a
}

func bubbleDial(addr string) bool {
	c, e := net.DialTimeout("tcp4", addr, 200*time.Millisecond)
	if e != nil {
		return false
	}
	_ = c.Close()
	return true
}

// Synthetic self-signed ECDSA certificate with the board IP as IP SAN.
func bubbleCert(t *testing.T, dir, ip string) (string, string, string) {
	t.Helper()
	priv, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if e != nil {
		t.Fatal("HARNESS key generation", e)
	}
	serial, e := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 62))
	if e != nil {
		t.Fatal("HARNESS serial", e)
	}
	serial.Add(serial, big.NewInt(1))
	now := time.Now()
	tmpl := &x509.Certificate{
		SerialNumber:          serial,
		Subject:               pkix.Name{CommonName: "hoja-bubble-synthetic"},
		NotBefore:             now.Add(-time.Hour),
		NotAfter:              now.Add(48 * time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		IPAddresses:           []net.IP{net.ParseIP(ip)},
	}
	der, e := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &priv.PublicKey, priv)
	if e != nil {
		t.Fatal("HARNESS certificate", e)
	}
	keyDER, e := x509.MarshalPKCS8PrivateKey(priv)
	if e != nil {
		t.Fatal("HARNESS key encoding", e)
	}
	cp := filepath.Join(dir, "board-cert.pem")
	kp := filepath.Join(dir, "board-key.pem")
	if e = os.WriteFile(cp, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0600); e != nil {
		t.Fatal("HARNESS write cert", e)
	}
	if e = os.WriteFile(kp, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER}), 0600); e != nil {
		t.Fatal("HARNESS write key", e)
	}
	sum := sha256.Sum256(der)
	return cp, kp, hex.EncodeToString(sum[:])
}

// P5 94de67d config format: main -config is Config{adminToken,servers,
// allowLoopback}; -board-config is exactly {bind,cert,key} (unknown fields
// are rejected). One synthetic enrollment without control endpoint keeps
// openMain valid while guaranteeing no verified game host.
func startBubbleP5(t *testing.T, bin, ip string) *bubbleP5 {
	t.Helper()
	dir := t.TempDir()
	p := &bubbleP5{t: t, bin: bin, dir: dir, admin: strings.Repeat("a", 64), state: filepath.Join(dir, "p5-state.json")}
	p.boardEP = bubbleFreeAddr(t, ip)
	cp, kp, pin := bubbleCert(t, dir, ip)
	p.pin = pin
	write := func(name string, v any) string {
		t.Helper()
		raw, e := json.Marshal(v)
		if e != nil {
			t.Fatal("HARNESS config encoding", e)
		}
		path := filepath.Join(dir, name)
		if e = os.WriteFile(path, raw, 0600); e != nil {
			t.Fatal("HARNESS config write", e)
		}
		return path
	}
	p.cfg = write("p5-main.json", map[string]any{
		"adminToken": p.admin,
		"servers": map[string]any{
			"bubble-host": map[string]any{"network": "synthetic", "capacity": 2, "qualified": false, "externalUsed": 0, "games": map[string]int{"puzzle-bubble": 2}},
		},
	})
	p.boardCfg = write("p5-board.json", map[string]string{"bind": p.boardEP, "cert": cp, "key": kp})
	p.start()
	return p
}

func (p *bubbleP5) start() {
	t := p.t
	t.Helper()
	p.adminEP = bubbleFreeAddr(t, "127.0.0.1")
	p.log = &bubbleLog{}
	cmd := exec.Command(p.bin, "-mode", "main", "-listen", p.adminEP, "-config", p.cfg, "-state", p.state, "-board-config", p.boardCfg)
	cmd.Stdout = p.log
	cmd.Stderr = p.log
	if e := cmd.Start(); e != nil {
		t.Fatal("HARNESS P5 start", e)
	}
	done := make(chan struct{})
	go func() { _ = cmd.Wait(); close(done) }()
	p.cmd = cmd
	p.done = done
	until := time.Now().Add(15 * time.Second)
	for {
		select {
		case <-done:
			p.cmd = nil
			t.Fatal("HARNESS P5 exited during start: " + bubbleTail(p.log.String()))
		default:
		}
		if strings.Contains(p.log.String(), "BOARD_READY") && bubbleDial(p.adminEP) && bubbleDial(p.boardEP) {
			return
		}
		if time.Now().After(until) {
			t.Fatal("HARNESS P5 did not become ready: " + bubbleTail(p.log.String()))
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func (p *bubbleP5) stop() {
	if p.cmd == nil {
		return
	}
	_ = p.cmd.Process.Kill()
	<-p.done
	p.cmd = nil
}

// Local administrator API (loopback HTTP, bearer admin token).
func (p *bubbleP5) local(ctx context.Context, path string, v any, out any) error {
	raw, e := json.Marshal(v)
	if e != nil {
		return e
	}
	q, e := http.NewRequestWithContext(ctx, "POST", "http://"+p.adminEP+path, bytes.NewReader(raw))
	if e != nil {
		return e
	}
	q.Header.Set("Authorization", "Bearer "+p.admin)
	q.Header.Set("Content-Type", "application/json")
	res, e := (&http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{Proxy: nil}}).Do(q)
	if e != nil {
		return e
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return HTTPError{res.StatusCode}
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(io.LimitReader(res.Body, 4096)).Decode(out)
}

func TestP1BubbleP5Process(t *testing.T) {
	bin := os.Getenv("HOJA_BUBBLE_P5_BIN")
	if bin == "" {
		t.Skip("opt-in P5 process integration: HOJA_BUBBLE_P5_BIN not set")
	}
	if runtime.GOOS == "windows" {
		t.Skip("Linux CI harness only")
	}
	if !filepath.IsAbs(bin) {
		t.Fatal("HARNESS absolute P5 binary path required")
	}
	if _, e := os.Stat(bin); e != nil {
		t.Fatal("HARNESS P5 binary unavailable", e)
	}
	ip := os.Getenv("HOJA_BUBBLE_BOARD_IP")
	if ip == "" {
		ip = "10.254.77.1"
	}
	if !bubbleLoopbackPrivateIP(t, ip) {
		t.Fatal("HARNESS private IPv4 " + ip + " is not assigned to a loopback interface (CI: sudo ip addr add " + ip + "/32 dev lo)")
	}
	p := startBubbleP5(t, bin, ip)
	t.Cleanup(p.stop)
	ctx, cancel := context.WithTimeout(context.Background(), 180*time.Second)
	defer cancel()

	res := func(id, outcome, detail string) { t.Helper(); t.Logf("HOJA_RESULT %s %s %s", id, outcome, detail) }
	check := func(id string, ok bool, detail string) {
		t.Helper()
		if ok {
			res(id, "PASS", detail)
		} else {
			res(id, "FAIL", detail)
		}
	}
	var seq uint64
	call := func(b *Broker, op, args string) (any, error) {
		seq++
		return b.run(ctx, pipeRequest{ID: seq, Op: op, Args: json.RawMessage(args)})
	}
	class, label := "bubble-class", "Bubble Synthetic"
	openWindow := func() string {
		t.Helper()
		var v struct {
			Code string `json:"code"`
		}
		if e := p.local(ctx, "/v1/board/pair/open", map[string]string{"classId": class, "classLabel": label}, &v); e != nil || len(v.Code) != 8 {
			t.Fatal("HARNESS admin pair open", e)
		}
		return v.Code
	}
	approve := func(req, board, classID string) error {
		return p.local(ctx, "/v1/board/pair/approve", map[string]string{"requestId": req, "boardId": board, "classId": classID}, nil)
	}
	pairArgsJSON := func(ep, pin, code string) string {
		raw, _ := json.Marshal(map[string]string{"endpoint": ep, "pin": pin, "code": code})
		return string(raw)
	}
	_, boardPort, _ := net.SplitHostPort(p.boardEP)
	loop := net.JoinHostPort("127.0.0.1", boardPort)
	boardID, e := ID()
	if e != nil {
		t.Fatal("HARNESS board ID", e)
	}
	otherBoard, e := ID()
	if e != nil {
		t.Fatal("HARNESS board ID", e)
	}

	// B00: the pinned cmd/boardnative entry point cannot open a profile off Windows.
	{
		b, e := OpenBroker(t.TempDir())
		if b != nil {
			b.Close()
		}
		res("B00", "OBSERVED", "OpenBroker on "+runtime.GOOS+" "+bubbleErr(e)+" (DPAPI profile store is Windows-only; broker driven in-process below)")
	}

	un := &Broker{}
	// B01: unpaired identity is paired:false.
	{
		v, e := call(un, "identity", "{}")
		m, ok := v.(map[string]bool)
		_, has := m["paired"]
		check("B01", e == nil && ok && len(m) == 1 && has && !m["paired"], "unpaired identity returns {paired:false} "+bubbleErr(e))
	}
	// B02: unpaired board refuses current/open/pair-claim.
	{
		_, e1 := call(un, "current", "{}")
		_, e2 := call(un, "open", `{"seats":2,"durationMs":60000}`)
		_, e3 := call(un, "pair-claim", "{}")
		check("B02", e1 != nil && e2 != nil && e3 != nil, "unpaired current/open/pair-claim refused")
	}
	code1 := openWindow()
	// B03: production pairing refuses a loopback endpoint.
	{
		_, e := call(un, "pair-request", pairArgsJSON(loop, p.pin, code1))
		check("B03", e != nil && un.client == nil && un.manager == nil, "loopback endpoint refused by broker pair-request "+bubbleErr(e))
	}
	// B04: malformed pair-request/pair-claim arguments refused.
	{
		bad := []string{
			`{"endpoint":"` + p.boardEP + `","pin":"` + p.pin + `"}`,
			`{"endpoint":"` + p.boardEP + `","pin":"` + p.pin + `","code":"` + code1 + `","boardId":"` + boardID + `"}`,
			`{"endpoint":"` + p.boardEP + `","pin":null,"code":"` + code1 + `"}`,
			`{"endpoint":"` + p.boardEP + `","pin":"` + p.pin + `","code":"` + code1 + `","code":"` + code1 + `"}`,
			`[]`,
		}
		refused := 0
		for _, a := range bad {
			if _, e := call(un, "pair-request", a); e != nil {
				refused++
			}
		}
		if _, e := call(un, "pair-claim", `{"x":1}`); e != nil {
			refused++
		}
		check("B04", refused == len(bad)+1 && un.client == nil, fmt.Sprintf("malformed pairing args refused %d/%d", refused, len(bad)+1))
	}
	// B05: real private endpoint via broker pair-request on non-Windows.
	{
		v, e := call(un, "pair-request", pairArgsJSON(p.boardEP, p.pin, code1))
		if e != nil && un.client == nil {
			res("B05", "OBSERVED", "broker pair-request stops at SaveCredential before any P5 request on "+runtime.GOOS+" "+bubbleErr(e))
		} else {
			res("B05", "OBSERVED", fmt.Sprintf("broker pair-request returned ok=%v client=%v", e == nil && v != nil, un.client != nil))
		}
	}
	cred0 := Credential{Endpoint: p.boardEP, Pin: p.pin, BoardID: boardID}
	// B06: production client accepts the private endpoint and refuses loopback.
	clPair, e := New(cred0)
	{
		loopCred := cred0
		loopCred.Endpoint = loop
		_, eLoop := New(loopCred)
		check("B06", e == nil && eLoop != nil, "New(private) "+bubbleErr(e)+"; New(loopback) refused="+strconv.FormatBool(eLoop != nil))
	}
	if e != nil {
		res("B99", "FAIL", "cannot continue without production client")
		return
	}
	defer clPair.Close()
	// B07: wrong certificate pin refused by TLS before any HTTP exchange.
	{
		bad := cred0
		bad.Pin = strings.Repeat("f", 64)
		if bad.Pin == p.pin {
			bad.Pin = strings.Repeat("e", 64)
		}
		cl, e := New(bad)
		if e == nil {
			_, e = cl.RequestPair(ctx, code1)
			cl.Close()
			check("B07", e != nil && bubbleStatus(e) == 0, "wrong pin pair request refused at TLS "+bubbleErr(e))
		} else {
			res("B07", "FAIL", "client construction with wrong pin "+bubbleErr(e))
		}
	}
	// B08: malformed code refused locally (no request).
	{
		_, e := clPair.RequestPair(ctx, "12ab")
		check("B08", e != nil && bubbleStatus(e) == 0, "non-8-digit code refused locally "+bubbleErr(e))
	}
	// B09: wrong code refused by P5 (403).
	{
		wrong := "00000000"
		if wrong == code1 {
			wrong = "11111111"
		}
		_, e := clPair.RequestPair(ctx, wrong)
		check("B09", bubbleStatus(e) == 403, "wrong pairing code refused "+bubbleErr(e))
	}
	// B10: correct code still works after the refused attempts above.
	pr, e := clPair.RequestPair(ctx, code1)
	check("B10", e == nil && hexN(pr.RequestID, 48) && hexN(pr.Claim, 64), "pair request accepted; window survived refused attempts "+bubbleErr(e))
	if e != nil {
		return
	}
	// B11: claim before administrator approval refused (and not consumed).
	{
		_, e := clPair.ClaimPair(ctx, pr)
		check("B11", bubbleStatus(e) == 403, "claim before approval refused "+bubbleErr(e))
	}
	// B12: approval with wrong class or wrong board refused; correct one accepted.
	{
		e1 := approve(pr.RequestID, boardID, "other-class")
		e2 := approve(pr.RequestID, otherBoard, class)
		e3 := approve(pr.RequestID, boardID, class)
		check("B12", e1 != nil && e2 != nil && e3 == nil, "approve wrong class "+bubbleErr(e1)+"; wrong board "+bubbleErr(e2)+"; correct "+bubbleErr(e3))
		if e3 != nil {
			return
		}
	}
	// B13/B14: broker pair-claim on non-Windows: P5 claim succeeds, local
	// credential storage fails, board must not become active.
	{
		b0 := &Broker{client: clPair, credential: cred0, pending: &pr}
		v, e := call(b0, "pair-claim", "{}")
		if e == nil {
			res("B13", "OBSERVED", fmt.Sprintf("broker pair-claim succeeded on %s (unexpected without DPAPI) data=%T", runtime.GOOS, v))
		} else {
			iv, ie := call(b0, "identity", "{}")
			im, _ := iv.(map[string]bool)
			_, has := im["paired"]
			check("B13", b0.manager == nil && ie == nil && has && !im["paired"], "storage failure after claim leaves board inactive "+bubbleErr(e))
		}
		_, e2 := call(b0, "pair-claim", "{}")
		res("B14", "OBSERVED", "second broker pair-claim after storage failure "+bubbleErr(e2)+" (P5 claim is single-use; token from first claim is unrecoverable, re-pair required)")
	}
	// B15: re-pair the same board/class (token-loss recovery) via the broker's client calls.
	code2 := openWindow()
	pr2, e := clPair.RequestPair(ctx, code2)
	if e == nil {
		if ea := approve(pr2.RequestID, boardID, class); ea != nil {
			e = ea
		}
	}
	var cred Credential
	if e == nil {
		cred, e = clPair.ClaimPair(ctx, pr2)
	}
	check("B15", e == nil && hexN(cred.Token, 64) && cred.BoardID == boardID && cred.ClassID == class && cred.ClassLabel == label && cred.Endpoint == p.boardEP, "re-pair same board/class after lost claim "+bubbleErr(e))
	if e != nil {
		return
	}
	// B16: wrong token / other board / mismatched class do not authenticate.
	{
		muts := []func(*Credential){
			func(c *Credential) { c.Token = strings.Repeat("9", 64) },
			func(c *Credential) { c.BoardID = otherBoard },
			func(c *Credential) { c.ClassID = "other-class" },
		}
		refused := 0
		detail := ""
		for _, mut := range muts {
			c := cred
			mut(&c)
			cl, e := New(c)
			if e != nil {
				detail += " new:" + bubbleErr(e)
				continue
			}
			_, e = cl.Me(ctx)
			cl.Close()
			detail += " " + bubbleErr(e)
			if e != nil {
				refused++
			}
		}
		check("B16", refused == len(muts), fmt.Sprintf("wrong token/board/class refused %d/%d%s", refused, len(muts), detail))
	}

	store := &bubbleStore{}
	cl, e := New(cred)
	if e != nil {
		res("B99", "FAIL", "paired credential rejected by New "+bubbleErr(e))
		return
	}
	mgr, e := newManager(cl, store)
	if e != nil {
		t.Fatal("HARNESS in-memory manager", e)
	}
	b := &Broker{client: cl, manager: mgr, credential: cred}
	want := Identity{BoardID: boardID, ClassID: class, ClassLabel: label}
	// B17: identity through Broker.run.
	{
		v, e := call(b, "identity", "{}")
		id, ok := v.(Identity)
		check("B17", e == nil && ok && id == want, "paired identity via run "+bubbleErr(e))
	}
	// B18: pair-request while paired refused.
	{
		_, e := call(b, "pair-request", pairArgsJSON(p.boardEP, p.pin, "12345678"))
		check("B18", e != nil && b.manager == mgr, "pair-request while paired refused "+bubbleErr(e))
	}
	// B19: current through Broker.run.
	boot1 := ""
	{
		v, e := call(b, "current", "{}")
		s, ok := v.(SafeState)
		check("B19", e == nil && ok && s.Kind == "native-board-state-v1" && hexN(s.P5Boot, 48) && s.Revision > 0 && s.ControlReady && !s.Unresolved && s.Room == nil, "current: no room, control ready "+bubbleErr(e))
		boot1 = s.P5Boot
	}
	fakeRoom, e := ID()
	if e != nil {
		t.Fatal("HARNESS room ID", e)
	}
	// B20: invalid arguments refused without journaling any intent.
	{
		invalid := [][2]string{
			{"current", `{"x":1}`},
			{"current", `[]`},
			{"recover", `{"a":1}`},
			{"retry", `null`},
			{"open", `{"seats":1,"durationMs":60000}`},
			{"open", `{"seats":151,"durationMs":60000}`},
			{"open", `{"seats":2,"durationMs":9999}`},
			{"open", `{"seats":2,"durationMs":300001}`},
			{"open", `{"seats":"2","durationMs":60000}`},
			{"open", `{"seats":2.5,"durationMs":60000}`},
			{"open", `{"game":"chess","seats":2,"durationMs":60000}`},
			{"open", `{"game":"infinite-stairs","seats":2,"durationMs":60000}`},
			{"open", `{"game":"puzzle-bubble","seats":2,"durationMs":60000,"mode":"team"}`},
			{"open", `{"seats":2}`},
			{"setup", `{}`},
			{"ready", `{"roomId":null}`},
			{"start", `{"roomId":"` + fakeRoom + `","extra":1}`},
			{"invitation", `{"roomId":"` + fakeRoom + `"}`},
			{"delete", `{}`},
		}
		refused := 0
		for _, q := range invalid {
			if _, e := call(b, q[0], q[1]); e != nil {
				refused++
			}
		}
		in, saves := store.get()
		check("B20", refused == len(invalid) && in == nil && saves == 0, fmt.Sprintf("invalid args/ops refused %d/%d, journal saves=%d", refused, len(invalid), saves))
	}
	// B21: setup/ready/start for a room that is not current refused, no intent.
	{
		refused := 0
		for _, op := range []string{"setup", "ready", "start"} {
			if _, e := call(b, op, `{"roomId":"`+fakeRoom+`"}`); e != nil {
				refused++
			}
		}
		in, saves := store.get()
		check("B21", refused == 3 && in == nil && saves == 0, fmt.Sprintf("setup/ready/start without current room refused %d/3, journal saves=%d", refused, saves))
	}
	// B22: invitation without a current room refused.
	{
		_, e := call(b, "invitation", `{"roomId":"`+fakeRoom+`","p5Boot":"`+boot1+`"}`)
		check("B22", e != nil, "invitation without current room refused "+bubbleErr(e))
	}
	// B23: valid puzzle-bubble open (legacy two-key form). No verified host:
	// P5 refuses, but the intent must have been journaled before sending.
	{
		_, e := call(b, "open", `{"seats":2,"durationMs":60000}`)
		in, _ := store.get()
		if e == nil {
			res("B23", "OBSERVED", "P5 accepted open without a verified game host; remaining recovery checks not applicable")
			return
		}
		ok := in != nil && in.Action == "open" && in.Open != nil && in.Command == nil && in.Open.Game == "puzzle-bubble" && in.Open.Seats == 2 && in.Open.DurationMS == 60000 && in.Open.Mode == "individual" && in.Open.Scope == "private" && in.Boot == boot1 && hexN(in.Open.CommandID, 48)
		check("B23", ok, "open refused by P5 without host ("+bubbleErr(e)+"); intent journaled before send="+strconv.FormatBool(in != nil))
		if in == nil {
			return
		}
	}
	first, _ := store.get()
	if first == nil || first.Open == nil {
		res("B99", "FAIL", "journaled open intent malformed; recovery checks not applicable")
		return
	}
	firstID := first.Open.CommandID
	// B24: new mutations blocked while unresolved; same intent kept.
	{
		_, e1 := call(b, "open", `{"game":"puzzle-bubble","seats":3,"durationMs":60000}`)
		_, e2 := call(b, "setup", `{"roomId":"`+fakeRoom+`"}`)
		in, _ := store.get()
		check("B24", e1 != nil && e2 != nil && in != nil && in.Open != nil && in.Open.CommandID == firstID && in.Open.Seats == 2, "open/setup while unresolved refused; original intent kept")
	}
	// B25: current reports unresolved / missing receipt, control not ready.
	{
		v, e := call(b, "current", "{}")
		s, ok := v.(SafeState)
		check("B25", e == nil && ok && s.Unresolved && s.Recovery == "missing" && !s.ControlReady && s.P5Boot == boot1, fmt.Sprintf("unresolved state unresolved=%v recovery=%q controlReady=%v %s", s.Unresolved, s.Recovery, s.ControlReady, bubbleErr(e)))
	}
	// B26: explicit retry resends the same command ID (no new ID manufactured).
	{
		_, e := call(b, "retry", "{}")
		in, _ := store.get()
		rs, re := cl.ReceiptState(ctx, firstID)
		check("B26", e != nil && in != nil && in.Open != nil && in.Open.CommandID == firstID && in.Boot == boot1 && re == nil && rs.State == "missing", "retry resent original ID, still refused "+bubbleErr(e)+"; receipt="+rs.State)
	}
	// B27: native broker restart reloads the journaled intent.
	cl.Close()
	cl2, e := New(cred)
	if e != nil {
		res("B99", "FAIL", "client re-creation "+bubbleErr(e))
		return
	}
	defer cl2.Close()
	mgr2, e := newManager(cl2, store)
	if e != nil {
		t.Fatal("HARNESS in-memory manager reload", e)
	}
	b2 := &Broker{client: cl2, manager: mgr2, credential: cred}
	{
		v, e := call(b2, "current", "{}")
		s, ok := v.(SafeState)
		_, eo := call(b2, "open", `{"seats":2,"durationMs":60000}`)
		check("B27", e == nil && ok && s.Unresolved && s.Recovery == "missing" && eo != nil, "restarted broker reloads unresolved intent and keeps gating "+bubbleErr(e))
	}
	// B28: explicit recover retires the missing command at P5 and clears the journal.
	{
		v, e := call(b2, "recover", "{}")
		s, ok := v.(SafeState)
		in, _ := store.get()
		rs, re := cl2.ReceiptState(ctx, firstID)
		check("B28", e == nil && ok && !s.Unresolved && s.ControlReady && in == nil && re == nil && rs.State == "abandoned", "recover abandons missing command; receipt="+rs.State+" "+bubbleErr(e))
	}
	// B29: boundary open (puzzle-bubble, 150 seats, 300000 ms) accepted locally,
	// refused by P5 (no host), intent retained for restart recovery.
	secondID := ""
	{
		_, e := call(b2, "open", `{"game":"puzzle-bubble","seats":150,"durationMs":300000}`)
		in, _ := store.get()
		ok := e != nil && in != nil && in.Open != nil && in.Open.Seats == 150 && in.Open.DurationMS == 300000 && in.Open.CommandID != firstID && in.Boot == boot1
		check("B29", ok, "boundary open journaled and refused by P5 "+bubbleErr(e))
		if in != nil && in.Open != nil {
			secondID = in.Open.CommandID
		}
	}
	// B30: P5 process restart; board binding persists.
	p.stop()
	p.start()
	cl2.Close() // drop idle connections to the killed process
	{
		v, e := call(b2, "identity", "{}")
		id, ok := v.(Identity)
		check("B30", e == nil && ok && id == want, "identity after P5 restart "+bubbleErr(e))
	}
	// B31: current after restart: new boot, missing-on-old-boot intent reconciled.
	boot2 := ""
	{
		v, e := call(b2, "current", "{}")
		s, ok := v.(SafeState)
		in, _ := store.get()
		boot2 = s.P5Boot
		check("B31", e == nil && ok && hexN(s.P5Boot, 48) && s.P5Boot != boot1 && !s.Unresolved && s.ControlReady && in == nil, fmt.Sprintf("restart recovery: newBoot=%v unresolved=%v journalCleared=%v %s", s.P5Boot != boot1, s.Unresolved, in == nil, bubbleErr(e)))
	}
	// B32: receipts are durable / scoped across the P5 restart.
	{
		r1, e1 := cl2.ReceiptState(ctx, firstID)
		ok := e1 == nil && r1.State == "abandoned" && r1.P5Boot == boot2
		d := "first=" + r1.State + " " + bubbleErr(e1)
		if secondID != "" {
			r2, e2 := cl2.ReceiptState(ctx, secondID)
			ok = ok && e2 == nil && r2.State == "missing" && r2.P5Boot == boot2
			d += "; second=" + r2.State + " " + bubbleErr(e2)
		}
		check("B32", ok, "abandoned tombstone survives restart, never-committed stays missing: "+d)
	}
	// B33: retry/recover with nothing pending are harmless.
	{
		v1, e1 := call(b2, "retry", "{}")
		v2, e2 := call(b2, "recover", "{}")
		s1, ok1 := v1.(SafeState)
		s2, ok2 := v2.(SafeState)
		_, saves := store.get()
		in, _ := store.get()
		check("B33", e1 == nil && e2 == nil && ok1 && ok2 && !s1.Unresolved && !s2.Unresolved && in == nil, fmt.Sprintf("retry/recover with no intent ok; journal saves=%d %s %s", saves, bubbleErr(e1), bubbleErr(e2)))
	}
	// B34: NDJSON pipe (Broker.Serve) with a leading UTF-8 BOM; sanitized errors, no secrets.
	{
		var out bytes.Buffer
		frames := "\xef\xbb\xbf" + `{"id":1,"op":"identity","args":{}}` + "\n" +
			`{"id":2,"op":"current","args":{}}` + "\n" +
			`{"id":3,"op":"open","args":{"seats":1,"durationMs":60000}}` + "\n"
		e := b2.Serve(strings.NewReader(frames), &out)
		lines := strings.Split(strings.TrimSpace(out.String()), "\n")
		type frame struct {
			ID    uint64          `json:"id"`
			OK    bool            `json:"ok"`
			Data  json.RawMessage `json:"data"`
			Error string          `json:"error"`
		}
		rs := make([]frame, 0, 3)
		for _, l := range lines {
			var f frame
			if json.Unmarshal([]byte(l), &f) == nil {
				rs = append(rs, f)
			}
		}
		noSecret := !strings.Contains(out.String(), cred.Token) && !strings.Contains(out.String(), pr.Claim) && !strings.Contains(out.String(), pr2.Claim) && !strings.Contains(out.String(), p.pin)
		ok := e == nil && len(rs) == 3 && rs[0].ID == 1 && rs[0].OK && rs[1].ID == 2 && rs[1].OK && rs[2].ID == 3 && !rs[2].OK && rs[2].Error == "operation-unavailable" && len(rs[2].Data) == 0 && noSecret
		check("B34", ok, fmt.Sprintf("pipe frames=%d noSecret=%v %s", len(rs), noSecret, bubbleErr(e)))
	}
	// B35: pipe refuses a non-increasing frame ID.
	{
		var out bytes.Buffer
		frames := `{"id":5,"op":"identity","args":{}}` + "\n" + `{"id":5,"op":"identity","args":{}}` + "\n"
		e := b2.Serve(strings.NewReader(frames), &out)
		n := len(strings.Split(strings.TrimSpace(out.String()), "\n"))
		check("B35", e != nil && n == 1, fmt.Sprintf("replayed frame ID ends the pipe after %d response(s) %s", n, bubbleErr(e)))
	}
	// B36: administrator revocation; the broker's identity/current fail closed.
	{
		if e := p.local(ctx, "/v1/board/revoke", map[string]string{"boardId": boardID}, nil); e != nil {
			t.Fatal("HARNESS admin revoke", e)
		}
		_, e1 := call(b2, "identity", "{}")
		_, e2 := call(b2, "current", "{}")
		check("B36", bubbleStatus(e1) == 403 && (bubbleStatus(e2) == 403 || bubbleStatus(e2) == 409), "revoked board refused (P5 94de67d maps current auth failure to 409 state-unavailable) identity "+bubbleErr(e1)+" current "+bubbleErr(e2))
	}
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		t.Fatal("HARNESS overall timeout")
	}
}
