# HOJA CURRENT — 현재 작업 상태
갱신: 2026-12-16 KST · PO 최신 역할 분리 반영.
이 문서는 **현재 담당·검증 핀·차단·다음 작업**만 관리한다. 승인 규칙은 [AGENTS](../AGENTS.md), 구조는 [통합 지도](HOJA_INTEGRATION_MAP.md), 날짜별 근거는 [HISTORY](HOJA_MULTIGAME_HANDOFF.md).
정리 전 전체 원문 98,474자는 [2026-12-16 CURRENT 보관본](CURRENT_ARCHIVE_20261216.md)에 그대로 보존(원본 blob f70ef1c, [고정 원본](https://github.com/xkdtndbrwk111-prog/teacher-tools/blob/8a7e24958b31f5e15e82217e48fa575220b92ac4/docs/CURRENT.md)). 보관본의 과거 '다음 작업'은 현재 지시가 아니다.

## 1. 최신 담당 및 경계
PO 최신 정정: **게임센터 대화 = 게임센터 전체(프런트 및 인수한 게임센터 백엔드 후보), APK/USB 대화 = 실제 서버폰·호자보드 안정화.** 이전 위임 및 중복 개발 지시는 이 구분으로 대체한다.

| 책임 | 담당 범위 |
|---|---|
| 게임센터 GPT | 학생 UI/UX, PhoneClient, 등록·인증, 방/교사 경기, 기존 게임 엔진 연동, 게임센터 전용 API·입장권·정책·결제/정산·P5 학생 경기 후보 통합. 기존 백엔드 후보/시험 인수. 격리 합성 데이터 시험까지 담당. |
| APK/USB GPT | 실제 Android APK, USB 자동 연결/복구, Supabase 전환/복귀, 서버폰 운영·서버풀, 호자보드 실제 원장 통신/보드 측 authority, 기기 시험·정식 배포 준비. |
| Codex / Claude Code | 각 담당의 승인된 구현/Windows·Android 실기. 현재 착수·완료는 명시 보고로만 확인. |
| Gemini / Astra | 독립 검토·QA/승인 지원. |

두 대화의 접점은 **서버폰 학생용 API와 호자보드 원장 통신 규격**만. 학생 클라이언트는 승인된 서버폰과만 통신하며 호자보드·USB·Supabase·원장 직접 접근 없음. 게임센터 담당이 P5/TTCoins 격리 후보를 개발해도 실제 운영 원장/보드 transport/APK 활성화는 APK/USB 담당 및 별도 승인 범위다. 공통 P5 변경은 별도 브랜치/핀에서 검증 후 협의; 실기 동결 핀을 자동 승격하지 않는다.

## 2. 현재 목표 및 전체 출시 판정
- 기본 교실 구성은 서버폰 한 대(메인·게임 동시), 추가 폰은 선택 확장. 한 학급 22인 실제 기기 시험 필수. 단일 메인 authority·학급/명부 범위·동일 epoch fence 유지.
- USB 인증 성공 우선 → 단절 시 사전 승인된 Supabase 최소 메시지 모드 → USB 동일 identity 재인증 후 복귀. 전환 중 미확정 쓰기 재전송 금지, 상세 전광판 일시 중지/복원. [이중 경로 규격](HOJA_DUAL_TRANSPORT_CANDIDATE.md).
- **정식 배포 HOLD.** 실제 USB 자동 ON/OFF/반복 재연결, 실제 cloud 전환/복귀, 실제 원장, 22인 물리 기기, 학교 정책·서명·rollback 검증이 남아 있다. 게임센터 운영 grant도 아직 0. 후보 CI 통과는 제품 승인이나 학교 실기 통과가 아니다. Cloudflare 임시 터널 학교 정책 차단, Mac 대체 중계는 후순위.
- 기존 운영판·학생 데이터·페어링·실기 키트 보호. 실기/설치/특수 권한은 각각 사용자 승인과 학교 정책 필요. 과거 시험 성공을 다른 빌드의 성공으로 간주하지 않는다.

## 3. 게임센터 — 프런트엔드 검증판
정본 설계: [HOJA_GAME_CENTER.md](https://github.com/xkdtndbrwk111-prog/hoja-minigames/blob/main/docs/HOJA_GAME_CENTER.md) · [미니게임 AGENTS](https://github.com/xkdtndbrwk111-prog/hoja-minigames/blob/main/AGENTS.md).
기본 기능: 등록 QR 최초 1회·번호/이름 재확인·교사만 변경; 개인/친구/교사 경기, 승인된 입력 자동 감지, 미지원 게임/빈 분류 숨김, 이용 불가 큰 안내. 게임 시작 시에만 승인/차감(0코인도 승인), 교사 개설 무료. 학교 범위 대전은 후속; 학급별 요금/원장 및 가장 엄격한 종료 정책 유지. 개인전 단절 후 현재 경기 완료·시간 종료, 멀티 호스트 장애 시 환불 우선; 실제 환불/선점/유예 규칙은 합의 필요.

| 후보 및 고정 근거 | 확인 결과 / 한계 |
|---|---|
| 입력 [6c5f03f](https://github.com/xkdtndbrwk111-prog/hoja-minigames/commit/6c5f03f7d256e09f6aefe89b4ed628f922d371a5), 목록 [9e0f249](https://github.com/xkdtndbrwk111-prog/hoja-minigames/commit/9e0f249f0534e0daa6da757a06ff29560cf849cd) | [입력 CI](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/49573427870) 실제 Go/Chromium Bubble·Hockey·Stairs·Dance·Fish 회귀 PASS, [목록 CI](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/49574309394) PASS. 7게임/6분류, 운영 승인 0. 물리 ChromeOS/iPad 미검증. |
| 공통 실행 [a6d3eb4](https://github.com/xkdtndbrwk111-prog/hoja-minigames/commit/a6d3eb486b567e214a6e80cb53b70ebf28b1c187) | [CI](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/49574121652) 22+7 PASS. 실행권·기한·정산·재시작, 실제 영속 브라우저 journal 별도. |
| V0.5 UI+엔진 [a43858f](https://github.com/xkdtndbrwk111-prog/hoja-minigames/commit/a43858fd6aad3979b628e8a98a23960a3ee48852) | [CI](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/49577321832) Bubble/Hockey 실제 Go+Chromium 2좌석 정상 경기 및 가상 정산·복귀 PASS. |
| 장애 대응 [7b21078](https://github.com/xkdtndbrwk111-prog/hoja-minigames/commit/7b21078195e837f43f2e176c16a9cdeaa138d4cf) | [CI](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/49579469185) 6/6 PASS: 종료 신호 누락, 호스트 종료, 시작 실패, 경고 후 종료, 정상 회귀. 가상 정산·유예는 시험값. |
| 실제 경기+영속 시험 원장 [ba59d12](https://github.com/xkdtndbrwk111-prog/hoja-minigames/commit/ba59d126a36467d9b790ccb631494e6fdbaeb2f4) | [CI](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/49666065670) 3호스트/2브라우저, 유료 2회+교사 무료 1회, 6개 영수증 유실 모사, 재열기·ACK PASS. 실제 TTCoins 미연결인 별도 fixture 경로. |
| PhoneClient V0.1~d [40b0278](https://github.com/xkdtndbrwk111-prog/hoja-minigames/commit/40b02780496bad8aaba7fef7d7df08482fd2fd5d), branch candidate/game-center-phone-client-20261216 | [CI 49687924645](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/49687924645) 최종 SUCCESS: 43/43(18 실행/10 등록·방/15 입장권) 및 실제 Chromium 원본 Bubble/Hockey picker, 가상 시작 barrier·renderer·정산·복귀. 실제 엔진은 이 PhoneClient 경로로 아직 미실행. |
| Go 백엔드 교차 [24f52b4](https://github.com/xkdtndbrwk111-prog/hoja-minigames/commit/24f52b41a172a33f4b00012a076efdc2afb2be67), backend 8ff7445 | [CI 49681230833](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/49681230833) SUCCESS: 실제 auth/room API, 다른 학교 차단, revision resync, 개인전 정상·응답 유실 1회 차감 40→37. 등록 HTTP glue·종료 증거 합성, 다인 실결제/실제 host 없음. |

[현재 PhoneClient 개발 문서](https://github.com/xkdtndbrwk111-prog/hoja-minigames/blob/candidate/game-center-phone-client-20261216/game-center-candidate/PHONE_CLIENT_V01.md) · [V0.3 공개 검토판(가상)](https://xkdtndbrwk111-prog.github.io/teacher-tools/preview/game-center-v03-review/). V0.5 및 PhoneClient 후보 미배포. 과거 Pages·입력·장애·정산 상세 핀은 보관본 참조.

## 4. 게임센터 — 인수한 백엔드 후보
아래 각 핀은 독립 검증의 근거이지 한 번에 병합된 운영판이 아니다. 기존 P5 5faa8c4/host 6e34cc8 및 실제 APK 핀과 분리한다.

| 모듈 | 고정 근거 / 상태 |
|---|---|
| TTCoins 거래 어댑터 | [d1b8881](https://github.com/xkdtndbrwk111-prog/teacher-tools/tree/d1b88814fed52434f0b7046e6b53343722909048/tools/game-center-ledger-candidate), [18/18](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49676371107). 기존 coins.js 재사용, UUID/CAS/0코인/원자 차감·환불·reset 보호, 실제 원장 아님. |
| 학생 등록·인증 | [460b1d3](https://github.com/xkdtndbrwk111-prog/teacher-tools/tree/460b1d304ceb1cc9f06038ce1662b17c6baac1b0/tools/game-center-student-auth-candidate), [13/13](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49677023034). 영속 binding, 재시작/해제·중복 방지. 실제 cookie 발급·TLS 운영 없음. |
| 학생 API/방·정책 | [db74d76](https://github.com/xkdtndbrwk111-prog/teacher-tools/tree/db74d76a9f9424e35b93f66729dc6d1d180079ff/tools/game-center-student-auth-candidate/phoneapi), [22/22](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49678029685); [d03ec3d](https://github.com/xkdtndbrwk111-prog/teacher-tools/tree/d03ec3d519e73980bd85c6f1c2d62dc5594016bc/tools/game-center-student-auth-candidate/policy), [정책 CI](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49679021611) PASS. 정책 lease·room revision, 실제 board publish 미연결. |
| 개인전 권위 통합 | [8ff7445](https://github.com/xkdtndbrwk111-prog/teacher-tools/tree/8ff74459b9e7966cc566905f678239d41099149a/tools/game-center-student-auth-candidate/coordinator), [66/66](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49679629834). 실제 후보 auth/policy/phoneapi+합성 파일 TTCoins. |
| 다인 결제 barrier | [07b566a](https://github.com/xkdtndbrwk111-prog/teacher-tools/tree/07b566a59a0dfbae3e7472ae6d581dfc4660586e/tools/game-center-multiplayer-candidate), [76/76](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49680125872). 2~22인 동의·일괄 차감/정산 후 ACK, Node reference. |
| P5 학생 예약/결제/정산 gate | [2a9a374](https://github.com/xkdtndbrwk111-prog/teacher-tools/tree/2a9a374d47738d95d49e287cfcaa50a56c9cca5a/tools/serverpool-p5), [CI](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49681820046) PASS; [3fd9daa](https://github.com/xkdtndbrwk111-prog/teacher-tools/tree/3fd9daaa31c159613399ca0472838e702053c5a2/tools/serverpool-p5), [CI](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49682279873) 18 Node+92 Go PASS. 합성 TLS host/파일 원장, 승인 전 prepare 차단·정산 후 ACK·재시작. |
| 실제 Bubble/Hockey + P5/TTCoins | [71019a2](https://github.com/xkdtndbrwk111-prog/teacher-tools/tree/71019a242a25ad8f145c7543c0241b43a49950b3/tools/serverpool-p5), [CI](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49683646963) 양쪽 PASS. 실제 host, 시험 입장권/원장. |
| 학생별 scoped admission | game [d654ee5](https://github.com/xkdtndbrwk111-prog/hoja-minigames/tree/d654ee51e9a8a2a93e2eb50d8f9272af6c757e71/multiplayer/go-engine-probe), P5 [710fa06](https://github.com/xkdtndbrwk111-prog/teacher-tools/tree/710fa06240da84b1d21d35317c150a8c76d13101/tools/serverpool-p5), [CI](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49685992805) legacy/scoped Bubble/Hockey 4개 PASS. 번호 고정·공용 QR 우회 차단. sparse/multi-duel Hockey 미검증. |
| 등록 인증→입장권 | 최신 인수 코드 [92cde61](https://github.com/xkdtndbrwk111-prog/teacher-tools/tree/92cde616fe876159b64b011363fd273519e19560/tools/serverpool-p5), [CI 49686622793](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49686622793) SUCCESS 직접 확인. 실제 auth+mock admission authority+host, HTTPS/Origin/Host/cookie 검증. handler 운영 탑재·실제 authority·cookie 발급·renderer handoff 미완료. |

**통합 백엔드 현재 작업:** [candidate/game-center-backend-unified-20261216 / fb16ee8](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/fb16ee851e508ed1a0cd11178044eb8a12c6ccfd) — 최신 P5 92cde61 기반에 07b566a의 누락 12개 파일 원본 그대로 통합(공통 5개 blob 일치), 운영 및 실기 핀 불변. 방 퇴장 응답 및 과거 mutation 재조회 명단 노출 차단. 최초 [CI 49693986134](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49693986134) 계약 job Node 35+Go 41 PASS(신규 privacy 포함). 공통 학생 API/admission HTTPS Origin/Host·동일 cookie·등록 revoke 검증 진입점(미탑재) 추가, 실제 scoped Bubble/Hockey 입장 시험 경로로 연결. [최종 통합 CI 49694230214](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49694230214) SUCCESS: 계약 및 실제 legacy/scoped Bubble/Hockey 4/4 PASS. [후보 범위/근거](https://github.com/xkdtndbrwk111-prog/teacher-tools/blob/03741eb59e219d4532b4cde36a82b18c64ca931f/tools/serverpool-p5/GAME_CENTER_UNIFIED_CANDIDATE.md). admission authority/결제/host barrier는 아직 단일 권위로 연결되지 않았으며 실제 등록/원장·APK 미활성화.

**입장 준비 V0.1e 후보:** [코드 086478b](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/086478bafcfbd4ddd60888f4e1fc676a974dc522), [규격](https://github.com/xkdtndbrwk111-prog/teacher-tools/blob/f627137612470ec65fe2522f24ea27f7d5f42a04/tools/serverpool-p5/GAME_CENTER_PREPARATION_V01E_CANDIDATE.md). P5 영속 준비 기록에 scoped member/attempt·room revision·정책·host boot/epoch/session/setup·만료 및 개별 admissionId 결합. 재시작 동일 ID, 취소 tombstone, stale freshness 및 잘못된 학생/학교 차단, 결제 증거 일치 검증. 읽기 전용 getAdmissionPreparation 후보 추가(실제 등록 auth 사용, 운영 listener 미탑재). [CI 49695135194](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49695135194) 최종 SUCCESS, 신규 준비 테스트 4개+취소/만료 및 actual-host 회귀 PASS. trusted lobby freeze·모든 참가자 consent·실제 정책 freshness/registration generation·결제/host barrier 연결 및 이미 발급된 host token 폐기는 미완료. 후보 120초 최대 준비 수명은 시험값, 실제 board/USB/APK 불변.

**전체 참가자 동의·차감 intent 후보:** [코드 80c26a7](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/80c26a7b13c84323fbfeb84ae471b3dd261342c6) — P5 준비 좌석별 consent request ID, 전원 동의 후 UUID/요금/기한 영속 기록 및 1회 dispatch, 재시작 동일 거래 read-only, unknown 중 취소/실행 차단. 기존 TTCoins adapter 합성 원장 유료 2인·0코인·유실/미전송 [CI 49697077586](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49697077586) 계약 SUCCESS. 실제 phoneapi 방 full/ready/명부/revision 고정 및 P5 lobby ID 연결, 등록 학생 requestStart를 시험 authority의 개별 동의로 기록. [CI 49697222665](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49697222665) 최종 SUCCESS, 실제 HTTP 방·개별 requestStart·동결·차감 intent 및 실제 legacy/scoped Bubble/Hockey 4/4 PASS. [범위/한계](https://github.com/xkdtndbrwk111-prog/teacher-tools/blob/f2525371759f95148acb0d8a6f1f9e1035d479e0/tools/serverpool-p5/GAME_CENTER_CHARGE_INTENT_CANDIDATE.md). 방 동결은 메모리, 재시작 시 fail-closed; 취소/종료 room 정리, 실제 정책·등록 generation·서명 host readiness 검증 및 실제 authority/settlement 연결 미완료. 운영판 미탑재.

**공통 경기 시작 조정 후보:** [코드 04e16cc](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/04e16cc7b61a2266f650aae88b24b2d59bd8dd94) — studentMatchStarter: 서명된 scoped host status(boot/reservation/session/setup/round/waiting/all joined+connected)와 trusted freshness, 단일 durable charge intent→정확한 TTCoins 영수증→fresh 재확인→실제 P5 controlPrepare. 기존 준비 경기 진입점도 새 prepare에 host readiness 요구. 불충분 시작 시간/영수증 불일치/정책 변경/부분 접속 차단; unknown prepare 재전송 금지, cached accepted만 복구. [계약 CI 49697811920](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49697811920) contracts SUCCESS(정상·시작 응답 유실 후 재시작 포함), [최종 보강 CI 49697919082](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49697919082) 최종 SUCCESS. 실제 scoped Bubble/Hockey 시험을 새 starter + 동일 P5 UUID 합성 원장 + 차감 응답 유실/reopen/read-only 경로로 변경, 실제 legacy/scoped Bubble/Hockey 4/4 PASS, 신규 scoped lost charge/reopen 경로 확인. [범위](https://github.com/xkdtndbrwk111-prog/teacher-tools/blob/538b062d534e12879f9d58c49f89f04c7969069d/tools/serverpool-p5/GAME_CENTER_MATCH_START_CANDIDATE.md). 실제 정책/등록/lobby freshness port·host 결과 reconciliation 및 정산 authority/room cleanup·PhoneClient 미통합. 실제 board/USB/APK/Supabase/운영 핀 불변.

**공통 정상 정산 조정 후보:** [코드 de60fbf](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/de60fbfd83e8c5278ae71ba893cf2438e247046b) — P5 검증 결과·기존 결제 거래·digest로 durable settlement intent 생성, 동일 정상 정산 재시도, 정확한 terminal 영수증/TxID·roster/policy/fee 검증→ACK→quarantine release→동일 frozen lobby 닫기. 미확정 결과/다른 영수증/학생 종료 hint로 정산 금지, 이미 ACK된 결과의 재차감·재정산·재ACK mutation 방지. [CI 49700829594](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49700829594) 최종 SUCCESS, 실제 legacy/scoped Bubble/Hockey 4/4 및 신규 정상 정산 유실/reopen/ACK PASS. 실제 scoped Bubble/Hockey 경로에 lost charge + lost settlement/reopen 새 조정기 연결, 실제 scoped 경로 로그 확인. [범위](https://github.com/xkdtndbrwk111-prog/teacher-tools/blob/a83acf5b6c96d93b7ea12f4ba86a3198fc413172/tools/serverpool-p5/GAME_CENTER_MATCH_SETTLE_CANDIDATE.md). 정상 결과만, unknown start/confirmed fault/not-started/refund·실제 권위/PhoneClient/renderer/event 및 volatile room 복구·tombstone 정리 미완료. 실제 운영·보드 원장·APK/USB/Supabase 불변.

**비정상 종료 정산 후보:** [코드 fd5cffc](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/fd5cffc21922edd7fe5bb7bc0c8af318ed49e38e) — 정확한 거래/원 host boot·epoch/session/setup에 결합된 trusted confirmed-fault/not-started 증거→영속 abnormal fence/quarantine→기존 TTCoins terminal/refunded·not-charged 영수증 검증. 정상 결과 우선, 단순 시간 초과/단절/학생 보고로 환불 금지, 동일 거래 terminal 재시도 및 이후 debit/prepare/정상 정산 충돌 차단. 호스트는 환불 후에도 격리 유지; 실제 host fencing/cleanup 증명 미구현. [CI 49702141855](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49702141855) 계약 completed success, actual-host in_progress. [범위](https://github.com/xkdtndbrwk111-prog/teacher-tools/blob/b6126095e80e556c5e25c4d4fb3d824d15aaa279/tools/serverpool-p5/GAME_CENTER_ABORT_CANDIDATE.md). 실제 원장/USB/APK/Supabase/운영 핀 불변.

**다음 게임센터 작업(이 담당이 인수·수행):**
1. 비정상 종료 후보 CI 확인 및 PhoneClient V0.1e 준비 조회 계약 연동. 운영 또는 실제 P5/원장/앱을 바꾸지 않는다.
2. 동결 lobby 및 등록/정책 lease를 starter의 실제 authority 포트에 연결하고, unknown host 결과 reconciliation·실제 fault 증거/host fence·terminal room 복구/정리·renderer credential 전달·이벤트 cursor/resync 검증.
3. PhoneClient/기존 launch-driver/원본 엔진과 실제 후보 Go API/P5/host/시험 원장 통합. Bubble/Hockey 2인 실제 브라우저 정상·단절·정산·복귀, 0코인, 교사 무료, 재경기·중복 차감 방지, 이후 지원 게임 확장. 운영 승인/실기 별도.

## 5. 공유 API / 원장 경계 및 남은 계약
- [V0.1 기본 API](HOJA_GAME_CENTER_PHONE_API_V01.md) · [공유 fixtures](HOJA_GAME_CENTER_PHONE_API_V01_FIXTURES.json) · [V0.1a 등록](HOJA_GAME_CENTER_REGISTRATION_API_V01A.md) · [V0.1b 방](HOJA_GAME_CENTER_ROOM_API_V01B.md) · [V0.1c 입장 개념](HOJA_GAME_CENTER_ADMISSION_API_V01C.md) · [V0.1d 입장 응답](HOJA_GAME_CENTER_ADMISSION_API_V01D.md).
- **확정 방향:** 입장 준비와 실행권 분리. 학생 session→attempt/admission→match/seat/host 고정, Hockey duel session 별도, 승인 전 게임 실행 금지. bearer는 URL·로그·localStorage·일반 durable receipt 금지. 응답 유실은 동일 attempt 읽기/정산 확인, 새 차감 금지. 실제 wire/HTTPS·credential transfer/revoke 미완료.
- **게임센터 내부 미해결:** V0.1e 준비 조회 후보는 계약 PASS, 실제 lobby/권위 연결과 PhoneClient 연동 필요; host barrier/종료 이벤트·재연결, 전체 mutation requestId와 started/reportEnd 재처리 계약, 시간표 없음/교사 deadline·sleep resync, 교사 우선 전환/환불. db74d76의 leaveRoom 응답 비회원 명단 노출 문제는 통합 후보에서 redaction 및 과거 응답 재조회 차단, 계약 시험 PASS(실제 운영 미반영).
- **APK/USB 담당과 협의할 것:** 실제 board↔phone 원장/명부/정책/receipt 최소 계약, 안정 studentId·classId·scope·boot/epoch·revision, 기존 coins.js 단위/legacy 거래/rollback 및 권위 있는 결과 전달, USB 단절 시 실제 원장 가용성과 fail-closed 처리. 최소 Supabase relay에 신규 개인정보/원장 payload는 별도 승인 전 금지. API/원장 경계 외 작업은 각자 수행.
- 실제 원장·실제 등록 학생·운영 route 활성화는 USB/APK 현장 게이트 및 명시 승인 이후.

## 6. APK·USB·호자보드 — 별도 대화 인계 상태
### 실제 현장 증거
- S25 단일폰 인증 USB 31/31 HTTP200·60초·동일 boot PASS [현장 #178](https://github.com/xkdtndbrwk111-prog/teacher-tools/issues/178#issuecomment-7722803024). 이후 사용자 전달 Claude 보고로 Windows WebView 보드 USB-only Bubble 방 개설·QR 표시까지 PASS; 실제 학생 2인 경기 미실시.
- Shadow 실기 2026-12-16 00:35 사용자 전달 보고: 사전 인증된 보드에서 ACTIVE/재연결, Home/설정 이동, 분리 감지, 모의 시험만 중지 후 서버 및 USB 유지, 수동 실제 ADB OFF/정리 PASS. **조건부**: 원본 로그 독립 확인 전, cold-start 및 D 이후 재arm 장애 있었음. Shadow는 실제 자동 ON/OFF 증거 아님.
- **Mac ADB 실기 2026-12-16 11:00–11:36 (Claude, 사용자 승인):** 동결 e3f18f3 usbautolab(APK 81a6a54b 일치)+S25, 보드는 시험 도구 [claude/usb-auto-mac-standin-20261216](https://github.com/xkdtndbrwk111-prog/teacher-tools/tree/claude/usb-auto-mac-standin-20261216). 자동 ON→ACTIVE, 백그라운드·화면 꺼짐 유지, 분리 자동 OFF(실제 OFF 확인), 재연결 무단 ON 없음, 재승인 정상, 인증 시간 초과 16초 OFF, 시험 중지 OFF, P5 유지 PASS. 강제 종료·권한 회수 시 디버깅 ON 잔존(알려진 한계)·재실행 복구 정리만·재승인 없는 ON 없음 PASS. Supabase/Windows 보드 미시험. [결과](HOJA_USB_AUTO_MAC_RUN_20261216.md).
- 자동 재연결 순수 모델·recovery journal·Android private journal·Shadow restart CI 통과. 실제 설정 제어 APK 후보와 Windows cold-start 후보 빌드 검증 완료, 신규 조합 실기 미실시.
- 현재 별도 대화의 현장 진행/승인은 그 담당이 직접 최신화한다. 다음 실기 전 신규 후보 증식 보류, 승인된 기기/PC/정상 RSA/합성 프로필·기존 데이터 보호.

### 실기 고정 핀 (교체하지 않음)
| 용도 | 고정 버전 |
|---|---|
| 최초 동결 Windows | 673fc4ff79ef61559f60131d08031c7739e16b10 · [ZIP](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49297504833/artifacts/16755383417) |
| 최초 동결 Android | 6b7d171cf802ecb724a9dc22a20cbf2c66bebccf · kr.hoja.classroom.privrelay2 · [ZIP](https://github.com/xkdtndbrwk111-prog/HOJA-CLASSROOM-ANDROID/actions/runs/49295901485/artifacts/16756156521) |
| 최초 동결 P5 / game | fcd803467e164d2397caa89c2c8634755e67171c / 6e34cc8b7b66d7ccac8f2731b22993daf4123386 |
| 실제 USB-only 보드 검증 기반 | [50867dce](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/50867dce9f94ccea5064c3f4369b380183ed17d9) / usbadmin3 7039e2f · 별도 Shadow 938774e |
| 다음 실기 Android auto lab | [e3f18f3](https://github.com/xkdtndbrwk111-prog/HOJA-CLASSROOM-ANDROID/commit/e3f18f36722195c0cec2740ce185d47c7bbcc52f), kr.hoja.classroom.usbautolab, [CI 49663164487 / artifact 16935929114](https://github.com/xkdtndbrwk111-prog/HOJA-CLASSROOM-ANDROID/actions/runs/49663164487). APK SHA256 81a6a54b4377316439464b12ece11b327cdcac0cfbf7c5ca412ea7d9f18a4893. P5 5faa8c4 / game 6e34cc8. ZIP 및 내부 6/6 해시 확인. |
| 다음 실기 Windows cold-start | [08f9a56](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/08f9a56699912b6242f132a1829811ff7ad8d4a6), [CI 49579759402 / artifact 16898424169](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49579759402). ZIP SHA256 178f65b0e58b92a1e4053392b0d31d35f49faf27c9241291c86402ab7b8defef, 내부 36/36 검증. |
| Auto lab 장애 회귀 | [bbaee99](https://github.com/xkdtndbrwk111-prog/HOJA-CLASSROOM-ANDROID/commit/bbaee99784b4241f367287a00e7267ca93bd65b4), [CI 49673251073](https://github.com/xkdtndbrwk111-prog/HOJA-CLASSROOM-ANDROID/actions/runs/49673251073) 9/9 PASS. 시험 전용 코드, APK 고정 pin 변경 없음. |

[실기 실행표 A–G](HOJA_USB_AUTO_FIELD_RUN_CARD_20261216.md). 승인 후 독립 새 합성 root로 cold-start→auto ON/ACTIVE→분리 OFF 요청 및 실제 설정 OFF 확인→서버 유지·정리. OS 강제 종료 즉시 OFF 보장 불가, 불명확한 PENDING/UNKNOWN 재arm 금지. 실제 반복 자동 복귀·Supabase·원장·배포 HOLD.

### 5게임 / 전광판 / 부하
- [전광판 V3 승인 디자인](HOJA_COMMON_SCOREBOARD_V3.md), [5게임 렌더링 CI](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49440810746) PASS(합성 화면), 실제 WebView2/서버 배포 별도.
- 5게임 CI 6경기 순차 실제 Linux P5/host [49451416332](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49451416332) PASS. 학급 부하 [49463795221](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49463795221) 6경기/110 seat admissions, Bubble22/Hockey22/Stairs30/Fish4/Dance2, 결과 ACK PASS. 물리 S25/발열/지속 입력/30분 soak 미검증.
- 종료 소켓 유지 CPU 문제 진단 [49470689013](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49470689013) PASS. 유휴/종료 tick 최적화 후보 기본 OFF; 실제 기기 자원 확정 아님.
- 5게임 매칭 시험판: P5 c87828cd084c0b1bbbca5874c5ef7ed90b1b2e21 / game 35294bc9c67f105c9ac86b256eb08e42ce9e49f2 / Android 98b062734b79aaf0bfceba252c584531e7e4663a / Windows 3ee33543987a378c54bb3e3d9b4b10beab50614f / verifier 2173a39cf382a0b2f55c9f61ff50bba85d718d8f. [Android CI](https://github.com/xkdtndbrwk111-prog/HOJA-CLASSROOM-ANDROID/actions/runs/49456981199)·[Windows CI](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49457882142) PASS, 최종 교차 서명/실기 미실시. [실기 전 체크](HOJA_FIVE_GAME_PRE_FIELD_20261215.md) · [부하 규격](HOJA_CLASS_LOAD_PLAN_20261215.md). 5게임 실기 HOLD.

## 7. 작업 기록 규칙
- 각 담당은 자신의 최신 상태 행/섹션만 **교체**하고 필요 시 교차 계약 항목을 갱신한다. 완료한 시험의 모든 일지를 CURRENT 끝에 쌓지 않는다. 상세 SHA·실패/수정·로그·artifact는 HISTORY 또는 해당 후보 README에 기록하고 링크한다.
- 동시에 편집하면 최신 blob SHA 재확인 후 충돌 병합. 확인한 CI와 실기, 구현과 배포를 구분. 보관본은 읽기 전용 역사 기록으로 취급한다.
