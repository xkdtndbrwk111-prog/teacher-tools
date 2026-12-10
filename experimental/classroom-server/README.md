# 교실 서버 호자보드 연동 준비 (2026-12-11)
상태: 독립 개발 시제품. 운영 배포 금지. 기준 main adf272a6bca75d165ad6af222b90fc60f2b66845 (NativeOnly 1.66.71 게시 기록). 일반 release.json 및 runtime-src의 1.66.43을 최신 NativeOnly 원본으로 사용하지 않는다.

## 확정된 제품 정책
- 학생 접속 인원, 목록, 입퇴장, 재접속, 점수 변동, 이동, 문제 풀이, 다운로드 상세 진행률은 호자보드로 보내지 않는다. 접속 인원은 서버폰에서만 표시한다. 학생 간 진행 위치는 LAN에서만 공유한다.
- Supabase는 교사 명령과 응답, 필요한 연결 상태, 준비 완료/실패, 최종 결과 일괄 전송 및 영속 정산 ACK에 한정한다. 서버 송신 경계에서 제거해야 하며 수신 필터만으로 비용이 절약되는 것은 아니다.
- 호자보드는 콘텐츠 준비/개설/삭제, 카트리지 선택, 시작/일시정지/재개/시간 조절/종료/입장 제어를 담당한다. 미설치 콘텐츠는 개설 시 자동 준비. 설치 버전은 회차 동안 고정.
- 1.5 우선, 다른 게임의 개별 기능은 보류. 기존 GAS 운영판 유지.
- QR은 교사용 별도 화면에만 표시, 학생 입장 QR과 분리. 실제 암호화와 자격 교체/폐기는 서버의 합의된 규격 이후 연결한다.
- 결과 재전송은 기존 호자보드 영속 코인 원장에 결과 고유 ID와 지급을 원자적으로 기록한 뒤 ACK한다. 코인 지급 정책 미확정 상태에서 임의 지급 금지.

## 파일
teacher-controller.js: 네트워크·정산과 분리한 교사 제어 상태 머신, 필드 허용 목록, 중복 클릭/오래된 응답 차단.
teacher-controller.test.cjs: Node test runner 회귀 시험. 실행: node --test experimental/classroom-server/teacher-controller.test.cjs
이 상태 머신의 action 및 reply 객체는 내부 추상 인터페이스이고 실제 APK의 wire API가 아니다. 어댑터가 dev3 계약에 맞춰 변환해야 한다. 실서비스 자동 재시도, ACK, timeout 및 인증은 여기서 구현하지 않는다. 900초는 시험 예시이며 실제 게임 시간 정책을 대체하지 않는다.

## 소스 기준
- teacher-tools main adf272a6bca75d165ad6af222b90fc60f2b66845: stable/native-v1/latest.json의 NativeOnly 1.66.71. 실제 서명 패키지 검증/원본 확보 후 기존 UI에 통합.
- SMQ-Project-A main 60ede130f649c973b0a0e6d2c0c6701e3dcbf441: R5 38단원/1411문항 배포 계약. experimental/usage-v4-unified/build_unified_gas.py --game approved-rc 및 assemble_hoja15_production.py 확인. 12월 6일 통계 후보 5f4422616fc832870bb16617b258f48de7f4b8d2는 게임 변경 아님; 실제 GAS 배포와 일치 여부는 미확인.
- 호자 1.5 HUD: 점수 HUD 아래 22px, 학생 번호 선 위, 1→2→동굴→3→4, 동굴 내 이동 표시 고정, 문제 오버레이 유지.
- 서버 dev2는 보고서 기준 모의 시험 통과, dev3의 실제 통합 계약/빌드 미확보. 기존 운영 소스 및 배포 피드 변경 금지.

## 다음 통합 게이트
1. dev3 계약 및 예제 클라이언트 수령 후 교사 명령/오류/상태/결과 ACK 어댑터 검증.
2. NativeOnly 정확한 최신 소스와 원장 API에 통합. 학생 실시간 필드 미포함 여부를 송신 로그에서 검증.
3. GAS 게임을 격리 복원하여 로컬 호출 어댑터 및 실제 위치/HUD 연결; 게임 규칙 보존.
4. 실제 Android 30대 학급 시험 전까지 모의 데이터만 사용. 실제 배포 별도 승인.
