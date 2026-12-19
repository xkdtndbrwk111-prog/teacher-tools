package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Recovery and explicit end, P5 side (integration candidate 2026-12-19).
//
//   - "lost": P5's own cloud session was refused (refresh token gone, lease
//     over). GET /board/v1/relay/status reports it, and the board, after
//     this USB authentication, hands P5 a fresh one-time ticket (or
//     re-issues for the same topic first if its own session is gone too).
//   - Explicit end: when the teacher unregisters or replaces the board on
//     the phone (revokeBoard), P5 ends that board's cloud pairing with the
//     issuer (revoke writes a tombstone; the topic is never issued again,
//     so the old board cannot recover it). The local relay files are
//     removed at once; the cloud revoke is retried with bounded backoff if
//     the phone is offline, also across restarts (relay-revoke.json).

const p5RelayRevokeFile = "relay-revoke.json"

var p5RelayLost = struct {
	sync.Mutex
	session string
}{}

func p5MarkLost(session string) {
	p5RelayLost.Lock()
	p5RelayLost.session = session
	p5RelayLost.Unlock()
}
func p5ClearLost(session string) {
	p5RelayLost.Lock()
	if p5RelayLost.session == session {
		p5RelayLost.session = ""
	}
	p5RelayLost.Unlock()
}
func p5IsLost(session string) bool {
	p5RelayLost.Lock()
	defer p5RelayLost.Unlock()
	return session != "" && p5RelayLost.session == session
}

func p5RevokePath(credentialsFile string) string {
	return filepath.Join(filepath.Dir(credentialsFile), p5RelayRevokeFile)
}

// Backoff bounds of the cloud revoke retry (variables for tests).
var p5RevokeMin, p5RevokeMax = time.Minute, time.Hour

// Called after revokeBoard committed (locks released by the caller's
// goroutine). Only the relay of exactly that board is ended.
func endP5RelayForBoard(credentialsFile, board string, api func(endpoint, publishable string) p5RelayAPI) {
	if !filepath.IsAbs(credentialsFile) || !hex48(board) {
		return
	}
	p5ProvisionMu.Lock()
	raw, e := p5ReadOwnerOnly(credentialsFile)
	var c privateReceiverCredentials
	mine := e == nil && json.Unmarshal(raw, &c) == nil && c.Board == board
	clear(raw)
	g, haveGrant := loadP5RelayGrant(credentialsFile)
	if !mine {
		p5ProvisionMu.Unlock()
		return
	}
	if haveGrant {
		// Keep the grant only as a pending revoke, then remove the live files.
		if b, e := json.Marshal(g); e == nil {
			_ = p5WriteOwnerOnly(p5RevokePath(credentialsFile), b)
			clear(b)
		}
	}
	_ = os.Remove(p5AuthPath(credentialsFile))
	_ = os.Remove(credentialsFile)
	p5ProvisionState.Lock()
	delete(p5ProvisionState.m, board)
	p5ProvisionState.Unlock()
	p5ProvisionMu.Unlock()
	if haveGrant {
		go retryP5RelayRevoke(context.Background(), credentialsFile, api)
	}
}

// Sends the pending revoke until the issuer confirms it (or answers that
// the session is already gone), with 1 min doubling to 1 h between tries.
func retryP5RelayRevoke(ctx context.Context, credentialsFile string, api func(endpoint, publishable string) p5RelayAPI) {
	gap := p5RevokeMin
	for {
		if done := tryP5RelayRevoke(ctx, credentialsFile, api); done {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(gap):
		}
		if gap *= 2; gap > p5RevokeMax {
			gap = p5RevokeMax
		}
	}
}

var p5RevokeMu sync.Mutex

func tryP5RelayRevoke(ctx context.Context, credentialsFile string, api func(endpoint, publishable string) p5RelayAPI) bool {
	p5RevokeMu.Lock()
	defer p5RevokeMu.Unlock()
	path := p5RevokePath(credentialsFile)
	raw, e := p5ReadOwnerOnly(path)
	if e != nil {
		return true // nothing pending
	}
	var g p5RelayGrant
	ok := json.Unmarshal(raw, &g) == nil && g.shapeValid()
	clear(raw)
	if !ok {
		_ = os.Remove(path)
		return true
	}
	c := api(g.Endpoint, g.Publishable)
	call, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if n, e := c.Refresh(call, g); e == nil {
		g = n
	} else if errors.Is(e, errP5RelayDenied) {
		// Session already ended server side: nothing left to revoke with.
		_ = os.Remove(path)
		return true
	}
	switch e := c.Revoke(call, g); {
	case e == nil, errors.Is(e, errP5RelayDenied):
		_ = os.Remove(path)
		return true
	}
	return false
}

// At board service start: resume a revoke left pending by a restart.
func resumeP5RelayRevoke(credentialsFile string) {
	if credentialsFile == "" || !filepath.IsAbs(credentialsFile) {
		return
	}
	if _, e := os.Lstat(p5RevokePath(credentialsFile)); e != nil {
		return
	}
	go retryP5RelayRevoke(context.Background(), credentialsFile, p5RelayAPIFor)
}
