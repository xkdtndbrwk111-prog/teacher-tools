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


### 병렬 검증 결과 — USB-only CI / 학급 부하 CI
- Claude [USB-only 393f619](https://github.com/xkdtndbrwk111-prog/teacher-tools/tree/393f61928bf41614f03aa8c21e8f8973248ce598), [CI 49466936643](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49466936643) 2/2 SUCCESS 직접 확인. [#178 보고](https://github.com/xkdtndbrwk111-prog/teacher-tools/issues/178#issuecomment-7724108301): 합성 board/class 확인, 동일 ID 재페어링+DPAPI 저장, 실제 동결 P5 통합/dual 회귀 및 Windows DPAPI/런처/거부 시험 PASS, [검증 키트](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49466936643/artifacts/16843504940) Claude 독립 ZIP 검증 및 Prepare 완료. 물리 재페어링·실제 보드·학생 경기 미실시, 기존 앱 유지. 토큰·코드 GitHub/공개 로그 금지. 사용자 폰에서 독립 IP/pin 및 승인 코드 확인 후 직접 정상 승인, 기존 학생 Wi-Fi 정책 유지. GPT는 Claude 후보 미수정.
- GPT [학급 부하 49463795221](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49463795221) 1/1 SUCCESS, Bubble22→Stairs30→Fish4→Dance2→Hockey22→Stairs30, 6/6 실제 시간 경기, 총 110 seat admissions, 22명 Hockey 11개 결정 완료, 6/6 durable ACK, 동일 프로세스/boot, group 동시 예약 차단. 4/6/1/1/4/6명 재접속 성공. Linux 동시 입장 103–121ms, 복귀 104–293ms; Bubble 추가 입력 154 accepted/0 rejected ACK p95 25.8ms; Hockey 6932/2 ACK p95 7.2ms. Driver의 첫 input ACK는 별도 검증, 추가 ACK 통계에는 미포함. 물리 S25/학생 기기 성능 아님. Stairs/Fish/Dance 지속 입력 부하 아님.
- Linux 서버 6개 합산 초기 유휴 PSS p50 67.7MiB / CPU one-core 3.5%, 종료 후 학생 소켓 유지 상태 PSS p50 118MiB / CPU 249.4%. 이는 약 2.49개 논리코어 분량, Android 측정 아님. 시험이 이전 게임 결과 화면 WS를 열어둔 상태이므로 메모리 누수나 완전 유휴 CPU로 단정 금지. 호스트 periodic idle gate가 peers=0을 요구하는 점 확인. 후속 [진단 63ebb09](https://github.com/xkdtndbrwk111-prog/teacher-tools/tree/63ebb09f127657304f1ed65cc7ac3a9f83cf2308): 경기별 result ACK 이후 연결 유지 12초 vs 연결 종료 12초, per-host CPU/PSS, 결과 보존·동일 boot 재검증. CI 결과 대기. 제품 변경 없음. 30분 soak 및 물리 부하 미실시.


### 2026-12-15 15:03 KST — USB-only 방 개설 현장 보고 / 경기 종료 자원 진단 PASS
- 사용자 전달 Claude 현장 보고: 동일 합성 board/class의 정상 재페어링 및 DPAPI 저장 후 USB auth, 보드 재실행 후 복원, P5/호스트 재시작 없이 실제 Windows WebView 호자보드에서 Supabase 설정 없는 USB-only 퍼즐버블 방 개설·QR 표시까지 성공. 학생 iPad 2대 입장·실제 경기·결과 저장은 아직 미실시. 사용자 보고 근거이며 별도 현장 로그는 Claude가 #178에 기록 필요. 기존 운영판·데이터 보존. 화면 보안 캡처 제한 및 학교 실행 정책 존중, 실행 정책 우회 반복 금지(승인된 실행 방법 사용).
- Claude 런처 root prefix 수정 [50867dce](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/50867dce9f94ccea5064c3f4369b380183ed17d9), [CI 49472172396](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49472172396) 2/2 SUCCESS 직접 확인. 현재 현장 키트는 앞선 ZIP에 로컬 수정 적용한 것으로 보고; 새 CI 산출물 독립 검증과 구분. NEIS 없는 최초 실행에서 합성 학교 설정을 격리 root에만 기록; 향후 격리 Prepare에서 정식 합성 fixture 자동화 및 전체 Run smoke 권장. 실제 학교 설정 변경 금지.
- GPT [종료 자원 진단 CI 49470689013](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49470689013) 1/1 SUCCESS, 동일 고정 P5/host/native fixture, 6/6 실제 시간 경기/ACK/boot 보존. 종료 후 연결 유지 12초 vs 종료 12초 호스트별 CPU one-core p50: Bubble22 50.5→1%, Stairs30 135.1→1% (반복 138→1%), Fish4 6.5→1%, Dance2 3.5→1%, Hockey22 60→12%. 최종 모든 소켓 종료 시 서버 6개 합계 CPU p50 16.5%, PSS 105.4MiB (초기 4%,67.4MiB). 유휴 CPU 누적 원인으로 종료 WS 유지 영향 실측 확인. Hockey 잔여 12% 및 allocator retention 별도 진단 필요, 메모리 누수 확정 아님. 실제 S25 CPU/발열 근거 아님.
- 다음 GPT: non-hockey durable finished terminal 상태에서 불필요한 VM tick/broadcast 억제, 결과 화면/재접속/ACK/rearm/보안 및 전송 계약 유지하는 별도 후보 검토. Hockey loop 별도 조사. 강제 학생 연결 종료를 운영 해법으로 채택하지 않음. Claude 현재 현장 시험 핀 및 운영판 미변경.
