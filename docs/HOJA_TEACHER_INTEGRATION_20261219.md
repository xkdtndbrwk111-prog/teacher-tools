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
