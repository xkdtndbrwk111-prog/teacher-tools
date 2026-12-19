package nativeboard

import (
	"context"
	"time"
)

// Keeps the refresh chain and the lease alive while the broker runs, even if
// the cloud path is never used, and drives automatic issuance/recovery.
// Runs in its own goroutine: nothing here is on the path of USB pairing,
// USB auth, room open, matches or result confirm. Failures are silent here;
// the admin diagnostics read relayTokenSource.Status().
//
// extra (may be nil) runs after each upkeep: the USB P5 relay check, which
// also issues or re-issues the board grant (ensureP5Relay).
// Schedule: at start, then every `every` while all is well. After a failure
// the next round comes sooner with bounded backoff (1 min doubling, at most
// `every`). An explicitly ended pairing ("revoked") stops the loop.
func relayUpkeep(ctx context.Context, s *relayTokenSource, every time.Duration, extra func(context.Context) error) {
	if s == nil || every <= 0 {
		return
	}
	s.mu.Lock()
	minWait := s.minWait
	s.mu.Unlock()
	run := func() bool {
		c, cancel := context.WithTimeout(ctx, 30*time.Second)
		_ = s.Maintain(c)
		cancel()
		var e error
		if extra != nil && ctx.Err() == nil {
			x, cancelX := context.WithTimeout(ctx, 2*time.Minute)
			e = extra(x)
			cancelX()
		}
		return e == nil && s.Status().State == relayStateReady
	}
	var delay, fail time.Duration
	for {
		t := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			t.Stop()
			return
		case <-t.C:
		}
		ok := run()
		if s.Status().State == relayStateRevoked {
			return
		}
		if ok {
			fail, delay = 0, every
			continue
		}
		if fail < minWait {
			fail = minWait
		} else {
			fail *= 2
		}
		if fail > every {
			fail = every
		}
		delay = fail
	}
}
