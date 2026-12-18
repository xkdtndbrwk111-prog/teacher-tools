# HOJA 가정 실기 시험 인수인계 (2026-12-18, 학교 PC 작업 종료)

연결 문서: [HOJA_CLAUDE_HANDOFF_20261218.md](HOJA_CLAUDE_HANDOFF_20261218.md) (전체 제한 사항·P1~P3) → [HOJA_P4_KIT_INTEGRATION_20261218.md](HOJA_P4_KIT_INTEGRATION_20261218.md) (P4 키트·APK·CI 상세) → 이 문서 (가정 실기 시험 준비).

이 문서는 **시험 준비 안내**다. 여기 적힌 실기 시험은 아직 한 번도 수행되지 않았다(NOT TESTED). 각 단계는 PO 승인 후에만 진행한다. 이 저장소는 공개 저장소이므로 바이너리·APK·토큰·시리얼·개인정보는 여기에 올리지 않는다.

## 0. 현재 개발 완료 범위

- P1~P3, 후속 E2E: 완료(이전 계정, `HOJA_CLAUDE_HANDOFF_20261218.md`).
- P4(이번 세션, 독립 후보 브랜치만):
  - Windows 키트 workflow 재지정: 브로커 1회 빌드 → 두 내장 리소스, P5 `6d8d4ede` 고정, 리소스 SHA 역검증, 브로커·UI 스위트가 같은 run에서 통과해야 키트 생성.
  - ADB 신뢰 관리: 승인 인벤토리 형식 검사·런타임 기록 금지(TOFU 금지) 테스트, 수동 전용 공식 zip 대조 workflow(미실행). **승인 인벤토리는 비어 있다.**
  - 네이티브 페어링: 트레이 "멀티게임 메인 서버 연결" → 런처 내장 브로커 `--dual-native-pair`. 느슨한 exe·Python 제거.
  - 시험용 APK 후보: P5 `6d8d4ede` 내장, 별도 패키지 `kr.hoja.classroom.usbrelayreviewlab`.
  - 패키지 신원 검사 PASS, 브로커 재현성 PASS, 런처 재빌드 해시 불일치(구형 csc, 기록됨).
- **구현되지 않음(시험 대상 아님):** 클라우드 복구 기능(H11), QR 페어링(H15), 두 대 이상 서버폰, 정식 서명·정식 배포.

## 1. 브랜치와 전체 커밋 SHA (모두 원격과 일치 확인, 미커밋·미푸시·stash 없음)

teacher-tools (`xkdtndbrwk111-prog/teacher-tools`, 공개)

| 용도 | 브랜치 | 커밋 |
|---|---|---|
| **P4 Windows 키트 (최신)** | `candidate/windows-kit-p4-20261218` | `ddfae72f4ea98f6fc6a3a8807287089b52b340af` |
| 검증·문서 | `claude/broker-validation-plan-20261217` | 이 문서 커밋(아래 §9의 최종 SHA) |
| P2+P3 통합(키트 기반) | `integration/p2-p3-20261218` | `a4898e8fb34f292f6c069d598b736a55a55fba15` |
| 브로커 P2 | `candidate/broker-p2-20261218` | `eac6ca5b7c9113fc95c413f10276dbf18721f271` |
| 보드 UI P3 | `candidate/board-ui-p3-20261218` | `ce862e1002b90a62eaa24d7ccfaf96c3972e6db0` |
| P5 결과 확인 관문 | `candidate/p5-review-gate-20261218` | `6d8d4ede16b7dfa32ee99bb73745f3c731303d99` |
| E2E | `candidate/e2e-p3-20261218` | `a4898e8fb34f292f6c069d598b736a55a55fba15` |

HOJA-CLASSROOM-ANDROID (`xkdtndbrwk111-prog/HOJA-CLASSROOM-ANDROID`, **비공개**)

| 용도 | 브랜치 | 커밋 |
|---|---|---|
| **P5 결과 확인 관문 시험 APK** | `candidate/p5-review-apk-20261218` | `0d82db263dbf235d1794446bdd5427533266ed2e` |

hoja-minigames: 이번 P4에서 변경 없음. 키트·APK가 고정한 게임 커밋은 `6e34cc8b7b66d7ccac8f2731b22993daf4123386`.

`main`(teacher-tools·Android·minigames), 동결 후보(e65a10f, 561c92c, 94de67d, 1e4f826, main e59b2384), 기존 운영판·APK·운영 데이터는 변경하지 않았다. 학교 PC의 로컬 `main` 사본은 원격보다 뒤에 있을 뿐(다른 사람 커밋) 로컬 변경은 없다.

## 2. CI 실행과 결과

| Run | 대상 | 결과 |
|---|---|---|
| [teacher-tools 50239621656](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50239621656) | 키트 `ddfae72f` | **success, 6/6 job**. KIT.PACKAGE_IDENTITY PASS, KIT.REPRO_BROKER PASS, KIT.REPRO_LAUNCHER 다름(경고) |
| [teacher-tools 50237692362](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50237692362) | 키트 `e6f23bd9` (APK 대기판) | success 6/6, 대기 키트 Run 거부 PASS |
| [Android 50235011044](https://github.com/xkdtndbrwk111-prog/HOJA-CLASSROOM-ANDROID/actions/runs/50235011044) | APK `0d82db26` | **success** |
| Android 50235011053 | 같은 커밋 일반 CI(ci.yml) | success |

## 3. 시험용 파일 (다운로드 주소·SHA256)

CI 아티팩트는 GitHub 로그인 필요. 만료 전에 집에서 직접 받는다.

### 3.1 Windows 키트 (최신, 우선 사용)

- 이름: `windows-school-kit-p4-TEST-NOT-RELEASE`, Artifact ID **17200669485**, 13,359,244 bytes
- 받는 곳: https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50239621656/artifacts/17200669485
- 아티팩트 zip digest: `sha256:9c1e0961566f39caf958ea47ba2ac702df1091dc5549573cdeb5a2be21ef12c5`
- **만료: 2027-01-01T06:28:36Z**
- 키트 내부 값(HOJA_KIT 주석): 런처 `db85c0625a51320ada4556388c9d7c2ef9630ae37a762c2749cb3c8c1fd3b516`, 내장 브로커 리소스 2개 모두 `54e1bb6d3c4737b3201517e80fb258de77f1e4b8957d995bf4ef79d5e402a5ad`, `field-inventory.json` `745a19da32fa296ac383dc3ce89b58b9c7ea32caaeb8ec94adf62538836ec926`, nativePairing=true, 느슨한 exe 0, Python 0.
- 파일별 해시 목록 = 키트 안의 `field-inventory.json`(파일 경로·SHA256·embeddedResources·matchedCandidate). 압축을 푼 뒤 이 파일의 SHA부터 위 값과 대조하고, 이어서 각 파일을 대조한다.
- 들어 있는 스크립트·문서: `Run-Dual-Isolated.ps1`(Prepare/Run), `DUAL_FIELD_README.md`, `WINDOWS_FIELD_RUN.md`, `HOCKEY_FIELD_README.md` 등. 원본은 키트 브랜치 `tools/hockey-board-candidate/native-launcher/`.

### 3.2 Android 시험 APK

- 이름: `usb-relay-p5-review-TEST-NOT-RELEASE`, Artifact ID **17199516698**, 약 24.7 MB
- 받는 곳: https://github.com/xkdtndbrwk111-prog/HOJA-CLASSROOM-ANDROID/actions/runs/50235011044/artifacts/17199516698
- 아티팩트 zip digest: `sha256:d448da202c7821815bec6bb886e2e8256e6ce91c9e808684a37e22e118d4d0d9`
- **만료: 2026-12-25T05:52:37Z (2026-12-25 14:52:37 KST)**. 2026-12-18 GitHub Actions artifact metadata에서 직접 확인(기존 추정 정정).
- APK SHA256 `fd4c5e6c696e326726faddb07cabba1df51394fb9af2633ecbfd89b0d60eb884`
- `libhoja_p5.so` SHA256 `a1e75715fe42b95f5e479fdd8d4e075cf46903b1f33f67b6fa3647165ea2107a`
- 서명 인증서 SHA256 `ee497c6146af09c988873e20a59a2d2ee70d1dca665e9c726be8370a4d6f920b` (CI 디버그 서명, 정식 아님)
- 패키지 `kr.hoja.classroom.usbrelayreviewlab` — 기존 학교 시험 APK(`...usbrelayschoollab`)·운영 앱과 다른 ID이므로 함께 설치돼도 덮어쓰지 않는다. 설치 전 `aapt dump badging` 또는 휴대폰 설치 화면에서 패키지명을 확인한다.
- 소스: Android `0d82db26`, P5 `6d8d4ede`, 게임 `6e34cc8b`. 아티팩트에 SHA256SUMS·signer·manifest 기록이 있으면 위 값과 대조한다(아티팩트 내부 구성은 학교에서 열어 보지 않았다: 미확인).

### 3.3 ADB

- 현재 승인 인벤토리(`approvedADBInventory`): **비어 있음**. 비어 있으면 네이티브 페어링이 ADB 단계에서 거부된다(의도된 HOLD H1).
- 공식 Android SDK Platform-Tools는 `dl.google.com` 공식 경로에서만 받는다. 다운로드 시 Google 약관 동의가 필요하므로 **사람이 직접** 받는다. 학교에서는 받지 않았다.
- 검증 자료: `adb.exe`, `AdbWinApi.dll`, `AdbWinUsbApi.dll`의 SHA256, 버전(`adb version`), zip SHA256. 키트 브랜치의 수동 workflow `.github/workflows/adb-inventory-verify.yml`(workflow_dispatch: version, zip_url, expected_zip_sha256)이 공식 zip을 받아 세 파일 해시를 기록한다.
- 인벤토리 등록(해시를 소스에 넣는 커밋)은 **별도 승인(H1)**. 자동 등록·최초 사용 신뢰는 하지 않는다. DLL 해시 검증 여부와 설치 위치 규칙은 H2 결정 대기.

## 4. 로컬에만 있는 자료 (학교 PC, 이동하지 않음)

`hoja\toolchain`, `build-lp`, `field-usbonly`, `perf`, `shots`, 기기 시리얼이 든 `ui.sh`, `TeacherToolsLocal` zip, 이전 계정 `.claude` 자료. 인수인계 문서 기준으로 삭제·실행·업로드 금지이며, **시험에 필수인 자료는 없다**(모든 소스·문서는 GitHub에 있음, 바이너리는 CI에서 다시 받음). 학교 PC의 worktree(`tt-validation`, `cand-*`, `apk-p4`)는 모두 원격과 같다.

## 5. 집에서 새로 확보할 것

1. Windows 키트 아티팩트 17200669485 (§3.1)
2. Android APK 아티팩트 17199516698 (§3.2)
3. 공식 Platform-Tools(약관 동의는 본인이) (§3.3)
4. 소스: `git clone` (§6)
5. 승인된 시험 relay JSON(5개 필드: endpoint, publishable, session, boardJwt, p5Jwt) — 비밀정보이므로 문서·채팅·이동 폴더에 넣지 않고 집에서 별도 승인 경로로만 받는다.

## 6. 집 Windows PC 환경과 복원 명령

필요: Git for Windows, Windows PowerShell 5.1(기본 포함), 브라우저(GitHub 로그인), 7-Zip 또는 기본 압축 해제, USB 케이블, S25(전용 시험 휴대폰). 빌드는 GitHub CI에서만 한다는 원칙을 그대로 유지하면 Go·.NET SDK·Node는 필요 없다. Android `adb`만 공식 Platform-Tools로.

```powershell
git clone https://github.com/xkdtndbrwk111-prog/teacher-tools.git
```
```powershell
git -C teacher-tools worktree add ..\cand-p4 candidate/windows-kit-p4-20261218
```
```powershell
git -C teacher-tools worktree add ..\tt-validation claude/broker-validation-plan-20261217
```
```powershell
git clone -b candidate/p5-review-apk-20261218 https://github.com/xkdtndbrwk111-prog/HOJA-CLASSROOM-ANDROID.git apk-p4
```

## 7. 실기 시험 절차 (모두 NOT TESTED, 단계별 PO 승인)

### 7.0 시작 전 공통

- 기존 호자보드와 격리: 운영 보드를 종료한 상태에서, 동기화되지 않는 로컬 폴더(OneDrive 등 밖)에 키트를 풀고 `Run-Dual-Isolated.ps1 -Stage Prepare`가 만드는 **새 시험 루트**만 쓴다. 기존 `board.dat`·`intent.dat`·원장·결과 파일은 열거나 옮기거나 지우지 않는다. 시험 루트는 시험마다 새로 만들고 재사용하지 않는다.
- 휴대폰: 시험 APK(별도 패키지)만 쓰고 운영 앱은 건드리지 않는다. 실제 학생 명단·운영 데이터 사용 금지(합성 참가자만).
- 백신: 집 PC 백신이 파일을 격리하면 복원·예외 등록을 하지 않고 중단·기록한다.
- 증거: 시험마다 시각, 커밋·SHA, 화면 사진(개인정보 없이), 보드 로그 경로를 기록한다.

### 7.1 파일 검증

1. 키트 zip → 압축 해제 → `field-inventory.json` SHA가 `745a19da…`인지 확인 → 각 파일 SHA 대조 → `matchedCandidate.androidApkSha256`이 `fd4c5e6c…`인지 확인.
2. APK SHA256 `fd4c5e6c…`, 패키지명, 서명 인증서 `ee497c61…` 확인.
3. Platform-Tools zip·`adb.exe`·DLL 해시를 기록 → **H1 승인을 받아** 인벤토리 커밋 → CI가 새 키트를 만들면 그 키트로 다시 1번부터. (인벤토리가 비어 있는 현재 키트로는 페어링이 ADB 단계에서 거부되는 것이 정상.)

### 7.2 적용 순서

Windows 키트 먼저(결과 확인 UI 포함) → APK 설치(별도 승인, 일반 설치 화면 사용. ADB install 금지) → 페어링.

### 7.3 S25 최초 등록과 네이티브 페어링

1. 휴대폰 USB 디버깅 RSA 승인(일반 승인 창). 무선·TCP 디버깅 금지, 휴대폰 한 대만 연결.
2. 승인된 `adb.exe`가 `127.0.0.1:5037` 단일 서버로 떠 있는지 확인.
3. `.\Run-Dual-Isolated.ps1 -Stage Run -TrialRoot "<Prepare가 출력한 경로>"` (첫 실행, 미페어링).
4. 트레이 → "멀티게임 메인 서버 연결" → 대화상자에 P5 주소(:28864), 인증서 SHA-256, 보드 ID, 반 ID·이름, 일회용 코드, adb.exe 위치, 시험 relay JSON 입력(휴대폰 화면의 값을 손으로 옮겨 적음, H15).
5. 휴대폰에 표시된 보드 ID가 대화상자 값과 같은지 비교 → 115초 안에 승인 → `DUAL_NATIVE_PAIR_COMMITTED` 확인.
6. `p5-session.json`을 앱 내 파일 선택기로 가져오기(ADB shell/파일 전송 금지) → 케이블 연결 상태에서 boot 일치 확인 → "가져오기 완료".
7. 보드 종료 → `-PhoneImportConfirmed`를 붙여 다시 Run.

### 7.4 USB 분리·재연결

경기 중 케이블 분리 → 교사 메시지 최소, 게임 계속, QR·상세 숨김 → 재연결 → 같은 방·boot·결과 복원, 지연된 옛 명령 거부, 애매한 수신은 읽기 전용(재실행 없음) 확인. 재연결 지연 시간 기록.

### 7.5 Windows·서버폰 재시작

보드 정상 종료 후 Windows 재시작 → 같은 시험 루트로 `-PhoneImportConfirmed` Run → 재페어링 없이 연결되는지. 서버폰(P5) 재시작 → boot 변경을 보드가 감지하고 옛 boot의 명령을 거부하는지. 기대와 다르면 중단.

### 7.6 Supabase 전환·복귀 (구현된 범위만)

구현됨: USB 정상 ↔ 시험 relay 전환과 복귀(P2 자동 조정자), 전환 중 클라우드 요청 수 기록. 시험: USB 분리 시 relay로 전환, 재연결 시 USB로 복귀, 정상 USB 상태에서 새 클라우드 애플리케이션 교환이 없는지. **클라우드 복구(H11)는 미구현이므로 시험하지 않는다.** 인증 만료·네트워크 정책·예상치 못한 실제 데이터가 보이면 중단.

### 7.7 퍼즐버블·에어하키 실경기

합성 참가자 2명으로 버블 1경기, 하키 1경기. 22명·하키 11경기 용량 시험은 별도 승인.

### 7.8 결과 확인과 연속 경기 개설

경기 종료 → P5 결과 확인 관문(`6d8d4ede`)에서 결과 확인 → 확인 전에는 다음 경기 개설이 막히는지, 확인 후 같은 반으로 다음 경기 개설이 되는지, 코인 픽스처가 실제 원장으로 취급되지 않는지(`WINDOWS_FIELD_RUN.md`).

### 7.9 실패 시

즉시 중단(새 시도 금지) → 화면·시각·로그 경로·SHA 기록 → 보드 정상 종료 → 시험 P5 정지 → 시험 루트는 **삭제하지 않고** 보존(검토 후 승인받아 제거) → 운영 데이터는 어떤 경우에도 정리·초기화·삭제하지 않음 → 결과를 이 검증 브랜치 문서에 기록(개인정보·비밀 제외).

## 8. 미완료 작업과 별도 승인 사항

| ID | 내용 | 필요한 것 |
|---|---|---|
| H1 | ADB 승인 해시 등록 | PO 별도 승인. 공식 zip 확보(약관 동의는 본인) |
| H2 | DLL 해시 검증 여부, adb 설치 위치 규칙 | PO/GPT 결정 |
| H5 | 배포 순서(Windows 키트 먼저) 승인 | PO |
| H6 | 운영 P5 데이터 사본 점검, 미확인 옛 방 교사 안내 | PO/GPT |
| H8 | 런처가 브로커를 런타임에 추출 | 결정 대기 |
| H9 | 정식 서명, V3 검사 | 학교 IT |
| H10 | 실기 시험(이 문서 §7 전체) | PO 승인 |
| H11 | 클라우드 복구 구현 | 별도 승인(미구현) |
| H13 | 재페어링 없이 저장된 ADB 해시 변경 | 결정 대기 |
| H14 | 런처 재빌드 비결정성(구형 csc) | deterministic 컴파일러 전환 vs CI 산출물 SHA 고정 결정 |
| H15 | QR 페어링 | 범위 밖 |

정식 배포, 학교 설치·실행: 별도 승인.

## 9. 새 Claude Code 세션 시작 지시문 (집 PC)

```text
HOJA 가정 실기 시험 준비를 이어받는다.
GitHub: xkdtndbrwk111-prog/teacher-tools, 검증 브랜치 claude/broker-validation-plan-20261217.
먼저 docs/HOJA_HOME_FIELD_HANDOFF_20261218.md를 읽고, 이어서 HOJA_P4_KIT_INTEGRATION_20261218.md와 HOJA_CLAUDE_HANDOFF_20261218.md의 제한 사항을 읽는다.
최신 후보: 키트 candidate/windows-kit-p4-20261218 @ ddfae72f (CI 50239621656, artifact 17200669485),
APK candidate/p5-review-apk-20261218 @ 0d82db26 (CI 50235011044, artifact 17199516698, APK SHA256 fd4c5e6c…).
P1~P4는 완료됐다. 완료 작업을 반복하지 않는다.
이번 범위: 아티팩트 확보와 SHA256 대조, 시험 환경 격리 준비, ADB 공식 파일 해시 기록. 실기 시험(§7)은 단계마다 내 승인을 받은 뒤 진행한다.
ADB 승인 해시 등록(H1), APK 설치, 클라우드 복구 구현, 정식 배포는 별도 승인 대상이다. 약관 동의와 비밀번호·토큰 입력은 내가 직접 한다.
main, 동결 후보, 기존 운영판·APK, 운영 데이터는 변경하지 않는다. 독립 후보 브랜치에만 커밋하고 main에 병합하지 않는다.
비밀정보·기기 시리얼·학생 정보는 문서와 커밋에 넣지 않는다. 검증되지 않은 것은 PASS로 표시하지 않는다.
작업이 끝나면 커밋·CI·잔여 HOLD를 종합 보고한다.
```

## 10. 학교 PC 종료 시점 확보 상태

- 확보함(이동 폴더 `HOJA_HOME_FIELD_20261218`, 학교 PC `Downloads\클로드\hoja\` 아래, ZIP `HOJA_HOME_FIELD_20261218.zip`): 문서 3종, `ARTIFACTS_TO_DOWNLOAD.txt`(주소·ID·만료·SHA256), 키트 스크립트·README(`Run-Dual-Isolated.ps1`, `DUAL_FIELD_README.md`, `WINDOWS_FIELD_RUN.md`, `HOCKEY_FIELD_README.md`, `adb-inventory-verify.yml`, 모두 키트 브랜치 `ddfae72f` 원본), `SHA256SUMS.txt`.
- **미확보:** Windows 키트 아티팩트, Android APK 아티팩트, Platform-Tools. 학교 PC 내장 브라우저가 재시작되며 github.com 접근이 거부돼 내려받지 못했다. 바이너리는 학교 PC에 받지도, 압축 해제하지도, 실행하지도 않았다. 집에서 §3 주소로 받는다. 실제 만료: APK 2026-12-25 14:52 KST, Windows 2027-01-01 15:28 KST. 두 artifact의 ID·digest·크기·head SHA는 2026-12-18 GitHub metadata에서 대조했으며, 실제 파일 다운로드·압축 검사·설치는 아직 미실시.
- **갱신(집 PC, 2026-12-18):** 두 아티팩트 다운로드·SHA256 대조와 Platform-Tools 해시 기록 완료 → [HOJA_HOME_ARTIFACT_VERIFY_20261218.md](HOJA_HOME_ARTIFACT_VERIFY_20261218.md). 설치·실기 시험·H1 등록은 미실시.
