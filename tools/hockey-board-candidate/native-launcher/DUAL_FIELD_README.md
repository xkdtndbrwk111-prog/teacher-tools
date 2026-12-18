# One-phone USB / private relay field kit — NOT RELEASE
Synthetic only. Codex owns device/ADB. Use the approved dedicated phone and
normal RSA authorization; no shell/files/install via ADB, no wireless or TCP
debugging, no policy changes. Keep other phones disconnected for first trial.
P4 kit (NOT RELEASE): match the Android test APK, P5 and game recorded in this kit's `field-inventory.json` `matchedCandidate` (P5 `6d8d4ede` result-review gate, package `kr.hoja.classroom.usbrelayreviewlab`). Earlier pins in older kits (Android 89fe3ad/c9387c4, P5 1667e5c/561c92c) are not this kit's match. Install or reuse of any APK needs separate approval; deploy the Windows kit before or together with this P5 (result-review UI first). Physical Windows and phone runs remain NOT TESTED.
No use of actual student data, operational activation or deployment.

1. Verify archive and manifest from approved Actions run, use a local unsynced
   folder with private ACL. Run Windows PowerShell 5.1:
   .\Run-Dual-Isolated.ps1 -Stage Prepare
   This creates a fresh restricted trial root, not a process. Record its path.
2. Native pairing (P4, no Python, no loose executable). Approved adb.exe
   (digest in the broker approved inventory; empty inventory = HOLD) runs as
   the single 127.0.0.1:5037 server, phone RSA-approved, one USB device only.
   .\Run-Dual-Isolated.ps1 -Stage Run -TrialRoot "<printed root>"
   (first run, unpaired). Tray > 멀티게임 메인 서버 연결 opens the native
   pairing dialog: P5 address:28864, certificate SHA-256, board ID (random,
   or the existing one to re-pair), class ID/label, one-time code, adb.exe
   location and the approved trial relay JSON (only five fields are used).
3. The launcher runs its own embedded, digest-verified broker with
   --dual-native-pair. Compare the displayed board ID on the phone and approve
   within 115 s. The broker verifies the ADB owner/path/digest, redeems the
   code over USB, reads the live P5 boot, DPAPI-stores board.dat/dual.dat and
   writes p5-session.json once (owner-only). Nothing secret is displayed.
4. Import p5-session.json using Android's in-app picker via approved private
   local file transfer, NOT ADB shell/files. Confirm live boot match with cable
   attached, then press 가져오기 완료 (deletes only that temporary file).
5. Close the board, then
   .\Run-Dual-Isolated.ps1 -Stage Run -TrialRoot "<printed root>" -PhoneImportConfirmed
   Explicit dual flags only, no separate hockey flag. UI readiness is not
   connection proof. Verify authenticated USB, same P5 boot/class, no new cloud
   application exchange. No actual classroom roster.
6. Two synthetic participants per game first: Bubble and Hockey, then separate
   22-participant runs (Hockey 11 matches) only under a separate approved capacity trial. Check exact P5 room/boot/fence,
   disconnect cable/ADB silence, minimum teacher messages only, game continues,
   QR/detail hidden, reconnection restores exact room and results, delayed old
   commands denied, ambiguous receipts read-only/no replay. Record count of
   cloud application requests in steady USB vs transition, reconnect latency,
   game/host load and result consistency. Stop if trust mismatch, expired Auth,
   network policy or unexpected actual data. No capacity claim from CI.
7. Close board normally, stop test P5 before deleting file/revoking membership
   (revocation alone does not close an existing socket). Only separately approved exact trial rows/users
   cleanup (previously denied membership deletion remains HOLD), retain sanitized evidence, remove private trial credentials and
   root after review; never delete operating data. A new root per trial,
   no automatic reuse. Two phones are a separate later expansion test.

CI preparation-only validation does not start the dual broker or use credentials;
ordinary UI launch smokes remain separate. Hosted public/private isolation,
forgery and Presence verification is required before field qualification.

See WINDOWS_FIELD_RUN.md for exact result/coin fixture boundaries and test order. Do not treat fixture coins as the actual operational ledger.
