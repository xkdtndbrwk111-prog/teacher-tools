# Sealed minimal relay v2 — isolated candidate only

This is an application-layer fixture, not a Supabase connection. It derives
direction-separated AES-256-GCM keys from a synthetic 32-byte secret and binds
ciphertext to board, P5 boot and approved session. The P5 adapter uses its
existing durable transport fence, receipt and room operations. All errors are
generic. Transport payload is bounded and strictly allowlisted. No plaintext
credentials are sent in the relay payload.

The existing v1 parser remains a separate historical rehearsal; v2 is not
wire-compatible. The candidate supports activation, explicit minimal state,
receipt lookup and setup/ready/start of an existing room. It never repeats an
already-recorded mutation. Cloud open, QR, roster, final details and periodic
state are intentionally unsupported; opening a room with a missing approved
roster is not a permissible fallback.

Remaining release blockers: approved provisioning/rotation/revocation of the
local board credential and unique session key; verified private Realtime
channel authorization and authenticated session lifecycle (including expiry,
rate limiting and replay policy); native counterpart and single journal
coordinator; Android package, actual device and isolated cloud verification.
No network listener or Supabase project changes. Do not use real student data.
