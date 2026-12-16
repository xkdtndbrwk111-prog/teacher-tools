# USB·Supabase 통합 실기 — Mac 시험 결과 (2026-12-16 13:20–13:58 KST)

수행: Claude Code(사용자 개별 위임·승인). 폰 물리 조작·실제 OFF 확인은 사용자. **결론: 실제 Supabase 전환 FAIL, USB 복귀 FAIL(계약 불일치).** 두 결함 모두 재현 조건이 결정적이라 반복 시험(G)·게임 연동(H)은 수정 전까지 의미가 없어 중단했다. 정식 배포·운영 활성화 HOLD 유지.

## 시험 대상 (동결 핀 불변)
| 항목 | 값 |
|---|---|
| Android APK | `kr.hoja.classroom.usbautorelaylab` 0.19-rc1-usb-auto-private-relay-synthetic, SHA-256 `2b1f05ec706595fc26641c88ad655ee87db4f0816b0dd6f7d29e3188fef27765` (기기 base.apk 동일). ZIP `a48b0ae4…517d`, 내부 SHA256SUMS 8/8 OK. 서명 인증서 v2 `fd65257231635cadd68a73187e45258ab2f946107a8e4ba75266b1e451ae231c` (APK Signing Block 직접 파싱으로 독립 확인) |
| 소스 | Android `bac09e4ca07a19e064dd8b0ad2ce25b5db732358` · P5 `cb746f1a124ded826356b69c49fccf88d999d955` · Game `6e34cc8b7b66d7ccac8f2731b22993daf4123386` · Board 통신 모듈 `e60c2a67b48a03639735618de8841da9a81c43e7` |
| 보드 대체 | 시험 전용 [claude/usb-relay-mac-standin-20261216](https://github.com/xkdtndbrwk111-prog/teacher-tools/tree/claude/usb-relay-mac-standin-20261216) `7ed03d4`: e60c2a6의 **변경 없는** native 전환 코드(automaticCoordinator/Manager/minimalHandoff/approvedUSBObserver/privateRealtimeExchange/minimalClient)를 그대로 쓰고, Mac 전용(`-tags macstandin`)으로 ADB 서버 소유 확인(lsof), DPAPI 대신 0600 파일, 제어 소켓, 계수·고장 주입만 추가. 운영·동결 소스 미변경. |
| 기기 | S25 SM-S931N (R3CYA04D3LK, Android 17), Wi-Fi 192.168.0.x. Mac ADB 37.0.3 (Google 서명, 실행 중 서버는 Codex 작업 폴더 사본이나 SHA-256 `a1c4253c…9de3` 동일) |
| Supabase | HOJA-Classroom-Relay `yrmxjqlnaqcjprmyfmio` (시험 전용, 시작 시 사용자 0·membership 0, 시험 정책 3개만). 합성 계정 3개(board/p5/outsider), Auth JWT 만료 1200초로 임시 변경(사용자). |

## 결과
| 단계 | 판정 | 근거 |
|---|---|---|
| A 환경·기존 앱 보호 | PASS | 기존 앱 5개(usbautolab/poolpilot22/usbownerlab/usbadmin3/usblab.toggle) 버전·설치 시각 시험 전후 동일. 신규 패키지 별도 설치, 서명 충돌 없음 |
| B USB 회귀 | PASS(간략) | 디버깅 OFF·분리 → ARMED → 연결 → 자동 ON → 보드 activate(epoch 1) → 앱 `ACTIVE / NONE`, 실제 `adb_enabled=1`, 같은 boot·class. HOME 10초 유지 PASS. **화면 꺼짐은 이번 실행에서 미확인**(KEYCODE_SLEEP 후 wakefulness Awake; 오전 Mac 실기 06번 PASS로 대체하지 않음) |
| C Supabase 준비 | PASS | 사용자 승인 범위. hosted probe `private`: outsider·다른 Auth 세션·다른 topic·익명 join 모두 서버 거부, 승인된 두 peer 암호화 양방향 PASS. 인증 파일은 앱 가져오기로 저장(P5 boot 일치·만료 18분 표시), 전송만 **사용자 승인으로 adb push** 후 원본 즉시 삭제(앱 버튼) |
| D USB 안정 | PASS | 13:40:54–13:42:56(약 122초) 인증 USB 유지, 퍼즐버블 2인 방 개설 committed, **신규 relay 연결·메시지 0건**(보드 계수기 전부 0) |
| E Supabase 전환 | **FAIL** | 아래 결함 1 |
| F USB 복귀 | **FAIL** | 복귀 자체는 2.0초에 성공했으나 앱이 즉시 `AUTH_REJECTED`로 OFF — 결함 2. 재ARM 차단 — 결함 3 |
| G 반복 장애 G01–G12 | NOT TESTED | E·F 결정적 실패로 중단. G08/G09용 도구(`stale-usb`/`stale-cloud`/`wrong-boot`)는 준비됨 |
| H 실제 게임 연동 | NOT TESTED | 같은 이유. 합성 클라이언트·물리 학생 기기 모두 미실시 |
| I 정리 | PASS(일부 HOLD) | 아래 |

### 측정
- USB 단절 감지: 마지막 USB 200 이후 **2.05초**(13:42:56.6), 두 번째 2.0초.
- Supabase 활성화: **실패**. 보드는 ready 확인 3회(각 5초, no peer) 후 16초 만에 `waiting-usb`로 잠금(설계대로 반복 재시도·재전송 없음).
- 교사 제어 복구: 없음(클라우드 경로 미성립).
- Supabase → USB 복귀: 보드 기준 첫 관찰 13:50:36.5 → 두 번째 일치 관찰 후 activate, **13:50:38.6 USB 복귀(epoch 2, controlReady, 같은 boot, revision 5, 미확정 명령 0)**. 1.9초 뒤 앱 OFF.
- 반복 전환 성공: 0회.
- 클라우드 계수(보드 측, 전체): websocket 6개, 앱 요청 6건 모두 실패, 봉인 페이로드 송신 660B·수신 0B, WS 프레임 송신 12개 9,030B·수신 12개 1,926B(join/ACK 포함). USB 안정 구간 0건. Supabase edge 로그: 같은 시각 보드 Go 클라이언트 접속만 있고 **폰 P5 접속 0건**.
- P5 대기 상태(앱 화면): 분리 보고 4→7번, 수신기 켜짐 18→33회, 꺼짐 0회, **실패 24→45회**, 클라우드 fence 아니오.
- 학생 경기 중단: 해당 없음(방 reserved, 학생 미접속). 중복 명령·결과 유실: 없음(보드 intent 0, 재전송 0, pending 0).
- Android 자동 OFF: 분리 후 실제 OFF(사용자 설정 화면 확인). AUTH_REJECTED 후에도 OFF. 재활성화는 매번 새 로컬 승인 필요(설계대로).

## 결함 및 재현 조건
1. **P5 private-realtime 수신기가 폰에서 Supabase에 접속하지 못함 (E FAIL, 원인 유력)**
   - 재현: bac09e4 APK, 유효한 p5-session.json 가져오기(boot 일치), USB 분리 → P5 `usb-link lost` 수신 → 수신기 start/실패 반복, Supabase에 폰 접속 0건.
   - 원인 후보(확실도 높음): P5가 `GOOS=android CGO_ENABLED=0`으로 빌드됨(workflow usb-auto-private-relay.yml 37행). Go `net/conf.go`는 Android에서 "DNS requests don't work on Android, so prefer the cgo resolver"(Issue #10714)이며 cgo가 없으면 순수 Go resolver가 `/etc/resolv.conf`를 찾고, 없으면 `127.0.0.1:53`/`[::1]:53`로 질의. **실제 S25에 `/etc/resolv.conf` 없음 확인.** 따라서 `*.supabase.co` 이름 해석 실패 가능성이 높음.
   - 미확정: P5가 실패 원인을 로그로 남기지 않아 DNS/TLS/파일 검증 중 어느 단계인지는 기기에서 직접 증명하지 못함. 실패 사유 계수(dns/tls/join/파일)를 상태 API에 추가 권장.
   - 수정 방향(GPT 판단): cgo 빌드(NDK), 또는 앱이 Android `ConnectivityManager`의 DNS 서버/해석 결과를 P5에 전달해 `net.Resolver`/Dialer로 사용, 또는 앱이 resolv 정보를 제공. 수정 후 실제 기기에서 수신기 join을 먼저 단독 확인.
2. **USB 복귀 시 Android `AUTH_REJECTED` (F FAIL, 코드로 확정된 계약 불일치)**
   - 재현: 보드가 supabase/waiting-usb handoff 상태에서 USB 재연결 → native coordinator가 기존 fence(epoch 1)로 transport/state 2회 관찰(46eb062 규칙) 후 `transport/activate`로 epoch 2 → 앱 `P5EvidenceReceiver`가 같은 attempt 안에서 epoch 변경을 보고 `core.boardRejected` → `AUTH_REJECTED` → OFF.
   - 근거: `P5EvidenceReceiver.java` 77행 `if(epoch!=0 && epoch!=e){close();core.boardRejected(...)}`. 첫 연결(시작 직후 즉시 activate)은 통과, 복귀만 항상 실패.
   - 수정 방향: 앱이 같은 boot·board·class에서 **증가하는 단일 epoch 1회 전환**(특히 보드 return activation)을 허용하거나, 보드가 관찰 요청에 증거를 남기지 않는 방식 등 두 쪽 계약을 하나로 맞춰야 함(GPT·PO 결정). 보안상 epoch 감소·여러 번 변경·다른 boot는 계속 거부.
3. **자동 OFF 후 재ARM이 `ADB 기능 보고 해제 대기` → `시작 불가 · EXPIRED`**
   - 재현: ACTIVE 중 케이블 분리 → 자동 OFF → 케이블 분리 상태 유지 → `USB 자동 제어 1회 시험`. sticky `USB_STATE`의 `adb=true`가 분리 상태에서 갱신되지 않아 10초 분리 게이트 만료. 케이블을 디버깅 OFF 상태로 잠시 꽂았다 빼면 해소.
   - 안전 문제는 아님(차단 방향). 교사 절차가 막히므로 안내 문구 또는 게이트 판정 보완 필요.
4. 시험 도구 결함(수정함): `prepare_auth.py`가 TTL 정확히 1200초면 항상 거부(`now`를 로그인 전에 잡아 exp=now+1200+δ). 시험 브랜치 7ed03d4에서 60초 오차 허용. Android 가져오기·broker는 이후 시점이라 영향 없음.
5. 관찰: P5 실행 중 `192.168.0.195:28862–28866` Wi-Fi 리슨과 별도로 `127.0.0.1:28866` USB 리슨. 같은 번호 28866이 Wi-Fi 쪽(게임/학생 포트로 추정)에도 열려 있음 — 의도된 포트 배치인지 GPT 확인 권장.
6. 운영 메모: 첫 두 번의 ARM 실패는 진행자(Claude) 안내 오류(ARMED 전 케이블 연결)로 인한 분리 게이트 만료이며 제품 결함 아님.

## 정리 상태
- 시험 서버 종료(P5·게임 프로세스 0, 28862–28866·28780 리슨 0), 앱 인증 파일 0 덮어쓰기 후 삭제, 폰 Download 사본 삭제, Mac 사본 삭제, 보드 인증 파일·dual 프로필·토큰 폴더 삭제.
- 시험 앱 `WRITE_SECURE_SETTINGS` 회수, ADB 포워딩 0, 기기 UI dump 삭제, USB 디버깅 OFF(`adb_enabled 0` 적용, 기기 목록 사라짐 확인; 설정 화면 육안 확인은 사용자).
- 시험 앱 설치 유지(복구 기록 `OFF_PENDING / AUTH_REJECTED` 유지 — 다음 사용 전 복구 정리 필요).
- Supabase: membership 2행은 13:52 만료(권한 없음), **삭제는 승인 창 거절로 미실행(HOLD)**. 합성 계정 3개는 재시험용으로 유지(사용자 결정). JWT 만료 1200초 → 원래 값 복원은 사용자 몫(미확인). 운영 DB·전역 정책·RLS·공개 채널 설정 변경 없음.
- Mac 기록 `~/hoja-usb-relay-mac-20261216`(이 Mac에만 있음, 비밀값 없음): events JSONL, run1.out, probe-private.log, 앱 전후 목록, 키트.

## 다음 작업 (GPT APK/USB)
1. 결함 1 수정 후보(P5 Android DNS) + 실패 사유 계수 → 실제 기기에서 수신기 단독 join 확인.
2. 결함 2 계약 결정(복귀 epoch 1회 증가 허용 범위) → Android/board 양쪽 반영.
3. 결함 3 안내/게이트 보완.
4. 수정판으로 E→F→G01(5회)→G05/G06/G07/G08/G09 순서 재시험. 이 Mac 도구는 그대로 재사용 가능(새 토큰·새 프로필 필요).
