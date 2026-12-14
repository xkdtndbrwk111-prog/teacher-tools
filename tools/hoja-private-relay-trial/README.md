# HOJA isolated private Realtime trial — NOT RELEASE

No hosted project has been modified. Connected account currently has two
existing projects (Hall-of-Fame and Classroom-Relay); no independently
approved disposable project identified. Do not apply this SQL to either.
Create/select a dedicated test project only with owner approval and cost
review. Use synthetic board/student data.

## Authorization
Follow https://supabase.com/docs/guides/realtime/authorization.
Disable Allow public access in Realtime Settings and ensure
hoja_relay_trial is NOT in the Data API exposed schemas. Verify no
existing policies on realtime.messages; SQL aborts if not a clean target.
Apply policy.sql only after explicit project verification. No service
role/secret key on either client. Provision two different authenticated
user sessions, one per endpoint; admin inserts exactly two membership
rows using server-verified auth user UUID and JWT session_id, with
identical random 24-byte session topic (hoja-p5-v2- + lowercase hex).
Membership expires no later than JWT expiry. For first test use
a 10–15 minute JWT lifetime, and re-provision before expiration.
No membership write permission for clients; user_metadata ignored.
Use project publishable key and each endpoint's own JWT.
Generate a random 32-byte sealed relay key, scoped to the same P5 boot
and board ID; keep it out of SQL, Git, APK, console and chat.

Policies control broadcast read/write at JOIN; neither event-level
direction nor immediate session revocation is guaranteed by RLS.
Sealed P5 protocol checks direction, request ID and epoch. Cached
Realtime permissions persist for connection duration; expiry/revocation
requires disconnecting both peers, revoking sessions and rotating the
sealed key/session. The first field test must verify actual denial:
anon, other user, different session, other topic, expired/revoked join,
presence, and public join. Never use these SQL fixture results as proof
of real hosted Realtime behavior.

## Verification gates
Local PostgreSQL CI creates minimal auth/realtime fixtures and checks
RLS predicates, no real auth users or secrets. It is not hosted Supabase.
On approved dedicated project: verify RLS + public-channel disable,
use synthetic user JWTs, test allowed and denied joins with actual
WebSockets, then encrypted readiness and one activation against P5,
same-room receipt, USB return, delayed-cloud rejection. No real student
roster or scores through cloud. Measure cloud egress/requests when USB
normal and after return (zero new application exchanges).
Provisioning to Windows DPAPI and Android owner-only app-private storage
is separate; current APK remains probe. Do not publish or field-test
live relay until both sides are provisioned and tested.
