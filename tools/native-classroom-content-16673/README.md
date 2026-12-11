# HOJA Board signed content default — candidate only
2026-12-11. Base: published NativeOnly 1.66.72 (exact SHA checked).
Set manifestUrl to the signed v0.7-beta1 production URL. Repair missing, empty,
null, whitespace and non-string saved values without resetting pairing, round,
class settings or explicit nonempty overrides. No changes to server protocol,
question bank, APK, or existing public Windows feed. This is a source-only
overlay; combine with the agreed UI fixes and verify the full Windows candidate
before creating a new signed release. The branch name is a proposed next
version, not an issued release. Test manifest Ed25519 signature using the
public key supplied in the Android handoff; no private key is needed.
