# HOJA 교사 제어 혼합 경로 — 검토 후보 (2026-12-14)
상태: PO가 방향 검토 동의. 구현/운영 활성화/개인정보 전송/학교 정책 변경 승인 아님.

## 최신 PO 결정 — 2026-12-14 (아래 후보보다 우선)
- 메인폰 직접 LAN 실험 및 단일폰 22인 검증 최우선. 혼합 경로 구현/합성 relay 신규 개발은 보류; Codex A/B 및 실제 LAN 원인 진단 우선. 기존 Supabase 소스/호자1.5 호환 경로는 삭제하지 않고 보조 수단으로 보존한다.
- Supabase를 추후 사용할 경우 메시지 양 최소화: 교사의 명시적 경기 제어와 필수 접수/완료 응답만 이벤트 단위로 검토. 주기적 상태 polling/broadcast, 실시간 전광판·생존·입장 현황·학생별 진행/위치/점수 스트리밍 금지. 전광판은 진행 중 실시간 표시를 포기하고 최종 결과 정도만 표시하는 저기능 보조 모드로 제한. 최종 결과의 필드·개인정보·전달/ACK는 별도 승인 계약 필요; 기존 개인정보 규칙 유지. 자동 fallback 미승인.
- 직접 LAN 전광판은 기존 상세 기능을 그대로 유지. 기존 운영판 및 현장 동결 키트 변경 금지. 아래 문서는 후순위 설계 참고이며 지금 구현 지시가 아니다.

## 근거
- PO 설명: 12/11 임시 프로그램은 P5 없음, 보드↔서버폰 Supabase 제어, 학생 20명은 서버폰 직접 접속. 그날 직접 보드↔폰 경로는 검증하지 않음.
- [12/14 현장](https://github.com/xkdtndbrwk111-prog/teacher-tools/issues/178#issuecomment-7687078594): 폰 간 합성 TCP 양방향 각 1회 성공, PC→각 폰 0/3, 원인 미확정, 실제 A/B 미실시.
- [기존 Android 보드 계약](https://github.com/xkdtndbrwk111-prog/HOJA-CLASSROOM-ANDROID/blob/main/docs/BOARD_CLIENT.md), [서버 계약](https://github.com/xkdtndbrwk111-prog/HOJA-CLASSROOM-ANDROID/blob/main/docs/SERVER_PROTOCOL.md): QR 난수 연결 자격, 암호화 Realtime 최소 중계, 학생 활동 Broadcast 금지. 기존 최종 결과 슬롯 전송은 신규 승인 범위로 자동 승계하지 않음. 금요일 정확한 실행 바이너리/버전은 미확인.
- 신규 [P5 LAN 계약](https://github.com/xkdtndbrwk111-prog/teacher-tools/blob/450789f59e93eba6f9c00f8e031d9bc84d8a3bb0/tools/serverpool-p5/P6_DIRECT_LAN_CONTROL_SPEC.md), board_lan.go: board auth, class scope, commandId/expectedRevision/digest, authoritative P5, receipt/reconciliation. 이 계약 유지.
- AGENTS.md 우선. 운영 manifest/앱, Codex 고정 861af383 시험판 불변.

## 경로
A 직접 LAN: Native Board ↔ P5 ↔ game host; 학생 ↔ game host. Supabase 호출 0.
B 혼합: Native Board ↔ 승인된 Supabase 최소 암호화 relay ↔ P5 ↔ game host; 학생 ↔ game host 직접. 두 서버 역할은 기본 한 폰, 분리 선택. PC 인터넷 단절 시 B 불가. 학생 LAN 단절 시 두 방식 모두 불가.
P5가 유일한 권한/원장, relay는 메시지 전달만; 클라우드에서 방/승패/예약 결정 금지. 브라우저에 자격 노출 금지. 학교 허용 통신만 사용. 교사 최초 명시 선택 및 상태 표시; 자동 fallback/경기 중 자동 경로 전환은 미승인.

## 보안 경계
- 기존 공개 채널 구현 그대로 복사 금지. 별도 목적/환경의 난수 pairing, 폰 화면 승인, 단기 세션/폐기, 방향별 AEAD 키·nonce·sequence, peer/board/session/command 바인딩, 중복/만료/교차 학급 거부. 키 관리/암호 규격은 별도 리뷰 및 테스트 후 확정. RLS/private channel 여부는 실제 승인된 시험 프로젝트에서 검토; public 토픽 이름만으로 인증하지 않는다.
- P5 기존 인증/명령 검증/영속 receipt/expectedRevision 그대로 사용. LAN/relay 공통 commandId, digest, 동일 권한; 중복 start 금지. timeout은 outcome unknown; 같은 P5의 receipt/current로 재조정, 자동 새 경기 금지.
- relay adapter는 명시 allowlist의 typed message만 수용. 임의 HTTP 프록시, admin bearer/파일/학생 token/log/body dump 금지. global AdminToken이나 원장 API 노출 금지. 채널 재연결에도 fail closed.
- 후보 synthetic-only: ping, opaque session/command, readiness/phase, 승인된 최소 교사 명령 및 receipt. QR 자격, 명부, 개별 학생 상태/점수, 실시간 위치/입력, 상세 결과는 relay에 싣지 않는다. aggregate도 운영 허용 필드 확정 전 합성 전용. no persisted cloud student data. 서비스 로그/retention/metadata 확인 필요.
- 학생 명부 및 이름 선택, QR 발급, 개별 전광판 및 원장 저장은 현재 LAN에서 제공되는 필수 기능이다. 혼합 경로에서 개인정보/학생 entry token이 필요한 경우 **미지원 표시**. 승인된 로컬 교사-폰 전달(예: 교사가 직접 확인하는 오프라인 파일/QR) 또는 별도 개인정보 검토 후 명시 승인된 암호화 전달 계약이 필요. 암호화만으로 개인정보 전송 승인 간주 금지. 명부 누락 시 자동 무명부 fallback 금지. 최종 결과를 이름 없는 슬롯으로 바꿔도 재식별 가능, 허가 없이 cloud 전송 금지. 결과는 로컬 영속, receipt 확인 전 삭제/자동 상품 지급 금지.
- 전광판 갱신을 무조건 cloud로 보내지 않는다. 최소 요약 허용 범위/빈도/비용/보존 검토 전 학생별 화면 정상 지원 표시 금지.

## 교사 UX (후보)
평소 직접 LAN만 시도. 실패는 인증 오류/네트워크 오류 구분. 연결 불가 시 '학교 네트워크에서 직접 연결되지 않습니다' 및 승인된 혼합 연결 선택지를 제공(시험/미지원 명시). 교사가 선택하기 전 외부 호출 없음. 동일 방/명부/결과 권한 유지. 혼합 연결 실패 중 경기 자체는 유지하고 새 명령 비활성화. 네트워크 복구 시 자동 중복 실행 금지.

## 단계 및 검증
1. 원인 진단은 Codex #178 기존 고정 키트 유지; PC route/bind/timeout 분류, 학교 허용 LAN 요청. 실제 학생 기록 없음.
2. 독립 브랜치에 로컬 가짜 relay로 synthetic ping/open/start receipt 테스트, duplicated/reordered/dropped/expired/wrong board/modified message 차단, cloud allowlist negative test, LAN 0 호출 회귀. 운영 코드/DB/키 변경 없음.
3. 실제 Supabase 연결은 별도 승인된 격리 프로젝트와 합성 자료만. 명부·QR·개별 결과·전광판 계약과 개인정보 승인 후 기능별 통과. 실제 학교 네트워크 관리자 허용 확인. 직접/혼합 동등한 실기기 22석 및 장애/재접속/결과·ACK, 호출량·비용·지연, 기존 호자1.5 회귀, 배포 게이트.
4. 최초 출시 혼합 지원은 별도 PO 승인. 기존 LAN gate 완화 아님. 지원 불가능하면 명확히 HOLD. 
