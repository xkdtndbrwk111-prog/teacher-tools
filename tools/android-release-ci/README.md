# Android release CI — preparation, HOLD
2026-12-11. Isolated proposal on candidate/android-release-ci. Do not deploy.
The actual Android repository is still on the Mac; do not replace the current integration
branch with the earlier bundle. HOJA-DEV-VAULT explicitly forbids deployment and is not a CI source.

## Source handoff
Create a dedicated PRIVATE repository (suggested HOJA-CLASSROOM-ANDROID).
Push the latest tested Android/Go source and history from the Mac, after checking for credentials,
student data, keystores, private content keys, generated APKs, and local properties.
Retain the final package identity, versionCode, trust configuration and existing source history.
Copy android-release.template.yml to .github/workflows/android-release.yml and
stage_release.py to ci/stage_release.py in that private repository. Merge only after review.
The template is based on existing Android Gradle Plugin 8.9.1, Gradle 8.11.1, JDK 17,
Go 1.23.2, Android SDK 36, arm64-v8a. Reconfirm against final Mac source.
If Claude changes Gradle signing output name, adapt the unsigned APK path.
No debug tags in the production server; debug Go tests run separately.

## One-time setup (owner or local agent)
Create environment hoja-android-signing in the private repo, restrict to main and require
owner review if supported by plan. Set environment secrets HOJA_APK_KEYSTORE_B64,
HOJA_APK_KEYSTORE_PASSWORD, HOJA_APK_KEY_ALIAS, HOJA_APK_KEY_PASSWORD.
Set environment variables HOJA_APK_CERT_SHA256 (public certificate fingerprint)
and HOJA_ANDROID_PACKAGE (final package ID).
Do not copy secret values into chat, code, commits or public repo. Keep encrypted offline backup.
Keep content signing private key separate; app embeds only public trust and approved content URL.
Do not regenerate or replace either key once selected without a migration plan.
No content signing credentials are needed for ordinary app-only builds.

## Release gates
1. Mac candidate: production trust enabled, signed content manifest reachable, full device E2E
   with released Board 1.66.72, airplane/internet-off LAN test, normal install without USB.
2. Run private signed candidate CI (manual, main only); inspect actual APK, tests, signature
   and compare certificate/package to the first approved local release.
3. Before any public upload, re-run stage_release.py against the actual signed APK with
   --previous pointing at the current public stable/android-v1/installer.json if it exists.
   A previous record missing certificate or versionCode requires explicit identity migration.
   A same-version retry is accepted only with identical bytes; no downgrade.
4. Owner-approved publication: commit the staged APK and installer.json together to
   teacher-tools main at stable/android-v1/HOJA-Classroom.apk and stable/android-v1/installer.json.
   Do not overwrite Windows feed or game content. Verify Pages job and download SHA-256.
   Existing QR remains unchanged. No public publication workflow or cross-repo token is enabled yet.
5. Once initial real-device beta passes, optionally add a separate manual publish job with
   scoped teacher-tools Contents write credentials stored only in the private repository's
   publication environment. Verify APK again and use a non-force atomic Git commit.
   No publish on ordinary pushes or pull requests.

## Scope
stage_release.py verifies actual APK certificate, package identity, non-debuggable badging,
version and digest, and produces compatible download metadata. It does not certify device
functionality or content signature trust. The public branch test uses synthetic metadata only.
No real APK, signing secret, active catalog or production files are changed by this preparation.
