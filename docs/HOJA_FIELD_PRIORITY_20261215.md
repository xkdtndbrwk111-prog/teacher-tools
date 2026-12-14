# HOJA 교실 실기기 우선 시험 — 2026-12-15
후보 고정: 보드 673fc4ff79ef61559f60131d08031c7739e16b10 / Android 6b7d171cf802ecb724a9dc22a20cbf2c66bebccf / P5 fcd803467e164d2397caa89c2c8634755e67171c.
2026-12-14 PO 결정: 추가 공개/비공개 격리·HTTP 위조·Presence 실측은 정식 운영 전 후속 항목. 기존 비공개 인증/암호화/epoch fence/명부 비노출 유지. 승인된 합성 계정과 가상 명부로 하는 실기기 시험의 선행 조건에서는 제외. 실제 학생 데이터, 공개 운영, 설정 완화, 보안 정책 제거, 배포는 승인하지 않음. 후보 고정 문서의 이전 선행 조건보다 이 우선순위 적용. Supabase 설정을 오늘 다시 바꾸지 않는다.

## 1. 소스 기반 통신·지연 점검 (실측 아님)
- automatic_coordinator.go: USB 로컬 상태 확인 2초마다, 개별 확인 예산 1.5초. 승인된 정상 단절에서만 relay 시작. 신뢰 불일치는 hold.
- board_relay_standby.go: Android USB 분리 디바운스 1.5초/복귀 3초(이전 Android 후보 명세), 케이블 연결 중 마지막 인증 USB 요청 이후 8초 무응답 + 1초 로컬 확인으로 예비 수신 시작. 실제 Join 성공과 receiver 시작 카운터는 구분. 정상 USB에서 cloud application exchange 0 목표.
- minimal_handoff.go / minimal_relay_client.go: 단절 1회 정상 경로 ready, activate, state 3회 요청/응답(원래 명령 receipt 확인 필요하면 추가 1회). read-only readiness는 최대 3회, 개별 5초 + 간격 0.5초 두 번. activate/state/receipt 각각 최대 15초 transport timeout. 순차 최악 설정 예산은 pending 없는 경우 16+15+15=46초, receipt 포함 61초, USB 감지 및 스케줄 지연 별도. 실제 시간 보장 아님. 각 exchange마다 새 TLS/WS join. 활성화/명령 재전송 없음.
- dual_broker.go: 정상 cloud current UI poll은 캐시만 반환. 교사 상태 다시 확인은 state 1회(+pending receipt); 교사 setup/ready/start는 사전 state, command, 사후 state, 원래 command receipt 4회(추가 미해결 확인은 별도). USB 복귀 read/reconcile은 USB만 사용.
- 2048바이트 평문 상한 + GCM nonce/tag 28바이트 = 최대 2076바이트 sealed / base64 2768바이트 per packet. 정상 3회 왕복 최대 16,608바이트(암호화 payload base64만, JSON/TLS/WS/ACK/JWT/heartbeat 제외). 학생별 이름·점수·입력·QR 없음. 실제 과금 및 트래픽은 별도 실측. P5 수신기 활성 중 protocol heartbeat 20초마다; USB 건강 시 신규 앱 relay 0, 일시적인 전환/종료 지연 고려.
- 위험: coordinator mutex 동안 UI 요청이 대기하고 pipe 40초/host42초/WebView45초 예산보다 handoff가 길어질 수 있음. 느린 경로에서 UI timeout/child 재기동/전환 journal 복구를 관찰. 고정된 ADB owner PID가 종료되고 새 PID로 시작된 경우 기존 profile 재검증/승인 필요(자동 복귀 보장 아님). 만료된 JWT로 fallback 생성 실패 시 hold, USB가 살아있어도 초기 dual profile 로드가 JWT 유효성에 의존. 실험판 한계. 정상 USB 운영과 예비 연결 가용성을 분리하는 것이 제품 개선 우선.
- 구체적인 소스: tools/hockey-board-candidate/native-broker/internal/nativeboard/{automatic_coordinator.go,dual_broker.go,minimal_handoff.go,minimal_relay_client.go,private_realtime_exchange.go,approved_usb_observer.go}; P5 tools/serverpool-p5/board_relay_standby.go.

## 2. 내일 코덱스 시험 순서 (Windows + 승인 S25 1대)
기존 키트 [CI artifact](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49297504833/artifacts/16755383417) 그대로. Android 최신 백업 5번. 기기 설치는 승인된 정상 설치 방법, ADB는 기존 고정 TLS forward 승인 범위만. Prepare -> 승인 페어링 -> 합성 Auth/정확한 membership -> profile 생성 -> 앱 파일 가져오기/boot 검증 -> 임시 파일 제거 -> Run. 이전 health client 종료와 정확한 forward 정리. 신규 Auth는 실제 시작 직전에만 준비. 15분 토큰 시험 제한, 세션이 부족하면 새 시험으로 분리. 프로필 재사용/기존 운영판 수정 금지.

| ID | 시험 | 기록 | 판단 |
|---|---|---|---|
| F01 | USB 정상 60초 idle | USB 상태, cloud 요청/수신기 starts 변화 | 새 앱 relay 0, 상세 UI |
| F02 | 실제 케이블 분리/복귀 3회, 경기 없는 상태 | 분리~최소 화면, 인증~상세 복귀, epoch 증가, boot 동일 | 동일 서버, 자동 복귀, 중복 명령 0 |
| F03 | 퍼즐버블 2인 경기 중 분리/복귀 | 입력 지속, 경기 ID/타이머, QR 숨김, 결과 | 중단/재시작/결과 손실 없음 |
| F04 | 에어하키 2인 동일 조건 | 점수, 두 학생 연결, 결과 | 위와 동일 |
| F05 | 각각 22인(에어하키 11경기) 별도 시험 | 실제 참가/연결 수, FPS/입력 지연/발열, 결과 일치 | 실측으로 용량 판단, 가상 부하와 실제 학생 기기 구분 |
| F06 | 같은 승인 ADB owner에서 forward 유실/일시 무응답, 빠른 케이블 반복 | 무응답 lease, held/returning, 정확한 epoch/receipt | replay 0, 잘못된 서버 자동 연결 금지 |
| F07 | 학교망에서 cloud 경로 불가/느림 | 실패 시간/화면/USB 복구, 학생 게임 유지 | 정책 우회 금지, 성능 개선 자료 |
| F08 | 두 번째 폰 확장 | 단일 메인 유지, 게임 호스트 역할, 1폰 대비 부하 | 1폰 통과 후 별도 승인/실험 |

첫 목표(제안, 실측 전 제품 보장 아님): 보통 케이블 분리/복귀 각각 10초 이내 교사 화면 정착. 10초 이상이면 원인 기록, 45초 초과/자동 복귀 불가면 개선 우선. 안전 확인 없이 지연 줄이려고 epoch/인증/receipt 제거 금지. 학생 게임 영향은 최우선 실패. USB 끊김 동안 화면이 오래 멈추더라도 게임 지속과 교사 제어 장애를 별도 기록. 개인 정보/토큰/키 없이 elapsed-ms, mode, boot 동일 여부, epoch, count, PASS/FAIL/BLOCKED만 저장. 학교망 연결 자체 불가면 해당 단계 BLOCKED, 억지로 통과 처리하지 않음.

## 3. 교사용 제품 개선 방향 (설계, 미구현)
- 최초 1회: 교사 PC/폰 연결과 OS의 정상 RSA 승인, 학교 정책 확인, 한 번만 교사 승인. 기술 상세는 연결 진단 메뉴로.
- 일상: 폰 앱 '교실 서버 시작', 보드 '교실 서버 연결' 자동 확인. USB 정상은 상세 전광판, 예비 모드에서는 '간편 연결 · 학생 경기는 계속됩니다', 모두 불가 시 '교사 화면 연결 복구 중'. 실제 경기 지속 확인 불가 시 '경기 상태 확인 중'으로 표시.
- 기본 연결은 Auth 만료와 분리. 예비 연결은 별도 가용성 상태, 만료 전에 승인된 정상 인증 갱신 또는 수업 전 준비, 실패 시 USB 운영만 허용. 같은 session/fence 보존을 확인할 수 없으면 경기 중 교체하지 않음. 평상시 앱 relay 0, 비밀 파일/대시보드 조작은 일반 교사에게 요구하지 않는 것이 목표. 새 인증 운영 방식은 실측 뒤 확정.
- 공통 게임 경로: 현 dual 후보에서 실제 개설 allowlist는 퍼즐버블+에어하키뿐. 무한의 계단/붕어빵/댄스는 기존 비배포 adapter 설정과 일반 경로 일부 지원이 있으나 dual 후보에서는 비활성. HOJA1.5 별도 보존. 확장은 2종 실기기 결과 이후, 게임별 실제 P5/호스트 명부·결과·화면 계약 검증. 개설 UI만 켜지 않음.
