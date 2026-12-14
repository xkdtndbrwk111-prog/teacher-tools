# Protected dual trial preparation (Windows, NOT RELEASE)

The native broker accepts an explicit `--dual-provision --profile <absolute
isolated path ending dual-native-profile>` mode. No values on CLI other
than these flags; input is a local trusted JSON stream via stdin, bounded
to 32 KiB. No token output. Uses CurrentUser DPAPI for board.dat and dual.dat.
Existing profile data is never overwritten. A partial write is not usable
for startup; inspect and explicitly remove only the newly created isolated
profile before retrying. No auto cleanup of preexisting data.

Input shape: {"credential":{endpoint,pin,boardId,token,classId,classLabel},
"dual":{version,adbPid,adbPort,adbPath,adbPin,serial,endpoint,publishable,
jwt,session,board,boot,key}}. See DUAL_BROKER_TRIAL.md for formats.
All credentials supplied by approved local provisioning, not generated
from chat or Git. Pairing must already be approved by teacher on same
synthetic P5; health-client pairing file can be imported by a trusted
local setup operator after its process has exited and exact forward has
been removed. Do not run both senders. On the PC the approved ADB process
and device must be present; verifies exact pinned TLS identity/boot
through a fixed owned forward before saving. No activation, room
mutation, cloud connection, or automatic approval during provisioning.
The actual device app still needs its app-private credentials file and
real private-realtime-v2 config. Do not distribute secrets by APK/Git.

This is only the PC-side import/verification primitive, not a complete
cross-device provisioner. Live hosted project and physical test pending.

## Paired synthetic preparation (new opt-in)
Use `--dual-provision-pair --profile <fresh absolute dual-native-profile>`.
Trusted local stdin JSON (never display, paste into chat or commit):
- credential: same already teacher-approved Credential as above;
- adb: adbPid, adbPort, adbPath, adbPin, serial (approved exact owner);
- relay: endpoint, publishable, session, boardJwt, p5Jwt (same approved topic
  from local prepare_auth probe, two different users and sessions).
No boot or key input. The broker reads the live authenticated P5 boot through
the approved fixed USB forward and generates a fresh 256-bit key. Only
Classroom-Relay and short-lived synthetic tokens (2–20 min left) are accepted.
Local claims checks do not verify signatures or membership; the authorized
SQL operator must already have approved the exact topic and both Auth sessions.
Outputs: CurrentUser DPAPI board.dat and dual.dat; p5-session.json with only
the eight P5 fields, a protected Windows DACL for the current user, CREATE_NEW.
This last file is temporary plaintext: transfer only by an approved private
local method into the explicitly approved Android test app import, never via
ADB shell/files, chat, Git or public storage; delete local and temporary
copies after verified import. No automatic transfer. No credentials on stdout.
Keep the profile directory private and non-synced. Do not run health client
or leave its forward active. Start the matched broker only after phone import.
No existing file is overwritten. The dual.dat record is written last; failed
handoff/board creation cannot produce a complete startup profile. Failure
attempts to remove only the new handoff. On failure inspect only the new isolated
profile, never replace operating data. Actual Windows ACL, phone import and
live end-to-end verification remain field gates. No production token renewal.

## Local preparation helper (synthetic, Windows Python 3.11+)
`tools/hoja-private-relay-trial/provision_pair_local.py` combines the approved
health-client pairing JSON, prepare_auth probe.json and trusted ADB metadata
JSON (adbPid, adbPort, adbPath, adbPin, serial). Supply only paths and approved
class-id/class-label, the verified broker executable SHA256 and fresh absolute
dual-native-profile directory. It invokes the native pair command over stdin
without a combined plaintext file or token output; drops old forward and
outsider tokens. Before running, the operator MUST check source/target
directories are local, unsynced, current-user-only ACL (the explicit
--confirm-private-local-files is an acknowledgement, not automated ACL
verification), and binary digest from the trusted isolated field kit.
No reuse of health-client forward or concurrent sender. Exact CLI options
are available via --help. Actual USB authentication and boot/claim checks
remain in the broker; no live accounts or membership changes here.
