# Android USB pairing UI — build verification and field decision
2026-12-15 KST. Candidate only; not release, not installed.

## Verified evidence
- Source 9bfd02ddbd05cad6e01d9d959cb615c585ceed4a (Android candidate/usb-pair-ui-diagnostic-20261215).
- General CI [49435137687](https://github.com/xkdtndbrwk111-prog/HOJA-CLASSROOM-ANDROID/actions/runs/49435137687) SUCCESS; specialized [49435137539](https://github.com/xkdtndbrwk111-prog/HOJA-CLASSROOM-ANDROID/actions/runs/49435137539) SUCCESS. Build log AdminResultGate 7 cases PASS. CI apksigner verified the debug APK.
- [UI 수정 후보 ZIP 16831476508](https://github.com/xkdtndbrwk111-prog/HOJA-CLASSROOM-ANDROID/actions/runs/49435137539/artifacts/16831476508), 25,985,506 bytes, expiry 2026-12-29 01:08:52 UTC. Downloaded actual ZIP and checked locally, CRC clean, ZIP digest matches Actions. Every SHA256SUMS entry matches, including P5 binary; game native binary independently hashed.
- ZIP SHA256 b71f7d90ea5e2d00e59170a6143d185063831d18d4adca3031139111f4a33b1f
- APK SHA256 66ac0bf302c542f8f25f2230c6ccc9c8bfe075ab9f3c0ec2f30e560692c0c205
- P5 fcd803467e164d2397caa89c2c8634755e67171c, binary b3908475b7e727ca6253d321defa8216c836cb67825c5f8da55233f6899dac6c.
- Game workflow pin 6e34cc8b7b66d7ccac8f2731b22993daf4123386, binary 41c05357e6c99d1c277da8d2479b2d92b680e1ece7ee75c452fe952bff00e480. Both binary hashes equal morning report.
- Package kr.hoja.classroom.privrelay2, versionCode24. Included CI signer SHA256 ca3de0b15d184b30f3c75b95d9437be9a693af58b915899dd48bcb0c72c1a8e0 differs from existing frozen trial signer 41edfe87ca024eb29e83cf1b0f9fe93774f388a70cd52613dd60c954b468eb23. Local checks verify bytes and CI signer report, not a separate local apksigner run (tool unavailable).
## Field decision
- Current S25 APK remains frozen. Do not replace, uninstall, erase app data or sideload the new APK automatically. Same package/different debug signer means Android rejects ordinary update. Separate explicit authorization and data preservation/reset plan required before any alternative APK installation.
- First restore phone settings and run V1 TCP/TLS with existing APK. If TLS responds but trusted IP/pin UI cannot be obtained, record transport-only; stop before pairing rather than trusting observed certificate. Use new candidate only after independent review and approved separate installation plan. No change to production or original APK.
- No actual S25/Android Activity instrumentation, 60-second USB, game, cloud, or original Windows ACL defect tested here. Gate tests are pure Java; morning UI root cause remains a hypothesis. Do not treat as field success.
