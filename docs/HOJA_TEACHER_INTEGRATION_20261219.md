# 교사용 통합 후보 (2026-12-19) — 정식 배포 아님

PO 승인(12/19): 다섯 후보 통합, 토큰 만료·분실 자동 복구(명시 해제·회수는 복구 금지), 인터넷 장애가 USB·게임을 막지 않음, 교사 화면 기술정보 비노출. main·기존 후보 브랜치 변경 없음.

## 후보
| 구분 | 브랜치 @ 커밋 | CI |
|---|---|---|
| teacher-tools 통합 | `candidate/teacher-integration-20261219` @ **c2ce638b** (P5 코드 = **fde9e0d8**) | fde9e0d8: 50416950941 · 50416950730 · 50416950857 · 50416950810 성공. c2ce638b(키트 핀만 변경): 키트 50442866910 6/6 성공 |
| Android 통합 APK | HOJA-CLASSROOM-ANDROID `candidate/apk-teacher-integration-20261219` @ **0617d338** (P5 fde9e0d8 내장) | 50437256439 · 50437256423 성공 |

병합 순서: `windows-board-ux`(11ba5e0a) ← `relay-auto-issue`(0c2ff730) ← `p5-board-replace`(ef1932b4) ← `relay-auto-issue-p5`(81321bec) = 2b6bdd81, 이어서 `integ-relay`(07ecfbf7, 등록–발급 연결·자동 복구·오프라인 내성) ← `integ-regression`(edb2b397, 통합 회귀 30건). 코드 충돌 없음, 워크플로 트리거 목록 충돌만 수동 해결.

## 가정 실기 아티팩트
- 키트 `windows-school-kit-p4-TEST-NOT-RELEASE` (run 50442866910, artifact 17290979611): 인벤토리 brokerCommit c2ce638b, Launcher `6e7a6b9e…64f4`, Server `5d48bae9…598f`, 브로커 리소스 `84a333d0…fdd`. 내려받은 파일 해시가 인벤토리와 일치.
- APK `usb-relay-teacher-integration-TEST-NOT-RELEASE` (run 50437256423, artifact 17289210901): 패키지 `kr.hoja.classroom.usbrelayreviewlab`, apkSha256 `e7a9be25211f7d2b6c9daa7cd752d75cabb9300057208ee63a0eeeb7cbeafddc` = 키트 핀. libhoja_p5 `3a9bd6d1…e57d`, 서명 `1c250c05…3da`.
- 키트에는 adb가 들어 있지 않다. 가정 실기에서는 승인된 platform-tools 37.0.3 adb(`bae5ce98…1aee`)를 키트의 `platform-tools\`에 운영자가 둔다. **제품 결함:** 깨끗한 PC 기준 "설치 외 기술 설정 불필요"를 만족하려면 승인된 adb를 설치물에 포함해야 한다(재배포 조건 검토 필요).

## CI로 확인된 것
최초 등록(코드→폰 승인→claim→저장)과 고정 권한 부여 요청 1건, 보드 교체(A11-P01/P02, 이전 보드 거부, 결과 보존), 퍼즐버블·에어하키 각 2연속 경기와 P5·보드 재시작 후 결과 유지, USB 분리·재연결 epoch, phoneUsbAuto 상태 전달, 교사 문자열 기술용어 검사, 실행 표시 파일 정리·재시작, 중계 발급 연결·자동 복구·410 revoked 비복구·발급 서버 중단 중 USB 경기(각 호출 900ms 이내). 모두 가짜 ADB/프로세스 시험이며 실기 PASS가 아니다.

## Supabase (HOJA-Classroom-Relay)
- 스키마: `hoja_relay_issue_trial`(신규 시험), `hoja_relay_trial`(이전 수동 시험). public 테이블 0 — 게임센터·운영 채널은 이 프로젝트를 쓰지 않는다.
- `realtime.messages` 정책 4개, 모두 `authenticated` + broadcast + 토픽 `^hoja-p5-v2-[a-f0-9]{48}$` + 각 시험 스키마 membership 존재 조건. 신규 2개(`hoja_issue_*`)는 권한을 더하기만 하고 시험 토픽 밖에는 영향 없음(직접 조회 확인).
- 발급 스위치 OFF, 페어링·차단 토픽·릴레이 Auth 사용자 0. 실기 중에만 ON.
- 미확인: Auth 세션 timebox·inactivity, refresh token 재사용 간격, Realtime 설정(읽기 수단 없음 → 대시보드 확인 필요). JWT 만료 원래 값 미기록(900 시험값 유지, 임의 변경 금지).

## 실기 미검증 (PASS 아님)
실제 폰의 권한 자동 부여·USB 디버깅 자동 ON/OFF(`PoolUsbShadow` 실제 설정 조작), 실제 DPAPI 저장, 발급 ON 상태의 Auth 사용자 생성·갱신·삭제와 Realtime 허용/거부, USB→클라우드→USB 전환, 다음 날·재부팅·업데이트 후 자동 인증, 실제 보드 교체, 사전 설정 없는 PC에서의 처음부터 끝까지 흐름. 알려진 위험: 끈 직후 USB 신호 갱신 지연(10초 재시도), 한 연결 90분 상한 초과 시 재연결 필요, 양쪽 모두 세션이 없을 때 보드 해제 차단 기록 불가.

## 가정 실기 (2026-12-19, 사전 설정 없는 새 시험 루트 · 시험 앱 새 설치)
1차: 키트 c2ce638b + APK 0617d338. 2차: 키트 625e2e0f(보드 수정 82e5e778 포함) + APK ed7bf8d6. 휴대폰의 지난 시험 앱 8개는 PO 승인 후 삭제(poolpilot22 유지).

| 항목 | 결과 |
|---|---|
| APK 설치, 8자리 코드 + 휴대폰 승인 최초 등록, 권한 자동 부여, Supabase 자동 발급(보드·P5 각 1) | PASS (1·2차) |
| 등록 직후 재시작 없이 연결 | 1차 FAIL(재시작·운영자 옵션 필요) → 2차 PASS |
| 퍼즐버블 2경기 + 에어하키 2경기, 결과 저장·확인 | PASS (1차) |
| USB 분리 → 클라우드 전환(보드·P5 토큰 자동 갱신, Realtime 접속, 최소 메시지 모드) | PASS (1차, 클라우드 중 새 경기 개설은 설계상 불가) |
| USB 복귀 | PASS |
| 자동 관리 준비(새 설치) | 1차 FAIL(기록 없음=손상 취급) → 2차 PASS |
| 분리 시 디버깅 자동 OFF | PASS (2차) |
| 재연결 시 디버깅 자동 ON | 2차 조건부: 앱이 끈 직후 남은 USB 기록 때문에 '준비 중'에 머묾, 한 번 더 뽑았다 꽂아야 ON. 수정 APK cc6ba0fb(run 50455081295, 0d9c0dc6…) CI 통과·실기 미검증 |
| 보드 재시작 후 자동 복구 | PASS (2차, 추가 옵션 없음) |
| 휴대폰 재부팅 후 복구 | FAIL: ADB는 승인 상태로 15초 연결되나 보드가 재인증하지 못함(보드 재시작으로도 해소 안 됨) → 3회 후 휴대폰 자동 켜기 정지. 보드 세션 원인 분석 중 |
| 보드 교체, 업데이트 후 유지, 다음 날 인증 | NOT TESTED |

기타 결함: 키트에 adb 미포함, 새 PC는 학급이 시험 학급(field-fallback)으로 등록. 중지 시 정리: Supabase 발급 OFF, 보드·adb 종료. 시험 루트 `…4a205e28…`, `…60a0e450…` 보존. 휴대폰은 자동 켜기 정지 상태(시험 앱 'USB 연결'로 재시작).

### 3차 (2026-12-19 밤, 키트 4b8bf08b + APK cc6ba0fb, 새 시험 루트 · 앱 새 설치)
| 항목 | 결과 |
|---|---|
| 최초 등록(코드+승인), 자동 발급 | PASS |
| 등록 직후 연결 | 부분: 등록 창을 닫을 때 연결 시작, 창 문구가 "다시 시작하면 연결" → 수정 94deb222(CI 통과·실기 미검증) |
| 케이블 1회 분리·연결로 디버깅 자동 OFF/ON, Supabase 전환·USB 복귀 | PASS (stage: usb-no-device → mode-supabase → usb-auth-ok → mode-usb) |
| 휴대폰 재부팅 후 보드 복귀 | PASS (`return-p5-restarted`, mode-usb; 2차 FAIL 해소) |
| 휴대폰 재부팅 후(케이블 꽂힌 채) 디버깅 자동 ON | FAIL: '자동 관리 준비 중'에서 멈춤, 진단용으로 손으로 켬 → 수정 APK b6daa983(CI 통과·실기 미검증) |
| 보드 교체(두 번째 시험 루트) | PASS: PC '이전 보드 교체' + 휴대폰 '새 PC로 바꾸기'·승인 → 새 보드 USB 연결, 이전 보드 `usb-auth-failed`, 새 보드 재시작 후 유지. 개선: 처음 받은 일반 코드로 A11-P01 발생(교체 코드 흐름 안내 필요), 이전 PC 화면에 해제 안내 없음 |
| 업데이트 후 유지, 다음 날 인증 | NOT TESTED |

다음 실기용: 통합 7c1ad5e6(94deb222 병합 + APK b6daa983 고정), CI 4건 success(kit run 50497979971), APK 7dd44efd…. 

### 4차 (2026-12-19 밤, 키트 7c1ad5e6 + APK b6daa983, 새 시험 루트 · 앱 새 설치)
| 항목 | 결과 |
|---|---|
| 등록 즉시 연결·창 문구 | PASS (`via dialog-commit`, 승인과 같은 초에 mode-usb, 창에 "등록 완료 · 휴대폰과 연결되었습니다"). 사소: 문구 윗부분이 입력칸에 가림 |
| 업데이트 후 유지(PC) | 시험 불가: 시험 키트는 키트별 루트(`Kit identity mismatch`) — 실제 설치 프로그램 필요 |
| 휴대폰 재부팅(디버깅 ON·케이블 꽂힌 채) 후 자동 ON | FAIL: 교실 서버가 부팅 후 수 분 '준비 중', 진단 줄 "USB 자동 제어 시험: 종료 · 서버 소유권 변경 또는 중지 / RUN usb=[connected=false, configured=false, adbFunction=false] setting=0" → 수동 문구. Android 세션 분석 중 |

## 5차 실기 (2026-12-20, 집 Windows PC, 시험 APK — 학교 PC·22인 아님)
- 구성: 통합 `87d75952` (보드 `6594e9d4` = adb-key `a383068f` + USB 자동 등록 + ADB 확인 신호 + B1/B2 수정, APK `6ac9435c` 고정 apkSha256 `6d472140…`). 키트 인벤토리 33개 해시 일치. 서명 변경으로 시험 앱 삭제 후 재설치(PO 승인).
- 아침 다음 날 재시작(4차 키트 `7c1ad5e6`, 4차 등록): **FAIL** — B1 adb 서버가 남아 있으면 `PROFILE_OPEN`만 남기고 시작 실패(2회 재현), B2 USB 없이 시작하면 나중에 꽂아도 활성화 안 됨. 휴대폰 쪽은 밤새 Supabase 토큰 갱신 10분 간격·실패 0(마지막 09:02 KST). → `6594e9d4`에서 수정.
| 항목 | 결과 |
|---|---|
| USB 자동 등록(코드 없음: 보드 알림 → 등록하기 → 휴대폰 승인, 약 20초) | PASS |
| ADB 확인 신호를 실기기 수신기가 받아들임(승인 창 표시) | PASS |
| 일반 앱이 보낸 신호 거부 | 미시험 |
| 등록 직후 USB 연결·클라우드 예비 설정 | PASS |
| 케이블 뽑기 → Supabase 전환(6초) | PASS |
| 다시 꽂기 → 디버깅 자동 ON(1회) → USB 복귀(2초) | PASS |
| 다른 폴더의 승인 adb 실행 중 보드 시작(B1 수정) | PASS |
| 보드 화면 상태 표시(남은 재시작 문구, 멀티게임 칩) | FAIL(경미) → `7af2c7ca` 수정 중 |
| 12시간 미사용 후 재연결(보드 10:02 종료 → 22:08 시작, 휴대폰은 나중에 꽂음): USB 5초 내 연결, 인증 갱신 200, 뽑기 → Supabase 5초·Realtime 연결 | PASS |
| 그 직후 다시 꽂기 → 디버깅 자동 ON | FAIL — 휴대폰 "자동 끄기 준비 안 됨", 진단 "USB 자동 제어 시험: 종료 · 서버 소유권 변경 또는 중지 / RUN … setting=0". 코드 판단(Android 세션): Wi-Fi 주소 1초 흔들림으로 소유권 검사 실패 → 종료 후 재시작 없음. 3·4차 재부팅 실패와 같은 문구. 수정(소유권에서 Wi-Fi 제외·서버 실행 중 자동 재시작·앱 화면 종료 영향 확인) 진행 |
| 휴대폰 재부팅 후 자동 ON | 미시험(신호 기록 빌드로 별도) |
| 업데이트 후 설정 유지 · 학교 PC · 22인 | 미시험 |
- Supabase 시험 발급 `enabled=true` 유지(다음 날 확인 후 OFF).

### 5차 재시험 (2026-12-20 밤, 집 Windows PC, 시험 APK)
- 구성: 키트 `87d75952` + APK `c3d57d84`(브랜치 `candidate/apk-usb-rearm-20261220`, apkSha256 `411db57e…ed99`, CI 50631737172·APK 50631737169). 서명 변경으로 시험 앱 삭제 후 설치(PO 승인), 새 시험 폴더에서 재등록. 통합 브랜치에 APK 고정 `452c3e36`(CI 결과 확인 전).
| 항목 | 결과 |
|---|---|
| USB 자동 등록 재등록(약 7초) | PASS |
| 앱 화면 닫기(최근 앱에서 밀기) → 뽑기 → Supabase(9초) → 다시 꽂기 → 자동 ON·USB 복귀(2초) | PASS |
| 디버깅 ON 상태로 재부팅 → 교실 서버 시작 → 자동 ON → `return-p5-restarted` USB 복귀 | PASS (3·4차 FAIL 항목) |
| 디버깅 OFF(뽑은 상태)로 재부팅 → 교실 서버 시작 → 꽂기 → 자동 ON → USB 복귀 | PASS (3차 FAIL 항목) |
| Wi-Fi 흔들림 자체 재현 | 미시험(CI 단위 시험만) |
| Android가 앱 프로세스를 강제 종료한 경우 교실 서버 자동 재시작 | 미구현·미시험 |
- 종료 처리: Supabase 시험 발급 `enabled=false`(22:57경), 보드 정상 종료, 시험 폴더 보존.
