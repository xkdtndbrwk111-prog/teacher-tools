# HOJA Claude Code 인수인계 — 브로커 P1~P3 후속 (2026-12-18)

작성: Claude Code (이전 계정). 다른 Claude Code 계정으로 인계한다. 이 문서 작성 시점에 추가 개발과 시험은 하지 않았다.
저장소: https://github.com/xkdtndbrwk111-prog/teacher-tools (함께 쓰는 저장소: `HOJA-CLASSROOM-ANDROID`, `hoja-minigames`)

비밀 정보 없음: 이 문서에는 인증 토큰, 비밀번호, 개인정보, 서명 키, 기기 serial을 넣지 않았다.

---

## 0. 먼저 읽을 것 (순서)
> **2026-12-18 추가:** P4 결과는 [HOJA_P4_KIT_INTEGRATION_20261218.md](HOJA_P4_KIT_INTEGRATION_20261218.md)에 있다. 가정 실기 시험 인수인계는 [HOJA_HOME_FIELD_HANDOFF_20261218.md](HOJA_HOME_FIELD_HANDOFF_20261218.md).

1. 이 문서
2. [검증 계획](HOJA_BROKER_VALIDATION_PLAN_20261217.md)
   - §11: P1 재현 결과
   - §12: 수정 설계 F0–F9
   - §13: P2·P3 구현 결과
   - §14: 클라우드 설계
   - §15: 배포 전 후속 결과
3. [배포 준비](HOJA_BROKER_DEPLOY_PREP_20261218.md): 키트 구성, ADB 해시 절차, 설치 인벤토리, 호환성 감사, HOLD H1–H13
4. [계단·협동 결과 확인 범위](HOJA_STAIRS_COOP_REVIEW_SCOPE_20261218.md)
5. [CURRENT](CURRENT.md) §1과 [HISTORY](HOJA_MULTIGAME_HANDOFF.md) 상단
6. 저장소 루트 `AGENTS.md`

---

## 1. 미커밋·미푸시 상태 점검 결과 (작성 시점)

모든 작업 브랜치의 로컬 HEAD가 `origin`과 일치한다(`git ls-remote`로 대조). 미커밋 변경도 없다. 예외는 아래 한 건이다.

| worktree | 상태 |
|---|---|
| `tt-usbonly` | 미추적 `tools/multigame76/__pycache__/` 하나(Python 캐시, 커밋 불필요, 삭제하지 않음) |
| 그 밖의 전부 | clean |

- git stash: 비어 있음.
- detached HEAD worktree 4개(`launcher-src`, `p5-fcd`, `src-561c92c`, `src-e65a10f`)는 고정 커밋을 읽기 전용으로 참조하는 용도다. 변경 사항은 없다.

---

## 2. 로컬 작업 폴더 (절대 경로·용도)

루트: `C:\Users\user\Downloads\클로드\hoja` (학교 PC). teacher-tools의 worktree는 모두 `hoja\teacher-tools`(main)에 연결돼 있다.

| 절대 경로 | 종류 | 브랜치 / 커밋 | 용도 |
|---|---|---|---|
| `...\hoja\teacher-tools` | 주 checkout | `main` e59b2384 | worktree 모체. **수정 금지** |
| `...\hoja\tt-validation` | worktree | `claude/broker-validation-plan-20261217` | 문서·P1 검증 워크플로·`tools/broker-validation/*`(annotate.sh 포함). **다른 후보 CI가 이 브랜치의 annotate.sh를 참조한다** |
| `...\hoja\cand-broker` | worktree | `candidate/broker-p2-20261218` eac6ca5b | Go 브로커 P2 (`automatic_coordinator.go` 단일 담당 파일) |
| `...\hoja\cand-ui` | worktree | `candidate/board-ui-p3-20261218` ce862e10 | UI·C# pipe·런처 패치 P3 |
| `...\hoja\cand-p5` | worktree | `candidate/p5-review-gate-20261218` 6d8d4ede | P5 결과 확인 관문 |
| `...\hoja\cand-e2e` | worktree | `candidate/e2e-p3-20261218` a4898e8f | F8·F9 끝까지 연결 시험 |
| `...\hoja\cand-int` | worktree | `integration/p2-p3-20261218` a4898e8f | 통합 브랜치(위 전부 병합) |
| `...\hoja\tt-usbonly` | worktree | `candidate/usb-only-board-20261215` 50867dce | 이전 USB-only 후보(12/15). 이번 작업에서는 변경하지 않음 |
| `...\hoja\launcher-src` | worktree(detached) | 1e4f826a | 런처 C# 기준 소스, 읽기 전용 |
| `...\hoja\src-e65a10f` | worktree(detached) | e65a10f7 | 고정 브로커 후보, 읽기 전용 |
| `...\hoja\src-561c92c` | worktree(detached) | 561c92ce | 고정 P5, 읽기 전용 |
| `...\hoja\p5-fcd` | worktree(detached) | fcd80346 | 이전 P5 minimal 후보 참조 |
| `...\hoja\HOJA-CLASSROOM-ANDROID` | 별도 저장소 | `main` 89008ab | Android 앱(APK) 소스, 참조만 |
| `...\hoja\hoja-minigames` | 별도 저장소 | `main` c6a385e | 미니게임 소스, 참조만 |

---

## 3. GitHub에 올릴 수 없거나 올리지 않은 로컬 자료

**모두 삭제하지 말고 그대로 둔다.** 실행 파일과 키트는 V3 검사 대상이므로 **실행하지 않는다.**

| 절대 경로 | 내용 | 올리지 않는 이유 |
|---|---|---|
| `...\hoja\toolchain\go` (약 268MB) | 로컬 Go 툴체인 | 학교 PC 실행 금지 대상. **사용하지 않는다** |
| `...\hoja\build-lp\` (약 88MB) | 12/15 로컬 빌드 산출물: `hoja-board-*-candidate.exe` 2개, `field-kit\`, `base\`, `cs\`, `html\`, `err1.txt`·`err2.txt`(`NATIVE_BOARD_UNAVAILABLE PROFILE_OPEN/ARGUMENT` 기록) | 미서명 실행물. V3 격리 이력(HOLD)의 증거 |
| `...\hoja\field-usbonly\kit\`, `kit.zip` (약 48MB) | 12/15 USB-only 현장 키트 사본 | 실행물 포함. CI 산출물로 재생성 가능 |
| `...\hoja\perf\log.txt`, `snap.sh` | 12/15 휴대폰 메모리(PSS) 측정 로그와 수집 스크립트 | 기기 프로세스 정보 포함. 필요하면 요약만 문서화 |
| `...\hoja\shots\p1.png`, `ui.xml` | 12/15 휴대폰 화면 캡처와 UI 덤프 | 기기 화면 자료 |
| `...\hoja\ui.sh` | 휴대폰 UI 덤프 스크립트 | **기기 serial과 로컬 ADB 경로가 하드코딩돼 있다.** 공개 금지 |
| `...\hoja\winlog.txt` | 빈 파일 | — |
| `C:\Users\user\Downloads\클로드\TeacherTools_V1.60.6\`, `TeacherTools_V1.60.6*.zip` | 이전 교사도구 배포본 | 이번 작업과 무관한 보존 자료 |
| `C:\Users\user\.claude\projects\C--Users-user-Downloads----\` | 이전 계정의 Claude Code 세션 기록·메모리 | 계정 귀속. 다른 계정으로 이전되지 않는다 |
| `%TEMP%\r.json`, `r0.json` 등 | CI 조회 임시 파일 | 내용은 아래 §4에 반영함 |

- **CI 로그**: GitHub Actions 작업 로그는 익명으로 내려받을 수 없다(403). 근거는 CI annotation(`HOJA_RESULT`, `IDS-<OS> LIST`, `SUITE-<OS>` 줄)에 남겼고, 이 문서와 검증 계획 §13–15에 옮겨 적었다. 로컬 로그 사본은 없다.
- **인증 정보**: 로컬 git 자격 증명(Windows 자격 증명 관리자)으로 push했다. 이 자격 증명은 **문서나 API 호출에 쓰지 않았고**, 새 계정은 자기 자격 증명을 쓴다.

---

## 4. 브랜치별 최신 커밋과 CI (작성 시점)

| 브랜치 | 최신 | 최근 CI | 결과 |
|---|---|---|---|
| `integration/p2-p3-20261218` | a4898e8f | 브로커 [50231370062](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50231370062) / UI [50231369969](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50231369969) | success / success |
| `candidate/e2e-p3-20261218` | a4898e8f | 브로커 50230063206 / UI 50230063201 | success / success |
| `candidate/broker-p2-20261218` | eac6ca5b | [50226074752](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50226074752) | success (Linux 75 PASS, Windows 성공) |
| `candidate/board-ui-p3-20261218` | ce862e10 | [50222824955](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50222824955) | success |
| `candidate/p5-review-gate-20261218` | 6d8d4ede | [50226799334](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50226799334) | success |
| `claude/broker-validation-plan-20261217` | 이 문서 커밋 | P1 워크플로 최근 실행 [50185271196](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50185271196) (632dbd69) | success. 이후 커밋은 문서만 |
| `candidate/usb-only-board-20261215` | 50867dce | 49472172396 | success (이전 작업) |

고정 기준(변경 금지):
- 브로커 e65a10f
- P5 561c92c
- 버블 94de67d
- 런처 1e4f826
- `main` e59b2384

통합 CI가 PASS한 시험 ID(annotation `IDS-*`):
- **Windows**:
  - D1a/b/c/d, D1b-RACE, D1-F1-OBSERVER
  - D1-BOOT-USB/AUTHORIZING/DUAL/PERSIST/GATE
  - D3a/b, F3-WIPED
  - D4a/b, D4-F4
  - D5, D5-ARRIVE
  - D6-offline/unauthorized/two/PERSIST
  - D7
  - D8, D8-F6, D8-FOREIGN
  - F0-*, F1-UNAPPROVED, F2-FILTER, F8-BROKER
  - E2E-CHAIN-GO-*
- **Linux**:
  - E2E-F8-BUBBLE-*, E2E-F8-HOCKEY-*
  - E2E-F8-STUCK-*
  - E2E-F9-*
  - 실 P5 6d8d4ede 공정 시험
- **UI**: node 단위 시험, E2E-CHAIN-JS-*, C# 하네스 CHAIN.*

---

## 5. 다음 작업의 시작 지점

PO 승인 범위는 **독립 후보 구현·CI·설계까지**다. 학교 배포, APK 변경, 학교 PC 실행은 승인되지 않았다. 다음 단계는 모두 **PO 승인을 먼저 받아야 한다.**

1. **ADB 승인 해시 등록**([배포 준비](HOJA_BROKER_DEPLOY_PREP_20261218.md) §2, A1–A8)
   - `adb_inventory.go`의 `approvedADBInventory`가 비어 있어서 현장 페어링·기동·이전이 모두 hold된다.
   - 학교 PC 밖에서 두 사람이 해시를 확인하고, 항목 하나당 PR 하나로 등록한다.
2. **학교 키트 workflow 재지정**(W1–W7)
   - `usb-auto-private-relay-windows.yml` 계열이 아직 e65a10f/94de67d를 가리킨다. 통합 a4898e8f와 P5 6d8d4ede로 바꾸는 별도 브랜치가 필요하다.
   - 버블 리소스 출처 메타데이터 오류(`hockey_overlay_inventory.py:12`)도 함께 정리한다.
3. **APK**: P5 6d8d4ede를 담은 APK 빌드(Android 저장소). **배포 순서는 Windows 키트가 먼저 또는 동시다**(새 APK가 먼저 나가면 확인 UI가 없는 구 키트의 보드가 막힌다).
4. **클라우드 냉시동과 클라우드 모드 재시작 구현**: 검증 계획 §14 설계를 따른다. P5/APK 변경이 포함되므로 별도 승인이 필요하다.
5. **현장 단계**(별도 승인):
   - 단일 후보 선정
   - 서명·V3 정상 검사(판정은 기록만)
   - 실기 시험: 물리 USB, 실제 재부팅, 22인, WebView2 전체 흐름
   - 운영 P5 상태 사본의 읽기 전용 점검(확인할 수 없는 옛 방 여부)

잔여 HOLD 전체 목록은 배포 준비 §5(H1–H13)와 검증 계획 §13.5·§15에 있다.

---

## 6. 주의 사항 (반드시 지킬 것)

**보안·운영 경계**
- 이 PC는 **학교 PC**다. go, csc, node, python, dotnet을 포함한 어떤 빌드·시험도 로컬에서 실행하지 않는다. `hoja\toolchain` 사용도 금지다. 컴파일과 시험은 GitHub runner에서만 한다.
- V3 설정, 검역소, 예외 목록을 건드리지 않는다. 탐지 회피 목적의 변경도 금지다. V3가 격리하면 HOLD로 기록한다.
- `main`, 고정 후보(e65a10f 등), 정식 호자보드, APK는 변경하지 않는다. 독립 브랜치에만 커밋·푸시한다. main 병합은 금지다.
- 운영 데이터(board.dat, intent.dat, 원장, 결과)는 자동 삭제·초기화·정산하지 않는다. 검증하지 않은 것은 PASS로 적지 않는다.

**CI 운용**
- GitHub API는 익명 60회/시간(IP 기준) 제한이 있다. `gh`는 설치돼 있지 않아 curl로 조회한다.
  - 조회 순서: `actions/runs?branch=...` → `runs/<id>/jobs` → `check-runs/<job id>/annotations?per_page=100`
  - 작업 로그는 익명으로 403이 나므로, 실패는 `::error` 또는 `HOJA_RESULT` annotation으로 드러나게 워크플로를 짠다.
  - Windows 작업은 PASS 줄이 54개를 넘으면 생략되므로 `IDS-<OS> LIST` 한 줄로 확인한다.
- 후보 워크플로(`broker-p2-candidate.yml`)는 검증 브랜치의 `tools/broker-validation/annotate.sh`를 checkout해서 쓴다. **검증 브랜치를 지우거나 이 파일을 옮기면 후보 CI가 깨진다.**
- `broker-p2-candidate.yml`의 `P5_REF`:
  - integration/e2e 브랜치에서는 6d8d4ede를 쓴다.
  - `candidate/broker-p2` 브랜치에서는 561c92c를 쓴다.
  - P5 바이너리(`windowsfieldpair` 태그)는 Unix 전용 syscall 때문에 Linux에서만 빌드되므로, 실 P5 공정 시험도 Linux에서만 돈다.

**코드 소유와 브랜치 운용**
- `automatic_coordinator.go`는 한 명이 순차로만 수정한다(PO 지시). 병렬 작업자는 이 파일을 건드리지 않는다.
- 줄바꿈: 저장소는 `core.autocrlf=true`다. native-broker .go 파일의 CRLF→LF 변화는 내용 변경이 아니다.
- worktree는 main checkout과 stash를 공유한다. 맨 `git stash`/`git stash pop`을 쓰지 않는다.

**설계상 의도된 동작 (버그로 오인하지 말 것)**
- 승인 인벤토리가 비어 있으면 hold한다.
- 기동 중 unauthorized가 10초·5회를 넘기면 hold한다.
- 기록되지 않은 잔존 forward가 있으면 hold한다.
- P5 fence가 유실되면 hold한다.
- 확인할 수 없는 옛 방은 개설을 막지 않고 읽기 전용으로 보고한다.
- 좌석 상한은 22다(기존 비-dual 20에서 바뀜).
- C# 이름 검사는 Go보다 엄격하다(U+FFFD, lone surrogate 거부).
