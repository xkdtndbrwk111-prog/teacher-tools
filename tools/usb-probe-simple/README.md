# HOJA USB probe V1 — 최소 연결 시험 (NOT RELEASE)
PO 요청: 통합 시험을 중단하고 USB 물리 통신부터 분리 검증. 실제 S25/Windows 또는 Mac에서 Codex 담당. 기존 APK 6b7d171 / P5 fcd8034 유지. 기존 운영 호자보드 및 시험용 health client 동시 실행 금지. 합성 시험 서버만 시작; 앱이 두 게임을 함께 시작하는 것은 그대로 두되 경기는 하지 않는다. Supabase 계정, 인증 코드, 게임 개설 불필요. 실제 데이터 금지.

## 순서
0. 이전 중단 보고서 HOJA_S25_FIELD_INTERIM_20261215.md의 종료/설정/알림/forward 복구 확인부터. 승인된 시험폰 한 대, 정상 RSA, 신뢰된 ADB 소유자. 학교 정책 준수.
1. 기존 시험 앱에서 합성 서버 시작. 다른 도구/호자보드는 시작하지 않는다. 승인된 ADB로 기기와 forward 목록을 확인. 기존 타 프로세스/forward 보존. Codex가 지정 P5 loopback TLS 28866에만 새 forward를 생성: adb -s <승인 serial> forward tcp:0 tcp:28866. 반환된 포트를 기록. 임의 포트/셸/설치/파일 접근 금지.
2. Python 3.11+에서 python HOJA_USB_Probe_V1.py --port <반환된 포트>. TCP PASS는 PC 측 forward listener 접속일 뿐, TLS PASS는 TLS peer 응답 도달. 아직 인증서 신원 미검증, HTTP 미전송. 인증 없이 물리 경로를 확인. 관찰된 fingerprint를 신뢰 기준으로 채택하지 말 것.
3. 앱/신뢰된 기존 시험 준비 기록에서 독립 확인한 P5 논리 IP 및 인증서 SHA256 지문이 있을 때만 python HOJA_USB_Probe_V1.py --port <포트> --ip <P5 논리 WiFi IPv4> --pin <독립 확인 지문>. TLS leaf pin/IP SAN/유효기간 검증 후 GET /board/v1/me (Host IP:28864, credential 없음) 한 번. 예상 403 = 인증된 서버 신원에 대한 HTTP 도달과 정상적인 무인증 거부. 페어링이나 인증된 보드 요청의 성공 아님. 지문을 확보 못하면 2단계 결과만 보고. 본문 출력/저장 없음.
4. 2, 3단계를 각각 기록. 닫힌 포트/forward listener만/실제 TLS 응답/인증된 HTTP 거부를 분리. TCP 성공만으로 USB end-to-end PASS 금지. 연결 실패 시 exact stage와 error type 기록. 2단계부터 먼저 집 환경에서 반복 가능; 학교망의 앱 시작 조건은 별도 확인.
5. TLS/HTTP 도달 확인 후에만 앱 연결 코드 발급 화면 미표시 원인 및 health client Windows 0600→실제 ACL 호환 검증을 분리 작업. 다음 시험은 정상 승인 pair+GET transport/state, 그 뒤 60초 USB 유지. Supabase, 전환, 게임은 후순위. 현재 도구는 pair를 수행하지 않음.
6. 자신의 정확한 forward만 제거, 합성 서버 종료, 설정 원복 확인. 운영 앱/설정/데이터/시험 APK/기존 동결 보드 변경 없음. issue #178 및 인수인계 갱신.

## 검증 범위
GPT 컨테이너의 합성 TLS 서버에서 실제 스크립트 5/5: discovery(no HTTP), wrong pin(no HTTP), wrong IP SAN(no HTTP), valid pin+SAN(403, 정확한 Host 및 무인증 GET), closed port. 실제 P5/Windows/USB/학교망 테스트 아님. 파일 SHA256 5c029a350a6593ddbdf93961a830bf3d4a6347384211e25e7644007fdd3f8bb4. Python 표준 라이브러리만 사용. 고정 loopback 접속 외 네트워크, ADB 실행, 파일 변경, 비밀 수집 없음.
