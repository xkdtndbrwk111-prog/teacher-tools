package nativeboard

import (
	"context"
	"time"
)

// Keeps the refresh chain and the lease alive while the broker runs, even if
// the cloud path is never used. Failures are silent here; the admin
// diagnostics read relayTokenSource.Status().
func relayUpkeep(ctx context.Context, s *relayTokenSource, every time.Duration) {
	if s == nil || every <= 0 {
		return
	}
	run := func() {
		c, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		_ = s.Maintain(c)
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
