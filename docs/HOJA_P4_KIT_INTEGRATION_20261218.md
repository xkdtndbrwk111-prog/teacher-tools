# HOJA P4 — 정상 Windows 키트 통합·시험용 APK 후보 (2026-12-18)

작성: Claude Code (인수 계정). PO 승인 범위: **P4 정상 Windows 키트 통합과 독립 시험용 APK 후보 개발**.
별도 승인 대상으로 남긴 것: ADB 실제 승인 해시 등록, 학교 설치·실행, 정식 배포, 클라우드 복구 기능(검증 계획 §14) 구현.

지키는 경계(이번 작업에서 모두 준수):
- `main`, 고정 후보(e65a10f·561c92c·94de67d·1e4f826), 기존 학교 키트 브랜치, 운영판, 운영 데이터는 변경하지 않았다. 독립 브랜치에만 커밋·푸시했다.
- 학교 PC에서는 빌드·시험을 하지 않았다(git·curl만 사용). 컴파일·시험은 GitHub runner에서만 했다.
- V3 설정·검역소·예외 목록은 건드리지 않았다.

비밀 정보 없음: 토큰, 비밀번호, 서명 키, 기기 serial, 개인정보를 넣지 않았다.

---

## 1. 브랜치·커밋

| 저장소 | 브랜치 | 기준 | 커밋 | 내용 |
|---|---|---|---|---|
| teacher-tools | `candidate/windows-kit-p4-20261218` | 통합 `a4898e8f` | `fd14f15e` → `e6f23bd9` → `e596fcdf` → `ddfae72f` | 키트 workflow 재지정(W1–W7), 네이티브 페어링(R2), ADB 인벤토리 관리 |
| HOJA-CLASSROOM-ANDROID | `candidate/p5-review-apk-20261218` | 학교 현장 APK 소스 `c9387c4` | `0d82db26` | P5 `6d8d4ede` 내장 시험 APK 후보, 별도 패키지 `kr.hoja.classroom.usbrelayreviewlab` |

로컬 worktree: `...\hoja\cand-p4`(teacher-tools), `...\hoja\apk-p4`(Android).

---

## 2. 작업별 결과

### 2.1 Windows 키트 workflow 재지정 (배포 준비 §1.4 W1–W7, H3·H12)
대상: `.github/workflows/usb-auto-private-relay-windows.yml` (후보 브랜치 안에서만 바뀜. 기존 학교 키트 브랜치의 같은 파일은 그대로다).

| # | 반영 |
|---|---|
| W1 | 트리거를 `candidate/windows-kit-p4-20261218` push(+수동)로 바꿨다. |
| W2 | `p5-source@94de67d` checkout과 버블 브로커 빌드를 없앴다. 이 커밋의 `native-broker`를 **한 번** 빌드해 `Hoja.NativeBoard.Broker`와 `…HockeyBroker` 두 리소스에 같은 바이트로 넣는다(dual 모드는 하키 리소스를 쓰고, non-dual 경로도 같은 감사 소스로 기동 가능 — R3 결정 전 안전한 기본값). |
| W3 | `hockey_overlay_inventory.py`가 브로커 커밋을 인자로 받는다(하드코딩 `219d3d3c` 제거). 두 리소스의 SHA256을 `embeddedResources`로 기록하고, CI가 **빌드된 런처에서 리소스를 다시 읽어** 브로커 빌드 SHA와 대조한다(P3·H8의 리소스 SHA 기록). |
| W4 | P5 `6d8d4ede`, 게임 `6e34cc8`, Android 후보 `0d82db26`·패키지를 workflow env에서 주입한다(`package_hockey_field.py`의 하드코딩 제거). **Android CI의 APK SHA·run·artifact는 그 run에서 읽은 값만 기록**한다. 읽기 전에는 `null`(대기)이며, 이 경우 키트 `Run` 단계가 기동을 거부한다(CI가 거부를 검증: `KIT.PENDING_GATE`). |
| W5 | 같은 run 안에서 `broker-p2-candidate.yml`(Windows+Linux, 실 P5 6d8d4ede 공정 시험 포함)과 `board-ui-p3-candidate.yml`을 `workflow_call`로 돌린 뒤에만 키트를 만든다(`needs`). |
| W6 | 네이티브 페어링(§2.3). 키트에 `hoja-board-dual-provision.exe`·`provision_pair_local.py`가 없다(CI 검사). |
| W7 | artifact 이름 `windows-school-kit-p4-TEST-NOT-RELEASE`. 출시판 아님. |
| H12 | `HOCKEY_FIELD_README.md`·`DUAL_FIELD_README.md`의 낡은 핀을 갱신했다. |

### 2.2 ADB 신뢰 관리·승인 인벤토리 준비 (§2.2 A5·A6, H1)
- `approvedADBInventory`는 **비어 있는 상태 그대로**다(등록은 별도 승인).
- `TestP4ADBInventoryFormat`: 키는 64자리 소문자 hex, 라벨은 `platform-tools <x.y.z> (approved <YYYY-MM-DD>, <승인자>)`, 버전당 1개. 필요 시 인벤토리를 JSON으로 내보낸다.
- `TestP4ADBInventoryNoRuntimeWriter`: 시험 외 소스가 인벤토리 map에 쓰기·삭제·clear를 하지 않음을 구문 트리로 검사한다(TOFU 없음).
- `.github/workflows/adb-inventory-verify.yml`: **수동 실행 전용**(A6). 공식 URL 형식, 두 번째 승인자가 따로 기록한 zip SHA256, 인벤토리 항목을 대조한다. adb.exe·`AdbWinApi.dll`·`AdbWinUsbApi.dll` SHA256을 기록만 한다(DLL 검증 확장 여부 H2는 미결정). **이번 작업에서 실행하지 않았다**(platform-tools 약관 동의는 사람이 한다, A2).
- 등록 절차는 배포 준비 §2.2 A1–A8 그대로다.

### 2.3 네이티브 페어링 통합 (R2, H7)
- 브로커 `--dual-native-pair`(`dual_native_pair.go`, `_windows.go`): 입력은 주소·지문·보드 ID·학급·일회용 코드·adb 경로/포트/지문(+선택 serial)·예비 경로 5필드. **토큰·boot·키·ADB PID는 입력으로 받지 않는다.**
  1. 승인 인벤토리 지문·경로·유일 loopback listener로 ADB 소유자를 찾는다(빈 인벤토리면 즉시 hold, 파일·요청 없음).
  2. serial이 비어 있으면 그 ADB의 유일한 인증 USB 기기에서 읽는다.
  3. 일회용 코드를 USB 경로로 P5에 제출 → 교사가 휴대폰에서 보드 ID를 비교·승인(115초) → 토큰 수령.
  4. 받은 자격으로 실시간 P5 boot를 읽고, 새 256비트 키로 양쪽 예비 경로 자료를 만든다.
  5. `p5-session.json`(소유자 전용 ACL, 1회) → `board.dat` → `dual.dat`(DPAPI) 순으로 기록한다. 실패하면 기동 가능한 프로필이 남지 않는다.
  - 출력은 고정 단계 표지와 보드 ID뿐이다(시험으로 확인: 토큰·코드·지문·키·JWT 미출력).
  - Auth 세션이 승인 창(115초)+여유보다 짧으면 코드를 쓰기 전에 거부한다(토큰 낭비 방지).
- 런처: 기존 트레이 항목 "멀티게임 메인 서버 연결"이 dual 학교 모드에서만 `HojaDualNativePairDialog`를 연다(항목 수·배치 불변, dual 모드에서 LAN 페어링은 원래 막혀 있음). 대화상자는 **런처에 내장된, SHA 검증된 브로커**만 실행하고 job object에 묶는다. adb.exe를 실행하지 않는다. 학급 이름 검사는 C#이 Go보다 엄격하다(U+FFFD·lone surrogate 거부).
- `가져오기 완료` 버튼은 교사 확인 후 **이 시험 프로필의 임시 전달 파일 `p5-session.json`만** 지운다. 운영 데이터·프로필 파일은 지우지 않는다.
- `Run-Dual-Isolated.ps1`: 네이티브 키트는 첫 실행(미페어링)을 허용하고, 부분 프로필은 거부(삭제 없음), 페어링 후에는 `-PhoneImportConfirmed`를 요구한다.

### 2.4 P5 반영 시험용 APK 후보 (H4)
- 기준 `c9387c4`에서 두 가지만 바꿨다: 내장 P5 `561c92c → 6d8d4ede`, 디버그 패키지 접미사 `.usbrelayschoollab → .usbrelayreviewlab`(기존 학교 시험 앱·상태를 덮어쓰지 않음).
- workflow가 P5·게임·Android 소스 커밋을 고정 검사하고 `HOJA_APK` annotation(APK·`libhoja_p5.so`·서명 인증서 SHA256)을 남긴다.
- 문서: Android 저장소 `docs/P5_REVIEW_GATE_TEST_APK.md`.

---

## 3. 배포 순서 제약 (변경 없음)
결과 확인 UI가 있는 Windows 키트를 먼저 또는 동시에, P5 6d8d4ede APK를 그 뒤에. 구 키트(e65a10f)와 새 P5 조합은 금지.

## 4. CI 결과 (GitHub runner 합성 환경, 학교 PC 실행 없음)

| run | 커밋 | 결과 |
|---|---|---|
| [50236353628](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50236353628) | fd14f15e | broker-suite(Windows·Linux)·board-ui·units success. hockey-launcher **failure**: 키트 검사는 모두 통과(HOJA_KIT 출력)했으나, 의도한 Run 거부 검사의 종료 코드 1이 단계 결과로 남은 **CI 구성 오류** → e6f23bd9에서 수정 |
| [50237692362](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50237692362) | e6f23bd9 | **6개 job 전부 success** (broker-suite Windows·Linux, board-ui node-units·windows-host-pipe, units, hockey-launcher) |

P4 시험 ID (모두 PASS):
- Linux(실 P5 6d8d4ede 공정): P4-NATIVE-PAIR-WRONG-PIN / -COMMIT / -NO-SECRET-OUTPUT / -CLASS-MISMATCH / -USB-LOST / -UNAPPROVED, P4-NATIVE-PAIR-INPUT / -PRECHECK, P4-ADB-INVENTORY-FORMAT / -NO-TOFU
- Windows: P4-NATIVE-PAIR-PROFILE / -UNAPPROVED-ADB(빈 인벤토리 → hold, 파일·요청 0), P4-NATIVE-PAIR-INPUT / -PRECHECK, P4-ADB-INVENTORY-FORMAT / -NO-TOFU
- 기존 P2·P3·E2E 시험 전체가 같은 run에서 함께 통과(회귀 없음).

키트 인벤토리 검증(run 50237692362, HOJA_KIT annotation):
- 런처 `bc30736436310489db93db31c7ef178ecf8bc5bce4f831d168725a12d5abf5ce`
- 내장 브로커 리소스(2개 동일) `c22e9cfcf374213574e4bf65a20dba0ad4d7312f487845536168c37e9dec6013` — 빌드된 런처에서 다시 읽어 대조
- field-inventory.json `b75d8074d0741352ce737cf23d3743876db6dea1c4f17a04d8d77a4fed82aa1e`
- P5 6d8d4ede, Android 0d82db26, APK SHA **PENDING**, nativePairing=true, 느슨한 exe 0, Python 0, brokerCommit=빌드 커밋, publishReady=false
- KIT.PENDING_GATE PASS(APK 미확정 키트는 Run 거부, 프로세스 미기동). Prepare·합성 학교 API·기존 overlay smoke 4종·Run-Hockey-Isolated CiSmoke 통과.
- 참고: 리소스 SHA가 첫 run(`0d884b0f…`)과 다르다. 브로커 소스는 같지만 Go가 VCS 커밋을 바이너리에 넣기 때문이다. **같은 커밋 2회 독립 빌드 일치(P2)는 아직 확인하지 않았다.**

Android APK 후보(`candidate/p5-review-apk-20261218` 0d82db26): push 완료. 저장소가 비공개라 익명 API·미로그인 브라우저로 CI 결과를 볼 수 없어 **CI 결과 미확인**이다. 확인되면 `HOJA_APK` annotation 값을 키트 workflow env(ANDROID_RUN·ANDROID_ARTIFACT·ANDROID_APK_SHA256)에 넣어 다시 빌드한다.

## 4A. APK 확정·패키지 신원·재현성 (최종 run)

Android 시험 APK CI(로그인 후 직접 확인, PO도 같은 값을 확인): [run 50235011044](https://github.com/xkdtndbrwk111-prog/HOJA-CLASSROOM-ANDROID/actions/runs/50235011044) **success**, 커밋 `0d82db26`, artifact `usb-relay-p5-review-TEST-NOT-RELEASE`(ID 17199516698), APK `fd4c5e6c696e326726faddb07cabba1df51394fb9af2633ecbfd89b0d60eb884`, `libhoja_p5.so` `a1e75715fe42b95f5e479fdd8d4e075cf46903b1f33f67b6fa3647165ea2107a`, 서명 인증서 `ee497c6146af09c988873e20a59a2d2ee70d1dca665e9c726be8370a4d6f920b`(CI 디버그 서명, 정식 서명 아님).

키트 workflow env에 run·artifact·APK SHA를 반영했다(`e596fcdf`). `ddfae72f`에서 검사 두 가지를 추가했다.

[run 50239621656](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50239621656) (`ddfae72f`): **6개 job 전부 success**.
- `KIT.PACKAGE_IDENTITY` PASS: 키트 `matchedCandidate` = 패키지 `kr.hoja.classroom.usbrelayreviewlab`, Android `0d82db26`, run 50235011044, artifact 17199516698, APK `fd4c5e6c…`, P5 `6d8d4ede`, 게임 `6e34cc8`.
- `KIT.REPRO_BROKER` PASS: 같은 커밋에서 GOCACHE를 분리한 독립 빌드 2회의 브로커 SHA가 같다(`54e1bb6d3c4737b3201517e80fb258de77f1e4b8957d995bf4ef79d5e402a5ad`). 커밋마다 브로커 SHA가 달라지는 것은 Go가 VCS 커밋을 바이너리에 넣기 때문이다(소스 무변경 run 간 차이의 원인).
- `KIT.REPRO_LAUNCHER` **다름(기록, 차단 아님)**: `db85c062…` vs `056c611e…`. 길이 같음, 46바이트 차이, 첫 위치 0x11397b3, PE 타임스탬프는 두 빌드가 같았다(같은 초). 원인 추정: 구형 csc(v4.0.30319)는 `/deterministic`이 없어 모듈 MVID GUID 등 메타데이터가 컴파일마다 바뀐다. 46바이트 전부를 항목별로 귀속하지는 않았다(미확인). 소스·내장 브로커 리소스는 동일하다. 따라서 런처는 "재빌드 해시 일치"로 검증할 수 없고, **CI 산출물 자체의 SHA(키트 인벤토리)로 고정**해야 한다.
- 최종 키트: 런처 `db85c0625a51320ada4556388c9d7c2ef9630ae37a762c2749cb3c8c1fd3b516`, 브로커 리소스 `54e1bb6d…`, field-inventory.json `745a19da32fa296ac383dc3ce89b58b9c7ea32caaeb8ec94adf62538836ec926`, nativePairing=true, 느슨한 exe 0, Python 0.
- APK 값이 들어갔으므로 `KIT.PENDING_GATE`는 이 run에서 돌지 않는다(대기 키트의 Run 거부는 run 50237692362에서 PASS).

## 5. 잔여 HOLD (배포 준비 §5 기준 갱신)

| # | 상태 |
|---|---|
| H1 | **유지**. 인벤토리 비어 있음. 형식 시험·TOFU 금지 시험·수동 검증 job은 준비됨. 실제 해시 등록은 별도 승인(A1–A7). |
| H2 | 유지. DLL 해시는 검증 job이 기록만 함. 확장 여부·설치 위치 정책은 GPT·PO 결정. |
| H3 | **해소(후보 브랜치)**. 키트 workflow가 이 커밋·P5 6d8d4ede를 가리키고, 키트와 시험 근거가 한 run에 묶임. 브로커 커밋 메타데이터 수정. |
| H4 | **해소(시험 후보)**. APK CI success, 키트와 패키지 신원 일치 검증. 설치·실기·정식 서명은 별도 승인. |
| H5 | 유지. 배포 순서(Windows 키트 먼저) 승인 필요. |
| H6 | 유지. 운영 사본 점검·안내 UI 미결. |
| H7 | **해소(후보)**. 네이티브 페어링, 키트에 느슨한 exe·Python 없음. 실기 페어링은 미시험. |
| H8 | 부분. 리소스 SHA 기록·대조는 됨. 런타임 추출(R1) 자체는 그대로. |
| H9 | 유지. 서명·V3 정상 검사 미실시(학교 IT). |
| H10 | 유지. 실기(물리 USB·22인·재부팅·실제 페어링) 미실시. |
| H11 | 유지. 클라우드 복구 구현은 별도 승인. |
| H12 | **해소(후보)**. README 핀 갱신. |
| H13 | 유지. adbPin 교체 절차 미설계. |
| H14 (신규) | 브로커 재현성 PASS. **런처는 재빌드 비결정적**(구형 csc). 해제 조건: deterministic 지원 컴파일러로 전환할지, CI 산출물 SHA 고정으로 갈지 GPT·PO 결정. 46바이트 차이 항목별 귀속은 미확인. |
| H15 (신규) | 네이티브 페어링의 교사 입력(주소·지문·학급 ID)은 휴대폰 화면 값을 손으로 옮긴다. QR 방식(PO 2026-12-17 결정)은 이번 범위 밖. |


가정 실기 시험 인수인계: [HOJA_HOME_FIELD_HANDOFF_20261218.md](HOJA_HOME_FIELD_HANDOFF_20261218.md)
