# Matched USB auto / private relay field card — 2026-12-16 KST
NOT RELEASE. GPT APK/USB owns this candidate; Codex/Claude execute approved physical trials. No operating installation, actual student data, new permissions or production Supabase mutations authorized by this card. First run frozen Windows baseline 08f9a56 + Android e3f18f3 separately (see HOJA_USB_AUTO_FIELD_RUN_CARD_20261216.md). Do not silently replace either pin.

## Exact matched kit, independently downloaded and checked
| Item | Source / SHA256 |
|---|---|
| Android ZIP | [49707273416 / 16958825155](https://github.com/xkdtndbrwk111-prog/HOJA-CLASSROOM-ANDROID/actions/runs/49707273416/artifacts/16958825155) · a48b0ae4ce03630324ffc3cefafa4e2541e7df789f8b48b8554b28771c61517d |
| Android APK | 2b1f05ec706595fc26641c88ad655ee87db4f0816b0dd6f7d29e3188fef27765 · kr.hoja.classroom.usbautorelaylab · debug signer fd65257231635cadd68a73187e45258ab2f946107a8e4ba75266b1e451ae231c (CI signer report; not independently re-run apksigner) |
| Android / P5 / game source | bac09e4ca07a19e064dd8b0ad2ce25b5db732358 / cb746f1a124ded826356b69c49fccf88d999d955 / 6e34cc8b7b66d7ccac8f2731b22993daf4123386 |
| P5 / game native library | 0e2216b196e3bae93a7a1e0982ed818b87eaf0f9748766da4deb3b45b4f09f72 / 41c05357e6c99d1c277da8e2c93977d2b9680e1ece7ee75c452fe952bbf00e480 |
| Windows ZIP | [49711330214 / 16959891241](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49711330214/artifacts/16959891241) · cc6cf07c7c94c6b99db82121d81bc2d44855f6c07116bcdb4a599e58997dfd81 |
| Windows source / launcher / dual provisioning broker | e60c2a67b48a03639735618de8841da9a81c43e7 / 27d64c88a30e4fd9281ae74bbcae7d4057fd31dc872dc1e38b3caea9998b7b23 / a75f808af8467206750b96bfe06f912ae84e501ea1596ef09d1fe52e36ad653b |
CI both SUCCESS. Independent ZIP hash/CRC, Android SHA256SUMS 8/8, Windows manifest 33 payload + 2 dual files 35/35; embedded dual broker exactly one byte-identical occurrence in Windows launcher. Cross-kit Android/P5/game pins match. No operating executable run; Windows runtime and physical relay not tested. Android archive expires 2026-12-23; Windows 2026-12-30. Download into approved private local folder before expiry, verify again. CI debug key may differ from installed lab: do not overwrite/uninstall an existing app to force installation.

## Test order and gates
| Step | Required result | Record |
|---|---|---|
| A | Frozen baseline Windows USB-only successful cold start, real OFF and cleanup; separately approved dedicated phone and synthetic profile | PASS/FAIL/NOT RUN, artifact hashes |
| B | Exact matched kit verified; owner authorized isolated test project, existing consumers, exact private channel membership and negative join; no real data, no global policy mutation | source pins, no credentials in report |
| C | Start synthetic P5, normal RSA authorization and board pairing, use bundled Run-Dual-Isolated.ps1 Prepare and provision_pair_local.py per DUAL_FIELD_README; import file through phone UI; check same boot; remove temporary handoff | synthetic identity match, private root, no real data |
| D | Start dual board and 2-seat Bubble then Hockey; authenticated USB steady; detail works and new relay exchanges zero | actual route, room, timing and count |
| E | Unplug during each game; actual ADB OFF checked manually; approved private relay cold standby and fence; game uninterrupted; minimal mode only | time to ready, counts, old epoch blocked, no student detail |
| F | Reconnect using existing one-shot approval/recovery procedure. The app requires new local approval after OFF. Do not claim unattended return. Board returns after two matching authenticated observations; old relay closed; fresh details | time, same boot/room/scope, no stale replay |
| G | Repeat during start/unknown receipt/final ACK/both paths unavailable; never resend uncertain command; no name/roster/QR/ledger payload in relay | pending/missing read-only, result reconciliation |
| H | Stop board normally and server; verify actual OFF in Settings; remove exact owned forward and approved trial membership/session only, retain sanitized report | clean/unknown, no operating changes |
22 physical seats and actual ledger gate remain separate. Unapproved project/settings or identity mismatch -> HOLD, not fallback to public channels. No production mutation, no default credentials or keys, no shell/file/install via product ADB. Separate test installation approval required.

## Repeated reconnect — unresolved OS constraint
Existing PoolUsbShadow.tick ends on OFF_PENDING/RECOVERY/IDLE. UsbSessionController only accepts a fresh explicit local arm after human OFF verification; AutoJournalPort deliberately retains PENDING. RecoveryJournal only clears with explicit local confirmation. Short disconnect invalidates previous proof; actual detach after 1.5s requests OFF. These are safety requirements, not merely UI limitations. USB_STATE without adb is not global OFF. Android documents Settings.Global.ADB_ENABLED reads as always 0 for third-party apps (https://developer.android.com/reference/android/provider/Settings.Global#ADB_ENABLED); do not substitute that value for trusted verification. Owner-managed restrictions can disable debugging (https://developer.android.com/reference/android/os/UserManager#DISALLOW_DEBUGGING_FEATURES); do not circumvent. The app does not know the host identity before ADB is available. Force-stop/permission removal can leave debugging ON until manually cleaned.
- Keep one-shot mode and actual OFF verification for current field kit.
- Evaluate separately: supervised class-session mode with ADB kept enabled only during an explicitly approved limited period, board re-authentication on each physical return, teacher stop and actual OFF confirmation; this changes detach-OFF semantics and widens exposure and therefore needs separate PO, school/device owner and safety approval. NOT implemented.
- Alternative if detach-OFF is mandatory: local explicit rearm flow with fewer UI steps, or independently verified managed-device mechanism. No auto-clear journal on missing adb flag, no silent reactivation, no boot receiver or automatic permission grant.
- Field test must establish real OFF and correct board return first. Do not create more APKs before the matched baseline is tested.
