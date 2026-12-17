#!/usr/bin/env bash
# HOJA school-kit UI lineage JS regression re-run at the pinned commit. CI ONLY.
# Usage: bash run-school-js.sh <pinned e65a10f checkout root>
# Runs node --test (Node 22, no npm dependencies) per file and prints
#   HOJA_RESULT J<n> PASS|FAIL|ERROR file=<path> pass=<n> fail=<n> rc=<rc>
# PASS  = node exit 0, fail=0, pass>0
# FAIL  = at least one test failed at the pinned commit (real regression signal)
# ERROR = file missing, zero tests, or non-zero exit with no failed test
#         (load/syntax/dependency problem = harness error, not a defect)
# Exit: 0 all PASS, 1 any FAIL, 2 any ERROR.
set -u
ROOT="${1:-.}"
PINNED="e65a10f71f81846a0d679018923fa6aacebee24f"
head="$(git -C "$ROOT" rev-parse HEAD 2>/dev/null || true)"
if [ "$head" != "$PINNED" ]; then
  echo "HOJA_RESULT HARNESS ERROR root not pinned: ${head:-none}"
  exit 2
fi
echo "HOJA_RESULT JS.NODE OBSERVED version=$(node --version)"

# Explicit list (checked at e65a10f). Shipped school-kit UI lineage:
# tools/multigame76 (bubble/room workspace, native bootstrap/adapter) and
# tools/hockey-board-candidate (hockey/dual minimal UI, linked roster).
FILES=(
  tools/multigame76/bubble-board-projection.test.cjs
  tools/multigame76/game-modes.test.cjs
  tools/multigame76/hoja15-display.test.cjs
  tools/multigame76/hoja15-landscape.test.cjs
  tools/multigame76/native-room-adapter.test.cjs
  tools/multigame76/native-usb-coldstart.test.cjs
  tools/multigame76/native-webview-bootstrap.test.cjs
  tools/multigame76/room-workspace.test.cjs
  tools/multigame76/shared-roster.test.cjs
  tools/hockey-board-candidate/dual-minimal-ui.test.cjs
  tools/hockey-board-candidate/hockey-board.test.cjs
  tools/hockey-board-candidate/hockey-native-adapter.test.cjs
  tools/hockey-board-candidate/linked-roster.test.cjs
  tools/hockey-board-candidate/participant-workspace.test.cjs
)
# Excluded, with reason (reported, not run):
EXCLUDED=(
  "tools/multigame76/native-room-qr.test.cjs|needs npm jsqr and a generated QR bundle path argument (not node:test; covered by Windows e2e workflows)"
  "tools/multigame76/native-real-host-e2e.mjs|real WebView2 host e2e (Windows launcher + npm ws/pngjs/jsqr)"
  "tools/hockey-board-candidate/bootstrap-browser-test.mjs|browser test (playwright chromium)"
  "tools/hockey-board-candidate/workspace-browser-test.mjs|browser test (playwright chromium)"
  "tools/hockey-board-candidate/native-launcher/hockey-real-host-e2e.mjs|real WebView2 host e2e (Windows launcher)"
)

any_fail=0; any_err=0; i=0
logdir="${RUNNER_TEMP:-/tmp}/hoja-school-js"
mkdir -p "$logdir"
for f in "${FILES[@]}"; do
  i=$((i+1)); id="J$i"
  if [ ! -f "$ROOT/$f" ]; then
    echo "HOJA_RESULT $id ERROR file=$f missing"
    any_err=1; continue
  fi
  log="$logdir/$id.tap"
  ( cd "$ROOT" && node --test --test-reporter=tap "$f" ) >"$log" 2>&1
  rc=$?
  pass="$(grep -E '^# pass [0-9]+' "$log" | tail -n 1 | awk '{print $3}')"
  failn="$(grep -E '^# fail [0-9]+' "$log" | tail -n 1 | awk '{print $3}')"
  pass="${pass:-0}"; failn="${failn:-0}"
  if [ "$rc" -eq 0 ] && [ "$failn" -eq 0 ] && [ "$pass" -gt 0 ]; then
    status=PASS
  elif [ "$failn" -gt 0 ]; then
    status=FAIL; any_fail=1
    grep -E '^not ok ' "$log" | head -n 20 | sed "s/^/# $id /"
  else
    status=ERROR; any_err=1
    tail -n 20 "$log" | sed "s/^/# $id /"
  fi
  echo "HOJA_RESULT $id $status file=$f pass=$pass fail=$failn rc=$rc"
done
for e in "${EXCLUDED[@]}"; do
  echo "HOJA_RESULT JX OBSERVED excluded=${e%%|*} reason=${e#*|}"
done
if [ "$any_err" -ne 0 ]; then echo "HOJA_RESULT JS.SUMMARY ERROR harness/load error present"; exit 2; fi
if [ "$any_fail" -ne 0 ]; then echo "HOJA_RESULT JS.SUMMARY FAIL regression at pinned commit"; exit 1; fi
echo "HOJA_RESULT JS.SUMMARY PASS files=$i"
exit 0
