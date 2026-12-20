# 게임센터 ↔ 호자보드/APK 통합 인계 (2026-12-20 KST)

상태: **독립 후보 검증 / 실제 합류·실기 HOLD**. 이 문서는 기존 [Phone API V0.1](HOJA_GAME_CENTER_PHONE_API_V01.md), [실기 준비 계획](HOJA_GAME_CENTER_FIELD_PREP_20261220.md), [CURRENT](CURRENT.md)의 보충 인계표이며 새로운 운영 wire 승인·배포 지시가 아니다. 사용자의 최신 방향: 각자 개발 후 통합, 게임센터와 호자보드/APK 이중 개발 금지. 개발 종료 목표 21명+봇/22인 실기 준비.

## 1. 수정 책임과 접점

| 범위 | 단일 수정 책임 |
|---|---|
| 학생 게임센터 UI/PhoneClient/launch-driver/게임 엔진·학생 입력·가시적 복구 | 게임센터 담당, hoja-minigames 독립 후보 |
| 실제 P5 listener/등록·명부/실행권·예약/host allocation·receipt/원장 worker | 호자보드/APK 담당과 합의된 통합 소유자, Teacher Tools 독립 후보 |
| USB/PC 브로커/Android 앱/실제 호자보드 TTCoins/현장 설치·기기 | 호자보드/APK 담당 |
| 후보 계약 검증, 상호운용 시험 및 실기 준비 확인 | 양쪽 담당이 한 조합 SHA를 합의한 뒤 협업. 수정 책임을 겹치지 않음 |

학생은 승인된 서버폰과 통신하며, board/admin credential·직접 PC 원장·USB/Supabase 접속 금지. 실물 원장과 시간표는 보드 단일 권위, P5는 등록/예약/실행권/정산 영수증, 호스트는 경기 결과 권위. 승인되지 않은 상태에서 새 charge/grant/start 금지(0코인도 동일). 교사 경기 무료, 봇은 학생 등록·인간 코인·상품·순위 제외. 교사 USB/Supabase 경로 전환은 학생 UI와 게임 입력을 변경하지 않는다. 기존 API와 이중 경로 규격 우선.

## 2. 실제 교차 후보의 핀 불일치 (조회 시점, 소유자 확인 필요)

- Android [c3d57d84](https://github.com/xkdtndbrwk111-prog/HOJA-CLASSROOM-ANDROID/commit/c3d57d845a6772dbda554b300dcbb27da6de2077) rearm 후보의 [workflow](https://github.com/xkdtndbrwk111-prog/HOJA-CLASSROOM-ANDROID/blob/c3d57d845a6772dbda554b300dcbb27da6de2077/.github/workflows/usb-auto-private-relay.yml)는 USB attest P5 [bc6bf3b5](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/bc6bf3b577b83d269213f9ec7816b062ce352016)와 game 6e34cc8 고정.
- 최근 PC [7af2c7ca](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/7af2c7ca03770d7baae8d719549eca5a244836b3), [a383068f](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/a383068f010bec38520ff513d07eace55cf907b9)는 [Windows workflow](https://github.com/xkdtndbrwk111-prog/teacher-tools/blob/7af2c7ca03770d7baae8d719549eca5a244836b3/.github/workflows/usb-auto-private-relay-windows.yml)에서 과거 P5 fde9e0d8, Android b6daa983, game 6e34cc8 및 APK artifact 17313851067을 참조. 동일 최신 호환 키트라고 주장 금지.
- USB 후보 P5 bc6bf3b5와 게임센터 f891328의 공통조상 5faa8c4d, 양쪽 237/162 commits divergence(비교 시점). 최신 USB/PC 후보에 game-center auth/ledger 및 student_phone_endpoint.go, student_generation_fence.go 없는 것 확인. P5 http.go/go.mod도 별도 변경. 전체 브랜치 덮어쓰기 금지.
- 위 핀은 상대 담당에 전달할 검토 근거일 뿐 현재 실기 핀 승인/변경이 아니다. 최신 manifest·CI·APK/Windows 설치판 실제 해시와 정책 관문은 상대 담당이 확인하고 갱신한다.

## 3. 게임센터 쪽에서 전달할 검증 원본

| 구분 | 고정 후보 및 검증 |
|---|---|
| 학생 3모드 frontend 최신 결합 | [6b96430](https://github.com/xkdtndbrwk111-prog/hoja-minigames/commit/6b96430711c23f593184869d2e461a540ed87cf2) / [6/6 CI](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/50633256310) G2 구성·G3 stale real browser 및 fenced Bubble/Hockey 6경로 same-document WS 재접속. [범위·한계](https://github.com/xkdtndbrwk111-prog/hoja-minigames/blob/6b96430711c23f593184869d2e461a540ed87cf2/game-center-candidate/FRONTEND_RECONNECT_COMBINED_20261220.md) |
| stale document fence | [4122744](https://github.com/xkdtndbrwk111-prog/hoja-minigames/commit/4122744d2d9e11552bb67aa57846680322f01729) / [CI](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/50589091594), P5 별도 ba14bf7. Cooperative browser generation 검증, 기존 host credential 폐기/비동기 효과 취소 아님 |
| G3/G4/G6 합성 backend | [14239a2](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/14239a2abb4b48fc903c07fe3fc2ce9aa2a48a3a) / [5/5 CI](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50589219637). [11 source blob 인계 상세](https://github.com/xkdtndbrwk111-prog/teacher-tools/blob/14239a2abb4b48fc903c07fe3fc2ce9aa2a48a3a/tools/game-center-student-auth-candidate/BACKEND_COMBINATION_20261220.md). 실제 P5 mount 아님 |
| G2 공통 durable owner | [84d1b834](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/84d1b834d08d2d940ade7d153c32c0fdc0070e10) / [CI](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50589130790) modefence 별도 패키지, 실제 solo fixture. auth.go는 G3와 상이하므로 통째 적용 금지 |
| G5 21+봇 | [native b487d1b](https://github.com/xkdtndbrwk111-prog/hoja-minigames/commit/b487d1ba606041ac45cb906bd908a2df3a2069bd) / [CI](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/50589220171) 격리 WS; [P5 5d90107](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/5d9010734af5a2d93daec0e357a0f3d2c6014ae3) / [CI](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50589182880) test-only mixed projection. 실제 signed mixed setup/result ACK 아님 |
| reload | [3c5c8cd](https://github.com/xkdtndbrwk111-prog/hoja-minigames/commit/3c5c8cd65075315c047602ccc5c794ab4ee00cca) / [CI](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/50588915480) read-only authority + active admission 거절. [reattach 경계 문서](https://github.com/xkdtndbrwk111-prog/hoja-minigames/blob/3c5c8cd65075315c047602ccc5c794ab4ee00cca/game-center-candidate/ACTIVE_REATTACH_BOUNDARY_20261220.md), 신규 grant/결제/재시작 없이 same active seat reissue할 승인 계약 필요 |

## 4. 합류 순서(제안, 소유자 승인 후)

1. 호자보드/APK 소유자가 실제 Windows/Android/P5/game manifest를 한 조합으로 고정, 학교 정상 보안·USB 연결 관문 및 보드 신원 확인. USB/ADB/서명/실기 변경을 게임센터 담당이 별도 개발하지 않음.
2. 새 통합 후보에서 P5 소유자가 14239a2의 신규 패키지/필요 blob을 선별 이관, 기존 board/admin route를 보존하며 student route/auth 별도 검토. 84d1b834의 modefence는 stable principal 기준으로만 검토. 친구·교사 실제 allocation과 solo가 하나의 영속 소유권을 예약하고 모든 인간 terminal 영수증 확인 후 release하는 시험 필수. 네이티브 host credential의 폐기·비동기 결과와 time fence 검증. 실제 listener/authority 구현 전 시험 후보와 운영을 구분.
3. G5 실제 mixed signed allocation/result schema 협의: 21 인간+별도 서버 봇 1, 22 인간+봇0, 11대진, 부정 입장/서명/결과 거부, 정확한 인간 행만 보드·원장. 봇 난이도/규칙은 기존 승인 또는 추가 승인. test-only projection을 운영 parser에 그대로 붙이지 않음.
4. 실제 board worker는 기존 ledger+roster revision을 모두 강제하고 권위 receipt를 대조. 미확정/USB 단절 경로 재차감·재전송 금지. 후보 테스트의 합성 ledger나 PC 직접 student port로 대체 금지. 실제 TTCoins 승인 테스트 원장 및 정책/환불 수치 확인, 저장 결과와 실제 게임 재접속 구분.
5. 합의된 새 조합 SHA에 대해 게임센터 담당은 UI/PhoneClient/게임 3모드, 21/22 시험(봇 포함), 복구/결과·권위 regression을 함께 실행. 정확 핀과 실제 기기·학교 네트워크·발열·지속 부하 실측/서명/rollback/원장 결과를 [실기 준비 계획](HOJA_GAME_CENTER_FIELD_PREP_20261220.md)으로 인계. 정식 배포 또는 장기 확장은 별도 PO 승인.

**현재는 1~5 합류 미완료 및 운영 grant 0.** 개별 후보 CI PASS와 실제 교실 PASS 구분. 이 문서로 상대 담당의 브랜치/운영 코드/동결 핀을 변경하지 않았다.
