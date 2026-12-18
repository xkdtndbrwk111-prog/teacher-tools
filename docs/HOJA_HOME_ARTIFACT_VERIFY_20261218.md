# HOJA 가정 PC 아티팩트 확보·SHA256 대조 기록 (2026-12-18)

연결 문서: [HOJA_HOME_FIELD_HANDOFF_20261218.md](HOJA_HOME_FIELD_HANDOFF_20261218.md) §3·§5·§7.0·§7.1.

작성: Claude Code (집 PC 세션). 범위: 아티팩트 확보와 SHA256 대조, 시험 환경 격리 준비, ADB 공식 파일 해시 기록.
**실기 시험(§7.2 이후)은 수행하지 않았다(NOT TESTED).** APK 설치, 키트 실행(`Prepare`/`Run`), 휴대폰 연결, ADB 서버 기동, 인벤토리 등록(H1)은 하지 않았다.
바이너리·APK·토큰·기기 시리얼·개인정보·로컬 경로는 이 문서에 넣지 않는다. 바이너리는 집 PC 로컬 시험 폴더(OneDrive·AppData 밖)에만 있다.

## 1. 기준 커밋 (원격 대조, 2026-12-18)

| 대상 | 원격 SHA | 인수인계 값과 일치 |
|---|---|---|
| `candidate/windows-kit-p4-20261218` | `ddfae72f4ea98f6fc6a3a8807287089b52b340af` | 일치 |
| `claude/broker-validation-plan-20261217` (이 문서 이전) | `68e0807178226e6bf5da42fe8155595af45887c7` | — |
| `main` | `f84e41bd…` | 인수인계 기록 `e59b2384`보다 앞서 있음(다른 커밋). 이번 작업에서 변경 없음 |

## 2. Windows 키트 (artifact 17200669485, run 50239621656)

| 항목 | 기대값 | 결과 |
|---|---|---|
| artifact metadata: 이름·크기·만료·head | `windows-school-kit-p4-TEST-NOT-RELEASE`, 13,359,244 B, 2027-01-01T06:28:36Z, `ddfae72f` | PASS (일치, expired=false) |
| 내려받은 zip SHA256 | `9c1e0961566f39caf958ea47ba2ac702df1091dc5549573cdeb5a2be21ef12c5` | PASS |
| zip 경로 안전성(`..`·절대경로) | 0건 | PASS (40 entries) |
| `field-inventory.json` SHA256 | `745a19da32fa296ac383dc3ce89b58b9c7ea32caaeb8ec94adf62538836ec926` | PASS |
| payload 파일별 SHA256·크기 | inventory 33개 | PASS 33/33, 디스크 payload 파일 33개(추가 파일 없음) |
| 런처 `HOJA-Native-Launch-Lab.exe` | `db85c0625a51320ada4556388c9d7c2ef9630ae37a762c2749cb3c8c1fd3b516` | PASS (inventory 경유) |
| inventory 메타 | kind `isolated-field-test-NOT-RELEASE`, publishReady=false, dualTrial=true, nativePairing=true, dualFiles 0개, brokerCommit `ddfae72f` | PASS |
| `matchedCandidate` | androidCommit `0d82db26…`, package `kr.hoja.classroom.usbrelayreviewlab`, p5 `6d8d4ede…`, game `6e34cc8b…`, run 50235011044, artifact 17199516698, APK `fd4c5e6c…` | PASS (아래 §3 실측 APK와 일치) |
| 내장 브로커 리소스 2개 | inventory 기재값 `54e1bb6d…a5ad` (8,924,160 B) | **미검증(로컬)**: inventory 값이 인수인계와 같음만 확인. exe 안의 리소스를 로컬에서 추출·해시하지 않았다(CI 역검증 결과에 의존, 런처가 실행 시 검증) |
| 키트 루트 스크립트·문서 6개 | `ddfae72f` 원본 | PASS(줄바꿈 정규화 후 동일). 키트 사본은 CRLF, 원본은 LF. `Run-Isolated-Field.ps1`의 원본은 `tools/multigame76/` |

## 3. Android 시험 APK (artifact 17199516698, run 50235011044)

| 항목 | 기대값 | 결과 |
|---|---|---|
| artifact metadata | `usb-relay-p5-review-TEST-NOT-RELEASE`, 25,926,701 B, 만료 2026-12-25T05:52:37Z, head `0d82db26` | PASS (expired=false) |
| 내려받은 zip SHA256 | `d448da202c7821815bec6bb886e2e8256e6ce91c9e808684a37e22e118d4d0d9` | PASS |
| zip 경로 안전성 | 0건 | PASS (10 entries) |
| APK SHA256 | `fd4c5e6c696e326726faddb07cabba1df51394fb9af2633ecbfd89b0d60eb884` | PASS |
| 아티팩트 `SHA256SUMS` 9개 항목 | — | PASS 9/9 |
| `ANDROID/P5/GAME_SOURCE_COMMIT` | `0d82db26…`, `6d8d4ede…`, `6e34cc8b…` | PASS |
| `libhoja_p5.so` (APK 안 `lib/arm64-v8a/`) | `a1e75715fe42b95f5e479fdd8d4e075cf46903b1f33f67b6fa3647165ea2107a` | PASS (APK에서 직접 해시) |
| 서명 인증서 SHA256 | `ee497c6146af09c988873e20a59a2d2ee70d1dca665e9c726be8370a4d6f920b` | PASS: APK v2 서명 블록에서 인증서를 직접 읽어 해시(`CN=Android Debug`, CI 디버그 서명). v1 서명 없음. **서명 자체의 암호학적 검증(apksigner verify)은 로컬에서 하지 않았다** |
| 패키지명 | `kr.hoja.classroom.usbrelayreviewlab` | CI 기록(`badging.txt`, SHA256SUMS로 무결성 확인)으로 일치. 로컬 `aapt` 독립 확인은 미실시. 설치 화면에서 다시 확인할 것 |
| 기타 CI 기록 | versionCode 24, versionName `0.19-rc1-usb-relay-p5-review-synthetic`, minSdk 26, targetSdk 36, `application-debuggable`, ELF 16 KiB 정렬 PASS | 기록만(정식판 아님) |

## 4. ADB 공식 Platform-Tools 해시 기록 (H1 등록 아님)

- 다운로드·약관 동의: PO가 직접 수행. 파일 출처 표식(Zone.Identifier): `https://dl.google.com/android/repository/platform-tools-latest-windows.zip`, referrer `developer.android.com`.
- 버전: `source.properties` Pkg.Revision **37.0.3**, `adb version` → `Android Debug Bridge version 1.0.41`, `Version 37.0.3-16887417`. (`adb version`만 실행, 5037 listener·adb 프로세스 0개 확인. 휴대폰 미연결.)
- zip 항목 14개, 경로 안전성 PASS.

| 파일 | 바이트 | SHA256 | Authenticode |
|---|---|---|---|
| `platform-tools-latest-windows.zip` | 8,188,601 | `89d108360a3bf2924d3bea837239edaccc22fd6ff5befd3787c4348a9fe4f09d` | — |
| `adb.exe` | 8,659,608 | `bae5ce98846b19caa74a34900850caa8b21d01976932b2ad83baeb5de5651aee` | Valid, Google LLC |
| `AdbWinApi.dll` | 108,184 | `ed20abfb8b423029a2278d3947c1a1235774afd1b0e0e08405591e6f1d237a49` | Valid, Google LLC |
| `AdbWinUsbApi.dll` | 73,368 | `ac658211ac7991ce581f4f2efff86358abdca8eb1bc0f38d7686cbf4215f7c1f` | Valid, Google LLC |

주의:
- 받은 주소가 `latest` 별칭이라 버전 고정 URL이 아니다. 수동 workflow `adb-inventory-verify.yml`(키트 브랜치, workflow_dispatch: version, zip_url, expected_zip_sha256)로 두 번째 대조를 할 때 버전 고정 URL과 위 zip SHA를 쓸지 PO가 정한다. **이 workflow는 실행하지 않았다.**
- `approvedADBInventory`는 여전히 **비어 있다**. 위 해시의 소스 등록(H1)은 별도 승인 대상이며 이번에 커밋하지 않았다. DLL 검증 여부·설치 위치 규칙(H2) 미결정.

## 5. 시험 환경 격리 준비 상태

- 집 PC: Windows 11, Windows PowerShell 5.1, Windows Defender 실시간 보호 켜짐(격리 발생 시 복원·예외 없이 중단·기록).
- 포트 17439(보드)·5037(ADB) 비어 있음, 보드·adb 프로세스 없음, PATH에 adb 없음.
- 기존 `TeacherToolsLocal` 폴더 없음(이 세션에서 본 범위). 다운로드 폴더의 이전 HOJA 설치본·`HOJA_BOARD_FULL_RESET.cmd` 등은 열거나 실행하거나 옮기지 않았다.
- 시험 작업 폴더를 사용자 프로필 아래(OneDrive·AppData 밖)에 새로 만들고 키트·APK·Platform-Tools를 각각 별도 하위 폴더에 풀었다(다운로드 폴더 원본 zip은 그대로 둠).
- **`Run-Dual-Isolated.ps1 -Stage Prepare`는 실행하지 않았다.** Prepare는 `%TEMP%` 아래 새 시험 루트를 만들고 시험마다 새로 만들어야 하므로, 실기 시험 당일 PO 본인의 PowerShell 창에서 실행한다.

## 6. 판정

- §7.1 파일 검증 1·2: **PASS** (단, 내장 브로커 리소스 로컬 추출, APK 서명 암호학적 검증, 로컬 aapt 패키지 확인은 미실시로 남김).
- §7.1 3(ADB 해시 기록): 기록 완료. 등록(H1)은 HOLD.
- §7.2 이후 실기 시험: NOT TESTED. 현재 키트는 인벤토리가 비어 있어 네이티브 페어링이 ADB 단계에서 거부되는 것이 정상이다.
