package nativeboard

import (
	"context"
	"time"
)

// Keeps the refresh chain and the lease alive while the broker runs, even if
// the cloud path is never used. Failures are silent here; the admin
// diagnostics read relayTokenSource.Status().
// extra (may be nil) runs after each upkeep, e.g. the USB P5 relay check.
func relayUpkeep(ctx context.Context, s *relayTokenSource, every time.Duration, extra func(context.Context)) {
	if s == nil || every <= 0 {
		return
	}
	run := func() {
		c, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		_ = s.Maintain(c)
		if extra != nil && ctx.Err() == nil {
			x, cancelX := context.WithTimeout(ctx, 2*time.Minute)
			extra(x)
			cancelX()
		}
	}
	run()
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			run()
		}
	}
}
