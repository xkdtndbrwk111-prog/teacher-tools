# HOJA Windows 보드 키트 배포 준비·호환성 감사 — 2026-12-18 KST

상태: **문서·정적 분석만.** 작성 Claude Code. 학교 Windows PC에서 읽기 전용으로 분석했다.
이번 작업에서 하지 않은 것:
- 빌드·실행: go, node, csc, python, PowerShell 스크립트, toolchain 모두 실행하지 않았다.
- 변경: workflow·소스를 수정하지 않았고 커밋하지 않았다. 네트워크도 쓰지 않았다.
- 보안 설정: V3 설정이나 검역소를 건드리지 않았다.

아래 판정은 모두 소스·workflow 인용이다. 새로 실행해서 얻은 PASS는 없다. "미확인"으로 적은 항목은 추정하지 않았다.

기준 커밋:

| 구분 | 브랜치 / 경로 | 커밋 |
|---|---|---|
| 통합 후보 (브로커·UI) | `integration/p2-p3-20261218` | `0bc80184` |
| P5 후보 | `candidate/p5-review-gate-20261218` | `ea3d3c3c` |
| 런처 C# | `tools/webview-lab` | `1e4f826` |
| 현재 학교 키트 | Windows `e65a10f` + 버블 브로커 P5 계열 `94de67d` + P5 `561c92c` / Android `c9387c4` | CI 49922289438, artifact 17057071384 (CURRENT.md:26) |

경로 약어:
- `WF` = `.github/workflows/`
- `HL` = `tools/hockey-board-candidate/native-launcher/`
- `NB` = `tools/hockey-board-candidate/native-broker/internal/nativeboard/`
- `M76` = `tools/multigame76/`
- `P5` = `tools/serverpool-p5/`
- `LS` = `launcher-src/tools/webview-lab/`

---

## 1. 최종 Windows 키트 구성 후보표

### 1.1 학교 키트를 만드는 workflow
학교 키트를 만드는 workflow는 **`WF/usb-auto-private-relay-windows.yml`**(이하 SCHOOL)이다.
- 실행 조건: `candidate/windows-school-matched-20261217` 브랜치에 push될 때만 돈다(SCHOOL:3-4).
- integration 브랜치에서는 돌지 않는다. integration의 `board-ui-p3-candidate.yml`과 `broker-p2-candidate.yml`은 placeholder 리소스로 **컴파일만 확인**하고 키트를 만들지 않는다(board-ui-p3-candidate.yml:104-107, 117).

같은 빌드 블록을 가진 다른 workflow도 있다. 셋 다 버블 브로커를 `94de67d`로 고정하고 있으며, 학교 키트 대상은 아니다.

| workflow | 실행 브랜치 | 산출물 |
|---|---|---|
| `usb-only-board.yml` | `candidate/usb-only-coldstart-20261216` (:4) | USB 전용 키트 (:53, :88-90) |
| `dual-native-launcher.yml` | `candidate/native76-private-realtime-20261214` (:4) | — |
| `hockey-board-native-candidate.yml` | `claude/hockey-board-native-20261214` (:4) | — |

### 1.2 키트 구성물
SCHOOL `hockey-launcher` job 기준이다.

| # | 키트 내 파일 | 종류 | 소스 경로 | 후보 커밋 | 생성 단계 | 현재 키트 대비 변경 |
|---|---|---|---|---|---|---|
| 1 | `payload/bin/HOJA-Native-Launch-Lab.exe` | 런처 (.NET 4 WinExe, 미서명) | `LS/host.cs`, `native-share-input.cs`, `field-provider-policy.cs`, `native-launch.cs` → `M76/patch_native_launcher.py` → `HL/patch_hockey_launcher.py` 생성본, `M76/native-webview-pipe.cs`·`native-pair-dialog.cs`·`native-embedded-broker.cs`, 생성된 `hockey-*.cs` 3종 | 런처 `1e4f826`, M76·HL은 **0bc80184** | SCHOOL:75-78 패치, :88-104 csc | pipe·UI 변경을 반영해 다시 빌드한다(F7 Job object, F8 `confirm-result-review`, F9 open-linked; `git diff e65a10f 0bc80184 -- tools/multigame76 HL`). |
| 1a | └ 리소스 `Hoja.NativeBoard.Broker` | 버블 브로커 PE | **현재:** P5 저장소 `94de67d`의 `tools/serverpool-p5/cmd/boardnative` | 현재 `94de67d` | SCHOOL:48-51 checkout, :82-83 `go build`, :104 `/resource:` | **계획:** e65a10f 계열(0bc80184) 브로커로 바꾼다. workflow 수정이 필요하다(§1.4). |
| 1b | └ 리소스 `Hoja.NativeBoard.HockeyBroker` | 하키/dual 브로커 PE | `tools/hockey-board-candidate/native-broker/cmd/boardnative` | workflow 자신의 커밋(`GITHUB_SHA`), 후보는 **0bc80184** | SCHOOL:84-85, :104 | e65a10f에서 0bc80184로 바뀐다. 변경분은 F0–F8과 `adb_inventory.go`(비어 있음)이다. |
| 2 | `hoja-board-dual-provision.exe` (키트 루트, 느슨한 파일) | 1b와 같은 바이트 | 1b와 같음 | 1b와 같음 | `HL/package_hockey_field.py:32-34`, SCHOOL:115에서 4번째 인자로 전달 | V3가 격리한 파일이 이 형태다. R2(네이티브 페어링으로 일원화) 결정 전까지는 키트에 그대로 남는다. |
| 3 | `provision_pair_local.py` | 페어링 보조 스크립트 | `tools/hoja-private-relay-trial/provision_pair_local.py` | 0bc80184 트리 | package_hockey_field.py:35 | 변경 없음. **학교 PC에는 Python이 없다**(검증 계획 §6.1). |
| 4 | `payload/local/TeacherToolsLocal/dashboard.html`, `release.json`, `update-ui.js` | 교사 화면 HTML/JS | `HL/build-hockey-pilot.py` → `M76/build-release-pilot.py`. 기준 ZIP에 M76·하키 JS(`room-workspace.js`, `native-room-adapter.js`, `hockey-workspace.js` 등)를 합친다. | 0bc80184 | SCHOOL:79-81 | F8 결과 확인 버튼(`room-workspace.js`·`hockey-workspace.js` diff)과 22석 반영으로 다시 생성한다. |
| 5 | `payload/bin/Microsoft.Web.WebView2.Core.dll` (603,712 B), `WinForms.dll` (38,488 B), `WebView2Loader.dll` (165,968 B) | Microsoft 재배포 DLL | 기준 ZIP `stable/native-v2/HOJA-NativeOnly-1.66.75.zip` (SHA `25dac8c7…`, SCHOOL:66) | 1.66.75 고정 | SCHOOL:67 압축 해제 → package_hockey_field.py:7 복사 | 변경 없음. 원본은 `stable/native-v2/latest.json`의 payload manifest. |
| 6 | `payload/bin/HOJA-Native-Server.exe`, `LICENSE.txt`, `local/TeacherToolsLocal/*` 나머지(coins.js 등) | 기존 1.66.75 | 기준 ZIP | 1.66.75 | 위와 같음 | 변경 없음. 전체 33개를 검사한다(package_hockey_field.py:22, Setup.exe 제외). |
| 7 | `Run-Hockey-Isolated.ps1`, `Run-Isolated-Field.ps1`, `Run-Dual-Isolated.ps1`, `HOCKEY_FIELD_README.md`, `DUAL_FIELD_README.md`, `WINDOWS_FIELD_RUN.md` | 현장 스크립트·문서 | `HL/`, `M76/Run-Isolated-Field.ps1` | 0bc80184 | package_hockey_field.py:26-28, 36-37 | 내용은 변경 없음. 다만 HOCKEY_FIELD_README.md:23-25의 **고정 핀 기재(7bbbde4, e6c1902)가 낡았다**. 문서 수정이 필요하다. |
| 8 | `field-inventory.json` | 인벤토리 | package_hockey_field.py:23-24, 38-41 | — | SCHOOL:115 | `matchedCandidate.p5Commit=561c92c`, `androidCommit=c9387c4`가 하드코딩돼 있다(:39). SCHOOL:131이 이 값을 검사한다. |

**확인된 런타임 사실:** dual 학교 모드는 `dual-transport-trial.flag`와 `multigame-candidate.flag`를 켠다.
- 이 모드에서는 버블 게임도 **`HojaHockeyEmbeddedBroker`(1b)**로 실행된다(HL/patch_hockey_launcher.py:131-138).
- 리소스 1a(94de67d)는 dual 모드에서 추출·실행되지 않는다. dual 플래그가 없는 `multigame-native-profile` 경로에서만 쓰인다(:139-141).
- Run-Dual-Isolated.ps1:80은 hockey 플래그를 만들지 않는다.

따라서 1a는 현재 학교 dual 운영에서 **실행되지 않는 내장 PE**다. 이로써 검증 계획 §6.4 R3/U11에 대한 정적 답을 얻었다. 실기 확인은 아직 하지 않았다.

### 1.3 출처 메타데이터 결함 (정적 발견)
- `HL/hockey_overlay_inventory.py:12`는 `brokerCommit="219d3d3c…"`를 **하드코딩**한다.
  - 그런데 SCHOOL은 버블 브로커를 `94de67d`로 빌드한다(:50, :83).
  - 그래서 `overlay-NOT-RELEASE.json`과 `field-inventory.json`의 `brokerCommit`이 실제 버블 브로커 출처와 다르다.
  - `hockeyBrokerSource`는 `teacher-tools@$GITHUB_SHA/...`로 정확하게 기록된다(SCHOOL:106).
- 내장 리소스 1a·1b의 SHA는 인벤토리에 기록되지 않는다.
  - 런처 exe SHA 하나에만 묶여 있다(native-embedded-broker.cs:8-10은 리소스 자체 SHA로 추출 폴더를 만든다).
  - 독립 대조를 하려면 CI step에서 두 리소스의 SHA를 따로 기록해야 한다(검증 계획 §6.3 S1).

### 1.4 향후 키트 빌드에 필요한 workflow 수정 (제안만, 미적용)

| # | 대상 | 수정 내용 |
|---|---|---|
| W1 | SCHOOL:3-4 | 후보 브랜치 또는 단일 release-candidate 브랜치를 트리거에 추가한다. 현재 브랜치는 e65a10f 고정이다. |
| W2 | SCHOOL:48-51, :82-83 | `p5-source@94de67d` checkout과 버블 빌드를 제거한다. `tools/hockey-board-candidate/native-broker`에서 한 번만 빌드한다. 같은 exe를 `Hoja.NativeBoard.Broker`와 `…HockeyBroker` 양쪽에 넣거나, R3 결정에 따라 1a를 제외한다. 1a를 빼면 non-dual 경로가 `Broker resource missing`으로 실패한다(native-embedded-broker.cs:9). 따라서 학교판에서 non-dual 플래그 경로를 막을지 함께 결정해야 한다. |
| W3 | `HL/hockey_overlay_inventory.py:12` | `brokerCommit` 하드코딩을 인자로 바꾸고, 리소스 2종의 SHA를 기록한다. |
| W4 | SCHOOL:16, :131, `package_hockey_field.py:39` | P5를 `561c92c`에서 **ea3d3c3c**로 바꾼다. Android 커밋, APK SHA, run, artifact ID도 새 APK 값으로 바꾼다. **ea3d3c3c를 담은 APK 빌드는 아직 없다**(Android 저장소에서는 미확인). |
| W5 | SCHOOL:57-59 | Windows `go test`는 이미 실행 중이다. 여기에 P2 수용 시험(`broker-p2-candidate.yml`)과 UI 하네스(`board-ui-p3-candidate.yml` windows-host-pipe)를 같은 run에서 돌려야, 키트와 시험 근거가 한 run에 묶인다. |
| W6 | — | R2 결정(느슨한 `hoja-board-dual-provision.exe`와 `.py` 유지 여부)을 반영한다. 학교 PC에 Python이 없으므로 현재 페어링 경로는 실행이 불가능하다(검증 계획 §6.1). |
| W7 | `upload-artifact` (SCHOOL:149-154) | 이름은 `…TEST-NOT-RELEASE`로 유지한다. 출시판은 별도 승인된 release workflow로 만든다. |

---

## 2. ADB 승인 SHA256 목록 채우기 절차

### 2.1 현재 코드 사실
- 목록은 `NB/adb_inventory.go:12-14` `approvedADBInventory`이며 **의도적으로 비어 있다**. 주석(:5-11)에 "개발자 관리, 별도 명시 승인 후에만 추가, 자동 설치·자동 학습(TOFU) 없음"이 명시돼 있다.
- 조회 함수는 `adbHashApproved`(:19-23) 하나다. 64자리 소문자 hex인지와 map에 있는지만 본다.
- 운영 코드에서 map에 **쓰는 경로는 없다**. 쓰기는 시험 코드에만 있다: `p2_candidate_test.go:33-34`, `p2_acceptance_windows_test.go:494`.

승인 검사를 강제하는 지점:

| 시점 | 위치 |
|---|---|
| 기동·재획득 공통 | `NB/adb_owner_windows.go:145` `newApprovedWindowsOwner`. 실제 파일 SHA 재계산·대조는 `newPinnedWindowsOwner` :103-104 |
| 지연 소유자 (재부팅 직후 ADB 미기동) | `adb_owner_windows.go:192` `newDeferredWindowsOwner` |
| 재획득 (adb 재시작·재부팅) | `adb_owner_windows.go:173-186` `reacquire`가 :181에서 `newApprovedWindowsOwner` 호출. observer는 `approved_usb_observer.go:40` |
| 기동 (dual) | `dual_broker_windows.go:29` `openApprovedWindowsOwner` |
| 기동 (usb-only) | `usb_only_windows.go:67` |
| 페어링 (dual) | `dual_pair_provision_windows.go:48` |
| 페어링 (dual 구형) | `dual_provision_windows.go:19` |
| 페어링 (usb-only) | `usb_only_windows.go:52`, `newApprovedWindowsADBLink` :111 |
| v1→v2 이전 | `profile_migration.go:97` (usb-only), `:134` (dual). 불일치 시 HOLD이며 파일을 쓰지 않는다. |

- 브로커는 해시를 **학습하거나 추가하지 않는다**. 페어링 입력의 `adbPin`은 운영자가 따로 확보해 넣는 값이다(dual_pair_provision.go:76). 그 값도 목록에 없으면 거부된다.
- **검증 범위의 한계:** 해시로 검증하는 대상은 `adb.exe` 하나뿐이다. 같은 폴더의 `AdbWinApi.dll`·`AdbWinUsbApi.dll`은 검증하지 않는다(nativeboard 전체에서 해당 이름 grep 0건). §5 HOLD 참조.

### 2.2 절차 (승인 전에는 실행하지 않음)

| 단계 | 담당 | 내용 | 산출물 |
|---|---|---|---|
| A1 요청 | PO | 사용할 platform-tools 버전과 승인자 2인(작성·검토)을 지정한다. 학교 PC에는 받지 않는다. | 요청 기록 |
| A2 획득 | 작성자 (비학교 PC 또는 CI) | Google 공식 SDK Platform-Tools 배포 페이지(developer.android.com)에서 Windows zip을 받는다. 약관 동의는 사람이 직접 한다. 버전 번호와 zip 파일명을 기록한다. **이번 작업은 네트워크를 쓰지 않았으므로 현재 최신 버전·게시 체크섬 형식은 미확인이다.** | zip, 다운로드 URL·일시 |
| A3 zip 무결성 | 작성자 | Google이 공식 저장소 manifest(SDK repository XML)에 zip 체크섬을 게시하고 있으면 그 값과 대조한다. 게시 체크섬이 없거나 SHA-1뿐이면 그대로 기록하고, 두 번째 사람이 별도 경로로 받은 zip과 SHA256이 같은지로 보완한다. | zip SHA256(+게시 체크섬) |
| A4 adb.exe 해시 | 작성자 + 검토자 각각 | zip을 실행하지 않고 풀어 `platform-tools/adb.exe`의 SHA256을 계산한다. 두 사람이 서로 다른 PC에서 각각 계산해 일치를 확인한다. `AdbWinApi.dll`·`AdbWinUsbApi.dll` SHA256도 함께 기록한다(향후 검증 확장 대비). | 3개 SHA256 |
| A5 PR | 작성자 | `approvedADBInventory`에 **한 항목만** 추가한다: `"<sha256>": "platform-tools <ver> (approved <YYYY-MM-DD>, <approver>)"`. 릴리스 노트에 출처 URL, zip SHA, A3·A4 기록을 남긴다. 다른 변경은 섞지 않는다. | PR |
| A6 CI 검증 (신규 job 제안) | CI | 공식 URL에서 zip을 받아 → A3 체크섬을 검증하고 → 풀어서 adb.exe SHA256이 PR 항목과 같은지 확인한다. 모든 키가 64자리 소문자 hex이고 라벨이 형식을 따르는지 Go 단위 시험으로 검사한다. 목록에 없는 해시는 기존 F1-UNAPPROVED 시험(검증 계획 §13.3)이 계속 hold로 판정해야 한다. | CI run |
| A7 2인 승인 | 검토자 + PO | A4 값이 일치하고 A6이 PASS이면 승인한다. 승인 전에는 병합하지 않는다. | 승인 기록 |
| A8 키트 반영 | GPT | 승인 커밋으로 브로커를 다시 빌드한다(§1.4). 학교 PC의 adb.exe는 **학교·기기 소유자가 별도로 설치**한다(자동 설치 없음, AGENTS 정책). 첫 실행 전에 현장에서 adb.exe SHA256을 읽기 전용으로 비교한다. | 현장 기록 |

- **새 버전 추가:** A1–A7을 다시 수행한다. 기존 항목은 유지할 수 있다. 버전마다 별도 PR과 별도 승인을 받으며, 자동 갱신은 없다.
- **제거·롤백:** 해당 항목을 삭제하는 PR을 만들고 브로커를 다시 빌드·배포한다. 그 adb.exe를 쓰는 보드는 다음 기동·재획득 때 `errADBNotApproved`로 hold된다(adb_owner_windows.go:145).
  - 프로필 파일은 지우지 않는다.
  - 승인된 버전의 adb를 다시 설치하면, 같은 경로라면 재페어링 없이 복구된다. 프로필 v2는 경로·포트·해시만 저장한다(dual_broker.go:7-19).
  - 다만 **해시는 프로필 `adbPin`에 저장된 값과도 같아야 한다**(adb_owner_windows.go:103-104). 다른 버전으로 바꾸면 프로필의 pin이 달라 hold된다. 이 경우 재페어링이 필요하다. 프로필 pin 교체 절차는 아직 설계되지 않았다(§5 HOLD).

---

## 3. 정상 설치 경로·파일 인벤토리·출처 확인 절차

### 3.1 설치 루트

| 구분 | 경로 | 근거 |
|---|---|---|
| 정식 설치판 (온라인 네이티브) | `%LOCALAPPDATA%\TeacherToolsWebView2OnlinePilotNative\hoja-webview-lab-8e9c39e709d14f2c9bf1dfd77f6ad5e1` | `LS/online-native-start.cs:25-28`, `LS/online-native-readme.md:9` |
| 격리 시험 키트 (현재 학교 키트) | `%TEMP%\hoja-webview-lab-<32hex>` (매번 새로 만들고, 소유자 전용 ACL 적용) | `HL/Run-Dual-Isolated.ps1:40-52`, `Run-USBOnly-Isolated.ps1:31` |
| 런처 루트 제약 | `HOJA_LAB_ROOT`의 폴더 이름이 `hoja-webview-lab-`로 시작해야 하고, `LOCALAPPDATA`가 `root\local`과 같아야 한다. 아니면 종료 코드 2 | `LS/native-launch.cs:1449-1452` |
| 내장 브로커 추출 위치 | `<root>\multigame-native-broker\<sha>\hoja-board-native-candidate.exe`, `<root>\hockey-native-broker\<sha>\hoja-board-hockey-candidate.exe` | `M76/native-embedded-broker.cs:15-17`, `HL/patch_hockey_launcher.py:57-61` |

- 정리하면, 격리 키트에서는 브로커가 `%TEMP%` 아래에서 실행되고 설치판에서는 `%LOCALAPPDATA%` 설치 루트 아래에서 실행된다.
- 어느 쪽이든 **런타임에 생성되는 미서명 PE**이며, 런처 리소스 SHA로 추출·재검증된다(native-embedded-broker.cs:20, 25-28). 정적 인벤토리에는 들어 있지 않다(검증 계획 §6.4 R1).

### 3.2 프로필 폴더와 파일 인벤토리
프로필 폴더는 모두 `<root>` 아래에 있다.
- `dual-native-profile`: dual 학교 모드(patch_hockey_launcher.py:138)
- `usb-only-native-profile`: patch_usbonly_launcher.py:57
- `hockey-native-profile`: :104
- `multigame-native-profile`: :141

DPAPI 보호 방식: CurrentUser 범위이고 LOCAL_MACHINE 플래그가 없다(`NB/store_windows.go:26-27`). 따라서 **다른 Windows 사용자나 다른 PC로 복사하면 읽을 수 없다.** 원자적 교체는 `.board-*.tmp`를 만든 뒤 MoveFileEx로 한다(:39-46).

| 파일 | 용도 | 보호 | 생성 시점 | 삭제 |
|---|---|---|---|---|
| `board.dat` | 보드 자격 (P5 endpoint·pin·boardId·token·학급) | DPAPI (`SaveCredential`, store_windows.go:34) | 페어링 (dual_pair_provision_windows.go:63, usb_only_windows.go:28) | **금지.** 운영 자격이다. 지우면 재페어링해야 한다. |
| `dual.dat` / `usb.dat` | 전송 프로필 v2 (ADB 경로·포트·pin·serial, dual은 relay 포함) | DPAPI | 페어링. v1이면 첫 기동 때 v2로 자동 이전(profile_migration.go) | **금지** |
| `dual.dat.v1.bak` / `usb.dat.v1.bak` | 이전 전 v1 원본 | DPAPI (원본 바이트 그대로) | v1→v2 이전 때(profile_migration.go:38, 62-63) | **금지.** 자동 삭제하지 않는다(:19-20). dual은 런타임에도 legacy boot 판별에 읽는다(dual_broker_windows.go:10-13). |
| `intent.dat` | 미확정 명령 저널 | DPAPI (manager.go:36, 53) | 첫 명령 | **금지.** 미확정 명령 복구 근거다. |
| `intent-rebind-<id>.dat` | 주소 재바인딩 시 보관한 저널 | DPAPI | 재바인딩 (endpoint_rebind_transaction_windows.go:29) | 금지 (증거) |
| `transition.dat` | 전송 전환 fence 기록 | DPAPI (transition_journal.go) | dual 전환 | 금지 |
| `forward.dat` | 이 프로필이 소유한 ADB forward 1건 | DPAPI (profile_runtime_windows.go:13, 24) | forward 할당 | 브로커가 직접 제거한다(:21). 수동 삭제 금지. 미기록 잔존은 D8-FOREIGN hold. |
| `transport-tuning.json` | 단절 판정값 (선택) | **평문.** 비밀 없음(transport_tuning.go:28-29) | 현장 조정 때 수동 생성 | 없으면 기본값(2회·10초·5회, :18). 잘못된 파일이면 기동을 거부한다. |
| `native-owner.lock` | 프로필 단독 소유 잠금 | 배타 핸들 (profile_windows.go:5-6) | 기동 | 실행 중 삭제 금지 |
| `p5-session.json` | 폰에서 받은 임시 핸드오프 | 평문 (임시) | 페어링 중 | 가져오기 성공 후 남아 있으면 Run 단계가 거부한다(Run-Dual-Isolated.ps1:99, dual_pair_provision_windows.go:59-62) |
| `.board-*.tmp` | 원자적 저장용 임시 파일 | DPAPI 암호문 | 저장 중 | 정상 시 자동 삭제(store_windows.go:42) |

- 루트에는 플래그 파일도 있다: `multigame-candidate.flag`, `dual-transport-trial.flag`, `usb-only-trial.flag`, `hockey-candidate.flag`, `*.ready`, `*.stop`, `dual-kit.identity`(Run-Dual-Isolated.ps1:80-83, 101).
- 운영 데이터(코인 원장·명부·학교 설정)는 `<root>\local\TeacherToolsLocal` 아래 기존 1.66.75 구조에 있다. 브로커는 이 폴더를 열지 않는다. nativeboard에서 이 경로를 참조하는 코드는 0건이다.

### 3.3 실행 파일 출처 확인 체크리스트
검증 계획 §6.3 S1–S8을 구체화한 것이다.

| # | 항목 | 판정 |
|---|---|---|
| P1 | 고정 커밋(브로커·런처·패치·workflow)에서 **CI로만** 빌드한다. 학교 PC에서는 빌드하지 않는다. | run URL과 커밋 기록 |
| P2 | 독립 재빌드 2회 결과의 SHA가 일치하는지 확인한다(Go `-trimpath`, csc 동일 버전). 일치하지 않으면 원인을 밝힐 때까지 HOLD. | 일치 |
| P3 | 릴리스 노트에 다음을 기록한다: 키트 ZIP SHA256, `field-inventory.json` 전체 파일 SHA, **내장 리소스 1a·1b의 SHA**(CI step에서 추출. 학교 PC에서는 추출하지 않음), 느슨한 exe SHA | 기록 완료 |
| P4 | 대상 PC에서 첫 실행 전에 ZIP SHA → 파일별 SHA·크기를 전수 비교한다(읽기 전용). 학교 PC에는 Python이 없으므로 PowerShell 5.1 읽기 전용 검사기를 쓴다(§6.3 S2). | 전수 일치 |
| P5 | Authenticode·MOTW·위치를 기록한다(`Test-WindowsReleaseFile.ps1` 506ede5, §6.3 S4). 미서명이면 미서명으로 그대로 적는다. 유료 서명은 전제로 하지 않는다. | 기록 |
| P6 | 학교 IT가 현재 엔진·패턴 그대로 V3 수동 검사를 한다. **결과를 있는 그대로 기록한다.** 탐지되면 즉시 중단하고 실행하지 않으며 **HOLD**한다. 예외 등록·검역소 복원·변형 비교는 금지한다. | 미탐지 + IT 승인 |
| P7 | 검증되지 않은 바이너리는 학교 PC에서 실행하지 않는다. 기존 `hoja\build-lp\`·`field-usbonly\`처럼 출처를 검토하지 않은 파일은 쓰지 않는다(§6.1). | 준수 |
| P8 | 실행 후 런타임 추출본의 경로와 SHA가 P3의 리소스 SHA와 같은지 확인한다(읽기 전용). | 일치 |
| P9 | 검역 또는 실시간 탐지가 발생하면 프로세스를 종료하고, 격리 루트를 증거로 보존하고, HOLD한다. 오진 신고는 학교 IT·PO가 결정한다. | — |

---

## 4. 호환성 감사 (요청 5)

### 4.1 서버폰 1대 기본 구성
- **브로커:** 프로필 v2에는 폰이 1대만 들어간다. `Serial` 1개와 `Endpoint` 1개다(dual_broker.go:7-19, usb_only.go:30-).
  - 다중 폰을 요구하는 필드나 분기는 없다.
  - 0bc80184의 변경 파일 목록(`git diff --stat e65a10f 0bc80184`)에도 폰 수와 관련된 변경은 없다.
- **P5:** ea3d3c3c의 변경은 결과 확인 관문 4개 파일과 시험뿐이다(`git diff --stat 561c92c..ea3d3c3c`: board_current/lan/result_review/rooms).
  - 서버 풀 선택(`board_rooms.go:45`)과 `deviceGroup` 공유 기기 규칙(device_group.go)은 바뀌지 않았다.
  - 따라서 메인과 게임 역할을 폰 1대가 함께 맡는 기존 구성 가능 여부는 **561c92c와 같다**. 1대 22인 실기 검증은 미실시(B4)다.
- **UI:** 좌석 상한을 22로 통일했고(room-workspace.js `max:22`, hockey-workspace.js `max:22`), 폰 선택 UI는 없다.
- 판정: **1대 기본 구성 유지(정적).** 실기는 미검증.

### 4.2 기존 명부·원장 호환

| 항목 | 판정 | 근거 |
|---|---|---|
| P5 저장 스키마 | 추가 필드 없음 | `BoardResultReviews`(`omitempty`)는 561c92c에 이미 있다(`git show 561c92c:P5/core.go` :99). ea3d3c3c는 저장 구조를 바꾸지 않았다. |
| 결과 확인과 코인·원장 | 무관 | 확인은 `BoardResultReviews[room]` 한 건만 저장한다(board_result_review.go:96-97). 주석에 코인 승인이 아니고 결과·원장 삭제·정산이 없다고 명시돼 있다(:5-7). 응답은 `deletionAuthorized:false`(:85). |
| 명부 계약 | 변경 없음 | `freezeBoardRoster`는 2–150석(board_roster.go:22), 학급 일치를 검사한다(board_rooms.go:43). 브로커 `roster.go`는 0bc80184에서 바뀌지 않았다. UI 상한 22는 P5 범위 안이다. |
| 브로커 v2 이전 | board.dat·intent.dat 무변경 | 이전 대상은 `usb.dat`/`dual.dat`뿐이다(usb_only_windows.go:36, dual_broker_windows.go:15). 원본은 `.v1.bak`로 백업하고, 모호하면 HOLD한다(profile_migration.go:5-20). |
| Windows 원장 (코인 등) | 접근 없음 | 브로커가 `TeacherToolsLocal`을 참조하지 않는다(§3.2). 기준 ZIP 파일도 바꾸지 않는다(package_hockey_field.py:13-16, baseline SHA 검사). |
| 계단·협동 게임 | 결과 확인 대상 아님 | `rosterGame` = 버블·하키만(board_roster.go:20). 확인 관문(board_result_review.go:20)과 증거(:59)도 `rosterGame`만 다룬다. |

### 4.3 비호환 위험 (발견)
1. **배포 순서 위험 (높음).** ea3d3c3c P5는 확인하지 않은 결과가 있으면 새 방 개설을 409로 거부한다(board_rooms.go:43, board_lan.go:97).
   - 현재 학교 키트(e65a10f UI)에는 결과 확인 기능이 없다(검증 계획 §0.2·§7.1).
   - 따라서 **새 APK(P5 ea3d3c3c)를 구 Windows 키트보다 먼저 배포하면**, 버블·하키 경기를 한 번 마친 보드는 새 경기를 열 수 없다.
   - 반대 조합(새 Windows 키트 + 구 P5 561c92c)은 동작한다. 561c92c도 `reviewAvailable`/`resultReviewed`를 투영하고(561c92c board_current.go:76) 확인 API를 제공하기 때문이다. 다만 옛 미확인 결과를 투영하지 않아 R3 문제가 남는다.
   - 결론: **Windows 키트를 먼저 또는 동시에 배포하고 APK를 그 뒤에 배포해야 한다.**
2. **기존 운영 P5 데이터의 영구 차단 가능성 (중간, 미검증).** 개설 관문(`boardRoomNeedsReview`, board_result_review.go:19-23)은 `Acked`면 확인을 요구한다.
   - 그런데 확인 증거(`resultReviewEvidence`, :58-68)는 추가 조건을 요구한다: `GameDigest` 일치, `ownFinal` 성공, 해당 방에 pending receipt 없음, private·individual 단일 학급.
   - 증거 조건을 만족하지 못하는 옛 완료 방은 **확인할 수도 없고 개설도 막힌다.** 주석(:18)에 "fails closed"로 의도가 적혀 있다.
   - 이런 방을 해소하는 운영 절차와 시험은 없다(board_review_gate_test.go에 해당 케이스 없음).
   - 예: `hockeyClassEnabled=false` 빌드(hockey_class_disabled.go:4)에 hockeyclass 빌드 시절의 확인된(acked) 하키 방이 남아 있으면 `ownFinal`이 nil이 된다(board_final.go:11).
   - 대응: 운영 P5 상태 사본을 읽기 전용으로 점검하는 도구와 해소 절차를 승인받기 전까지 HOLD.
   - **후속 조치(2026-12-18, P5 후보 6d8d4ede)**: 관문을 "확인 증거를 만들 수 있는 방 + 자기 receipt가 pending인 방"으로 좁혔다. 확인할 수 없는 옛 방은 더 이상 개설을 막지 않는다. 삭제·정산·확인 표시는 하지 않고, `boardUnreviewableRooms`로 읽기 전용 보고만 한다. 합성 시험: `TestBoardReviewGateLegacyUnreviewableDoesNotBlockForever`. 운영 상태 사본 점검은 여전히 필요하다.
3. **확인 기록 상한.** `BoardResultReviews` 10,000건에 도달하면 확인이 실패하고(board_result_review.go:95), 그 결과 개설도 막힌다.
   - P5 1대 기준으로 장기간(수년) 누적돼야 도달하는 규모로 보이지만, 보존·정리 규격이 없다.
4. **DPAPI CurrentUser.** 프로필은 Windows 사용자·PC에 묶인다(store_windows.go:26). PC 교체나 계정 변경 때는 재페어링이 필요하다. 기존과 같은 동작이며 새 위험은 아니다.
5. **ADB 버전 변경.** 프로필에 고정된 `adbPin` 때문에 platform-tools를 업데이트하면 재페어링이 필요하다(§2.2 롤백 참조).

---

## 5. 배포 잔여 HOLD

| # | HOLD | 해제 조건 |
|---|---|---|
| H1 | ADB 승인 목록이 비어 있다(adb_inventory.go:12-14). 현장 페어링·기동·이전이 모두 hold된다. | §2.2 A1–A7 완료 |
| H2 | adb.exe 외 DLL(`AdbWinApi.dll` 등)은 검증하지 않는다. ADB 설치 위치 정책(관리자 설치 위치인지 사용자 쓰기 가능 위치인지)도 정해지지 않았다. | GPT·PO 결정: DLL 해시 확장 여부, 설치 위치 |
| H3 | 학교 키트 workflow가 아직 0bc80184/ea3d3c3c를 가리키지 않는다(§1.4 W1–W7). 버블 리소스 출처 메타데이터가 틀렸다(§1.3). | workflow 수정 PR, CI run 1회로 키트와 시험 근거 확보 |
| H4 | P5 ea3d3c3c를 담은 APK가 없다(Android 저장소에서 미확인). field-inventory의 Android 핀도 c9387c4다. | Android 빌드와 APK SHA 매칭 |
| H5 | 배포 순서: Windows 키트를 APK보다 먼저 배포해야 한다(§4.3-1). | 배포 계획서에 순서 명시·승인 |
| H6 | 확인할 수 없는 옛 완료 방: 영구 차단은 6d8d4ede에서 해소했다(차단하지 않고 읽기 전용 보고). 해당 방의 교사 안내 UI와 운영 사본 점검은 없다. | 운영 사본 읽기 전용 점검, 안내 UI 결정 |
| H7 | 느슨한 `hoja-board-dual-provision.exe`와 Python 페어링 경로가 남아 있다. 학교 PC에는 Python이 없다. V3가 격리한 형태다. | R2(네이티브 페어링 일원화) 결정 |
| H8 | 런타임에 `%TEMP%`/설치 루트에 미서명 PE를 추출한다(R1). 내장 리소스 SHA가 인벤토리에 없다. | R1 결정, P3 리소스 SHA 기록 |
| H9 | 서명·V3 정상 검사(B1·B2)를 하지 않았다. 판정은 기록만 하고 우회하지 않는다. | 학교 IT S5 |
| H10 | 실기 시험 미실시: 물리 USB, 1대 22인(B3·B4). 재부팅 직후 ADB 지연 기동은 합성 시험(D1-BOOT-*)으로 추가했고 실기는 미실시. | 승인 후 현장 |
| H11 | 클라우드 모드 P5 재시작 자동 복구 없음, USB 없이 클라우드 냉시동 없음(§13.5-2·3). Supabase minimal 투영이 옛 미확인 결과를 보여주지 않음(§13.5-5). | 설계 제출(검증 계획 §14), APK 변경 포함 구현 승인 필요 |
| H12 | 문서 낡음: HOCKEY_FIELD_README.md:23-25의 핀 기재 | 문서 수정 |
| H13 | ADB 버전을 바꿀 때 프로필 `adbPin` 교체(재페어링 없는) 절차가 없다. | 설계 결정 |
