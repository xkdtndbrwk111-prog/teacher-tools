# HOJA 무디버깅 USB 교사 제어 연결 — 설계 후보 V0.1
2026-12-14. PO: USB 연결 방식 고안, **디버깅 금지**. 이 문서는 설계/시험 기준이며 구현·승인·실기기 PASS가 아니다.

## 목표와 절대 제약
- 교사 PC의 호자보드 ↔ 메인 서버폰 P5 연결만 USB로 대체할 수 있게 한다. 학생은 기존 Wi-Fi로 게임 서버에 직접 접속, P5↔게임 호스트 및 단일폰 기본/선택적 분리형 구조 유지.
- USB 디버깅, 개발자 옵션, ADB/adb forward/reverse, 무선 디버깅, 루팅, 보안 정책 변경, 임의 드라이버 교체 금지. USB 후보의 시험도 이 제한을 따른다. 일반 교사 Windows 계정으로 진행한다.
- 학교 승인 USB 데이터 장치에 한정. 네트워크 차단 정책을 회피하거나 학교망과 외부망을 연결하는 범용 터널·라우터·인터넷 공유 기능을 만들지 않는다. 운영 활성화는 학교 허용과 사용자 승인 필요.
- Supabase 기존 보조 경로 보존, 새 혼합 개발/자동 전환 보류. 직접 LAN도 유지.

## 선택: AOA 전용 앱 데이터 채널 우선
Android Open Accessory (AOA)는 PC가 USB host, 안드로이드가 accessory 모드인 앱 데이터 통신이다. Android 앱에서 UsbManager/UsbAccessory 및 사용자 권한 승인 사용. Android 기기 지원 여부 및 Windows의 **최초 AOA 모드 전환과 재열거 후 데이터 인터페이스** 접근 가능 여부는 별도 확인 필요. WinUSB 자동 설치는 장치 descriptor/compatible ID와 학교 정책에 달려 있으며 모든 갤럭시의 무설치 호환을 보장하지 않는다.
USB tethering은 디버깅이 필요 없지만 네트워크 인터페이스/기본 경로/DNS/인터넷 공유 가능성을 만들므로 기본안 제외. 학교가 명시적으로 승인하고 기존 PC 인터넷 경로, 라우팅 정책, 폰 Wi-Fi 동시 사용을 보존할 수 있는 경우에만 별도 검토. 일반 계정에서 드라이버 또는 관리자 권한이 필요하면 기본 AOA 후보 NO-GO. 승인된 서명 드라이버의 기관 사전 설치는 별도 운영 후보일 뿐 일반 교사 요건 PASS가 아님.
공식 근거:
- https://developer.android.com/develop/connectivity/usb/accessory
- https://source.android.com/docs/core/interaction/accessories/aoa
- https://learn.microsoft.com/en-us/windows-hardware/drivers/usbcon/automatic-installation-of-winusb
- https://www.samsung.com/us/support/answer/ANS10002546/

## 논리 구조
Windows WebView2 호자보드 → 기존 native broker → 기존 P5 TLS HTTP client → 명시적 USB transport adapter → USB bulk stream → Android accessory service → 동일 기기에서 실행 중인 고정 P5 board TLS endpoint.
- P5 포트 28864의 **동일 검증된 board API만** 대상으로 하며 admin loopback 28780/게임 포트/임의 IP·포트는 연결하지 않는다. USB service는 기존 P5 실제 Wi-Fi bind 주소(검증된 설정)로만 동일 기기 내부 소켓 연결. 외부 소켓 리스너 신규 개방 금지.
- Go native client의 transport DialContext 확장 후보. HTTPS URL의 기존 endpoint/IP SAN/기존 SHA256 pin/유효 기간 검증은 그대로, TLS 세션은 USB 경유해 실제 P5에서 종료. USB 연결은 신뢰 자체를 제공하지 않는다. 최초 연결은 기존 교사 승인·pairing 코드·지문 확인, 보드 ID/학급/token DPAPI 유지. 기존 연결 정보와 달라진 pin/IP 자동 승인 금지. 새 장치 탐지/설명 문자열은 인증 증거 아님.
- V0.1 단일 논리 TLS 연결/동시 요청 1개로 시작. USB는 bulk framing + bounded buffers/partial read/write/deadline/cancel/close 처리; 전송 경계에 의존하지 않는 바이트 스트림. 재접속마다 fresh session, 이전 세션 잔여 프레임 폐기. 정규 요청 제한 및 read-only/command receipt 그대로. 일반 네트워크 proxy·shell·파일 송수신 없음.
- USB 해제 중 명령 timeout은 성공/실패 단정 금지. 기존 journal/receipt 조회로 판정, 명령 ID 보존. 새 명령 자동 발송/자동 경기 개설/자동 연결 전환 금지. 학생 게임은 기존 host에서 계속, 보드가 재접속해 같은 방/전광판/결과 복원. 서버 앱이 종료되면 기존 장애 처리.
- 역할 분리형은 USB 케이블을 P5 메인폰에 연결. 게임폰에 별도 USB 필요 없음. PC의 기존 LAN/인터넷 설정은 읽기 전용 확인만.

## 교사 UX 목표
1. 서버폰 앱에서 교실 서버 시작.
2. 데이터 통신 지원 USB 케이블 연결.
3. 호자보드에서 'USB 연결' 선택, 처음 연결 시 휴대전화의 정상 USB 앱 접근 승인 및 기존 학급 연결 승인.
4. 같은 멀티게임 메뉴/QR/전광판/결과를 사용. 평소는 자동 장치 탐지 가능, 경로 전환은 명시적. 연결 없음/권한 거부/정책 차단/인증 실패는 구분.
개발자 메뉴, 디버그 안내, 드라이버 교체 팝업, 네트워크 수동 IP·라우팅 설정은 교사 절차에 없음.

## 단계별 GO/NO-GO
U0 (첫 관문, 아직 미실시): 학교 승인 또는 별도 격리 승인 PC, 일반 계정, 개발자 옵션/USB debugging OFF를 화면에서 확인. 표준 OS 장치 접근으로 S25/Flip5 최초 AOA 요청과 재열거 양 단계가 가능하고 기본 드라이버로 앱 bulk 송수신 가능한지 확인. 정상 앱 설치 절차만 사용(ADB 금지). 장치 정책/권한/드라이버 실패 시 즉시 HOLD, 우회 금지. Android 앱 서명 및 시험 설치물은 승인된 별도 후보만.
U1: 개인정보 없는 nonce echo, 양방향 1 KiB/64 KiB/128 KiB, 10분, 분리/재연결, 화면 잠김/전원/USB 권한 거부. 원래 Windows 경로/게이트웨이/DNS 변경 없고 학생 Wi-Fi 도달 유지 확인. 오류/지연/처리량 실제 측정. 제안 목표 제어 메시지 왕복 p95 100ms 이하(실측 전 보장하지 않음).
U2: mock USB stream transport tests 및 실제 P5 TLS pinned identity, 다른 인증서/다른 반/재생·끊김/partial reads 차단. 무인 자동 경기 재시작 금지. P5 기존 인증/방/QR/결과 계약 그대로.
U3: 승인된 실제 USB 연결로 두 게임 2인 경기 각각, USB 분리 중 학생 경기 유지/기존 방 복원/ACK/결과 확인. 22 합성 부하 및 실제 단말 자격 구분. 단일폰/분리형 동일 빌드 A/B. Supabase 호출 0 목표 실측.
U4: 관리자 권한/디버깅 없이 일반 교사 사용성 및 학교 정책 승인, 서명 배포/회귀/실기기 출시 관문 충족 전 운영 gate false.

## 상태
2026-12-14 현장 PC→S25 LAN 세 포트 TCP 0/3, 실제 S25 자체 TLS 및 학생 iPad HTTP 도달 확인. 차단 원인은 미확정. USB AOA 구현/실기기 테스트 미실시. AOA가 관리자 권한 없는 환경에서 불가하면 무리하게 우회하지 않고 기존 승인 LAN 또는 보조 방식 검토로 돌아간다.
