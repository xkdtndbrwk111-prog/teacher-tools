# 호자보드 에어하키 격리 시험 키트 — 배포판 아님

1.66.75 네이티브 전체 파일을 그대로 복사하고, 시험용 런처·대시보드만 덮어쓴 격리 키트다.
설치판·자동 업데이트·서명판이 아니다. 설치된 호자보드 폴더에 파일을 복사하지 않는다.
기존 퍼즐버블 현장 키트(`hoja76-full-isolated-field-kit-NOT-RELEASE`)와 기존 에어하키 Android 키트는 바꾸지 않았다.

## 시험 Windows PC에서 실행
- 설치된 호자보드를 트레이 **호자보드 완전 종료**로 먼저 닫는다(같은 17439 포트 사용). 다른 프로그램은 종료하지 않는다.
- ZIP을 일반 사용자 폴더에 압축 해제한 뒤 PowerShell에서:
  `powershell -NoProfile -File .\Run-Hockey-Isolated.ps1`
- 스크립트가 전체 파일 해시를 확인하고 TEMP 아래 새 격리 폴더에 복사한다. 관리자 권한 불필요.
  이 키트는 `hockey-candidate.flag`만 만든다. 퍼즐버블 시험 기능 플래그는 만들지 않는다.
- 트레이 **에어하키 메인 서버 연결**에서 실제 P5 서버폰의 사설 IP:포트, 인증서 SHA-256 핀, 1회용 코드를 넣고,
  P5 관리자 승인 후 **연결 완료**를 누른다. 토큰·인증서는 브라우저 화면에 들어가지 않는다.
- 화면 오른쪽 아래 **에어하키 시험** 버튼으로 교사용 작업 화면을 연다(학급 내 개인 대전, 짝수 2~22명, 90초 단판).
- 시험을 끝낼 때 트레이 **호자보드 완전 종료**. 격리 폴더 경로가 출력되며 증거 확인 후 직접 삭제한다.
- 끄기: 트레이 항목을 Shift+클릭 → 확인 → 호자보드 재시작.

## 서버 짝
- P5: teacher-tools `6d8d4ede` (결과 확인 관문), Android 시험 APK(`kr.hoja.classroom.usbrelayreviewlab`)에 `-tags "hockeyclass windowsfieldpair"`로 내장. 정확한 Android 커밋·APK SHA256은 키트의 `field-inventory.json` `matchedCandidate`가 정본이다.
- 게임 호스트: hoja-minigames `6e34cc8` (APK 내장).
- 브로커: 키트를 만든 teacher-tools 커밋(`field-inventory.json` `hockeyBrokerSource`)의 `tools/hockey-board-candidate/native-broker`. 버블·하키 리소스 모두 같은 소스에서 한 번 빌드하며, 리소스별 SHA256은 `embeddedResources`에 기록된다(런처가 SHA256 확인 후 추출).
- (P4 이전 기록: P5 `7bbbde4`, 게임 `1d45f90`, 브로커 `e6c1902` — 더 이상 이 키트의 짝이 아니다.)

## 범위
번호만 표시한다(이름·학급 색·토너먼트는 서버 계약 전이라 비활성). 가상 학생만 사용한다.
실제 휴대폰 QR 스캔, 학교 LAN, 실제 Windows 교실 PC는 별도 현장 검증이 필요하다.
