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
2. `.\Run-USBOnly-Isolated.ps1 -Stage Prepare` → 출력된 TRIAL ROOT 기록. 프로세스 시작 없음.
3. 폰(usbadmin3)에서 합성 서버 시작, 관리 화면의 'USB 연결 정보'로 IP·인증서 SHA256을 독립 확인. 연결 코드 발급.
4. `.\Run-USBOnly-Isolated.ps1 -Stage Pair -TrialRoot <root> -Endpoint <IP>:28864 -Pin <sha256> -BoardId <기존 보드ID> -ClassId <학급ID>` 실행 후 코드 입력.
   `USB_ONLY_PAIR_REQUESTED boardId=…`가 나오면 폰에 표시된 보드 ID 전체를 비교하고 승인. `COMMITTED`/`VERIFIED` 확인.
5. `.\Run-USBOnly-Isolated.ps1 -Stage Run -TrialRoot <root>` → 호자보드에서 게임 선택·합성 명부·개설·QR·학생 접속·시작·전광판·결과 확인.
6. 보드 정상 종료 후 같은 root로 Run 재실행 시 DPAPI 자격 증명으로 복원(재페어링 불필요). adb 서버를 재시작하면 PID 고정 때문에 새 root에서 재페어링.
7. 시험 후 폰 서버 정상 종료, 시험 root 삭제. 실제 학생 데이터·운영 데이터 사용 금지.
