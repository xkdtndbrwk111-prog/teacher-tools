package main

import (
	"context"
	"crypto/rand"
	"crypto/sha1"
	"crypto/tls"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// P5 side of the private Realtime wire proposed in issue #178 (comment
// 7694494148) and implemented on the board side by the native candidate
// candidate/native76-private-realtime-20261214 0d2e80e:
//
//	topic   realtime:hoja-p5-v2-<48 hex session>, protocol vsn 1.0.0
//	join    private=true, broadcast ack=true self=false, presence off,
//	        postgres_changes=[], access_token=<short-lived authenticated JWT>
//	in      broadcast event hoja-p5-request {exchangeId:<48 hex>,packet:<b64>}
//	out     broadcast event hoja-p5-reply   {exchangeId:<same>,packet:<b64>}
//
// packet is the sealed P5 v2 ciphertext (board_sealed_relay.go). The relay
// sees only ciphertext; the sealed adapter and the server epoch fence decide.
// This receiver only runs while the standby controller wants it (USB lost,
// board on relay, or USB silence). It never polls the application, never
// sends anything unasked, and replies only to a verified request.
const (
	rtRequestEvent = "hoja-p5-request"
	rtReplyEvent   = "hoja-p5-reply"
	rtMaxFrame     = 8192
	rtHeartbeat    = 25 * time.Second
	rtJoinTimeout  = 10 * time.Second
)

var errRealtime = errors.New("private relay unavailable")

// Provisioned locally by an approved process (never in Git or the APK).
// Re-read on every receiver start, so a rotated JWT takes effect on restart.
type realtimeSession struct {
	Endpoint    string `json:"endpoint"`
	Publishable string `json:"publishable"`
	JWT         string `json:"jwt"`
	Session     string `json:"session"`
	BoardID     string `json:"boardId"`
	BoardToken  string `json:"boardToken"`
	Key         string `json:"key"`
}

// jwtExpiry applies the same local rejection filter as the native candidate.
// It never authorizes anything: Realtime verifies the JWT and RLS membership.
func (c realtimeSession) jwtExpiry(now time.Time) (time.Time, bool) {
	u, e := url.Parse(c.Endpoint)
	if e != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || u.ForceQuery || u.Host != u.Hostname() || !strings.HasSuffix(u.Hostname(), ".supabase.co") {
		return time.Time{}, false
	}
	project := strings.TrimSuffix(u.Hostname(), ".supabase.co")
	if len(project) != 20 || strings.Trim(project, "abcdefghijklmnopqrstuvwxyz0123456789") != "" || !strings.HasPrefix(c.Publishable, "sb_publishable_") || len(c.Publishable) > 256 || !hex48(c.Session) {
		return time.Time{}, false
	}
	parts := strings.Split(c.JWT, ".")
	if len(parts) != 3 || len(c.JWT) > 8192 || parts[0] == "" || parts[1] == "" || parts[2] == "" {
		return time.Time{}, false
	}
	b, e := base64.RawURLEncoding.DecodeString(parts[1])
	if e != nil {
		return time.Time{}, false
	}
	var claims struct {
		Role string `json:"role"`
		Exp  int64  `json:"exp"`
		Sub  string `json:"sub"`
	}
	if json.Unmarshal(b, &claims) != nil || claims.Role != "authenticated" || claims.Sub == "" || claims.Exp <= now.Add(60*time.Second).Unix() {
		return time.Time{}, false
	}
	return time.Unix(claims.Exp, 0), true
}

func loadRealtimeSession(path string) (realtimeSession, error) {
	var s realtimeSession
	if !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return s, errRealtime
	}
	st, e := os.Lstat(path)
	if e != nil || !st.Mode().IsRegular() || st.Mode().Perm()&0077 != 0 || st.Size() > 16384 {
		return s, errRealtime
	}
	raw, e := os.ReadFile(path)
	if e != nil {
		return s, errRealtime
	}
	d := json.NewDecoder(strings.NewReader(string(raw)))
	d.DisallowUnknownFields()
	if d.Decode(&s) != nil || d.Decode(new(any)) != io.EOF {
		return realtimeSession{}, errRealtime
	}
	return s, nil
}

type rtSocket interface {
	Push(any) error
	Read() ([]byte, error)
	Close() error
}

type realtimeReceiver struct {
	cfg    realtimeSession
	expiry time.Time
	relay  *sealedBoardRelay
	dial   func(context.Context, realtimeSession) (rtSocket, error)
	now    func() time.Time
	beat   time.Duration
}

func newRealtimeReceiver(m *Main, c relayStandbyConfig) (relayReceiver, error) {
	s, e := loadRealtimeSession(c.SessionFile)
	if e != nil {
		return nil, e
	}
	exp, ok := s.jwtExpiry(m.now())
	if !ok {
		return nil, errRealtime
	}
	key, e := base64.StdEncoding.Strict().DecodeString(s.Key)
	if e != nil || len(key) != 32 {
		return nil, errRealtime
	}
	r, e := newSealedBoardRelay(m, s.BoardID, s.BoardToken, m.boardBoot, s.Session, key)
	for i := range key {
		key[i] = 0
	}
	if e != nil {
		return nil, errRealtime
	}
	return &realtimeReceiver{cfg: s, expiry: exp, relay: r, dial: dialRealtime, now: m.now, beat: rtHeartbeat}, nil
}

type rtMessage struct {
	Topic   string          `json:"topic"`
	Event   string          `json:"event"`
	Payload json.RawMessage `json:"payload"`
	Ref     *string         `json:"ref"`
	JoinRef *string         `json:"join_ref"`
}
type rtEnvelope struct {
	ExchangeID string `json:"exchangeId"`
	Packet     string `json:"packet"`
}

// parseRequest accepts only the exact request envelope; anything else is ignored.
func parseRealtimeRequest(payload json.RawMessage) (string, []byte, bool) {
	var p struct {
		Type    string          `json:"type"`
		Event   string          `json:"event"`
		Payload json.RawMessage `json:"payload"`
		Meta    struct {
			Replayed bool `json:"replayed"`
		} `json:"meta"`
	}
	if json.Unmarshal(payload, &p) != nil || p.Type != "broadcast" || p.Event != rtRequestEvent || p.Meta.Replayed {
		return "", nil, false
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(p.Payload, &fields) != nil || len(fields) != 2 {
		return "", nil, false
	}
	var env rtEnvelope
	if json.Unmarshal(p.Payload, &env) != nil || !hex48(env.ExchangeID) {
		return "", nil, false
	}
	raw, e := base64.StdEncoding.Strict().DecodeString(env.Packet)
	if e != nil || len(raw) <= 28 || len(raw) > relayPlainLimit+28 {
		return "", nil, false
	}
	return env.ExchangeID, raw, true
}

// Run holds one private join until ctx ends, the JWT nears expiry, or the
// connection fails (the controller restarts it with backoff).
func (r *realtimeReceiver) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	if r.now().Add(60 * time.Second).After(r.expiry) {
		return errRealtime
	}
	ws, e := r.dial(ctx, r.cfg)
	if e != nil {
		return errRealtime
	}
	defer ws.Close()
	stop := context.AfterFunc(ctx, func() { _ = ws.Close() })
	defer stop()
	topic := "realtime:hoja-p5-v2-" + r.cfg.Session
	ref := 1
	push := func(t, event string, p any) error {
		ref++
		m := map[string]any{"topic": t, "event": event, "ref": strconv.Itoa(ref), "payload": p}
		if t == topic {
			m["join_ref"] = "1"
		}
		return ws.Push(m)
	}
	join := map[string]any{"config": map[string]any{"broadcast": map[string]bool{"ack": true, "self": false}, "presence": map[string]bool{"enabled": false}, "postgres_changes": []any{}, "private": true}, "access_token": r.cfg.JWT}
	if ws.Push(map[string]any{"topic": topic, "event": "phx_join", "ref": "1", "join_ref": "1", "payload": join}) != nil {
		return errRealtime
	}
	msgs := make(chan []byte)
	readErr := make(chan struct{})
	go func() {
		defer close(readErr)
		for {
			b, e := ws.Read()
			if e != nil {
				return
			}
			select {
			case msgs <- b:
			case <-ctx.Done():
				return
			}
		}
	}()
	joined := false
	joinDeadline := time.NewTimer(rtJoinTimeout)
	defer joinDeadline.Stop()
	beat := time.NewTicker(r.beat)
	defer beat.Stop()
	expire := time.NewTimer(r.expiry.Sub(r.now()) - 60*time.Second)
	defer expire.Stop()
	replies := map[string][]byte{} // exchangeId -> sealed reply, for duplicate deliveries
	order := []string{}
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-readErr:
			return errRealtime
		case <-joinDeadline.C:
			if !joined {
				return errRealtime
			}
		case <-expire.C:
			return errRealtime // restart re-reads a rotated session file
		case <-beat.C:
			if push("phoenix", "heartbeat", map[string]any{}) != nil {
				return errRealtime
			}
		case b := <-msgs:
			var m rtMessage
			if len(b) > rtMaxFrame || !utf8.Valid(b) || json.Unmarshal(b, &m) != nil {
				return errRealtime
			}
			if m.Topic != topic {
				continue
			}
			switch m.Event {
			case "phx_error", "phx_close":
				return errRealtime
			case "system":
				var v struct {
					Status string `json:"status"`
				}
				if json.Unmarshal(m.Payload, &v) != nil || v.Status == "error" {
					return errRealtime
				}
			case "phx_reply":
				var p struct {
					Status string `json:"status"`
				}
				if json.Unmarshal(m.Payload, &p) != nil || p.Status != "ok" {
					return errRealtime
				}
				if m.Ref != nil && *m.Ref == "1" {
					joined = true
				}
			case "broadcast":
				if !joined {
					continue
				}
				id, wire, ok := parseRealtimeRequest(m.Payload)
				if !ok {
					continue
				}
				out, seen := replies[id]
				if !seen {
					var e error
					if out, e = r.relay.handle(wire); e != nil {
						continue // not for us or tampered: stay silent
					}
					replies[id] = out
					if order = append(order, id); len(order) > 64 {
						delete(replies, order[0])
						order = order[1:]
					}
				}
				p := map[string]any{"type": "broadcast", "event": rtReplyEvent, "payload": rtEnvelope{id, base64.StdEncoding.EncodeToString(out)}}
				if push(topic, "broadcast", p) != nil {
					return errRealtime
				}
			}
		}
	}
}

// ---- minimal client WebSocket over TLS (same framing as the native candidate) ----

type rtWS struct {
	io.ReadWriteCloser
	wmu  sync.Mutex
	once sync.Once
}

func (w *rtWS) Close() error {
	var e error
	w.once.Do(func() { e = w.ReadWriteCloser.Close() })
	return e
}

func dialRealtime(ctx context.Context, c realtimeSession) (rtSocket, error) {
	u, e := url.Parse(c.Endpoint)
	if e != nil {
		return nil, errRealtime
	}
	u.Path = "/realtime/v1/websocket"
	u.RawQuery = url.Values{"apikey": {c.Publishable}, "vsn": {"1.0.0"}}.Encode()
	nonce := make([]byte, 16)
	if _, e := rand.Read(nonce); e != nil {
		return nil, errRealtime
	}
	key := base64.StdEncoding.EncodeToString(nonce)
	req, e := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if e != nil {
		return nil, errRealtime
	}
	req.Header.Set("Connection", "Upgrade")
	req.Header.Set("Upgrade", "websocket")
	req.Header.Set("Sec-WebSocket-Version", "13")
	req.Header.Set("Sec-WebSocket-Key", key)
	t := &http.Transport{Proxy: nil, ForceAttemptHTTP2: false, TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12}, TLSHandshakeTimeout: 5 * time.Second, ResponseHeaderTimeout: 5 * time.Second, DisableKeepAlives: true}
	defer t.CloseIdleConnections()
	client := &http.Client{Transport: t, CheckRedirect: func(*http.Request, []*http.Request) error { return errRealtime }}
	resp, e := client.Do(req)
	if e != nil {
		return nil, errRealtime
	}
	sum := sha1.Sum([]byte(key + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
	rw, ok := resp.Body.(io.ReadWriteCloser)
	if resp.StatusCode != 101 || !ok || !strings.EqualFold(resp.Header.Get("Upgrade"), "websocket") || !rtHeaderToken(resp.Header.Get("Connection"), "upgrade") || resp.Header.Get("Sec-WebSocket-Accept") != base64.StdEncoding.EncodeToString(sum[:]) || resp.Header.Get("Sec-WebSocket-Extensions") != "" || resp.Header.Get("Sec-WebSocket-Protocol") != "" {
		resp.Body.Close()
		return nil, errRealtime
	}
	return &rtWS{ReadWriteCloser: rw}, nil
}

func rtHeaderToken(s, token string) bool {
	for _, v := range strings.Split(s, ",") {
		if strings.EqualFold(strings.TrimSpace(v), token) {
			return true
		}
	}
	return false
}

func (w *rtWS) Push(v any) error {
	b, e := json.Marshal(v)
	if e != nil {
		return errRealtime
	}
	return w.send(1, b)
}

func (w *rtWS) send(op byte, b []byte) error {
	if len(b) > rtMaxFrame || op >= 8 && len(b) > 125 {
		return errRealtime
	}
	frame := []byte{0x80 | op}
	if len(b) < 126 {
		frame = append(frame, 0x80|byte(len(b)))
	} else {
		frame = append(frame, 0xfe, byte(len(b)>>8), byte(len(b)))
	}
	mask := make([]byte, 4)
	if _, e := rand.Read(mask); e != nil {
		return errRealtime
	}
	frame = append(frame, mask...)
	for i, v := range b {
		frame = append(frame, v^mask[i%4])
	}
	w.wmu.Lock() // reader goroutine answers pings while the loop pushes
	defer w.wmu.Unlock()
	for len(frame) > 0 {
		n, e := w.Write(frame)
		if e != nil || n <= 0 {
			return errRealtime
		}
		frame = frame[n:]
	}
	return nil
}

func (w *rtWS) Read() ([]byte, error) {
	var out []byte
	active := false
	for frames := 0; frames < 64; frames++ {
		var h [2]byte
		if _, e := io.ReadFull(w.ReadWriteCloser, h[:]); e != nil {
			return nil, errRealtime
		}
		fin, op, n := h[0]&128 != 0, h[0]&15, int(h[1]&127)
		if h[0]&0x70 != 0 || h[1]&128 != 0 || n == 127 {
			return nil, errRealtime
		}
		if n == 126 {
			var b [2]byte
			if _, e := io.ReadFull(w.ReadWriteCloser, b[:]); e != nil {
				return nil, errRealtime
			}
			if n = int(binary.BigEndian.Uint16(b[:])); n < 126 {
				return nil, errRealtime
			}
		}
		if n > rtMaxFrame || len(out)+n > rtMaxFrame || op >= 8 && (!fin || n > 125) {
			return nil, errRealtime
		}
		b := make([]byte, n)
		if _, e := io.ReadFull(w.ReadWriteCloser, b); e != nil {
			return nil, errRealtime
		}
		switch op {
		case 8:
			return nil, errRealtime
		case 9:
			if w.send(10, b) != nil {
				return nil, errRealtime
			}
			continue
		case 10:
			continue
		case 1:
			if active {
				return nil, errRealtime
			}
			active = true
		case 0:
			if !active {
				return nil, errRealtime
			}
		default:
			return nil, errRealtime
		}
		if out = append(out, b...); fin {
			if !utf8.Valid(out) {
				return nil, errRealtime
			}
			return out, nil
		}
	}
	return nil, errRealtime
}
