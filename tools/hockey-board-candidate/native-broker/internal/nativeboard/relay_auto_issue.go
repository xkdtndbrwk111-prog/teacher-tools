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
	// Final: the pairing was ended explicitly (unregistered, board replaced,
	// P5 re-paired). Never recovered automatically; a new registration is.
	errRelayIssueRevoked = errors.New("relay pairing ended; no automatic recovery")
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
	Issue(ctx context.Context, binding, session string) (relayGrant, string, error)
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
	if status == 410 {
		return errRelayIssueRevoked
	}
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

// Issue: board side. session is the pairing topic the board chose at
// registration (stored in dual.dat). The first call creates the cloud
// pairing; a later call for the same topic and binding re-issues after the
// board lost its cloud session (recovery). 410 = ended for good.
// Returns the board grant and the one-time P5 ticket (64 hex), which must
// travel only over the authenticated USB link.
func (c relayIssueHTTP) Issue(ctx context.Context, binding, session string) (relayGrant, string, error) {
	if !hexN(binding, 64) || !hexN(session, 48) {
		return relayGrant{}, "", errRelayIssueUnavailable
	}
	st, raw, e := c.post(ctx, relayIssuePath, "", map[string]string{"action": "issue", "binding": binding, "session": session})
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
	if !strictObject(raw, []string{"v", "session", "leaseUntil", "board", "p5Ticket"}, &v) || v.V != 1 || !hexN(v.P5Ticket, 64) || v.Session != session {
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
// pairing"). Call after the phone approval and the profile commit; session
// is the pairing topic stored in dual.dat. A failure never blocks
// registration: the broker's relay manager issues in the background later.
func ObtainRelayForPairing(ctx context.Context, api relayIssueAPI, boardID, session string) (relayPairing, error) {
	if api == nil || !hexN(boardID, 48) || !hexN(session, 48) {
		return relayPairing{}, errRelayIssueUnavailable
	}
	b := relayBinding(boardID)
	g, t, e := api.Issue(ctx, b, session)
	if e != nil {
		return relayPairing{}, e
	}
	if g.Side != "board" || g.Session != session || !hexN(t, 64) {
		return relayPairing{}, errRelayIssueUnavailable
	}
	return relayPairing{Board: g, P5Ticket: t, Binding: b}, nil
}

// ------------------------------------------------------------ manager ----

type relayConfigSource interface {
	Config(ctx context.Context) (privateRelayConfig, error)
}

// Manager states. Only "revoked" is final.
const (
	relayStateReady   = "ready"   // grant usable (refresh/renew as needed)
	relayStatePending = "pending" // never issued (registered while offline)
	relayStateLost    = "lost"    // cloud refused the session: re-issue after USB re-verification
	relayStateRevoked = "revoked" // pairing ended explicitly: never recovered
)

// Bounded backoff between failed issuance attempts. Each manager copies
// them at construction (tests set the fields of their own manager).
const relayRecoverMin, relayRecoverMax = time.Minute, time.Hour

// relayTokenSource hands out a usable relay config, refreshing the access
// token ahead of expiry and extending the lease ahead of its end. A rotated
// refresh token is saved before the new access token is used: Auth treats a
// reused old refresh token as theft and ends the session.
//
// It also recovers: when the cloud refuses the board's session (token lost,
// refresh chain broken, 60-day idle) the state becomes "lost", and
// recoverAfterUSB re-issues for the same topic, but only right after P5
// authenticated this board over the pinned USB link (ensureP5Relay). An
// explicit end (410) makes the state "revoked" and nothing is retried.
//
// Locking: op serializes network operations (context-aware, so a stalled
// cloud call never queues USB work behind it); mu guards the fields and is
// never held across a network call, so Status() never blocks.
type relayTokenSource struct {
	op        chan struct{}
	mu        sync.Mutex
	g         relayGrant
	state     string
	boardID   string
	session   string
	api       relayIssueAPI
	save      func(relayGrant) error
	now       func() time.Time
	lastRenew time.Time
	unsaved   bool
	nextTry   time.Time
	backoff   time.Duration
	minWait   time.Duration // backoff bounds (relayRecoverMin/Max)
	maxWait   time.Duration
	ticket    string // P5 ticket of the last (re)issue, until delivered over USB
}

// Existing grant, no recovery identity (tests and legacy callers).
func newRelayTokenSource(g relayGrant, api relayIssueAPI, save func(relayGrant) error) *relayTokenSource {
	return &relayTokenSource{op: make(chan struct{}, 1), g: g, state: relayStateReady, session: g.Session, api: api, save: save, now: time.Now, minWait: relayRecoverMin, maxWait: relayRecoverMax}
}

// Broker: the profile's board ID and topic; g nil = not issued yet.
func newRelayManager(boardID, session string, g *relayGrant, api relayIssueAPI, save func(relayGrant) error) *relayTokenSource {
	s := &relayTokenSource{op: make(chan struct{}, 1), state: relayStatePending, boardID: boardID, session: session, api: api, save: save, now: time.Now, minWait: relayRecoverMin, maxWait: relayRecoverMax}
	if g != nil && g.valid() && g.Side == "board" && g.Session == session {
		s.g, s.state = *g, relayStateReady
	}
	return s
}

func (s *relayTokenSource) acquire(ctx context.Context) bool {
	select {
	case s.op <- struct{}{}:
		return true
	case <-ctx.Done():
		return false
	}
}
func (s *relayTokenSource) release() { <-s.op }

func (s *relayTokenSource) snapshot() (relayGrant, string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.g, s.state
}

// Caller holds mu.
func (s *relayTokenSource) persistLocked(g relayGrant) {
	s.g = g
	if s.save == nil || s.save(g) != nil {
		s.unsaved = true
		return
	}
	s.unsaved = false
}

func (s *relayTokenSource) setLost() {
	s.mu.Lock()
	if s.state == relayStateReady {
		s.state = relayStateLost
	}
	s.mu.Unlock()
}

func (s *relayTokenSource) Config(ctx context.Context) (privateRelayConfig, error) {
	// Not issued, lost or ended: answer at once (never wait behind an issuance).
	if _, st := s.snapshot(); st != relayStateReady {
		return privateRelayConfig{}, errRelayExpired
	}
	if !s.acquire(ctx) {
		return privateRelayConfig{}, errRelayExpired
	}
	defer s.release()
	g, state := s.snapshot()
	now := s.now()
	if state != relayStateReady || !g.valid() || s.api == nil {
		return privateRelayConfig{}, errRelayExpired
	}
	c, ok := relayClaims(g.AccessToken)
	if !ok {
		s.setLost()
		return privateRelayConfig{}, errRelayExpired
	}
	if time.Unix(c.Exp, 0).Before(now.Add(relayRefreshAhead)) {
		n, e := s.api.Refresh(ctx, g)
		switch {
		case e == nil:
			n.LeaseUntil, n.RenewedAt = g.LeaseUntil, g.RenewedAt
			s.mu.Lock()
			s.persistLocked(n)
			s.mu.Unlock()
			g = n
		case errors.Is(e, errRelayIssueDenied):
			s.setLost()
			return privateRelayConfig{}, errRelayExpired
		case !g.config().valid(now):
			return privateRelayConfig{}, errRelayExpired
		}
	}
	if time.Unix(g.LeaseUntil, 0).Before(now.Add(relayLeaseRenewAhead)) && now.Sub(s.lastRenew) >= relayLeaseRetryGap {
		s.lastRenew = now
		if l, e := s.api.Renew(ctx, g); e == nil {
			g.LeaseUntil, g.RenewedAt = l, now.Unix()
			s.mu.Lock()
			s.persistLocked(g)
			s.mu.Unlock()
		} else if errors.Is(e, errRelayIssueDenied) {
			s.setLost()
			return privateRelayConfig{}, errRelayExpired
		}
	}
	if !g.config().valid(now) {
		return privateRelayConfig{}, errRelayExpired
	}
	return g.config(), nil
}

// Background upkeep (broker start, then about hourly): keeps the refresh
// chain and the lease alive even when the cloud path is never used.
func (s *relayTokenSource) Maintain(ctx context.Context) error {
	if _, st := s.snapshot(); st != relayStateReady {
		return errRelayExpired
	}
	_, e := s.Config(ctx)
	return e
}

// recoverAfterUSB issues (pending) or re-issues (lost) the board's grant for
// its own topic. Call ONLY right after P5 authenticated this board over the
// pinned USB board link with the stored board token (ensureP5Relay): that is
// the re-verification of the existing trust. Bounded backoff (1 min doubling
// to 1 h) between failed attempts; "revoked" is final.
func (s *relayTokenSource) recoverAfterUSB(ctx context.Context) error {
	s.mu.Lock()
	state, now := s.state, s.now()
	switch {
	case state == relayStateReady:
		s.mu.Unlock()
		return nil
	case state == relayStateRevoked:
		s.mu.Unlock()
		return errRelayIssueRevoked
	case s.api == nil || !hexN(s.boardID, 48) || !hexN(s.session, 48):
		s.mu.Unlock()
		return errRelayIssueUnavailable
	case now.Before(s.nextTry):
		s.mu.Unlock()
		return errRelayIssueUnavailable
	}
	s.mu.Unlock()
	if !s.acquire(ctx) {
		return errRelayIssueUnavailable
	}
	defer s.release()
	p, e := ObtainRelayForPairing(ctx, s.api, s.boardID, s.session)
	s.mu.Lock()
	defer s.mu.Unlock()
	switch {
	case e == nil:
		s.persistLocked(p.Board)
		s.state, s.ticket, s.backoff, s.nextTry = relayStateReady, p.P5Ticket, 0, time.Time{}
		return nil
	case errors.Is(e, errRelayIssueRevoked):
		s.state, s.ticket = relayStateRevoked, ""
		return e
	}
	if s.backoff < s.minWait {
		s.backoff = s.minWait
	} else if s.backoff *= 2; s.backoff > s.maxWait {
		s.backoff = s.maxWait
	}
	s.nextTry = now.Add(s.backoff)
	return e
}

// The P5 ticket of the last (re)issue, removed on take; put back if the USB
// delivery did not complete (tickets stay valid for hours).
func (s *relayTokenSource) takeTicket() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	t := s.ticket
	s.ticket = ""
	return t
}
func (s *relayTokenSource) putBackTicket(t string) {
	s.mu.Lock()
	if hexN(t, 64) && s.ticket == "" && s.state == relayStateReady {
		s.ticket = t
	}
	s.mu.Unlock()
}

// A fresh one-time P5 ticket from the board's own grant.
func (s *relayTokenSource) newTicket(ctx context.Context) (string, error) {
	if _, e := s.Config(ctx); e != nil {
		return "", e
	}
	if !s.acquire(ctx) {
		return "", errRelayIssueUnavailable
	}
	defer s.release()
	g, _ := s.snapshot()
	t, e := s.api.Ticket(ctx, g)
	if errors.Is(e, errRelayIssueDenied) {
		s.setLost()
	}
	return t, e
}

// Status for the admin diagnostics menu only (no token values).
type relayGrantStatus struct {
	State        string `json:"state"`
	Ready        bool   `json:"ready"`
	NeedsReissue bool   `json:"needsReissue"`
	Unsaved      bool   `json:"unsaved"`
	LeaseUntil   int64  `json:"leaseUntil"`
}

// Never blocks on a network call.
func (s *relayTokenSource) Status() relayGrantStatus {
	s.mu.Lock()
	defer s.mu.Unlock()
	return relayGrantStatus{State: s.state, Ready: s.state == relayStateReady && s.g.valid(),
		NeedsReissue: s.state == relayStateLost || s.state == relayStatePending, Unsaved: s.unsaved, LeaseUntil: s.g.LeaseUntil}
}
