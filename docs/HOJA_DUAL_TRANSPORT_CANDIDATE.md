# HOJA 이중 연결 후보 — USB ADB 우선 / Supabase 예비
PO 최신 결정: 두 모드 동시 지원, USB 디버깅 우선, 케이블 단절 시 Supabase 자동 전환 및 USB 재연결 시 자동 복귀(경기 중 포함). 기존 USB 디버깅 금지는 승인된 전용 서버폰 후보에 한해 해제. 학교/기기 소유자 허용 필수. 일반 교사 운영판, 실제 배포, 운영 Supabase 변경은 아직 승인/검증되지 않음.

## 공통 규칙
- 1폰 기본 P5+게임 호스트, 학생 직접 Wi-Fi. 기존 P5 권위/보드 인증/학급 scope/TLS pin/명령 ID/receipt/journal/결과 영속 보존. 추가 폰 선택 확장. 직접 LAN은 기존 승인 환경에 보존.
- 최초 1회 학교 및 교사 승인·동일 서버 페어링 후, USB 인증 및 준비 성공 시 우선. USB 물리 단절/가용성 상실 시 승인된 Supabase 최소 중계 자동 전환, USB 재연결·인증 성공 시 자동 복귀(경기 중 포함). 미승인 경로/다른 기기·학급/인증 실패는 자동 신뢰 금지. 전환 시 교사 명령 잠시 정지, 동일 P5/보드/학급/boot 검증, 이전 전송로 쓰기 차단 및 P5 전송 epoch fence, 영속 receipt 재조정 후 단일 전송로 재개. 미확정 명령은 원래 ID 유지, 자동 재발송 금지, pending/missing이면 읽기만 허용. 학생 게임과 P5 역할/방 유지. USB 활성 안정 상태에서 신규 relay 연결/호출 0; 전환·정리 구간 통신 별도 계수. Supabase 전환 즉시 상세 전광판 수집/전송 중지, 최소 화면만; USB 복귀 후 새 인증된 상세 snapshot 복원. 최초 승인/페어링만 교사 조작, 정상 전환은 자동.
- USB는 기존 상세 전광판과 QR/명부/결과 API를 원래 인증 경계 안에서 사용. Supabase는 기존 최소 relay 후보, 학생 상태/명부/입력/실시간 점수/주기 broadcast 금지. 최종 요약/QR 개인정보 계약 별도 승인. 기존 호자1.5 불변.

## USB 구현 규격
- 교사는 학교 승인 전용폰에서 개발자 옵션/USB 디버깅, 케이블 연결, OS RSA 팝업 허용. 호자보드는 native-only ADB 관리 목표. 자동 드라이버 설치/권한 상승 없음. 기존 Windows 드라이버 안 되면 Supabase 선택. 개인폰 권장하지 않음. ADB 권한은 일반 통신보다 넓으며 앱 내부 명령 제한은 OS 디버깅 권한 자체를 축소하지 못함.
- 기존 P5 Wi-Fi logical endpoint :28864, TLS IP SAN 및 pin, Host 그대로. opt-in P5 별도 127.0.0.1:28866 TCP4 listener, 동일 handler/client limit/authority, 기존 admin :28780 및 학생 ports 노출 금지. ADB only fixed forward local loopback dynamic port → phone tcp:28866. No arbitrary forwarding, shell, files, install, root, wireless debugging, tcpip, remove-all, routing/DNS changes. Exact owner serial/transport ID + mapping/listener validation before connect/cleanup. OS authorization not P5 authentication.
- 초기 native/loopback 모의 후보의 SHA와 근거는 [변경 이력](HOJA_MULTIGAME_HANDOFF.md) 참조. 현재 통합 후보/검증 수준은 [CURRENT](CURRENT.md) 기준. 초기 미연동 기록을 최신 구현 상태로 해석하지 않는다.
- ADB distribution gate: Google SDK [terms](https://developer.android.com/studio/terms) restrict redistribution except applicable third-party licenses; cannot blindly bundle official Platform Tools archive. Review AOSP adb and all Windows dependencies/NOTICE/licenses, obtain approved reproducible redistributable build or approved user-local install/download under terms. No binary distribution now. [ADB command reference](https://developer.android.com/tools/adb), [AOSP adb man page](https://android.googlesource.com/platform/packages/modules/adb/+/refs/heads/main/docs/user/adb.1.md).
- Physical tests: approved PC/phone only, normal RSA approval; initial authorization and single approved USB phone, controlled ADB version/server/listener verification, no shell/install/extra forward in board mode; synthetic P5 TLS pairing/Me/current, actual two games 2 seats then 22, route/DNS unchanged, USB loss/reconnect/receipt/QR/final, cloud 0 on USB, no unowned mapping removal, shutdown cleanup. Supabase isolation tests in parallel; both modes and automatic bidirectional handoff explicit release gate. If unauthorized/ambiguous/driver incompatible, stop USB path.

## 자동 전환 구현 관문 (최신 PO)
- 대상은 동일 P5 인스턴스/보드/학급/부트 및 동일 원장이다. P5의 재시작이나 다른 물리 서버는 일반 전환이 아니라 별도 복구 절차. 로컬 장치 연결 알림만으로 인증 성공 간주 금지. 인증/신뢰 실패는 읽기·쓰기 차단 및 별도 확인.
- 준비/전환 중에는 명령 UI 잠금, 이전 전송로의 신규 쓰기 차단, P5가 발급·영속 관리하는 전송 세대 fencing 및 이전 명령 receipt를 확인한다. 지연된 Supabase 명령이 USB 복귀 뒤 실행되지 않도록 서버 측 fencing 필수. 전환 전 이미 처리된 명령을 재발송하지 않는다. 미확정 명령의 committed/abandoned 영속 확인 전 신규 명령 금지. pending/missing은 단정하지 않고 승인된 읽기/복구만.
- 자동 전환이 가능하려면 두 경로의 승인·페어링 정보가 사전 준비되어야 한다. USB 안정 시 신규 relay 연결 0 목표를 유지하기 위해 USB 단절 뒤 cloud 연결을 시작하는 cold standby; 실제 연결 지연은 실측. USB 재연결에는 안정 확인/debounce, 이전 cloud 전송 종료와 인증된 최신 상세 상태 조회. 반복 끊김·복귀에 따른 과다 호출 방지. 둘 다 불가하면 학생 게임 유지 및 교사 제어 오프라인 표시.
- 초기 순수 상태 모델 및 이전 경기 중 고정 규칙은 이력으로 보존한다. 현재 후보·연동 수준은 CURRENT 참조. 실제 인증·전환·복귀 및 게임 실기기 통과 전 운영 가능하다고 보고하지 않는다.
- 검증: USB→cloud→USB 실제 경기 중 반복; 단절 직전 open/start/receipt/최종 ACK, 이전 경로 지연 패킷, 중복·순서 변경·다른 서버/boot·학급·신뢰 실패, 양쪽 끊김, USB 안정 시 신규 relay 0, cloud 중 학생 실시간/상세 전광판 0, 2인 및 22인. 실제 시험 후 운영 승인.
