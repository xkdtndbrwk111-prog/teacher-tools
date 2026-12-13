# HOJA 76 공통 경기방 — UI 어댑터 제안 계약

2026-12-13 / 후보 구현. 이 문서는 HTTP URL 또는 실제 서버 지원이 확정되었다는 뜻이 아니다. P6-C Codex가 실측·확인한 API를 이 UI 인터페이스에 매핑한다. 실제 교사 인증/권한/좌석/경기 상태는 메인·게임 서버에서 검증해야 한다.

## UI transport
`window.HojaMultigameTransport.roomWorkspace`는 아래 객체를 제공한다. 없으면 새 경기방 개설을 차단하고 기존 HOJA1.5 실행 경로를 보존한다. 연결 준비 완료 시 `hoja-room-transport-ready` 이벤트.
- `board: {id,classId,label}` — 인증된 로컬 교사/학급. 클라이언트가 주장한 값으로 서버 권한을 부여하지 않는다.
- `supports(config): boolean` — 실제 지원되는 조합만 true. 서버 capability 기반.
- async `list(board)` — 공개 대기방 요약 배열: id,scope:"public",phase:"waiting",hostBoardId,hostLabel,game,mode,format,classCount,playerCount. 명부/QR/token 제외, 서버에서 전용방 제외.
- async `current(board)` — 실제 adapter는 아래 **부팅별 전체 상태 envelope**를 반환한다. 같은 방 복원, 새 방 자동 생성 금지. 검토판 demo에서만 이전 snapshot/null 계약 유지.
- async `open(board,config)`, `join(board,roomId)`, `snapshot(board,roomId)`, `ready(board,roomId)`, `start(board,roomId)`, `end(board,roomId)`, `rematch(board,roomId)`, `close(board,roomId)` — 명령의 실제 결과/영수증. 실제 UI는 이 반환값을 화면에 직접 적용하지 않고, 반드시 `current(board)`로 다시 확인한다. 명령 ID/중복 방지/revision/실패 원자성 및 실제 전송은 P6-C 계약에 따라 구현. `end`/`rematch`/`close`는 서버가 허용한 경우에만 호출할 수 있다.
- async `invitation(board,roomId)` — {roomId,classId,url,p5Boot}; 해당 교사 자신의 학급만, 경기 시작 이후에는 기존 학생 자격 재접속용. URL의 유효성/만료/권한은 서버 검증.
- `subscribe(callback)` — 변화 알림을 받고 unsubscribe 반환. 실제 전송 주기/연결 관리/이벤트 버전은 메인 서버 협의. Supabase 정상 경로 0건, 예비 경로 보존.
- `demo` 및 가상 fill/step은 HTML 검토 전용. 운영 adapter에 노출 금지.

## 부팅별 전체 상태 envelope (UI 후보 정규화 계약, HTTP wire 미확정)
- 실제 native adapter의 `current(board)`는 `{kind:"room-workspace-state",p5Boot,revision,controlReady,room,rooms}` 반환. `p5Boot`는 인증된 P5 실행 식별자(현재 UI 후보는 48자리 소문자 hex), `revision`은 그 실행 내 전체 조회 순서에 대한 safe integer, `controlReady`는 미해결 명령/권한/복구 상태가 없는지 나타내는 boolean. `room`은 권위 snapshot 또는 null, `rooms`는 현재 학급에 허용된 공개 대기방 요약. board identity/boot/응답 신선도는 native의 인증된 요청에서 확인하고 브라우저가 임의로 지정하지 않는다. P5 실제 boot/revision wire 형식 확정 후 이 정규화 규칙을 맞춘다.
- UI는 `current` 전체 읽기로만 새 boot baseline을 채택한다. 예전 boot는 현재 UI 세션에서 재채택하지 않는다. 같은 boot의 작은 revision 및 동일 revision의 방/phase 충돌, 같은 방의 round/phase 역행을 거부한다. P5 재시작의 낮은 revision은 새 boot의 인증된 full snapshot에서만 허용. `rooms`와 `room`은 한 조회 시점/부팅의 결과여야 한다. SSE는 읽기 트리거이며 자체 데이터로 boot 전환을 하지 않는다.
- actual mutation의 응답이 성공하거나 실패해도 current full read로만 화면 복원. 5초 UI deadline은 원격 명령 취소나 실패 확정을 뜻하지 않는다. native adapter는 timeout/응답 유실 시 이전 명령의 receipt/expectedRevision을 확인하기 전 `controlReady=false`를 유지해야 한다. UI는 자동 재전송하지 않는다. 보드가 사용하는 display revision과 서버의 durable mutation expectedRevision은 독립될 수 있으며 native가 실제 계약에 맞게 관리한다.
- QR은 현재 boot/room/class에 묶인 응답만 표시하며 boot/room 변경 또는 연결 불명 시 즉시 닫는다. 결과가 pending이거나 실제 durable resultId가 없으면 승패/최종 점수를 숨긴다. 실제 adapter가 준비되지 않거나 envelope가 미충족이면 운영 조작 차단. 검토판은 demo=true로 분리.

## 설정 및 snapshot
config: scope private/public, game registry id, mode individual/team/class, format normal/battle-royale/tournament, rounds, durationSec, expected(null 또는 인원). 지원 조합과 시작 준비 조건은 서버 권위로 결정. 현재 UI의 후보 기본값: 퍼즐버블 일반전 90초, 예상 인원 미지정. 가상 준비 완료 조건은 후보이며 실제 운영 규칙 확정 아님.
snapshot: id,revision(monotonic integer),hostBoardId,hostLabel,scope,game,mode,format,rounds,durationSec,expected,phase(waiting/playing/results/closed),round,remainingSec,canStart(boolean),canClose(boolean),canEnd(boolean),canRematch(boolean),classes:[{id,label,ready,players:[{id,number,name?,teamId?,bot?,status,score}]}],winner(확정 label 또는 null),ranks?(서버 확정 rank/number/name/score). `revision`은 동일 room/round 안에서 단조 증가한다. UI는 낮은 revision 또는 같은 round의 phase 역행 snapshot을 무시한다. 새 round에서만 phase가 waiting으로 초기화될 수 있다. 연결/heartbeat 실패 시 UI는 마지막으로 받은 생존·점수·승패를 숨긴다. `canClose`, `canEnd`, `canRematch`는 서버 권위 capability이며 true일 때만 해당 버튼을 표시한다. 학생 상태/점수/집계는 실제 게임에서 가져오며 UI에서 승패나 점수를 추정하지 않는다. 자기 반 이름만 적절한 로컬 명부와 결합, 타 반 이름·개인 식별자는 불필요한 전송 금지. 실제 서버의 학생 상태/랭킹 스키마는 별도 어댑터 매핑 필요.

## 현재 구현 / 미완료
기존 76 chooser에 room-workspace-mount.js 연결 및 build-preview.py 후보 입력 추가. room-workspace.test.cjs 및 bubble-board-projection.test.cjs는 CI에서 함께 실행하도록 추가했다. room-workspace.test.cjs 기반 기존 로직 332 assertion은 도구 JS 실행으로 확인했으나, 이 후보의 신규 회귀시험은 CI에서 검증한다. 실제 native/P5 연동과 브라우저/실기기는 별도. 공개 검토 HTML은 가상 두 반이며 퍼즐버블 일반전만 진행. 진짜 QR, 팀 물리, 봇 AI, 서버 endpoint, 실제 명부 설치, 원장 정산, 서명 배포 아직 미연결. `ready`/승패/재경기 실제 동작은 Codex API 확인 후 완성. 실제 운영 연결 전에는 학생 또는 교사 기능을 완료로 표시하지 않는다.

## 경기창 재개방 수명주기 (후보)
- 실제 workspace가 닫히거나 기존 게임 선택 화면으로 이동하면 QR을 즉시 폐기하고 표시 상태와 조작 권한을 숨긴다. 다시 열면 새 full current 응답 전까지 이전 점수·QR·조작 버튼을 표시하지 않는다. 숨겨진 창에서 받은 공개방 알림은 유지하되 재개방 이전에 시작된 read는 새 화면 baseline으로 사용하지 않는다. 닫기 이전에 시작된 QR 응답도 폐기한다. 이미 전송한 mutation은 취소 또는 재전송하지 않고 기존 receipt 확인 규칙을 유지한다. 이 변경은 UI 수명주기만 다루며 native transport/실기기 연결 구현을 뜻하지 않는다.

## Native broker 첫 연결 후보 (2026-12-13)
- native-room-adapter.js는 인증된 native identity와 private pipe를 가진 trusted host가 제공하는 request(op,args)를 받아 roomWorkspace 정규화만 수행한다. 실제 host가 설치하지 않으면 미연결 상태이며 자동 demo 전환 금지.
- 첫 실제 조합은 전용 개인전 퍼즐버블 일반전 1회, 좌석 2~150명 명시, 10~300초. 예약 후 명시적 setup, ready는 일방향, countdown은 조작 차단. 다른 조합 및 종료/재경기는 서버 미지원. 완료 후 새 경기 설정은 서버의 새 예약으로만 실행.
- P5 current는 입장/연결 인원만 제공하므로 UI는 실제 인원 수만 표시하고 이름·생존·점수·시간·승자 임의 합성 금지. unavailable/result-pending은 연결 확인 중 처리. QR은 요청 시 자기 학급·room·boot 일치 확인. 실제 host 및 WebView2/QR 스캔 시험 별도.
