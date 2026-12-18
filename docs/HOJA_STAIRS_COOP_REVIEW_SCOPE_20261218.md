# 계단(infinite-stairs)·협동(fish-bread, dance) 게임의 결과 확인(F8)·명부(F9) 대상 구분

작성 2026-12-18. 근거는 소스만 사용했고 코드는 바꾸지 않았다. CI에서 고정해 쓰는 P5 후보 커밋은
`ea3d3c3cde9524e0a121b3a2ffc60db3db719515`이다. 줄 번호는 `git show ea3d3c3c:<경로>` 기준이다.
이 저장소의 브로커와 UI는 `candidate/e2e-p3-20261218` 브랜치의 기반 커밋 `0bc80184` 기준이다.

## 결론

| 게임 | 보드 명부 게임(F9) | 보드 결과 확인 대상(F8) | 다음 방 개설 게이트에 걸리는가 | 학교 키트(내장 브로커)에서 개설 |
|---|---|---|---|---|
| puzzle-bubble | 예 | 예 | 예 | 예 |
| air-hockey | 예(하키 파이프·이중 시험) | 예 | 예 | 하키 파이프만 |
| infinite-stairs | 아니오 | 아니오 | 아니오. 다만 미확인 버블·하키 결과가 있으면 계단 방 개설도 막힌다 | 아니오 |
| fish-bread / dance | 아니오 | 아니오 | 아니오. 위와 같다 | 아니오 |

**권고: 이번 배포 후보에서는 계단·협동 게임을 결과 확인 게이트 밖에 둔다. 현재 계약을 유지한다.**
나중에 보드 명부 게임으로 올리면 아래 "계약 추가 조건"을 한 번에, 버전을 붙여 바꾼다.

## 근거

### P5(서버폰) — `tools/serverpool-p5` @ ea3d3c3c

- 명부 게임의 정의: `board_roster.go:20` `rosterGame(game)`은 `puzzle-bubble`과 `air-hockey`만 참이다.
- 명부 고정 거부: `board_rooms.go:37`는 `q.Roster!=nil && !rosterGame(q.Game)`이면 `"roster unsupported for game"`을 돌려준다.
  저장 상태를 검증하는 `board_rooms.go:18`도 명부가 붙은 비명부 게임 방을 거부한다.
- 결과 확인 근거: `board_result_review.go:58-60` `resultReviewEvidence`는 `!rosterGame(r.Game)`이면 `ok=false`다.
  그래서 `board_current.go:82`의 `ReviewAvailable`이 계단·협동 방에서는 항상 false다.
- 게이트: `board_result_review.go:19-20` `boardRoomNeedsReview`는 `!rosterGame(r.Game)`이면 false다.
  `board_result_review.go:24` `boardReviewPending`과 `board_rooms.go:43`(open `check`)은 "어떤 게임이든 열기 전"에
  미확인 **명부 게임** 결과가 하나라도 있는지 본다. 따라서 계단·협동 결과는 다음 방을 막지 않는다.
  반대로 버블·하키 결과가 미확인 상태이면 계단·협동 방도 열 수 없다.
- 결과 자체는 저장되고 ACK된다. `binding.go:7` `isBoundGame`에 stairs와 coop이 들어 있다.
  `binding.go:67`이 `parseStairsOutcome`/`parseCoopOutcome`으로 검증하고, `core.go:307`은 완료된 bound 게임이 ACK돼야 호스트를 다시 쓸 수 있게 한다.
  보드에는 `board_final.go:12-13`(`stairsFinal`/`coopFinal`)의 최종 결과가 **표시만** 된다.
- 결과 형태:
  - 계단(`stairs_game.go:5-19`): 학생 번호는 `1..seats`인 좌석 번호이고 명부 번호가 아니다. 점수와 순위가 있다.
  - 협동(`coop_game.go:27` 좌석 2명·4명, `coop_game.go:90` `coopFinal`): 개인 점수가 없고 공동 지표만 있다. 학생 행은 `finished` 상태뿐이다.
  - 둘 다 결과 행을 명부 이름에 대응시킬 계약이 없다.

### 브로커 — `tools/hockey-board-candidate/native-broker/internal/nativeboard`

- `broker.go:133`: 투영에 명부가 붙을 수 있는 게임은 `puzzle-bubble`과 `air-hockey`뿐이다.
- `broker.go:137`: `reviewAvailable`은 `air-hockey`와 `puzzle-bubble`에서만, 그리고 좌석 22 이하일 때만 유효하다.
  계단·협동 방에서 P5가 `reviewAvailable=true`를 보내면 브로커는 `invalid review readiness`로 거부한다. 기본은 닫힘이다.
- `manager.go:115` `OpenLinkedGameRoom`은 버블·하키만 받는다. 계단·협동은 `client.go:123-125`의 일반 `open`만 쓴다.
- `review_gate.go`의 브로커 사전 검사는 현재 방의 `reviewAvailable&&!resultReviewed`만 본다.
  계단·협동 방에서는 `reviewAvailable`이 거짓이므로 걸리지 않는다.

### UI·C# 호스트

- `tools/multigame76/native-room-adapter.js:13` `reviewOf`: 버블·하키 외의 게임에서 `reviewAvailable`이 오면 예외를 낸다. 기본은 닫힘이다.
- `native-room-adapter.js:77`: 명부 이름 투영은 `puzzle-bubble`만 한다. 하키는 별도 투영이다.
  `native-room-adapter.js:89` `open`: 버블·하키가 아니면 `open-linked`를 보내지 않고 `request("open",args)`로 보낸다.
- `native-room-adapter.js:44` `supports`: 출시 파일럿(`__hojaReleasePilot`)에서는 버블, 그리고 이중 시험의 하키만 지원한다.
- `tools/multigame76/native-webview-pipe.cs:63`: `open-linked`는 버블과 (dualTrial일 때) 하키만 받는다.
  `native-webview-pipe.cs:64-65`: `NATIVE_EMBEDDED_BROKER`(학교 키트 정의)에서 `open`은 버블·하키만 받는다.
  계단·협동 `open`은 내장 브로커가 아닌 빌드(`native-webview-pipe.cs:66-67`)에만 있다.
  즉 현재 학교 키트에서는 보드가 계단·협동 방을 열 수 없다.
- `room-workspace.js:3`의 게임 목록에 계단·협동이 있다. 내장 브로커 파일럿에서는 위 `supports`와 C# 허용 목록이 열기를 막는다.

## 계단·협동을 게이트 밖에 두는 이유

1. 명부(F9) 계약이 없다. 결과는 좌석 번호이므로 명부 이름과 대응시킬 수 없다.
   결과 확인 화면에 보여 줄 "이름 우선" 결과가 없다.
2. 협동 게임 결과에는 개인 점수와 승패가 없다. 교사가 확인할 개인별 판정이 없다.
3. 학교 키트(내장 브로커)에서는 이 게임들을 열 수 없다. 게이트를 넣어도 실제 운영 경로가 없다.
4. 지금 상태가 기본 닫힘이므로 안전하다. P5가 실수로 `reviewAvailable`을 보내도 브로커(`broker.go:137`)와 UI(`native-room-adapter.js:13`)가 거부한다.
   버블·하키의 미확인 결과는 계단·협동 방 개설까지 막는다.

## 계약 추가 조건 (나중에 명부 게임으로 올릴 때)

아래를 한 변경에서 함께 바꾼다. 일부만 바꾸면 보드가 결과 확인을 할 수 없는 상태로 영구히 막힐 수 있다.

- P5: `rosterGame`에 추가한다. 결과 행 번호를 명부 번호와 대조한다(`binding.go`의 roster 대조). 호스트 `linkedRoster` 능력과 `boardRoomSetup` 명부 전달을 검증한다.
  `resultReviewEvidence`는 계단 순위와 협동 지표를 그대로 포함하도록 맞춘다.
- 브로커: `broker.go:133`/`137`, `manager.go:115`, `validOpenGame`에 추가한다. 협동 최종 결과에 맞는 검증을 추가한다.
- UI·C#: `reviewOf`, `linkedArgs` 사용 범위, 이름 투영, `native-webview-pipe.cs` `open-linked` 허용,
  `PipeHarness.cs`와 `contract-frames.json` 프레임을 함께 바꾼다.
- 시험: `p3_e2e_p5_process_test.go`와 같은 실제 P5 E2E를 계단·협동 호스트용으로 추가한다.
- 보존·삭제 규칙과 명부 이름 공개 범위를 별도로 승인받는다.

## 이번 E2E가 다루는 범위

- 실제 P5 프로세스(`p3_e2e_p5_process_test.go`)에서는 버블과 하키만 다룬다.
  계단·협동은 위 근거에 따라 결과 확인 대상이 아니므로 시험 대상에서 뺐다.
- 계단·협동의 "게이트 비대상"은 P5 소스 근거로만 확인했다. 실제 P5에서 계단·협동 결과를 낸 뒤 다음 방이 열리는지 보는 시험은 없다.
  그런 시험을 하려면 계단·협동 결과 형식을 내는 합성 호스트가 필요하다. 이 항목은 HOLD로 남긴다.
