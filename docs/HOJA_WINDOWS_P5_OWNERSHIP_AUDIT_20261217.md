# Windows 호자보드 / P5 기능 소유권 정적 감사 — 2026-12-17 KST

상태: 설계·읽기 전용 소스 감사, 운영 변경 없음. PO 우선순위 Windows 정상 실행/학교 보안 관문 후 1폰 22인, QR/다중 폰 보류. Windows 고정 e65a10f71f81846a0d679018923fa6aacebee24f, P5 고정 561c92cee96c26d9f00e019027c33b10ad91cf09. Android c9387c4/game 6e34cc8 고정은 CURRENT의 학교 matched 후보로 유지; 이번 Android/game 전체 소스 감사 아님. 이전 v016 복구 소스는 참고 기록으로만 보존, 새 후보나 허용 근거 아님.

## 1. 결론
Windows 브로커는 게임 서버가 아니라 제한된 교사측 인증·전송·복구 클라이언트다. P5에 방/인증/권한/명부 스냅샷/전송 fence/receipt/최종 결과 관리가 이미 있고 게임 호스트가 판정한다. Windows에서 해당 권한을 다시 구현하거나 P5로 Windows 고유 기능을 이동할 근거 없음. 보안상 의도된 검증 중복과 양쪽 영속 상태를 중복 권한으로 착각하지 않는다. 구성 변경을 학교 탐지 여부와 연계하여 선정하지 않는다. 별도 프로세스 경계 유지.

## 2. 소스별 소유권
Windows 링크 기준 폴더 [nativeboard](https://github.com/xkdtndbrwk111-prog/teacher-tools/tree/e65a10f71f81846a0d679018923fa6aacebee24f/tools/hockey-board-candidate/native-broker/internal/nativeboard), P5 [serverpool-p5](https://github.com/xkdtndbrwk111-prog/teacher-tools/tree/561c92cee96c26d9f00e019027c33b10ad91cf09/tools/serverpool-p5).
| Windows에 유지 | 소스/이유 | 서버폰의 대응 권한 |
|---|---|---|
| 네이티브 교사 UI·IPC와 화면 | native-webview-pipe.cs, boardnative/main.go, broker.go: 문서·명령 allowlist, navigation fence, 비공개 pipe, SafeState projection | 인증된 응답 및 결과; UI는 투영만 |
| 승인된 Windows USB 연결 | adb_owner_windows.go / adb_board_link.go / board_link.go: 로컬 프로세스·장치·연결 수명주기 관리, 로컬 인증과 cleanup; ADB 내장 배포는 별도 라이선스/공급망 관문 | P5 board TLS listener와 인증, OS USB 승인과 앱 인증 분리 |
| 로컬 자격 보관 및 독점 프로필 | store_windows.go, main.go: CurrentUser DPAPI + LockProfile | P5 보드 등록/토큰 검증; 개인 키/자격 WebView 및 cloud 미노출 |
| 교사 요청 신뢰·재처리 관리 | client.go, manager.go: TLS pin, 요청 ID, expectedRevision, 송신 전 durable intent, 이전 요청 상태 확인 | board_lan.go: 등록/claim/auth, 명령 실행, receipt, 현재 방 |
| 로컬 연결 모드 및 장애 상태 | automatic_coordinator.go, usb_only.go, dual_broker.go: 검증된 로컬 USB 가용성, 쓰기 잠금, 전환 요청 | 동일 P5/보드/학급/boot, P5 epoch fence/receipt, 승인된 최소 relay |
| 기존 교실 데이터 정본 | runtime-src/system/coins.js, server.ps1: append-only TTCoins, seating/coin revision; dashboard 시간표 정책은 기존 계약 | 방별 immutable 번호·이름 snapshot/학생 등록·세션·grant/정산 요청 (학생용 API는 후보; 운영 원장 연동 미완료) |
| 경기 명령·표시 및 로컬 저장 확인 | broker SafeState/Review, C# 허용 IPC, UI 전광판; 실제 원장에 영속 기록 후만 ACK | 게임 호스트 authority: 물리/시간/점수/승패; P5 room/result/receipt 정본 |

의도된 양쪽 검증: C# 입력 allowlist→Go strict schema→P5 authority; Windows 송신 전 intent vs P5 영속 receipt; Windows 연결 직렬화/잠금 vs P5 server fence; Windows 명부 정본 vs P5 경기별 snapshot; Windows TTCoins 원장 vs P5 경기/결과 원장 및 정산 영수증. 의미가 다르므로 하나를 삭제하지 않는다. 학생↔호스트 Wi-Fi/동일 기기 경로 유지, PC를 학생 트래픽 중계점으로 만들지 않음. 두 대 이상 확장 시 보드/학급/기기 ID 분리 유지, 실제 관리 UI/배정은 보류.

## 3. 실제 정적 불일치와 검증 과제
- e65a10f [C# IPC](https://github.com/xkdtndbrwk111-prog/teacher-tools/blob/e65a10f71f81846a0d679018923fa6aacebee24f/tools/multigame76/native-webview-pipe.cs)의 Allowed 목록에 confirm-result-review 없음. 같은 고정 [broker.go](https://github.com/xkdtndbrwk111-prog/teacher-tools/blob/e65a10f71f81846a0d679018923fa6aacebee24f/tools/hockey-board-candidate/native-broker/internal/nativeboard/broker.go)의 runLegacy에는 operation이 있으며 P5 [board_lan.go](https://github.com/xkdtndbrwk111-prog/teacher-tools/blob/561c92cee96c26d9f00e019027c33b10ad91cf09/tools/serverpool-p5/board_lan.go)에 결과 review/confirm endpoint 존재. 해당 C# WebView 메시지 경로로는 허용되지 않는 정적 불일치. 다른 호출 경로/실제 UI/필요 여부는 미검증. review 확인은 결과 삭제/실제 코인 지급/영속 ACK와 동일하지 않으며, allowlist를 무조건 열지 않는다. 사용자·신원·phase·receipt·재시작 시나리오 포함 end-to-end 계약 시험 먼저.
- e65a10f 로컬 manager에 명령 저장·명시적 재시도/복구가 있으며 자동 coordinator는 이전 전송로와 미확정 요청을 차단한다. P5에 옮기는 것으로 보드 재시작 전 송신 의도를 복원할 수 없음. 실제 물리 ADB, A11, hosted private relay, sealed peer opt-in, 전환 중 ACK/원장 미검증.
- 고정 C# Start는 child 및 승인된 profile를 필요로 하고, 파일 없음은 연결 실패. 기존 로컬 교실 도구의 지속 실행과 학생쪽 경기 지속, 교사 화면에서의 신규 경기/정산 보류를 실제 통합 회귀에서 점검. 격리된 파일을 복원/실행하지 않는다.
- 고정 P5 board_roster.go는 인증된 class 및 방별 immutable 번호/이름 snapshot을 다루며 실제 roster stable ID·원장은 Windows에 유지. Game Center phone-only V0.1은 신규 authority worker 계약 후보이며 실제 TTCoins 연동으로 오인 금지.
- 자료 근거: CURRENT/HISTORY, [통합 지도](HOJA_INTEGRATION_MAP.md), [이중 경로](HOJA_DUAL_TRANSPORT_CANDIDATE.md), [학생 API V0.1](HOJA_GAME_CENTER_PHONE_API_V01.md), [정상 출시 관문](HOJA_BROKER_RELEASE_GATE_20261217.md). Windows 63 PASS/4 SKIP 등 기존 CI 49991691975의 기록을 재확인; 이번 신규 실행/CI/산출물 없음.

## 4. 순서
1. Windows 연결 경계 유지, 기존 고정 후보의 실제 기능 계약 검토(위 review 연결 및 fail-closed UI, 기존 도구 유지, 원장/중복 없음). 필요한 구현은 별도 승인 후 독립 후보, 정상 기능 목적만. 
2. B1 전체 구성품 provenance·승인된 배포 신뢰·ADB 재배포권, B2 학교 정상 endpoint 정책 검토. 승인된 정상 통합판 단일 인벤토리와 정확한 SHA 기준. 학교 정책 및 별도 실행 승인 전 설치/실행 금지, 격리되면 중단·정상 판정 대기. 탐지 최적화용 기능 변형/파일 비교 실험 없음.
3. 승인 후 기존 8자리 학교 1폰 물리 USB + A11 판정→2인 실제 두 게임→22인 실제→USB 장애/승인된 relay 복귀 및 최종 결과/원장/발열/복구. 학생 정보는 합성/승인 데이터만.
4. QR/ADB 내장 편의와 다중 폰/서버풀은 위 기본 관문 이후 각각 별도 검증. 정식 배포 HOLD. 이번에는 소스·후보·APK·시험 핀 변경 없이 문서만 기록.
