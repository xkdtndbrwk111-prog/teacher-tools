# HOJA CURRENT — 현재 작업 상태
갱신: 2026-12-18 KST · P4/가정 시험 준비 반영. 정식 배포 HOLD.

현재 상태만 기록한다. [AGENTS](../AGENTS.md) · [통합 지도](HOJA_INTEGRATION_MAP.md) · [HISTORY](HOJA_MULTIGAME_HANDOFF.md) · [12/17 상세 이력 원문](CURRENT_ARCHIVE_20261217.md) · [12/16 보관본](CURRENT_ARCHIVE_20261216.md). 과거 기록의 다음 작업은 현재 지시가 아니다.

## 1. 최신 작업 — APK/USB
- **현 단계: P4 독립 시험 후보 CI 완료, 가정 실기 준비 HOLD.** PO 우선순위: 집 Windows에서 정상 정책·승인 아래 기능 검증 → 학교 V3 정상 보안 관문 → 학교 실제 USB/22인 시험 → 별도 정식 배포 승인. 학교 설치/실행·정식 배포 미승인, 실기 NOT TESTED. QR·다중 서버·클라우드 냉시동/재시작 복구는 후순위.
- 단일 시험 조합: Windows `candidate/windows-kit-p4-20261218` **ddfae72f** ([CI 50239621656](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50239621656), 6/6 success), Android `candidate/p5-review-apk-20261218` **0d82db26** ([CI 50235011044](https://github.com/xkdtndbrwk111-prog/HOJA-CLASSROOM-ANDROID/actions/runs/50235011044), success), P5 **6d8d4ede**, game **6e34cc8**, package `kr.hoja.classroom.usbrelayreviewlab`(별도 시험 ID, CI debug 서명). Windows 키트 먼저 또는 동시에 적용해야 하며 기존 운영 앱/보드 교체 금지.
- P1–P3.1: D1/D3–D8 결함 재현·수정, ADB 지연 기동·재시작, F8 결과 확인 및 F9 명부 연동 실제 P5 공정 시험·UI 하네스 PASS. P4: 단일 브로커 두 리소스, 네이티브 수동 페어링, 별도 provision exe/Python 제거, 패키지 신원 일치·브로커 동일 커밋 재현성 PASS. 런처는 같은 커밋 두 빌드가 46바이트 다름(H14); 시험용으로 기존 CI 산출물 SHA 고정을 권고하되 정식 결정/서명 별도. 물리 ADB·WebView2·22인·실제 Supabase·V3는 미검증.
- **실기 착수 차단 H1:** 승인 ADB 인벤토리 비어 있음. 공식 Platform-Tools 원본·exe·DLL 해시를 검증하고 약관 동의 및 실제 등록은 PO 별도 승인 후 새 후보 CI/해시 고정. 임의 등록/TOFU 금지. H2 DLL·설치 위치, H5 적용 순서, H6 옛 방/운영 사본 점검, H8 런타임 추출, H9 정식 서명/학교 V3, H10 실기, H11 클라우드 복구, H13 ADB 교체, H14 런처 재현성, H15 QR 잔여.
- **집에서 필요한 자료:** [Windows CI artifact 17200669485](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50239621656/artifacts/17200669485) 만료 2027-01-01 15:28 KST; [APK CI artifact 17199516698](https://github.com/xkdtndbrwk111-prog/HOJA-CLASSROOM-ANDROID/actions/runs/50235011044/artifacts/17199516698) 만료 **2026-12-25 14:52 KST**(GitHub artifact metadata 확인). 문서/스크립트는 확보했다는 Claude 보고, 두 ZIP 및 Platform-Tools 다운로드 미확보; 집에서 정상 로그인·원본 해시 검증 필요. 정확한 전체 SHA와 절차는 [가정 인수인계](https://github.com/xkdtndbrwk111-prog/teacher-tools/blob/68e0807178226e6bf5da42fe8155595af45887c7/docs/HOJA_HOME_FIELD_HANDOFF_20261218.md).
- 담당: Claude Code 독립 후보 구현·가정 시험 준비, GPT 기술 감독/문서·승인 관문, 실제 시험 담당은 PO 위임. 다음: 두 원본 artifact 확보/검증 → 공식 ADB 자료 및 H1/H2 승인 → 새 CI 키트 검증 → 가정 실기(2인 연속 경기·재시작·USB 전환/복귀) → 22인 및 학교 승인 단계. 실제 기기 동작/보안 판정 완료로 기록하지 않는다.
- 근거: [P4 통합](https://github.com/xkdtndbrwk111-prog/teacher-tools/blob/68e0807178226e6bf5da42fe8155595af45887c7/docs/HOJA_P4_KIT_INTEGRATION_20261218.md) · [P1–P3 검증 계획](https://github.com/xkdtndbrwk111-prog/teacher-tools/blob/68e0807178226e6bf5da42fe8155595af45887c7/docs/HOJA_BROKER_VALIDATION_PLAN_20261217.md) · [배포 준비](https://github.com/xkdtndbrwk111-prog/teacher-tools/blob/68e0807178226e6bf5da42fe8155595af45887c7/docs/HOJA_BROKER_DEPLOY_PREP_20261218.md) · [계정 인계](https://github.com/xkdtndbrwk111-prog/teacher-tools/blob/68e0807178226e6bf5da42fe8155595af45887c7/docs/HOJA_CLAUDE_HANDOFF_20261218.md) · [12/18 정비 전 상세 CURRENT](https://github.com/xkdtndbrwk111-prog/teacher-tools/blob/db61cdf3d4d6d3fb481432061556ce1804d2a60a/docs/CURRENT.md). [출시 선결 관문](HOJA_BROKER_RELEASE_GATE_20261217.md)의 학교 보안 HOLD 유지.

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
