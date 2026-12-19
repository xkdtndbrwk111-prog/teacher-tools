package nativeboard

import (
	"context"
	"time"
)

// Upper bound of the cloud step that follows a registration; the teacher
// sees one plain line afterwards ("ok" or "pending").
const pairCloudBudget = 15 * time.Second

// How often the cloud step asks P5 whether its relay is up.
const pairCloudPoll = 200 * time.Millisecond

// Right after registration (phone approved, profile committed): issue the
// cloud credentials for the profile's topic, save the board grant, and hand
// P5 its one-time ticket over the authenticated USB client of the pairing.
// "pending" (offline, issuer switched off or slow, P5 busy) needs no action:
// the broker's relay manager finishes it in the background. Never undoes
// or delays the registration beyond the budget.
func pairCloudSetup(ctx context.Context, c Credential, d dualProfile, link p5RelayLink, api relayIssueAPI, save func(relayGrant) error, budget time.Duration) string {
	if link == nil || save == nil || !d.automaticRelay() {
		return "pending"
	}
	cctx, stop := context.WithTimeout(ctx, budget)
	defer stop()
	p, e := ObtainRelayForPairing(cctx, api, c.BoardID, d.Session)
	if e != nil || save(p.Board) != nil {
		return "pending"
	}
	s := newRelayManager(c.BoardID, d.Session, &p.Board, api, save)
	if ensureP5Relay(cctx, link, s, d, p.P5Ticket, pairCloudPoll) != nil {
		return "pending"
	}
	return "ok"
}
