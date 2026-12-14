# Hosted private relay verification — local opt-in only

This test is intentionally skipped by normal CI. It uses the existing native
WebSocket TLS implementation and real Supabase join responses; it does not
connect to a P5, alter a project, install an APK, or send a game command.

Prerequisite: approved dedicated test project, private-only Realtime, policy
applied, distinct short-lived synthetic Auth sessions. Provision protected
local JSON (0600, outside repository) with exact keys endpoint, publishable,
session, boardJwt, p5Jwt, outsiderJwt, wrongSessionJwt, expiredJwt, revokedJwt.
The board/P5 JWT session membership rows are active; outsider has no row,
wrongSessionJwt is a separate auth session of board user without membership,
expiredJwt is a genuinely expired signed token, revokedJwt has a revoked
membership row. JWT values must never be pasted into chat, shell arguments,
logs, APK or Git. Positive JWTs expire within 20 minutes. Use macOS/Linux
local operator only; no GitHub Actions or Windows secret file.

Run from tools/hockey-board-candidate/native-broker:
```sh
HOJA_RELAY_PROBE_FILE=/absolute/path/to/protected-probe.json go test -count=1 -timeout=4m -run '^TestHostedPrivateRelayOptIn$' -v ./internal/nativeboard
```
Expected: explicit negative phx_reply status error for outsider, wrong
session, expired, revoked membership, other topic, anonymous and public
channel. A timeout, network failure or disconnect alone is inconclusive and
fails the gate. Two approved peers must join and deliver an encrypted
random challenge both directions with ACK and authenticated ciphertext.
No real room/student payload. Presence denial, real P5 activation and USB
return still need separate hosted test. Revoke sessions, remove only
trial memberships and securely dispose of the probe file after testing.
No automatic hosted execution. Do not use production projects without
explicit owner approval.