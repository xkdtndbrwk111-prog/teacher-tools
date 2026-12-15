# 5게임 실기기 전 게이트 — 2026-12-15
상태: 최종 CI PASS, 실기기 GO는 파일·서명 검증과 기존 USB 게이트 전까지 **HOLD**. 기존 동결 USB 단독 시험이 우선. 사용자 요청대로 현장 기기 작업 전에서 정지. 최신 CI 확인 시점 상태는 CURRENT를 참조하고, 실패/미완료를 GO로 해석하지 않는다.

## 후보
| 구성 | 정확한 source pin | CI |
|---|---|---|
| P5 | c87828cd084c0b1bbbca5874c5ef7ed90b1b2e21 | [49451371738](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49451371738) PASS |
| 게임 호스트 | 35294bc9c67f105c9ac86b256eb08e42ce9e49f2 | [49447930332](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49447930332) PASS |
| Android | bf5a9c1ba8ea1a8cf27930c090990ab21806a685 | [49451645139](https://github.com/xkdtndbrwk111-prog/HOJA-CLASSROOM-ANDROID/actions/runs/49451645139) PASS / [49451645141](https://github.com/xkdtndbrwk111-prog/HOJA-CLASSROOM-ANDROID/actions/runs/49451645141) PASS |
| Windows 격리 payload | 9202e323543804712c8362f9f505fc714398625d | [49451696656](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49451696656) PASS |
| native+P5+5 host 실프로세스 | 7d9c65b1776bfec0a0e61c3ed76d2dc9b9075275 | [49451416332](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49451416332) PASS |
| archive 검증 도구 | 13c91d139e8fc6a1a21e1aead1c1050b19386360 | [49451741716](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49451741716) PASS |

- Android kr.hoja.classroom.fivegame, version 0.19-rc1-five-game-synthetic, debug key. HOJA-PROVISION-2, combined only, 각 게임 2인, 합성 명부만. 기존 패키지·운영판·동결 2게임과 별개; 이전 후보 ZIP 사용 금지. 두 서버 앱 동시 실행 금지.
- Windows: unsigned NOT RELEASE payload, 설치/업데이트 아님. Prepare는 새 개인 시험 디렉터리 생성만, 실제 연결은 별도 승인. UI 브라우저/네이티브 smoke 및 Linux injected USB는 실제 Windows USB/WebView2/Android 증거 아님.
- 추가 3게임: result-review는 아직 지원하지 않음. 완료 결과 보존, 검토/삭제/퇴역/페어링 회전 권한을 우회하지 않는다. 현재 result-pending roster 차단 및 review capability 분리 재시험 중.
- 실험용 인증정보 없음. private relay full dual 실행에는 별도로 승인된 시험 session, 보호된 board.dat/dual.dat, 폰 session import 필요. 더미 token/실제 학교 정보 사용 금지.

## 장비 연결 전
1. 최종 정확한 핀의 CI 모두 PASS, 특히 6경기 native E2E. 실패 시 STOP. 이전 성공 ZIP으로 대신 시험하지 않기.
2. 해당 Actions artifact의 SHA-256 digest/ID 확인, ZIP 두 개 다운로드 후 별도 [offline verifier](https://github.com/xkdtndbrwk111-prog/teacher-tools/tree/13c91d139e8fc6a1a21e1aead1c1050b19386360/tools/five-game-field-preflight) 사용. outer digest를 신뢰할 수 있는 Actions metadata에서 독립 입력; 파일 목록/CRC/내부 hashes/pins 및 APK 내 lib 확인. CI signer metadata와 local apksigner 실검증 대조. 아직 실제 최종 ZIP 검증 전.
3. [기존 오전 현장 보고](HOJA_S25_FIELD_INTERIM_20261215.md) 복구 항목 준비. 신규 기기 승인·학교 정책·합성 정보·정지/복구/보존 계획 확인. Claude Android 독립 검토, Codex 물리 시험 담당.

## 최초 현장 게이트 (승인 이후, 이번 작업 범위 밖)
- 기존 동결 2게임 키트부터. S25 연결 후 기존 합성 서버 종료 확인, 화면 유지/timeout/알림 원상복구 및 정확한 이전 forward만 확인. [USB V1 절차](https://github.com/xkdtndbrwk111-prog/teacher-tools/blob/c6c5d86e138e3edaba4e004e53e28d6264b359e0/tools/usb-probe-simple/AFTERNOON_PREP.md) TCP/TLS, 독립 IP SAN/pin 확인, unauth HTTPS403, 정상 승인 인증, read-only 60초. 잘못된 pin/권한/forward/단절 즉시 중지. 임의 ADB shell/forward/설치·정책 우회 금지.
- 기존 2게임 인증/2인/22인·failover 게이트는 각각 별도 승인. 이후에만 새 5게임 전용 2인 시험. 학교 실측: 실제 P5+5호스트 프로세스, RSS/PSS·CPU·발열·전력·프레임/응답·경기 ACK, 게임 전환, 같은 boot/결과·명부 격리. 실제 relay 인증이 없으면 cloud 시험 보류. 결과 저장·정리·복구 후 종료.
- 22인/30인·두 폰·운영 배포는 이 후보에서 승인/증명되지 않음.


### 최종 CI 확인 — 2026-12-15 KST
- 최종 핀 유지. [native E2E 49451416332](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49451416332) 실제 시간 6/6 PASS: Bubble→stairs→fish→dance→hockey→stairs, input/reconnect/result ACK, 동일 host/P5 boot 및 단일 deviceGroup 예약. [P5 49451371738](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49451371738) 2/2 PASS. Android 전용 49451645139 및 일반 49451645141 PASS, Windows 49451696656 2/2 PASS, verifier 49451741716 PASS.
- [Windows ZIP 16838406131](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49451696656/artifacts/16838406131), 17924088 bytes, Actions digest sha256:5ef581e2a49d166a272527a26b007b81cfd89eb29fdff0758673be85b9c53a4b.
- [Android ZIP 16839386093](https://github.com/xkdtndbrwk111-prog/HOJA-CLASSROOM-ANDROID/actions/runs/49451645139/artifacts/16839386093), 26000158 bytes, Actions digest sha256:331f8d6fe51d1d9cceb714ee84eae75aa3a61e4e7b5f1ea03f06b6052721e71f.
- 위 digest는 Actions metadata 확인만; 실제 ZIP 독립 검증 및 local apksigner, Claude 검토, 기기/학교 승인 미실시. 소프트웨어 CI 게이트 완료. 신규 5게임 실기기 GO는 위 검증 및 기존 동결 USB 우선 게이트 후. 운영판 변경 없음.


### 5게임 관리자 경로 수정 및 매칭 갱신
- 2게임 usbadmin3 후보 7039e2f의 전용 CI 49456461332와 일반 CI 49456461322 모두 PASS. 별도 [ZIP 16840543511](https://github.com/xkdtndbrwk111-prog/HOJA-CLASSROOM-ANDROID/actions/runs/49456461332/artifacts/16840543511). root alias 재현, canonical root, 경로/링크 차단 및 인증서 DER SHA256/IP SAN JVM 회귀 PASS. 실제 S25 원인 확정·인증 성공은 아직 별도.
- 5게임 관리자 경로 후보 1569080 첫 컴파일에서 five() helper 누락. [수정 98b0627](https://github.com/xkdtndbrwk111-prog/HOJA-CLASSROOM-ANDROID/commit/98b062734b79aaf0bfceba252c584531e7e4663a)에서 기존 BuildConfig.FIVE_GAME_CANDIDATE helper 복구. [전용 CI 49456981199](https://github.com/xkdtndbrwk111-prog/HOJA-CLASSROOM-ANDROID/actions/runs/49456981199) 및 [일반 CI 49456981211](https://github.com/xkdtndbrwk111-prog/HOJA-CLASSROOM-ANDROID/actions/runs/49456981211) 모두 PASS. 동일 경로 및 인증서 JVM 시험, 5호스트 설정/암호화 fixture, 정적 UI gate PASS. [APK ZIP 16842015088](https://github.com/xkdtndbrwk111-prog/HOJA-CLASSROOM-ANDROID/actions/runs/49456981199/artifacts/16842015088), 26001901 bytes, Actions metadata SHA256 7c78a391137d8748aaf55255f2ffba27742fb5a7474ff539ce7e944a827e6bcf. 별도 다운로드 검증 전.
- P5 c87828c 및 host 35294bc 유지, 기존 실제 6경기 native E2E 증거 유지(관리 Activity 경로 실기 증거 아님). Windows 매칭 갱신 3ee33543987a378c54bb3e3d9b4b10beab50614f, offline verifier 2173a39cf382a0b2f55c9f61ff50bba85d718d8f, 새 CI 확인 및 실제 파일/서명 검증 필요. 이전 5게임 Windows/Android ZIP 및 verifier는 superseded. 기존 동결/운영판/설치 앱 불변. 2게임 실기 USB 인증 우선, 5게임 실기 HOLD.
