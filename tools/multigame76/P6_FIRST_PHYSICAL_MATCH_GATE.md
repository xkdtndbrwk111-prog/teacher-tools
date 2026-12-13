# P6-C 첫 실기기 경기 — 최소 완주 게이트

작성: 2026-12-13 KST  
목표: 모든 미니게임 기능을 완성할 때까지 기다리지 않고, **호자보드 → S25 → Flip5 → 학생 기기 → 결과 회수**의 첫 실제 경기를 가장 빠르게 완주한다.

상태: 시험 범위·판정 기준 확정. 서버 구현 및 실기기 실행은 Codex 작업/별도 승인 이후.

## 1. 첫 실험은 기능을 줄인다

첫 실기기 경기는 다음 한 조합만 시험한다.

| 역할 | 장비 | 기능 |
|---|---|---|
| 교사 보드 | Windows 데스크탑(유선) | 후보 호자보드 + Native Bridge |
| 메인 서버 | Galaxy S25 | P5 방/예약/제어/결과 조정 |
| 게임 서버 | Galaxy Z Flip5 | 퍼즐버블 실제 게임 호스트 |
| 학생 1 | Pixel 1 | Chrome, QR 입장 및 플레이 |
| 학생 2 | iPad | Safari, QR 입장 및 플레이(자동화가 안 되면 수동 조작) |

첫 경기는 **한 학급 비공개 개인전, 퍼즐버블, 1회차, 실제 학생 2명**으로 제한한다. 테스트 이름 또는 시험 명부를 사용한다. 첫 시험에서는 팀전, 공개방, 4개 학급, 토너먼트, 봇, 재경기, 다중 라운드를 범위에서 제외한다. 이 기능들은 다음 단계에서 따로 검증한다.

이 조합은 현재 Go host-entry가 후보로 지원하는 individual / one class / one round 범위에 맞춘다. 실행 중인 호스트가 capability를 광고하지 않으면 시작하지 않는다.

## 2. 시작 전 보호 조건

- 운영 호자보드 1.66.75와 기존 데이터는 그대로 둔다.
- 후보 호자보드/Native Bridge는 별도 경로·별도 프로세스로 실행한다. 운영 설치판을 덮어쓰지 않는다.
- 후보 P5와 게임 서버 바이너리는 source commit 및 SHA-256이 기록된 동일 산출물로 설치한다.
- 실제 경기 제어 경로에서 ADB forward = 0.
- 학생 브라우저는 Flip5 student HTTP/WS에 직접 연결한다.
- Windows→S25, S25→Flip5는 각각 별도 인증된 TLS/LAN 경로를 사용한다.
- normal match 중 Supabase 요청 = 0.
- 실제 학생 이름은 권한/명부 매핑을 검증하기 전 사용하지 않는다. 첫 경기는 합성 이름 또는 교사가 승인한 시험 명부를 사용한다.
- TLS pin, board pairing, class scope, token storage 중 하나라도 검증되지 않으면 HOLD.

## 3. 실행 순서와 PASS 조건

### Gate 0 — 빌드·설치 일치
- Codex가 제공한 P5, game host, Native Bridge의 commit SHA와 artifact SHA-256 기록.
- Windows 후보 브리지, S25 P5, Flip5 game host의 버전/boot 확인.
- 운영판이 변경되지 않았음을 확인.

### Gate 1 — 보드 페어링
- S25에서 짧은 수명의 one-time pairing window 생성.
- Windows 후보 보드를 교사 승인으로 페어링.
- 승인된 boardId가 한 학급에만 묶였는지 확인.
- 잘못된 코드, 만료 코드, 폐기된 board token, 다른 학급 요청은 거부.
- Windows Native Bridge의 DPAPI 저장 여부 확인. 브라우저 JS/localStorage/URL/console/log에는 token이 없어야 함.

PASS: Windows에서 ADB forward 없이 S25 control endpoint를 읽고 제어할 수 있으며, 인증 실패가 fail-closed.

### Gate 2 — 한 학급 방 개설과 QR
- 호자보드에서 퍼즐버블 비공개 개인전 생성.
- S25가 Flip5를 P2로 발견/인증하고 실제 runtime capability를 확인.
- P5 durable reservation → setup intent → Flip5 setup receipt → binding 저장 순서를 확인.
- 자기 학급의 entry QR 하나만 발급.
- Pixel과 iPad가 QR로 입장. 학생 명부가 있으면 각 학생이 자기 이름을 선택. 명부가 없으면 이름 입력 규칙을 적용.
- 2명 모두 Flip5의 authoritative roster에 입장한 것을 확인.

PASS: 같은 QR/entry 정책으로 두 학생이 동일 room/session에 들어오고, 두 기기의 student HTTP/WS가 Flip5에 직접 연결.

### Gate 3 — 실제 경기와 전광판
- 두 학생 모두 ready/connected가 확인된 뒤 교사 보드에서 시작.
- 실제 게임 조작이 두 기기에서 작동.
- 호자보드 전광판에서 접속/생존/점수/시간이 실제 host snapshot과 일치.
- 학생 이름은 자기 학급 로컬 명부 revision과 session이 일치할 때만 표시.
- P5 또는 Windows 보드를 일시 중단해도 Flip5 학생 게임 입력/ACK가 계속되는지 확인(별도 짧은 구간).

PASS: 보드가 학생 게임 패킷을 중계하지 않고도 최신 권위 snapshot을 표시.

### Gate 4 — 종료와 결과
- 실제 게임 규칙에 따라 경기 종료.
- Flip5 durable result의 session/game/round/resultId/digest 확인.
- P5가 원본 result bytes/digest를 저장한 뒤 resultAck 수행.
- 동일 result 조회/ACK를 반복해도 결과/정산이 중복 생성되지 않는지 확인.
- 전광판 및 학생 결과 화면의 점수/순위가 원본 결과와 일치.

PASS: 결과가 하나만 저장되고 game result digest와 P5 envelope digest가 별도로 보존됨.

### Gate 5 — 재접속
- Windows 후보 호자보드/브라우저/Native Bridge 재시작.
- 같은 board pairing과 같은 room/session 복원.
- 새로운 방이 자동 생성되지 않음.
- stale snapshot이면 점수·생존을 숨기고 제어를 잠금.
- P5/game host 재시작은 별도 장애 시험으로 수행하며, boot 변경 시 이전 예약을 자동 재배정하지 않음.

PASS: 보드 재시작 후 동일 경기를 복원하거나, 복원할 수 없을 때 상태를 명확히 HOLD 처리. 가짜 결과나 새 방 생성은 금지.

## 4. 필수 관측값

| 측정 | 통과 기준 |
|---|---|
| ADB forward live control | 0 |
| Student WS target | Flip5 직접 |
| Normal match Supabase calls | 0 |
| Board auth | 승인 board/class scope만 허용 |
| TLS | IP SAN + certificate pin 유효 |
| Duplicate setup/start/result | 중복 실행·중복 저장 없음 |
| Result | 원본 digest와 P5 envelope digest 일치/분리 보존 |
| Privacy | 타 학급 이름·학생 ID·token 미노출 |
| Recovery | stale 상태 숨김, 임의 재배정 없음 |

기록에는 commit SHA, artifact SHA-256, 기기 역할, server boot IDs, room/session/reservation IDs(비밀 아닌 값만), 단계별 시각, p50/p95/p99, 오류, CPU/RSS/온도, ADB forward/Supabase 카운트를 남긴다. IP, serial, token, QR secret, 학생 이름은 공개 로그에서 마스킹한다.

## 5. 첫 실험 이후 순서

1. 첫 한 학급 개인전 완주.
2. 같은 반 학급 내 팀전 및 홀수 인원 BOT 정책 검증(Go host capability 구현 후).
3. 두 학급 공개방: 타 학급 알림 → 참가 → 각 학급 자기 QR → 학생 경기.
4. 보드/메인 서버/게임 호스트 각각의 장애 복구.
5. 그 뒤 4개 학급·토너먼트 등 확장 capability.

**실기기 사용 승인**은 CI, artifact hash, TLS/권한, ADB-free control이 확인된 뒤 받는다. 이 문서는 시험 계획이며 아직 실기기 PASS를 의미하지 않는다.
