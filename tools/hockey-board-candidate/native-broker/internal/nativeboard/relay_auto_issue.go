package nativeboard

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
	"strings"
	"sync"
	"time"
)

// Automatic relay credential issuance (candidate/relay-auto-issue-20261218).
//
// The teacher never sees or moves a JWT, JSON file or password. During native
// pairing (after the 8-digit code and the phone approval) the board calls
// ObtainRelayForPairing once; it gets its own Auth session for a fresh random
// topic plus a one-time P5 ticket that it hands to P5 over the already
// authenticated USB link. Afterwards relayTokenSource refreshes the short
// access token with the standard Auth refresh token and extends the pairing
// lease, without any teacher action.
//
// Only public values are compiled in: the project URL and its publishable
// key (the same key every Supabase client ships). No secret/service_role key
// exists on the board; the Edge Function holds it server side.
const (
	relayIssueEndpoint    = pairTrialEndpoint
	relayIssuePublishable = "sb_publishable_RwlaRkyfVuIxO7H7Axp9hw_FfPKUMJH"
	relayIssuePath        = "/functions/v1/hoja-relay-issue-trial"
	relayRefreshAhead     = 5 * time.Minute
	relayLeaseRenewAhead  = 7 * 24 * time.Hour
	relayLeaseRetryGap    = 6 * time.Hour
	relayIssueMaxReply    = 16384
)

var (
	// The cloud no longer accepts this pairing (revoked, replaced or lease
	// over). Recovery: re-issue automatically at the next USB contact.
	errRelayIssueDenied = errors.New("relay pairing not accepted; re-issue at next USB contact")
	// Temporary: switched off, rate limited, or the service is unreachable.
	errRelayIssueUnavailable = errors.New("relay issuance temporarily unavailable")
)

// One side's issued relay identity, stored DPAPI-protected (relay.dat).
type relayGrant struct {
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

var relayGrantKeys = []string{"version", "endpoint", "publishable", "session", "side", "accessToken", "refreshToken", "leaseUntil", "renewedAt"}

func relayOpaqueToken(s string) bool {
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
func (g relayGrant) config() privateRelayConfig {
	return privateRelayConfig{g.Endpoint, g.Publishable, g.AccessToken, g.Session}
}
func (g relayGrant) valid() bool {
	return g.Version == 1 && (g.Side == "board" || g.Side == "p5") && relayOpaqueToken(g.RefreshToken) &&
		g.LeaseUntil > 0 && g.RenewedAt >= 0 && g.config().validShape()
}
func parseRelayGrant(raw []byte) (relayGrant, error) {
	var g relayGrant
	if len(raw) > relayIssueMaxReply || !strictObject(raw, relayGrantKeys, &g) || !g.valid() {
		return relayGrant{}, errDualProfile
	}
	return g, nil
}

// Unverified local view of an access token (filter only; Auth/Realtime verify).
type relayTokenClaims struct {
	Sub     string `json:"sub"`
	Session string `json:"session_id"`
	Role    string `json:"role"`
	Exp     int64  `json:"exp"`
}

func relayClaims(jwt string) (relayTokenClaims, bool) {
	var c relayTokenClaims
	p := strings.Split(jwt, ".")
	if len(p) != 3 || len(jwt) > 8192 {
		return c, false
	}
	b, e := base64.RawURLEncoding.DecodeString(p[1])
	if e != nil || json.Unmarshal(b, &c) != nil {
		return c, false
	}
	return c, c.Role == "authenticated" && pairUUID(c.Sub) && pairUUID(c.Session) && c.Exp > 0
}

// Binding sent to the cloud instead of the raw board ID.
func relayBinding(boardID string) string {
	s := sha256.Sum256([]byte("hoja-relay-binding-v1\n" + boardID))
	return hex.EncodeToString(s[:])
}

// ---------------------------------------------------------------- client --

type relayIssueAPI interface {
	Issue(ctx context.Context, binding string) (relayGrant, string, error)
	Refresh(ctx context.Context, g relayGrant) (relayGrant, error)
	Renew(ctx context.Context, g relayGrant) (int64, error)
	Ticket(ctx context.Context, g relayGrant) (string, error)
	Revoke(ctx context.Context, g relayGrant) error
}

type relayIssueHTTP struct {
	Endpoint    string
	Publishable string
	Client      *http.Client // nil = bounded default
}

func defaultRelayIssueHTTP() relayIssueHTTP {
	return relayIssueHTTP{Endpoint: relayIssueEndpoint, Publishable: relayIssuePublishable}
}

func (c relayIssueHTTP) client() *http.Client {
	if c.Client != nil {
		return c.Client
	}
	t := &http.Transport{Proxy: nil, ForceAttemptHTTP2: true, TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12},
		TLSHandshakeTimeout: 5 * time.Second, ResponseHeaderTimeout: 10 * time.Second, DisableKeepAlives: true}
	return &http.Client{Transport: t, Timeout: 20 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return errRelayIssueUnavailable }}
}

func (c relayIssueHTTP) post(ctx context.Context, path, bearer string, body any) (int, []byte, error) {
	u, e := url.Parse(c.Endpoint)
	if e != nil || !relayEndpointOK(c.Endpoint, c.Publishable) {
		return 0, nil, errRelayIssueUnavailable
	}
	raw, e := json.Marshal(body)
	if e != nil {
		return 0, nil, errRelayIssueUnavailable
	}
	defer clear(raw)
	req, e := http.NewRequestWithContext(ctx, http.MethodPost, u.Scheme+"://"+u.Host+path, bytes.NewReader(raw))
	if e != nil {
		return 0, nil, errRelayIssueUnavailable
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("apikey", c.Publishable)
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	resp, e := c.client().Do(req)
	if e != nil {
		return 0, nil, errRelayIssueUnavailable
	}
	defer resp.Body.Close()
	out, e := io.ReadAll(io.LimitReader(resp.Body, relayIssueMaxReply+1))
	if e != nil || len(out) > relayIssueMaxReply {
		return 0, nil, errRelayIssueUnavailable
	}
	return resp.StatusCode, out, nil
}

// Same project/key shape rules as privateRelayConfig.shape (https, exact
// *.supabase.co host, no path/query/port, sb_publishable_ key).
func relayEndpointOK(endpoint, publishable string) bool {
	u, e := url.Parse(endpoint)
	if e != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || u.ForceQuery || u.Host != u.Hostname() || !strings.HasSuffix(u.Hostname(), ".supabase.co") {
		return false
	}
	project := strings.TrimSuffix(u.Hostname(), ".supabase.co")
	return len(project) == 20 && strings.Trim(project, "abcdefghijklmnopqrstuvwxyz0123456789") == "" &&
		strings.HasPrefix(publishable, "sb_publishable_") && len(publishable) <= 256 && relayOpaqueToken(strings.TrimPrefix(publishable, "sb_publishable_"))
}

func relayStatusError(status int) error {
	if status == 401 || status == 403 {
		return errRelayIssueDenied
	}
	return errRelayIssueUnavailable
}

type relayIssuedTokens struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	ExpiresAt    int64  `json:"expiresAt"`
}

func relayLease(s string) (int64, bool) {
	t, e := time.Parse(time.RFC3339Nano, s)
	if e != nil {
		return 0, false
	}
	return t.Unix(), true
}

func (c relayIssueHTTP) grantFrom(side, session, lease string, raw json.RawMessage, now time.Time) (relayGrant, error) {
	var t relayIssuedTokens
	l, ok := relayLease(lease)
	if !strictObject(raw, []string{"accessToken", "refreshToken", "expiresAt"}, &t) || !ok || !hexN(session, 48) {
		return relayGrant{}, errRelayIssueUnavailable
	}
	g := relayGrant{1, c.Endpoint, c.Publishable, session, side, t.AccessToken, t.RefreshToken, l, now.Unix()}
	if !g.valid() {
		return relayGrant{}, errRelayIssueUnavailable
	}
	return g, nil
}

// Issue: board side, once per pairing. Returns the board grant and the
// one-time P5 ticket (64 hex), which must travel only over the USB link.
func (c relayIssueHTTP) Issue(ctx context.Context, binding string) (relayGrant, string, error) {
	if !hexN(binding, 64) {
		return relayGrant{}, "", errRelayIssueUnavailable
	}
	st, raw, e := c.post(ctx, relayIssuePath, "", map[string]string{"action": "issue", "binding": binding})
	if e != nil {
		return relayGrant{}, "", e
	}
	defer clear(raw)
	if st != 200 {
		return relayGrant{}, "", relayStatusError(st)
	}
	var v struct {
		V          int             `json:"v"`
		Session    string          `json:"session"`
		LeaseUntil string          `json:"leaseUntil"`
		Board      json.RawMessage `json:"board"`
		P5Ticket   string          `json:"p5Ticket"`
	}
	if !strictObject(raw, []string{"v", "session", "leaseUntil", "board", "p5Ticket"}, &v) || v.V != 1 || !hexN(v.P5Ticket, 64) {
		return relayGrant{}, "", errRelayIssueUnavailable
	}
	g, e := c.grantFrom("board", v.Session, v.LeaseUntil, v.Board, time.Now())
	return g, v.P5Ticket, e
}

// Refresh: standard Supabase Auth refresh-token grant. The refresh token
// rotates; the caller must persist the returned grant before using it.
func (c relayIssueHTTP) Refresh(ctx context.Context, g relayGrant) (relayGrant, error) {
	old, ok := relayClaims(g.AccessToken)
	if !g.valid() || !ok {
		return relayGrant{}, errRelayIssueDenied
	}
	st, raw, e := c.post(ctx, "/auth/v1/token?grant_type=refresh_token", "", map[string]string{"refresh_token": g.RefreshToken})
	if e != nil {
		return relayGrant{}, e
	}
	defer clear(raw)
	if st == 400 || st == 401 || st == 403 {
		return relayGrant{}, errRelayIssueDenied
	}
	if st != 200 {
		return relayGrant{}, errRelayIssueUnavailable
	}
	var v struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}
	if json.Unmarshal(raw, &v) != nil {
		return relayGrant{}, errRelayIssueUnavailable
	}
	n, ok := relayClaims(v.AccessToken)
	// Same Auth user and the same Auth session (membership is bound to both).
	if !ok || n.Sub != old.Sub || n.Session != old.Session || !relayOpaqueToken(v.RefreshToken) {
		return relayGrant{}, errRelayIssueUnavailable
	}
	g.AccessToken, g.RefreshToken = v.AccessToken, v.RefreshToken
	if !g.valid() {
		return relayGrant{}, errRelayIssueUnavailable
	}
	return g, nil
}

func (c relayIssueHTTP) authed(ctx context.Context, g relayGrant, action string, keys []string, out any) error {
	if !g.valid() {
		return errRelayIssueDenied
	}
	st, raw, e := c.post(ctx, relayIssuePath, g.AccessToken, map[string]string{"action": action})
	if e != nil {
		return e
	}
	defer clear(raw)
	if st != 200 {
		return relayStatusError(st)
	}
	if !strictObject(raw, keys, out) {
		return errRelayIssueUnavailable
	}
	return nil
}

func (c relayIssueHTTP) Renew(ctx context.Context, g relayGrant) (int64, error) {
	var v struct {
		V          int    `json:"v"`
		LeaseUntil string `json:"leaseUntil"`
	}
	if e := c.authed(ctx, g, "renew", []string{"v", "leaseUntil"}, &v); e != nil {
		return 0, e
	}
	l, ok := relayLease(v.LeaseUntil)
	if v.V != 1 || !ok {
		return 0, errRelayIssueUnavailable
	}
	return l, nil
}

func (c relayIssueHTTP) Ticket(ctx context.Context, g relayGrant) (string, error) {
	var v struct {
		V        int    `json:"v"`
		P5Ticket string `json:"p5Ticket"`
	}
	if g.Side != "board" {
		return "", errRelayIssueDenied
	}
	if e := c.authed(ctx, g, "ticket", []string{"v", "p5Ticket"}, &v); e != nil {
		return "", e
	}
	if v.V != 1 || !hexN(v.P5Ticket, 64) {
		return "", errRelayIssueUnavailable
	}
	return v.P5Ticket, nil
}

func (c relayIssueHTTP) Revoke(ctx context.Context, g relayGrant) error {
	var v struct {
		V       int  `json:"v"`
		Revoked bool `json:"revoked"`
	}
	return c.authed(ctx, g, "revoke", []string{"v", "revoked"}, &v)
}

// ------------------------------------------------- interface for pairing --

// Result of ObtainRelayForPairing. Board is committed DPAPI-protected as
// relay.dat; P5Ticket is delivered once to P5 over the authenticated USB
// board API (POST /board/v1/relay/provision) and then discarded.
type relayPairing struct {
	Board    relayGrant
	P5Ticket string
	Binding  string
}

// The one call the pairing flow needs ("obtain relay credentials for this
// pairing"). Call after the phone approval succeeded (claimed credential).
// A failure never blocks USB pairing: the board just has no cloud backup
// yet and retries with ensureRelayForPairing at the next USB contact.
func ObtainRelayForPairing(ctx context.Context, api relayIssueAPI, boardID string) (relayPairing, error) {
	if api == nil || !hexN(boardID, 48) {
		return relayPairing{}, errRelayIssueUnavailable
	}
	b := relayBinding(boardID)
	g, t, e := api.Issue(ctx, b)
	if e != nil {
		return relayPairing{}, e
	}
	return relayPairing{Board: g, P5Ticket: t, Binding: b}, nil
}

// The pairing's relay fields for the existing board profile (dual.dat):
// endpoint, publishable key and session; the JWT slot holds the current
// access token only as a structural placeholder (the token source supplies
// fresh ones).
func (r relayPairing) profileRelay() pairRelay {
	return pairRelay{Endpoint: r.Board.Endpoint, Publishable: r.Board.Publishable, Session: r.Board.Session, BoardJWT: r.Board.AccessToken}
}

// ----------------------------------------------------------- token source --

type relayConfigSource interface {
	Config(ctx context.Context) (privateRelayConfig, error)
}

// relayTokenSource hands out a usable relay config, refreshing the access
// token ahead of expiry and extending the lease ahead of its end. A rotated
// refresh token is saved before the new access token is used: Auth treats a
// reused old refresh token as theft and ends the session.
type relayTokenSource struct {
	mu        sync.Mutex
	g         relayGrant
	api       relayIssueAPI
	save      func(relayGrant) error
	now       func() time.Time
	lastRenew time.Time
	// Set when the cloud refused the pairing; cleared by a new grant.
	denied bool
	// Set when a rotated grant could not be saved (kept in memory only).
	unsaved bool
}

func newRelayTokenSource(g relayGrant, api relayIssueAPI, save func(relayGrant) error) *relayTokenSource {
	return &relayTokenSource{g: g, api: api, save: save, now: time.Now}
}

func (s *relayTokenSource) persist(g relayGrant) {
	s.g = g
	if s.save == nil || s.save(g) != nil {
		s.unsaved = true
		return
	}
	s.unsaved = false
}

func (s *relayTokenSource) Config(ctx context.Context) (privateRelayConfig, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	if s.denied || !s.g.valid() || s.api == nil {
		return privateRelayConfig{}, errRelayExpired
	}
	c, ok := relayClaims(s.g.AccessToken)
	if !ok {
		return privateRelayConfig{}, errRelayExpired
	}
	if time.Unix(c.Exp, 0).Before(now.Add(relayRefreshAhead)) {
		n, e := s.api.Refresh(ctx, s.g)
		switch {
		case e == nil:
			n.LeaseUntil, n.RenewedAt = s.g.LeaseUntil, s.g.RenewedAt
			s.persist(n)
		case errors.Is(e, errRelayIssueDenied):
			s.denied = true
			return privateRelayConfig{}, errRelayExpired
		case !s.g.config().valid(now):
			return privateRelayConfig{}, errRelayExpired
		}
	}
	if time.Unix(s.g.LeaseUntil, 0).Before(now.Add(relayLeaseRenewAhead)) && now.Sub(s.lastRenew) >= relayLeaseRetryGap {
		s.lastRenew = now
		if l, e := s.api.Renew(ctx, s.g); e == nil {
			n := s.g
			n.LeaseUntil, n.RenewedAt = l, now.Unix()
			s.persist(n)
		} else if errors.Is(e, errRelayIssueDenied) {
			s.denied = true
			return privateRelayConfig{}, errRelayExpired
		}
	}
	if !s.g.config().valid(now) {
		return privateRelayConfig{}, errRelayExpired
	}
	return s.g.config(), nil
}

// Background upkeep (broker start, then about hourly): keeps the refresh
// chain and the lease alive even when the cloud path is never used.
func (s *relayTokenSource) Maintain(ctx context.Context) error {
	_, e := s.Config(ctx)
	return e
}

// Status for the admin diagnostics menu only (no token values).
type relayGrantStatus struct {
	Ready        bool  `json:"ready"`
	NeedsReissue bool  `json:"needsReissue"`
	Unsaved      bool  `json:"unsaved"`
	LeaseUntil   int64 `json:"leaseUntil"`
}

func (s *relayTokenSource) Status() relayGrantStatus {
	s.mu.Lock()
	defer s.mu.Unlock()
	return relayGrantStatus{Ready: !s.denied && s.g.valid(), NeedsReissue: s.denied, Unsaved: s.unsaved, LeaseUntil: s.g.LeaseUntil}
}
