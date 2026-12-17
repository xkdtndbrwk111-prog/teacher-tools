# Native teacher QR enrollment candidate — 2026-12-17 KST

Independent branch based on c2ad11c. Production and existing broker/ADB artifacts untouched. No antivirus or school policy changes. A QR scan is only a correlation challenge, NOT trust establishment or permission to enroll.

## First increment
- Private native Go QR session, 256-bit cryptographic nonce, canonical `hoja:teacher-enroll:v1:<64 lowercase hex>` format, 90s board-side expiry (candidate choice), single-use reservation under mutex, cancel/mismatch/expiry closes the session. In-memory only; restart invalidates offers. No data from the approved setup in QR; never put code, credentials, student data, ADB metadata or a URL to follow in QR.
- Requires independently approved setup snapshot before issue, and matching independently verified snapshot after scan. Match exact endpoint/pin/board/class/boot/ADB owner/device. QR echo alone is not sufficient. A trusted native adapter must verify actual phone scan approval and obtain the existing short P5 code securely. Neither the setup provider nor trusted scan channel is implemented in this increment.
- Once consumed, invoke the existing one-attempt pairing procedure through its native delegate (future real adapter must hold profile lock, enforce durable reservation, existing P5 approval, single claim, DPAPI commit, Me/Current, seal and fence/receipts). No automatic retry on ambiguity. Do not fall back to manual code after mutation; use recovery. Existing 8-digit flow unchanged.
- Test: valid/invalid canonical formats, malformed setup, success, recovery, expiration, cancel, foreign offer/board/class/boot/pin/phone/owner, invalid code, missing callback, replay and 32 concurrent submissions. Synthetic callbacks only. Windows/Ubuntu and Ubuntu race test workflow. No local Go toolchain, CI required.

## Next implementation gates
1. Decide/implement independent trusted setup acquisition and authenticated phone-to-board scan exchange over an approved channel (USB first, approved relay second). Do not derive pin, endpoint or identity trust from QR/USB presence or open a new unapproved endpoint.
2. Native launcher owns QR lifecycle and displays QR; phone app parses canonical format, shows target board/class from trusted exchange, requires explicit confirmation. Preserve physical RSA approval and 8-digit fallback. No WebView registration privilege. Test camera, expiry, cancellation, mismatch and lost replies.
3. Existing native launcher currently materializes an embedded broker executable, not an in-process module. Evaluate actual native transport/service API ownership and lifecycle separately; do not hide/repackage blocked executable or weaken policy. Any architecture change needs regression/security review. Official ADB distribution remains gated by license, signed provenance and hash validation. No embedded executable changes in this increment.
4. Windows authorized physical device, V3 active, ordinary account, P5 TLS/fence/receipts and zero relay traffic in USB steady state. If blocked, log and HOLD, no policy workaround. One phone 22 students first; multiple phones/server pool follow current roadmap.

No operational activation, binary artifact, Android code, QR rendering, real protocol exchange, actual phone pairing or V3 retest completed by this increment.
