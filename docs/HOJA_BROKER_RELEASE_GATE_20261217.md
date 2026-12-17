# HOJA Windows 연결 브로커 — 출시 선결 관문 (2026-12-17 KST)

상태: HOLD. 사용자 최신 순서: V3 격리 블로커 먼저, QR 등 편의 기능 이후. 담당 GPT(설계·검증 기준), 별도 승인 시 Windows 실기 담당. 기존 운영판·학교 시험판·QR 후보 불변.

## 1. 고정 증거와 확인 범위
- 학교 Windows 후보 e65a10f71f81846a0d679018923fa6aacebee24f, CI [49922289438](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49922289438), artifact 17057071384. 격리 대상 hoja-board-dual-provision.exe SHA256 c38a143d061984faf4188d3891e142ef3ecf2b471f002e79430e19e360ff846c. [재현 감사](HOJA_BROKER_V3_FP_REVIEW_20261217.md)에서 독립 두 빌드 및 원본 해시 일치. 출처 PASS, 안전/오진 확정 아님. 현장 실행 HOLD.
- 이번 추가 정적 확인: 정확한 e65a10f의 cmd/boardnative/main.go, internal/nativeboard/adb_owner_windows.go, store_windows.go, tools/multigame76/native-webview-pipe.cs, native-launcher/package_hockey_field.py, .github/workflows/usb-auto-private-relay-windows.yml, WINDOWS_FIELD_RUN.md. 실행 파일을 실행하거나 수정하지 않음.
- 기존 배포는 공식 설치판이 아닌 격리 시험 overlay. Windows workflow는 C# WinForms launcher에 기존 Bubble Go broker와 Hockey Go broker를 별도 resource로 삽입하고, 동일 Hockey broker를 시험 장비 provisioning 용도로 별도 복사한다. manifest는 publishReady=false 및 33 payload + 2 dual 파일의 SHA/크기 기록. CI 성공/해시 일치는 endpoint 실행 승인 또는 Authenticode 서명을 뜻하지 않는다. 현재 대상은 미서명(기존 PE 감사).

## 2. 기능과 보안 경계
| 역할 | 보호해야 할 계약 |
|---|---|
| C# launcher/WebView pipe | 허용된 문서·명령·인자만 전달, navigation fence, credential DOM 미노출 |
| native broker | 독립 child stdin/stdout, profile exclusive lock, P5 인증·명령·결과 복구 |
| ADB owner | 정상 OS RSA 승인, 지정 adb PID/경로/해시/loopback listener 확인, 고정 P5 TLS 경로만 |
| Windows 보호 저장 | CurrentUser DPAPI, 원자 교체, fail-closed |
| P5/relay | 기기/보드/학급/boot·epoch·receipt 검증, 승인된 최소 중계, 재전송 금지 |

통합 구조는 유지보수와 명확한 신뢰 경계를 근거로 평가한다. 이번에는 별도 프로세스 경계를 유지한다. 격리된 바이너리의 이름/형식/실행 위치 변경, 재패키징, 타 프로세스 내 실행, 보안 API 제거, 탐지 여부 최적화 등으로 실행을 성사시키지 않는다. 동일한 기능이 새 형태에서 보안 프로그램에 의해 차단되지 않는다는 근거도 없다. 인증 및 ADB 제한을 완화하지 않는다.

## 3. 순서와 종료 조건
| 관문 | 판정 | 조건 |
|---|---|---|
| B0 출처 및 변경 검토 | PASS (범위 제한) | 두 번 재현, 원본 SHA, 변경 코드 검토 |
| B1 배포 신뢰 | HOLD | 전체 실행 구성요소의 고정 소스/도구/인벤토리, 승인된 코드서명 체인·서명 후 해시, ADB 라이선스/서명/출처, 설치·업데이트·rollback 검증. 서명은 탐지 해소 보장이 아님 |
| B2 학교 endpoint 실행 적합성 | HOLD | 학교 정책 및 정상 보안 검토에서 허용된 정확한 후보. V3로 격리되면 중단, 정상 공급자/학교 IT 판정 필요. 파일 제출/설치/복원/설정 변경 자동 금지 |
| B3 물리 USB 1대 | NOT TESTED | 별도 승인된 후보, 학교 실제 PC, 일반 사용자 RSA·P5 인증, 기존 8자리 연결, 단절·복구·정리 및 A11 재현 판정 |
| B4 실제 경기와 운영 | NOT TESTED | 2인 실제 경기 → 한 대 22인, 전환/복귀 fence, 결과 ACK·영속, 실제 원장 별도 승인, 열·복구 |
| B5 편의와 확장 | PAUSED | QR native UI/IPC, ADB 배포 통합(라이선스 등 선행), 다중 폰/서버풀은 위 선결 조건 이후 |

현재 공식 서명 자격·학교 endpoint 정상 승인 증거가 없고 별도 V3 조치 요청은 보류라는 PO 지시가 있으므로 B1/B2는 통과 처리가 불가능하다. 아직 해결되지 않았음을 CURRENT에 표시한다. 승인된 보안 검토 없이 시험용 실행물을 신규 생성/배포하여 탐지를 시험하지 않는다. 정식 배포와 실제 설치는 별도 승인.

## 4. 보류 보존 대상
- QR 보드 e9a76cc347230ba1597f8427cc303f81dcb5de6e, Android cf567d44a02a017983c536d9d423a98e254e1c1e, P5 837674ad8be38cf9ced33f28a177344343290168, APK artifact 17081833328. CI 및 무결성 기록 보존. 실제 WinForms UI/IPC·물리 스캔 미완료.
- 기존 학교 matched APK c9387c4/P5 561c92c/game 6e34cc8 및 Windows e65a10f 보존.
- 게임센터 담당 독립 진행/운영 데이터 불변.

다음 작업: 승인 가능한 표준 배포의 서명·라이선스·검증 준비 상태를 확인한다. 보안 판정 및 학교 정책 관문을 충족하지 못하면 blocker HOLD를 유지한다. QR 편의 구현으로 돌아가지 않는다.
