# 단일폰 USB-only 호자보드 시험 키트 — NOT RELEASE

합성 학급 전용. 설치·업데이트·운영판 아님. Supabase/인터넷 불필요, cloud connector 미생성.
기존 USB·Supabase 자동 전환(dual) 모드와 운영판은 변경하지 않는다.

## 보안 경계 (dual의 USB 쪽과 동일, 완화 없음)
- P5 논리 endpoint `<폰 IP>:28864` TLS: 인증서 DER SHA256 pin + IP SAN + 유효기간.
- 보드 토큰 인증(`/board/v1/me`), 학급 scope, P5 boot + 서버 발급 transport epoch fence, 영속 intent journal/receipt.
- ADB: 이미 실행 중인 승인된 adb.exe 서버(PID/경로/SHA256 고정), 단일 USB serial/transport ID, `tcp:0 → tcp:28866` 고정 forward만. shell/설치/파일/무선/tcpip 없음.
- 토큰: 페어링 명령 프로세스가 claim 직후 DPAPI CurrentUser(`board.dat`,`usb.dat`)에 저장. 평문 파일·로그·명령행 인자 없음. 8자리 코드는 stdin으로만 입력.
- USB 단절: 모든 읽기·쓰기 차단(offline). 같은 boot·같은 fence로만 자동 복귀. 신뢰/식별 실패·boot 변경·다른 epoch는 hold(보드 재시작 = 전체 재검증). 전달 불확실 명령은 자동 재전송하지 않으며 교사 명시 recover/retry만.

## 절차
1. Actions artifact 다운로드·해시 확인 후 개인 폴더에 압축 해제. Windows PowerShell 5.1.
2. `.\Run-USBOnly-Isolated.ps1 -Stage Prepare` → 출력된 TRIAL ROOT 기록. 프로세스 시작 없음. 이 단계에서만 새 격리 root에 호자 시험학교(가상) 6학년 1반 설정을 생성한다. 기존 학교 설정이나 이미 페어링한 root에는 쓰지 않는다.
3. 폰(usbownerlab 또는 동결 비교용 usbadmin3)에서 합성 서버 시작, 관리 화면의 'USB 연결 정보'로 IP·인증서 SHA256을 독립 확인. 연결 코드 발급.
4. `.\Run-USBOnly-Isolated.ps1 -Stage Pair -TrialRoot <root> -Endpoint <IP>:28864 -Pin <sha256> -BoardId <합성 보드ID> -ClassId field-class` 실행 후 코드 입력.
   최초 합성 학급은 PC에서 무작위 24바이트를 소문자 hex 48자리로 변환해 새 보드 ID를 정한다. 기존 연결 학급은 이미 승인된 동일 ID를 유지한다. 운영 보드 ID는 사용하지 않는다.
   `USB_ONLY_PAIR_REQUESTED boardId=…`가 나오면 폰에 표시된 보드 ID 전체를 비교하고 승인. `COMMITTED`/`VERIFIED` 확인.
5. `.\Run-USBOnly-Isolated.ps1 -Stage Run -TrialRoot <root>` → 호자보드에서 게임 선택·합성 명부·개설·QR·학생 접속·시작·전광판·결과 확인.
6. 보드 정상 종료 후 같은 root로 Run 재실행 시 DPAPI 자격 증명으로 복원(재페어링 불필요). adb 서버를 재시작하면 PID 고정 때문에 새 root에서 재페어링.
7. 시험 후 폰 서버 정상 종료, 실제 USB 디버깅 OFF 및 분리. 시험 root는 증거 검토 및 별도 삭제 승인까지 보존. 실제 학생 데이터·운영 데이터 사용 금지.

## 오프라인 가상 학교
- 학교 설정은 최초 선택 모달만 해결한다. NEIS 급식·학사일정·기본 시간표 데이터는 제공하지 않으며 가짜 실데이터를 표시하지 않는다.
- 교육청 `Z00`, 학교 코드 `0000000`은 시험용 표식이다. `neis-live.flag`, `neis-fixture.flag`를 추가하지 않는다. 기존 보안 정책, 학교 데이터 및 운영판을 변경하지 않는다.
- 현재 실기에서 이미 사용 중인 root/DPAPI 프로필을 이 새 키트로 교체하거나 복사하지 않는다. 기존 시험 재개는 기존 버전으로 진행하고, 학교 선택이 계속 차단되면 별도 승인된 격리 root의 개선 시험으로 전환한다.
- Windows에서 파일 실행이 보안 정책으로 차단되면 원인 확인 및 승인된 서명/배포 절차를 검토한다. Smart App Control 등 보안 기능을 끄거나 차단 정책을 우회하지 않는다.

## 최초 연결 대기 후보 (2026-12-16)
- 동일 승인된 ADB owner/DPAPI profile로 보드를 먼저 실행해도 일반 USB 미연결 상태에서는 `USB 서버폰 연결 대기 중`으로 표시한다. 1초 간격(이전 요청 완료 후)으로 읽기 전용 identity만 요청하며, 보드 창이 닫히면 중지한다. P5 인증과 epoch 활성화가 성공한 후에만 게임 조작을 허용한다.
- 미승인/다른 기기, 소유자 변경, TLS/인증 검증 실패, 일반 오류 및 잘못된 메시지는 재시도하지 않는다. 기존 명령 재발송/자동 페어링/새 인증 신뢰/클라우드 연결 없음. 오류가 난 경우 원인 확인 후 정상 재실행한다.
- 이전 정상 연결 이후의 단절/복귀 및 fence/receipt 규칙은 그대로이다. 신규 키트는 신규 Prepare 전용 후보이며 기존 field root에 덮어쓰지 않는다. 실제 Windows↔S25 cold start 검증 전 정식 채택 보류.
