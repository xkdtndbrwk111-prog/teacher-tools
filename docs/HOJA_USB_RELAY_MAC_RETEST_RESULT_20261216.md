# USB·Supabase 수정판 재시험 — Mac 실기 결과 (2026-12-16 14:10–15:34 KST)

수행: Claude Code(사용자 개별 위임·승인). 폰 물리 조작(케이블·디버깅 토글·ARM 버튼)과 실제 OFF 확인은 사용자. 지시서: [HOJA_USB_RELAY_MAC_RETEST_20261216.md](HOJA_USB_RELAY_MAC_RETEST_20261216.md). 이전 FAIL 보고: [HOJA_USB_RELAY_MAC_RUN_20261216.md](HOJA_USB_RELAY_MAC_RUN_20261216.md).

**결론: 이전 결함 3건 모두 실기에서 해소 확인.** 실제 Supabase 전환(E)·USB 복귀 후 60초 이상 ACTIVE(F)·반복 전환 5회(G01) PASS. 실제 게임 2인 경기 중 전환(H)은 미시험(사용자 결정으로 정리). 정식 배포·운영 활성화는 계속 HOLD.

## 시험 대상
| 항목 | 값 |
|---|---|
| Android APK | `kr.hoja.classroom.usbautorelayfixlab` 0.19-rc1-usb-auto-private-relay-fix-synthetic (vc 24). APK SHA-256 `8b5dd8c55e09c036608718d820b9b6c8f8be98e2684d763cc5977b008a142c5e` = 기기 base.apk. ZIP `cad20b86…30d7`, CRC OK, SHA256SUMS 8/8 OK. v2 서명 인증서 `a6d95af9731788654f44b733de81456ac981f82abe21a865ecaf13eb94b23ae6`(APK Signing Block 직접 파싱으로 독립 확인, CI debug 키) |
| 소스 핀 | Android `3edfcece0d649da2c0dc7155c5d28d9a38d6ca2d` · P5 `1667e5c61692c2a95660c470569e022ab84eff0f` · Game `6e34cc8b7b66d7ccac8f2731b22993daf4123386` (ZIP 내부 COMMIT 파일 일치) |
| 네이티브 | libhoja_p5.so `5b24ab25…9ffe`(동적 링크 `/system/bin/linker64`, `_cgo_…getaddrinfo`/`res_search` 심볼 존재 = cgo DNS), libhoja_game.so `41c05357…e480` 불변, libhoja_server.so `821b1d05…492f` |
| 보드 대체 | 시험 도구 [claude/usb-relay-mac-standin-20261216](https://github.com/xkdtndbrwk111-prog/teacher-tools/tree/claude/usb-relay-mac-standin-20261216) `7ed03d4` 재사용(보드 코어 e60c2a6 불변, cb746f1→1667e5c 사이 보드 측 변경 없음 확인) |
| 기기 | S25 SM-S931N (R3CYA04D3LK, Android 17, page size 4096). Mac ADB 서버 = 이전과 동일 사본(SHA-256 `a1c4253c…9de3`) |
| Supabase | HOJA-Classroom-Relay `yrmxjqlnaqcjprmyfmio`. 기존 합성 계정 3개 재사용, 새 Auth 세션 2회 발급. **JWT TTL 1200초 그대로 확인**(iat→exp 1200). 각 회차 membership 2행, expires_at = JWT exp |

## 결과
| 단계 | 판정 | 근거 |
|---|---|---|
| APK 무결성·서명 | PASS | 위 표. 별도 패키지 설치(기존 앱 6개 버전·설치 시각 전후 동일), `WRITE_SECURE_SETTINGS`는 이 패키지 user 0에만 부여 후 회수 |
| 상태 화면 캡처 | PASS | 통합 시험 상태 화면 `screencap` 정상(FLAG_SECURE 해제 확인). 연결 코드·인증 화면은 캡처하지 않음(코드는 UI 텍스트로만 읽고 기록 안 함) |
| B USB 자동 ON·ACTIVE 회귀 | PASS | ARMED→연결→자동 ON→보드 activate(epoch 1)→앱 `ACTIVE / NONE`, `adb_enabled=1`. 14:45:30–14:46:52 **82초 ACTIVE, 신규 relay 통신 0건**. 퍼즐버블 2인 방 개설 committed |
| E0 P5 수신기 실제 join | PASS | 분리 후 보드의 봉인 요청에 P5가 응답(boot·class·room 일치, 인증 피어). Supabase edge 로그 14:47–15:15 `/realtime/v1/websocket` 49건 중 보드 소켓 41건 → **폰 P5 접속 약 8건**(이전 시험 0건). 앱 화면 실패 계수는 세션 파일 가져오기 전 6회(`session_config`)에서 끝까지 증가 없음 |
| E Supabase 전환 | **PASS** | 1회차: 마지막 USB 200 후 1.93초에 단절 감지, **감지 후 8.25초에 supabase 모드**(epoch 2, roomMatch, unresolved 없음, canCommand). 클라우드로 `refresh`·`action setup`(committed 1회) 성공. 다른 boot 봉인 요청 거부 |
| F USB 복귀 | **PASS** | 1회차: 복귀 14:50:38.9(epoch 3, 같은 boot, controlReady), 앱 **AUTH_REJECTED 없음**, 14:50:53–14:51:58 및 이후까지 ACTIVE 유지(80초+). 복귀 후 클라우드 계수 증가 0. 옛 epoch 1 USB 읽기·명령 409 거부, 이전 cloud activate 거부, 다른 boot 409 거부, 같은 방 유지 |
| G01 반복 전환 5회 | **PASS 5/5** | 아래 표. 회차마다 새 로컬 승인(ARM)·실제 분리 |
| G05/G06 불확실 응답 | PASS(부분) | 4회차 클라우드에서 응답 유실 주입: 실패 후 자동 재전송 없음, 재조회 후 명령 1회만 반영(rev 6→7), 중복 0. 단 유실이 명령 직전 상태 조회에 걸려 "명령 접수 후 응답만 유실"은 엄밀히 재현 못함 |
| G07 클라우드 차단 | PASS | 5회차 클라우드에서 차단 주입: 조회 실패, 명령 미제공(전송 안 함), 차단 해제 후 같은 방·같은 revision으로 복구 |
| G08/G09 옛 경로·다른 boot | PASS | F 단계 및 2개 보드 실행에서 `stale-usb`/`stale-cloud`/`wrong-boot` 모두 거부, BUG 이벤트 0 |
| H 실제 게임 경기 중 전환 | NOT TESTED | 합성 학생 클라이언트 2명 준비 필요, 세션 제한·토큰 시간으로 사용자 결정에 따라 정리. 방 개설·setup·ready 명령만 USB/클라우드 양쪽에서 확인 |
| 정리 | PASS(일부 HOLD) | 아래 |

### 반복 전환 측정 (보드 이벤트 로그)
| 회차 | USB 단절 감지 | 감지→Supabase | 클라우드 epoch | 클라우드 체류 | USB 복귀 epoch | 복귀 후 ACTIVE |
|---|---|---|---|---|---|---|
| 1 (E/F) | 14:47:36.9 (1.93 s) | 8.25 s | 2 | 173.9 s | 3 | 80 s+ |
| 2 | 14:53:16.9 (1.95 s) | 10.12 s | 4 | 46.0 s | 5 | 80 s+ |
| 3 | 14:56:24.9 (1.95 s) | 8.33 s | 6 | 33.8 s | 7 | 60 s+ |
| 4 | 15:04:26.1 (1.95 s) | 8.25 s | 9 | 63.8 s | 10 | 64 s+ |
| 5 | 15:08:40.1 (1.95 s) | 8.53 s | 11 | 85.6 s | 12 | 60 s+ |
(3회차 이후 보드를 새 토큰으로 재시작: epoch 7→8 USB 활성화.) 세션 상한 종료 시 추가 관찰 2건은 아래.

- 감지→Supabase 8–10초 중 약 5초는 첫 봉인 요청이 `noPeer`(P5 수신기 join 전)로 실패한 시간. 매 회차 같은 패턴.
- 클라우드 봉인 요청 성공 33건: 중앙값 893 ms, 최대 1,906 ms.
- 보드 측 누적(두 실행 합): websocket 41개, 앱 요청 43건 중 성공 34·실패 8(대부분 첫 noPeer, 주입 2건 포함), 봉인 페이로드 송신 5,202 B·수신 10,032 B, WS 프레임 송신 62,325 B·수신 35,245 B. **USB 구간 신규 클라우드 통신 0건**(복귀 직후와 다음 단절 직전 계수 동일).
- 복귀는 매번 epoch +1 한 번(앱 인접 증가 1회 허용 동작 확인). 미확정 명령·intent·pending 0, 중복 명령 0.

## 결함·관찰 (재현 조건)
1. **[해소] P5 Android DNS**: cgo 빌드로 실제 기기에서 Supabase join 성공. 실패 단계 표시는 `session_config`(인증 파일 없음/만료) 1종만 관찰; dns/connect_or_tls/upgrade/join 단계 실패는 발생하지 않아 실기 미확인.
2. **[해소] 복귀 AUTH_REJECTED**: 5회 모두 없음.
3. **[개선 확인] 자동 OFF 후 재ARM 안내**: 분리 상태에서 ARM 시 새 문구 "USB 상태가 아직 갱신되지 않음…" 표시 → 사용자가 디버깅 OFF 상태로 잠깐 연결·분리 후 재승인으로 진행(사용자 보고). 게이트 자체는 그대로라 매 회차 연결·분리 1회가 필요할 수 있음(교사 절차 부담 — UX 판단은 GPT/PO).
4. **[새 관찰] Android 16KB 페이지 호환성 경고**: 앱 실행마다 시스템 대화상자 "16KB와 호환되지 않음 — libhoja_p5.so LOAD 세그먼트 정렬 안 됨, libhoja_server/game 알 수 없는 오류". 이 기기(4KB)에서 동작 영향 없음. NDK 외부 링크로 바뀐 P5에 `-Wl,-z,max-page-size=16384` 등 정렬 필요 여부 GPT 확인 권장(16KB 기기에서는 로드 실패 가능).
5. **[새 관찰] 시험판 5분 세션 상한과 토큰 만료 겹침**: 15:01:56 ACTIVE 5분 상한으로 앱이 자동 OFF → 보드는 이를 USB 단절로 봄. 이때 보드 토큰(15:01:28 만료)이 이미 만료돼 클라우드로 가지 않고 `hold`(안전 정지). 15:15:08 두 번째 상한 때는 토큰 유효 → 보드가 supabase(epoch 13)로 전환. 둘 다 설계대로의 fail-safe이나, 상한 종료가 "분리"와 구별되지 않는 점은 기록.
6. **[새 관찰] 상한 종료 후 앱 표시**: "USB 자동 제어 시험: 종료 · 복구 기록 유지 · 수동 OFF 확인 필요". 이후 사용자가 디버깅을 수동으로 켠 뒤 「USB·클라우드 대기 상태」가 두 번 "서버가 아직 준비되지 않았습니다"를 표시(P5·게임 프로세스와 28862–28866/28780 리슨은 살아 있었음). 원인 미확인 — 상태 조회 경로 확인 권장.
7. 운영 메모: 토큰 1200초 창 안에 E/F/반복을 끝내야 해서 비밀번호 입력 직후 진행해야 함. 첫 입력은 board/outsider 이메일이 바뀌어 스크립트가 중단(자격 증명 출력 없음), 두 번째 세트는 확인 지연으로 9분만 남아 사용하지 않고 폐기(membership 미추가).

## 정리 상태
- 보드 시험 도구 2회 정상 종료(소유 포워딩 해제), Mac 보드 인증·dual 프로필·intent/transition·토큰 폴더 `rm -P` 삭제. 이벤트 JSONL만 보관(비밀값 없음 확인).
- 폰: 앱 인증 파일 0 덮어쓰기 후 삭제, 시험 서버 종료(P5·게임 프로세스 0, 28862–28866·28780 리슨 0), Download 사본 0(가져오기 때 원본 삭제), ADB 포워딩 0, `WRITE_SECURE_SETTINGS` 회수, UI dump 삭제, `adb_enabled 0` 적용 후 기기 목록에서 사라짐 확인(설정 화면 육안 확인은 사용자).
- 시험 앱 `usbautorelayfixlab` 설치 유지(복구 기록 유지 상태). 이전 `usbautorelaylab` 포함 기존 앱 변경 없음.
- Supabase: membership 6행(오전 2·이번 4) 모두 만료, **삭제 안 함(승인 없음, HOLD)**. 합성 계정 3개 유지. JWT TTL 1200초 → 원래 값 복원은 사용자 몫(미확인). 운영 DB·정책·RLS·공개 채널 설정 변경 없음.
- Mac 기록 `~/hoja-usb-relay-retest-20261216`(이 Mac에만): logs/events-*.jsonl, run2/run3.out, g05/g07.out, shots/ 상태 화면 8장, 앱 전후 목록, 키트.

## 다음 작업 (GPT APK/USB)
1. H: 합성 학생 2명으로 퍼즐버블→에어하키 경기 중 전환 실기(Mac 브라우저 클라이언트 준비 필요). 5분 상한 안에 분리하도록 계획.
2. 16KB 정렬 경고 대응 여부 결정(P5 cgo 빌드 링크 옵션).
3. 상한 종료 후 "서버가 아직 준비되지 않았습니다" 원인 확인.
4. G05 엄밀판(명령 접수 후 응답만 유실) 주입 지점 보완 후 재확인.
5. 만료 membership 정리·JWT TTL 복원(사용자 승인).
