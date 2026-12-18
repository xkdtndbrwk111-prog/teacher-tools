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
2. Native pairing, teacher UX (2026-12-18): the teacher types ONLY the
   8-digit code from the phone and approves on the phone. Before the run the
   operator places, in the kit folder: the approved platform-tools adb.exe
   under platform-tools\ (digest must be in the broker approved inventory;
   the launcher starts it only after the broker confirms the digest), and
   the trial relay JSON as relay-trial.json (internal input, automatic
   issuance pending). Phone RSA-approved, one USB device only.
   .\Run-Dual-Isolated.ps1 -Stage Run -TrialRoot "<printed root>"
   (first run, unpaired). Tray > 멀티게임 메인 서버 연결 opens the pairing
   dialog: code field and 등록 시작 only. Address and certificate pin are
   read over the approved USB link; class comes from the board's class
   setting (seating.json), field fallback win-field-20261216a.
3. The launcher runs its own embedded, digest-verified broker with
   --dual-native-pair. Compare the displayed board number on the phone and
   approve within 115 s. The broker verifies the ADB owner/path/digest, redeems
   the code over USB, reads the live P5 boot, DPAPI-stores board.dat/dual.dat
   and writes p5-session.json once (owner-only). Failures show a plain Korean
   action message; the stage code is in Tray > 관리자 진단 (read-only).
4. Import p5-session.json using Android's in-app picker via approved private
   local file transfer, NOT ADB shell/files (전달 파일 위치 열기 shows it).
   Confirm live boot match with cable attached, then press 휴대폰에서 가져오기
   완료 (deletes only that temporary file and records the confirmation).
5. Close the board, then
   .\Run-Dual-Isolated.ps1 -Stage Run -TrialRoot "<printed root>"
   (-PhoneImportConfirmed still accepted; the dialog confirmation is enough).
   Later starts need only USB + 교실 서버 시작 on the phone; the approved ADB
   server is started in the background. Explicit dual flags only, no separate
   hockey flag. UI readiness is not connection proof. Verify authenticated
   USB, same P5 boot/class, no new cloud application exchange. No actual
   classroom roster.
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
