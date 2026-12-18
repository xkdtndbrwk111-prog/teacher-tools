# HOJA CURRENT — 현재 작업 상태
갱신: 2026-12-18 KST · 가정 실기 1차 결과 반영. 정식 배포 HOLD.

현재 상태만 기록한다. [AGENTS](../AGENTS.md) · [통합 지도](HOJA_INTEGRATION_MAP.md) · [HISTORY](HOJA_MULTIGAME_HANDOFF.md) · [12/17 상세 이력 원문](CURRENT_ARCHIVE_20261217.md) · [12/16 보관본](CURRENT_ARCHIVE_20261216.md). 과거 기록의 다음 작업은 현재 지시가 아니다.

## 1. 최신 작업 — APK/USB
- **현 단계: 가정 실기 1차 완료(2026-12-18), 정식 배포 HOLD.** [실기 결과](HOJA_HOME_FIELD_RESULT_20261218.md) · [아티팩트 해시 대조](HOJA_HOME_ARTIFACT_VERIFY_20261218.md). PASS: H1 등록 키트, 시험 APK 설치, 네이티브 최초 페어링, 휴대폰 가져오기, USB 인증 연결, 퍼즐버블·에어하키 실기기 2인 경기(결과 저장·교사 확인·다음 경기), USB 분리 후 재연결. FAIL: 분리 시 USB 디버깅 자동 OFF(시험 APK에 `WRITE_SECURE_SETTINGS` 미부여). HOLD: Supabase 전환·복귀(같은 학급에 두 번째 보드 재등록 불가). NOT TESTED: 22인, 학교 V3, 클라우드 복구(H11).
- 시험 조합: Windows `candidate/windows-kit-p5-adb-20261218` **89413642**(H1: platform-tools 37.0.3 `adb.exe` 승인, [CI 50272477163](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50272477163) 6/6), Android `candidate/p5-review-apk-20261218` **0d82db26**, P5 **6d8d4ede**, package `kr.hoja.classroom.usbrelayreviewlab`. 기존 운영 앱/보드/데이터 미변경.
- 수정 후보: `candidate/windows-kit-p5-fix-20261218` **fe842afa** — 정상 종료 후 실행 표시 파일 정리, "예상 인원" 필수 안내(오인 문구 "엔진 연결 준비 중" 제거). CI 진행 결과는 HISTORY 참조. main 미병합.
- 원인 분석(코드 근거, 실기 미검증): P5는 학급당 보드 1대이고 승인 시 다른 보드 ID를 거절(A11-P01)하며, 폰 앱에는 기존 보드 해제 기능이 없다. 보드 페어링의 모든 실패가 `PROFILE_OPEN` 하나로 표시된다. 다음 수정: 기존 오류를 교사용 행동 안내로 구분 표시, P5 기존 revoke를 재사용한 "보드 교체" 흐름, 시험 APK 권한 처리.
- **다음 단계(PO 2026-12-18, 사용자 편의성 우선):** 시험용 기술 창 반복 검증을 멈추고 교사용 제품 형태를 구현·시험한다. 판정 기준은 "일반 교사가 기술 지식 없이 사용 가능한가"([AGENTS](../AGENTS.md)). 병렬 작업 — (W) Windows 보드: 8자리 코드만 입력하는 최초 등록(USB 경로로 P5에 직접 요청, P5 `board_fenced_usb.go`가 이미 pair/request·claim 제공 → IP·지문 입력 제거), ADB 위치 자동, 학급·명부는 기존 보드 설정 재사용, 실패 원인별 교사용 안내, 기술 설정·로그는 관리자 진단 메뉴, 정상 종료·재시작 자동화, 회귀시험. (A) Android·P5: 기존 revoke 재사용 "보드 교체", 평상시 "USB 연결 + 교실 서버 시작"만 남긴 화면, 페어링 오류 구분, 자동 OFF 상태 문구 정정. 결정 대기: Supabase 인증정보 자동 발급 방식(현재 수동 스크립트·비밀번호), 자동 OFF용 권한 1회 자동 부여(기존 시험 카드가 금지).
- **PO 승인(2026-12-18):** 최초 등록 시 교사 승인 아래 보드가 시험 앱에 `WRITE_SECURE_SETTINGS`를 1회 자동 부여(기존 자동 ON/OFF 재사용), Supabase 인증정보 자동 발급·갱신(관리자 키 클라이언트 미내장, 학급별 분리 유지, 유료 서버 없음), 예상 인원 명부 자동 연동, 교사용 보드 교체 확인 화면. 진행: Windows 보드 UX · Android/P5 UX · 중계 인증 자동 발급 세 작업 병렬, 결과 미검증. 통합 후보 완료 후 [신규 교사 실기 합격 기준](HOJA_TEACHER_FIELD_ACCEPTANCE_20261218.md)으로 사전 설정 없는 환경에서 처음부터 실기, 이후 학교 V3·22인 실경기.
- 남은 HOLD: H2, H5, H6, H8, H9, H10(22인·학교), H11, H13, H14, H15, Supabase 전환·복귀. Supabase Auth JWT 만료는 시험 중 900초로 낮췄고 변경 전 값이 기록되지 않아 복구 HOLD(PO가 대시보드에서 확인·복구).
- 담당: Claude Code 독립 후보 구현·가정 시험, GPT 기술 감독/승인 관문, 실제 시험 PO. 근거: [P4 통합](HOJA_P4_KIT_INTEGRATION_20261218.md) · [가정 인수인계](HOJA_HOME_FIELD_HANDOFF_20261218.md) · [출시 선결 관문](HOJA_BROKER_RELEASE_GATE_20261217.md).

## 2. 최신 작업 — 게임센터
**2026-12-17 10:38 KST — 선택 엔진 생명주기 15/15 PASS + 세 모드 복구 장부 후보 PASS:** [49951643980](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/49951643980) `c47eb9ed45e109327bf635483679fd8a1922bec0` (기준 `e3b0d0a` 보존). Same registered browser 5종×paid/zero/lost-charge, 0 pre-consent iframe, selected inert one before requestStart, 1 committed mount, 0 after end, exact request paths only, durable settlement/balance, forced selected HTTP load failure no charge then same consent retry; Go race PASS 79.61s, backend/canonical diff clean. Local/CI selected preparation guards hidden/disconnect/disposal, stale input, ambiguous charge. Separate [49952198659](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/49952198659) `6d5e1ec67dedd2d5005eaefd84701f5bb596f61c`: actual Chromium Web Locks, three-mode scoped recovery projection, no executable effects/credentials, exact synthetic mode-correct receipts reloaded, concurrent writer/cross-scope/legacy migration blocked; not wired to API yet. Next: one owner + actual registered solo and P5 scoped friends/teacher HTTPS composition, authenticated non-secret namespace/migration, outcome verifier, physical board ledger/22-device field/release. Selected failure retry feedback UI remains to refine. No production game/APK/USB/Supabase/data/frozen pin changes; production HOLD.
- 이전 통합 검증: [종합 CI 49821679678](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/49821679678) 10개 독립 job+gate PASS. 개인전 5종, 친구/교사 브라우저, 학교 native Bubble/Hockey 및 계약 시험. 실제 운영 원장 아님.
- 백엔드 후보: 학생 등록·인증, 방/정책, scoped admission, 영속 차감/정산/환불·ACK, 교사 무료 경기 및 장애 복구의 격리 시험 근거는 [상세 이력 §4](CURRENT_ARCHIVE_20261217.md#4-게임센터--인수한-백엔드-후보). 독립 후보를 하나의 운영판으로 간주하지 않는다.
- 다음: 단일 실행 owner와 3모드 recovery journal을 실제 등록 solo/P5 friends/teacher HTTPS API에 연결, 인증 scope·outcome 검증, 실제 보드 원장 및 학교 실기. 운영 grant 0, 운영 활성화 금지.

## 3. 담당 및 공통 계약
- 게임센터 담당: 학생 UI/PhoneClient/등록/방/교사 경기/게임 엔진 및 게임센터 전용 백엔드 후보·격리 시험.
- APK/USB 담당: 실제 Android APK, USB 자동 연결/복구, Supabase 전환/복귀, 서버풀, 실제 보드 원장/authority, 실기 및 배포 준비. Codex/Claude 등은 사용자 위임 범위에서 작업.
- 접점은 학생용 서버폰 API와 보드 원장 통신 계약만. 학생 클라이언트는 승인된 서버폰과만 통신. 운영 원장/USB/Supabase 직접 접근 금지. [API V0.1](HOJA_GAME_CENTER_PHONE_API_V01.md) · [이중 경로](HOJA_DUAL_TRANSPORT_CANDIDATE.md).
- 실행권과 준비 분리, 학생/학급/방/attempt/host/boot/epoch 검증, 미확정 거래 재차감 금지. 실제 보드 명부·정책·receipt·원장/rollback 계약 및 개인정보 중계는 별도 승인.

## 4. 출시 관문
- 서버폰 한 대 기본, 22인 물리 기기 시험 필수. USB 우선 → 승인된 Supabase 최소 중계 → 동일 identity USB 복귀. 전환 중 쓰기 fence 및 미확정 재전송 금지.
- 5게임 합성 전광판/순차 경기/110 seat admissions CI PASS 기록, 실제 S25 발열·지속 부하·22인 실기 미검증. [전광판 규격](HOJA_COMMON_SCOREBOARD_V3.md) · [부하 CI](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49463795221).
- 기존 동결 Windows/Android/P5/game 핀은 변경하지 않음. 정확한 과거 핀 및 키트는 [상세 이력 §6](CURRENT_ARCHIVE_20261217.md#6-apkusb호자보드--별도-대화-인계-상태) 참조. 실제 학교 Windows 통합, 실제 원장, 서명·rollback·정책 검증 후 별도 출시 승인.
- Cloudflare 임시 터널 학교 정책 차단, Mac 대체 중계 후순위.

## 5. 기록 규칙
CURRENT는 담당별 최신 상태를 교체하는 문서이며 일지를 누적하지 않는다. 상세 시험·실패·SHA·artifact는 HISTORY/날짜별 보관본에 기록. CI/실기/배포를 구분하고 동시 편집 시 최신 blob 확인. 운영 코드·데이터·동결 핀은 별도 승인 없이 변경하지 않는다.
