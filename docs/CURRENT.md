# HOJA CURRENT — 현재 작업 상태
갱신: 2026-12-15 KST. 규칙은 [공통 AGENTS](../AGENTS.md), 구조는 [통합 지도](HOJA_INTEGRATION_MAP.md), 과거 기록은 [HISTORY(기존 인수인계 경로)](HOJA_MULTIGAME_HANDOFF.md). 이 파일은 현재 사실·담당·시험 핀만 유지한다. 사용자가 승인한 제품 규칙을 변경하지 않는다.

## 현재 목표 및 우선순위
1. 학교 승인 환경에서 S25 한 대 USB 단독 통신 입증. 기존 시험 종료/설정 복구 → TCP/TLS → 독립 pin 확인 HTTPS 403 → 별도 정상 승인 인증 → 60초 상태 조회. 게임·Supabase는 별도 게이트 후.
2. USB 성공 후 실제 보드 연동, 두 게임 각각 2인 및 22인, 자동 cloud 전환/복귀·장애·결과/ACK. 한 폰 기본, 두 폰 확장은 후속. 정식 배포 별도 승인.
3. Cloudflare 임시 터널은 학교 정책 차단으로 보류. 자택 Mac 중계 실험 후순위. 운영 데이터 사용 금지.

## 동결 실기기 후보 (바꾸지 않음)
| 구성 | SHA / 근거 |
|---|---|
| Windows 보드 | 673fc4ff79ef61559f60131d08031c7739e16b10 · [ZIP 16755383417](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49297504833/artifacts/16755383417) |
| Android 시험 APK | 6b7d171cf802ecb724a9dc22a20cbf2c66bebccf · kr.hoja.classroom.privrelay2 · [ZIP 16756156521](https://github.com/xkdtndbrwk111-prog/HOJA-CLASSROOM-ANDROID/actions/runs/49295901485/artifacts/16756156521) |
| P5 | fcd803467e164d2397caa89c2c8634755e67171c |
| 게임 호스트 | 6e34cc8b7b66d7ccac8f2731b22993daf4123386 (APK workflow pin) |
원본 해시·서명·설치 PASS: [오전 현장 보고](HOJA_S25_FIELD_INTERIM_20261215.md). 별도 신규 APK나 운영판 게시 승인 없음.

## 현재 담당 / 작업
| 책임자 | 범위 | 상태·근거 |
|---|---|---|
| GPT | 공통 설계·호자보드, USB 진단 후보 | [candidate/usb-probe-simple-20261215](https://github.com/xkdtndbrwk111-prog/teacher-tools/tree/a0e19c8f60a034249601aa2e7ff64ea12e5764a2/tools/usb-probe-simple); 기존 V1 유지, 선택 메모리 인증 도구; 실제 P5 Linux 3회 읽기 PASS. 최초 Windows CI는 P5 Unix syscall 컴파일 실패. Linux 실제 P5와 Windows/Linux 클라이언트 모의 TLS 시험을 분리해 수정, [CI 49432515028](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49432515028) 3/3 PASS. 추가 별도 [메모리 진단 강화 후보](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/0f1d50a07d1c6755eef6a772caa84655a8d80457): 첫/마지막 조회 간 60초(31회), 비밀 코드 echo fallback 차단, 실패/단절·중복 재시도 방지 회귀 시험. [CI 49437471651](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49437471651) 3/3 SUCCESS (Linux 고정 P5 loopback, Windows/Linux 모의 TLS·순수 상태 시험), 기존 V1/후보 및 동결 실기기 키트 유지. 신규 후보는 CI 통과 확인 후 선택 시험만; 실제 USB 미검증. |
| Codex | Windows/실기기 및 원래 인증 파일 문제 | 오전 인증 미성립·기기 정리 미확인. 오후 재연결 후 설정 복구 및 USB V1 우선. 정확한 실패 클라이언트/버전 확인 후 Windows ACL 처리 검증. |
| Claude Code | Android/서버폰 | 연결 코드 팝업 focus 경합 원인 후보. GPT가 별도 브랜치에 [별도 Android UI 후보](https://github.com/xkdtndbrwk111-prog/HOJA-CLASSROOM-ANDROID/commit/9bfd02ddbd05cad6e01d9d959cb615c585ceed4a) 작성(Claude 기존 브랜치 불변), 코드 없는 USB IP/지문 조회·결과 표시 지연/만료 처리, Claude 독립 검토 필요. [일반 CI](https://github.com/xkdtndbrwk111-prog/HOJA-CLASSROOM-ANDROID/actions/runs/49435137687) · [특화 APK CI](https://github.com/xkdtndbrwk111-prog/HOJA-CLASSROOM-ANDROID/actions/runs/49435137539) 2/2 SUCCESS, Java 결과 gate 7/7 PASS. [UI 수정 후보 ZIP 16831476508](https://github.com/xkdtndbrwk111-prog/HOJA-CLASSROOM-ANDROID/actions/runs/49435137539/artifacts/16831476508) 다운로드 후 ZIP SHA256·내부 SHA256SUMS·P5/game 바이너리 해시 일치 확인. CI signer ca3de0b1… (기존 41edfe87…와 다름), 동일 패키지이므로 덮어쓰기 불가. 실제 UI/USB 미검증; 기존 동결 APK 우선. Claude 독립 검토 필요. |
| Gemini / Astra | 독립 검토/승인 지원 | 현 작업에 대한 신규 검토·승인 기록 없음. |
[오후 시험 절차](https://github.com/xkdtndbrwk111-prog/teacher-tools/blob/c6c5d86e138e3edaba4e004e53e28d6264b359e0/tools/usb-probe-simple/AFTERNOON_PREP.md) · [기존 CI 49428951222](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49428951222) · [이슈 #178](https://github.com/xkdtndbrwk111-prog/teacher-tools/issues/178).

## 실제 상태와 차단
- 실기기 S25 ADB 인식·시험 APK 설치·격리 Prepare·두 게임 사용 가능 UI 확인. USB 인증, 실제 경기, 22인, 자동 전환·복귀는 미검증. iPad 원격 페어링은 정책 차단, 수동 참가 미검증. Z플립 부재.
- 우선 복구: 시험 서버 종료 확인, 화면 유지 global 0 / screen_off_timeout 120000ms, 시험 앱 알림 원래 차단, 정확한 tcp:12921 잔존 forward 확인. 이전 시험은 종료 명령 직전 기기 연결 소실로 미복구. Supabase 시험 계정/credential 없음.
- V3 공통 전광판 [승인 디자인](HOJA_COMMON_SCOREBOARD_V3.md). GPT 별도 후보 candidate/scoreboard-v3-workspace-20261215 (동결 보드 673fc4f 기반). 작은 해상도 Hockey 카드 내부 그리드 축소 수정 [c6497cf](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/c6497cf353780d72258bf76a6786cf8b997729af) [CI 49440661719](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49440661719) Node 37/37 + 합성 브라우저 24/24 PASS. [5게임 렌더링 확장 3c329a3](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/3c329a37b25c28343102ed71e963b2697757792a)에 stairs/fish-bread/dance 지표 및 합성 화면 추가. [CI 49440810746](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49440810746) Node 37/37 + 합성 브라우저 60/60 PASS. native adapter supports/개설 권한 변경 없음(Bubble/Hockey 외 dual trial 개설 차단 유지). 실제 WebView2·서버·QR·정식 배포 미검증. 기존 동결 보드/Android/P5/게임 호스트 유지.
- GPT [P5 추가 3게임 명부 시험 후보](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/d84635ca55ad3daea7fb98671a16e8b9aefecbda) (candidate/p5-extra-roster-20261215, fcd8034 기반): frozen P5는 Bubble/Hockey만 명부 허용. stairs/coop live/result/final의 정원 기반 번호 제한을 동결 명부 번호 집합 검증으로 변경, 일반 빌드 admission 차단 유지, 격리 extrarostertrial 태그만 추가. [CI 49441434030](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49441434030) 두 구성 go test/vet 모두 PASS(결번, 동명이인, 타 번호 거부, 협동 점수/순위 금지, race 동점). 별도 [보드 투영 후보](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/17459adb5562ecededc3376d1518350d0d283b3c) (candidate/board-extra-roster-20261215, V3 3c329a3 기반) 명시 opt-in 읽기 전용, 기존 개설 제한 유지, CI [49441533033](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49441533033) 40/40 PASS. 호스트 signed capability·실제 입장/결과 E2E, native broker·보드 명부 선택 및 개설 연결 미완료. 동결 P5/호스트/APK/보드 불변.
- GPT 격리 [추가 3게임 호스트 명부 후보](https://github.com/xkdtndbrwk111-prog/hoja-minigames/commit/6ee4d7697c8afc61d4555c4ca743c7ab1877a317) (candidate/extra-linked-host-20261215, frozen 6e34cc8 기반). 기존 공통 AdmissionRoster 재사용, extrarostertrial 빌드에서만 linkedRoster capability 및 linked setup 허용. 실제 Go/JS 호스트 TLS 서명 제어·학생 HTTP/WS·결번/동명이인·재접속·가속 경기 시간·영속 result/ACK 시험 작성, [CI 49442013894](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/49442013894) 일반 빌드 4/4 linked 거부 및 격리 빌드 4/4 lifecycle PASS. 운영/동결 호스트·APK 변경 없음. P5 결합 E2E 및 native broker/개설 연결 별도.
- GPT [P5+호스트 실프로세스 E2E 후보](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/0f6e95f26f57dc4bc5bba3bd9b6aa1ce9709e760) (candidate/p5-extra-linked-e2e-20261215, P5 d84635c/host 6ee4d76 핀): 4개 조합(계단2/붕어빵2·4/댄스2) 별도 프로세스, 실제 경기 시간, 인증 보드 개설/명부/입장/WS input/재접속/결과 ACK/P5 재시작 복원 시험. [CI 49442173168](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49442173168) 4/4 PASS (실시간 경기 및 복원). 실제 물리 기기/정식 호자보드/배포 미검증; native broker/개설 권한 연결 미완료.
- GPT [추가 3게임 연속 경기 호스트 후보](https://github.com/xkdtndbrwk111-prog/hoja-minigames/commit/ae4e131692ad07ec48a200c3572651b85fb6491c) (candidate/extra-linked-rearm-20261215, host 6ee4d76 기반): extrarostertrial 및 명시 reusable 옵션에서만 기존 ACK-gated rearm을 확장. 이전 세션/입장권/피어/명부 초기화, 영속 결과 보존, 미ACK·재사용 비활성·퇴역 예약 거부. [CI 49442634230](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/49442634230) 진행 중; 4조합 각 두 경기 가속 시험. 실제 P5 연속 경기, 보드 브리지, 물리 기기 미검증.
- Windows CI 실패는 Android/Linux 대상 P5의 syscall.Getrusage/RUSAGE_SELF/Utime/Stime 미지원에 따른 빌드 실패, USB 자체 실패 아님. 기존 Windows 인증 파일 오류와 별개. 수정한 CI 3/3 PASS(실제 P5 Linux 1/1, 모의 TLS 클라이언트 Windows/Linux 2/2). Windows 시험은 모의 서버에 대한 클라이언트 검증이며 실제 P5/USB/학교망 증거가 아니다.

## 갱신 방법
현재 항목은 새 정보로 교체하고 작업 기록·SHA·증거는 날짜별 이력에 추가한다. 변경/시험/배포를 구분. 한 책임자/별도 후보, lease 확인. 상세 문서는 이동하지 않고 링크 유지.
