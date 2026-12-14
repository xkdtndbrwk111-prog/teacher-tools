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
