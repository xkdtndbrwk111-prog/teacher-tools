# USB 자동 제어 실기 — Mac ADB 클라이언트 결과 (2026-12-16 KST)

수행: Claude Code(사용자 개별 위임·승인), 휴대전화 물리 조작·실제 OFF 확인은 사용자. Windows 교실 PC를 쓸 수 없어 **Mac을 시험용 ADB 클라이언트로만** 사용했다. Mac용 호자보드 개발이 아니며, Windows 보드 기능은 이 결과로 PASS 처리하지 않는다.

## 시험 대상 (동결판 그대로, 수정 없음)
- Android e3f18f3 · `kr.hoja.classroom.usbautolab` versionName 0.19-rc1-usb-auto-port-synthetic · artifact 16935929114.
  ZIP SHA-256 5ef8c10b…a2d2, 내부 SHA256SUMS 6/6 OK, APK 81a6a54b4377316439464b12ece11b327cdcac0cfbf7c5ca412ea7d9f18a4893 (설치 후 기기 내 base.apk 해시도 동일). P5 5faa8c4 / game 6e34cc8.
- 기기: S25 SM-S931N(Android 17, SDK 37), 전용 시험폰. Mac: Google 공식 platform-tools 37.0.3(서명 Team EQHXZ8M8AV), 기존 RSA 승인 사용.
- 보드 대역: 시험 전용 `tools/usb-health-test-client`, 후보 브랜치 [claude/usb-auto-mac-standin-20261216](https://github.com/xkdtndbrwk111-prog/teacher-tools/tree/claude/usb-auto-mac-standin-20261216) (11fa56c + d737907 `activate` 1회 CAS, 4c71ff7 fence boot 일치 여부 표시). pair / transport-state / transport-activate만 사용, rooms·receipt·admin·Supabase 미사용. 포워딩은 phone tcp:28866 1개만.
- 승인 범위: platform-tools 설치, 격리 시험 앱 설치, `pm grant/revoke WRITE_SECURE_SETTINGS`(시험 앱만), 28866 포워딩 1개, 디버깅 ON 동안 ADB 화면 조작, 11·13번 고장 시험(별도 승인). 기존 앱 poolpilot22/usbownerlab/usbadmin3/usblab.toggle 및 데이터 미변경.

## 결과 (RUN CARD A–G 및 지시서 01–14)
| 번호 | 항목 | 판정 | 근거 (Mac 시각) |
|---|---|---|---|
| 01 | 디버깅 OFF에서 시작 | PASS | 사용자 설정 화면 OFF 확인 후 분리·승인 |
| 02 | 명시 승인 후 자동 활성화 | PASS | 첫 승인은 새 설치 복구 기록 정리 전용(RUN CARD B 설계대로, ON 없음 10:55~11:00). 재승인 ARMED → 연결 11:00:44 ADB 열거, `adb_enabled=1` |
| 03 | Mac ADB 인증·연결 | PASS | 기존 RSA로 즉시 `device`, 재연결마다 동일 |
| 04 | P5 USB 경로 | PASS | 28866 TLS 핀 일치, pair → activate(epoch 1) → transport/state 매초 200, 앱 ACTIVE / NONE |
| 05 | 백그라운드 유지 | PASS | HOME 15초: 200 연속, set=1, pid 유지 |
| 06 | 화면 꺼짐·잠금 유지 | PASS | KEYCODE_SLEEP 25초(Dozing): 200 연속, set=1, pid 유지 |
| 07 | 케이블 물리 분리 | PASS | 11:02:40 마지막 요청 EOF, 앱 OFF_PENDING / DETACHED |
| 08 | 자동 비활성화 | PASS | 사용자 설정 화면에서 실제 OFF 확인 |
| 09 | 재연결 시 무단 활성화 없음 | PASS | 11:03:50 재연결 37초 ADB 없음, 실제 OFF 유지 |
| 10 | 재승인 후 정상 연결 | PASS | 복구 정리 → 재승인 → 11:07:08 ON → ACTIVE |
| 11 | 강제 종료·재실행 복구 저널 | PASS(한계 기록) | ACTIVE 중 `am force-stop` 11:17:58 → 프로세스 즉시 종료, **디버깅 ON 잔존**(알려진 한계, 즉시 OFF 보장 없음). 수동 OFF 11:27 → 재실행 시 「복구 기록 정리 완료」만, 재연결 후 ON 없음. 재시작 P5 boot 변경으로 이전 fence 불일치 확인, 이후 정상 재승인 ACTIVE(epoch 2) |
| 12 | 실패·인증 시간 초과 안전 종료 | PASS | 보드 인증 미전송: ON 11:12:33 → AUTH_TIMEOUT OFF 11:12:49(16초), 실제 OFF 확인. ACTIVE 중 「시험 중지」 11:09:20 → 1초 내 ADB 소멸, 실제 OFF 확인 |
| 13 | 권한 상실 복구 | PASS(한계 기록) | ACTIVE 중 시험 앱만 `pm revoke` 11:32:10 → 앱 「특수 권한 상실 · 실제 OFF 직접 확인 필요 · 복구 기록 유지」, **프로세스 종료 안 됨**(pid 유지), P5 계속 응답, 디버깅 ON 잔존(권한 없어 OFF 불가, 설계대로). 재부여 후 자동 동작 없음. 수동 OFF 후 복구 정리만, 재연결 ON 없음 |
| 14 | 종료 후 실제 OFF | PASS | 정리 후 사용자 설정 화면 OFF 확인, Mac ADB 기기 없음 |
| RUN CARD F | 분리 후 P5 유지 | PASS | 분리·복구 뒤 동일 boot, epoch 2 그대로 200(11:35:20) |

추가 통신(지시서 5): USB 상태 조회 PASS, TLS 핀 검증 PASS(틀린 핀은 요청 전 차단), 미인증 거부 PASS(틀린 토큰 403, 인증 헤더 없음 403), 반복 조회 PASS(수백 회 200), 단절/재시작 후 이전 연결 무효화 — 분리 시 앱이 새 attempt로 전환(설계)·P5 재시작 시 fence boot 불일치 확인 PASS, 서버 유지 PASS. **Supabase 전환 NOT TESTED**(승인된 시험 환경 미준비).

## 관찰·주의
- 11:08:03–05 연결 중 ADB가 약 2초 끊겼다 복귀(사용자가 개발자 옵션 화면 재진입 중). 앱은 ACTIVE 유지. 원인(설정 화면 조작/USB 재열거) 미확정 — Windows에서 재현 여부 확인 필요.
- 개발자 옵션 화면을 미리 열어 두면 ON 표시가 갱신되지 않음(실제 `adb_enabled=1`). 실제 상태는 화면 재진입 또는 readback으로 판단.
- 앱 FLAG_SECURE로 화면 캡처 불가. 연결 중 상태는 uiautomator 텍스트로 읽음(일부 시점 dump 실패). 캡처 가능한 시험 빌드는 별도 후보로만 검토(동결판 변경 금지).
- 실행표 5분 상한·90초 ARMED 창이 현장 조작에는 빠듯함.

## Windows / 후속 확인 필요 (이 결과로 대체 불가)
- 실제 Windows 호자보드 cold-start, 보드 측 activate/재인증, 드라이버 열거 시간, 2초 끊김 재현 여부.
- 충전 전용 케이블·미승인 PC, 무인 연속 재arm, 실제 Supabase 전환/복귀, 22인 실기, 배포.

## 정리 상태
시험 앱 특수 권한 회수, 시험 서버 종료(서비스 0, P5 포트 미청취), ADB 포워딩 0, Mac 시험 프로세스 0, 시험 보드 인증 파일 삭제, 기기 임시 UI dump 삭제, 실제 USB 디버깅 OFF. 시험 앱은 설치 유지(합성 페어링·복구 기록은 앱 내부에 남음). Mac 기록 ~/hoja-usb-auto-mac-20261216(이 Mac에만 있음, 비밀값 없음).
