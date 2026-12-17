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

## 5. B1 후속 — 읽기 전용 파일 신뢰 검증 (2026-12-17)
- 별도 audit/windows-release-signature-gate-20261217 [506ede5](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/506ede5809ddd3ba863abfce3ae3f2eb95e3af1d): Test-WindowsReleaseFile.ps1. 승인된 독립 기록의 최종 파일 SHA256과 서명자 DER certificate SHA256, Windows Authenticode Valid 확인. 읽기 핸들 유지 및 검사 앞뒤 해시 검증. catalog/embedded signature type을 구분해 기록. FILE_IDENTITY_PASS는 해당 파일의 좁은 identity 검사 결과만 의미, endpointApproval/releaseApproval=NOT_EVALUATED. 신뢰된 디렉터리의 승인된 접근 가능 파일만 검사; 격리 파일 복원이나 실행 금지. Microsoft 공식 문서 https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.security/get-authenticodesignature.
- [CI 49982130425](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49982130425), job 154065458606 SUCCESS, 로그에서 Windows PowerShell 5.1 및 PowerShell 7 각 6/6 확인. 미서명 inert fixture, 잘못된 해시/경로/서명자 및 기존 Windows 서명 파일 positive control. fixture pin은 합성 검증만, 운영 신뢰 근거 아님. HOJA 바이너리 빌드·실행·서명·배포, V3 스캔/조작 없음.
- 정본 stable/native-v2/latest.json (1.66.75) payload 읽기: file entry 34개, EXE/DLL 6개(Setup.exe, launcher, server, WebView2 Core/WinForms/Loader), ADB 항목 0. payload/signature envelope 존재를 확인했으나 이번에는 서명값 자체나 개별 파일 인증서를 검증하지 않았다. 기존 manifest 서명과 Windows Authenticode는 서로 다른 검증 관문. embedded broker 포함 모든 실행 구성요소 및 설치/업데이트/rollback의 최종 서명/해시와 승인된 signer inventory 필요.
- Google 공식 Platform-Tools 배포 및 라이선스 https://developer.android.com/tools/releases/platform-tools : SDK 약관 3 및 각 오픈소스 구성요소 라이선스 확인 필요. 기존 사용자 별도 설치 ADB 경로 유지. 공식 ZIP 전체 재배포 권리·정확한 구성요소 라이선스/NOTICE·Windows 서명 및 해시 승인 미확인 → 내장 보류. 서명 자격/정상 학교 보안 판정 없이 현재 후보를 서명 완료/실행 가능으로 표시 금지.
- 후속 판단: 검증 도구 CI는 PASS, 실제 HOJA 승인 서명/정상 endpoint 판정은 HOLD. 사용자/권한 있는 운영자의 코드서명 자격 및 학교 정책에 맞는 정상 보안 판정 없이는 B1/B2 종료 불가. 기존 키·계정 탐색/변경, 자체 신뢰 인증서 등록 또는 외부 샘플 전송 없음.

## 6. 공식 코드서명 자격 확인 (2026-12-17)
- GitHub repository metadata public; main 루트 LICENSE, LICENSE.md, LICENSE.txt, COPYING 네 경로 조회 404. 공개 저장소라는 사실만으로 OSS 라이선스/전체 구성요소 배포 권리를 확정하지 않는다. 라이선스 변경 금지(별도 PO 승인).
- Microsoft Artifact Signing [공식 quickstart](https://learn.microsoft.com/en-us/azure/artifact-signing/quickstart): Public Trust 한국 조직 지원, 개인 개발자는 미국/캐나다 한정. 한국 개인사업자 등 구체 법적 자격은 별도 심사. [공식 가격 안내](https://azure.microsoft.com/ko-kr/products/artifact-signing/) Basic USD 9.99/월, 실제 계약/환율/세금 확인 필요. 현재 사용자 조직 자격 및 승인 여부 미확인. 등록/구매/결제하지 않음.
- [SignPath Foundation 조건](https://signpath.org/terms): 무료 OSS는 전 구성요소 OSI 라이선스 등 조건 충족 필요. 현재 프로젝트 적격성 미확인, 무료라고 확정 불가. 특정 CA의 개인 코드서명 발급 가능 여부는 신청 국가/상품/신원확인 조건에 따라 확인 필요. 예: [Sectigo 개인 심사 안내](https://support.sectigo.com/ES_KnowledgeDetailPage?Id=kA01N000000zFOf). 신청하지 않음.
- 다음 결정을 PO에게 확인: (A) 기존 승인된 Windows 코드서명 인증서 사용 가능 여부 (B) 한국 소재 승인된 조직 명의 서명 자격 보유 여부 (C) 개인 CA 발급 및 비용 검토 여부. 신분증/키/비밀번호를 대화에서 요청하지 않음. 어떠한 서명도 V3 정상 판정의 대체가 아니므로 B2는 독립 HOLD. 해당 결정을 받기 전 새로운 HOJA 실행물 변경/생성/서명/설치/배포 없음. 기존 운영판, QR, 시험 핀 유지.
