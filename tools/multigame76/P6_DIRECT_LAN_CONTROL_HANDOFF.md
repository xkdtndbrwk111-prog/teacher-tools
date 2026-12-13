> **설계 기준 갱신 (2026-12-13):** 이 문서는 현장 시험 직후의 1차 인계 메모다. 구현 지시의 정본은 [P5 직접 LAN 제어 아키텍처](https://github.com/xkdtndbrwk111-prog/teacher-tools/blob/candidate/p6-direct-lan-control-20261213/tools/serverpool-p5/P6_DIRECT_LAN_CONTROL_SPEC.md), [Codex 작업 지시](https://github.com/xkdtndbrwk111-prog/teacher-tools/blob/candidate/p6-direct-lan-control-20261213/tools/serverpool-p5/CODEX_TASK_P6_DIRECT_LAN_CONTROL.md), [게임 호스트 control protocol](https://github.com/xkdtndbrwk111-prog/hoja-minigames/blob/candidate/p6-control-plane-20261213/multiplayer/platform/POOL_CONTROL_CANDIDATE.md)이다. 특히 direct LAN은 Windows→S25만이 아니라 S25→Flip5의 별도 TLS/HMAC 제어 채널까지 필요하다. 기존 P2 discovery proof와 read-only display SSE는 제어 권한이 아니다. 이전 문서의 개략 요구사항을 실제 route나 구현 완료로 간주하지 않는다.

# P6-C 후속 — 호자보드 직접 LAN 제어 인계

기준일: 2026-12-13 KST  
상태: **요구사항·경계 정리 / 서버 구현 및 실기기 제어 미완료**  
대상: Codex 서버·네이티브 통신 구현 → GPT 공통 경기방 어댑터 연결

## 1. 이번 현장 시험에서 확인된 사실

| 경로 | 결과 | 해석 |
|---|---|---|
| S25 메인 → Flip5 게임 서버 | PASS | 실제 Wi-Fi HMAC hello/prove 인증, 온라인·eligible 확인 |
| S25 메인 → P5 예약 | PASS | 합성 3석 예약 및 snapshot 확인. 실제 game setup/bind/start는 아님 |
| Windows 유선 → S25 전광판 | PARTIAL | TLS IP SAN·인증서 핀·별도 bearer로 HTTPS/SSE 200, 무인증 403. 경기 전 unavailable 스냅샷만 수신 |
| 호자보드 → S25 제어 | BLOCKED | 기존 관리 API가 loopback 전용이고 현장 키트 제어 경로는 ADB forward |
| 실제 학생 경기·결과·복구 | 미완료 | QR, Pixel+iPad 동시 경기, 결과 회수, 장애 복구, Supabase 0건 미검증 |

현장 보고: [GitHub issue #178](https://github.com/xkdtndbrwk111-prog/teacher-tools/issues/178)  
P5 후보: [a3a41ee](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/a3a41ee8617aebf47f3b1fb81ca59577509da307)  
게임 시험 핀: [3f40bc4](https://github.com/xkdtndbrwk111-prog/hoja-minigames/commit/3f40bc4ca22d24b7d91563d71f13a10621f71373)  
후속 게임 후보: [c20c82e CI](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/49071434631) 성공. 해당 바이너리의 실기기 호환성은 아직 시험하지 않았다.

## 2. 담당 경계

- **Codex:** S25 P5 메인 서버의 교사 제어 권한, 직접 LAN HTTPS 제어 리스너, 보드 페어링/학급 범위 인증, P5↔게임 호스트의 예약·setup·start·result 결합, Android 서버 수명주기와 실제 통신 시험.
- **GPT:** 이 브랜치의 공통 경기방 UI, 실제 transport가 제공된 뒤 `HojaMultigameTransport.roomWorkspace` 어댑터·표시 매핑·회귀 시험. 서버 관리 API나 Android 호스트 구현을 중복 제작하지 않는다.
- **운영판:** 1.66.75 유지. 이 후보나 시험용 EXE를 운영 설치판에 복사하지 않는다. native 실행 파일을 바꾸려면 정식 서명·native-v2 migration/update gate를 별도로 통과해야 한다.

## 3. 반드시 지켜야 할 통신·보안 경계

1. 정상 경로는 **Windows 호자보드 native bridge ↔ S25 메인 서버 직접 LAN**이다. ADB/SSH 포워딩은 설치·진단 전용이며 경기 데이터·제어 경로로 사용하지 않는다.
2. 학생 브라우저 HTTP/WS는 Flip5 게임 호스트에 직접 연결한다. 학생 입력·물리·실시간 게임 상태를 P5나 Windows 보드를 경유시키지 않는다.
3. S25 P5의 기존 관리자 API와 관리자 bearer는 loopback에 남긴다. 기존 `/v1/discover`, `/v1/reserve`를 무인증 또는 관리자 토큰 재사용 방식으로 LAN에 공개하지 않는다.
4. 전광판 read-only bearer와 교사 제어 자격 증명은 목적·권한을 분리한다. 전광판 SSE 200은 제어 권한의 증거가 아니다.
5. 교사 제어는 native bridge가 보관하는 별도 HTTPS 세션이어야 한다. TLS 1.2+, 정확한 IP SAN, 인증서 핀/유효기간 확인, redirect 거부, private endpoint 제한. 인증서 검증 우회 금지.
6. 보드마다 고유한 board identity와 승인된 class scope를 페어링한다. 요청 본문에서 온 `classId`, `hostBoardId`, `role`을 신뢰해 권한을 부여하지 않는다. 페어링/승인은 S25 메인 서버 측 교사 승인으로 완료하고, 만료·폐기·재페어링을 지원한다.
7. 제어 토큰은 native 프로세스 메모리/보호된 native 저장 영역에서만 다룬다. JS, DOM, URL, localStorage, 학생 링크, 콘솔·로그·오류 응답에 노출하지 않는다.
8. 공개방 목록은 공개 대기방만 반환한다. 전용방은 발견·열람·참가 불가. 각 보드의 초대 QR은 인증된 자기 학급의 entry token만 포함한다. 학생별 player token이나 내부 학생 ID는 QR·전광판으로 보내지 않는다.
9. 타 학급 전광판에는 학생 이름·내부 ID를 표시하지 않는다. 자기 학급 이름도 현재 명단 revision과 같은 게임 세션의 로컬 매핑이 확인될 때만 결합한다.
10. 정상 경기 중 Supabase 호출 0건. Supabase는 긴급 예비 경로일 뿐 정상 통신 경로로 대체하지 않는다.

## 4. P5↔게임 호스트 결합

- P5 reservation ID(48-hex), P2 실제 server boot/epoch, 게임 sessionId(48-hex)는 서로 다른 식별자다. 명시적이고 durable한 매핑을 유지한다.
- setup 의도와 정확한 setup body digest를 먼저 영속화하고, 동일 요청 재시도는 같은 receipt를 반환한다. 다른 본문·다른 세션·다른 round는 충돌로 거부한다.
- start/roster/result는 현재 server boot/epoch와 reservation binding proof를 확인한다. P5 재시작 뒤에는 재인증·재동기화 전 점수를 null/stale로 처리한다.
- 게임 원본 resultId/digest와 P5 result envelope ID/digest를 분리한다. 결과는 게임 호스트의 durable 원본을 보존하고 중복 회수는 멱등 처리한다.
- 불명확한 활성 예약, 호스트 재부팅, 결과 누락을 이유로 자동 release·재배정·가짜 결과·자동 정산하지 않는다. 자동 장애 인계는 이번 범위 밖이다.

## 5. 보드가 기대하는 UI transport

기존 [ROOM_WORKSPACE_CONTRACT.md](ROOM_WORKSPACE_CONTRACT.md)의 `window.HojaMultigameTransport.roomWorkspace`를 유지한다. native transport가 아래 동작을 제공하기 전에는 실제 방 개설 버튼을 활성화하지 않는다.

- `board`, `supports(config)`
- `list(board)`, `current(board)`, `open(board, config)`, `join(board, roomId)`
- `snapshot(board, roomId)`, `ready(board, roomId)`, `start(board, roomId)`
- `end(board, roomId)`, `rematch(board, roomId)`, `close(board, roomId)`
- `invitation(board, roomId)`, `subscribe(callback)`

명령은 revision과 고유 command/idempotency key에 묶고, mutation timeout을 자동 재전송하지 않는다. 읽기 재시도는 명시적 503에만 제한적으로 허용한다. 연결 복원 시 같은 session의 full snapshot을 먼저 받고, 이전 revision/round를 화면에 덮어쓰지 않는다. 연결·heartbeat가 끊기거나 스냅샷이 stale이면 점수와 생존 상태를 숨기고 제어 버튼을 비활성화한다.

## 6. 실기기 통과 순서

1. S25가 Flip5를 실제 LAN에서 HMAC 인증하고, boot/epoch·endpoint를 확인한다.
2. Windows 유선 보드가 ADB forward 없이 S25의 TLS 제어 리스너에 페어링한다. 잘못된 인증서, 잘못된 bearer, 폐기된 보드, 타 학급 scope는 거부된다.
3. 보드에서 우리 반 전용방 개설 → S25 durable reservation → Flip5 실제 game setup/bind → 우리 반 entry QR 발급을 한 번만 수행한다.
4. Pixel Chrome과 iPad Safari가 Flip5에 직접 입장하고, 학생 2명 이상 실제 입력 ACK를 확인한 뒤 보드에서 시작한다.
5. 경기 중 보드 전광판의 학생 번호별 생존/지원/탈락·점수·접속 상태와 실제 시간 갱신을 확인한다. 학생 이름은 자기 반 로컬 매핑만 사용한다.
6. 경기 종료 후 게임 원본 결과와 P5 envelope를 각각 조회하고 digest·round·session 일치를 확인한다. 중복 조회/응답 유실에도 결과와 정산을 중복 생성하지 않는다.
7. Windows 보드/브라우저/native bridge를 종료·재실행해 같은 session을 복원한다. 보드 종료 중에도 Flip5 학생 경기와 입력 ACK가 계속된다.
8. S25 또는 Flip5 재시작은 별도 장애 시험으로 분리한다. 재인증 전 stale score를 숨기고 활성 예약을 임의 해제하지 않는다.
9. 네트워크 캡처/서버 로그에서 경기 데이터 경로가 LAN 직접 통신인지 확인하고 ADB forward 0, 정상 Supabase 요청 0을 확인한다.
10. 기존 운영 설치판·교실 데이터가 변하지 않았는지 확인하고 시험 프로세스·임시 키·파일만 정리한다.

## 7. 현재 승인 상태

**구현 시작 전 handoff.** 위 항목은 안전·연동 요구사항이며, 새 route name이나 wire schema가 이미 구현·승인되었다는 뜻은 아니다. Codex가 실제 서버 API/페어링 방식과 capability를 구현하고 테스트한 뒤, GPT가 그 실제 schema를 읽어 board adapter를 연결한다. P6-C 현장 시험을 완료로 표시하지 않는다.
