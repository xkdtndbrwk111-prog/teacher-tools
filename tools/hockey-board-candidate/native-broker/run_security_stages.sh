#!/usr/bin/env bash
# Hosted isolation / forgery / presence stages — local operator only, NOT CI.
# Usage: run_security_stages.sh <probe.json> <results-dir> [go-binary]
# Requires membership.sql for the SAME probe.json applied (both rows active,
# ~10 min window). Each stage is its own verdict; logs are checked for
# JWT/key material before the script reports.
set -uo pipefail
probe=${1:?probe.json}; out=${2:?results dir}; go=${3:-go}
case "$probe" in /*) ;; *) echo "absolute probe path required" >&2; exit 2;; esac
[ -z "${GITHUB_ACTIONS:-}" ] || { echo "not in CI" >&2; exit 2; }
cd "$(dirname "$0")"
mkdir -p "$out"; chmod 700 "$out"
rc=0
for stage in isolation forgery presence; do
  log="$out/$stage.log"
  HOJA_RELAY_PROBE_FILE="$probe" HOJA_RELAY_PROBE_PHASE="$stage" \
    "$go" test -count=1 -timeout=3m -run '^TestHostedPrivateRelayOptIn$' -v ./internal/nativeboard >"$log" 2>&1
  r=$?; chmod 600 "$log"
  if grep -Eq 'eyJ[A-Za-z0-9_-]{8,}|sb_publishable_|sb_secret_' "$log"; then
    echo "$stage: LOG CONTAINS KEY/TOKEN MATERIAL — removed"; rm -P "$log"; rc=1; continue
  fi
  [ $r -eq 0 ] && v=PASS || { v=FAIL; rc=1; }
  echo "== $stage: $v"
  grep -E '^\s+(--- (PASS|FAIL)|hosted_relay_probe.*(status|reason|result|join|track|LEAK|INJECTION|FORGERY|inconclusive|denied))' "$log" | sed 's/^ *//'
done
exit $rc
