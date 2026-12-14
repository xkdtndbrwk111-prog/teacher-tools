# Private Realtime exchange candidate (not release)

Protocol: https://supabase.com/docs/guides/realtime/protocol and
https://supabase.com/docs/guides/realtime/authorization.
Supabase changelog.md could not be retrieved during this review.
Explicit approved hosted project, publishable key, short-lived authenticated
user JWT, preapproved 48-hex session. The JWT payload is parsed only to reject
invalid/expired/privileged candidates, never to authorize access; server JWT
validation and exact topic membership RLS are required. No credentials in Git.
No change to existing Supabase project, schema, keys or legacy public channel.

Topic hoja-p5-v2-<session>; protocol 1.0.0, private=true, ack=true, self=false,
presence disabled, no postgres_changes. Broadcast events hoja-p5-request and
hoja-p5-reply carry {exchangeId,packet} (48-hex ID, standard base64 sealed v2).
Reply echoes exchangeId; the native sealed client validates encrypted request
ID/epoch/boot. Relay ACK is not P5 proof. One bounded exchange per explicit
request, no reconnect/retry, no application polling, no idle board connection;
15s deadline below heartbeat interval. Close immediately after result.
Android receiver readiness, missed initial broadcast and join overhead must be
measured and solved; the current candidate fails closed rather than resending.
No default production config or call sites; fake protocol tests, not real cloud.
Private topic membership, JWT issuance/rotation, provisioning and actual
end-to-end isolated project qualification remain blockers. No student data.
