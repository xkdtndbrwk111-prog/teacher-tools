#!/usr/bin/env bash
# Test-only CI helper: turn "HOJA_RESULT <ID> <OUTCOME> <detail>" lines into
# grouped notice annotations (GitHub allows 10 notices per step), and turn a
# non-zero test exit code into HARNESS error annotations.
# usage: annotate.sh <output-file> <label> <exit-code>
set -u
out="$1"; label="$2"; rc="$3"
mapfile -t lines < <(grep -o 'HOJA_RESULT .*' "$out" | sed 's/^HOJA_RESULT //')
if [ "${#lines[@]}" -gt 54 ]; then
  npass=0; keep=()
  for l in "${lines[@]}"; do case "$l" in *" PASS "*|*" PASS") npass=$((npass+1));; *) keep+=("$l");; esac; done
  lines=("${keep[@]}" "PASSCOUNT ${npass} PASS lines omitted from annotations (full list in job log)")
fi
echo "$label: ${#lines[@]} result lines, test exit code $rc"
per=$(( (${#lines[@]} + 8) / 9 )); [ "$per" -lt 6 ] && per=6
chunk=""; count=0; idx=0
for l in "${lines[@]}"; do
  l="${l//%/%25}"
  chunk+="${l}%0A"; count=$((count+1))
  if [ "$count" -eq "$per" ]; then idx=$((idx+1)); echo "::notice title=${label} ${idx}::${chunk}"; chunk=""; count=0; fi
done
if [ -n "$chunk" ]; then idx=$((idx+1)); echo "::notice title=${label} ${idx}::${chunk}"; fi
if [ "$rc" -ne 0 ]; then
  grep -E -- '--- FAIL|^FAIL|panic:|_test\.go:[0-9]+:' "$out" | grep -v 'HOJA_RESULT' | head -8 | while IFS= read -r l; do
    l="${l//%/%25}"; echo "::error title=${label} HARNESS::${l}"
  done
fi
exit 0
