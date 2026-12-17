# P1 결과 검토(confirm-result-review) 실제 P5 프로세스 시험

CI 전용 시험이다. 운영 코드, 고정 후보, 학교 PC는 바꾸지 않는다. 학교 PC에서는 빌드하거나 실행하지 않는다.

- `p1_result_review_p5_test.go` 파일은 CI에서 고정판 e65a10f의
  `tools/hockey-board-candidate/native-broker/internal/nativeboard/` 폴더에 복사한다. 그래서 `package nativeboard`의 비공개 도우미
  (`usbOnlyP5`, `testBoardLink`, `pairUSBOnly`, `memoryCommit`, `memoryJournal`, `openUSBOnlyManager`,
  `newUSBOnlyCoordinator`, `privateBoardTLS`)를 그대로 쓴다.
- P5는 고정판 561c92c를 `-tags windowsfieldpair`로 빌드한 실제 프로세스다(`HOJA_SYNTHETIC_P5_BIN`).
  보드 설정은 `usbLoopback+dualTransport`이고, 보드 연결은 `127.0.0.1:28866`으로 주입한 USB 링크다.
- 실행 방법: `job.yml.txt`(ubuntu-24.04, Go 1.23.12).

## 시나리오(실제 흐름 사용, 상태 파일 주입 없음)

1. 시험 전용 합성 게임 호스트를 띄운다. P5의 실제 discovery(hello/prove HMAC)와 pinned-TLS HMAC game-control
   (`capabilities/status/setup/prepare/results/resultAck`) 규격을 그대로 따른다. P5 config는 `allowLoopback`, `controlEndpoint/Secret/Pin`이다.
2. 8자리 코드로 보드를 페어링한다(open → USB request → admin approve → claim → commit).
3. 실제 USB-only 브로커 pipe 명령 `open/setup/ready/start`로 puzzle-bubble 2인 경기를 진행한다.
   호스트가 경기를 끝내면 P5 `/v1/game/recover`와 heartbeat가 결과를 회수하고 ACK와 격리 해제를 처리한다.
   이후 `/board/v1/current` 상태가 `phase=results, reviewAvailable=true, resultReviewed=false`가 되는지 확인한다.
4. 결과 검토 전: R1 admin revoke, R2 같은 보드 ID 재페어링, R4 결과 보존(P5 재시작 포함)을 확인한다.
5. R6 부정 시험: 잘못된 p5Boot, resultId, digest, 다른 보드, 다른 토큰으로 요청했을 때 거부되는지, 그리고 부작용이 없는지 확인한다.
6. R5: 브로커의 실제 `confirm-result-review` 경로로 검토한다. 이어서 상태 파일에 영수증이 남는지, P5 재시작 후에도 유지되는지,
   같은 ID 재페어링(토큰 교체), revoke, revoke 후 재페어링이 되는지 확인한다. R6에서는 이중 확인의 멱등성도 본다.
7. R3(별도 함수, 새 P5): 결과를 검토하기 전에 브로커 `open`으로 새 방을 열 수 있는지 실제 결과를 기록한다.
   열리면 이전 결과가 current에서 사라지는지, 브로커로 확인할 수 있는지, revoke가 되는지 함께 기록한다.

## 출력

`HOJA_RESULT <ID> <OUTCOME> <detail>` 형식이다. CI는 이 줄을 `::notice`로 올린다.

| ID | 의미 | OUTCOME |
|---|---|---|
| R0 | 실제 흐름 준비 증거 | SETUP |
| R1 | 검토 전 revoke 차단 | REPRODUCED / NOT_REPRODUCED |
| R2 | 검토 전 같은 ID 재페어링 차단 | REPRODUCED / NOT_REPRODUCED |
| R3 | 검토 전 새 방 열기 | ALLOWED / BLOCKED |
| R4 | 결과 유실 없음 | PASS / FAIL |
| R5 | 검토 후 영속, revoke, 재페어링 | PASS / FAIL |
| R6 | 부정 시험과 멱등성 | PASS / FAIL |

`t.Fatal`은 harness/CI 오류에만 쓴다. job이 실패하면 결함 판정이 아니라 시험 환경 오류로 분류한다.
REPRODUCED는 정적 분석의 예측대로 P5가 차단했다는 뜻이다. 이것만으로 "UI가 검토를 호출할 수 없다"는 사실이 증명되지는 않는다.
C#/JS 허용 목록 누락은 정적 사실이며, 이 시험은 그 누락이 실제로 미치는 영향만 확인한다.

## 한계

- 합성 호스트는 실제 Android 게임 호스트가 아니다. P5 쪽 계약만 재현한다.
- air-hockey 경로는 `hockeyclass` 태그가 필요해 제외했다. 지시된 빌드 태그는 `windowsfieldpair`뿐이다.
- C# WebView 브리지와 JS UI는 실행하지 않는다.
- 모든 데이터는 합성 데이터다. 학생 이름과 명부는 없고, 번호 1과 2만 쓴다.
