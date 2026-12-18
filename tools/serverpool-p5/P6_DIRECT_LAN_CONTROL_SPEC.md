# P6-C 직접 LAN 제어 — 안정화 아키텍처

기준일: 2026-12-13 KST  
상태: 설계 기준 확정 / 구현·실기기 검증 전  
범위: S25 P5 메인 서버 ↔ Flip5 게임 호스트 ↔ Windows 호자보드 Native Bridge

## 1. 확인된 사실과 기준 소스

### 현장 시험 #178
- S25 메인 서버가 실제 Wi-Fi에서 Flip5 게임 서버를 P2 HMAC discovery/proof로 인증하고 합성 3석을 예약: PASS.
- Windows 유선 PC에서 S25의 별도 HTTPS read-only display SSE에 인증 후 접속: HTTP 200. 인증 없이 요청하면 403. 단, 게임 전 unavailable snapshot만 확인: PARTIAL.
- 호자보드 직접 LAN 제어: BLOCKED. 기존 P6 bridge가 P5 및 게임 호스트의 loopback 관리 포트를 ADB forward로 사용.
- 실제 QR, Pixel+iPad 동시 경기, 결과 회수, 장애 복구, 정상 경기 Supabase 0건은 미검증.
- iPad는 Windows USB 인식만 확인. Windows Safari 자동화 세션은 확인되지 않음.

현장 기록: https://github.com/xkdtndbrwk111-prog/teacher-tools/issues/178

### P5 기준
- 기준 브랜치: candidate/p6-display-20261212, 기준 커밋 a3a41ee8617aebf47f3b1fb81ca59577509da307, CI 48982931870 성공.
- P5 main.go의 일반 관리 HTTP listener는 loopback만 허용한다.
- display.go는 별도 TLS 1.2+ listener를 제공한다. IP SAN, exact Host, 인증서 pin, 별도 read-only bearer, redirect/proxy 거부, 최대 10 SSE 연결, 5초 heartbeat.
- display/v1/events는 aggregate read-only 전용이다. 이름·player ID·게임 토큰·관리 토큰·결과 ACK를 노출하지 않는다.
- binding.go는 reservation → setup intent → game session binding의 durable intent를 지원하며 원본 게임 result JSON과 P5 envelope digest를 분리한다.
- cmd/p6bridge는 Windows loopback test controller다. P5/game admin bearer를 별도 설정으로 가지고 ADB-forward된 loopback 관리 포트를 호출한다. 단일 예약·개인전·합성 시험용이며 실제 운영 인증이나 LAN 제어 구현이 아니다.

### 게임 호스트 기준
- 최신 개발 기준: hoja-minigames candidate/bubble-team-76-20261213, HEAD d936b27c0e3730fd2252caa52ef7d916c43bca5a, CI 49072261232 성공.
- 실제 현장 검증 핀은 별도 issue #178에 기록된 3f40bc4 계열이다. 최신 HEAD의 실기기 호환성은 별도 검증이 필요하다.
- P2 pool hello/prove는 서버 ID, boot, build, network, student endpoint를 HMAC으로 증명한다. 이는 서버 신원 증명이지 게임 제어 권한이 아니다.
- pool display는 read-only aggregate를 위한 별도 purpose string HMAC이다. 현재 구현은 P2 pool key를 사용하므로 새 control plane에서 이 키를 재사용하면 안 된다.
- 학생 HTTP/WS listener는 학생 접속용이다. 일반 admin API는 loopback에 남고, LAN에는 임의 admin API를 노출하지 않는다.
- 현재 host-entry setup은 individual 1 class 또는 class 2 classes, 단일 round 범위다. team mode, tournament, 4+ classes는 host setup capability로 아직 제공되지 않는다. JS BubbleSurvival 엔진의 일부 모드 지원만으로 Go host/API가 지원한다고 간주하지 않는다.

### Android 앱 기준
- HOJA-CLASSROOM-ANDROID candidate/serverpool-integration-20261212는 debug-only P2 hello/prove wrapper다. secure control channel, P5 통합, 실제 game allocation은 없다.
- 이번 작업에서는 Android 공식 APK, release signing, 기존 ClassroomService, 운영 Supabase 흐름을 수정하지 않는다. P5는 별도 후보 프로세스로 검증한다. P5를 Android foreground service에 통합하는 일은 직접 LAN 제어 실기기 통과 뒤 별도 단계다.

### 호자보드 UI 기준
- teacher-tools candidate/multigame-76-roster-20261213의 tools/multigame76/ROOM_WORKSPACE_CONTRACT.md는 UI 어댑터 제안이다. 실제 HTTP endpoint나 서버 지원이 확정된 문서가 아니다.
- 브라우저는 window.HojaMultigameTransport.roomWorkspace만 호출한다. 브라우저가 P5/game bearer, admin token 또는 원격 서버 URL을 직접 보유하지 않는다.

## 2. 고정할 3개 통신 평면

### A. 학생 데이터 평면
학생 Chrome/Safari ↔ Flip5 게임 호스트의 student HTTP/WS endpoint에 직접 연결한다.
- 입력, ACK, 실시간 게임 상태, 물리 루프는 Flip5가 소유한다.
- Windows 보드나 S25 P5가 학생 게임 패킷을 중계하지 않는다.
- USB/ADB/SSH tunnel/ADB forward를 실제 경기 경로로 사용하지 않는다.

### B. 교사 제어 평면
Windows 호자보드 Native Bridge ↔ S25 P5의 인증된 HTTPS control endpoint.
- P5가 방 개설, 공개방 목록, 학급 참가, 준비, 시작, 종료 요청, 초대 QR, 결과 회수 및 권한을 소유한다.
- P5의 기존 loopback admin listener와 global AdminToken은 loopback에 남긴다.
- Native Bridge에는 board별 최소 권한 자격만 저장한다.
- 브라우저 JS/DOM/localStorage/URL/console에 자격을 노출하지 않는다.

### C. 서버 간 제어 평면
S25 P5 ↔ Flip5 game host의 별도 인증된 HTTPS control endpoint.
- P5가 게임 호스트를 선택하고 reservation/binding/setup/start/result lifecycle을 소유한다.
- 기존 P2 discovery key와 display key는 identity/display 용도로만 유지한다.
- 새 ControlSecret은 P2 Secret, display MAC key, student token, teacher board token과 반드시 별개다.
- 일반 /api/admin endpoint를 LAN에 열지 않는다. 좁은 allowlist의 /pool/v1/control만 제공한다.

### 기존 read-only display SSE
현재 /display/v1/events는 그대로 read-only 전용으로 유지한다. 이 endpoint의 200 응답은 교사 제어 권한을 의미하지 않는다. control endpoint에는 별도 board auth와 class scope를 적용한다. 가능하면 기존 P5 TLS listener/certificate를 공유하되 route와 credential은 분리한다. 기존 display payload와 인증을 약화시키지 않는다.

## 3. 인증·페어링 결정

### Board identity
- Native Bridge가 최초 실행 때 cryptographically random stable boardId를 생성하고 DPAPI CurrentUser 보호 저장소에 보관한다.
- boardId는 학생 번호나 교사 이름이 아니다.
- classId는 기존 호자보드 학교/학급 설정에서 읽는다. 안정적인 classId가 없다면 서버가 opaque classId를 발급한다. classLabel은 표시용이며 unique key로 쓰지 않는다.
- 서버는 클라이언트가 제출한 classId만으로 권한을 부여하지 않는다. pairing 승인 시 boardId ↔ classId ↔ classLabel binding을 서버에 저장한다.

### 일회성 페어링
- S25에서 교사가 pairing window를 명시적으로 연다. 6자리 이상의 무작위 one-time code, 120초 만료, one-use, 실패 횟수 제한을 적용한다.
- Windows Native Bridge가 code와 board identity를 제출하면 pending request가 생성된다.
- S25의 local-only 관리자 경로에서 교사가 요청과 학급을 확인·승인한다. 승인 전에는 board token을 발급하지 않는다.
- 승인 완료 시 256-bit board token을 TLS로 Native Bridge에 한 번만 전달한다. Windows는 DPAPI CurrentUser로 저장하고 P5는 SHA-256 token hash만 영속화한다.
- revoke/re-pair 지원. 만료, 폐기, 잘못된 code, 다른 class binding을 거부한다.
- 첫 시험의 pairing code 발급/승인은 ADB shell을 통한 local-only P5 관리 명령으로 시작해도 된다. 이는 일회성 provisioning/진단만 허용하며 ADB forward나 live control traffic은 절대 사용하지 않는다. 추후 Android foreground service UI 통합은 별도 단계다.

### Board request
- HTTPS, TLS 1.2+, 정확한 IP SAN, certificate pin, no redirect, no proxy, exact Host.
- board별 Bearer token은 Native Bridge에서만 사용한다. P5에는 hash만 저장한다.
- 모든 mutation은 commandId + expectedRevision + canonical body digest를 가진다. 같은 commandId와 같은 digest는 같은 receipt를 반환하고, 같은 ID의 다른 digest는 conflict다.
- timeout이 발생한 mutation을 무조건 재전송하지 않는다. 먼저 P5 snapshot/current를 읽어 outcome을 reconcile한다.
- 요청 body/응답은 bounded size, strict schema, rate limit, no Origin/CORS, no forwarded headers.

### P5 → Game host request
- ControlSecret 32 bytes는 각 enrolled game host마다 별도로 생성·배포한다. P2 discovery secret과 절대 재사용하지 않는다.
- Game host는 private Wi-Fi IP의 별도 TLS control listener를 제공한다. TLS certificate는 IP SAN을 포함하고 P5는 pin을 검증한다.
- Signed request envelope는 schema, serverId, hostBoot, commandId, one-use nonce, expiresAt, action, reservationId, payload, payload SHA-256, HMAC을 포함한다.
- HMAC domain: hoja-pool-control-v1. Canonical field order를 고정하고 method/path/action/boot/reservation/payload digest를 모두 서명한다.
- expiry는 짧게(최대 5초), nonce는 재사용 불가, commandId는 mutation idempotency를 보장한다.
- response도 별도 domain hoja-pool-control-response-v1로 서명하고 P5가 commandId, boot, status, payload digest를 검증한다.
- action은 status, setup, invitations, prepare/start, cancel-waiting, results, resultAck 등 명시된 allowlist만 허용한다. 임의 admin RPC, 파일 접근, shell, engine dispatch를 노출하지 않는다.
- P2 identity boot와 control endpoint boot가 일치하지 않으면 거부한다. host reboot 시 기존 active reservation은 quarantine하고 자동 재배정하지 않는다.

## 4. P5 room model 및 공개방 동작

P5는 UI에서 전달한 serverId를 신뢰하지 않는다. 인증된 capability와 capacity에 따라 game host를 선택한다.

Room persistence는 generic class array를 사용한다. 최소 필드:
- roomId, scope(private/public), hostBoardId, game, mode, format, rounds, durationSec, expected
- classes: classId, boardId, classLabel, seatCapacity, rosterRevision, ready
- reservationId, serverId, serverBoot, serverEpoch, setupDigest, gameSessionId
- phase, round, revision, createdAt/updatedAt, command receipts, result reference

Persistence schema version을 올릴 때 기존 P5 rooms/results를 보존하는 명시적 migration을 작성한다. corrupt/unknown version은 fail closed. 학생 이름, player token, entry token을 필요 이상으로 P5 persistent state에 저장하지 않는다.

### Private room
- individual/team은 host board의 학급 안에서만 사용한다.
- 다른 학급의 public room list/notification에 노출하지 않는다.
- invitation은 해당 board의 class entry token만 반환한다.

### Public room
- 학급 대항전은 public room으로 취급한다.
- host teacher가 public room을 열면 같은 P5/network에 pairing된 다른 class boards에 waiting room notification이 간다.
- 다른 교사는 room을 선택해 자신의 paired class board identity로 참가한다.
- 각 board는 자기 학급의 QR만 받는다. host board도 host class QR만 받는다.
- 공개 목록에는 room metadata만 포함하고 student names, internal player IDs, tokens, QR secrets를 포함하지 않는다.
- private room은 list/notification에서 완전히 제외한다.
- 현재 game host는 class mode 최대 2개 class slot만 지원하므로 public room은 두 class capability까지만 노출한다. 데이터 모델은 class array로 확장 가능하게 설계하되, host capability가 2일 때 3·4개 학급을 활성화하지 않는다.

### Ready / start
- P5가 board별 ready 상태를 저장한다. 모든 참여 board ready, 최소 실제 학생 수, admission 상태, game host authoritative phase를 확인한 뒤 start한다.
- P5 Active flag는 start intent일 뿐이다. UI는 game host의 authoritative phase를 표시한다.
- 재접속 시 같은 room snapshot을 복원한다. 새 방을 자동 생성하지 않는다.

## 5. Capability gates — 현재 지원과 차단 항목

현재 phone host setup 기준:
- private individual, one class, one round: candidate support.
- public class battle, two classes, one round: candidate support.
- private team mode: BubbleSurvival core에는 team logic이 있지만 current Go host-entry setup에서 mode team이 거부된다. host adapter가 추가되기 전까지 supports=false.
- 4-class public battle: current host-entry/pool display validation이 2 classes로 제한. supports=false.
- tournament/multi-round: current binding/result validation은 round 1 only. supports=false.
- end active game/rematch: explicit host operation and durable interrupted-result semantics가 구현되기 전 supports=false. UI에서 성공처럼 가장하지 않는다.
- waiting room close/cancel은 host가 아직 시작하지 않았고 roster/participants가 없는 경우에만 안전하게 허용한다.

Capability response는 실제 running host build와 feature list를 바탕으로 한다. P5 static config의 capacity만으로 mode support를 추정하지 않는다. unknown capability는 false.

## 6. Setup / start / result 안전 규칙

1. P5가 reservation을 durable하게 저장한다.
2. P5가 bind-intent(priorSessionId + exact setup digest)를 game host로 전송하기 전에 영속화한다.
3. P5가 game host setup receipt(reservationId, priorSessionId, setupDigest, sessionId, hostBoot)를 검증한다.
4. P5가 bind-game을 durable하게 저장한다.
5. P5는 exact boot/session/reservation binding proof 없이 start/roster/result를 진행하지 않는다.
6. lost response/timeout 시 setup/start를 맹목적으로 재전송하지 않는다. status와 receipt를 읽어 reconcile한다.
7. final game result는 game host가 durable save한 뒤 P5가 원본 record text, game result digest, P5 envelope digest를 분리해 저장한다.
8. P5의 durable save 확인 후에만 game host resultAck를 전송한다. ACK timeout은 동일 resultId/digest로 멱등 재시도한다.
9. 동일 resultId+digest 재수신은 중복 생성 없이 성공, digest 또는 room mismatch는 conflict.
10. game host boot/epoch 변경, result mismatch, storage fault에서는 stale score를 숨기고 새 allocation/start를 차단한다. 자동 payout, winner 추정, uncertain active lease release 금지.

## 7. UI adapter contract

Native Bridge는 local same-origin route만 노출하고 아래 UI contract를 제공한다:
- board, supports(config)
- list(board), current(board), open(board, config), join(board, roomId)
- snapshot(board, roomId), ready(board, roomId), start(board, roomId)
- end(board, roomId), rematch(board, roomId), close(board, roomId)
- invitation(board, roomId), subscribe(callback)

브라우저에서 P5 원격 URL, admin token, game token, board token을 다루지 않는다. P5 remote connection과 재접속은 native layer가 소유한다. subscribe는 P5 SSE를 native가 수신해 local same-origin으로 전달한다. 연결이 끊기거나 revision stale이면 점수/생존을 숨기고 mutation을 비활성화한다.

학생 명부:
- Native Bridge는 기존 호자보드의 로컬 명부를 읽어 자기 학급의 이름과 번호를 결합한다.
- 다른 학급은 번호와 상태만 표시한다.
- 학생 entry token은 각 board의 own-class invitation에만 포함한다.
- 명부가 없을 때만 학생이 이름을 직접 입력한다. 번호로 계속하기는 허용하지 않는다.

## 8. 단계별 완료 기준

### Gate A — Game host control
- 별도 ControlSecret/TLS listener, signed control request/response, replay protection, idempotency, strict allowlist.
- P2 discovery/display와 control key separation.
- TLS pin/host/boot/expiry/replay/tamper tests.

### Gate B — P5 coordinator
- existing binding logic과 새 game control client를 P5 안으로 이동. Windows sidecar에 P5/game admin tokens를 보관하지 않는다.
- durable room/board state, schema migration, public/private room rules, capability gates.
- result persistence then game ACK.
- P5 restart와 game host restart의 fencing tests.

### Gate C — Windows native board
- per-board pairing and DPAPI storage.
- P5 TLS control endpoint direct LAN, ADB forward 0.
- local same-origin roomWorkspace adapter.
- P5 read-only display SSE remains separate.

### Gate D — physical trial
- Windows wired ↔ S25 P5 HTTPS direct.
- S25 P5 ↔ Flip5 control TLS direct.
- Pixel/iPad ↔ Flip5 student HTTP/WS direct.
- actual QR, student join, start, live scoreboard, finish, result fetch/ACK.
- board restart restore, P5 restart restore, game host reboot quarantine.
- normal match Supabase request count 0.
- capture endpoint roles, hashes, p50/p95/p99, CPU/RSS/thermal, logs with secrets/names/IPs redacted.

이 문서는 설계 기준이다. 구현 또는 실기기 PASS를 의미하지 않는다.
