# HOJA 교사 연결 대안 검토 — 2026-12-14
## 관찰
[U0 현장 결과](https://github.com/xkdtndbrwk111-prog/teacher-tools/issues/178#issuecomment-7690108434): S25/Flip5 WPD 인식, 각 Samsung 인터페이스 2, 기존 WinUSB 접근 가능 0. 보수적 초기 인터페이스 필터 적용 시험 결과이며 모든 AOA 방법 불가능 증명은 아님. 그러나 교사 기본 경로 채택 HOLD. APK 설치/모드 전환/echo 미실시. 최초 읽기 전용 ADB 조회 지시 위반 기록 보존; 이후 ADB 및 디버깅 전면 금지.
## 대안
- USB tethering/RNDIS: 표준 안드로이드 설정 및 Windows 기본 네트워크 드라이버 사용 가능성이 있어 가장 직접적인 USB 대안. 그러나 인터넷 공유, 기본 라우트/DNS 및 정책 영향 가능. Windows 기본 지원은 이 PC 실제 드라이버/권한 보장 아님. 학교 담당자의 명시적 허용이 선행 조건. 승인 전 활성화 금지. 학교망 우회 목적으로 사용하지 않음. 기존 네트워크/인터넷 경로 및 학생 Wi-Fi 보존이 불가능하면 NO-GO. 별도 NIC/관리자 설정/드라이버 교체/라우트 조작 금지.
- WPD/MTP: Windows 표준 파일 전송 API로 콘텐츠 송수신 가능. raw USB stream과 다름. MTP 확장 명령은 MTP 명령이지 임의 AOA USB control transfer가 아님. 일반 Android 앱은 시스템 MTP 서버에 임의 명령 핸들러를 등록하는 공개 API가 확인되지 않음. 공유 파일은 scoped storage 및 SAF 사용자 선택 필요, 객체 갱신/지연/권한/중복/노출 리스크. 실시간 전광판 및 경기 제어의 기본 전송로로 부적합. 승인된 수동 결과 파일 전달 외 신규 파일 폴링 통신은 보류.
- Bluetooth Classic RFCOMM: USB는 아니지만 Windows Winsock AF_BTH/SOCK_STREAM/BTHPROTO_RFCOMM 및 Android secure listenUsingRfcommWithServiceRecord로 앱 전용 양방향 stream 가능. PC Bluetooth 어댑터 및 학교 정책 허용 필요. IP 라우팅 변경이나 인터넷 공유 불필요. OS 페어링/앱 권한 승인, 기존 P5 TLS pin/학급 인증 그대로. Wi-Fi와 동시 사용, 지연/전광판/끊김 복구 실제 시험 필요. Bluetooth PAN/테더링 금지. 승인된 장치만 별도 후보. 무선 주파수 간섭 가능.
- 기존 LAN 및 기존 Supabase 최소 보조 경로 보존. 추가 cloud 기능 또는 자동 전환 미승인.
## 다음 관문
1. 일반 계정에서 읽기 전용 Bluetooth 어댑터 및 표준 네트워크 어댑터 존재/정책 확인; USB tethering 승인 여부는 학교 담당자 확인. 정책 불명확 시 연결/설정 변경 없음. ADB, 디버깅, 드라이버 변경/관리자 상승, 임의 MTP vendor opcode, 프록시·터널 우회 금지.
2. 승인된 별도 격리 환경에서만 표준 USB tethering 기능 시험 후보: 변경 전후 PC 기본 경로·DNS·인터넷, 폰 Wi-Fi/학생 연결, 정상 P5 TLS, 종료 복원 확인. 기존 인터넷 경로가 바뀌거나 학교 정책 위반이면 중단. 해당 환경 시험은 학교 운영 자격 아님.
3. 학교에서 Bluetooth가 허용되고 어댑터가 있다면 RFCOMM nonce echo 독립 후보 검토, 기존 native boardLink seam 재사용, 실제 하드웨어 및 성능 검증 전 운영 금지.
## 공식 문서
- https://learn.microsoft.com/en-us/windows/win32/wpd_sdk/supporting-mtp-extensions
- https://learn.microsoft.com/en-us/windows/win32/wpd_sdk/wpd-application-programming-interface
- https://developer.android.com/training/data-storage/shared/documents-files
- https://learn.microsoft.com/en-us/windows-hardware/drivers/network/remote-ndis--rndis-2
- https://www.samsung.com/us/support/answer/ANS10002546/
- https://developer.android.com/develop/connectivity/bluetooth/connect-bluetooth-devices
- https://learn.microsoft.com/en-us/windows/win32/bluetooth/bluetooth-and-socket
