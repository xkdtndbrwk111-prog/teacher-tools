# HOJA CURRENT — 현재 작업 상태
갱신: 2026-12-17 KST · 문서 간소화. 정식 배포 HOLD.

현재 상태만 기록한다. [AGENTS](../AGENTS.md) · [통합 지도](HOJA_INTEGRATION_MAP.md) · [HISTORY](HOJA_MULTIGAME_HANDOFF.md) · [12/17 상세 이력 원문](CURRENT_ARCHIVE_20261217.md) · [12/16 보관본](CURRENT_ARCHIVE_20261216.md). 과거 기록의 다음 작업은 현재 지시가 아니다.

## 1. 최신 작업 — APK/USB
- GPT 후속 QR P5 등록 후보 `candidate/p5-teacher-qr-20261217` (고정 561c92c 기준) 개발 착수: QR 공개값과 비공개 proof 분리, 기존 승인/claim/저장 재사용, USB 전용 opt-in. 고정 APK/운영판/V3 HOLD 유지.
- GPT QR 표시·스캔 후보: 보드 [c8bb7a3](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/c8bb7a36dcddd3d7004d3577f159fdd689f90a8e) 기존 offline QR vendor 인코딩·native WinForms QR bitmap/만료·취소 UI, [CI 49972399884](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49972399884) Windows/Ubuntu SUCCESS. Android [fc39744](https://github.com/xkdtndbrwk111-prog/HOJA-CLASSROOM-ANDROID/commit/fc39744819d6bc7f9669375569db7a3e9db4c9b8) 별도 teacher scan mode/result, 기존 HJ1 분리, ZXing camera decoder 공유; [CI 49972679525](https://github.com/xkdtndbrwk111-prog/HOJA-CLASSROOM-ANDROID/actions/runs/49972679525) SUCCESS: parser/camera compile PASS, 고정 보드 matrix를 실제 ZXing decoder로 4/8px 및 90도 회전 합성 프레임 decode PASS. 실제 launcher/PoolAdminPanel 연결 및 독립 신뢰 setup/P5 승인 교환 미구현. 기존 HJ1/운영판/고정 APK/V3 HOLD 유지.
- GPT 담당 신규 독립 후보 `candidate/teacher-native-qr-20261217` [5b3fcca](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/5b3fcca79b0aa24c5bd18cf49327b3be96ecba88) (기준 c2ad11c): native QR 일회용 세션 구현, 256-bit nonce/90초 만료/동시 사용 차단, 독립 승인 setup 일치 및 기존 단일 claim 경계 재사용 후보. [CI 49970176590](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49970176590) Windows/Ubuntu SUCCESS, 신규 QR canonical+14 단일 사용 시나리오+32개 동시 제출 시험 PASS, Ubuntu race 및 기존 USB 회귀/native dialog 컴파일 PASS(합성). [세부 계약](https://github.com/xkdtndbrwk111-prog/teacher-tools/blob/5b3fcca79b0aa24c5bd18cf49327b3be96ecba88/tools/teacher-connection-candidate/NATIVE_QR_CANDIDATE.md). 다음: 승인 setup 획득/인증된 scan 교환, native 실제 QR 및 Android 스캔, 연결 모듈 생명주기 통합. QR 표시/스캔/실기 미구현, 기존 브로커·운영판·APK·학교 V3 HOLD 유지. ADB 라이선스·서명·해시 관문 유지.
- **PO 최신 로드맵:** 최신 PO 결정(2026-12-17): 최초 등록은 호자보드 QR을 서버폰 앱에서 스캔하고 대상 확인·승인하는 방식 우선, 기존 8자리 코드는 예비 수단. QR은 일회용·유효기간 제한, 영구 비밀 제외, 기존 신뢰 검증 및 OS RSA 승인 유지. 1단계는 학급당 서버폰 1대(메인+게임), 학생 22명 실제 교실 운영 및 정식 배포 최우선. 기기 ID·보드 ID·학급 ID·기기별 인증을 분리하되 다중 등록 UI·자동 역할 배정·부하 분산은 2단계, 학교 공유 서버풀은 3단계, 학급 간 대전은 4단계로 보류. QR 등록은 신규 구현 대기; 기존 8자리 후보 CI는 그대로 보존. 운영 HOLD 유지.
- 교사 무설정 연결 후보 `candidate/teacher-connection-state-20261217` [c2ad11c](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/c2ad11cb1641ccb182a8593f70cc55cf1c44c01f): 8자리 코드와 신뢰 설정 분리, 잘못된 설정/인증 차단, 불확실한 claim 자동 재전송 금지. [CI 49956576250](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49956576250) Windows/Ubuntu SUCCESS, 신규 17/17, 등록 15/15, Windows 보호 10/10, USB 회귀 및 native dialog 컴파일 PASS. 합성 시험.
- 다음: QR 등록 계약 및 신뢰된 설정 교환 → 기존 인증 재사용 및 native launcher/Android 스캔 연결 → USB·Supabase 공통 등록 → Windows 실제 통합 → 명부·전광판·원장 → 단일폰 22인 실기·발열/절전/복구 → 별도 출시 승인. [후보 CURRENT](https://github.com/xkdtndbrwk111-prog/teacher-tools/blob/candidate/teacher-connection-state-20261217/docs/CURRENT.md).
- V3 격리 HOLD: 동일 소스 재빌드 2회 및 격리 대상 SHA 일치, 검토 범위에서 새 악성 행위 근거 없음(안전/오탐 확정 아님). [감사 CI](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49947340677) · [상세](HOJA_BROKER_V3_FP_REVIEW_20261217.md). PO 결정: 별도 V3 조치 요청 없이 독립 개발 진행, 보안 정책/격리 실행 파일 변경 금지. 학교 설치·페어링·경기·전환·결과 ACK NOT TESTED/HOLD.
- 학교 일반 사용자 ADB 장치 확인, 키트 35/35 및 보충 7/7 무결성 PASS 기록. Python 대체 개발 취소. A11 실제 승인 실패 원인 미확정.
- 학교 실기 후보 Android c9387c4 / P5 561c92c / game 6e34cc8 / Windows e65a10f: Android CI 49823909983 및 Windows CI 49922289438 SUCCESS, APK 17013212097와 Windows 17057071384 독립 CRC/35개 inventory/embedded broker 및 실제 APK SHA 매칭 확인. [학교 실기표](HOJA_USB_SCHOOL_FIELD_20261217.md). 신규 학교 root 및 별도 앱, 승인 후 실기 대기. 운영 변경 없음.
- 이전 Mac 실기: 자동 ON/OFF 및 승인 재연결 PASS; 수정판 실제 Supabase 전환/복귀 5/5 PASS; 89fe3ad 에어하키 경기 중 전환/복귀, 퍼즐버블 relay 종료, G05 중복 방지 PASS. Mac 시험 도구 기준이며 실제 Windows 보드/결과 영속·ACK/원장 및 16KB 기기 미검증. [자동 USB](HOJA_USB_AUTO_MAC_RUN_20261216.md) · [전환](HOJA_USB_RELAY_MAC_RETEST_RESULT_20261216.md) · [경기](HOJA_USB_RELAY_LIVE_GAME_RESULT_20261216.md). 강제 종료 즉시 OFF 보장 불가, 불명확한 재arm 금지.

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
