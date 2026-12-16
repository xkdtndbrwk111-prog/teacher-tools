# USB·Supabase 실제 경기 중 전환 — Mac 실기 결과 (2026-12-16 20:03–20:45 KST)

수행: Claude Code(사용자 개별 위임·승인 ①~⑤). 폰 물리 조작(케이블·디버깅 토글·ARM 버튼·잠금 해제·비밀번호 입력)은 사용자. 지시서: [HOJA_USB_RELAY_LIVE_GAME_RUN_20261216.md](HOJA_USB_RELAY_LIVE_GAME_RUN_20261216.md). 이전 결과: [HOJA_USB_RELAY_MAC_RETEST_RESULT_20261216.md](HOJA_USB_RELAY_MAC_RETEST_RESULT_20261216.md).

**결론: 에어하키 2인 90초 경기 중 분리→Supabase→USB 복귀가 경기 도중에 모두 일어났고 경기는 끊김 없이 정상 종료(PASS). 퍼즐버블은 경기 중 분리→Supabase 후 클라우드 구간에서 경기가 끝나고 결과 단계에서 USB 복귀("relay 중 종료" 사례, PASS). G05 엄밀판(명령 committed 직후 응답만 유실) PASS. 16KB 경고 없음·상한 후 상태 표시 정상(둘 다 개선 확인). 경기 결과의 영구 저장(원장/보드 ACK)은 도구에 관찰 경로가 없어 NOT TESTED.** 정식 배포·운영 활성화는 계속 HOLD.

## 시험 대상
| 항목 | 값 |
|---|---|
| Android APK | `kr.hoja.classroom.usbautorelay16klab` 0.19-rc1-usb-auto-private-relay-16k-synthetic (vc 24). [CI 49736812606](https://github.com/xkdtndbrwk111-prog/HOJA-CLASSROOM-ANDROID/actions/runs/49736812606) success(head 89fe3ad). ZIP `b9f4fd49…80d1`, CRC OK, SHA256SUMS 9/9. APK `75891f97…4391` = 기기 base.apk. v2 서명 인증서 `6896fd1c…d327`(APK Signing Block 직접 파싱으로 독립 확인, CI debug 키) |
| 소스 핀 | Android `89fe3ad56df28950c7ab3364c55a439e9f6e2653` · P5 `1667e5c61692c2a95660c470569e022ab84eff0f` · Game `6e34cc8b7b66d7ccac8f2731b22993daf4123386` (ZIP COMMIT 파일 일치) |
| 16KB 정렬 | 독립 ELF 파싱: libhoja_p5.so PT_LOAD 0x4000 ×4, libhoja_game/server.so 0x10000 ×4. `extractNativeLibs=true`(라이브러리 deflate 저장 → zip 오프셋 정렬은 해당 없음) |
| Mac 키트 | [CI 49738309380](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49738309380) success(head a34dff1). ZIP `014a1435…9db`, SHA256SUMS 4/4. mac-dual-standin `af8822dd…7c90`(Mach-O arm64), students.mjs `5f28dca0…1474`. Playwright 1.51.1(`--ignore-scripts`) + 시스템 Chrome, 사전 점검 PASS(토큰 발급 전) |
| 보드 도구 수정 | **키트 결함 발견·현장 수정(아래 결함 1)**: a34dff1 + 1줄(`invite` 파일명). 재빌드 `mac-dual-standin-fix` `go1.27.5 -tags macstandin`. 보드 코어·P5·게임 런타임 변경 없음 |
| 학생 실행기 | students.mjs 그대로(하키, 버블 1회차). 버블 2회차는 입력 간격만 800→4000 ms(`students-slow.mjs`, 환경변수 하나 추가) — 점수·상태 조작 없음, 실제 마우스 클릭 |
| 기기 | S25 SM-S931N (R3CYA04D3LK, Android 17, page size 4096). Mac 192.168.1.52 / 폰 192.168.1.50 같은 Wi-Fi. ADB 서버 = 이전과 같은 사본(`a1c4253c…9de3`) |
| Supabase | HOJA-Classroom-Relay `yrmxjqlnaqcjprmyfmio`. 기존 합성 계정 3개, 새 Auth 세션 1회(20:19:17 발급, **JWT TTL 1200초 그대로**). membership 2행(board/p5), expires_at = JWT exp 20:39:17 |

## 결과
| 단계 | 판정 | 근거 |
|---|---|---|
| ZIP·APK 해시·서명·소스 핀 | PASS | 위 표 |
| 1. 설치·16KB 경고 | **PASS(경고 없음)** | 별도 패키지 설치, 기존 앱 7개 lastUpdateTime 전후 동일. 앱 실행(잠금 해제 상태 재실행 포함)·교실 서버 시작(P5·게임 프로세스 기동) 어디서도 16KB 호환 대화상자 없음, logcat에도 정렬 경고 없음. 단 S25는 4KB 기기라 **16KB 런타임은 NOT TESTED** |
| 2. 키트·학생 브라우저 사전 검증 | PASS(결함 1건 수정) | 사전 점검 PASS. `ctl invite`가 `saved:true`를 반환하지만 파일이 생기지 않음 → 결함 1 수정 후 정상 |
| 3. USB 자동 ON·ACTIVE 회귀 | PASS | ARM→연결→자동 ON→epoch 1(20:22:23), 고친 도구로 재ARM epoch 2(20:24:12). 앱 `ACTIVE / NONE` |
| 4. 실제 Supabase 접속 | PASS | 분리마다 감지 1.93–1.96초, 감지→supabase 3.5–8.3초. 성공 봉인 요청 34건 중앙값 787 ms·최대 1,560 ms. 첫 요청 noPeer 실패 3회(P5 수신기 join 전, 이전과 같은 패턴) |
| 5. 퍼즐버블 2인 120초 경기 중 전환 | **PASS(relay 중 종료 사례)** | 아래 H1. 1회차는 분리 전 경기 종료(무효, 원인 기록) |
| 6. 에어하키 2인 90초 경기 중 전환·복귀 | **PASS** | 아래 H2 |
| 7. 경기 종료·결과 저장 | 부분: 종료 PASS / 영구 저장 **NOT TESTED** | 두 학생 화면 최종 판정(하키 3:0 승리!/패배), 보드 refresh `roomPhase:"results"`, 결과 뒤 revision 1회 증가 외 추가 변화 없음. 원장·보드 결과 ACK·중복 저장 여부를 볼 수 있는 도구 경로 없음(제품 프로토콜 변경하지 않음) |
| 8. G05 committed 응답 유실 | **PASS** | 아래 G05 |
| 9. 5분 상한 후 서버 상태 표시 | **PASS(개선 확인)** | 상한 20:36:52 자동 OFF → 보드 supabase(epoch 9, 토큰 유효). 「USB·클라우드 대기 상태」가 정상 표시: "폰이 본 USB: 분리됨 / P5가 받은 USB: 분리됨(보고 12번) / 클라우드 수신기: 꺼짐 · 보드 경로 클라우드: 예 / 켜짐 6회 · 꺼짐 5회 · 실패 17회 / 최근 실패 단계: 세션 파일 또는 인증 설정 / 세션 파일: 있음 · 토큰 만료됨(새 파일 필요)". 이전의 "서버가 아직 준비되지 않았습니다" 없음 |
| 정상 USB 구간 신규 클라우드 통신 | **PASS(0건)** | USB 구간 4개(20:24:12–20:25:54, 20:28:20–20:28:56, 20:29:42–20:31:12, 20:31:54–20:36:48) 모두 relay_exchange 0건 |
| 옛 경로 / 중복 명령 / BUG 이벤트 | PASS | BUG 이벤트 0, 미확정 명령·pending 0(G05 중 일시 intent 1 → committed 증명 후 해제) |
| 10. 정리 | PASS(일부 HOLD) | 아래 |

### H2 에어하키 (방 …3f22bb, P5 boot …8fca21, 90,000 ms)
| 시각 | 사건 |
|---|---|
| 20:28:20.8 | USB 복귀 상태(epoch 4)에서 open→setup→invite, 학생 2명 입장(HOJA/SUMAKSAE), board `ready`·`start` committed |
| 20:28:39.5 | 두 학생 `playing`(live) |
| 20:28:56.7 | 실제 케이블 분리 감지(마지막 USB 성공 후 1.95 s) |
| 20:29:04.5 | **supabase 모드 epoch 5**(감지 후 7.8 s), phase `started`, 같은 방, canCommand false(경기 중 명령 없음) |
| 20:29:04–39 | 클라우드 read-only refresh 5회 모두 같은 방·revision 16, 미확정 0 |
| 20:29:15 / 20:29:35 | 클라우드 구간 중 득점 1:0 → 2:0 (학생 화면 data-scores) |
| 20:29:40.8 | 새 ARM 후 재연결 USB 인증, **20:29:42.8 USB 복귀 epoch 6** (클라우드 체류 38.3 s), roomPhase `playing` |
| 20:30:35.5 | 자연 종료 3:0, seat1 "승리!", seat2 "패배", 보드 roomPhase `results` |
- 학생 측: 입력 773/758건 **전부 accepted**, rejected·inputErrors·errors 0, **reconnects 0**, connects 1, hidden 0. 화면 갱신 3,474회, view gap p50 32.2 / p95 115.9 / max 1,193 ms. 입력 ACK RTT p50 9.5–9.9 / p95 107 / max 624 ms. (학생 Wi-Fi 지표이며 보드 제어 지연과 별개)
- 같은 room·같은 boot 유지, 추가 참가자 없음, 재시작 없음.

### H1 퍼즐버블 (120,000 ms)
- 1회차(방 …a67cd7): 20:24:39 시작 → **16초 만에 자연 종료**(학생 실행기가 0.8초마다 같은 두 지점에 발사 → 판이 차서 종료, 입력 20/20 accepted). 분리(20:25:54)는 종료 뒤라 경기 중 전환으로 인정하지 않음. 그 뒤 supabase epoch 3(감지→8.0 s, phase `complete`), 복귀 epoch 4(20:28:20, roomPhase `results`)는 정상.
- 2회차(방 …b5bedc, 입력 간격 4 s): 20:30:59 시작 → **20:31:12.7 분리(경기 중)** → **20:31:20.5 supabase epoch 7**(감지→7.8 s, phase `started`) → 20:31:35 클라우드 구간에서 자연 종료(두 학생 `finished`, 입력 9/9 accepted, reconnects 0, connection 계속 connected) → 클라우드 refresh phase `complete`(rev 24→27) → 20:31:54.8 USB 복귀 epoch 8, roomPhase `results`. **"relay 중 종료" 사례로 PASS.** 버블의 "경기 도중 USB 복귀"는 경기 길이(입력 방식상 30–40 초) 때문에 NOT TESTED.

### G05 committed 응답 유실 (별도 방 …51632d)
- USB에서 방 개설(reserved) → 5분 상한으로 실제 OFF → 20:36:52 supabase epoch 9, refresh: `canCommand:true, next:setup`.
- `fault off` 후 `action-drop-committed setup` → **이벤트 `fault_drop_committed_reply` 정확히 1회**(20:36:54.98, 인증된 committed 응답만 폐기), 명령 호출 오류 반환, 상태 `unresolved:true`, `intent:true`(영구 intent 유지), 다른 명령 없음.
- 이어서 refresh(읽기 전용): 상태 조회 110 B + **원래 명령 ID의 receipt 조회 175 B**(코드 확인: `receipt(intent.id)`, 새 ID·재전송 없음) → receipt `committed`, phase reserved→prepared, next `ready`, revision 28→30, intent 해제(`intent:false`).
- 같은 `action setup` 재시도 → "minimal action not offered"로 **전송 전 거부(중복 0)**. 같은 방 유지, pending 0.

## 결함·관찰
1. **[키트 결함, 현장 수정] `ctl invite` 초대 파일 미생성**: `short()`가 "…"(UTF-8 3바이트)+6자를 반환하는데 `short(...)[1:]`로 1바이트만 잘라 파일명이 깨진 UTF-8이 됨 → macOS가 생성 거부, 오류는 무시되고 `saved:true` 반환. 수정: `strings.TrimPrefix(short(r.lastRoom),"…")`. 저장 실패 시 오류를 반환하도록 하는 것도 권장(GPT 반영 필요, 이번엔 1줄만 고침). 이 때문에 첫 ARM 세션(epoch 1)은 방 개설만 하고 정상 종료.
2. **[학생 실행기] 퍼즐버블 입력 간격**: 0.8 s 고정 발사는 16초 안에 게임을 끝냄. 경기 중 전환 시험에는 간격 옵션(이번엔 4 s)이 필요. 4 s에서도 약 36초에 종료 — 버블 "경기 도중 복귀" 시험에는 조준을 바꾸는 입력이나 사람이 조작하는 브라우저가 필요.
3. **[개선 확인] 16KB 경고**: 이 APK에서 실행·서버 시작 모두 경고 없음(이전 8b5dd8c5에서는 매 실행 경고). 실제 16KB 기기 런타임은 미시험.
4. **[개선 확인] 상한 후 상태 표시**: 상한 종료 후에도 대기 상태 화면이 USB/P5/수신기/보드 경로/토큰 만료를 정상 표시.
5. **[관찰] 상한 종료 = 분리**: 이번에도 5분 상한이 보드에는 분리로 보임(토큰 유효 → supabase 전환). 이전과 동일, 설계상 fail-safe.
6. **[운영] 화면 잠금**: 폰 자동 화면 꺼짐으로 두 번 진행이 멈춤(사용자 잠금 해제). 시험 중 화면 꺼짐 시간 연장 권장.
7. **[보고] 연결 코드 노출**: 페어링 화면을 읽을 때 1회용 연결 코드(120초 만료, 즉시 사용)가 Claude 로컬 도구 출력에 한 번 표시됨. 파일·로그에는 기록 안 함.

## 정리 상태
- 보드 도구 2회 모두 `quit`로 정상 종료(소유 포워딩 해제). Mac: auth1 폴더 전체(probe·membership SQL·토큰 파일) `rm -P`, 프로필의 board/dual/intent/transition·초대 URL 3개 `rm -P`, 폰 p5-session Mac 사본 즉시 삭제. 로그(events JSONL, run/students/cloud 출력)는 토큰·URL·키 없음 확인 후 보관.
- 폰: 앱 인증 파일 0 덮어쓰기 후 삭제, 시험 서버 종료(libhoja 프로세스 0, 28780/28862–28866 리슨 0), Download 사본 0(가져오기 때 원본 삭제), ADB 포워딩 0, UI dump 삭제, **WRITE_SECURE_SETTINGS 회수**(grant 0), `adb_enabled 0` 적용 후 기기 목록에서 사라짐 확인.
- 시험 앱 `usbautorelay16klab` 설치 유지. 기존 앱(usbautorelayfixlab, usbautorelaylab, usbadmin3, usbautolab, poolpilot22, usbownerlab, usblab.toggle) 변경 없음.
- Supabase: 이번 membership 2행(20:39:17 만료) 포함 만료 행 **삭제 안 함(HOLD)**. 합성 계정 3개 유지. JWT TTL 1200초 → 원래 값 복원은 사용자 몫(미확인). 운영 DB·정책·RLS 변경 없음.
- Mac 기록 `~/hoja-usb-live-game-20261216`(이 Mac에만): run1/run2.out, p1/events-*.jsonl, *-students.jsonl, *-runner.out, *-cloud.out, g05.out, shots/, 수정 바이너리, 키트·APK.

## 다음 작업 (GPT APK/USB)
1. 키트 결함 1 반영(초대 파일명 + 저장 실패 시 오류 반환) 후 CI.
2. 학생 실행기에 입력 간격·조준 변화 옵션 → 퍼즐버블 "경기 도중 USB 복귀" 재시험.
3. 결과 영구 저장·보드 결과 ACK·중복 저장 여부를 읽을 수 있는 읽기 전용 경로(상태 화면 또는 보드 도구 조회) 마련 후 7번 재판정.
4. 실제 16KB 기기/에뮬레이터 런타임 확인.
5. 만료 membership 정리·JWT TTL 복원(사용자 승인).
