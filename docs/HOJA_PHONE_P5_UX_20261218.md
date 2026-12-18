# 서버폰(P5)·폰 앱 교사 사용성 후보 — 2026-12-18 (NOT RELEASE)

배경: 2026-12-18 가정 실기에서 첫 페어링·USB 인증·퍼즐버블·에어하키·USB 재연결은 통과했으나, 같은 학급에 두 번째 호자보드를 다시 연결하는 것이 실패했고(P5는 학급당 보드 1대, 교사가 해제할 방법 없음, 오류가 모두 같은 문구), 케이블 분리 후 USB 디버깅 자동 끄기는 특수 권한이 없어 동작하지 않았는데 앱은 "꺼집니다"라고 안내했다. 이 후보는 교사 사용성만 고치며 내부 보안 절차는 바꾸지 않는다.

2026-12-19 PO 추가 승인 반영(2판): 첫 등록 때 교사 승인 아래 **보드가** 서버폰 앱에 WRITE_SECURE_SETTINGS를 1회 부여하고(Windows 보드 세션 담당), 앱은 그 권한으로 등록 이후 USB 디버깅을 자동 관리한다. 보드 교체는 쉬운 확인 화면으로 처리한다.

## 브랜치·커밋

| 저장소 | 브랜치 | 기준 | 커밋 |
|---|---|---|---|
| teacher-tools (`tools/serverpool-p5/`) | `candidate/p5-board-replace-20261218` | `6d8d4ede` | 1판 `35ddccb1`, 2판 P5 코드 `9a7f06a2` (+ 이 문서) |
| HOJA-CLASSROOM-ANDROID | `candidate/apk-teacher-ux-20261218` | `0d82db2` | 1판 `cc16b10`(P5 `35ddccb1`), 2판 `0bd2ba8`+`d5f1ddb`(P5 `9a7f06a2` 내장) |

시험 패키지 ID는 `kr.hoja.classroom.usbrelayreviewlab` 그대로다(0d82db2 시험 앱과 같은 ID이므로 설치 시 그 앱을 덮어쓴다). main·정식 패키지·운영 데이터는 건드리지 않았고 병합하지 않았다.

## 교사에게 보이는 변화 (시험 APK)

첫 화면(통합 시험판 런처)은 다섯 버튼만 둔다.
1. **교실 서버 시작** — 처음 한 번은 기존 "교실 서버 준비" 화면으로 이동, 이후에는 바로 서버 시작. 서버가 켜질 때 게임 서버 등록은 기존처럼 자동.
2. **USB 연결** — 2판부터 USB 디버깅은 자동 관리되므로 이 버튼은 "일시 중지된 자동 켜기를 다시 시작"만 한다. 개발자 옵션 확인 대화상자는 없앴다.
3. **호자보드 연결 (처음 등록·교체)** — "연결 코드 받기"와 "PC 연결 요청 승인" 두 항목만.
   - 이미 이 학급에 보드가 연결돼 있으면 코드 발급 화면에 **"새 PC로 바꾸기"** 버튼이 나온다. 확인 화면(2판, 보드 ID 없음): "이 학급에 연결된 이전 호자보드를 새 PC로 바꿀까요? 진행 중이거나 저장이 끝나지 않은 경기가 있으면 바꿀 수 없습니다." [바꾸기] [취소]. [바꾸기]를 누르면 P5가 이전 보드를 해제하고 새 코드를 발급한다.
   - 끝나지 않은 경기나 확인하지 않은 결과가 있으면 교체가 거부되고(A11-P02) "진행 중이거나 저장이 끝나지 않은 경기가 있어 바꿀 수 없습니다. 이전 호자보드에서 경기를 끝내고 결과를 확인한 뒤 다시 시도하세요."가 나온다. 이전 보드는 그대로 유지된다.
   - 승인 시 다른 보드가 이미 연결돼 있으면(A11-P01) "이 학급에는 이미 다른 호자보드가 연결되어 있습니다" + "새 PC로 바꾸기" 버튼.
   - 승인할 요청이 없거나 만료(A11-P03): "PC에서 먼저 '등록 시작'을 누른 뒤 다시 확인하세요".
   - 오류 코드는 그대로 `[A11-P0x]`로 함께 표시한다(이전에는 요청 확인 단계에서 코드가 사라졌다).
   - 승인: 폰 화면에 보드 ID를 더 이상 띄우지 않는다. 교사는 **PC 화면에 보이는 보드 ID의 마지막 8자리**를 입력한다(대소문자·공백·하이픈 무시). 검사 자체는 이전과 동일(`boardId[40:]` 일치 + 승인 직전 pending 재확인 + 기존 approve 경로).
4. **수업 끝 · 교실 서버 종료**
5. **관리자 진단**

상단에는 "교실 서버 실행 중 · PC와 USB 연결됨" 같은 상태 한 줄과 자동 끄기 안내 한 줄만 보인다. IP·인증서 지문·ADB·JWT·boot 같은 말은 첫 화면에 나오지 않는다.

**USB 디버깅 자동 관리 (2판)**: 앱 자신은 권한을 부여하지 않는다. 보드가 첫 등록 직후 1회 부여한 WRITE_SECURE_SETTINGS가 확인되면, 교실 서버가 켜져 있는 동안 기존 구현(`UsbSessionController`·`ShadowArmGate`·`RecoveryJournal`·`AutoJournalPort`·`P5EvidenceReceiver`, e3f18f3/89fe3ad 계열)을 반복 실행한다.
- 첫 등록 때 교사가 손으로 켠 디버깅: 등록(보드 범위 확인)과 권한 확인 후 저널에 기록하고 인수, 케이블을 뽑으면 끈다.
- 이후: 케이블이 빠지고 꺼진 상태에서 대기 → PC에 꽂으면 켬 → 승인된 보드가 인증된 USB 경로로 15초 안에 확인되지 않으면 다시 끔. 확인 안 된 PC 후에는 케이블을 뽑기 전까지 다시 켜지 않고, 3회 연속이면 "USB 연결"을 누를 때까지 멈춘다. 뽑으면 끔. 한 연결 최대 90분(기존 상한)이 지나면 끄고, 다시 켜려면 케이블을 뽑았다 꽂아야 한다.
- 꺼짐 증거는 직접 끈 뒤 전역 설정값(adb_enabled=0)을 다시 읽은 값이다(USB 알림 값은 증거로 쓰지 않음). 권한을 잃으면 "자동 끄기 준비 안 됨 · 수업 후 USB 디버깅을 직접 꺼 주세요"로 바뀐다.
- 화면 안내는 실제 상태에서만 나온다: 예) "자동 관리 중 · 승인된 교실 PC에 꽂으면 켜지고, 뽑으면 꺼집니다", "교실 PC 연결됨 · 케이블을 뽑으면 USB 디버깅이 자동으로 꺼집니다", "등록 완료 · 케이블을 뽑으면 USB 디버깅이 자동으로 꺼집니다". 권한이 없으면 항상 "자동 끄기 준비 안 됨 …".
- 상태는 P5 `/v1/usb-auto`로 보고되어 보드가 이미 읽는 `/board/v1/current`에 `phoneUsbAuto`(`ready`·`on`·`adopted`·`not-ready`·`paused`·`manual-off`, 15초 보고 없으면 `unknown`)로 보인다. 표시 전용이며 펜스·수신기·권한에 영향 없음.
- Supabase 자격 처리는 이 후보에 넣지 않았다(별도 세션).

## 관리자 진단에 들어간 것

- 시험 경고문, 자동 끄기 상태, USB 자동 제어 상세 상태(`usbShadowStatus`)
- "서버 관리 전체 메뉴" → 기존 화면: 서버 상태 확인, 교실 서버 관리 전체 메뉴(게임 서버 등록, 서버 상태, 연결 코드(서버 주소·지문 포함), 연결 요청 승인, 개인정보 정리 상태, USB 연결 정보), USB 자동 제어 1회 시험
- USB·클라우드 대기 상태(폰/P5가 본 USB, 클라우드 수신기, 실패 단계, 지연)
- 인증 파일 가져오기 / P5 boot 일치 다시 확인 / 인증 파일 삭제
- 시험 서버 종료

통합 시험판이 아닌 다른 빌드(프로브·소유자 시험판)의 화면은 바뀌지 않는다.

## P5 변경 (보안 절차 동일)

- `/v1/board/pair/open`에 선택 필드 `replace`(bool) 추가. `true`이면 그 학급에 연결된 보드를 **기존 `revokeBoard`와 기존 미정산 가드(`boardSettledForDisconnect`)로** 해제한 뒤 코드를 발급한다(해제가 대기 요청을 취소하므로 순서는 해제 → 발급).
- 미정산이면 A11-P02 본문으로 거부하고 아무것도 바꾸지 않는다. 학급 형식이 틀리면 해제 없이 A11-P04.
- approve·claim·토큰·LAN/USB 라우트는 변경 없음. 폰에는 여전히 직접 revoke 경로가 없다(`PoolAdminHttp`에 `pair-open[-windows]-replace`만 추가).
- 2판: `POST /v1/usb-auto {"state":…}`(관리자 loopback, 고정 값만) 추가, 보드 `/board/v1/current` 응답에 `phoneUsbAuto` 키 추가(표시 전용).

## CI가 검증한 것

teacher-tools 워크플로 `p5-board-replace-candidate.yml`, run `50285228900` (커밋 `35ddccb1`) — **전 job success**:
- 신규: `TestBoardReplaceRevokesThenIssuesCode`, `TestBoardPairingErrorBodiesForPhoneCodes`(폰이 A11-P01~P04로 매핑하는 409 본문 그대로, replace 비정상 타입 400).
- 실기 통과 항목 회귀: 페어링 request/claim/approve·재시작·revoke(`TestBoardPairing*`, `TestBoardLANPairingRoutesAndIsolation`, `TestBoardRotationClaimRechecksUnsettledState`), USB 인증·펜스·재연결/대기(`TestUSBBoardLoopbackTLSIsolation`, `TestFencedUSBHTTPRejectsOldEpochAndLAN`, `TestUSBEvidence*`, `TestStandby*`, `TestUnifiedStandbyUSBLease`, `TestBoardTransportFence*`), 결과 확인 관문(퍼즐버블·하키).
- 전체 `go vet` + `go test -race` 4개 태그 조합(없음 / windowsfieldpair / hockeyclass / 둘 다), Windows nativeboard 패키지.
- 실제 프로세스 e2e: 퍼즐버블(`P5_LINKED_BUBBLE_PASS`) — 끝에 **미확인 결과일 때 교체 거부(409, 기존 보드 유지) → 결과 확인 → 교체 성공(기존 토큰 403) → 새 보드 페어링** 단계 추가. 에어하키 20명(`HOCKEY_LINKED_ROSTER_CLASS20_PASS`).
- 첫 run `50284910240`은 e2e 단언 실수(해제된 보드를 `/current`로 확인, 409)로 실패 → `/me`(403)로 고쳐 통과. P5 코드 수정은 없었다.

Android `cc16b10` — **둘 다 success**:
- `CI` run `50285690058` (test-and-build).
- `usb-auto-private-relay.yml` run `50285690098` (build): `PoolAdminHttpTest`(replace는 pair/open 경유만, `revoke` 거부, A11-P01~P04 매핑, replace 거부 시 A11-P02, pending A11-P03), 신규 정적 검사 `ci/check_teacher_ux.py`(무조건 "꺼집니다" 문구 없음, 자동 끄기 문구는 ARMED+권한일 때만, 앱 소스에 `pm grant`/`exec` 없음, 직접 revoke 없음, 승인 검사 동일·보드 ID 미표시), 기존 정적 검사(`check_pool_gate`, `check_usb_admin_route`, `check_relay_capture_scope`), P5 `35ddccb1` 고정·`windowsfieldpair` 태그 확인, 16KB ELF 정렬.
- 산출물 `usb-relay-teacher-ux-TEST-NOT-RELEASE`(7일 보관): package `kr.hoja.classroom.usbrelayreviewlab`, apkSha256 `ed9cfed0b1752372de157b1e125cefb7a1faf0961412fafe85bca27608bdb208`, libhoja_p5Sha256 `2768c954f186f7f5eb3d4aaa912bd3f239de34efd826cc32799d2867b0b901c7`, signer `f026f5a8ad8679fdaaa9c9916a0287bcad99446f233e902d52458f7a54638baa`(디버그 서명).
- 이것은 컴파일·단위·정적 검사일 뿐 화면 동작 검증이 아니다.

2판 P5 `9a7f06a2` — run `50409661182` 전 job success, 신규 `TestPhoneUSBAutoStateReachesBoard`(인증·고정 값·중복 키 거부, 보드 `/current`에 보임, 15초 뒤 `unknown`, 펜스·수신기 무영향) 포함.

2판 Android: `0bd2ba8`의 relay 빌드 run `50410112854`는 실패했다 — 고정 해시로 묶인 `RecoveryJournal.java`를 바꿨기 때문(의도한 변경: `VERIFIED_SETTING_OFF` 추가). `d5f1ddb`에서 해시를 다시 고정하고 테스트를 추가한 뒤 **둘 다 success**:
- `CI` run `50411029000`, relay 빌드 run `50411028963`.
- 신규 `ci/ContinuousCycleTest.java`(실제 저널·컨트롤러·포트, 가짜 설정값): 설정값 재확인을 꺼짐 증거로 사용, 처음 켠 디버깅 인수 후 분리 시 OFF, 재무장, 미확인 PC·다른 보드면 OFF, 연결된 채로는 재무장 안 됨, 켜진 상태에서 권한 상실 시 복구 상태. 기존 `AutoJournalFaultTest`·`AutoJournalPortTest`·`ShadowJournalPortTest`·`ShadowArmGateTest`도 통과.
- `PoolAdminHttpTest`에 `usb-auto` 고정 값·거부 경우 추가, `check_teacher_ux.py`에 연속 관리 규칙(앱의 ON 쓰기는 컨트롤러 경로뿐, 재확인 증거, 3회 일시 중지, 권한 없을 때 안내)과 쉬운 교체 문구 추가.
- 산출물 `usb-relay-teacher-ux-TEST-NOT-RELEASE`: apkSha256 `6077e87568065bd0550053c2f40a76c3115735f9a56a88bc00d16318636aef20`, libhoja_p5Sha256 `879eabc3d2ed524c70f1ef90416ad327ed2426fa0caede304dd1a125b5c79938`, signer `b0bf2d0c127e5dc657e9bd1a5bd360329f82033d5632e4775d382a565cc124f4`(디버그 서명, 1판과 다름).
- `PoolUsbShadow` 연속 관리 자체(Android 설정·USB 알림을 쓰는 부분)는 컴파일과 정적 검사만 통과했다.

## 실기 미검증 (PASS 아님)

- 폰 설치, 새 첫 화면·관리자 진단 화면 표시와 버튼 동작, 대화상자 흐름 — 기기에서 본 적 없음.
- 실제 두 번째 Windows 보드로 교체 → 새 보드 페어링, 기존 PC가 끊기는 모습.
- PC 화면의 보드 ID 마지막 8자리 입력 승인(Windows 쪽 표시 문구는 별도 세션 담당).
- 2판 자동 관리 전부: 보드의 1회 권한 부여 후 인수, 분리 시 OFF, 재연결 시 ON·보드 확인, 미확인 PC에서 다시 끔, 일시 중지·재시작, 권한 없을 때 안내, 보드 화면의 `phoneUsbAuto` 표시. 상태 기계는 기기·단위 테스트 없이 컴파일과 정적 검사만 통과했다.
- 알려진 위험: 꺼진 직후 USB 알림의 adb 값이 늦게 갱신되면 재무장이 늦어질 수 있다(10초마다 재시도). 1판의 일회성 시험은 약 5분 상한이 있었으나 2판 통합 시험판에서는 쓰지 않는다.
- 학교 Wi-Fi, 클라우드 릴레이 전환, USB 재연결을 이 APK로 다시 돌린 결과.
