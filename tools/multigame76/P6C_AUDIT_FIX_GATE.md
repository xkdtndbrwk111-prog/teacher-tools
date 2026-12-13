# P6-C 독립 감사 — 첫 실기기 경기 전 수정 게이트

2026-12-13 KST. Claude Code 감사 기준 teacher-tools 05c5f43 / hoja-minigames f1825e3. 사용자 제공 P6C_AUDIT_REPORT.md 및 tests.zip을 GPT가 읽고 우선순위를 재정리. 감사 재현 테스트를 GPT가 독립 실행한 것은 아님. 감사 시점 이후 소스에 적용 여부를 Codex가 최신 HEAD에서 확인한다.

## 역할과 범위
기존 Gate A~C 구현을 중단하거나 새 구조로 재작성하지 않는다. 이 문서는 기존 CODEX_NEXT_GATE_A_GAME_HOST_CONTROL.md의 추가 수정/회귀 요구다. Codex는 기존 두 제어 후보 브랜치에서 구현, Claude는 독립 감사, GPT는 board UI. 기존 브랜치의 미커밋 작업 보존. 첫 실기기는 1학급 비공개 개인전 2명 1회차. 운영판, 공식 APK, 실제 학생 원장, Supabase 예비 경로 변경 금지.

## Gate A — Flip5 제어 리스너에 포함
- P0-2: 송신측 expiresAt=now+5s에서 송신 시계 +1ms라도 거부되는 조건 재현. 서명된 issuedAt/expiry와 제한된 clock skew 또는 인증된 호스트 시각 기반 보정을 설계. 유효기간과 nonce replay 방어를 약화하거나 무제한 허용하지 않는다. 송신/수신/nonce 검증에서 같은 시간 규칙 사용. ±0, 1ms, 200ms, 3s, 6s 및 실제 signed HTTP 지연 시험; 허용·거부 경계를 명시.
- P1-3: envelope.reservationId, payload.reservationId, 실제 host binding의 일치를 action별로 검증. setup 전 prepare는 거부. 일반 loopback admin/학생 경로 호환성은 유지. 과거 완료 결과 조회/ACK는 아래 별도 복구 권한 적용.
- P2-5: 예약 전 capabilities/host-status는 빈 reservation ID를 정상 인코딩할 수 있어야 한다. 가짜 예약을 발급하지 않는다. 실제 runtime support만 광고.
- P2-6: control mode에서 영속 result directory 및 receipt store 필수. 미설정/쓰기 불가 상태로 시작 금지.
- P3-2: P5에서 response MAC/digest/commandId/serverId/boot 및 원 요청의 action/reservation/nonce 또는 request MAC 결합 검증. raw bytes vs canonical payload 규약을 한 가지로 통일, 양쪽 공통 테스트 벡터. 대소문자만 다른 envelope 키도 거부(P3-1, 적은 비용의 파서 보강). 기존 P2/display 인증 및 wire 호환 보존.
- P1-1(호스트 절반): 완료 결과는 현재 활성 reservation이나 boot만으로 조회를 제한하지 않는다. 이전 실행의 실제 session/result identity, 원본 digest, 원래 binding 증거를 보존하고 현재 인증된 동일 enrolled host가 단건 조회 및 ACK할 수 있게 한다. 이전 boot의 mutation 권한을 되살리지 않는다.
- P2-1: 첫 시험 후까지 미뤄도 되나, results API 신규 구현 시 단건 resultId/sessionId 조회 + bounded unacked metadata 목록을 우선 사용하면 이후 재작업을 줄인다. 150석 최대 record와 서명·P5 상한 정합성 시험. 첨부 TestAuditResultsResponseCap은 1~4건 루프만 있어 5건 이상을 실제 검증하도록 확장.
- 기존 durable idempotency receipt, intent/ambiguous crash handling, separate TLS listener, boot fencing, signed HTTP integration 요구 유지.

## Gate B — S25 coordinator
- P1-1: 현재 boot의 인증된 응답이 이전 완료 session의 결과를 전달할 수 있게 한다. enrolled host identity, persisted original binding, reservation/session/game/round/resultId/rulesBuild/digest 및 원본 bytes 검증. 기존 active-start fence를 완화하지 않는다. P5 durable save 이후 exact ACK, 중복 결과 무시, digest mismatch 거부.
- P1-2: orphaned reservation은 quarantine 유지. local-only 교사 승인 resolve(abandoned/result-recovered), 사유와 시각 기록, 미회수 결과를 삭제하지 않음, 자동 release/reassignment 금지. 명시적 resolve 후 새 예약 허용.
- P1-4: restart-safe state fencing. 권장: authenticated P5 boot/generation + monotonic display revision과 durable mutation revision을 구분. mutation은 이전 boot의 expected revision 거부. native/UI는 새 boot의 full snapshot을 검증한 후에만 baseline 갱신. 최종 schema를 GPT에 전달. 단순 UI 비교 완화 또는 매 score마다 disk write는 피한다.
- P2-7: display SSE 설정과 독립적인 P5 enrolled-host heartbeat. 60초 이상 display 없는 경기/인증/예약 유효성 시험.
- P2-8: board commandId/receipt는 영속 저장. P5 재시작 후 동일 명령은 동일 영수증, 다른 payload는 conflict. 보관 정책 명시.
- admin stdout token 노출 방지(P3-4), 학생 이름·비밀·개인정보 최소 저장 및 공개 로그 마스킹. 신규 control channel limiter 분리.

## Gate C — Windows native + GPT UI
- P5의 실제 versioned API/boot+revision/권한/capabilities/score/result schema를 제공. 기존 UI는 monotonic integer revision만 받으므로 새 boot/fencing 계약에 맞게 GPT가 수정할 예정. 임의로 낮은 revision을 허용하지 않는다.
- native TLS/DPAPI/board class scope 및 stale-state masking 검증. 첫 경기 개인전 이외 미지원 유지.

## 재시험 및 완료 기준
- Claude 첨부 tests.zip의 p5_audit_test.go, poolcontrol_audit_test.go는 취약 동작을 재현하면 PASS가 되거나 로그만 찍는 경우가 있다. 원본 보존 후 정상 동작을 assert하는 회귀 테스트를 별도 작성한다. test 결과를 수정 완료로 오해하지 않는다.
- 필수 3-process E2E: (1) clock skew 주입 (2) 결과 durable 저장 직후 게임 호스트 강제 종료, 새 boot로 회수/저장/ACK (3) P5 재시작 후 오래된 mutation 차단 및 새 full snapshot. 추가로 예약 불일치, setup 전 prepare, duplicate command/recovery, quarantine resolve, display 없는 heartbeat.
- audit SSE ReadTimeout 의심은 14초 유지 확인으로 재현되지 않았으므로 임의 변경하지 않는다.
- P2-2 손상 파일 격리, P2-3 저장 실패 복구, 기존 discovery/display rate limit(P2-4), 나머지 P3는 첫 경기 후 별도 개선으로 기록. 운영 확대 전 재검토.
- CI/race/실제 signed HTTP E2E 및 artifact SHA-256 확인. Gate A 후 두 폰의 제어 채널을 별도 승인된 격리 실기기 시험으로 먼저 검증할 수 있다. Gate B/C 전체를 구현하기 전에도 해당 단계 시험은 가능하나, 실제 호자보드-학생 경기 완주는 Gate A~C 후 별도 승인. ADB forward 없이, 학생 직접 LAN, 정상 Supabase 0건. 감사 결과만으로 실기기 PASS 선언 금지.
