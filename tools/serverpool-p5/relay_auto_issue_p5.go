package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Automatic relay credentials, P5 side (candidate/relay-auto-issue-*).
//
// The board receives a one-time P5 ticket from the issuance Edge Function
// during pairing and hands it, with the sealed relay key and session, to P5
// over the authenticated USB board API (POST /board/v1/relay/provision).
// P5 claims its own Auth session with the ticket, writes the existing
// private-realtime-v2 session file itself (no teacher import, no file
// moving) and keeps the session alive: refresh ahead of expiry, lease
// renewal, and an access_token push on a long-running Realtime channel.
// No secret key exists here: only the project URL and publishable key.
const (
	p5RelayIssuePath     = "/functions/v1/hoja-relay-issue-trial"
	p5RelayAuthFile      = "relay-auth.json"
	p5RelayRefreshAhead  = 5 * time.Minute
	p5RelayLeaseAhead    = 7 * 24 * time.Hour
	p5RelayLeaseRetryGap = 6 * time.Hour
	p5RelayMaxReply      = 16384
)

var (
	errP5RelayDenied      = errors.New("relay pairing not accepted")
	errP5RelayUnavailable = errors.New("relay issuance unavailable")
)

type p5RelayGrant struct {
	Version      int    `json:"version"`
	Endpoint     string `json:"endpoint"`
	Publishable  string `json:"publishable"`
	Session      string `json:"session"`
	Side         string `json:"side"`
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	LeaseUntil   int64  `json:"leaseUntil"`
	RenewedAt    int64  `json:"renewedAt"`
}

func p5Opaque(s string) bool {
	if len(s) < 8 || len(s) > 512 {
		return false
	}
	for _, c := range s {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-') {
			return false
		}
	}
	return true
}
func (g p5RelayGrant) config() privateRelayConfig {
	return privateRelayConfig{g.Endpoint, g.Publishable, g.AccessToken, g.Session}
}
func (g p5RelayGrant) shapeValid() bool {
	_, ok := p5Claims(g.AccessToken)
	return g.Version == 1 && g.Side == "p5" && p5Opaque(g.RefreshToken) && g.LeaseUntil > 0 && hex48(g.Session) && ok &&
		p5RelayEndpointOK(g.Endpoint, g.Publishable)
}

func p5RelayEndpointOK(endpoint, publishable string) bool {
	u, e := url.Parse(endpoint)
	if e != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || u.ForceQuery || u.Host != u.Hostname() || !strings.HasSuffix(u.Hostname(), ".supabase.co") {
		return false
	}
	project := strings.TrimSuffix(u.Hostname(), ".supabase.co")
	return len(project) == 20 && strings.Trim(project, "abcdefghijklmnopqrstuvwxyz0123456789") == "" &&
		strings.HasPrefix(publishable, "sb_publishable_") && len(publishable) <= 256 && p5Opaque(strings.TrimPrefix(publishable, "sb_publishable_"))
}

type p5TokenClaims struct {
	Sub     string `json:"sub"`
	Session string `json:"session_id"`
	Role    string `json:"role"`
	Exp     int64  `json:"exp"`
}

func p5Claims(jwt string) (p5TokenClaims, bool) {
	var c p5TokenClaims
	p := strings.Split(jwt, ".")
	if len(p) != 3 || len(jwt) > 8192 || p[0] == "" || p[2] == "" {
		return c, false
	}
	b, e := base64.RawURLEncoding.DecodeString(p[1])
	if e != nil || json.Unmarshal(b, &c) != nil {
		return c, false
	}
	return c, c.Role == "authenticated" && c.Sub != "" && c.Session != "" && c.Exp > 0
}

// Must equal the broker's relayBinding: SHA-256 over the board ID only.
func p5RelayBinding(boardID string) string {
	s := sha256.Sum256([]byte("hoja-relay-binding-v1\n" + boardID))
	return hex.EncodeToString(s[:])
}

// ------------------------------------------------------------- client ----

type p5RelayAPI interface {
	Claim(ctx context.Context, ticket, binding string) (p5RelayGrant, error)
	Refresh(ctx context.Context, g p5RelayGrant) (p5RelayGrant, error)
	Renew(ctx context.Context, g p5RelayGrant) (int64, error)
	Revoke(ctx context.Context, g p5RelayGrant) error
}

type p5RelayHTTP struct {
	Endpoint, Publishable string
	Client                *http.Client
}

func (c p5RelayHTTP) client() *http.Client {
	if c.Client != nil {
		return c.Client
	}
	t := &http.Transport{Proxy: nil, TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12}, TLSHandshakeTimeout: 5 * time.Second, ResponseHeaderTimeout: 10 * time.Second, DisableKeepAlives: true}
	return &http.Client{Transport: t, Timeout: 20 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return errP5RelayUnavailable }}
}

func (c p5RelayHTTP) post(ctx context.Context, path, bearer string, body any) (int, []byte, error) {
	if !p5RelayEndpointOK(c.Endpoint, c.Publishable) {
		return 0, nil, errP5RelayUnavailable
	}
	raw, e := json.Marshal(body)
	if e != nil {
		return 0, nil, errP5RelayUnavailable
	}
	defer clear(raw)
	req, e := http.NewRequestWithContext(ctx, http.MethodPost, c.Endpoint+path, bytes.NewReader(raw))
	if e != nil {
		return 0, nil, errP5RelayUnavailable
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("apikey", c.Publishable)
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	resp, e := c.client().Do(req)
	if e != nil {
		return 0, nil, errP5RelayUnavailable
	}
	defer resp.Body.Close()
	out, e := io.ReadAll(io.LimitReader(resp.Body, p5RelayMaxReply+1))
	if e != nil || len(out) > p5RelayMaxReply {
		return 0, nil, errP5RelayUnavailable
	}
	return resp.StatusCode, out, nil
}

func p5StatusErr(st int) error {
	if st == 401 || st == 403 || st == 410 {
		return errP5RelayDenied
	}
	return errP5RelayUnavailable
}

// strict top-level object with exactly these keys
func p5Strict(raw []byte, keys []string, out any) bool {
	if uniqueControlJSON(raw) != nil {
		return false
	}
	var f map[string]json.RawMessage
	if json.Unmarshal(raw, &f) != nil || len(f) != len(keys) {
		return false
	}
	for _, k := range keys {
		if _, ok := f[k]; !ok {
			return false
		}
	}
	return json.Unmarshal(raw, out) == nil
}

func (c p5RelayHTTP) Claim(ctx context.Context, ticket, binding string) (p5RelayGrant, error) {
	if !hex64(ticket) || !hex64(binding) {
		return p5RelayGrant{}, errP5RelayUnavailable
	}
	st, raw, e := c.post(ctx, p5RelayIssuePath, "", map[string]string{"action": "claim", "ticket": ticket, "binding": binding})
	if e != nil {
		return p5RelayGrant{}, e
	}
	defer clear(raw)
	if st != 200 {
		return p5RelayGrant{}, p5StatusErr(st)
	}
	var v struct {
		V          int             `json:"v"`
		Session    string          `json:"session"`
		LeaseUntil string          `json:"leaseUntil"`
		P5         json.RawMessage `json:"p5"`
	}
	var t struct {
		AccessToken  string `json:"accessToken"`
		RefreshToken string `json:"refreshToken"`
		ExpiresAt    int64  `json:"expiresAt"`
	}
	if !p5Strict(raw, []string{"v", "session", "leaseUntil", "p5"}, &v) || v.V != 1 || !p5Strict(v.P5, []string{"accessToken", "refreshToken", "expiresAt"}, &t) {
		return p5RelayGrant{}, errP5RelayUnavailable
	}
	l, e := time.Parse(time.RFC3339Nano, v.LeaseUntil)
	if e != nil {
		return p5RelayGrant{}, errP5RelayUnavailable
	}
	g := p5RelayGrant{1, c.Endpoint, c.Publishable, v.Session, "p5", t.AccessToken, t.RefreshToken, l.Unix(), time.Now().Unix()}
	if !g.shapeValid() {
		return p5RelayGrant{}, errP5RelayUnavailable
	}
	return g, nil
}

func (c p5RelayHTTP) Refresh(ctx context.Context, g p5RelayGrant) (p5RelayGrant, error) {
	old, ok := p5Claims(g.AccessToken)
	if !ok || !g.shapeValid() {
		return p5RelayGrant{}, errP5RelayDenied
	}
	st, raw, e := c.post(ctx, "/auth/v1/token?grant_type=refresh_token", "", map[string]string{"refresh_token": g.RefreshToken})
	if e != nil {
		return p5RelayGrant{}, e
	}
	defer clear(raw)
	if st == 400 || st == 401 || st == 403 {
		return p5RelayGrant{}, errP5RelayDenied
	}
	if st != 200 {
		return p5RelayGrant{}, errP5RelayUnavailable
	}
	var v struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}
	if json.Unmarshal(raw, &v) != nil {
		return p5RelayGrant{}, errP5RelayUnavailable
	}
	n, ok := p5Claims(v.AccessToken)
	if !ok || n.Sub != old.Sub || n.Session != old.Session || !p5Opaque(v.RefreshToken) {
		return p5RelayGrant{}, errP5RelayUnavailable
	}
	g.AccessToken, g.RefreshToken = v.AccessToken, v.RefreshToken
	return g, nil
}

func (c p5RelayHTTP) authed(ctx context.Context, g p5RelayGrant, action string, keys []string, out any) error {
	st, raw, e := c.post(ctx, p5RelayIssuePath, g.AccessToken, map[string]string{"action": action})
	if e != nil {
		return e
	}
	defer clear(raw)
	if st != 200 {
		return p5StatusErr(st)
	}
	if !p5Strict(raw, keys, out) {
		return errP5RelayUnavailable
	}
	return nil
}

func (c p5RelayHTTP) Renew(ctx context.Context, g p5RelayGrant) (int64, error) {
	var v struct {
		V          int    `json:"v"`
		LeaseUntil string `json:"leaseUntil"`
	}
	if e := c.authed(ctx, g, "renew", []string{"v", "leaseUntil"}, &v); e != nil {
		return 0, e
	}
	l, e := time.Parse(time.RFC3339Nano, v.LeaseUntil)
	if e != nil || v.V != 1 {
		return 0, errP5RelayUnavailable
	}
	return l.Unix(), nil
}

func (c p5RelayHTTP) Revoke(ctx context.Context, g p5RelayGrant) error {
	var v struct {
		V       int  `json:"v"`
		Revoked bool `json:"revoked"`
	}
	return c.authed(ctx, g, "revoke", []string{"v", "revoked"}, &v)
}

// ------------------------------------------------------ owner-only files --

func p5WriteOwnerOnly(path string, raw []byte) error {
	dir := filepath.Dir(path)
	f, e := os.CreateTemp(dir, ".relay-*.tmp")
	if e != nil {
		return e
	}
	name := f.Name()
	defer os.Remove(name)
	if e = f.Chmod(0600); e != nil {
		f.Close()
		return e
	}
	if _, e = f.Write(raw); e != nil {
		f.Close()
		return e
	}
	if e = f.Sync(); e != nil {
		f.Close()
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	return os.Rename(name, path)
}

func p5ReadOwnerOnly(path string) ([]byte, error) {
	info, e := os.Lstat(path)
	if e != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() > p5RelayMaxReply {
		return nil, errP5RelayUnavailable
	}
	return os.ReadFile(path)
}

func p5AuthPath(credentialsFile string) string {
	return filepath.Join(filepath.Dir(credentialsFile), p5RelayAuthFile)
}

func loadP5RelayGrant(credentialsFile string) (p5RelayGrant, bool) {
	var g p5RelayGrant
	raw, e := p5ReadOwnerOnly(p5AuthPath(credentialsFile))
	if e != nil {
		return g, false
	}
	defer clear(raw)
	if !p5Strict(raw, []string{"version", "endpoint", "publishable", "session", "side", "accessToken", "refreshToken", "leaseUntil", "renewedAt"}, &g) || !g.shapeValid() {
		return p5RelayGrant{}, false
	}
	return g, true
}

func saveP5RelayGrant(credentialsFile string, g p5RelayGrant) error {
	if !g.shapeValid() {
		return errP5RelayUnavailable
	}
	raw, e := json.Marshal(g)
	if e != nil {
		return e
	}
	defer clear(raw)
	return p5WriteOwnerOnly(p5AuthPath(credentialsFile), raw)
}

// --------------------------------------------------------- token source --

type p5TokenSource struct {
	mu        sync.Mutex
	g         p5RelayGrant
	api       p5RelayAPI
	save      func(p5RelayGrant) error
	now       func() time.Time
	lastRenew time.Time
	denied    bool
}

func (s *p5TokenSource) Config(ctx context.Context) (privateRelayConfig, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	if s.denied || s.api == nil || !s.g.shapeValid() {
		return privateRelayConfig{}, errPrivateRelay
	}
	c, _ := p5Claims(s.g.AccessToken)
	if time.Unix(c.Exp, 0).Before(now.Add(p5RelayRefreshAhead)) {
		n, e := s.api.Refresh(ctx, s.g)
		switch {
		case e == nil:
			n.LeaseUntil, n.RenewedAt = s.g.LeaseUntil, s.g.RenewedAt
			s.g = n
			if s.save != nil {
				_ = s.save(n) // rotated refresh token: persist before use
			}
		case errors.Is(e, errP5RelayDenied):
			s.denied = true
			p5MarkLost(s.g.Session) // board hands a fresh ticket at the next USB contact
			return privateRelayConfig{}, errPrivateRelay
		case !s.g.config().valid(now):
			return privateRelayConfig{}, errPrivateRelay
		}
	}
	if time.Unix(s.g.LeaseUntil, 0).Before(now.Add(p5RelayLeaseAhead)) && now.Sub(s.lastRenew) >= p5RelayLeaseRetryGap {
		s.lastRenew = now
		if l, e := s.api.Renew(ctx, s.g); e == nil {
			s.g.LeaseUntil, s.g.RenewedAt = l, now.Unix()
			if s.save != nil {
				_ = s.save(s.g)
			}
		} else if errors.Is(e, errP5RelayDenied) {
			s.denied = true
			p5MarkLost(s.g.Session)
			return privateRelayConfig{}, errPrivateRelay
		}
	}
	if !s.g.config().valid(now) {
		return privateRelayConfig{}, errPrivateRelay
	}
	return s.g.config(), nil
}

func newP5TokenSource(credentialsFile string, g p5RelayGrant) *p5TokenSource {
	return &p5TokenSource{g: g, api: p5RelayHTTP{Endpoint: g.Endpoint, Publishable: g.Publishable}, now: time.Now,
		save: func(n p5RelayGrant) error { return saveP5RelayGrant(credentialsFile, n) }}
}

// ------------------------------------------------------- USB provision ---

// Body of POST /board/v1/relay/provision (board-authenticated USB only).
type p5RelayProvision struct {
	Endpoint    string `json:"endpoint"`
	Publishable string `json:"publishable"`
	Session     string `json:"session"`
	Key         string `json:"key"`
	Ticket      string `json:"ticket"`
}

var p5ProvisionMu sync.Mutex

// provisionRelay claims P5's own Auth session with the board's one-time
// ticket and writes the private-realtime-v2 session file. A previous pairing
// of this P5 (other board) is revoked first, so a replaced board loses
// cloud access.
func (m *Main) provisionRelay(ctx context.Context, api p5RelayAPI, credentialsFile, board, token string, q p5RelayProvision) error {
	if !filepath.IsAbs(credentialsFile) || !hex48(board) || !hex64(token) || !hex48(q.Session) || !hex64(q.Key) || !hex64(q.Ticket) ||
		!p5RelayEndpointOK(q.Endpoint, q.Publishable) || !hex48(m.boardBoot) {
		return errP5RelayUnavailable
	}
	p5ProvisionMu.Lock()
	defer p5ProvisionMu.Unlock()
	g, e := api.Claim(ctx, q.Ticket, p5RelayBinding(board))
	if e != nil {
		return e
	}
	if g.Session != q.Session || g.Endpoint != q.Endpoint {
		_ = api.Revoke(ctx, g)
		return errP5RelayUnavailable
	}
	if old, ok := loadP5RelayGrant(credentialsFile); ok && old.Session != g.Session {
		// Best effort; the lease bounds it if the cloud is unreachable now.
		_ = api.Revoke(ctx, old)
	}
	if e = saveP5RelayGrant(credentialsFile, g); e != nil {
		return e
	}
	p5ClearLost(g.Session)
	creds := privateReceiverCredentials{g.Endpoint, g.Publishable, g.AccessToken, g.Session, board, token, m.boardBoot, q.Key}
	raw, e := json.Marshal(creds)
	if e != nil {
		return e
	}
	defer clear(raw)
	return p5WriteOwnerOnly(credentialsFile, raw)
}

// Provisioning runs in the background: the USB listener answers within its
// 5 s write timeout, and the cloud claim may take longer (cold start).
// State per board ID, for GET /board/v1/relay/status.
var p5ProvisionState = struct {
	sync.Mutex
	m map[string][2]string // board -> {session, state}
}{m: map[string][2]string{}}

func setP5ProvisionState(board, session, state string) {
	p5ProvisionState.Lock()
	p5ProvisionState.m[board] = [2]string{session, state}
	p5ProvisionState.Unlock()
}

// p5RelayAPIFor is replaceable in tests.
var p5RelayAPIFor = func(endpoint, publishable string) p5RelayAPI {
	return p5RelayHTTP{Endpoint: endpoint, Publishable: publishable}
}

func (s *boardService) relayProvisionHandler(w http.ResponseWriter, r *http.Request, id, token string) {
	if _, e := s.m.boardTransportState(id, token); e != nil {
		http.Error(w, "forbidden", 403)
		return
	}
	c := s.cfg.Relay
	if c == nil || c.Mode != "private-realtime-v2" || c.CredentialsFile == "" {
		http.Error(w, "relay not configured", 409)
		return
	}
	var q p5RelayProvision
	if !boardDecode(w, r, []string{"endpoint", "publishable", "session", "key", "ticket"}, &q) || !hex48(q.Session) || !hex64(q.Key) || (q.Ticket != "" && !hex64(q.Ticket)) || !p5RelayEndpointOK(q.Endpoint, q.Publishable) {
		http.Error(w, "invalid request", 400)
		return
	}
	if q.Ticket == "" {
		// Rebind after a P5 restart: same pairing and Auth session, current
		// boot. No network; the authenticated USB board supplies the key.
		if s.m.rebindRelay(c.CredentialsFile, id, token, q) != nil {
			http.Error(w, "no relay grant for this session", 409)
			return
		}
		setP5ProvisionState(id, q.Session, "ready")
		boardJSON(w, map[string]string{"relay": "ready"})
		return
	}
	setP5ProvisionState(id, q.Session, "pending")
	file, m := c.CredentialsFile, s.m
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		e := m.provisionRelay(ctx, p5RelayAPIFor(q.Endpoint, q.Publishable), file, id, token, q)
		switch {
		case e == nil:
			setP5ProvisionState(id, q.Session, "ready")
		case errors.Is(e, errP5RelayDenied):
			setP5ProvisionState(id, q.Session, "refused") // board fetches a new ticket
		default:
			setP5ProvisionState(id, q.Session, "retry") // offline: board re-sends later
		}
	}()
	// 200 + "pending": the board polls GET /board/v1/relay/status.
	boardJSON(w, map[string]string{"relay": "pending"})
}

// GET /board/v1/relay/status: {"relay": none|pending|ready|rebind|lost|refused|retry,
// "session": the session it refers to}. "ready" is also reported after a P5
// restart when the stored automatic grant matches the session file.
func (s *boardService) relayStatusHandler(w http.ResponseWriter, id, token string) {
	if _, e := s.m.boardTransportState(id, token); e != nil {
		http.Error(w, "forbidden", 403)
		return
	}
	p5ProvisionState.Lock()
	v, ok := p5ProvisionState.m[id]
	p5ProvisionState.Unlock()
	// Files decide "ready": a grant plus a session file for the running boot.
	// After a P5 restart the boot differs -> "rebind" (board re-sends the key).
	if !ok || v[1] == "ready" {
		v = [2]string{"", "none"}
		if c := s.cfg.Relay; c != nil && c.CredentialsFile != "" {
			v[0], v[1] = s.m.p5FileRelayState(c.CredentialsFile, id)
		}
	}
	boardJSON(w, map[string]string{"relay": v[1], "session": v[0]})
}

func (m *Main) p5FileRelayState(credentialsFile, board string) (string, string) {
	g, found := loadP5RelayGrant(credentialsFile)
	if !found {
		return "", "none"
	}
	if p5IsLost(g.Session) {
		return g.Session, "lost" // P5's own session was refused: needs a fresh ticket
	}
	raw, e := p5ReadOwnerOnly(credentialsFile)
	var c privateReceiverCredentials
	if e != nil || json.Unmarshal(raw, &c) != nil || c.Session != g.Session || c.Board != board || c.Boot != m.boardBoot {
		clear(raw)
		return g.Session, "rebind"
	}
	clear(raw)
	return g.Session, "ready"
}

func (m *Main) rebindRelay(credentialsFile, board, token string, q p5RelayProvision) error {
	if !filepath.IsAbs(credentialsFile) || !hex48(board) || !hex64(token) || !hex64(q.Key) || !hex48(m.boardBoot) {
		return errP5RelayUnavailable
	}
	p5ProvisionMu.Lock()
	defer p5ProvisionMu.Unlock()
	g, ok := loadP5RelayGrant(credentialsFile)
	if !ok || g.Session != q.Session || g.Endpoint != q.Endpoint || g.Publishable != q.Publishable {
		return errP5RelayDenied
	}
	raw, e := json.Marshal(privateReceiverCredentials{g.Endpoint, g.Publishable, g.AccessToken, g.Session, board, token, m.boardBoot, q.Key})
	if e != nil {
		return e
	}
	defer clear(raw)
	return p5WriteOwnerOnly(credentialsFile, raw)
}

// Read by the admin diagnostics only: no token values.
func p5RelayStatus(credentialsFile string) map[string]any {
	g, ok := loadP5RelayGrant(credentialsFile)
	if !ok {
		return map[string]any{"automatic": false}
	}
	return map[string]any{"automatic": true, "leaseUntil": g.LeaseUntil}
}
