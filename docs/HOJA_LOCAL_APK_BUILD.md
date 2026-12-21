# HOJA 시험 APK 로컬 빌드 (재현 절차)

GitHub Actions를 쓰지 않고 현장 시험 APK(`kr.hoja.classroom.usbrelayreviewlab`, 결합 시험판, NOT RELEASE)를 만드는 절차다. 대상은 HOJA-CLASSROOM-ANDROID `.github/workflows/usb-auto-private-relay.yml`의 **결합 시험판 단계 하나**다. 비교용 APK(release unsigned, shadow, auto-port)는 만들지 않는다.

- 스크립트: [`tools/local-apk-build/`](../tools/local-apk-build/)
- 첫 실행 기록: [HISTORY 2026-12-21](HOJA_MULTIGAME_HANDOFF.md)

## 1. 운영 원칙
| 작업 | 기본 방식 |
|---|---|
| APK 개발·반복 빌드 | 로컬(macOS 또는 Linux/WSL2) |
| 호자보드 키트 빌드 | 기존 GitHub CI 또는 허용된 Windows 환경 |
| 주요 통합 검증 | GitHub Actions |
| 정식 배포 | GitHub Releases(별도 승인) |
| 학교 PC | 실기 시험 중심 |

- 로컬 APK는 CI 산출물과 해시가 다르다(빌드 호스트와 서명 키가 다름). 그래서 **별도 시험 후보**로 기록한다.
- 로컬 빌드 결과는 GitHub에 업로드하지 않는다. 소스, 스크립트, 검증 기록만 GitHub에서 관리한다.

## 2. 최초 환경 구성 (1회, 약 15분, 관리자 권한 불필요)
직접 준비할 것:
- JDK 17
- Node.js 20 이상
- git
- gh(로그인한 상태, 비공개 Android 저장소를 읽을 권한 필요)
- python3, unzip
- Android cmdline-tools(sdkmanager), SDK 라이선스는 본인이 직접 동의

```bash
tools/local-apk-build/setup-tools.sh
```
- Go 1.27.5와 Gradle 8.11.1을 `~/.local/opt`에 공식 SHA-256으로 검증해 설치한다.
- sdkmanager로 `platforms;android-36`, `build-tools;36.0.0`, `ndk;27.2.12479018`을 설치한다.
- 환경 파일 `~/.local/opt/hoja-env.sh`를 만든다.
- 이미 설치돼 있으면 건너뛴다.
- 라이선스에 동의하지 않은 상태면 sdkmanager가 멈춘다. 스크립트가 대신 동의하지 않는다.

## 3. 빌드 (명령 한 번)
```bash
HOJA_DEBUG_KEYSTORE=/안전한/위치/hoja-test-debug.keystore \
HOJA_EXPECT_SIGNER=b94c832670999cdf29542aaa34a9f93a8ccb80aa0cc2185c5333be22110fa9de \
tools/local-apk-build/build-usb-relay-lab.sh candidate/apk-4p-fix-20261221
```
- 인자: Android 브랜치나 커밋. P5와 게임 커밋은 그 Android 커밋의 workflow(`P5_COMMIT`, hoja-minigames `ref`)에서 읽는다.
- 소스 확보: 세 저장소를 정확한 커밋으로 새로 받는다.
- 네이티브 빌드:
  - 게임 번들, `libhoja_game.so`, `libhoja_server.so`
  - `libhoja_p5.so`: `hockeyclass windowsfieldpair` 태그, 16KB 링크
- 호스트 시험:
  - CI의 Java/Python 단위시험
  - workflow에 적힌 고정 소스 해시와 `grep -F` 소스 관문을 workflow에서 읽어 다시 실행
  - 잘못된 플래그 조합 거부 시험
- APK 검증: 패키지, 권한, 부트 리시버, 내장 .so 일치, 서명, ELF 16KB, `zipalign -P 16`
- 산출물 위치: `~/hoja-apk-build/out/<시각>-<android8>/`
  - APK
  - `SHA256SUMS`, `NATIVE_SHA256`
  - `BUILD_INFO.txt`(커밋, 도구 버전, 단계별 소요 시간, signer)
  - badging, permissions, manifest, signer, elf-alignment
- workflow가 스크립트 작성 당시 버전(blob `38c653e9`)과 다르면 경고를 내고 `workflowDrift=true`로 기록한다. 이때는 workflow의 결합 시험판 단계와 스크립트를 비교해서 맞춘 뒤 결과를 신뢰한다.

## 4. 시험용 서명 키
- **키가 바뀌면** 기존 시험 앱을 삭제하고 다시 설치해야 한다. 이때 앱 데이터가 지워지고 호자보드에 다시 등록해야 한다.
  - 같은 키를 계속 쓰면 덮어쓰기 업데이트가 된다.
- 시험 키는 `HOJA_DEBUG_KEYSTORE`로 지정한다. 지정한 파일만 임시 `ANDROID_USER_HOME`에 복사해 쓰고, 빌드가 끝나면 지운다.
- `HOJA_EXPECT_SIGNER`를 지정하면 다른 키로 서명된 APK는 실패 처리한다.
- 2026-12-21 로컬 후보의 시험 키는 Android Debug 형식 임시 키다.
  - 인증서 SHA-256: `b94c832670999cdf29542aaa34a9f93a8ccb80aa0cc2185c5333be22110fa9de`
  - PO 결정으로 보존하지 않는다(빌드 장비 반납). 다음 로컬 빌드는 signer가 달라지므로 시험 앱을 삭제한 뒤 설치하고 다시 등록한다.
- **서명 키 파일과 비밀번호는 GitHub, 공유 드라이브, 채팅에 올리지 않는다.**
- 정식 배포 키는 로컬 빌드에 쓰지 않는다.
- CI 후보(`a29bdf30…`)와 기존 학교 성공판(`44350e05…`)은 각각 다른 키다.

## 5. 환경별 주의
- **macOS(Apple Silicon 확인됨):**
  - NDK 경로는 `darwin-x86_64`이다. 스크립트가 자동으로 고른다.
  - M4 기준 최초 구성 약 15분(대부분 NDK 다운로드), 빌드 63~110초.
- **Linux x86_64:** CI와 같은 `linux-x86_64` NDK를 쓴다.
- **Windows:**
  - 네이티브 PowerShell이나 Git Bash 빌드는 검증하지 않았다.
  - 권장 방법은 WSL2 Ubuntu에서 Linux 절차를 따르는 것이다.
  - WSL 활성화에는 관리자 권한이 필요하므로, 학교 PC에서는 별도 승인을 받고 보안 정책(V3 포함)을 확인한다.
  - V3나 Windows 보안 설정은 바꾸지 않는다. 격리된 파일을 복원하지 않는다.
- **경로:** 작업 경로에 공백이 있으면 안 된다. 게임 번들 스크립트가 실패한다. `HOJA_WORK` 기본값은 `~/hoja-apk-build`다.
- **용량:** 도구와 NDK에 약 4GB, 작업 폴더에 약 1GB가 필요하다.

## 6. 호자보드 키트 결합 시 확인
- 키트의 `field-inventory.json` `matchedCandidate`에는 키트를 만들 때의 CI APK가 기록돼 있다.
- 실행 스크립트(`Run-Dual-Isolated.ps1`)는 이 값이 비어 있는지만 확인하고, 설치된 APK의 해시는 검사하지 않는다.
- 따라서 로컬 APK와 기존 키트를 함께 쓰면 **새 조합**이다. 실기 기록에는 실제로 설치한 APK의 SHA256과 signer를 적는다.
- 키트 보드가 호출하는 P5 API와 APK 내장 P5의 해당 경로를 소스에서 대조한 뒤 쓴다.
