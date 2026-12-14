# Opt-in Windows dual broker execution candidate — NOT RELEASE

`boardnative --profile <isolated approved profile> --dual-trial` requires
existing CurrentUser DPAPI board.dat and dual.dat; same single-owner lock.
dual.dat exact JSON fields: version=1, adbPid, adbPort, adbPath, adbPin,
serial, endpoint, publishable, jwt, session, board, boot, key (32-byte hex).
No provisioning command or default credentials in this branch; provision
through trusted local setup separately. Startup requires the same USB P5 boot,
no active cloud fence, then advances the USB epoch before serving. An existing
cloud fence after restart fails closed; no automatic restart recovery.

Approved ADB owner is pinned to PID/image/digest, device serial, fixed
28866 remote port and loopback listener. Clean absence / confirmed old
server exit / typed reachability error trigger ordinary loss; unverified
device, malformed listing, foreign mapping or identity fail closed. Recreate
only after old mapping is absent, same approved serial and owner.
New ADB server process must receive fresh native approval. USB health
2s target may be delayed by serialized pipe operations or ADB/TLS overhead.

Pipe adds transport-status, minimal-refresh (explicit teacher operation).
Legacy current in cloud mode returns cached minimal projection only; no
periodic cloud poll. Other cloud operations restricted to existing-room
setup/ready/start; no open, QR, result detail, roster, retry. Windows host
must handle distinct native-board-minimal-v1 and hold states; existing
UI not wired. No active production use, no live cloud/physical test.
