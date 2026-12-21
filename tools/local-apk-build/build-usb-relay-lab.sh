#!/usr/bin/env bash
# HOJA local build of the field test APK (combined USB auto + private relay lab, NOT RELEASE).
# Mirrors the "combined lab" part of HOJA-CLASSROOM-ANDROID .github/workflows/usb-auto-private-relay.yml.
# No GitHub Actions run, no artifact upload. Output stays on this machine.
#
# Usage:  tools/local-apk-build/build-usb-relay-lab.sh <android-branch-or-sha>
#   e.g.  tools/local-apk-build/build-usb-relay-lab.sh candidate/apk-4p-fix-20261221
# P5 and game commits are read from that Android commit's workflow (P5_COMMIT, hoja-minigames ref).
#
# Env (optional):
#   HOJA_TOOLS          toolchain dir from setup-tools.sh (default ~/.local/opt)
#   HOJA_WORK           work dir, must not contain spaces (default ~/hoja-apk-build)
#   HOJA_DEBUG_KEYSTORE preserved TEST signing keystore (debug.keystore). Keeps the same signer so
#                       the installed test app can be updated without uninstall. Never commit it.
#   HOJA_EXPECT_SIGNER  expected signer cert SHA-256 (hex, no colons); build fails if different.
set -euo pipefail
REF="${1:?usage: $0 <android-branch-or-sha>}"
HOJA_TOOLS="${HOJA_TOOLS:-$HOME/.local/opt}"
HOJA_WORK="${HOJA_WORK:-$HOME/hoja-apk-build}"
OWNER=xkdtndbrwk111-prog
NDK_VER=27.2.12479018
# Workflow blob this script was written against (Android 2a8ab950). A different blob is allowed
# but flagged: compare the workflow's combined-lab steps with this script before trusting results.
KNOWN_WORKFLOW_BLOB=38c653e90e18fa34da479bf3ab3596e038a9befd

case "$HOJA_WORK" in *" "*) echo "HOJA_WORK must not contain spaces (game bundler fails on such paths)"; exit 2;; esac
[ -f "$HOJA_TOOLS/hoja-env.sh" ] || { echo "run setup-tools.sh first"; exit 2; }
. "$HOJA_TOOLS/hoja-env.sh"
case "$(uname -s)" in Darwin) host=darwin-x86_64;; Linux) host=linux-x86_64;; *) echo "unsupported host"; exit 2;; esac
NDKBIN="$ANDROID_HOME/ndk/$NDK_VER/toolchains/llvm/prebuilt/$host/bin"
BT="$ANDROID_HOME/build-tools/36.0.0"
sha(){ if command -v sha256sum >/dev/null; then sha256sum "$@"; else shasum -a 256 "$@"; fi; }
T0=$(date +%s)

# ---- sources (fresh shallow checkout at exact commits) ----
ANDROID_SHA=$(gh api "repos/$OWNER/HOJA-CLASSROOM-ANDROID/commits/$REF" --jq .sha)
SRC="$HOJA_WORK/src-${ANDROID_SHA:0:8}"; rm -rf "$SRC"; mkdir -p "$HOJA_WORK"
get(){ git init -q "$1"; git -C "$1" remote add origin "https://github.com/$OWNER/$2.git"
       git -C "$1" -c credential.helper='!gh auth git-credential' fetch -q --depth 1 origin "$3"
       git -C "$1" checkout -q FETCH_HEAD; }
get "$SRC" HOJA-CLASSROOM-ANDROID "$ANDROID_SHA"
cd "$SRC"
WF=.github/workflows/usb-auto-private-relay.yml
P5_SHA=$(sed -nE "s/^  P5_COMMIT: *'?([0-9a-f]{40})'?.*/\1/p" "$WF")
GAME_SHA=$(grep -A1 "repository: $OWNER/hoja-minigames" "$WF" | sed -nE 's/.*ref: *([0-9a-f]{40}).*/\1/p' | head -1)
[ ${#P5_SHA} = 40 ] && [ ${#GAME_SHA} = 40 ] || { echo "could not read P5/game pins from $WF"; exit 1; }
WF_BLOB=$(git hash-object "$WF"); DRIFT=false
[ "$WF_BLOB" = "$KNOWN_WORKFLOW_BLOB" ] || { DRIFT=true; echo "WARNING: workflow differs from the version this script mirrors ($WF_BLOB). Review the combined-lab steps."; }
get p5-source teacher-tools "$P5_SHA"
get game-source hoja-minigames "$GAME_SHA"
echo "android=$ANDROID_SHA p5=$P5_SHA game=$GAME_SHA"
T_SRC=$(date +%s)

# ---- native payloads ----
d="$SRC/android/app/src/main/jniLibs/arm64-v8a"; mkdir -p "$d" android/app/src/debug/jniLibs/arm64-v8a android/app/src/release/jniLibs/arm64-v8a
cc="$NDKBIN/aarch64-linux-android26-clang"; test -x "$cc"
(cd game-source && node multiplayer/go-engine-probe/generate-hockey-canonical.mjs \
  && npx --yes esbuild@0.25.5 multiplayer/go-engine-probe/hockey-portable-entry.mjs --bundle --format=iife --target=es2017 --outfile=multiplayer/go-engine-probe/hockey-portable.bundle.js \
  && npx --yes esbuild@0.25.5 multiplayer/go-engine-probe/entry.mjs --bundle --format=iife --target=es2017 --outfile=multiplayer/go-engine-probe/engine.bundle.js \
  && npx --yes esbuild@0.25.5 multiplayer/go-engine-probe/host-entry.mjs --bundle --format=iife --target=es2017 --alias:node:crypto=./multiplayer/go-engine-probe/crypto-shim.mjs --outfile=multiplayer/go-engine-probe/host.bundle.js \
  && node multiplayer/go-engine-probe/pack-web.mjs)
(cd game-source/multiplayer/go-engine-probe && go mod tidy && go mod verify && GOOS=android GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -buildmode=pie -o "$d/libhoja_game.so" .)
rm -f "$d/libhoja_server.so"
(cd core && CGO_ENABLED=0 GOOS=android GOARCH=arm64 go build -tags=hoja_dev -trimpath -buildmode=pie -ldflags='-s -w' -o ../android/app/src/debug/jniLibs/arm64-v8a/libhoja_server.so .)
(cd core && CGO_ENABLED=0 GOOS=android GOARCH=arm64 go build -trimpath -buildmode=pie -ldflags='-s -w' -o ../android/app/src/release/jniLibs/arm64-v8a/libhoja_server.so .)
(cd p5-source/tools/serverpool-p5 && go mod verify && GOOS=android GOARCH=arm64 CGO_ENABLED=1 CC="$cc" go build -tags 'hockeyclass windowsfieldpair' -trimpath -buildmode=pie -ldflags='-extldflags=-Wl,-z,max-page-size=16384,-z,common-page-size=16384' -o "$d/libhoja_p5.so" .)
go version -m "$d/libhoja_p5.so" | grep -F 'CGO_ENABLED=1'
go version -m "$d/libhoja_p5.so" | grep -F 'windowsfieldpair'
"$NDKBIN/llvm-readelf" -l "$d/libhoja_p5.so" | grep -F '/system/bin/linker64'
T_NATIVE=$(date +%s)

# ---- host-side CI checks relevant to the combined lab ----
R=$(mktemp -d); S=$(mktemp -d)
python3 ci/check_pool_gate.py; python3 ci/check_usb_admin_route.py; python3 ci/check_teacher_ux.py
javac -d "$R" android/app/src/main/java/kr/hoja/classroom/RoleLease.java ci/RoleLeaseTest.java && java -cp "$R" RoleLeaseTest
javac -d "$R" android/app/src/main/java/kr/hoja/classroom/poolpilot/UsbLinkDebounce.java ci/UsbLinkDebounceTest.java && java -cp "$R" UsbLinkDebounceTest
for t in AdminResultGate UsbPairAttest OwnerRestart; do javac -d "$R" android/app/src/main/java/kr/hoja/classroom/poolpilot/$t.java ci/${t}Test.java && java -cp "$R" kr.hoja.classroom.poolpilot.${t}Test; done
javac -d "$R" android/app/src/debug/java/kr/hoja/classroom/poolpilot/BatteryPrompt.java ci/BatteryPromptTest.java && java -cp "$R" kr.hoja.classroom.poolpilot.BatteryPromptTest
javac --add-modules jdk.httpserver -d "$R" android/app/src/main/java/kr/hoja/classroom/poolpilot/PoolAdminHttp.java ci/PoolAdminHttpTest.java && java --add-modules jdk.httpserver -cp "$R" PoolAdminHttpTest
src=android/app/src/debug/java/kr/hoja/usbsession
# pinned blob hashes are read from the workflow itself so they follow the Android commit
grep -oE 'test "\$\(git hash-object "\$src/[A-Za-z0-9]+\.java"\)" = [0-9a-f]{40}' "$WF" | while read -r line; do
  f=$(echo "$line" | sed -nE 's/.*\$src\/([A-Za-z0-9]+\.java).*/\1/p'); h=$(echo "$line" | grep -oE '[0-9a-f]{40}$')
  test "$(git hash-object "$src/$f")" = "$h" || { echo "pinned source hash mismatch: $f"; exit 1; }; echo "pin OK $f"; done
j(){ javac --release 17 -Xlint:all -Werror -cp "$S" -d "$S" "$@"; }
j "$src/UsbSessionController.java" "$src/ShadowArmGate.java" ci/ShadowArmGateTest.java && java -cp "$S" kr.hoja.usbsession.ShadowArmGateTest
j "$src/P5EvidenceReceiver.java" ci/P5EvidenceReturnEpochTest.java && java -cp "$S" kr.hoja.usbsession.P5EvidenceReturnEpochTest
python3 ci/check_relay_capture_scope.py
j "$src/RecoveryJournal.java" "$src/ShadowJournalPort.java" ci/ShadowJournalPortTest.java && java -cp "$S" kr.hoja.usbsession.ShadowJournalPortTest
j "$src/AutoJournalPort.java" ci/AutoJournalPortTest.java && java -cp "$S" kr.hoja.usbsession.AutoJournalPortTest
j ci/AutoJournalFaultTest.java && java -cp "$S" kr.hoja.usbsession.AutoJournalFaultTest
j "$src/ReplugArm.java" ci/ContinuousCycleTest.java && java -cp "$S" kr.hoja.usbsession.ContinuousCycleTest
j "$src/OwnerStart.java" ci/OwnerStartTest.java && java -cp "$S" kr.hoja.usbsession.OwnerStartTest
[ -f ci/IdleCleanupTest.java ] && { j "$src/IdleCleanup.java" ci/IdleCleanupTest.java && java -cp "$S" kr.hoja.usbsession.IdleCleanupTest; }
[ -f ci/BoardReturnTest.java ] && { j "$src/BoardReturn.java" ci/BoardReturnTest.java && java -cp "$S" kr.hoja.usbsession.BoardReturnTest; }
# every literal grep -F gate of the workflow against source files is re-run here
grep -E "^[[:space:]]+grep -F '.+' android/app/src/[^ ]+\.java[[:space:]]*$" "$WF" | sed -E 's/^[[:space:]]+//' | while read -r g; do eval "$g" >/dev/null || { echo "source gate failed: $g"; exit 1; }; done
echo "source grep gates OK"
check_reject(){ local e="$1"; shift; if (cd android && gradle --no-daemon -q :app:tasks "$@") > "$R/inv.txt" 2>&1; then echo "invalid flags accepted"; exit 1; fi; grep -qF "$e" "$R/inv.txt"; }
check_reject 'Combined relay lab requires explicit owner, auto and private relay flags' -PhojaUsbAutoRelayLab=true
check_reject 'USB owner shadow lab uses probe relay only' -PhojaUsbOwnerLab=true -PhojaUsbAutoLab=true -PhojaRelayMode=private-realtime-v2
echo "flag rejection OK"
T_TESTS=$(date +%s)

# ---- APK ----
if [ -n "${HOJA_DEBUG_KEYSTORE:-}" ]; then
  KU=$(mktemp -d); cp "$HOJA_DEBUG_KEYSTORE" "$KU/debug.keystore"; export ANDROID_USER_HOME="$KU"
fi
(cd android && gradle --no-daemon :app:assembleDebug -PhojaUsbOwnerLab=true -PhojaUsbAutoLab=true -PhojaRelayMode=private-realtime-v2 -PhojaUsbAutoRelayLab=true)
[ -n "${KU:-}" ] && rm -rf "$KU"
T_GRADLE=$(date +%s)
cfg=android/app/build/generated/source/buildConfig/debug/kr/hoja/classroom/BuildConfig.java
for k in 'USB_OWNER_LAB = true' 'USB_AUTO_LAB = true' 'USB_AUTO_RELAY_LAB = true' 'USB_STANDBY_RELAY_MODE = "private-realtime-v2"'; do grep -qF "$k" "$cfg"; done
OUT="$HOJA_WORK/out/$(date +%Y%m%d-%H%M%S)-${ANDROID_SHA:0:8}"; mkdir -p "$OUT"
apk="$OUT/HOJA-USB-Auto-Private-Relay-TEST-NOT-RELEASE.apk"
cp android/app/build/outputs/apk/debug/app-debug.apk "$apk"
"$BT/aapt2" dump badging "$apk" > "$OUT/badging.txt"; grep -F "package: name='kr.hoja.classroom.usbrelayreviewlab'" "$OUT/badging.txt"
"$BT/aapt2" dump permissions "$apk" > "$OUT/permissions.txt"
for p in WRITE_SECURE_SETTINGS RECEIVE_BOOT_COMPLETED REQUEST_IGNORE_BATTERY_OPTIMIZATIONS; do grep -qF "android.permission.$p" "$OUT/permissions.txt"; done
"$BT/aapt2" dump xmltree --file AndroidManifest.xml "$apk" > "$OUT/manifest.txt"
grep -qF 'kr.hoja.classroom.poolpilot.UsbCleanupBootReceiver' "$OUT/manifest.txt"
for n in p5 game; do unzip -p "$apk" "lib/arm64-v8a/libhoja_${n}.so" | cmp - "$d/libhoja_${n}.so"; done
"$BT/apksigner" verify --print-certs "$apk" > "$OUT/signer.txt"
SIGNER=$(grep -m1 'certificate SHA-256 digest' "$OUT/signer.txt" | awk '{print $NF}')
if [ -n "${HOJA_EXPECT_SIGNER:-}" ] && [ "$SIGNER" != "$HOJA_EXPECT_SIGNER" ]; then echo "signer $SIGNER != expected $HOJA_EXPECT_SIGNER"; exit 1; fi
echo "$ANDROID_SHA" > "$OUT/ANDROID_SOURCE_COMMIT"; echo "$P5_SHA" > "$OUT/P5_SOURCE_COMMIT"; echo "$GAME_SHA" > "$OUT/GAME_SOURCE_COMMIT"
python3 ci/check_elf_16k.py "$apk" | tee "$OUT/elf-alignment.txt"
"$BT/zipalign" -c -P 16 4 "$apk"
sha "$d/libhoja_p5.so" "$d/libhoja_game.so" | sed "s#$d/##" > "$OUT/NATIVE_SHA256"
T_END=$(date +%s)
cat > "$OUT/BUILD_INFO.txt" <<EOF
kind=LOCAL TEST CANDIDATE, NOT RELEASE (hashes differ from CI; manage separately)
package=kr.hoja.classroom.usbrelayreviewlab
android=$ANDROID_SHA ($REF)
p5=$P5_SHA
game=$GAME_SHA
workflowBlob=$WF_BLOB workflowDrift=$DRIFT
signerSha256=$SIGNER
host=$(uname -s) $(uname -m)
go=$(go version | awk '{print $3}') gradle=$(gradle --version | sed -nE 's/^Gradle //p') java=$(java -version 2>&1 | head -1) node=$(node -v) ndk=$NDK_VER buildTools=36.0.0
seconds: sources=$((T_SRC-T0)) native=$((T_NATIVE-T_SRC)) tests=$((T_TESTS-T_NATIVE)) gradle=$((T_GRADLE-T_TESTS)) total=$((T_END-T0))
EOF
(cd "$OUT" && sha *.apk *COMMIT NATIVE_SHA256 BUILD_INFO.txt badging.txt permissions.txt signer.txt manifest.txt elf-alignment.txt > SHA256SUMS)
cat "$OUT/BUILD_INFO.txt"; echo; grep '\.apk$' "$OUT/SHA256SUMS"; echo "output: $OUT"
