# HOJA Windows 보드 — 교사용 최초 등록·관리자 진단 (2026-12-18)

후보 브랜치 `candidate/windows-board-ux-20261218` (기반 `fe842afa`, P5 `6d8d4ede` 짝). **시험 후보, 정식 배포 아님(NOT RELEASE). main 미병합.**
PO 지시(2026-12-18, 사용자 편의성 우선): 최초 등록은 "휴대폰의 8자리 코드 입력 + 휴대폰에서 승인"만. 기술 설정은 자동 또는 관리자 진단 메뉴로. 내부 보안은 그대로.

## 1. 교사가 보는 것 (트레이 > 멀티게임 메인 서버 연결)
- 안내 두 줄: ① 휴대폰을 USB로 연결하고 휴대폰 앱에서 '교실 서버 시작' ② 휴대폰 앱의 '보드 연결 코드' 숫자 8자리 입력.
- 입력칸 1개(숫자 8자리, 숫자 외 입력 불가), 버튼 **등록 시작**, 닫기. 파일 선택 창 없음.
- 요청이 가면: "휴대폰에 아래 확인 코드를 입력하고 '승인'을 눌러 주세요(2분 이내)" + 확인 코드(보드 ID 마지막 8자리, `abcd 1234` 형식). 휴대폰 세션(P5 `35ddccb1`, Android `cc16b10`)의 승인 방식에 맞춤.
- 성공 후: "휴대폰 앱에서 보드 연결 정보 가져오기를 마친 뒤 '휴대폰에서 가져오기 완료'" + **전달 파일 위치 열기** 버튼(탐색기에서 파일 선택 표시). 완료를 누르면 임시 전달 파일만 지우고 확인 기록을 남김 → "다음부터는 휴대폰 USB 연결과 '교실 서버 시작'만 하면 됩니다."
- 실패 시 원인별 행동 안내(아래 4절). IP·인증서·지문·ADB·JWT·토큰 같은 단어는 교사 화면에 없음(CI 정적 검사 `UX-TEACHER-DIALOG`).

## 2. 자동으로 바뀐 것 (보안 장치는 그대로)
| 예전 교사 입력 | 지금 | 유지되는 보안 |
|---|---|---|
| 서버 주소(IP:28864) | 브로커가 승인된 USB 연결(ADB forward → P5 고정 USB 엔드포인트)로 P5 인증서를 읽어 주소를 얻음 | 인증서는 지금 유효해야 하고 사설 IPv4 1개만 허용, 이후 모든 요청은 그 인증서에 고정(pin). P5도 Host를 자체 검사 |
| 인증서 지문 | 위 인증서의 SHA-256 | 같음 |
| 보드 ID | 무작위 자동 생성(기존과 같음), 휴대폰 확인 코드로만 표시 | 휴대폰 승인 시 확인 |
| 학급 ID/이름 | 보드의 기존 학급 설정(`TeacherToolsLocal/seating.json`의 `classId`/`className`), 없으면 시험용 `win-field-20261216a` | P5가 발급한 학급과 다르면 저장하지 않음(`PAIR_CLASS_MISMATCH`) |
| ADB 위치 | 키트 폴더 `platform-tools\adb.exe`(또는 키트 폴더/시험 루트) 자동. 실행 중인 ADB 서버가 없을 때만, 브로커가 그 파일 SHA-256이 승인 목록에 있음을 확인(`--adb-approved`)한 뒤 `adb start-server` | 브로커가 실행 중 서버의 경로·SHA-256(승인 목록)·단일 127.0.0.1 리스너를 다시 검증. 승인 목록 밖이면 중단. TOFU 없음 |
| 예비 경로(Supabase) 자료 파일 | 교사에게 묻지 않음. 내부 입력 `relay-trial.json`(시험 루트 또는 키트 폴더). 자동 발급 방식은 **결정 대기** | 다섯 필드만 사용, 기존 검증 그대로 |

그대로인 것: 승인된 ADB만 사용, 휴대폰 OS의 USB 디버깅(RSA) 허용, USB 기기 1대, 일회용 코드, 휴대폰 승인(115초), 실시간 P5 boot 확인 후 저장, DPAPI 저장, 저장 순서(전달 파일 → board.dat → dual.dat), 비밀값 비표시.

## 3. 관리자 진단으로 옮긴 것 (트레이 > 관리자 진단, 읽기 전용)
- 시험 루트·프로필 경로, board.dat/dual.dat/전달 파일 존재, 가져오기 확인 여부, 등록에 쓸 학급(보드 설정/시험 대체).
- 등록된 경우 브로커 `--diagnose`가 읽은 값: 보드 ID, 엔드포인트, 인증서 pin, 학급 ID, ADB 포트·경로·SHA-256·승인 여부, USB 시리얼. (토큰·키·JWT·세션은 출력하지 않음 — CI `UX-DIAG-NO-SECRET`)
- ADB: 5037 리스너 여부, 키트 adb.exe 경로·SHA-256·승인 여부.
- 예비 경로 자료 파일 위치(내용은 표시 안 함).
- 최근 기록 30줄씩: `board-pair.log`(등록 단계 코드), `native-multigame.log`, `native-renderer.log`, `native-display.log`. 비밀처럼 보이는 줄(긴 16진수, JWT, `Bearer`, `sb_…`)은 가림.

## 4. 오류 단계 코드 → 교사 문구
브로커 출력 형식은 그대로(`NATIVE_BOARD_UNAVAILABLE <단계>`), 예전에는 모든 실패가 `PROFILE_OPEN` 하나였음.

| 단계 | 원인(기존 오류) | 교사 문구 요지 |
|---|---|---|
| PAIR_CODE_REJECTED | P5 요청 403(틀림·만료·사용됨·잠김) | 코드가 틀렸거나 만료. 새 코드를 받아 다시 |
| PAIR_APPROVAL_TIMEOUT | 승인 창 115초 경과 | 휴대폰에서 120초 안에 승인되지 않음 |
| PAIR_USB_DEVICE | 승인된 USB 기기 1대 아님/미허용 | USB 연결 후 'USB 디버깅 허용', 휴대폰 1대만 |
| PAIR_P5_UNREACHABLE | errP5Reachability, USB로 인증서 못 읽음 | 휴대폰 앱에서 '교실 서버 시작' 후 다시 |
| PAIR_USB_LOST | 승인 후 실시간 USB 확인 실패 | 등록 중 연결 끊김. 케이블 확인 후 새 코드 |
| PAIR_ADB_STOPPED | errApprovedADBStopped, 키트 adb 없음 | 휴대폰 연결 준비 안 됨. 계속되면 관리자 |
| PAIR_ADB_NOT_APPROVED / PAIR_ADB_FOREIGN | errADBNotApproved / errADBForeignOwner | 승인된 연결 프로그램 아님. 관리자 문의 |
| PAIR_CLASS_MISMATCH | 발급 학급 ≠ 보드 학급 | 휴대폰에서 같은 학급으로 새 코드 |
| PAIR_RELAY | 예비 경로 자료 없음/기한 임박 | 등록 준비 자료 없음. 관리자 문의 |
| PAIR_SAVE | DPAPI 저장 실패 | 저장 실패. 다시, 계속되면 관리자 |
| PAIR_ALREADY_PAIRED | 프로필이 새것이 아님(덮어쓰지 않음) | 이미 등록됨. 다시 시작하면 연결 |
| PAIR_INPUT / PAIR_FAILED | 입력 형식 / 그 밖 | 숫자 8자리 확인 / 새 코드로 다시 |

## 5. 등록 후 시작·종료
- 대화창에서 가져오기 완료를 누르면 `phone-import-confirmed.flag`가 남고, `Run-Dual-Isolated.ps1 -Stage Run`은 `-PhoneImportConfirmed` 없이도 시작(스위치도 계속 허용). 전달 파일이 남아 있으면 여전히 거부.
- 등록된 보드 시작 시 승인된 키트 ADB 서버가 없으면 백그라운드에서 시작(위와 같은 승인 확인). 이후 USB 인식·복구는 기존 브로커 동작.
- 정상 종료 후 실행 표시 파일 4개만 정리(fe842afa)하여 같은 루트로 재시작 가능. 보드 프로세스 핸들을 유지해 정상 종료 코드를 읽도록 보완.

## 6. 검증 상태
CI 결과는 아래 "CI 기록"에 실행 번호와 함께 적는다. **실기(휴대폰·실제 Windows PC) 시험은 하지 않았다.**

CI로 검증하는 것(합성 P5 프로세스·Windows 러너, 휴대폰·ADB 데몬·Supabase 없음):
- 코드만으로 등록: USB로 읽은 엔드포인트·pin이 실제 P5와 일치(`UX-P5-USB-IDENTITY`), 휴대폰 승인 후 저장(`UX-PAIR-CODE-ONLY`), 비밀 미출력.
- 단계별 실패: 틀린 코드, 승인 없음, 학급 불일치, 승인 후 USB 끊김, 저장 실패, 교실 서버 꺼짐(`UX-PAIR-STAGE-*`), 오류→단계 매핑(`UX-PAIR-STAGE-MAP`), CLI 출력(`UX-BROKER-STAGE-OUTPUT`).
- USB 인증서 판독 거부 조건(만료·공인 IP·루프백·연결 없음, `UX-USB-IDENTITY`), 입력 엄격성(`UX-PAIR-AUTO-INPUT`).
- Windows: 승인 ADB 서버가 없을 때 자동 ADB가 파일·요청 없이 중단(`UX-PAIR-AUTO-ADB-HOLD`), 저장 순서와 실패 시 시작 불가(`UX-PAIR-COMMIT-ORDER`), 진단에 비밀 없음(`UX-DIAG-NO-SECRET`), 기존 미승인 ADB 거부(`P4-NATIVE-PAIR-UNAPPROVED-ADB`).
- 키트: 교사 대화창 정적 검사(`UX-TEACHER-DIALOG`), 런처 컴파일, 등록 루트의 가져오기 확인 관문·확인 후 시작·정상 종료·실행 표시 파일 정리·연속 2회 재시작(`UX-IMPORT-GATE`, `UX-RESTART`, `UX-RUN-MARKER-CLEANUP`; 합성 프로필이라 브로커 연결은 거부되는 상태).
- 오늘 실기에서 통과한 흐름의 기존 회귀 시험(변경 없이 계속 실행): 등록 저장(`P4-NATIVE-PAIR-*`), USB 인증·재연결(`TestPinnedP5ProcessUSB`, D1/D5/D6/D7), 퍼즐버블·에어하키 결과 검토→확인→다음 경기(`TestP3E2EBubble/HockeyReview…`, `…NEXT-OPEN`), 예상 인원 안내(`room-workspace.test.cjs` openHint, board-ui node-units).

검증하지 않은 것(NOT TESTED):
- 실제 휴대폰·실제 USB·실제 adb.exe 자동 시작, 교사 대화창 실제 조작, 관리자 진단 창 실제 표시.
- 키트에 adb.exe·`relay-trial.json`을 두는 실제 배치(키트 패키지는 이 파일들을 포함하지 않음 — 운영자가 둠).
- 휴대폰 세션의 확인 코드 입력 방식과의 실기 연동, 보드 교체(replace) 후 이 PC 연결 해제 안내.
- 학교 PC(재부팅 후 시작), 22인, Supabase 전환·복귀.

## 7. 남은 결정·연동
- 예비 경로(Supabase) 인증정보 자동 발급 방식: 결정 대기. 지금은 운영자가 `relay-trial.json`을 둠.
- 휴대폰으로 전달 파일(`p5-session.json`)을 옮기는 단계는 아직 교사 작업으로 남음(ADB로 보내지 않는 기존 원칙 유지). 자동화 여부는 별도 결정.
- 보드 학급 ID와 휴대폰에서 코드 발급 시 고르는 학급 ID가 같아야 함(실제 학교 설정 연동 미확인).
- 보드 교체 후 이전 PC가 받는 403/409를 "이 PC의 연결이 해제되었습니다 · 다시 등록하세요"로 보여주는 보드 화면 문구는 이 후보에 없음(후속).
- 키트가 시작한 adb 서버는 보드 종료 후에도 남음(현장 정리 절차에서 종료).

## 8. PO 추가 요구 (2026-12-18)

### 8.1 등록 단계 자동 연결 설정 (WRITE_SECURE_SETTINGS 자동 부여)
- **정책 메모: PO가 2026-12-18 최초 등록 단계에서 교사 승인 아래 보드가 서버폰 앱에 `WRITE_SECURE_SETTINGS`를 자동 부여하는 것을 승인함.** (`docs/HOJA_USB_RELAY_MATCHED_FIELD_CARD_20261216.md:32`는 이 후보 브랜치에 없는 문서라 여기서 고치지 않음 — 해당 브랜치에 같은 날짜 메모를 추가해야 함.)
- 휴대폰 승인 → 등록 저장이 끝난 뒤에만, 브로커가 고정 요청 하나만 보냄: `shell:pm grant kr.hoja.classroom.usbrelayreviewlab android.permission.WRITE_SECURE_SETTINGS`.
  - 패키지 이름은 빌드 상수(`hojaTestPackage`), 요청 문자열은 `adb_socket_runner.go` 고정 허용 목록의 한 항목(`-t <id> grant-auto-usb-setting`, 인자 정확히 3개). 다른 shell 명령은 허용 목록에 없음.
  - 등록에 쓴 것과 같은 USB 시리얼의 승인 ADB 전송(transport)으로만 보냄. 다른 기기·출력이 있는 응답(`pm` 오류)·ADB 오류는 모두 "실패".
  - 실패해도 등록은 유지됨(등록 보안 단계와 별개). 교사 화면에는 한 줄만: **"자동 연결 설정 완료"** 또는 **"자동 연결 설정 실패 · 관리자에게 문의해 주세요"**.
  - 브로커 출력: `DUAL_NATIVE_PAIR_AUTOSETUP ok|failed` (로그에도 남음, 비밀 없음).
- 휴대폰 쪽은 기존 `/v1/usb-auto`·`phoneUsbAuto` 상태(`permitted()`)로 확인 — 새 프로토콜 없음.
- CI: `UX-AUTO-USB-GRANT`(시리얼 일치·불일치·pm 오류·ADB 오류), `TestADBSocketFixedGrantProtocol`(전송 선택 후 고정 shell 서비스 한 번), 허용 목록 거부 사례 추가.

### 8.2 예상 인원 자동 입력
- 퍼즐버블·에어하키(현장 후보가 지원하는 경기)는 이미 학급 명부의 참가 학생 선택 수가 예상 인원이 됨(`room-workspace.js` config, `hockey-workspace.js`, `dual-workspace.js`). 명부가 준비되면 입력칸은 잠김.
- 이번 변경: 명부를 불러오는 중에 "예상 인원을 입력하면…" 대신 **"학급 명부에서 참가 인원을 불러오는 중입니다."**를 보여줌. 명부가 없거나 읽기 실패일 때만 기존 입력 안내가 남음(대체 경로).
- CI: `room-workspace.test.cjs`(board-ui node-units).

### 8.3 이전 보드 교체 확인 화면 (PC 쪽)
- 등록 대화창에 **"이전 보드 교체"** 버튼. 누르면 확인 화면: "이 학급에 연결된 이전 호자보드를 이 PC로 바꿉니다. 진행 중인 경기가 없을 때만 가능합니다." [계속] [취소].
- 계속 → "휴대폰 앱에서 '기존 호자보드 교체'를 누르고 새 코드를 받아 아래에 입력한 뒤 '등록 시작'을 누르세요." 이후 흐름은 일반 등록과 같음(코드·확인 코드·휴대폰 승인).
- 실제 교체(A11-P01/A11-P02, P5 `replace`)는 휴대폰/P5 세션이 구현. PC는 휴대폰에게 따로 알리지 않음(새 프로토콜 없음). 승인 시간 초과 문구에도 교체 안내 한 줄 추가.
- 한계: 이 PC가 이미 등록된 상태(같은 PC 재등록)는 이 버튼으로 풀리지 않음 — 관리자 절차.

## CI 기록
(아래에 실행 번호·결과를 기록)
