# 서버폰(P5)·폰 앱 교사 사용성 후보 — 2026-12-18 (NOT RELEASE)

배경: 2026-12-18 가정 실기에서 첫 페어링·USB 인증·퍼즐버블·에어하키·USB 재연결은 통과했으나, 같은 학급에 두 번째 호자보드를 다시 연결하는 것이 실패했고(P5는 학급당 보드 1대, 교사가 해제할 방법 없음, 오류가 모두 같은 문구), 케이블 분리 후 USB 디버깅 자동 끄기는 특수 권한이 없어 동작하지 않았는데 앱은 "꺼집니다"라고 안내했다. 이 후보는 교사 사용성만 고치며 내부 보안 절차는 바꾸지 않는다.

## 브랜치·커밋

| 저장소 | 브랜치 | 기준 | 커밋 |
|---|---|---|---|
| teacher-tools (`tools/serverpool-p5/`) | `candidate/p5-board-replace-20261218` | `6d8d4ede` | P5 코드 `35ddccb1` (+ 이 문서) |
| HOJA-CLASSROOM-ANDROID | `candidate/apk-teacher-ux-20261218` | `0d82db2` | `cc16b10` (P5 `35ddccb1` 내장) |

시험 패키지 ID는 `kr.hoja.classroom.usbrelayreviewlab` 그대로다(0d82db2 시험 앱과 같은 ID이므로 설치 시 그 앱을 덮어쓴다). main·정식 패키지·운영 데이터는 건드리지 않았고 병합하지 않았다.

## 교사에게 보이는 변화 (시험 APK)

첫 화면(통합 시험판 런처)은 다섯 버튼만 둔다.
1. **교실 서버 시작** — 처음 한 번은 기존 "교실 서버 준비" 화면으로 이동, 이후에는 바로 서버 시작. 서버가 켜질 때 게임 서버 등록은 기존처럼 자동.
2. **USB 연결** — 기존 "USB 자동 제어 1회 시험"과 같은 동의·같은 서비스 동작. 안내 문구만 쉬운 말로 바꿨다.
3. **호자보드 연결 (처음 등록·교체)** — "연결 코드 받기"와 "PC 연결 요청 승인" 두 항목만.
   - 이미 이 학급에 보드가 연결돼 있으면 코드 발급 화면에 **"기존 호자보드를 교체"** 버튼이 나온다. 한 번 더 확인 후 P5가 기존 보드를 해제하고 새 코드를 발급한다.
   - 끝나지 않은 경기나 확인하지 않은 결과가 있으면 교체가 거부되고 기존 문구 "기존 경기 기록 또는 미확인 결과가 있어 연결 변경이 잠겼습니다."(A11-P02)가 나온다. 기존 보드는 그대로 유지된다.
   - 승인 시 다른 보드가 이미 연결돼 있으면(A11-P01) "이 학급에는 이미 다른 호자보드가 연결되어 있습니다" + 교체 버튼.
   - 승인할 요청이 없거나 만료(A11-P03): "PC에서 먼저 '등록 시작'을 누른 뒤 다시 확인하세요".
   - 오류 코드는 그대로 `[A11-P0x]`로 함께 표시한다(이전에는 요청 확인 단계에서 코드가 사라졌다).
   - 승인: 폰 화면에 보드 ID를 더 이상 띄우지 않는다. 교사는 **PC 화면에 보이는 보드 ID의 마지막 8자리**를 입력한다(대소문자·공백·하이픈 무시). 검사 자체는 이전과 동일(`boardId[40:]` 일치 + 승인 직전 pending 재확인 + 기존 approve 경로).
4. **수업 끝 · 교실 서버 종료**
5. **관리자 진단**

상단에는 "교실 서버 실행 중 · PC와 USB 연결됨" 같은 상태 한 줄과 자동 끄기 안내 한 줄만 보인다. IP·인증서 지문·ADB·JWT·boot 같은 말은 첫 화면에 나오지 않는다.

**자동 끄기 안내(정직 표시)**: "케이블 분리 후 USB 디버깅은 자동으로 꺼집니다."는 USB 자동 제어가 실제로 특수 권한(WRITE_SECURE_SETTINGS)을 가진 채 ARMED 상태일 때만 표시한다. 그 외에는 항상 "자동 끄기 준비 안 됨 · 수업 후 USB 디버깅을 직접 꺼 주세요". 자동 `pm grant`는 추가하지 않았다(PO 정책 결정 대기).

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

## 실기 미검증 (PASS 아님)

- 폰 설치, 새 첫 화면·관리자 진단 화면 표시와 버튼 동작, 대화상자 흐름 — 기기에서 본 적 없음.
- 실제 두 번째 Windows 보드로 교체 → 새 보드 페어링, 기존 PC가 끊기는 모습.
- PC 화면의 보드 ID 마지막 8자리 입력 승인(Windows 쪽 표시 문구는 별도 세션 담당).
- 자동 끄기 안내가 실제 권한·ARMED 상태에서 바뀌는지(권한 없는 폰에서 "준비 안 됨"이 나오는지 포함). 참고: 기존 USB 자동 제어는 ARMED 후 약 5분 상한이 있어 그 뒤에는 "준비 안 됨"으로 돌아간다(기존 동작, 변경 안 함).
- 학교 Wi-Fi, 클라우드 릴레이 전환, USB 재연결을 이 APK로 다시 돌린 결과.
