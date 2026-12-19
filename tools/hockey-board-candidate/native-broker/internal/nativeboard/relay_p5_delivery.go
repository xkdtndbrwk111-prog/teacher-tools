package nativeboard

import (
	"context"
	"errors"
	"time"
)

// Delivery of P5's relay access over the authenticated USB board API.
// P5 claims its own Auth session with a one-time ticket; the board never
// holds P5's tokens and nothing travels as a file.
//
//	POST /board/v1/relay/provision {endpoint,publishable,session,key,ticket}
//	  -> {"relay":"pending"}          (P5 claims in the background)
//	GET  /board/v1/relay/status
//	  -> {"relay":none|pending|ready|rebind|lost|refused|retry,"session":...}

type p5RelayProvisionBody struct {
	Endpoint    string `json:"endpoint"`
	Publishable string `json:"publishable"`
	Session     string `json:"session"`
	Key         string `json:"key"`
	Ticket      string `json:"ticket"`
}
type p5RelayStatusReply struct {
	Relay   string `json:"relay"`
	Session string `json:"session"`
}

// The USB board calls ensureP5Relay needs (Client implements it).
type p5RelayLink interface {
	p5RelayStatus(ctx context.Context) (p5RelayStatusReply, error)
	provisionP5Relay(ctx context.Context, q p5RelayProvisionBody) error
}

func (c *Client) p5RelayStatus(ctx context.Context) (p5RelayStatusReply, error) {
	var v p5RelayStatusReply
	e := c.call(ctx, "relay/status", nil, true, &v)
	return v, e
}
func (c *Client) provisionP5Relay(ctx context.Context, q p5RelayProvisionBody) error {
	var v p5RelayStatusReply
	if e := c.call(ctx, "relay/provision", q, true, &v); e != nil {
		return e
	}
	// "pending": P5 claims a ticket in the background; "ready": a ticketless
	// rebind (same session, P5 restarted) completed at once.
	if v.Relay != "pending" && !(q.Ticket == "" && v.Relay == "ready") {
		return errRelayIssueUnavailable
	}
	return nil
}

var errP5RelayNotReady = errors.New("P5 relay access not ready yet")

// ensureP5Relay runs in the background after the broker started and then
// about hourly, always on the already authenticated USB board client; it is
// never on the path of USB pairing, USB auth, room open, matches or result
// confirm, and every failure only means "try again later".
//
//  1. Re-verify the existing trust: P5 answers relay/status only to this
//     board's stored token over the pinned USB link.
//  2. Board side: issue (registered while offline) or re-issue (the cloud
//     refused the board's session) for the profile's own topic. An explicit
//     end ("revoked") stops here for good.
//  3. P5 side: nothing if P5 already holds access for this topic; the sealed
//     key only after a P5 restart ("rebind"); otherwise a one-time ticket
//     (from the re-issue, or a fresh one from the board's grant) which P5
//     claims with the cloud itself ("none", "lost", "refused", other topic).
func ensureP5Relay(ctx context.Context, link p5RelayLink, src *relayTokenSource, d dualProfile, firstTicket string, poll time.Duration) error {
	if link == nil || src == nil || !hexN(d.Key, 64) || !hexN(d.Session, 48) {
		return errP5RelayNotReady
	}
	st, e := link.p5RelayStatus(ctx)
	if e != nil {
		return e
	}
	if e = src.recoverAfterUSB(ctx); e != nil {
		return e
	}
	ticket := firstTicket
	if !hexN(ticket, 64) {
		ticket = src.takeTicket() // from a (re)issue just now; P5's old session ended with it
	}
	if ticket == "" && st.Session == d.Session {
		switch st.Relay {
		case "ready":
			return nil
		case "pending":
			return errP5RelayNotReady // P5 is still claiming the last ticket
		case "rebind":
			// P5 restarted (new boot): it still holds this topic's Auth
			// session; re-send only the sealed key over USB. No cloud call.
			if link.provisionP5Relay(ctx, p5RelayProvisionBody{d.Endpoint, d.Publishable, d.Session, d.Key, ""}) == nil {
				return nil
			}
			// P5 lost its grant: fall through to a fresh ticket.
		}
	}
	if ticket == "" {
		if ticket, e = src.newTicket(ctx); e != nil {
			if _, state := src.snapshot(); state != relayStateLost {
				return e
			}
			// The board's own session was just refused: re-issue once (the
			// USB re-verification above still holds for this round).
			if e = src.recoverAfterUSB(ctx); e != nil {
				return e
			}
			if ticket = src.takeTicket(); ticket == "" {
				return errP5RelayNotReady
			}
		}
	}
	if e = link.provisionP5Relay(ctx, p5RelayProvisionBody{d.Endpoint, d.Publishable, d.Session, d.Key, ticket}); e != nil {
		src.putBackTicket(ticket)
		return e
	}
	for i := 0; i < 30; i++ {
		select {
		case <-ctx.Done():
			return errP5RelayNotReady
		case <-time.After(poll):
		}
		st, e = link.p5RelayStatus(ctx)
		if e != nil {
			return e
		}
		if st.Session != d.Session {
			continue
		}
		switch st.Relay {
		case "ready":
			return nil
		case "refused":
			return errP5RelayNotReady // ticket used or refused: a fresh one next round
		case "retry":
			src.putBackTicket(ticket) // P5 was offline; the ticket is still unused
			return errP5RelayNotReady
		}
	}
	return errP5RelayNotReady
}
