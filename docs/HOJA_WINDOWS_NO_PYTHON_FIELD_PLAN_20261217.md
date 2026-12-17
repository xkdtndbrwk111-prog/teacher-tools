# Windows field trial without installed Python — gate design (NOT RELEASE)

2026-12-17: School actual Windows inventory 35/35, supplement 7/7, all three ZIP SHA256 and APK v2 signature PASS (per user/Codex report). **Do not repeat file integrity checks.** Physical install/pair, real games and receipt/ACK remain NOT TESTED/HOLD.

## Exact code review
Read matched artifact 17057071384 `provision_pair_local.py` and supplement 17007000790 `Start-FieldPair.ps1`, `field_pair.py`, `prepare_auth.py`, `Check-FieldRoot.ps1`, and GitHub native `field_pair_windows.go` at 7dba3e1. Three separate Python dependencies:
1. `field_pair.py`: requires Windows interactive local stdin, tests the freshly created protected trial root, reads independent phone IP and TLS pin + exact `win-field-20261216a` / `Windows 시험 학급`, creates secure random 48-hex board ID, accepts hidden 8-digit one-time code, sends bounded JSON through **native EXE stdin**, not CLI args. Go native EXE owns existing authenticated ADB server, verifies one `device`, scoped pairing, exact boot/epoch, and writes private pairing-recovery before class verification and private handoff once. No retries after ambiguous claim.
2. `prepare_auth.py`: interacts only with existing synthetic users of the approved isolated Supabase project. Normal TLS-verified password Auth and /auth/v1/user verification, no redirect, bounded response 64KB, authenticated role/issuer/UUID/session ID, 120–1200 seconds JWT TTL, distinct users + 4 distinct sessions, scoped 2-row SQL **generated only**, private output via exclusive files and owner-only ACL. The membership SQL requires separate authorized administrator execution; the script does NOT perform it.
3. `provision_pair_local.py`: rejects duplicate JSON fields and unexpected keys, validates private canonical input files (max64KB), same project endpoint, exact scopes, private IP/TLS pin, distinct valid short JWTs, pinned broker executable SHA, receives the combined secrets only over native EXE stdin and never prints or saves them. It does not carry outsider JWT to the broker.

## Decision
Not sufficient to replace a CLI invocation with a PowerShell equivalent. A safe no-Python field path requires independently tested **three** PowerShell 5.1/.NET wrappers with exact safeguards, including hidden secret input, cryptographic random ID, UTF-8 JSON encoded into bounded stream, verified current-user private ACL, Auth no-redirect and no arbitrary cert bypass, expiry/session comparison, scoped SQL write-only, size/duplicate-key validation, child stdout/stderr suppression and transient buffer zeroing. Never put JWTs, pairing code, passwords, TLS keys or full combined auth on CLI args, logs, repository, temp files or screenshots. Core Windows broker and Android candidate source are NOT to be modified for this adaptation.

## CI and release gates
- Separate candidate branch only (not current school kit); freeze prior ZIP hashes and validated installed app.
- Windows PowerShell 5.1 CI: synthetic fixture of CLI/JSON, duplicate JSON fields, wrong class, stale/foreign session, malformed JWT, wrong executable SHA, public ACL/reparse point, nonprivate IP, empty endpoint, response redirect/oversize and HTTP errors, collision/existing output, double pairing, timeout/ambiguous claim. Offline Auth fixture; no real credentials or external service in CI.
- Exact artifact pins/inventory and provenance for PowerShell wrappers; require independent new artifact hash/signature verification at school.
- Real Auth and phone attempts only with explicit scoped permission, one pairing attempt, no automatic retry; expired synthetic membership cleanup only by separate authorization.
- Without those gates, **keep HOLD**. Alternative: explicitly approved, checksum-verified isolated portable Python runtime for the **existing** vetted scripts (no machine-wide install, PATH or policy change), but this is a separate software-use approval, not assumed from earlier field permissions.

No unverified Python-free implementation is field approved. The already successful artifact checks are not a reason to install/test by bypassing these guards.
