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
//	  -> {"relay":none|pending|ready|refused|retry,"session":...}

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

// ensureP5Relay runs at each authenticated USB contact (activation). If P5
// already holds access for this pairing's session it does nothing. Otherwise
// it fetches a fresh one-time ticket with the board's own grant (or uses the
// pairing's first ticket) and hands it to P5, then waits briefly for P5's
// claim. Any failure leaves USB untouched and is retried at the next contact.
func ensureP5Relay(ctx context.Context, link p5RelayLink, src *relayTokenSource, d dualProfile, firstTicket string, poll time.Duration) error {
	if link == nil || src == nil || !hexN(d.Key, 64) {
		return errP5RelayNotReady
	}
	st, e := link.p5RelayStatus(ctx)
	if e != nil {
		return e
	}
	if st.Session == d.Session && st.Relay == "ready" {
		return nil
	}
	if st.Session == d.Session && st.Relay == "pending" {
		return errP5RelayNotReady // P5 is still claiming the last ticket
	}
	src.mu.Lock()
	g := src.g
	api := src.api
	src.mu.Unlock()
	if st.Session == d.Session && st.Relay == "rebind" && firstTicket == "" {
		// P5 restarted (new boot): it still holds this pairing's Auth session;
		// re-send only the sealed key over USB. No cloud call.
		if e = link.provisionP5Relay(ctx, p5RelayProvisionBody{g.Endpoint, g.Publishable, g.Session, d.Key, ""}); e == nil {
			return nil
		}
		// P5 lost its grant: fall through to a fresh ticket.
	}
	ticket := firstTicket
	if !hexN(ticket, 64) {
		if _, e = src.Config(ctx); e != nil { // fresh access token for the ticket call
			return e
		}
		src.mu.Lock()
		g = src.g
		src.mu.Unlock()
		if ticket, e = api.Ticket(ctx, g); e != nil {
			return e
		}
	}
	if e = link.provisionP5Relay(ctx, p5RelayProvisionBody{g.Endpoint, g.Publishable, g.Session, d.Key, ticket}); e != nil {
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
		case "refused", "retry":
			return errP5RelayNotReady
		}
	}
	return errP5RelayNotReady
}
