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
