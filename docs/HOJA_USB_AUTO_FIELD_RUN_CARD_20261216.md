# USB automatic setting lab — frozen field run card (2026-12-16 KST)

Status: preparation only; travel pause. No phone, permission, install, production settings or data touched. Field approval required independently of CI. Owner: GPT design / separately authorized Claude or Codex field execution.

## Frozen pair (do not replace with fault-gate branch)
- Android e3f18f36722195c0cec2740ce185d47c7bbcc52f, package kr.hoja.classroom.usbautolab, [artifact 16935929114](https://github.com/xkdtndbrwk111-prog/HOJA-CLASSROOM-ANDROID/actions/runs/49663164487/artifacts/16935929114). APK SHA-256 81a6a54b4377316439464b12ece11b327cdcac0cfbf7c5ca412ea7d9f18a4893.
- Windows [artifact 16898424169](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49579759402/artifacts/16898424169), ZIP SHA-256 178f65b0e58b92a1e4053392b0d31d35f49faf27c9241291c86402ab7b8defef.
- P5 5faa8c4, game 6e34cc8; new synthetic one-class profile only, prior pairing/profile/operations untouched. Verify ZIP inventory and hashes before running.
- Dedicated approved S25 + approved Windows PC only, normal RSA. Separate explicit approval for installation, special test permission, physical action, and cleanup; no actual grant or command is authorized by this note. Never use production students, keys, relay, account or live classes. No wireless debugging, arbitrary forwarding, security-policy bypass, broad RSA reset, or ADB shell as product transport.

## A–G mandatory supervised path
| Stage | Check | Evidence / stop condition |
|---|---|---|
| A | Separate synthetic profile, ready P5 + both game hosts; approved single synthetic class paired; actual developer-options OFF and cable detached | Both ready, actual OFF manually observed. If initial setup needs separate approval, stop. |
| B | Windows board starts before USB; open the app's USB automatic-control one-shot dialog | First journal may require recovery-only approval; confirm actual OFF then explicitly approve again only after recovery completion. No ON on recovery-only. |
| C | Confirm ARMED, connect only approved PC | Record time of physical connect, UI ON request, actual setting ON and Windows enumeration separately. No manual ON to disguise failure. |
| D | Normal RSA if needed, existing P5 authentication, ACTIVE, read-only authenticated status | Record auth time, stable read sequence; no secrets/QR codes or student data in report. USB function alone is not authentication. |
| E | Disconnect while ACTIVE | Record immediate board-path loss, OFF request and actual developer-options OFF (separately). If OFF cannot be verified or is still ON, manually OFF immediately, stop test and report. |
| F | Confirm P5 and both hosts still available, same boot/scope | No forced server restart to clear evidence. If state changed, report rather than assume. |
| G | With actual OFF and detached, recovery-only action then another explicit arm | Recovery alone must not ON; no inherited consent, no spontaneous ON after reconnect. Finish via test-stop (not server stop) and verify actual OFF, then normal server cleanup. |

Candidate bounds: baseline 10 s with 1 s stable detached signal, arm 90 s, enable 8 s, board proof 15 s, lease 15 s, disconnect debounce 1.5 s; outer lab cap 5 min. Polling and local calls add latency; these are code thresholds, not measured physical guarantees.

## Separate optional fault cases — only after baseline PASS and explicit approval
- No authentication: timeout, best-effort OFF, actual OFF manually verified, P5/hosts retained. No weakening RSA or P5 authentication.
- Stop test while ACTIVE: OFF request vs actual OFF, servers retained. UI background/return must not be confused with process termination.
- Process death / permission loss: not part of first run; do not intentionally induce while live without separate supervised recovery plan and approval. Immediate OFF is not guaranteed. On accidental failure manually verify/restore OFF; reopening must not auto-enable.
- Charging-only cable/wall charger and consecutive unattended rearm: not established and not approved. Do not activate on an unapproved PC or charging setup.

## Record
Use elapsed monotonic timestamps (connect, request, enumeration, authenticated ACTIVE, detach, request OFF, actual OFF, recovery-only, next explicit arm), final status/reason, P5/game availability and any unverified steps. UI "request accepted" is not setting readback; missing USB adb extra is not proof of global OFF. No screen capture of protected content or extraction of secrets. Report PASS/FAIL/NOT RUN per stage, manual OFF confirmation and cleanup of only this test's artifacts and permissions. If cleanup cannot be confirmed, mark HOLD. Actual Supabase auto handoff, unattended consecutive rearm, 22-person field play and release remain separate gates.

## Source basis
[AutoJournalPort](https://github.com/xkdtndbrwk111-prog/HOJA-CLASSROOM-ANDROID/blob/e3f18f36722195c0cec2740ce185d47c7bbcc52f/android/app/src/debug/java/kr/hoja/usbsession/AutoJournalPort.java) · [PoolUsbShadow](https://github.com/xkdtndbrwk111-prog/HOJA-CLASSROOM-ANDROID/blob/e3f18f36722195c0cec2740ce185d47c7bbcc52f/android/app/src/debug/java/kr/hoja/classroom/poolpilot/PoolUsbShadow.java) · [Controller](https://github.com/xkdtndbrwk111-prog/HOJA-CLASSROOM-ANDROID/blob/e3f18f36722195c0cec2740ce185d47c7bbcc52f/android/app/src/debug/java/kr/hoja/usbsession/UsbSessionController.java) · [CURRENT](CURRENT.md).
