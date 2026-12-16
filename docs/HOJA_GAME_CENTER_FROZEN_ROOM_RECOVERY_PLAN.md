# 게임센터 — 동결 대기실 복구 후보 설계
2026-12-16 · 게임센터 담당 · 계획/미구현. 운영 승인 아님.

## 근거 및 범위
기준 backend 694f45c6aeda80b2580e28b18febc83d9bf01c2e, CI 49723202542 contracts/actual-host SUCCESS, TestStudentFreshAuthority PASS. 기존 종합 회귀 49723768722 최종 판정 전 구현 보류. APK, 실제 P5 실기 핀, 실제 TTCoins, USB, Supabase 및 운영 데이터는 변경하지 않는다.
현재 scopedAdmission은 경기·대기실 ID, revision, 정렬된 좌석, 등록 revision 및 경기별 등록 proof를 영속화한다. 그러나 phoneapi.Server.rooms/replays는 휘발성이며 방장·원래 참가 순서는 저장하지 않는다. 기존 fresh/settle.close는 frozen room 소실 시 실패한다. 단순히 동일한 참가 번호로 방을 재생성하면 등록 해제·기존 거래·동시 방 상태를 우회할 수 있다.

## 1차 범위
- 원래 방장 ID와 원래 참가 순서의 non-secret 메타데이터를 동일 scoped allocation에 원자 저장. ReadyFriends의 정확한 ready snapshot에서 취득, freeze 시 revision/owner/membership 일치 검사. 전원 동일 학급 및 기존 proof 검증. 신규 evidence 없는 기존 allocation에 소급 생성 금지.
- 재시작 후 아직 start 전인 동결 방만 복원 후보. 현재 저장소 정상, 동일 P5/호스트 boot·epoch·setup, 준비 유효 기간, 현행 등록 proof/명부·policy lease, 동일 match/room revision 검증. 미확정 차감, payment, prepare receipt, active/complete/quarantine/abort는 신규 시작 재개 대상에서 제외. 해당 경우 기존 거래 조회/정산 조정기로 전달.
- 복원은 trusted internal API only. 원래 roomId/matchId/revision/owner/membership/ready를 그대로 복원, 임의 참가·방 변경 금지. 기존 동일 snapshot이면 멱등 성공, 다른 room/member 충돌이나 한도 초과는 전체 거부. 브라우저 데이터로 상태 복구 금지. 현재 등록 및 정책을 독립 재검증하기 전 학생 endpoint 활성화 금지. host bearer, session token, raw registration generation 저장 금지.
- 일반 미동결 방/replay 전체 영속화는 별도 범위. 이미 차감된 경기나 실제 호스트 장애 시 정산 조정기는 durable receipt만 읽고 동일 transaction ID 유지. unknown debit/prepare 자동 재전송 금지.
- 정상 종료 및 ACK 완료된 방은 별도 terminal cleanup 경로로 처리; 복구 과정에서 다시 open 상태로 노출 금지. 기존 P5 result/settlement 및 ACK가 증거. 비정상 종료/fence/환불 기한은 별도 후보 및 사용자 승인.
- 원래 owner/순서가 없는 legacy room은 복원 거부. 개인정보 보존/삭제 정책 승인 전 실제 학생 데이터 사용 금지. 제한된 합성 test scope.

## 필수 검증
| ID | 조건 | 기대 |
|---|---|---|
| R1 | 원래 방장이 번호가 큰 학생, P5와 phoneapi 재생성 | 정확한 방장/좌석/revision/attempt 유지 |
| R2 | 같은 복원 요청 반복 | 새로운 방/attempt/거래 없음 |
| R3 | 등록 revoke/re-enrollment, 명부/정책 revision 불일치 | 거부, 차감 0 |
| R4 | 만료 또는 다른 host boot/epoch/setup | 거부, 신규 prepare 0 |
| R5 | proof/owner/순서 누락, 다른 학급, 충돌 방 | 원자 거부, 부분 복원 없음 |
| R6 | 기존 charge intent/payment/unknown prepare | 신규 시작 복원 금지, 동일 거래 읽기 전용 |
| R7 | 정상 terminal/ACK 이후 재시작 | 방 재오픈 없음, cleanup 재시도 멱등 |
| R8 | 실제 Bubble/Hockey 3/0코인 브라우저 회귀 | 이전 정상 흐름과 정확한 차감/정산 유지 |

통합 CI 최종 PASS 확인 후 구현. 그 전에는 안정 핀 승격 및 운영 활성화 금지.
