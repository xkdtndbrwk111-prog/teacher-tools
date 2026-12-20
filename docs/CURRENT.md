# HOJA CURRENT — 현재 작업 상태
갱신: 2026-12-20 23시 KST · 통합 후보 bdd60226(APK 31358303 고정) 학교 실기용 준비, 가정 5차 실기·재시험 PASS. 정식 배포 HOLD.

현재 상태만 기록한다. [AGENTS](../AGENTS.md) · [통합 지도](HOJA_INTEGRATION_MAP.md) · [HISTORY](HOJA_MULTIGAME_HANDOFF.md) · [12/17 상세 이력 원문](CURRENT_ARCHIVE_20261217.md) · [12/16 보관본](CURRENT_ARCHIVE_20261216.md). 과거 기록의 다음 작업은 현재 지시가 아니다.

## 1. 최신 작업 — APK/USB
- **현 단계(2026-12-20 밤 KST): 가정 실기 완료, 12/21 오전 학교 실기 예정.** 학교 실기 대상: 통합 `bdd60226` 키트 + APK `31358303`(서명 변경 → 기존 시험 앱 삭제·USB 자동 재등록). 학교 시작 시 Supabase 시험 발급 ON, 종료 시 OFF. 학교 정책에 따른 V3 검사·실기(실행/정식 배포 별도 승인). 격리 시 중단·정확한 파일/해시/탐지명/시간 보존·안랩 공식 오진 분석 요청 검토. 탐지 우회 목적 코드 변경 금지. 학급당 서버폰 1대·22명 실운용 최우선, 서버풀 확장은 후순위.
- **확정된 가정 실기 기준선(12/18):** [실기 결과](HOJA_HOME_FIELD_RESULT_20261218.md) · [아티팩트 해시 대조](HOJA_HOME_ARTIFACT_VERIFY_20261218.md). Windows `candidate/windows-kit-p5-adb-20261218` **89413642**, [CI 50272477163](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50272477163) 6/6, Android **0d82db26**/P5 **6d8d4ede**. 최초 페어링·USB 인증·퍼즐버블/에어하키 2인 경기·결과 저장/교사 확인·USB 재연결 PASS. 자동 OFF FAIL(권한 미부여), Supabase 전환·복귀 HOLD(재등록 실패), 22인/학교 V3 미시험. 종료 표시 파일 및 예상 인원 안내 수정 후보 **fe842afa** 유지.
- **독립 교사 UX/중계 후보(Claude 보고 핀, GPT가 12/19 GitHub Actions 7건/21개 job SUCCESS 직접 확인):**
  | 범위 | 후보 브랜치 @ 커밋 | CI |
  |---|---|---|
  | Windows UX | `candidate/windows-board-ux-20261218` @ **11ba5e0a** | [50410319751](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50410319751) |
  | P5 보드 교체 | `candidate/p5-board-replace-20261218` @ **ef1932b4** (코드 **9a7f06a2**) | [50409661182](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50409661182), [50411878883](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50411878883) |
  | Android UX | `candidate/apk-teacher-ux-20261218` @ **d5f1ddbc** (P5 **9a7f06a2**) | [50411029000](https://github.com/xkdtndbrwk111-prog/HOJA-CLASSROOM-ANDROID/actions/runs/50411029000), [50411028963](https://github.com/xkdtndbrwk111-prog/HOJA-CLASSROOM-ANDROID/actions/runs/50411028963) |
  | 중계 인증 보드/서버 | `candidate/relay-auto-issue-20261218` @ **0c2ff730** | [50410367674](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50410367674) |
  | 중계 인증 P5 | `candidate/relay-auto-issue-p5-20261218` @ **81321bec** | [50409834345](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50409834345) |
- **구현 보고(독립 후보, 실기 미검증):** 8자리 코드 + 폰 승인, ADB 위치/학급·명부/예상 인원 자동 처리, 오류 행동 안내·관리자 진단 분리, 최초 승인 후 전용 시험 앱 USB 자동 ON/OFF 권한 1회 부여, 이전 보드 교체 확인 및 미정산 경기 보호. 중계 인증 자동 발급/시간당·시작 시 갱신(60일 미사용 만료), 클라이언트 관리자 키 없음. 새 시험 스키마/함수 배포·발급 OFF는 Claude 보고(실제 DB 독립 검증 아님).
- **다음 통합(Claude Code 담당, 독립 브랜치):** 5개 후보 병합, Windows 페어링과 발급 함수 연결, 두 P5 후보 충돌 검토(`board_fenced_usb.go`), 통합 P5 APK 재내장·Windows 키트 정확한 핀/해시 고정. 등록 신뢰 관계 정상일 때 토큰 만료/분실 복구 설계·검증, 명시 해제·회수 자동 복구 금지. 인터넷 장애는 USB 경로와 분리. 명령·원장·학급 인증 및 중복 방지 유지. 통합 착수/완료는 아직 독립 확인 없음.
- **통합 후보(12/20 밤):** teacher-tools `candidate/teacher-integration-20261219` **bdd60226** (CI 50635546268·50635546365 성공, 키트 50635546387 확인 중). 보드: adb-key `a383068f`, USB 자동 등록·ADB 확인 신호·`-s` 시리얼 지정·B1/B2 재시작 수정 `6594e9d4`, 화면 문구 수정 `7af2c7ca`. APK 고정 **31358303**(브랜치 `candidate/apk-usb-cleanup-20261220`, run 50634973716, artifact 17369881836, apkSha256 `697c6179…04e4`, P5 `bc6bf3b5`) = `c3d57d84`(USB 자동 관리 소유권에서 Wi-Fi 제외·서버 실행 중 자동 재시작) + 디버깅 잔존 정리(앱 열기·부팅 시, 케이블 분리 확인 후 OFF만, 서버 시작 안 함) + 배터리 사용 제한 해제 안내(1회, 거절 시 하루 기억). 시험 빌드는 매번 서명 키가 바뀌어 덮어 설치 불가(제품은 고정 키). 보류: fix4 `571e117`의 ReplugArm.fuse·배터리 신호, 신호 기록 빌드 `7104729`. 키트에 adb 미포함(제품 결함). 12/19 이전 기록: [통합 기록](HOJA_TEACHER_INTEGRATION_20261219.md).
- **후속 로드맵(2026-12-20, 착수 HOLD):** [학교 내 반 대항전·서버풀 시나리오](HOJA_FUTURE_MULTICLASS_SCENARIO.md) — 22인 단일폰 실운용 및 정상 보안/출시 관문 우선 → 복수폰·학교 서버풀 → 2개 반 40~44명 → 5개 반 100명. 게임별 분산/교실 간 네트워크·용량 미검증, 후속 구현은 별도 승인 전 금지.
- **5차 실기(12/20, 집 PC·시험 APK):** PASS — USB 자동 등록(보드 알림 → 등록하기 → 휴대폰 승인, 약 20초), 실기기 ADB 확인 신호 수신, 뽑기 → Supabase(6초), 다시 꽂기 → 디버깅 자동 ON 1회·USB 복귀(2초), 빠른 반복(1초 미만 5회, 3초 간격) 후 정상 복귀·자동 켜기 멈춤 없음, 다른 폴더의 승인 adb 실행 중 시작. 아침 4차 키트 재시작 FAIL(B1 adb 잔존 시 PROFILE_OPEN, B2 나중에 꽂으면 미연결) → 수정 후 PASS. 휴대폰 Supabase 토큰 밤새 10분 간격 갱신·실패 0. 12시간 미사용 후 재연결·인증 갱신·Supabase 전환 PASS(22:08). 같은 밤 재연결 시 자동 ON FAIL(Wi-Fi 흔들림으로 USB 자동 관리 종료 추정, 3·4차 재부팅 실패와 같은 문구) → APK `c3d57d84`로 수정, 같은 밤 재시험 PASS(앱 화면 닫기 후 재연결, 디버깅 ON/OFF 각각 재부팅 후 자동 ON·USB 복귀). 통합에 APK 고정 `452c3e36`. Supabase 시험 발급 OFF(12/20 밤). 미시험: Wi-Fi 흔들림 실재현, 디버깅 잔존 정리·배터리 안내(`31358303`, CI만), OS의 앱 강제 종료 후 서버 자동 재시작(미구현 — 앱이 죽은 뒤 다시 열기 전 케이블을 뽑으면 디버깅이 켜진 채 남는 틈, 일반 충전기 연결 시 동일), 일반 앱 신호 거부, 새 화면 문구 실화면, 업데이트 후 설정 유지, 학교 PC, 22인. 상세: [통합 문서](HOJA_TEACHER_INTEGRATION_20261219.md) 5차.
- **AOA 재검토(12/20, 검토만):** [보고서](HOJA_AOA_REVIEW_20261220.md) 최종 판정 **HOLD — PO 승인(12/20)**: 소스·시험 자료 보존, 추가 개발·실기 보류, 정상적인 드라이버 해결 근거 확보 시 재검토. 현재 초점은 ADB 연결의 안정성·보안·교사 편의성과 학교 현장 검증. 12/14 실패는 학교 PC `list` 단계(MTP가 WPD에 묶여 WinUSB 0, 휴대폰에 요청 미전송)이며 기기 미지원 증거 아님. 일반 계정·무드라이버 경로는 공개 방법 없음(재연결마다 동일 제약 추정). 학교/교육청의 서명 WinUSB 드라이버 사전 배포·V3 허용 확인 시에만 CONDITIONAL GO.
- **실기 합격 기준:** [교사 실기 합격 기준](HOJA_TEACHER_FIELD_ACCEPTANCE_20261218.md). 사전 설정 없는 집 Windows/시험 APK에서 최초 등록 → 연속 게임·결과 확인 → USB 자동 ON/OFF·단절/복귀 → Supabase 전환/복귀 → 보드/폰 재시작·다음 날 자동 인증 → 보드 교체. 교사에게 IP/인증서/ADB/JWT/JSON/명령 입력 노출 금지(최초 정상 OS 승인 등 필수 제외), 기술 정보는 진단 메뉴에만. 기존 성공 기능 회귀시험 포함. 학교·22인·운영 원장은 별도 검증.
- **Supabase/배포 HOLD:** Auth 세션 제한·기존 JWT 설정 확인(900초 시험값의 원래 값 미기록, 임의 변경 금지), Realtime 정책은 운영/게임센터 영향 검토 후 시험 범위 분리 확인 시에만 적용, 공용 영향 변경은 별도 PO 승인. 발급 활성화는 승인된 시험 기간만. 클라우드 냉시동/재시작 복구(H11), H2/H5/H6/H8/H9/H10/H13/H14/H15 잔여. V3 미해결, 정식 배포 HOLD.
- 담당: Claude Code 통합 구현·가정 실기, GPT 기술 감독/문서·검증, PO 필수 승인. 근거: [P4 통합](HOJA_P4_KIT_INTEGRATION_20261218.md) · [가정 인수인계](HOJA_HOME_FIELD_HANDOFF_20261218.md) · [출시 선결 관문](HOJA_BROKER_RELEASE_GATE_20261217.md) · [V3 감사](HOJA_BROKER_V3_FP_REVIEW_20261217.md). 기존 운영 앱/데이터/main/동결 후보 유지.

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
