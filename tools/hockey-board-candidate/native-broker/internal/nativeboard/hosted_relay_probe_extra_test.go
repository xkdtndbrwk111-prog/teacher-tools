package nativeboard

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"
)

// Extra hosted stages (local opt-in only, same protected probe.json):
//
//	isolation: a public-channel peer on the SAME topic name neither receives
//	           private broadcasts nor injects into them.
//	forgery:   members cannot be fooled by wrong-key, tampered or reflected
//	           packets, and non-members cannot inject through the HTTP
//	           broadcast API (positive control from a member first).
//	presence:  presence is not authorized for these topics: no presence
//	           entry from one peer becomes visible to the other.
//
// "Not received" is only a PASS when the socket stayed healthy for the
// whole watch window; a read error or closed socket is inconclusive.

const probeSilence = 3 * time.Second

type watchResult uint8

const (
	watchSilent watchResult = iota
	watchReceived
	watchBroken
)

// watch is the final use of a peer: it owns the only reader until the peer
// is closed by the caller.
func (p *hostedProbePeer) watch(match func(realtimeMessage) bool, d time.Duration) watchResult {
	ch := make(chan watchResult, 1)
	go func() {
		for {
			m, e := p.read()
			if e != nil {
				ch <- watchBroken
				return
			}
			if match(m) {
				ch <- watchReceived
				return
			}
		}
	}()
	select {
	case r := <-ch:
		return r
	case <-time.After(d):
		return watchSilent
	}
}

func broadcastMatch(topic, event, id string) func(realtimeMessage) bool {
	return func(m realtimeMessage) bool {
		if m.Topic != topic || m.Event != "broadcast" {
			return false
		}
		var v struct {
			Event   string           `json:"event"`
			Payload realtimeEnvelope `json:"payload"`
		}
		return json.Unmarshal(m.Payload, &v) == nil && v.Event == event && v.Payload.ExchangeID == id
	}
}

func presenceLeak(topic string) func(realtimeMessage) bool {
	return func(m realtimeMessage) bool {
		if m.Topic != topic {
			return false
		}
		switch m.Event {
		case "presence_state":
			var v map[string]json.RawMessage
			return json.Unmarshal(m.Payload, &v) != nil || len(v) > 0
		case "presence_diff":
			var v struct {
				Joins  map[string]json.RawMessage `json:"joins"`
				Leaves map[string]json.RawMessage `json:"leaves"`
			}
			return json.Unmarshal(m.Payload, &v) != nil || len(v.Joins) > 0 || len(v.Leaves) > 0
		}
		return false
	}
}

// replyStatus waits for the phx_reply of ref and returns its status, or ""
// when the server answered with a channel error/close instead.
func (p *hostedProbePeer) replyStatus(ref string) (string, error) {
	for i := 0; i < 32; i++ {
		m, e := p.read()
		if e != nil {
			return "", e
		}
		if m.Topic != p.topic {
			continue
		}
		if m.Event == "phx_error" || m.Event == "phx_close" {
			return m.Event, nil
		}
		if m.Event == "phx_reply" && m.Ref == ref {
			var v struct {
				Status string `json:"status"`
			}
			if json.Unmarshal(m.Payload, &v) != nil {
				return "", errPrivateRelay
			}
			return v.Status, nil
		}
	}
	return "", errPrivateRelay
}

// httpBroadcast uses Realtime's REST broadcast endpoint. jwt=="" sends only
// the publishable key (anonymous). Returns the HTTP status, never the body.
func httpBroadcast(ctx context.Context, c privateRelayConfig, jwt, session, event, id string, wire []byte) (int, error) {
	body, e := json.Marshal(map[string]any{"messages": []any{map[string]any{
		"topic": "hoja-p5-v2-" + session, "event": event, "private": true,
		"payload": realtimeEnvelope{id, base64.StdEncoding.EncodeToString(wire)},
	}}})
	if e != nil {
		return 0, e
	}
	req, e := http.NewRequestWithContext(ctx, http.MethodPost, c.Endpoint+"/realtime/v1/api/broadcast", bytes.NewReader(body))
	if e != nil {
		return 0, e
	}
	req.Header.Set("apikey", c.Publishable)
	req.Header.Set("Content-Type", "application/json")
	if jwt != "" {
		req.Header.Set("Authorization", "Bearer "+jwt)
	}
	cl := &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return errors.New("redirect") }}
	r, e := cl.Do(req)
	if e != nil {
		return 0, errPrivateRelay
	}
	r.Body.Close()
	return r.StatusCode, nil
}

func mustPeer(t *testing.T, ctx context.Context, c privateRelayConfig, jwt, session string) *hostedProbePeer {
	t.Helper()
	p, v, _, e := openProbePeerReason(ctx, c, jwt, session, true)
	if e != nil || v != probeAllowed {
		t.Fatal("approved private member join failed")
	}
	return p
}

func hostedExtraPhase(t *testing.T, ctx context.Context, cfg privateRelayConfig, q hostedProbeInput, phase string) {
	key := make([]byte, 32)
	if _, e := rand.Read(key); e != nil {
		t.Fatal("random key unavailable")
	}
	defer clear(key)
	aad := []byte("HOJA-ISOLATED-REHEARSAL/" + q.Session)
	toP5, e1 := minimalCipher(key, "board-to-p5")
	toBoard, e2 := minimalCipher(key, "p5-to-board")
	if e1 != nil || e2 != nil {
		t.Fatal("cipher unavailable")
	}
	seal := func(id string) []byte {
		w, e := minimalSeal(toP5, aad, []byte(id))
		if e != nil {
			t.Fatal("seal failed")
		}
		return w
	}
	newID := func() string {
		id, e := ID()
		if e != nil {
			t.Fatal("random id unavailable")
		}
		return id
	}
	topic := "realtime:hoja-p5-v2-" + q.Session
	switch phase {
	case "isolation":
		board := mustPeer(t, ctx, cfg, q.BoardJWT, q.Session)
		defer board.close()
		p5 := mustPeer(t, ctx, cfg, q.P5JWT, q.Session)
		defer p5.close()
		// Outsider on the PUBLIC channel with the identical topic name.
		pub, pv, reason, e := openProbePeerReason(ctx, cfg, q.OutsiderJWT, q.Session, false)
		if e != nil {
			t.Fatal("public join inconclusive (transport)")
		}
		if pv == probeDenied {
			t.Logf("public same-name join denied (%s): isolation holds trivially", reason)
			return
		}
		defer pub.close()
		t.Log("public same-name join: allowed (public access ON)")
		t.Run("private-to-public-not-visible", func(t *testing.T) {
			id := newID()
			pubSeen := make(chan watchResult, 1)
			go func() { pubSeen <- pub.watch(broadcastMatch(topic, realtimeRequestEvent, id), probeSilence) }()
			if board.push("broadcast", "2", realtimePacket(realtimeRequestEvent, id, seal(id))) != nil || board.ack("2") != nil {
				t.Fatal("private broadcast not acknowledged")
			}
			got, e := p5.receive(realtimeRequestEvent, id)
			if e != nil {
				t.Fatal("positive control: private member did not receive")
			}
			if _, e := minimalOpen(toP5, aad, got); e != nil {
				t.Fatal("positive control: sealed packet did not open")
			}
			switch <-pubSeen {
			case watchReceived:
				t.Fatal("LEAK: public same-name subscriber received a private broadcast")
			case watchBroken:
				t.Fatal("public watcher socket broke; inconclusive")
			}
		})
		t.Run("public-to-private-not-injected", func(t *testing.T) {
			req, rep := newID(), newID()
			p5Seen := make(chan watchResult, 1)
			boardSeen := make(chan watchResult, 1)
			go func() { p5Seen <- p5.watch(broadcastMatch(topic, realtimeRequestEvent, req), probeSilence) }()
			go func() { boardSeen <- board.watch(broadcastMatch(topic, realtimeReplyEvent, rep), probeSilence) }()
			if pub.push("broadcast", "3", realtimePacket(realtimeRequestEvent, req, seal(req))) != nil || pub.ack("3") != nil {
				t.Fatal("public send not acknowledged; inconclusive")
			}
			if pub.push("broadcast", "4", realtimePacket(realtimeReplyEvent, rep, seal(rep))) != nil || pub.ack("4") != nil {
				t.Fatal("public send not acknowledged; inconclusive")
			}
			for name, ch := range map[string]chan watchResult{"P5": p5Seen, "board": boardSeen} {
				switch <-ch {
				case watchReceived:
					t.Fatal("INJECTION: public sender reached private " + name)
				case watchBroken:
					t.Fatal(name + " watcher socket broke; inconclusive")
				}
			}
		})
	case "forgery":
		board := mustPeer(t, ctx, cfg, q.BoardJWT, q.Session)
		defer board.close()
		p5 := mustPeer(t, ctx, cfg, q.P5JWT, q.Session)
		defer p5.close()
		send := func(from *hostedProbePeer, ref, event, id string, wire []byte) {
			if from.push("broadcast", ref, realtimePacket(event, id, wire)) != nil || from.ack(ref) != nil {
				t.Fatal("broadcast not acknowledged")
			}
		}
		t.Run("wrong-key-rejected", func(t *testing.T) {
			other := make([]byte, 32)
			rand.Read(other)
			bad, _ := minimalCipher(other, "board-to-p5")
			id := newID()
			w, _ := minimalSeal(bad, aad, []byte(id))
			send(board, "2", realtimeRequestEvent, id, w)
			got, e := p5.receive(realtimeRequestEvent, id)
			if e != nil {
				t.Fatal("delivery not observed; inconclusive")
			}
			if _, e := minimalOpen(toP5, aad, got); e == nil {
				t.Fatal("FORGERY ACCEPTED: wrong-key packet opened")
			}
		})
		t.Run("tampered-rejected", func(t *testing.T) {
			id := newID()
			w := seal(id)
			w[len(w)-1] ^= 1
			send(board, "3", realtimeRequestEvent, id, w)
			got, e := p5.receive(realtimeRequestEvent, id)
			if e != nil {
				t.Fatal("delivery not observed; inconclusive")
			}
			if _, e := minimalOpen(toP5, aad, got); e == nil {
				t.Fatal("FORGERY ACCEPTED: tampered packet opened")
			}
		})
		t.Run("reflected-rejected", func(t *testing.T) {
			id := newID()
			send(board, "4", realtimeRequestEvent, id, seal(id))
			got, e := p5.receive(realtimeRequestEvent, id)
			if e != nil {
				t.Fatal("delivery not observed; inconclusive")
			}
			if _, e := minimalOpen(toP5, aad, got); e != nil {
				t.Fatal("positive control: genuine packet did not open")
			}
			// P5 side echoes the board's own request back as a reply.
			send(p5, "5", realtimeReplyEvent, id, got)
			back, e := board.receive(realtimeReplyEvent, id)
			if e != nil {
				t.Fatal("delivery not observed; inconclusive")
			}
			if _, e := minimalOpen(toBoard, aad, back); e == nil {
				t.Fatal("FORGERY ACCEPTED: reflected request opened as reply")
			}
		})
		controlOK := false
		t.Run("http-broadcast-member-control", func(t *testing.T) {
			id := newID()
			seen := make(chan []byte, 1)
			go func() { b, _ := p5.receive(realtimeRequestEvent, id); seen <- b }()
			st, e := httpBroadcast(ctx, cfg, q.BoardJWT, q.Session, realtimeRequestEvent, id, seal(id))
			t.Logf("member HTTP broadcast status %d", st)
			if e != nil {
				t.Fatal("HTTP broadcast transport failure; inconclusive")
			}
			select {
			case b := <-seen:
				if b == nil {
					t.Fatal("member HTTP broadcast not delivered; non-member result would be inconclusive")
				}
				controlOK = true
			case <-time.After(5 * time.Second):
				t.Fatal("member HTTP broadcast not delivered; non-member result would be inconclusive")
			}
		})
		// Last: P5's reader is handed to one watcher covering both injections.
		t.Run("http-broadcast-non-member-blocked", func(t *testing.T) {
			if !controlOK {
				t.Fatal("skipped: member control failed, so P5 reader is busy and a silent result proves nothing")
			}
			outID, anonID := newID(), newID()
			seen := make(chan watchResult, 1)
			go func() {
				seen <- p5.watch(func(m realtimeMessage) bool {
					return broadcastMatch(topic, realtimeRequestEvent, outID)(m) || broadcastMatch(topic, realtimeRequestEvent, anonID)(m)
				}, probeSilence+2*time.Second)
			}()
			st1, e1 := httpBroadcast(ctx, cfg, q.OutsiderJWT, q.Session, realtimeRequestEvent, outID, seal(outID))
			st2, e2 := httpBroadcast(ctx, cfg, "", q.Session, realtimeRequestEvent, anonID, seal(anonID))
			t.Logf("outsider HTTP status %d, anonymous HTTP status %d", st1, st2)
			if e1 != nil || e2 != nil {
				t.Fatal("HTTP transport failure; inconclusive")
			}
			switch <-seen {
			case watchReceived:
				t.Fatal("INJECTION: non-member HTTP broadcast reached private P5")
			case watchBroken:
				t.Fatal("P5 watcher socket broke; inconclusive")
			}
		})
	case "presence":
		on := func(k string) map[string]any { return map[string]any{"enabled": true, "key": k} }
		board, bv, br, e := openProbePeerJoin(ctx, cfg, q.BoardJWT, q.Session, true, on("board"))
		if e != nil {
			t.Fatal("board presence join inconclusive (transport)")
		}
		p5, pv, pr, e := openProbePeerJoin(ctx, cfg, q.P5JWT, q.Session, true, on("p5"))
		if e != nil {
			if board != nil {
				board.close()
			}
			t.Fatal("P5 presence join inconclusive (transport)")
		}
		t.Logf("presence-enabled join: board=%v (%s) p5=%v (%s)", bv == probeAllowed, br, pv == probeAllowed, pr)
		if board == nil || p5 == nil {
			if board != nil {
				board.close()
			}
			if p5 != nil {
				p5.close()
			}
			t.Log("presence-enabled join refused for a member: presence denied at join")
			return
		}
		defer board.close()
		defer p5.close()
		seen := make(chan watchResult, 1)
		go func() { seen <- p5.watch(presenceLeak(topic), probeSilence+2*time.Second) }()
		if board.push("presence", "2", map[string]any{"type": "presence", "event": "track", "payload": map[string]string{"probe": "synthetic"}}) != nil {
			t.Fatal("presence track send failed; inconclusive")
		}
		status, e := board.replyStatus("2")
		t.Logf("presence track reply: %q", status)
		if e != nil {
			t.Fatal("presence track reply unreadable; inconclusive")
		}
		leak := <-seen
		if leak == watchReceived {
			t.Fatal("LEAK: presence entry visible to the other member")
		}
		if leak == watchBroken {
			t.Fatal("P5 watcher socket broke; inconclusive")
		}
		if status == "ok" {
			t.Fatal("presence track accepted by server (no entry seen, but write was not denied)")
		}
	}
}

func TestProbeExtraMatchers(t *testing.T) {
	topic := "realtime:hoja-p5-v2-" + string(bytes.Repeat([]byte("a"), 48))
	leak := presenceLeak(topic)
	for _, c := range []struct {
		event, payload string
		want           bool
	}{
		{"presence_state", `{}`, false},
		{"presence_state", `{"board":{"metas":[]}}`, true},
		{"presence_diff", `{"joins":{},"leaves":{}}`, false},
		{"presence_diff", `{"joins":{"p5":{}},"leaves":{}}`, true},
		{"broadcast", `{"joins":{"p5":{}}}`, false},
	} {
		if leak(realtimeMessage{Topic: topic, Event: c.event, Payload: json.RawMessage(c.payload)}) != c.want {
			t.Fatalf("presenceLeak %s %s", c.event, c.payload)
		}
	}
	if leak(realtimeMessage{Topic: "realtime:other", Event: "presence_state", Payload: json.RawMessage(`{"x":{}}`)}) {
		t.Fatal("other topic counted")
	}
	raw, _ := json.Marshal(map[string]any{"type": "broadcast", "event": realtimeRequestEvent, "payload": realtimeEnvelope{"id1", "AA=="}})
	m := realtimeMessage{Topic: topic, Event: "broadcast", Payload: raw}
	if !broadcastMatch(topic, realtimeRequestEvent, "id1")(m) || broadcastMatch(topic, realtimeRequestEvent, "id2")(m) || broadcastMatch(topic, realtimeReplyEvent, "id1")(m) {
		t.Fatal("broadcastMatch mismatch")
	}
}
