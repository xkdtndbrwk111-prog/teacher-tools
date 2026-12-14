# HOJA private relay hosted trial — results (2026-12-14, Claude)

Project: Classroom-Relay (`yrmxjqlnaqcjprmyfmio`). Code: branch `claude/native76-jwt-expiry-stage`
(local, not pushed) = 13575a1 + 378e5f0 (JWT before/after stage) + 326fcbc (join-result logging).
Access token expiry temporarily 900 s (original 3600 s, restored by owner). 3 synthetic users.

| # | Stage | Expected | Result | Server reply |
|---|---|---|---|---|
| 1 | private: outsider / wrong Auth session / other topic / anonymous | denied ×4 | PASS | Unauthorized: no permission to read topic |
| 1 | private: board↔P5 sealed random challenge both ways, ACK + AEAD open | delivered | PASS | — |
| 2 | revocation-before (board) | allowed | PASS | — |
| 3 | revocation-after (revoked=true at 11:47:41 UTC, new connection) | denied | PASS | Unauthorized |
| 4 | membership-expiry-before (P5) | allowed | PASS | — |
| 5 | membership-expiry-after (expires 11:48:24, joined 11:48:30, JWT still valid) | denied | PASS | Unauthorized |
| 6 | jwt-expiry-before (same board token, dedicated topic) | allowed | PASS | — |
| 7 | jwt-expiry-after (same token, same topic, membership still active until 12:19:35, joined ~12:16) | denied | PASS | InvalidJWTToken: Token has expired 992 seconds ago |
| 8 | public channel (separate project-wide gate) | denied only if public access OFF | allowed (public access ON, unchanged) | join ok, no transport error |

Private-channel verdict: PASS (stages 1–7). Public gate: OPEN (recorded separately, setting unchanged).

Notes / open issues
- Revocation and membership expiry take effect at rejoin; an existing socket is not cut (by design, not tested live).
- Revocation and membership-expiry denials return the same generic "Unauthorized"; only before/after comparison distinguishes them. JWT expiry returns a distinct InvalidJWTToken reason.
- Not tested: whether a public-channel subscriber on the same topic name can see private broadcasts while public access is ON. Should be checked before field use.
- Presence denial, real P5 activation, USB return, delayed-cloud rejection: not in this trial.

Cleanup: 3 trial membership rows deleted (2 on topic 4b99…, 1 on JWT topic 26a5…). Read-back: membership 0 rows,
trial users 0, auth sessions 0, policies trial_own_membership / trial_receive_broadcast / trial_send_broadcast kept, table kept.
Logs 01–08 in this folder: scanned, no JWT/key/password.
