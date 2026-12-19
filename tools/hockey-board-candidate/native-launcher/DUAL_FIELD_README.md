# One-phone USB / private relay field kit — NOT RELEASE
Synthetic only. Codex owns device/ADB. Use the approved dedicated phone and
normal RSA authorization; no shell/files/install via ADB, no wireless or TCP
debugging, no policy changes. Keep other phones disconnected for first trial.
Home-test kit (NOT RELEASE, 2026-12-19): match the Android test APK, P5 and game recorded in this kit's `field-inventory.json` `matchedCandidate` (teacher integration: P5 `fde9e0d8`, Android `0617d338`, package `kr.hoja.classroom.usbrelayreviewlab`). Older pins (P5 6d8d4ede/1667e5c/561c92c, Android 89fe3ad/c9387c4/0d82db26) are not this kit's match. Install or reuse of any APK needs separate approval. Physical Windows and phone runs remain NOT TESTED beyond the recorded home test.
No use of actual student data, operational activation or deployment.

1. Verify archive and manifest from approved Actions run, use a local unsynced
   folder with private ACL. Run Windows PowerShell 5.1:
   .\Run-Dual-Isolated.ps1 -Stage Prepare
   This creates a fresh restricted trial root, not a process. Record its path.
2. Code-only registration (2026-12-19). Before the run the operator places
   the approved platform-tools adb.exe under platform-tools\ in the kit
   folder (its digest must be in the broker's approved inventory; the
   launcher starts it only after the broker confirms the digest). Phone
   RSA-approved, one USB device only, phone app 교실 서버 시작 pressed.
   No relay-trial.json and no phone file import any more.
   .\Run-Dual-Isolated.ps1 -Stage Run -TrialRoot "<printed root>"
   (first run, unpaired). Tray > 멀티게임 메인 서버 연결 opens the pairing
   dialog: code field and 등록 시작 only (plus 이전 보드 교체).
3. The teacher types the 8-digit code from the phone, then types the
   confirmation code shown on the PC into the phone and approves (2 min).
   The launcher's own embedded, digest-verified broker (--dual-native-pair)
   reads the address and certificate pin over the approved USB link, redeems
   the code, reads the live P5 boot and DPAPI-stores board.dat/dual.dat
   (owner-only). After the save it sends the one fixed permission grant to
   the HOJA test app (자동 연결 설정 완료/실패) and delivers the phone's relay
   session over USB, issuing relay.dat automatically (무선 예비 연결 준비 완료,
   or later automatically when the internet is reachable). No handoff file
   (p5-session.json) is written. Failures show a plain Korean action
   message; the stage code is in Tray > 관리자 진단 (read-only).
4. The board connects right after registration: the launcher starts the
   paired broker at once and the board page re-initializes (no restart).
   board-pair.log records "pair: paired broker started after registration
   via dialog-commit" right after "pair: committed", while the dialog is
   still open; the dialog then shows "등록 완료 · 휴대폰과 연결되었습니다."
   (or, if the phone is not on USB yet, "등록 완료 · 휴대폰이 USB로 연결되면
   바로 이어집니다."). "이미 등록되어 있습니다" appears only when the dialog
   is opened on a board that was registered before.
5. Later starts:
   .\Run-Dual-Isolated.ps1 -Stage Run -TrialRoot "<printed root>"
   with no extra switch: the committed profile (board.dat + dual.dat, no
   handoff file) is the confirmation. A p5-session.json in the profile is
   still refused (old handoff path); provision kits still need
   -PhoneImportConfirmed. Later starts need only USB + 교실 서버 시작 on the
   phone; the approved ADB server is started in the background. UI
   readiness is not connection proof: verify authenticated USB, same P5
   boot/class. No actual classroom roster.
   Class on a clean PC: without TeacherToolsLocal\seating.json the class is
   the field fallback (win-field-20261216a, label 시험 학급; board-pair.log
   "class=field-fallback"). A new teacher sees that label on the phone
   approval and in the board; the phone must issue the code for the same
   class. Choosing the real class needs a saved class setting first
   (follow-up).
   USB stage in board-pair.log (2026-12-19): the broker reports fixed,
   non-secret stage names as "usb: <stage>", each only when it changes, e.g.
   usb-no-device, usb-device-transient, usb-forward-new-auth-ok, usb-auth-ok,
   usb-auth-failed, usb-forward-failed, mode-usb / mode-checking /
   mode-waiting-usb / mode-supabase / mode-returning / mode-hold,
   start-waiting-usb, start-returned-usb, start-restore-refused,
   return-p5-restarted, hold-boot-mismatch, hold-fence-unknown.
   Phone reboot with the cable in: P5 comes back with a new boot. The board
   returns to USB on its own (return-p5-restarted, then mode-usb) when P5's
   stored fence is still the board's own; anything else stays held
   (hold-...). A board started while the phone's debugging is off asks again
   every 3 s, so the phone's short debugging window is caught.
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

## Backup and restore with phone registration (2026-12-20)

- A backup ("학생 정보 포함/제외 백업") made on a PC with a committed phone
  registration carries one extra boolean, `phoneRegistered: true`. It has no
  board ID, class, code, key or token. On a PC that never registered a phone
  the backup is byte-for-byte the same shape as before.
- Registration files (board.dat, dual.dat, relay.dat, usb.dat, intent.dat,
  transition.dat, forward.dat, p5-session.json) and the ADB key are never in
  a backup: both backup paths copy only fixed setting keys and 5 data files.
- Restoring a marked backup on a PC without a registration shows a guide once,
  after the reload: the board's 멀티게임 button > 등록; the phone shows its replace confirmation.
  Unmarked or old backups and an already registered PC show nothing new.
- Checks: PHONE-RESTORE-GUIDE (node) and PHONE-RESTORE-DASHBOARD (kit build).

## Tray > 이 PC 등록 정보 삭제 (2026-12-20)

- Dual trial only, below 관리자 진단. One confirmation screen; the default
  button is 취소. After deleting, the phone must register this PC again
  (phone app: 기존 호자보드 교체 → new code).
- The paired broker is stopped and page requests are held first; the files
  are then removed while the broker's profile lock is held: board.dat,
  dual.dat, relay.dat, usb.dat, intent.dat, transition.dat, forward.dat,
  p5-session.json, intent-rebind-*.dat. transport-tuning.json, class data
  and the kit stay. The board page reloads unpaired; backups no longer carry
  the phone marker.
- Local only: nothing is sent to the phone or P5 (there is no board→P5
  unregister). The phone still lists the old board until it is replaced there.
- The user's `%USERPROFILE%\.android` folder (the shared adb key) is never
  touched. Kit-private adb keys are not possible with the approved adb 37.0.3
  (it ignores every home-folder override); the key-location choice is with the PO.
- board-pair.log lines: `unregister: confirmed on PC`, `unregister: paired
  broker stopped`, `unregister: done` (or a fixed stage).
- Checks: UNREGISTER-TRAY (static) and UNREGISTER-THIS-PC (csc harness on
  scratch roots, including a held lock, a linked profile and an unchanged
  `.android`).
