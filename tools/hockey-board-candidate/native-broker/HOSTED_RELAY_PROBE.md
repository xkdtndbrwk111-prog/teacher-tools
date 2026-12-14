# Hosted private relay probe — staged, local opt-in only

Run locally from tools/hockey-board-candidate/native-broker. Normal CI
skips hosted tests. Use the approved Classroom-Relay project and the
owner-only probe.json produced by prepare_auth.py. No real P5 or student
data; no DB writes from the Go probe. See tools/hoja-private-relay-trial/
AUTH_PREPARATION.md for required DB operations between stages.

```sh
HOJA_RELAY_PROBE_FILE=/absolute/probe.json HOJA_RELAY_PROBE_PHASE=private go test -count=1 -timeout=4m -run '^TestHostedPrivateRelayOptIn$' -v ./internal/nativeboard
```

Separate phase values: private, revocation-before, revocation-after,
membership-expiry-before, membership-expiry-after, jwt-expiry-before,
jwt-expiry, public. Both jwt stages also need HOJA_RELAY_JWT_TOPIC (from
jwt-expiry-topic.txt) and HOJA_RELAY_EXPIRED_TOKEN_FILE (run-1 board token).
Denials log a sanitized server reason (printable, truncated, JWT redacted).
Use SAME file for each before/after pair. Verify DB update and timestamp
between them; preserve nonsecret results. jwt-expiry additionally requires
HOJA_RELAY_EXPIRED_TOKEN_FILE with a real signed expired token; use fresh
valid probe config. The expired token's denial alone does not establish
the server's internal denial reason; report JWT expiry separately from
membership expiry, and retain the first run's successful signed-token
evidence. Public gate separate; expected deny only with public access OFF.
Explicit server join errors required; network failure or timeout is not PASS.
Private positive peers verify encrypted random bidirectional delivery.
No automatic test data cleanup, global setting changes, or hosted CI.

## Extra stages (prepared 2026-12-14, not yet run)
Same probe.json from a fresh prepare_auth.py run with membership.sql applied
(both rows active). Each is its own verdict; run within the membership window.
- isolation: board+P5 private members and an outsider joined to the PUBLIC
  channel with the identical topic name. Private broadcast must reach P5
  (control) and not the public peer; public sends (request and reply events,
  ACKed) must reach neither private member. If the public join is denied
  (public access OFF), isolation holds trivially and is logged as such.
- forgery: member-delivered wrong-key, tampered and reflected packets must
  fail AEAD open (genuine control must open). HTTP broadcast API
  (/realtime/v1/api/broadcast, private=true): member control must deliver;
  outsider and anonymous sends must not reach P5. HTTP status is logged.
- presence: both members join with presence enabled; a track from board
  must not be accepted and no presence entry may reach P5. A presence-enabled
  join refused for a member is logged as "denied at join".
A silent watch is PASS only if the socket stayed healthy for the full window.
Production join config keeps presence disabled; only this stage enables it.
