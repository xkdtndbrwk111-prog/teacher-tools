# Private Realtime receiver — isolated candidate only

Based on Claude's P5 standby 15e305b. Adds mode private-realtime-v2 alongside
unchanged probe. No Android or production changes. Config relay.mode plus
credentialsFile absolute path, owner-only regular file, provisioned out of
band for an isolated synthetic project. Fields: endpoint, publishable, jwt,
session, board, token, boot, key (hex 32 bytes). No sample secrets, no default
project. Board/P5 boot must already match; trusted provisioning after boot
and native credential/key storage still required, do not put file in APK/Git.
Factory reads file when standby starts. Short-lived user JWT and exact
private topic RLS must be approved and verified independently.

Uses the same v1.0.0 private Broadcast wire as native e664c13. Receiver
sends only matching encrypted reply events, no live state, and protocol
heartbeats during standby-active session. Serial bounded handler, limited
outstanding ACKs, 8 incoming requests/second, cancel closes socket. Existing
P5 server fence/receipt is authoritative. Fake socket test plus full P5
regression; not a real Supabase or physical test. Standby's 'receiving'
indicator denotes worker running, not successful channel join. Actual
readiness and first-request discovery still require a handshake before
sending mutation; credentials expiry/rotation/revocation, board-only
failure with cable attached, and actual isolated project tests are open.
