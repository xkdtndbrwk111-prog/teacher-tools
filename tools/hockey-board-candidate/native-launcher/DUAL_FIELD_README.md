# One-phone USB / private relay field kit — NOT RELEASE
Synthetic only. Codex owns device/ADB. Use the approved dedicated phone and
normal RSA authorization; no shell/files/install via ADB, no wireless or TCP
debugging, no policy changes. Keep other phones disconnected for first trial.
Match Android `kr.hoja.classroom.usbautorelay16klab` candidate `89fe3ad56df28950c7ab3364c55a439e9f6e2653`, P5 `1667e5c61692c2a95660c470569e022ab84eff0f`, game `6e34cc8b7b66d7ccac8f2731b22993daf4123386` (Android CI 49736812606). Old frozen kits remain unchanged. Mac physical tests passed with this exact APK (air hockey live handoff, bubble finish during relay, committed reply loss). Windows CI proves preparation and synthetic compatibility only; physical Windows remains NOT TESTED. APK SHA256 75891f979dcca9b13fac262d563ce079d6bde67e825fc723a90a5587a3364391. Reuse installed exact package after verifying signature/hash; no reinstall unless separately approved. USB rearm requires fresh in-app approval after automatic OFF; do not silently enable debugging.
No use of actual student data, operational activation or deployment.

1. Verify archive and manifest from approved Actions run, use a local unsynced
   folder with private ACL. Run Windows PowerShell 5.1:
   .\Run-Dual-Isolated.ps1 -Stage Prepare
   This creates a fresh restricted trial root, not a process. Record its path.
2. Start synthetic P5 on phone; teacher approves board pairing using approved
   health client. Exit client, remove only its exact forward. Do not run two
   health senders. Record approved ADB owner metadata and authenticated class
   scope. Fresh Auth probe credentials and exact membership approval only
   after both runners ready. Do not change project settings without approval.
3. Use bundled provision_pair_local.py --help (Python 3.11+). Supply approved
   local pairing/probe/ADB metadata paths, class ID/label, printed profile,
   broker and SHA256. Check private ACL of each input and output. The broker
   independently authenticates USB, generates both sides, DPAPI stores board
   profile; temporary phone JSON is not output to terminal. No secrets in chat.
4. Import p5-session.json using Android's in-app picker via approved private
   local file transfer, NOT ADB shell/files. Confirm live boot match with cable
   attached. Remove temporary source copies including Windows handoff.
5. .\Run-Dual-Isolated.ps1 -Stage Run -TrialRoot "<printed root>" -PhoneImportConfirmed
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
