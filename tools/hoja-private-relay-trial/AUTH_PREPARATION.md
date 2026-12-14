# Existing Classroom-Relay: staged local Auth rehearsal (NOT RELEASE)

Owner-selected existing project; migration 20261214110719 is applied.
No Auth admin endpoint or project settings mutation available in GPT's
connected tools. Owner/authorized local operator must use the dashboard.
No service_role, direct auth.users writes, secret logging or real user data.

1. Record actual original Auth JWT expiry. If owner approves and confirms
no existing Auth consumer impact, temporarily set 900 seconds. Restore the
recorded original value (do not assume 3600) after tests; revoke test sessions.
Three confirmed synthetic accounts, prefix hoja-relay-trial, distinct
board/P5/outsider; board signs in twice for wrong-session test.
2. Run `python3 prepare_auth.py --output "$HOME/hoja-relay-trial-<unique>"`.
Enter credentials privately in local terminal; do not paste into chat.
Use official Go toolchain if unavailable (operator approval for installation).
3. Apply only generated membership.sql with authorized DB operator, verify
exactly two active rows for the exact topic and Auth session IDs.
Run private probe immediately; no expired token or fourth user required.
4. With SAME protected probe.json and still-valid JWTs, run revocation-before
(approved board), close connection; apply scoped revoke-board.sql (one row,
verify revoked=true); run revocation-after (explicit denial). This is
rejoin revocation, not immediate live socket revocation.
5. Run membership-expiry-before (approved P5), apply scoped expire-p5.sql
(one row, verify recorded expiry), wait until database time is past expiry
while P5 JWT remains valid, run membership-expiry-after. Do not conflate
this with expired JWT. Both before/after results required.
6. Preserve earlier genuinely signed board token in owner-only local file
until it expires. Prepare fresh sessions if necessary. Run jwt-expiry
with fresh config and HOJA_RELAY_EXPIRED_TOKEN_FILE. Separate negative
test; do not claim expiry solely from missing membership.
7. Public-channel check is a separate project-wide release gate. Existing
public channels unchanged. Run only explicit public phase, never count
failure as a failure of private tests. Do not disable global public access
without impact review/owner approval.
8. No live hosted tests from CI. Keep logs free of secrets, revoke synthetic
sessions and remove trial memberships after test; restore Auth expiry.
Actual P5 activation and Android integration remain subsequent gates.
