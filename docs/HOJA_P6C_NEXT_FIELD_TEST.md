# Codex 작업 지시서 — P6-C 후속 서버폰 실전 연동 준비
작성·개정: 2026-12-13 / Windows Codex 직접 연결 구성 (최신 사용자 지시) / PO 목표: 호자보드 76 + 퍼즐버블 + 서버폰 실전 통합 시험.
이 작업은 서버·통신·현장 시험 담당이다. GPT의 호자보드 UI 및 퍼즐버블 개선과 병렬 진행한다. 운영 배포 금지.

## 0. 필독 및 작업 기준
- [AGENTS.md](../AGENTS.md), [통합 개발 지도](HOJA_INTEGRATION_MAP.md), [최신 인수인계](HOJA_MULTIGAME_HANDOFF.md), [방/경기/결과 계약](../preview/multigame76-review/MATCH_RESULTS_CONTRACT.md).
- [P6-C Notion](https://app.notion.com/p/434db6acf1ea8140bb41dd90088d7db4), [통합 계획](https://app.notion.com/p/433db6acf1ea81bd9bfbc8d0b4d0f985) 51~62, 69~75절. 최신 PO 결정(직접 통신 우선)이 이전 클라우드 중계 전제보다 우선.
- [P6-C 원본 보고서](https://github.com/xkdtndbrwk111-prog/teacher-tools/blob/66490c5121a306a4abe29f462d33ef38009839dd/tools/serverpool-p6-field/P6C_RESULTS.md). S25/Flip5 실제 경기 성공, P5 물리 연결과 교사 화면 종료/복원 미실시. 이미 통과한 단독 경기/음향을 처음부터 반복하지 않는다.
- 기존 [Windows 전광판 시험 키트](https://github.com/xkdtndbrwk111-prog/teacher-tools/blob/candidate/p6-display-board-20261212/tools/multigame-board/FIELD_KIT_README.md)를 활용한다. 이 키트는 실제 archive dashboard+native bridge+Edge 격리 fixture이며 설치된 운영 WebView2가 아니다. 현재 controller는 단일 개인전·단일 회차 범위이고 관리 명령에 ADB loopback 경로가 남아 있다. 이를 실제 직접 LAN 통합 PASS로 해석하지 않는다.

## 1. 현장 장비 / 통신 경계 — Windows Codex 직접 제어
사용자 최신 설명: Windows PC에 Codex 설치, iPad와 스마트폰 3대 연결. 이전 Mac→Windows SSH 원격 디버그 구성은 이번 시험의 필수 조건이 아니다. 실제 모델·USB 인식·역할은 inventory에서 먼저 확인한다.

| 장비 | 시험 역할 (기존 장비 기준 제안) | 디버그 |
|---|---|---|
| Windows PC + Codex | 전체 시험 제어, 격리 호자보드/전광판 | 로컬 PowerShell, ADB, interactive desktop |
| Galaxy S25 | 메인 서버폰 우선 | Windows USB ADB |
| Galaxy Z Flip5 | 퍼즐버블 게임 서버폰 우선 | Windows USB ADB |
| Pixel 1 | 실제 학생 Chrome | Windows USB ADB |
| iPad (기존 Pro 11 우선, 모델 실측) | 실제 학생 Safari | Windows USB 인식/신뢰 확인, 실제 터치·화면 확인 |
| Mac | 필수 아님 | iPad 자동화가 꼭 필요할 때만 별도 합의 후 보조 |

- Windows에서 `adb devices -l` 및 장치별 `adb -s <serial> shell getprop ro.product.model`로 Android 3대 식별. 복수 장치이므로 모든 ADB 명령은 대상 명시. USB 디버깅 미승인·화면 잠금은 사용자 확인이 필요할 때만 요청. 설치된 앱/데이터 보존.
- iPad USB 인식과 Safari 자동 조작은 별개다. Windows에서 기존 승인된 도구로 가능한 범위를 확인하되 macOS의 Safari WebDriver/Web Inspector가 그대로 동작한다고 가정하지 않는다. 자동화가 불가능하면 QR 스캔·Safari 입장·발사는 사용자 수동 조작으로 진행하고 Windows Codex가 서버 로그/입력 ACK/결과를 수집한다. iPad 수동 조작은 실제 실기기 시험으로 인정하되 자동화 성공으로 기록하지 않는다. iPad 때문에 전체 시험을 중단하거나 Mac SSH 복구에 시간을 쓰지 않는다.
- 정상 데이터 경로: Windows 호자보드 ↔ S25 메인 서버폰 (실제 사설 LAN) ↔ Flip5 게임 서버폰 (실제 Wi-Fi); Pixel/iPad ↔ Flip5 직접 HTTP/WS. 메인 서버는 학생 입력/물리 루프를 중계하지 않는다. 역할 변경은 실제 inventory 및 호환성 확인 후 기록한다.
- USB/ADB는 설치·실행·로그·자동 조작·장애 주입용. 정상 제어/전광판/학생 트래픽을 ADB forward/reverse, USB 테더링·터널 또는 PC 임시 중계 프로세스로 대체하지 않는다. PC가 호자보드를 실행하는 것과 서버를 대신하는 것을 구분한다.
- 정상 흐름의 게임 관련 Supabase 메시지 0건 목표. 격리 fixture에서 해당 transport를 비활성/계측한다. 기존 운영 호자1.5 v1 및 비상 예비 경로 삭제 금지. 자동 fallback 정책은 미확정, 임의 활성화하지 않는다.
- 실제 사설 LAN 접근 가능 여부, 격리/방화벽을 확인. 운영 관리자/loopback/원장 API 무단 노출, 인증 우회, 방화벽 정책 변경 금지. 별도 인증된 LAN 제어 및 읽기 전용 display 경로. 사설 주소·키·토큰·실명·기기 시리얼은 공개 결과에서 가린다.

## 2. 정확한 시험 핀과 병렬 작업
- 기존 P6-C 단독 경기 기준: hoja-minigames 71b1a4c1c515f8c4533a8010c8e52a52f46d8b89, [CI 48978690137](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/48978690137), artifact 16619176018. 보고서에 있는 체크섬으로 검증.
- 전체 전광판 키트 README 기준: game 3f40bc4ca22d24b7d91563d71f13a10621f71373의 해당 성공 CI artifact, P5 a3a41ee8 [artifact 16619749395](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/48982931870/artifacts/16619749395). 키트와 정확한 SOURCE_PINS/해시/호환성을 다시 확인하고, 다른 세대 핀을 임의 혼용하지 않는다. 확인 못 한 artifact는 BLOCKED로 기록. 기존 검증된 조합을 재사용하거나 별도 후보로 빌드.
- 호자보드 76 UI 개발 후보: https://github.com/xkdtndbrwk111-prog/teacher-tools/tree/candidate/multigame-76-roster-20261213 (최신 head 재확인). HTML 검토판은 가상 데이터로 동작하며 실제 학생 서버 클라이언트가 아님. 운영 75는 퍼즐버블 비활성. 실전 시험은 격리 기존 호자보드 fixture + 실제 게임 host 기준으로 먼저 진행.
- 최신 퍼즐버블 팀전 엔진 기준 3575669734caf8334867a2044694f2e1b142c10d의 [CI 49068170836](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/49068170836) 7/7 성공. HUD/VFX/고해상도 후속 c20c82e56f922b11ee93554592b86e5fcb691a64의 [CI 49071434631](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/49071434631)은 개정 시 queued. 실행 전 상태와 artifact 해시 재확인. 신규 후보는 호환성 확인 후 별도 단계에서 사용하고, 통신 기초 시험은 기존 검증 핀으로 바로 시작한다. Go host team 개설 capability는 아직 미연결. CI 성공만으로 실기기 팀전 완료로 간주하지 않는다.
- Codex는 P6 전용 후보/시험 도구/서버 어댑터에만 변경. 최신 원격 branch/SHA 확인. GPT의 보드 UI, game HUD/VFX/음원/물리, main/stable, 운영 APK/서명 콘텐츠는 수정하지 않는다. 학생 정본에 필요한 API 변경은 계약·patch 제안으로 인계.

## 3. 단계별 시험 및 합격 기준
### A. Windows 로컬 장치 인식 및 학생 2단말 시험
1. Windows Codex에서 로컬 ADB 3대 모델/serial 확인, iPad USB 연결/신뢰 및 Safari 실행 가능 확인. Mac SSH 불필요. 기존 앱/설정/데이터를 보존하고 시험 전용 프로세스만 실행.
2. Windows→S25, S25→Flip5, 두 학생→Flip5 실제 LAN reachability 및 인증. HTTP RTT와 실제 입력 ACK는 따로 기록.
3. Pixel Chrome과 iPad Safari에서 같은 실제 퍼즐버블에 입장. Pixel은 Windows ADB로 자동 조작, iPad는 검증된 자동화 가능 시 사용하고 불가 시 사용자 수동 조작과 서버 ACK/로그 수집. 두 단말의 입력이 겹치는 실제 경기 구간 확보. 한 단말 실패 시 가능한 단말로 나머지 시험 진행, 제한을 명시. 실제 수동/자동화/합성 클라이언트 결과 구분.
### B. 기존 Windows 전체 체인 재사용
4. 검증된 P5/game/field kit 조합, 합성 명부(결번 3/7/9 등), 별도 임시 프로필 사용. 멀티게임 개설→실제 서버 배정→QR→두 기기 입장→교사 시작→전광판→완료 결과까지 기존 체인 시험. ADB 관리 포워딩이 남은 경우 BASELINE PASS로만 분류.
5. 메인폰이 게임폰의 실제 HMAC 예약/세션을 확인하고 독립적으로 상태/결과 수집. Windows controller가 종료되어도 게임 및 메인 집계 지속 여부 확인. 기존 direct display TLS pin/읽기 전용 권한 재사용, 인증 실패/갱신 지연 시 stale 숨김. 실제 board display가 ADB forward에 의존하지 않는지 확인.
### C. 정상 운영 목표 — 직접 LAN 제어 연결
6. 기존 API를 먼저 조사. 메인폰이 인증된 보드에 discovery/pairing, room list/open/join, class invitation/roster, ready/start/status, display snapshot/events, result/ACK를 제공하도록 최소 후보 또는 어댑터 계약을 마련한다. 기존 endpoint가 있다면 재사용. 관리자용 loopback API를 그대로 LAN에 노출하지 말 것. 변경 권한이 없는 상대 repo는 계약/fixture로 인계.
7. 보드의 정상 제어·전광판 데이터가 직접 LAN을 통과하는지 검증. USB/SSH는 디버그만. 실제 호자보드 UI가 미지원하면 별도 인증 시험 클라이언트 사용 후 'API PASS / 실제 보드 미연결' 명시. 기존 fixture ADB 경로와 새로운 직접 통신 증거 분리.
### D. 공개방/전용방 계약
8. 한 Windows PC에서 분리된 합성 교사 A/B 세션으로 알림/방 목록/권한 검증(실제 두 보드가 아님을 표시). 전용방은 B에게 검색/알림/참가 노출 없음. 공개방은 B가 알림을 받고 선택 참가, 각 학급 고유 QR, 같은 번호(예: 7번)가 반별로 독립, 중복 학급 가입 idempotent, 타 반 토큰 거부. 게임 시작 후 신규 학급/좌석 입장 거부, 기존 자격 재접속 유지.
9. 팀전은 classId와 teamId 분리, 21명=11 대 10+서버 봇 계약. GPT 팀 판정/봇 AI 후보는 구현 및 이전 CI 통과했으나 실제 Go host/메인 서버 team capability 미지원이면 실기기 팀 시험은 BLOCKED; 임의 가짜 봇 플레이나 결과 생성 금지. 3~5개 학급 UI 검토와 실제 서버 수용 능력 구분.
### E. 장애 및 정산
10. 경기 중 학생 새로고침/같은 QR 재접속(같은 브라우저 유효 자격) 후 같은 참가 ID/점수/시간. 타 기기 좌석 탈취 금지.
11. 경기 중 보드/제어기 종료 후 실제 두 학생 입력 ACK·타이머 지속. 보드 재실행 시 같은 room/session과 최신 전광판 복원, 자동 새 경기 생성 금지. 메인 프로세스 종료 시험은 별도 수행: 게임폰 독립 진행, 메인 복원/재인증/결과 회수. 게임폰 자체 장애 인계는 현재 별도 미검증이며 성공으로 간주 금지.
12. 경기 완료 결과의 영속 ID/digest 및 재조회, ACK 유실/재시도 시 중복 정산 없음. 격리 시험 원장만 사용. 무료 입장, 상품 기본 미지급. 기존 시험 PIN/선택적 지급 검증은 fixture에서만. 실제 학생 코인 변경 금지.
13. 정상 경기의 game transport Supabase 0건 확인(계측 범위/로그 명시). 예비 경로는 보존하고 이번 시험에서 자동 fallback 추가하지 않는다.

## 4. 인계 산출물
- 실제 실행한 repo/branch/commit, kit/artifact/SHA, 장비 역할/OS/browser, 제어 경로와 게임 데이터 경로 구분.
- 단계별 PASS/PARTIAL/FAIL/BLOCKED, 실제와 합성 참가자 수, 입력 ACK p50/p95/max/표본, CPU/RSS/발열(가능한 경우), frame callback과 표시 FPS 구분, 송수신 바이트 및 재접속/복원 기록, sanitized 스크린샷/로그.
- GPT가 호자보드에 연결할 실제 API 계약: endpoint/transport/auth, request/response JSON 예시, roomId/classId/teamId/playerId/session/round/revision/eventId, 권한·오류·중복/재시도 규칙, 전광판 주기·stale 처리, 결과/ACK. 실제 지원/제안/미지원 명확히 구별. 정상 LAN 경로와 비상 transport 분리.
- 최종 통합용 재현 절차(실행 순서, 버전 핀, 필요한 private 설정의 키 이름만), 현장 제한/다음 작업. P6-C Notion 및 GitHub 보고서를 최신화하고, docs/HOJA_MULTIGAME_HANDOFF.md 변경은 현재 내용을 읽어 담당 섹션만 충돌 없이 갱신.
- 사용자 데이터/프로세스/화면 설정 복원, 임시 키/파일/포워딩 정리. 실제 장치 접근 실패는 부분 완료 및 원인 보고. 임의 운영 설치/배포 없음.

## 완료 정의
1차: Windows Codex 단독 제어, 실제 두 서버폰+Pixel/iPad(수동 허용)+격리 보드로 전체 경기 및 직접 전광판/복원 결과 확보.
2차: 인증된 직접 LAN 제어 계약과 공개/전용방 권한 검증. 미지원 기능을 완료로 표시하지 않는다.
최종 실전 통합은 GPT의 76 보드 및 최신 퍼즐버블 정본이 준비된 뒤 같은 하드웨어로 진행. 그 전까지는 현재 핀으로 통신을 검증하고 새 UI/게임 작업과 충돌하지 않는다.
