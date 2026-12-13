# HOJA 멀티게임 — 최신 인수인계
갱신: 2026-12-13. 필수 규칙은 루트 [AGENTS.md](../AGENTS.md)가 기준이다. 이 문서는 현재 작업 상태만 기록하며, 후속 작업 때 갱신한다.

## 목표
호자보드 멀티게임 허브를 공통 방/입장/명부/게임/전광판/결과 구조로 통합한다. 퍼즐버블을 먼저 정리하고 나머지 미니게임으로 확장한다. 실제 학생 기기와 서버폰 검증 후 운영판에 반영한다.

## 현재 검토판 및 근거
- 학생 퍼즐버블: `preview/multigame76-review/student-vfx-review.html`. 최신 학생 UI 변경 커밋 `9a495be` (대기실 본인 '나' 제거). `09bc8f2` 필수 이름 및 입력 규칙, `af58ece` 중앙 모달, `23ca92d` 빔 단계별 사운드, `a567a6a` 긴 레이저음, `dfd518f` 원본 MP3 29개 연결, `0343b4f` 공통 고해상도 Canvas. GitHub 저장 확인. 실제 브라우저/Pages 게시/실기기 성능·청음 미검증.
- [학생 검토판](https://xkdtndbrwk111-prog.github.io/teacher-tools/preview/multigame76-review/student-vfx-review.html?classes=2&v=9a495be). 명부 없음: `roster=0`. 입장 화면: `screen=entry`. 학급: `class=2`. 4개 반: `classes=4`. 가상 데이터만 사용.
- 결과 화면: `preview/multigame76-review/result-review.html` 커밋 `d050038`. 쿼리 `view=player|board`, `mode=individual|class|team`, `outcome=win|loss|draw`. 여섯 종류 디자인 검토판, 실제 게임 결과 이벤트 및 전광판 제어와 미연결.
- 공통 팀 편성/결과 투영: `match-results.js` 커밋 `e8ad597`. 2~149명 편성 계산 시험 148건 통과, 21명=11:10+봇. 봇 AI와 실제 경기 팀 판정 미구현.
- 공통 고해상도 렌더링: `render-surface.js`, `render-surface.test.cjs`, [규격](../preview/multigame76-review/RENDER_SURFACE_CONTRACT.md). 기존 운영 미니게임에는 게임별 DPR 제한 및 에어하키 동적 성능 조절이 이미 있으므로 계승.
- [방/경기/결과 공통 규격](../preview/multigame76-review/MATCH_RESULTS_CONTRACT.md), 공개방 설계 반영 커밋 `7d3572d`. 공개방 알림·발견·학급별 QR 실제 서버 구현은 미완료.
- 확인했던 호자보드 운영판은 1.66.75 (`stable/native-v2/installer.json` 기준). 작업 전에 최신 운영판 다시 확인. 후보 브랜치 `candidate/multigame-76-roster-20261213`에 명부 계약 후보가 있었으나 현재 헤드와 실제 LAN 전송 연결은 재확인 필요. 기존 75 운영판은 퍼즐버블 멀티 비활성, 호자1.5 연결 상태였음.

## 최신 통신 방향 (2026-12-13 사용자 확정)
- 호자보드↔메인 서버폰 직접 통신이 기본. 방 발견/알림·개설·제어·학급별 QR·전광판·결과를 Supabase 없이 정상 처리하는 것이 목표. 게임 서버폰↔학생 직접 연결 유지.
- Supabase는 제거하지 않고 긴급 예비 경로로 보존. 자동 전환 여부/조건/허용 범위 미확정. 기존 v1 호환 및 학생별 실시간 클라우드 전송 금지 유지.
- 실제 학교 LAN 연결·인증·장시간 안정성, 정상 경기 흐름에서 Supabase 0건, 예비 경로 분리/중복 결과 방지 시험 필요. P6-C 담당 Codex 작업 소스 미변경.

## 실전 시험 병렬 작업 (2026-12-13)
- Codex: [P6-C 후속 서버폰 연동 지시서](HOJA_P6C_NEXT_FIELD_TEST.md). 최신 사용자 설명: Windows Codex 설치, iPad와 스마트폰 3대 USB 연결. S25/Flip5/Pixel 1 및 iPad 역할은 inventory로 재확인. Mac SSH 불필요, iPad Safari 자동화 불가 시 수동 조작 허용. 기존 격리 보드와 실제 퍼즐버블 시험 핀으로 LAN/전광판/복원/공개방 API 검증. USB/ADB는 디버그용, 실제 경기/제어/전광판은 LAN. GPT는 호자보드 76 및 퍼즐버블 정본을 계속 완성. 최종 실기기 시험은 양쪽 후보 준비 후 결합.

## 76 경기방 후보 (2026-12-13)
- 후보 브랜치 [candidate/multigame-76-roster-20261213](https://github.com/xkdtndbrwk111-prog/teacher-tools/tree/candidate/multigame-76-roster-20261213/tools/multigame76), room-workspace.js / room-workspace-mount.js / build-preview.py 연결. [UI 어댑터 계약](https://github.com/xkdtndbrwk111-prog/teacher-tools/blob/candidate/multigame-76-roster-20261213/tools/multigame76/ROOM_WORKSPACE_CONTRACT.md). 실제 서버 transport 미연결 상태에서 개설 차단, 기존 HOJA1.5 유지.
- [공개 검토판](https://xkdtndbrwk111-prog.github.io/teacher-tools/preview/multigame76-review/board/room-review.html?v=62e70bf): 가상 두 학급, 전용방/공개방, 개인/학급 팀/학급 대항전 일반전, 학생 입장/준비/전광판/결과/재경기. 실제 QR 스캔 및 서버폰 연결 없음. JS preview 9c3b2fa, HTML 62e70bf. Pages 게시 및 브라우저 실측 미확인.
- [시험 커밋 3330d01](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/3330d0188617e8605f697106f884c4bf03adc931): 저장 소스에서 332 assertion PASS, 2~149명 편성 포함. Node CI/브라우저/실기기 별도. Notion 통합 계획 76절 기록 완료.
- 이후: Codex LAN API 매핑, 실제 roster/QR/snapshot/result·재접속, 퍼즐버블 정본 HUD/VFX/오디오·팀전/봇 AI 연결 및 실전 시험. 정식 75 유지.

## 퍼즐버블 실제 팀전 엔진 후보 (2026-12-13)
- [격리 후보](https://github.com/xkdtndbrwk111-prog/hoja-minigames/tree/candidate/bubble-team-76-20261213), base c68ba55d (P6 roster), head 3575669. SurvivalSession은 mode=team에서 classId와 teamId를 분리하여 공격/지원/승리를 판정. 기존 개인전·학급 대항전의 규칙과 8:1 지원 비율 유지. 제한 시간 무승부 유지.
- BubbleSurvival에 seed 기반 균형 편성 및 홀수 시 red 팀 서버 소유 봇 1명, number=null, 인간 좌석/자격 없음. 실제 조준 추적 13개 각도 및 1.2초마다 발사 판단(후보 난이도), 동일 BubbleField 물리/공격/지원 사용. 학생 명령/뷰로 봇 조작 불가. 결과의 인간 rows와 bots 분리. 팀 HUD 두 그룹 및 BOT 표시.
- 저장 소스 8개 모듈을 동일 JS 실행 스코프에서 실행(ESM import/export 연결만 테스트용 변환, structuredClone JSON 대체), 787 assertion PASS. 2~150명 편성, 상대 팀 공격, 지원 전환·승리, 봇 실물리 10초 시험 최고 330점, 개인/학급 정책 중 기존 8:1 회귀 확인. [시험 파일](https://github.com/xkdtndbrwk111-prog/hoja-minigames/blob/candidate/bubble-team-76-20261213/multiplayer/suite/bubble-team.test.mjs). [전체 CI 49068170836](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/49068170836) 요청 당시 queued, 미통과 상태.
- Go host setup은 아직 team 비활성(기존 개인/학급 유지). 서버폰 protocol, 팀별 전광판 payload, 학생 HUD/결과 전체 UI 실측, 실제 명부/QR·정산, 봇 난이도 확정과 검토판 VFX/오디오/렌더링 정본 이식은 다음 단계. 실제 서버폰 실기기/운영판 배포 없음. P6-C branch 미변경.

## 퍼즐버블 검토판 연출의 실제 후보 이식 (2026-12-13)
- 팀전 기반 head 3575669의 [CI 49068170836](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/49068170836) 최종 7/7 SUCCESS 확인. 후속 변경은 별도 [후보 head c20c82e](https://github.com/xkdtndbrwk111-prog/hoja-minigames/tree/c20c82e56f922b11ee93554592b86e5fcb691a64).
- 공통 render-surface.mjs: 실제 CSS 논리 크기, DPR 최대 2, 3M pixels/2560px 상한, geometry/resize 대응 및 해제. 기존 680×1015.68 게임 물리/입력 유지. 버블 원본 sprite 192px, 대기 공격은 기존 얼굴 버블 및 돌 canvas 아이콘(최대 12줄 표시, 전체 수량 aria-label), 공격 설명 텍스트 제거.
- bubble-beams.mjs: 160ms 응축→420ms 연속 가속→190ms 충돌, 실제 파괴 버블 좌표의 centroid에서 발사, 상대 marker/자기 하단 대기 슬롯으로 도착. 서버 origin은 자기 source에만 전달, support-pulse는 실제 지원 행동+대기열 있는 아군에게만. 기존 활동 기반 defenseFraction/공격 큐 판정 유지, 실제 defense 이벤트 때만 제거. 동시 빔 최대 8, 한 overlay/2M pixels cap, idle clear, 재접속 baseline 및 회전 시 clear. 일반 발사 soft/파괴 glass/공격 laserL(기존 shot mapping), 충전·방어·충돌은 기존 원음 사용.
- HUD: 작은 라운드/시간/점수/캐릭터·필살기명 제거(기존 portrait DOM 숨김 유지), 상태/연결/소리만 하단. 여유에 따라 생존 요약/학급 제목 및 marker 확대, 크림/청록 스타일, 로비 타일 세로 늘어남 및 '나' 접미 제거. 실제 이름 공급·개인정보 정책은 별도 서버 계약 필요, 현재 실제 후보의 이름 없는 HUD는 번호 유지.
- [시험 c20c82e](https://github.com/xkdtndbrwk111-prog/hoja-minigames/blob/candidate/bubble-team-76-20261213/multiplayer/suite/bubble-render-beam.test.mjs) 저장 소스 기반 53 assertion / 4그룹 PASS(ESM 테스트용 연결 및 JSON structuredClone 대체), DPR/cleanup, 가속·회전 좌표, origin 프라이버시와 지원 pulse, HUD 배치. [최신 CI 49071434631](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/49071434631) 확인 당시 queued. 실제 브라우저 시각/음향 및 Go/Android 시험, 큐/지원 연출 동기·부하 확인 미완료. 기존 방어 비율 유지, 지원 행동마다 실제 대기 공격 제거가 발생하는 것은 아님.
- 다음: Go host/메인 서버 계약 team capability, 팀별 scoreboard/result 및 board 연결, 학생 이름/명부와 결과 화면, 실제 브라우저 확인. 운영판·P6-C branch 미변경.

## P6-C 보드 복구 후보 최신 (2026-12-13)
- GPT 후보 [candidate/p6-field-ready-ui-20261213](https://github.com/xkdtndbrwk111-prog/teacher-tools/tree/candidate/p6-field-ready-ui-20261213): boot-scoped full-state 복구 및 미확정 명령 차단 baseline bb61e76, [CI 49078913801](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49078913801) SUCCESS. 운영 manifest 1.66.75, 퍼즐버블 비활성 확인.
- 후속 [1f44f13](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/1f44f13552dea7b5f29bdd82babaf8c8d73cc843): 경기창 닫기/기존 게임 선택 이동 시 QR 폐기, 다시 열 때 fresh current 확인 전 점수·조작 숨김, 이전 창에서 시작된 read/QR 응답 폐기, 이미 보낸 명령은 취소/재전송하지 않음. 중복 subscribe 제거. room-workspace.js/mount/test 및 계약 수정. 회귀 시험 3종 추가, [CI 49079913641](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49079913641) SUCCESS: Node 전체 회귀 시험, JS 구문 검사, 75 기반 HTML 후보 빌드 및 artifact 업로드 통과. HTML 후보이며 실제 native bridge/API/실기기 미검증.
- Codex 게임 호스트 후보 최신 조회 d917fcd: TLS 제어 listener/durable receipt 및 예약/TLS/대용량 결과 테스트 커밋 확인, CI 49079724952 진행 중. 실제 서버폰 설치 및 경기 완주 확인되지 않음. Codex 브랜치와 운영판 미변경.
- 다음: Codex P5/Windows bridge 실제 API 및 페어링·capability 정본 확인 후 UI transport 연결, 첫 전용방 퍼즐버블 Pixel+iPad 실기기 경기 및 전광판/결과 복구 검증. 정상 Supabase 0건, ADB forward 0건, 운영판 유지.

## 퍼즐버블 학생 실제 화면 개선 (2026-12-13)
- GPT 격리 게임 후보 [candidate/bubble-team-76-20261213](https://github.com/xkdtndbrwk111-prog/hoja-minigames/tree/candidate/bubble-team-76-20261213) baseline d936b27, CI 49072261232 SUCCESS (학생 실제 결과 패널 포함).
- [5fe6fd8](https://github.com/xkdtndbrwk111-prog/hoja-minigames/commit/5fe6fd8acc337e7b8b2ed2dcba450f0a29f8860d): 개인전 한 학급 HUD 양쪽 분할, 25명 13/12, 동일 학생 중복 없음·탈락 후 배치 고정. 팀/학급 그룹 배치 유지. 기존 버블/돌 스프라이트에 논리 폭/높이 및 수량 기반 아이콘 크기, ready 노란 표시, 자기 금색 테두리, 종료 시 빔/큐 정리. [CI 49080355453](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/49080355453) 7/7 SUCCESS, Node 전체 회귀·실제 Chromium 시험 통과.
- [69a59da](https://github.com/xkdtndbrwk111-prog/hoja-minigames/commit/69a59da10e25e218947efb03348e1d861ba08efb): queue box-sizing 보완, 실제 Chromium 후보 25명/합성 대기열 가로·강제 회전 화면 캡처를 CI artifact bubble-actual-screen-review로 저장하도록 추가. [CI 49080429364](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/49080429364) 7/7 SUCCESS, [캡처 artifact 16661173972](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/49080429364/artifacts/16661173972) 생성 확인. 시각 실측은 미완료. 물리/밸런스/서버 API/Codex 브랜치/운영판 미변경. 다음: 화면 캡처 실측, HUD/공격 도착 연출 검토, 실제 서버폰 통합.

## 퍼즐버블 공격 도착 연출 후속 (2026-12-13)
- GPT 게임 후보 [5b566ef](https://github.com/xkdtndbrwk111-prog/hoja-minigames/commit/5b566ef029d260ca5a4861a8edda4626e2f59a18): 실제 pending ID에 맞춰 투명한 대기 슬롯을 먼저 확보, 해당 버블 중심에 빔 도착, 580ms에 표시. 먼저 방어되어 사라진 미도착 공격의 제거 연출 생략, geometry 변경 시 표시 지연 해제. 곡선 레이저 흰 중심광/색상 외곽/충돌 입자 추가. 기존 판정/시간/오디오/서버 프로토콜 유지. 첫 12줄 시각 표시 한도 유지.
- 실제 후보 Chromium에 합성 attack event의 slot 숨김→도착 표시 회귀 추가, slot ID/geometry 단위 시험 추가. [CI 49081176030](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/49081176030) 7/7 SUCCESS 확인. 정식 운영/서버폰/Codex 브랜치 미변경. 실제 가로형 고정 정책은 AGENTS.md 468294a. 다음: 실제 화면 시각 검토 및 방어/발사대 디자인 보완, 동작 HTML 검토판 확보.

## 퍼즐버블 방어·발사대·오프라인 실플레이 검토 (2026-12-13)
- [262f59a](https://github.com/xkdtndbrwk111-prog/hoja-minigames/commit/262f59af256771e099720f04980978815b695009): 확정된 defense/shield/self-cancel 이벤트에만 360ms 기존 버블·돌 팝/이중 충격파, shield 황금색, 취소 아이콘 크기 고정. launcher 원래 pivot/입력 유지, 입체 받침·노즐·10칸 필살기 게이지/충전 표시, 다음/보관 버블 받침 통일. [CI 49082084005](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/49082084005) Node 및 실제 Chromium 시험 SUCCESS, 전체 CI 잔여 jobs 확인 필요.
- [d984362](https://github.com/xkdtndbrwk111-prog/hoja-minigames/commit/d9843626684df8d5acd57c7c29f773cee2239da5) / [6ff9df9](https://github.com/xkdtndbrwk111-prog/hoja-minigames/commit/6ff9df9ea43c646af4d41209269ba5216dea3b09): 실제 BubbleSurvival/학생 adapter 및 원본 얼굴·MP3 내장 오프라인 단일 HTML 검토판, 가상 상대 8/25/30명, 개인/팀/학급전, 90초, 실제 조준·발사·필살기·결과. 초기 빌드 CI 49082177991 SUCCESS(검토 artifact 생성), 후속 가상 상대 명령 round 수정 및 file:// Chromium smoke 추가. [최신 CI 49082259112](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/49082259112) offline review job SUCCESS: file:// Chromium, 원본 캐릭터 이미지 로딩, 25명 HUD, 실제 상대 발사·내 조준 발사 확인. [HTML+PNG 검토 산출물 16662693022](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/49082259112/artifacts/16662693022) 생성 확인; 전체 CI는 진행 중. 운영 LAN 인증·실기기·청음 검증이 아님. 기존 물리·싱글게임·Codex 브랜치/운영판 유지.

## P5 Gate B 복구 후보 (2026-12-13)
- 감사 게임 호스트 기준 deb3756f2ea3fe370ea9138055fb769b9b21e7d6, 호스트 CI 7/7. 별도 P5 후보 [candidate/p5-recovery-gate-b-20261213](https://github.com/xkdtndbrwk111-prog/teacher-tools/tree/candidate/p5-recovery-gate-b-20261213), Codex 원본 브랜치 미변경. 운영 배포 금지.
- [60e4c87](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/60e4c87ef3eb942e22115562a085df936d832528) [CI 49086382057](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49086382057) SUCCESS: Go race, vet, Android/Linux P5 및 Windows/Linux 기존 시험 브리지 빌드. revision durable lease, roster sequence fence, 재인증 heartbeat, TLS pin/HMAC request-bound response, 결과 원본 문자열 및 digest 분리, durable ACK 후 격리 해제, 중복 회수 방지 시험 통과. 이 시험은 가상 호스트 응답 기반이며 실기기/통합 통과 아님. 이전 실패는 원본 JSON 문자열의 이스케이프 비교 오류로 디코딩 후 exact equality로 수정.
- [0a19876](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/0a1987691bbf75774d03a176784d02f3c3667db5): control 요청 전후 인증 host boot/epoch fencing 및 실제 joined 수 검사. [1c8584f](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/1c8584f93ce574459bb579ee8f26938871f68dbd): 실제 Go 호스트 deb3756 + P5 + 합성 보드/학생 Node 드라이버 3-process CI. [8e04af2](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/8e04af260330e43da1c74aec9d956cf402786216): 결과 회수 요청과 영속화가 같은 인증 host boot/epoch에 속하는지 추가 fencing. [CI 49087087022](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49087087022) 2/2 SUCCESS, 최신 후보 e1e32b2까지 포함한 실제 3-process 로그 P5_GATE_B_PASS 확인. 직접 서명한 status 시계 오차 ±1s/±6s, 학생 WS 발사, P5 SIGKILL 중 게임 계속, 게임 완료 후 호스트 SIGKILL/new boot 및 P5 재시작, 원본 결과 문자열 exact 회수, digest/ACK·격리 해제·재시작 후 중복 없음. 실제 Native Bridge가 아닌 합성 드라이버이며 Android 실기기/장시간 저장 I/O 성능 미검증. roster seq 영속화 쓰기 부하 별도 점검 필요.

## 보드 인증 Gate C 기반 (2026-12-13)
- [ce07ff2](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/ce07ff284ee82b28454935feed5cc687b5974bcb): P5 내부 페어링 기반. 8자리 120초 1회용 코드, 5회 실패 제한, 로컬 관리자 board/class 승인 후 별도 claim secret 검증으로 256-bit board token 1회 발급, SHA-256 hash만 영속화, 재시작/폐기/교차 보드 검증, 동시 claim 1회 시험. 첫 후보는 학급당 보드 1대, 변경은 기존 binding 폐기 후 허용. [CI 49086793947](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49086793947) 2/2 SUCCESS. Codex·Claude 추가 배정 없음. 운영판 미변경.

## 보드 인증 Gate C LAN 연결 (2026-12-13)
- ce07ff2의 [CI 49086793947](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49086793947) 2/2 SUCCESS. 병행 결과 회수 fencing 8e04af2 보존.
- [e1e32b2](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/e1e32b2985000a1e4f1ae237ec422e3d3058e0c6): 별도 board-config HTTPS listener, TLS1.2+, private IPv4 exact bind/IP SAN/validity, exact Host, no Origin/proxy headers, bounded strict JSON. loopback 관리자 pair open/pending/approve/revoke, LAN request/claim/me만 허용. 전체 관리자 snapshot 비노출, board/class token 교차 검증·폐기 및 HTTP TLS 회귀 추가. [CI 49087087022](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49087087022) 2/2 SUCCESS: Go race/vet/cross-build 및 실제 호스트/P5/합성 보드·학생 3-process 회귀 통과. 실제 private LAN listener의 물리 네트워크 연결, 인증서 pin native client, 학급 방/QR 및 commandId/revision mutation 권한, Windows DPAPI 미구현. 운영판 및 원본 Codex 브랜치 미변경.

## Gate C — 전용방 예약 및 영속 명령 영수증 (2026-12-13)
- [9509f86](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/9509f860ff34b28d80d7967cf16d1d2bc1ca618d): private individual 퍼즐버블만 board 인증 및 class binding에서 방 소유권 도출. P5가 live signed capability를 확인하고 호스트 선택, expectedRevision 및 commandId/digest로 room과 receipt를 원자적으로 영속화. 같은 명령 재수신 동일 room, 변경 digest 거부, 타 학급 목록 비노출. 기존 loopback release에서 board room 삭제 차단. 공개/팀/다라운드 아직 미지원. 실제 setup/QR/start는 기존 내부 경로만 지원하며 새 board API에는 연결 전.
- [a1e80e5](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/a1e80e5034b215d6c137284cf18dfae36ccb3629): 실제 private-IP HTTPS pairing, pin+SAN, 승인 전 claim 차단, board 예약/재수신, P5 restart 인증/room 복원 통합 시험 추가. 기존 P5/게임 호스트 장애 회귀 유지. [CI 49087405157](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49087405157) 2/2 SUCCESS. Windows DPAPI/실기기/운영판 변경 없음.

## Gate C — 전용방 setup/초대/준비/시작 연결 (2026-12-13)
- [5131c81](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/5131c811036fa7660391611e8e699576adf06cff): 인증된 전용 개인전 board에 setup/ready/start와 자기 학급 invitation API 추가. setup은 저장된 class/seat/duration에서 파생, start는 teacher ready 및 실제 학생 2명 이상 접속 검증, 3초 준비. expectedRevision 및 commandId/digest로 영속 intent/receipt, 명령 재조회·host phase 확인 후 재조정, 다른 미확정 명령 차단. 보드 토큰 폐기/재페어링과 board 작업 직렬화. 입장 토큰은 자기 class만 반환하고 저장하지 않음. QR 이미지/Native 연결 및 공개방/팀전 아직 미구현.
- [46a768c](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/46a768c3363956590d3041d2195192159407df6c): 기존 실호스트 복구 E2E에서 setup/invitation/ready/start를 board HTTPS로 교체, premature start/duplicate 명령 및 시작 후 invitation 거부 추가. [CI 49087787537](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49087787537) 2/2 SUCCESS. Windows 실제 브리지, 실제 기기, 성능 및 운영 배포 없음.

## Gate C — 보드 current 및 재접속 QR (2026-12-13)
- [fbe2bd2](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/fbe2bd2f597271099e5aabed6c626ebc7ab45949): board-current-v1의 P5 boot, 읽기 revision 및 별도 mutation expectedRevision, 권위 host 상태 조회·불가 시 상태 숨김·pending 명령 표시. 자기 학급 QR URL은 실제 학생 클라이언트의 #entry 형식. 경기 중 같은 링크는 기존 학생 자격 재접속 전용이며 신규 join 차단을 호스트가 유지. 실제 QR 이미지 미구현.
- [9e09f11](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/9e09f11b32047152de326402d7cc54dcc7daabaa): 완료 결과 ACK·격리 해제 확인 후 resultId 표시, 재시작 시 최근 방 복원(legacy 여러 방 순서 미확정이면 자동 선택하지 않음). [CI 49089025444](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49089025444) 2/2 SUCCESS. 전광판 학생별 지표/결과 세부, native DPAPI/roomWorkspace 매핑, 실제 QR 이미지·실기기 및 공개방/팀전 미완료. 운영판 변경 없음.

## Windows Native Board 기반 및 receipt 조회 (2026-12-13)
- [2e17120](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/2e171202d6ffc952a96d5d2e821b322d22f5c53b): 별도 internal/nativeboard Go 후보. 사설 IPv4 TLS1.2+, 인증서 IP SAN/validity/SHA-256 pin 검증, proxy/redirect 차단, 보드별 pairing/me/current/open/setup/ready/start/own-class invitation wire 검증. Windows DPAPI CurrentUser 암호화 저장 및 write-through 교체, 다른 OS 저장 차단. Windows runner 실제 DPAPI roundtrip/변조 회귀 및 Linux transport 회귀 추가. [CI 49089189249](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49089189249) 결과 확인 전.
- [3a14b0c](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/3a14b0c6aef3ee0a78725088bd9c6f00617e4008): board/class 범위 read-only receipt 조회(missing/pending/committed), native client 검증 및 실호스트 재시작 회귀 추가. [CI 49089222247](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49089222247) 3/3 SUCCESS(실제 Windows DPAPI 포함). native library만 구현, 기존 호자보드 실행 파일/웹뷰/QR 표시/실제 장치 미연결. 클라이언트는 아직 자동 reconciliation manager를 포함하지 않으며 timeout 후 임의 재전송 금지. Codex·Claude 추가 배정 없음, 운영판 변경 없음.

## Native 명령 복구 관리자 후보 (2026-12-13)
- [4a11389](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/4a11389e3ccc49cea99d2b2a23debe5ccfac4a8b), [727575d](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/727575dec65fa2fd768f6886d88af8c3be8d55fd): native 내부에서 commandId/expectedRevision 발급, 전송 전 DPAPI CurrentUser 영속 intent journal 저장(credential owner hash 귀속), 미확정 명령 중 신규 mutation 차단, current→receipt→새 current로만 확인, 자동 재전송 없음. 명시적 retry는 동일 ID/body 사용. Windows journal 변조/owner 교차 및 재시작 테스트 추가. 한 board/profile에 native owner 하나를 전제로 하며 다중 프로세스 파일 lock은 미구현. 동일 boot missing은 미확정으로 유지; 명시적 재시도/관리 복구 정책 필요.
- [405ce92](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/405ce92943ff8f1d413dfe9ebfd785ee5dd3f225): journal 전송에 X-Hoja-P5-Boot fencing, P5는 제공된 불일치 boot 거부, 새 boot missing 시 복구, 재시도 전 새 boot를 영속화. 기존 시험 호출 호환을 위해 header 없는 저수준 요청은 아직 허용. [CI 49090529742](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49090529742) 3/3 SUCCESS. 실제 호자보드 프로세스/WebView 연결, QR 이미지/학생별 전광판, 실제 장치 및 운영 배포 미완료.

## Windows Native 전용 프로세스 후보 (2026-12-13)
- [1cc535f](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/1cc535fcf14b23d7d76fd31364d3f95fa259fd42): cmd/boardnative Windows 후보 실행 파일, private stdio JSON line 프로토콜 및 strict command fields, native 내부 페어링/DPAPI/intent journal/receipt 기반 제어, 동일 프로필 Windows exclusive file handle로 중복 native owner 차단. LAN/loopback 서버 추가 없음. native credentials·claim secret·raw response·expectedRevision은 UI 출력에서 제외하고 자기 학급 상태 및 요청된 QR URL만 허용. 플레이어별 상태 없는 경우 임의 합성 금지. Windows runner lock/DPAPI 회귀 및 후보 exe 빌드, Linux schema/범위 회귀 추가. [CI 49090775506](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49090775506) 3/3 SUCCESS.
- 기존 75 출판 workflow는 native-source 616116f 및 검증 artifact build head 78079b6을 명시. 616116f의 native-launch.cs 확인, 78079b6 경로 조회는 404로 실제 빌드 소스 동일성 미확정. 따라서 기존 설치판 수정이나 C# WebView host 연결 완료 주장 없음. 다음은 정확한 native source 확보/검증, trusted host private pipe 및 UI adapter, 실제 QR 렌더링/전광판 학생별 데이터, 실기기. 운영판 미변경.

## Native broker → 호자보드 UI 투영 후보 (2026-12-13)
- Native 전용 broker [CI 49090775506](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49090775506) 3/3 SUCCESS. [b4014e9](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/b4014e935852633e0b5ec8374cf9097cd2aa2629): 실제 Windows broker exe를 private stdio pipe로 실행하고 unpaired 차단/중복 owner/정상 종료/재기동/반복 frame 거부를 검증하는 smoke 추가. [CI 49091034604](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49091034604) 3/3 SUCCESS. 실제 Windows broker private pipe smoke 포함.
- UI 별도 후보 [b2c2994](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/b2c299494e05809091752748e51237000c33f747) [CI 49090992098](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49090992098) SUCCESS: native-room-adapter.js, 정확한 75 기반 dashboard preview build, 자기 학급/boot/QR 범위 및 지원 조합 검사, 예약 후 setup, 준비/시작 및 완료 후 새 경기 설정. 실제 join/connected 수만 표시, 미전송 학생별 상태·시간·승패 합성 금지. expected 명시 2~150석, 10~300초 개인전 일반전 한 회만 지원. 문서 b6155bd 후속. 실제 host 주입/QR 스캔 미연결.
- 소스 확인: 75 unsigned build 78079b6의 workflow는 616116f의 Setup.exe 소스만 재컴파일, 74 payload native-launch exe는 그대로 계승. 74 build 26068ca도 73 signed baseline에 dashboard/release/update-ui 세 파일만 변경. 따라서 78079b6에서 native-launch.cs가 없는 이유 확인; 실제 inherited launcher의 원본 빌드 provenance는 더 추적해야 함. 기존 75 exe를 새 C#으로 교체했다고 주장하지 않음. 정식 배포 없음.

## WebView2 private pipe 호스트 연결 후보 (2026-12-13)
- [52388e8](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/52388e89dcc10a8a4ce692c08a03756a41abead7), [bf54fa8](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/bf54fa8d661c747ddd982591e04434ee1ecc5e3a): C# native-webview-pipe.cs와 JS native-webview-bootstrap.js 구현. 실제 Windows broker 자식 프로세스 private stdio, allowlisted UI 명령/arguments, trusted board document 검사, navigation fence, timeout 시 child 종료, 페어링은 native 메서드만 호출, JS에 credentials 미노출. 부팅 시 실제 identity 없으면 adapter 설치하지 않음. 페어링 성공 후 재연결 이벤트. Linux bootstrap 시험과 75 패키지 WebView2 DLL을 이용한 독립 Windows WebView2 smoke(실제 broker unpaired identity/웹 pair 거부/비보드 문서 접근 차단) 추가. [CI 49091247315](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49091247315) 실행 중, 후속 커밋 CI 대기. 기존 75 native-launch에 직접 통합한 것은 아님. 실제 paired host 연동, 교사 native 페어링 UI, QR scan, 학생별 전광판, 배포 후보 packaging/실기기 시험 미완료. 운영판 변경 없음.

## WebView2 native 페어링 창 및 컴파일 경로 수정 (2026-12-13)
- [CI 49091295389](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49091295389): JS/HTML 후보 PASS, Windows smoke FAIL(CS1504, legacy csc 상대 소스 경로). [2bb349b](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/2bb349b33eed6a9f282263c7984d4e98bb03632e) 절대 소스 경로 수정. [ff5e58b](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/ff5e58b021c874447a839d34b2e5a23c4841cc21) 교사 전용 Windows native-pair-dialog.cs 추가: 사설 IP/포트·인증서 지문·8자리 코드 입력, P5 요청 후 실제 boardId 확인 승인, native claim과 코드 삭제. WebView 페어링 금지 유지. [CI 49091513293](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49091513293) JS/HTML PASS, Windows 컴파일 성공 후 첫 identity assertion FAIL. 실제 dialog는 생산 launcher 미장착, paired LAN end-to-end 및 QR 실기기 검증 미완료. 75→74→73은 기존 payload exe 계승 확인(73도 세 UI 파일만 변경), inherited launcher 원본 빌드 추적 중. 운영판 유지.

## WebView2 첫 identity 회귀 진단 (2026-12-13)
- [CI 49091448994](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49091448994), [49091513293](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49091513293): C# 컴파일 경로 오류 해결. 실제 WebView2 첫 unpaired identity 응답 assertion 실패 재현, JS/HTML PASS. [0b22da2](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/0b22da270f7e36b07dc7218bcd8aeef823904705): UTF-8 no BOM raw pipe write 및 stdout/stderr UTF-8, 메시지 수신/문서 거부/파싱/child/응답 단계의 비밀 없는 진단, smoke JS IIFE 초기화 확인 및 페어링 dialog busy 해제 후 닫기. [CI 49091775324](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49091775324) JS/HTML PASS, Windows FAIL. child stderr 및 EOF 후 거부 응답 확인. 원인 확정/실제 Windows WebView2 PASS 주장 없음. 운영판 및 P5 후보 변경 없음.

## WebView2 child EOF 수정 후보 (2026-12-13)
- [CI 49091775324](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49091775324)에서 WebView 메시지 전달과 C# child 실행 자체는 확인. child가 stderr 후 EOF, 정상 identity 응답 대신 거부. .NET Framework redirected stdin StreamWriter의 UTF-8 BOM 선행 가능성을 가설로 설정(아직 확정 아님).
- P5 [0d83392](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/0d83392589d5edd113d5e407f3053f3c4c3543ab): 비밀 없는 고정 startup stage code. [5719cc3](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/5719cc326dce0d2b812e5136fd0e0fd0c63e582e): stream 첫 프레임 단일 BOM만 허용, 이중/후속 BOM 거부 회귀. UI [fd61593](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/fd6159374055c74a02e8ba55f7e0fc84bafb85d2): 해당 broker pin 및 고정 stderr stage만 출력. P5 CI 49092063791 3/3 PASS, UI CI 49092011203 2/2 PASS(실제 WebView2/Windows broker). 실제 Windows paired 통합·paired LAN/QR·학생별 전광판 및 운영판 미완료. 정식 배포 없음.

## WebView2 통신 회복 및 paired 시험 후보 (2026-12-13)
- [P5 CI 49092063791](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49092063791) 3/3 SUCCESS, [UI CI 49092011203](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49092011203) 2/2 SUCCESS. Windows 실제 WebView2→broker identity, web pairing 금지, 미페어링 조작 거부 및 비보드 문서 차단 PASS. 단일 BOM 호환 후 기존 EOF 재현 안 됨. 실제 실패 바이트 캡처는 없어 BOM 원인 단정 금지.
- [e716008](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/e71600838ab8de9861fefbaac82f0a052e5a11e9): 별도 Windows TLS wire fixture(실제 P5/게임 호스트 아님)로 실제 WebView2 bootstrap→native pairing/승인 전 거부→DPAPI→open/setup/invite/ready/start/rejoin 계약 시험 추가. 사설 테스트 IP, 임시 인증서와 무작위 시험 자격 사용, 운영 데이터·자격 없음. fixture의 인원 2명은 시뮬레이션이며 실제 학생 접속/경기 아님. [CI 49092941336](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49092941336) 2/2 SUCCESS. 실제 P5/게임 호스트 별도 Linux 통합 PASS와 혼동 금지. 실제 호자보드 launcher 장착, 명부/학생별 전광판, QR scan, 실기기 미완료. 운영판 유지.

## 학급별 실제 QR 오프라인 생성 후보 (2026-12-13)
- [CI 49092941336](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49092941336) 2/2 PASS: 실제 WebView2/Windows broker + TLS wire fixture에서 native pairing/승인 전 거부/DPAPI/방 개설/setup/invitation/ready/start/rejoin. fixture는 실 P5 아님.
- [799d54b](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/799d54b370188edef364da983e281c75bb397ea4): 기존 classroom/host/qr-vendor를 빌드 시 로컬 bundle로 포함(원 라이선스 보존). Native 자기 학급 실제 #entry 주소만 QR 생성, 사설 IPv4 및 포트/토큰 형식 검사, quiet zone 4모듈/30초 중앙 모달 유지, 경기 중 재접속 전용 표시. 독립 jsQR decode로 주소 전체/fragment 일치 시험 추가. [CI 49093420425](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49093420425) 2/2 SUCCESS(독립 QR decode 포함), 실제 카메라 스캔 및 호자보드 launcher 장착·실기기 미검증. 운영판 유지.

## 자기 학급 학생별 실시간 전광판 후보 (2026-12-13)
- [QR CI 49093420425](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49093420425) 2/2 PASS. 독립 decoder로 사설 주소와 #entry 전체 일치 확인. 카메라 실기기 시험은 별도.
- P5 [bd198e8](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/bd198e8e6cacfd70b72cea936fc0f1236f6bc14c): 기존 host HMAC display 요청/응답 검증 공통화, 인증된 자기 방의 단일 학급과 reservation/session/boot/epoch/phase/인원 일치 시에만 번호·생존 상태·점수·연결·남은 시간 전달. 별도 public display 설정 필요 없음, 실패/불일치 시 학생별 정보 null(0명으로 합성하지 않음). 1.2초 추가 조회 제한. 기존 실제 Go host E2E 학생별 정보/완료 후 live 데이터 제거 시험 추가. [CI 49093791817](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49093791817) 3/3 SUCCESS.
- UI [2df7f94](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/2df7f94c020c66e5b90db619e9915d06d1306075): Native safe projection 및 JS 학생별 번호 타일/점수/생존·연결 상태/남은 시간 표시, 이름·순위 합성 없음. 잘못된 학생 번호/중복/연결 수 거부. Windows WebView2 TLS fixture 회귀 확장(시험 데이터) [CI 49093826690](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49093826690) 2/2 SUCCESS. 최종 결과 학생별 데이터, 실제 명부 이름, 조회 성능 및 실기기·launcher 장착 미완료. 운영판 유지.

## 저장된 최종 결과 전광판 후보 (2026-12-13)
- 학생별 live [P5 CI 49093791817](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49093791817) 3/3 PASS(실제 Go host E2E), [UI CI 49093826690](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49093826690) 2/2 PASS(Windows TLS fixture). 동일 실제 장치 전체 시험 아님.
- P5 [1d42885](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/1d428858c20275632ccba283f5c6d02c28198545): 자기 학급 결과의 저장/ACK/해시/세션 검증 후 번호·최종 생존 상태·최종 점수·실제 승자만 투영. 미확인/구버전 점수는 null. 시간 제한/전원 탈락의 기존 무승부 규칙 유지. 실제 호스트 E2E 및 재시작 후 동일 final 시험 추가.
- UI [9f8dee6](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/9f8dee616118d9216b1970ac30d0a37d935da059): native 및 JS 최종 결과 검증, 실제 승자와 점수순 목록 별개로 표시. 생존 우승자를 점수 최고자로 바꾸지 않음. 공식 최종 순위 산정 규칙 미확정이므로 임의 순위 생성 금지. 신규 CI 확인 전. 실제 명부 이름·launcher 장착·실기기 시험 및 운영 배포 미완료.

## 실제 launcher 원본 기반 통합 overlay 후보 (2026-12-13)
- 최종 결과 [P5 CI 49094210584](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49094210584) 3/3 SUCCESS, [UI CI 49094245770](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49094245770) 2/2 SUCCESS. 실제 Go host 재시작 후 동일 final, Windows wire fixture/JS 시험 통과.
- 1.66.44 release 승인 workflow가 실제 1.66.43 Windows CI 47116432706의 소스 1e4f826을 pin한 것 확인. 해당 native-launch.cs git blob c93bd0af8284f36a66c1d6aea34f814e7f27a50b는 기존 setup source 616116f와 동일. 75 payload launcher 전체 계승의 바이너리 해시 비교는 아직 안 됨.
- [0811dfe](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/0811dfee6061a805c1089aebeb030e15f26ccb4d): 원본 NativeBoardLaunch 전체 C# 컴파일에 pipe 및 교사 트레이 메뉴 연결, 기존 정확한 board document 및 viewport inset 범위만 허용, candidate flag로 opt-in, 별도 native profile/종료 정리. 정확한 75 archive에서 dashboard 및 DLL 활용. launcher exe/broker exe/dashboard 3개 파일만 NOT-RELEASE overlay로 생성, baseline/후보 SHA-256 inventory. Setup.exe·서명·자동 업데이트·운영판 변경 없음. CI 컴파일 결과 확인 전, 실제 설치판 launcher 런타임 시험 및 전체 장치 통합 미완료.

## 실제 호자보드 launcher 격리 구동 시험 후보 (2026-12-13)
- [CI 49094748610](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49094748610): UI/Windows pipe PASS, full launcher overlay FAIL(Windows checkout byte hash mismatch; C# 컴파일 전). [8971940](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/8971940e2849859e9e5543e13d52d6c3b917c81f) 원본 launcher 및 1.5 UI 원본 검증을 Git cat-file raw blob으로 변경, 기존 해시 유지; [CI 49095135418](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49095135418) 진행 중.
- [8aa7fc6](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/8aa7fc61a53c3e3575f56dcff3f59b437fd9c827) 실제 75 native server + overlay launcher + 실제 dashboard + unpaired broker를 무작위 격리 root에서 window/wallpaper 모드로 구동, 원본/overlay hash 및 서버 PID/port 소유권·UI script·native identity 응답·정상 종료 검증. CI 전용 probe와 flag, 기존 profile/설치/업데이트 불변. [CI 49095201477](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49095201477) UI/pipe PASS, launcher compile CS1504 FAIL, 실제 launcher 구동 전. 실기기 LAN 및 paired full launcher 시험, 명부 이름/운영 배포 남음.

## Windows 전체 launcher 컴파일 경로 교정 (2026-12-13)
- [49095135418](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49095135418), [49095201477](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49095201477): 원본 Git blob 검증 및 대시보드 빌드 단계 통과. 전체 launcher csc가 혼합 슬래시 경로를 잘못 해석하여 CS1504(소스 6개 파일 누락), 실제 launcher 구동 미도달. UI/독립 WebView2 pipe 양쪽 PASS 유지.
- [d6c0c49](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/d6c0c499264801f6c8c780e15993e2b81554578c): 모든 csc 입력 소스 Get-Item.FullName으로 실제 존재 확인 및 정규 Windows 절대 경로 전달, icon/SDK 참조 경로도 정규화. [CI 49095375039](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49095375039) 진행 중. 검증 전 배포 금지, 운영판 그대로.

## 다음 우선순위
1. 공개방/전용방과 경기 모드를 분리하는 공통 방 관리, 호자보드 알림·목록·학급별 QR 및 권한을 실제 서버폰/메인 서버 구조와 대조한다. 먼저 HTML 검토와 상태/권한 시험.
2. 학급별 실제 명부 설치·인증·재접속, 이름 입력/변경 제한을 호자보드와 서버에 연결한다. 학생 이름 노출 범위와 개인정보 경계를 확인한다.
3. 학급 내 팀전: classId와 teamId 분리, 같은 팀 지원/공격 제한 및 승리 판정, 봇 실제 AI 및 난이도, 봇 기록 제외. 학급 QR 유지.
4. 실제 결과 데이터와 학생/전광판 화면 연결, 개인전 라운드·학급/팀 승패·교사 제어. 제한 시간 종료 승자 규칙 확정 전에는 현재 무승부 처리 유지.
5. 브라우저·서버폰·아이패드·전자칠판 실기기 시험, 회귀 시험 및 성능 확인. 운영판 배포는 별도 승인/요청에 따라 진행.

## 미확정/주의
- 공개방 검색의 정확한 학교/네트워크/인증 범위, 개설 교사 장애 시 권한 승계, 참가 교사의 준비 및 시작 조건, 타임아웃 승패, 봇 난이도.
- 현재 HTML은 검토용이며 정식 운영 버전이 아니다. 가상 명부 및 일부 검토 전용 버튼을 실제 기능으로 오인하지 말 것.
- 동시 작업 채팅이 있을 수 있음. 반드시 최신 SHA/브랜치 및 작업 경로 확인 후 변경. 이전 대화 요약만으로 실제 완료 여부를 판단하지 말 것.
