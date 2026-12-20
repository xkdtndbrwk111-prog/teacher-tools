# Candidate G7: offline cross-build record consistency

This is a game-center test utility, not a product API or a replacement for the existing field evidence checker. It does not contact the device, modify packaging, validate signatures, inspect native libraries or verify school execution. Positive output is CONSISTENT_RECORD_ONLY; actual independent source authenticity and physical use require owner review.

Use Python 3.11+ from this directory:
```
python -m unittest -v
python provenance.py school_record_20261220.json
python provenance.py <approved-record.json> --apk <file.apk> --windows-archive <file.zip> --apk-archive <artifact.zip>
```
The optional arguments calculate local file SHA256 only. Without supplied files, only record consistency is checked. Input is JSON schema 1 and evidence_kind CI_RECORD; compare separately collected APK build, kit build and expected owner-approved source records. Hash fields lowercase 64 hex; commit fields full lowercase 40 hex; run/artifact ids positive integers. No keys, tokens, student names or actual ledger data. Errors: 1 HOLD, 2 unreadable/invalid JSON. Exit 0 is not acceptance or release approval.

The archived **school_record_20261220.json** transcribes independent CI build notices and artifact API digests for the bdd60226/31358303 baseline (not local file re-hash). It is deliberately **HOLD**: expected embedded P5 is bc6bf3b5 from Android build; Windows metadata declares fde9e0d8. This does not demonstrate a runtime failure or authorize a packaging change. For source links and full evidence see [audit on main](https://github.com/xkdtndbrwk111-prog/teacher-tools/blob/43113aef6a7a146a3aaa3b9656e4cf461ebf403d/docs/HOJA_GAME_CENTER_SCHOOL_GATE_AUDIT_20261220.md). CI results: Android run 50634973716; Windows 50635546387. Values in expected reflect audit comparison to embedded evidence, not additional owner approval.

For future game_center scope the proposed **bundled frontend** record requires frontend_commit in expected, APK notice, kit notice and separate frontend evidence, plus frontend_ci_run in expected and frontend evidence. A detached frontend CI result cannot stand in for package linkage. If the actual approved topology is not bundled, review/extend this test schema with the integration owner first; never fabricate missing fields. Independent provenance of evidence and actual signature/embedded-content checks remain human/owner gates; the script merely checks supplied record values.
