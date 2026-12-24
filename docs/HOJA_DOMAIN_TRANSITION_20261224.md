# HOJA representative domain candidate — 2026-12-24

Status: development only, no production or DNS permission. Base: 62ba13c155d4245593ee554e533051e3cd2a18f2.

## Architecture
- Keep GitHub Pages main and original /teacher-tools/ URLs, stable/native-v1, stable/native-v2, stable/android-v1 unchanged. Installed clients retain their existing pinned trust, signatures and update URLs. No CNAME in GitHub Pages.
- Prepare a separate static mirror for hoja.kr (Cloudflare Pages is the proposed target; no project is created here). Hub, classroom manager and Hanja share one origin and the original roster contract. New origin starts without the old browser storage. No migration, deletion, export or production data access. The mirror removes only the bundled ten example names so a new class starts empty; the original code and browser records remain unchanged.
- The build-only Windows/Android installer overlay pins legacy HTTPS manifests and downloads, keeps the exact signed verification and metadata rules, omits credentials and rejects redirects. Prior ZIP and locally encoded APK QR retain the original origin. A visible official legacy installer page fallback is provided. Existing source page is unchanged.
- The two real games remain on their existing external URLs. Do not touch play/play-dns, host/Android registration, student server, TTCoins or any other repository. Feedback remains paused (legacy OAuth origin allowlists); metrics remain off. No trust allowlist weakening.
- Only tracked web paths and types are collected, including grade modules and the three teacher survey definition/helpers; obsolete recovery/inspection pages and stale release JSON are excluded; no stable files, backend, workflow, runtime source, or feedback scripts. Inventory is for review, not publication. CI has read-only permissions. No production deployment command.

## Local test
```sh
python3 tools/hoja-domain/build.py --output /tmp/hoja-domain-test
HOJA_DOMAIN_OUTPUT=/tmp/hoja-domain-test node --test tools/hoja-domain/domain.test.cjs
```
CI uses the same tests and prints tracked-file inventory. Synthetic roster only, real checked-in signed manifest fixture, mocked network; additional Chrome smoke denies external requests and checks the actual fresh class UI, shared roster and grade frame. It is not a device field test. Google OAuth/Firebase/Cloud Run origin registration and live board/minigame integration are separate acceptance gates; no config change has been approved.

## Required before final approval
1. Review complete build inventory and isolated browser results. Resolve remaining dynamic imports/assets and any nonpublic files; complete browser QR/installer acceptance. Verify actual CORS for installer GET/HEAD and signed release metadata; fallback if cross-origin blocks. Check classroom/board data and minigame bridge compatibility without production student data. The test-only build is not field acceptance.
2. Establish a separately approved nonproduction Pages preview, choose exact deployment mechanism and production branch strategy; read-only CI must not publish.
3. Review current DNS/redirect rules and exact proposed replacement with owner. Confirm HTTPS certificate and root/www path handling; preserve play/play-dns. Protect old origin and stable signed downloads. Rollback by restoring the existing redirect if the approved deployment fails.
4. Explicit final approval before production deployment, merge, DNS or redirect change. No release/signing/usage/feedback activation bundled with domain cutover.

The generic migration does not make new-origin data appear on the old origin or vice versa. Existing users retain their old storage at the old URL. External apps keep their origin until separately verified and approved.

## Evidence so far
- Run 51494770033: initial candidate build (266 files) and 11/11 regression PASS; actual public HEAD on 2 Windows JSON files, Android JSON and APK returned HTTP 200 and Access-Control-Allow-Origin: *.
- Run 51495121372: expanded 286-file build and 11/11 regression PASS; Chrome failed because old seating code seeds ten example names. Corrected by build-only overlay and revised actual UI test; run 51495325874 covers correction.

- Run [51495325874](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/51495325874), code `8c9da1a4ebbed1b30ec29784ad1de0338cf25a86`: SUCCESS. Build 286 files (3,589,716 bytes); 11/11 unit tests; actual isolated Chrome hub, empty roster → synthetic student UI registration → shared Hanja card, grade iframe; no missing same-site HTTP requests in those exercised views. External network blocked in Chrome; separately all four public HEAD requests returned 200 and wildcard CORS. No production merge/deploy/DNS change. Remaining live origin/auth/device checks are not claimed passed.

## Independent preview handoff (2026-12-24)
- Prefer Cloudflare Pages Direct Upload for this test only: a distinct project (proposed name `hoja-domain-preview`), default pages.dev URL, no custom domain or GitHub app permissions. Existing GitHub Pages and Cloudflare DNS/redirect rules must not be changed. This is not a production deployment. No paid plan, no project/API token provisioning or live authentication config changes.
- Candidate-only CI packages the validated static output with a preview-only `X-Robots-Tag: noindex, nofollow` header. The artifact expires after one day, following the ordinary CI retention rule. No backend, release files, user data, or secrets are packaged. No index header is privacy/access control; the preview may be publicly reachable, so test with synthetic names only. Do not connect live Google/Firebase data or real classroom devices absent specific acceptance approval.
- CI run [51495958491](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/51495958491) produces artifact `hoja-domain-preview-only`. Upload the ZIP itself through Pages Direct Upload; no repository-wide permissions or automated production deploy. Confirm exact pages.dev address, browser HTTPS/certificate, landing page and paths, fresh synthetic roster and signed installer availability; record failures before proposing production DNS changes.

## Live independent preview acceptance (2026-12-24 KST)
- Cloudflare Pages project `hoja-domain-preview`, Direct Upload (no GitHub integration, no custom domain). Cloudflare UI confirmed 287/287 files uploaded and worldwide deployment success. Artifact run 51495958491, ID 17730569221, SHA-256 802c12ed9e408d48274d9425966cb6ef148010ba59bdc20ace37553b827ae872. User selected the verified ZIP manually; assistant submitted only the separate test-site deployment. No paid plan, main merge, custom DNS, existing Workers or redirect changes.
- Actual Chrome HTTPS [preview](https://hoja-domain-preview.pages.dev/) loaded normally without security warning. Hub routes to /seating/, /hanja/, /hoja-board/ on preview origin; external minigames retain original GitHub URL. HOJA 1.5 QR modal rendered and original GAS URL retained; gameplay/server not tested.
- Real classroom manager started empty (0 students), registered two synthetic students via onboarding. Hanja showed both same IDs/names in order and 2/2 participants. Grade iframe showed one class, two students, zero evaluations/results; local browser only, Google unconnected. Synthetic test records remain solely in the preview browser storage. No old-origin data accessed or migrated.
- Real installer page verified its signed release metadata and showed Windows 1.66.75 (3.19 MB), Android 0.18-beta1 (3.53 MB), official legacy URLs and APK QR. No package downloads or executable installation performed; unchanged installed-client automatic-update route still requires physical acceptance if desired.
- Existing https://hoja.kr/ read-only visit redirected to existing GitHub Pages root and rendered normal hub. Production site and existing DNS remain untouched.
- Remaining gates: Google OAuth origin, Firebase authorized domains/API CORS and actual cloud save with synthetic test data only if separately approved; physical board/server/game/coin integration; final precise DNS/redirect proposal and owner approval; decide future CI mirror publish strategy. Preview is publicly reachable; no real student records on it until approved.
