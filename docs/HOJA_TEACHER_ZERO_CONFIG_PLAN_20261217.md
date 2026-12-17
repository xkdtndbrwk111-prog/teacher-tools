# 교사 무설정 연결 통합 후보 (2026-12-17)
상태: 설계 후보, 구현/CI/실기 미실시. 운영판 및 동결 키트 변경 없음.
## 목표
교사는 교실 서버 시작 및 최초 명시적 등록/OS 승인만 수행한다. Python, PowerShell, IP, 포트, ADB, Supabase 설정을 일상 UI에 노출하지 않는다.
## 확인된 구조
e65a10f의 native-broker/cmd/boardnative/main.go는 stdin/stdout private child process이며 profile lock, mutually exclusive mode, Broker.Close를 관리한다. native-launcher/patch_hockey_launcher.py는 C# WebView2 bridge 및 embedded broker를 구성하며 dual trial 단일 owner를 강제한다. 따라서 UI 통합과 프로세스 통합은 별개다. Go 코어 재작성이나 DLL 전환은 아직 승인된 구현이 아니다.
## 작업 순서
1. 기존 native-pair-dialog.cs, native-webview-pipe.cs 및 provisioning 계약의 중복/권한 경계 분석.
2. 네이티브 등록 마법사 후보: 미등록 → 기기 확인 → 명시적 승인 → 동일 학급 검증 → 보호된 저장 → 연결 확인. 취소/실패는 기존 등록 불변, 불확실한 claim 재전송 금지.
3. 교사 상태: 등록 필요 / 연결 중 / 연결됨 / 임시 연결 중 / 연결 확인 필요. 상세 진단은 별도 관리자 화면. 상태는 인증된 실제 증거에서만 도출.
4. 기존 USB 우선, 승인된 relay 최소 모드, epoch fence, receipt, DPAPI, profile lock, 단일 owner 유지. 학생 트래픽은 폰 직접. 클라우드 미승인 시 USB만, 자동 신뢰 금지.
5. 격리 후보에서 UI 상태/취소/재시작/실패, 기존 통신 회귀 및 두 경기 결과 ACK 검증. 22인 실제 시험과 배포/rollback 별도.
## 보안
V3 격리된 바이너리의 실행/복원/재포장/탐지 회피를 목표로 하지 않는다. 기존 HOLD 유지. 통합 후보도 정상 보안 검토 및 학교 실행 승인 전 현장 실행 금지. 별도 프로세스의 장애 격리 이점을 유지할 수 있으며 실제 단일 바이너리 여부는 기술 검토 후 결정.
## 다음
기존 C# 등록/bridge와 Go provisioning 경계의 실제 소스 검토 후 독립 후보 브랜치 구현. 게임센터 내부 변경 없음.
