#!/usr/bin/env bash
# HOJA local APK build: one-time toolchain setup (macOS arm64/x86_64, Linux x86_64, WSL2 Ubuntu).
# Installs only what the Android CI pins (setup-toolchain/action.yml) into user folders. No sudo.
#   Go 1.27.5, Gradle 8.11.1            -> $HOJA_TOOLS (default ~/.local/opt), SHA-256 verified
#   platforms;android-36, build-tools;36.0.0, ndk;27.2.12479018 -> $ANDROID_HOME via sdkmanager
# Prerequisites you install yourself: JDK 17, Node.js 20+, git, gh (logged in), python3, unzip,
# and Android cmdline-tools (sdkmanager) with licenses already accepted by you.
set -euo pipefail
GO_VER=1.27.5; GRADLE_VER=8.11.1; NDK_VER=27.2.12479018
HOJA_TOOLS="${HOJA_TOOLS:-$HOME/.local/opt}"
case "$(uname -s)" in
  Darwin) os=darwin; ANDROID_HOME="${ANDROID_HOME:-$HOME/Library/Android/sdk}";;
  Linux)  os=linux;  ANDROID_HOME="${ANDROID_HOME:-$HOME/Android/Sdk}";;
  *) echo "Unsupported host $(uname -s). On Windows use WSL2 Ubuntu (see docs/HOJA_LOCAL_APK_BUILD.md)."; exit 2;;
esac
case "$(uname -m)" in arm64|aarch64) arch=arm64;; x86_64|amd64) arch=amd64;; *) echo "Unsupported arch"; exit 2;; esac
need(){ command -v "$1" >/dev/null || { echo "missing prerequisite: $1"; exit 2; }; }
for c in curl git gh python3 unzip node java; do need $c; done
java -version 2>&1 | head -1 | grep -qE '"17\.' || { echo "JDK 17 required (set JAVA_HOME / PATH)"; exit 2; }
sha(){ if command -v sha256sum >/dev/null; then sha256sum "$@"; else shasum -a 256 "$@"; fi; }
mkdir -p "$HOJA_TOOLS"; cd "$HOJA_TOOLS"
t0=$(date +%s)

if [ ! -x "go$GO_VER/bin/go" ]; then
  f="go$GO_VER.$os-$arch.tar.gz"
  want=$(curl -fsSL 'https://go.dev/dl/?mode=json&include=all' | python3 -I -c "import json,sys;print([x['sha256'] for r in json.load(sys.stdin) for x in r['files'] if x['filename']=='$f'][0])")
  curl -fsSLo "$f" "https://go.dev/dl/$f"; echo "$want  $f" | sha -c -
  rm -rf "go$GO_VER"; mkdir "go$GO_VER"; tar -xzf "$f" -C "go$GO_VER" --strip-components 1; rm "$f"
fi
if [ ! -x "gradle-$GRADLE_VER/bin/gradle" ]; then
  f="gradle-$GRADLE_VER-bin.zip"
  curl -fsSLo "$f" "https://services.gradle.org/distributions/$f"
  echo "$(curl -fsSL "https://services.gradle.org/distributions/$f.sha256")  $f" | sha -c -
  unzip -q -o "$f"; rm "$f"
fi

sm=$(ls -d "$ANDROID_HOME"/cmdline-tools/*/bin/sdkmanager 2>/dev/null | head -1 || true)
[ -n "$sm" ] || { echo "sdkmanager not found under $ANDROID_HOME/cmdline-tools. Install Android cmdline-tools first."; exit 2; }
# stdin closed: if a license is not yet accepted, sdkmanager stops instead of accepting for you.
"$sm" --install "platforms;android-36" "build-tools;36.0.0" "ndk;$NDK_VER" < /dev/null

cat > "$HOJA_TOOLS/hoja-env.sh" <<EOF
export PATH="$HOJA_TOOLS/go$GO_VER/bin:$HOJA_TOOLS/gradle-$GRADLE_VER/bin:\$PATH"
export ANDROID_HOME="$ANDROID_HOME"
export ANDROID_SDK_ROOT="$ANDROID_HOME"
EOF
. "$HOJA_TOOLS/hoja-env.sh"
go version; gradle --version | grep -E '^Gradle'; node -v
test -d "$ANDROID_HOME/platforms/android-36" && test -d "$ANDROID_HOME/build-tools/36.0.0" && test -d "$ANDROID_HOME/ndk/$NDK_VER"
echo "setup OK in $(( $(date +%s)-t0 ))s. Env file: $HOJA_TOOLS/hoja-env.sh"
