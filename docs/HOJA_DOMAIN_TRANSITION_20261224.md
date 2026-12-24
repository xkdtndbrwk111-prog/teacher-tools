# HOJA representative domain candidate — 2026-12-24

Status: development only, no production or DNS permission. Base: 62ba13c155d4245593ee554e533051e3cd2a18f2.

## Architecture
- Keep GitHub Pages main and original /teacher-tools/ URLs, stable/native-v1, stable/native-v2, stable/android-v1 unchanged. Installed clients retain their existing pinned trust, signatures and update URLs. No CNAME in GitHub Pages.
- Prepare a separate static mirror for hoja.kr (Cloudflare Pages is the proposed target; no project is created here). Hub, classroom manager and Hanja share one origin and the original roster contract. New origin starts without the old browser storage. No migration, deletion, export or production data access.
- The build-only Windows/Android installer overlay pins legacy HTTPS manifests and downloads, keeps the exact signed verification and metadata rules, omits credentials and rejects redirects. Prior ZIP and locally encoded APK QR retain the original origin. A visible official legacy installer page fallback is provided. Existing source page is unchanged.
- The two real games remain on their existing external URLs. Do not touch play/play-dns, host/Android registration, student server, TTCoins or any other repository. Feedback remains paused (legacy OAuth origin allowlists); metrics remain off. No trust allowlist weakening.
- Only tracked web paths and types are collected; no stable files, backend, workflow, runtime source, or feedback scripts. Inventory is for review, not publication. CI has read-only permissions. No production deployment command.

## Local test
```sh
python3 tools/hoja-domain/build.py --output /tmp/hoja-domain-test
HOJA_DOMAIN_OUTPUT=/tmp/hoja-domain-test node --test tools/hoja-domain/domain.test.cjs
```
CI uses the same tests and prints tracked-file inventory. Synthetic roster only, real checked-in signed manifest fixture, mocked network; not a browser or device field test.

## Required before final approval
1. Inspect complete build inventory; resolve missing dynamic imports/assets and any nonpublic files, then isolated browser workflow for roster/seating/Hanja, QR, and installers. Verify actual CORS for installer GET/HEAD and signed release metadata; fallback if cross-origin blocks. Check classroom/board data and minigame bridge compatibility without production student data. The test-only build is not field acceptance.
2. Establish a separately approved nonproduction Pages preview, choose exact deployment mechanism and production branch strategy; read-only CI must not publish.
3. Review current DNS/redirect rules and exact proposed replacement with owner. Confirm HTTPS certificate and root/www path handling; preserve play/play-dns. Protect old origin and stable signed downloads. Rollback by restoring the existing redirect if the approved deployment fails.
4. Explicit final approval before production deployment, merge, DNS or redirect change. No release/signing/usage/feedback activation bundled with domain cutover.

The generic migration does not make new-origin data appear on the old origin or vice versa. Existing users retain their old storage at the old URL. External apps keep their origin until separately verified and approved.
