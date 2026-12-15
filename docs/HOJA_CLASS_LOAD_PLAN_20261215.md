# HOJA 학급 규모 검증 — 2026-12-15 KST

상태: 격리 Linux 실프로세스 CI 시작, Android/Windows 실기 및 정식 운영 미승인. Claude의 USB-only 구현과 분리. 승인된 AGENTS 기준 22인 실기기 출시 관문 유지; 30인 계단은 확장 후보이며 30인 전체 게임 출시 승인 아님.

## 1. 현재 실행
- [소스 0e874b1](https://github.com/xkdtndbrwk111-prog/teacher-tools/tree/0e874b1e97fde1682f35db1b97325e78b5a8c6c6), [CI 49463795221](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49463795221).
- P5 c87828cd084c0b1bbbca5874c5ef7ed90b1b2e21; host 35294bc9c67f105c9ac86b256eb08e42ce9e49f2; native broker fixture c599fff8386269e7da6c94787fd7716212184768.
- Linux P5+5 game hosts+native pipe fixture, one deviceGroup, USB stream injected loopback, no real ADB/DPAPI/Windows/WebView/Supabase. Idle optimization ON. Real game clocks (Bubble20s trial/Hockey90s/Stairs40s/Fish120s/Dance63s).
- Rounds Bubble22 → Stairs30 → Fish4 → Dance2 → Hockey22 → Stairs30. Capacities not changed in APK. All use synthetic sparse roster (including duplicate names), normal HTTP join and student WS; no score/clock/result injection.
- Concurrent joins and wave reconnect (floor(20%), minimum1), roster and foreign class denial, entry and student session isolation for repeat rounds, shared-device concurrent reservation denied, all processes/boots survive, final result IDs distinct and ACK/digest preserved.
- Hockey per-player real input throughout, Bubble repeated fire when valid. Stairs one initial input per student; Fish/Dance representative accepted input only. This is a connection/lifecycle load gate, not a full human activity simulation of every game. Hockey golden goal may cause real-time deadline failure; unresolved duels must not count as successful played results.
- PSS/CPU sampled every 2s across server processes only; join/reconnect timings and WS frames/bytes; added Bubble/Hockey accepted ACK RTT (p50/p95/max, no claim of physical latency). Driver CPU/memory and Android thermal/power excluded. Do not publish synthetic IDs/credentials or production data.

## 2. Next gate: sustained input and 30–60 minute soak
After class-size CI passes, repeat mixed schedule on the same 5 hosts for >=30 min wall-clock, finish the last round cleanly. Record total attempts, successful matches, reconnects, receipt/ACK, result count, PSS before/during/after each repeated game, CPU per game, and plateau/trend of post-round PSS. Compare identical workload on same runner/device, avoid treating allocator retention as a leak without sustained growth. Add per-game accepted action patterns for Stairs/Fish/Dance, no fake result or accelerated clock. Measure bounded inflight/timeout and rejected inputs separately. Record any incomplete/undecided result separately. Not yet run.

## 3. Physical device gate (only after Claude's 2-game gate and separate installation approval)
- Current first 5-game APK is deliberately limited to 2 seats per game. Class-size package is a distinct future candidate; do not reuse or silently expand the field APK. Exact pins, actual ZIP/internal hash/APK signer verified before execution.
- S25 one-phone, Windows real board USB-only mode, approved student Wi-Fi. No cloud auth needed in USB-only; no device access in Linux CI.
- First 2 seats each game; then 22 Bubble and 22 Hockey as mandatory release qualification. Stairs22 then 30 optional; Fish4, Dance2. No claim of 30 seats for every game. Actual students/physical tablets vs synthetic clients explicitly counted.
- Sample phone total/per-process PSS, CPU time, temperature/thermal status, battery or charging state, Wi-Fi conditions, player reconnect, WS ACK/board read latency, game clock drift, dropped frames and timeout counts. Record device OS, workload, power state, run duration, min/max/median/percentile as available. Do not silently relax security or thermal limits.
- Mandatory functional gates: all admitted identities unchanged, no cross-class access, no duplicate/unknown command replay, correct results and ACK, no process crash, no unintended concurrent group reservation, stable boot except intentional recovery. No numerical latency/thermal SLA approved yet; gather baseline and propose limits with user/independent review. If severe thermal warning/OS shutdown/incorrect result/unauthorized access, stop and report.

## 4. Recovery tests (separate from basic USB-only play)
- USB disconnect during active match: board control blocked in USB-only, student sessions/game remain independent; on return validate same board, class, boot, fence and outstanding receipt; never blindly resend.
- Actual dual path: only with independently approved synthetic relay credentials. USB steady-state new cloud messages zero. Unplug → minimal state, no detailed board/roster; reconnect → verified epoch fence + receipt + detailed projection. Distinguish Supabase unavailable from P5 unavailable. No dummy credentials.
- P5 process recovery: saved result and ACK restoration separately from in-progress match recovery; game host failure not falsely presented as resumed. Any cleanup only within approved synthetic scope.
- Single-phone 22-person gate before production; two-phone comparison optional later. No production release without PO approval.

## 5. Report schema
Record source pins, artifact hash, environment, scenario, seats, distinct actual/simulated devices, input pattern, start/end and elapsed, results, resource measures, failures and recovery, evidence links, cleanup status. Explicit PASS/FAIL/BLOCKED/NOT RUN. CI and field evidence are separate.
