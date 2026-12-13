package main

// Independent audit reproductions (not part of the candidate branch).

import (
	"bufio"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/json"
	"math/big"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
)

func boundFixture(t *testing.T) (*Main, *identity, string, string, string, string, string) {
	m, _, path := fixtureMain(t)
	srv, ident := fixtureServer(t, []byte(strings.Repeat("*", 32)))
	t.Cleanup(srv.Close)
	c := m.cfg.Servers["s1"]
	c.Games[boundGame] = 30
	m.cfg.Servers["s1"] = c
	addr := strings.TrimPrefix(srv.URL, "http://")
	if e := m.discover("s1", addr); e != nil {
		t.Fatal(e)
	}
	id, prior, session, digest := strings.Repeat("a", 48), strings.Repeat("b", 48), strings.Repeat("c", 48), strings.Repeat("d", 64)
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	must(m.reserve(Room{ID: id, Server: "s1", Game: boundGame, Seats: 2}))
	must(m.bindIntent(id, "s1", "boot1", prior, digest))
	must(m.bindGame(id, "s1", "boot1", session, digest))
	must(m.start(id, bindingProof{"s1", "boot1", session}))
	return m, ident, addr, path, id, session, digest
}

func resultPayload(id, session, rules string) json.RawMessage {
	raw := json.RawMessage(`{"round":1,"reason":"time-limit","rows":[{"id":"p1"},{"id":"p2"}]}`)
	sum := sha256.Sum256(raw)
	record, _ := json.Marshal(map[string]any{"schema": 1, "resultId": session + "-1", "sessionId": session, "gameId": boundGame, "round": 1, "rulesBuild": rules, "digest": hex.EncodeToString(sum[:]), "result": raw})
	p, _ := json.Marshal(map[string]any{"schema": 1, "reservationId": id, "recordJson": string(record)})
	return p
}

// AUDIT-1: game finished and result is durable on the host, but the host process
// restarts (new boot) before P5 stores it. P5 can never accept that result.
func TestAuditResultLostAfterHostRebootBeforeFetch(t *testing.T) {
	m, ident, addr, _, id, session, digest := boundFixture(t)
	ident.Boot = "boot2" // game host process restarted after writing its result file
	if e := m.discover("s1", addr); e != nil {
		t.Fatal(e)
	}
	p := resultPayload(id, session, digest)
	e1 := m.result("s1", id, session+"-1", p, bindingProof{"s1", "boot1", session})
	e2 := m.result("s1", id, session+"-1", p, bindingProof{"s1", "boot2", session})
	t.Logf("old-boot proof: %v | new-boot proof: %v", e1, e2)
	if e1 == nil || e2 == nil {
		t.Fatal("expected loss not reproduced")
	}
	// Also: the room stays !Complete with a stale epoch, so the server is ineligible forever.
	m.mu.RLock()
	elig := m.eligibleLocked("s1")
	m.mu.RUnlock()
	t.Logf("server eligible after reboot with orphaned room: %v", elig)
}

// AUDIT-2: revision is incremented in memory without persistence (score-only
// roster update, discover). After restart the revision goes backwards and the
// same number is later reused for a different state.
func TestAuditRevisionRegressesAfterRestart(t *testing.T) {
	m, _, _, path, id, session, _ := boundFixture(t)
	proof := bindingProof{"s1", "boot1", session}
	if e := m.roster("s1", id, []string{"p1", "p2"}, 10, 1, proof); e != nil {
		t.Fatal(e)
	}
	for i := 2; i <= 6; i++ {
		if e := m.roster("s1", id, []string{"p1", "p2"}, 10+i, uint64(i), proof); e != nil {
			t.Fatal(e)
		}
	}
	seen := m.snapshot()["revision"].(uint64)
	n, e := openMain(path, m.cfg)
	if e != nil {
		t.Fatal(e)
	}
	after := n.snapshot()["revision"].(uint64)
	t.Logf("revision observed by clients before restart=%d, after restart=%d", seen, after)
	if after >= seen {
		t.Fatal("no regression")
	}
}

func selfSigned(t *testing.T) tls.Certificate {
	k, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	tpl := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "t"}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour), IPAddresses: []net.IP{net.ParseIP("127.0.0.1")}}
	der, _ := x509.CreateCertificate(rand.Reader, tpl, tpl, &k.PublicKey, k)
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: k}
}

// AUDIT-3 (cleared): suspected ReadTimeout=5s cancelling long-lived SSE. Verified it does NOT.
func TestAuditDisplaySSEStreamDiesAtReadTimeout(t *testing.T) {
	m, _, _ := fixtureMain(t)
	d, e := newDisplay(m, displayConfig{Bind: "192.168.1.1:28863", ReadToken: strings.Repeat("9", 48), Cert: "c", Key: "k", Sources: map[string]string{"s1": "192.168.1.2:28862"}})
	if e != nil {
		t.Fatal(e)
	}
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	// identical server parameters to openDisplay (display.go)
	srv := &http.Server{Handler: d.handler(), TLSConfig: &tls.Config{Certificates: []tls.Certificate{selfSigned(t)}, MinVersion: tls.VersionTLS12}, ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 5 * time.Second, IdleTimeout: 10 * time.Second, MaxHeaderBytes: 8192}
	go srv.ServeTLS(ln, "", "")
	defer srv.Close()
	conn, e := tls.Dial("tcp", ln.Addr().String(), &tls.Config{InsecureSkipVerify: true})
	if e != nil {
		t.Fatal(e)
	}
	defer conn.Close()
	start := time.Now()
	_, _ = conn.Write([]byte("GET /display/v1/events HTTP/1.1\r\nHost: 192.168.1.1:28863\r\nAuthorization: Bearer " + strings.Repeat("9", 48) + "\r\n\r\n"))
	_ = conn.SetReadDeadline(time.Now().Add(14 * time.Second))
	br := bufio.NewReader(conn)
	lines := 0
	for {
		l, err := br.ReadString('\n')
		if err != nil {
			break
		}
		if strings.HasPrefix(l, "data:") || strings.HasPrefix(l, ":") {
			lines++
		}
	}
	dur := time.Since(start)
	t.Logf("SSE stream ended after %v with %d events/heartbeats", dur.Round(100*time.Millisecond), lines)
	if dur < 13*time.Second {
		t.Fatal("stream ended early")
	}
}

