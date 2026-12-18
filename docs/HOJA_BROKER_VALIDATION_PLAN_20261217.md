# HOJA Windows 브로커 기능·보안 검증 시험 설계 — 2026-12-17 KST

상태: **분석·설계만. 구현 착수 전 PO 승인 대기.** 작성 Claude Code (학교 Windows 11 Education PC에서 읽기 전용 정적 분석).
기준: main `f84e41bd`(GPT 소유권 감사, 이후 main 신규 커밋 없음), Windows `e65a10f`, P5 `561c92c`, Android `c9387c4`, game `6e34cc8`.
이번 작업에서 하지 않은 것: 운영 코드·고정 핀·후보 변경, 실행 파일 빌드·실행, 학교 설치, 운영 데이터 변경, V3 설정·검역소·예외 조작, 보존 자료 수정, 외부 샘플 제출. 아래의 PASS는 모두 기존 CI 기록을 인용한 것이며, 이번에 새로 실행해서 얻은 PASS는 없다.

근거 문서: [CURRENT](CURRENT.md) · [소유권 감사](HOJA_WINDOWS_P5_OWNERSHIP_AUDIT_20261217.md) · [출시 관문](HOJA_BROKER_RELEASE_GATE_20261217.md) · [V3 검토](HOJA_BROKER_V3_FP_REVIEW_20261217.md) · [이중 경로](HOJA_DUAL_TRANSPORT_CANDIDATE.md) · [학교 실기표](HOJA_USB_SCHOOL_FIELD_20261217.md).
이하 경로 약어:
- `NB` = `tools/hockey-board-candidate/native-broker/internal/nativeboard/` (@e65a10f)
- `M76` = `tools/multigame76/`
- `HL` = `tools/hockey-board-candidate/native-launcher/`
- `P5` = `tools/serverpool-p5/` (@561c92c)

---

## 0. 요약 (결론 먼저)

1. **"Windows 브로커 e65a10f" 고정은 실제 학교 키트 구성을 다 담지 못한다.** 학교 키트 workflow `.github/workflows/usb-auto-private-relay-windows.yml`의 실제 구성은 다음과 같다.
   - 실행 파일 3개를 만든다.
     - 런처 `HOJA-Native-Launch-Lab.exe`: launcher `1e4f826` + M76 C#.
     - 버블 브로커 `hoja-board-native-candidate.exe`: **P5 저장소 `94de67d`의 `cmd/boardnative`** 소스. e65a10f가 아니다.
     - 하키/dual 브로커 `hoja-board-hockey-candidate.exe`: e65a10f.
   - 두 브로커는 런처 안에 리소스로 들어간다.
   - 하키 브로커와 같은 바이트가 느슨한 파일 `hoja-board-dual-provision.exe`로 한 번 더 배포된다. V3가 격리한 것이 이 파일이다.
   - 따라서 출처·인벤토리 관문(B1)은 **e65a10f + 94de67d + 1e4f826 + 기본 payload(manifest) + workflow 커밋** 단위로 고정해야 한다.
2. **`confirm-result-review` 불일치는 C# 한 곳의 누락이 아니다. 학교 키트 UI 계열 전체에 기능이 없다.**
   - 학교 키트(M76/하키 계열)는 JS 허용 목록, C# 허용 목록, UI 버튼, 상태 투영 네 층 모두에 이 기능이 없다.
   - Go 브로커와 P5에는 구현돼 있다.
   - 완성된 구현은 학교 키트가 아닌 `tools/dual-board-candidate/` 계열에만 있다. 네이티브 확인창, 90초 대기, 인자 검사를 갖췄다.
   - 영향: 결과 유실이나 코인 정산과는 무관하다. 대신 P5가 이 확인 기록을 **보드 자격 해지·재페어링·주소 재바인딩의 전제 조건**으로 쓴다. 그래서 학교 키트로 버블·하키 경기를 한 번이라도 마친 보드는 이 세 동작이 영구히 막힌다. 자세한 내용은 §7.1.
3. **정식 운영을 막을 설계 결함이 정적 분석으로 확인됐다.** 기능 시험 전에 GPT/PO 판단이 필요하다. 자세한 내용은 §7.2.
   - D1: 프로필이 ADB 서버 **PID**를 고정한다. 그래서 PC 재부팅이나 adb 재시작 후에는 재페어링해야 한다.
   - D3: dual 프로필이 **P5 boot**에 묶여 있다. 그래서 서버폰 앱을 재시작하면 재프로비저닝해야 한다.
   - D4: Supabase JWT가 만료되면 **USB를 포함한 브로커 전체**가 기동하지 않는다.
   - D5: dual 모드는 기동 시점에 USB가 반드시 있어야 한다.
4. **V3 대응 원칙은 유지한다.** 탐지 회피용 변형이나 A/B 비교는 하지 않는다. 다만 배포 구조를 정상적으로 개선할 후보는 있다.
   - 런타임에 `%TEMP%` 아래로 미서명 PE를 생성하는 구조를 고정 설치 경로로 바꾼다.
   - 프로비저닝 전용 느슨한 exe를 없애고 네이티브 페어링 대화상자로 일원화한다.
   - 이 두 후보는 **학교 실행 정책 적합성, 인벤토리 검증 가능성, 유지보수**를 근거로 제안한다. 탐지 여부로 효과를 판정하지 않는다. 자세한 내용은 §6.4.
5. **(2026-12-18 추가) P1 CI 재현 결과: D1·D3·D4·D5·D6·D7·D8과 결과 확인 누락 영향이 실제 시험으로 확정됐고 D16은 기각됐다.** 신규 D17(open-linked)과 R3(확인 전 새 경기 허용 → 브로커로 옛 결과 확인 불가)을 추가로 확인했다. 근거와 수정 설계(F0–F9, 의존성·병렬 작업선)는 §11–§12.

---

## 1. 브로커 전체 기능 지도

```
[교사 화면 WebView2 (127.0.0.1:17439 로컬 문서)]
   │ postMessage {kind:"hoja-native-request",id,op,args}  ← JS 허용 목록 M76/native-webview-bootstrap.js:8
   ▼
[C# 런처 HOJA-Native-Launch-Lab.exe] (.NET 4 WinForms, launcher 1e4f826 + M76/native-webview-pipe.cs)
   │  Own(): 문서 출처 고정 + NavigationStarting epoch fence, Allowed(): 명령·인자 검사, 동시 1건
   │  리소스 브로커를 %TEMP%\hoja-webview-lab-<hex>\{multigame|hockey}-native-broker\<sha>\ 로 추출·SHA 검증
   │  child stdin/stdout NDJSON (42초 응답 제한), stderr는 고정 토큰만
   ▼
[Go 브로커] cmd/boardnative/main.go  --profile <abs> [--dual-trial|--usb-only-trial|...provision...]
   ├ LockProfile (native-owner.lock 배타 핸들)            T10
   ├ DPAPI 프로필 board.dat / intent.dat / transition.dat / dual.dat|usb.dat   T02 T03
   ├ Broker.Serve → run → runLegacy / runUSBOnly / dual(usb|supabase)        T01 T09
   ├ Manager: 송신 전 영속 intent, receipt 대조, 명시 Retry/Recover           T11
   ├ approvedUSBObserver + adbSocketRunner (adb 서버 127.0.0.1:5037 smart-socket, 허용 5종) T04 T08
   │     └ adb forward tcp:0 → phone tcp:28866 (P5 fixed loopback board TLS)
   ├ Client: TLS pin(DER SHA256)+IP SAN+유효기간, redirect 거부, /board/v1/*  T05
   ├ automaticCoordinator: usb→switching→supabase→waiting-usb→returning, hold  T07
   └ minimalClient/privateRealtime: wss <ref>.supabase.co, 일회성 sealed 교환  T06
            │                                  │
            ▼                                  ▼
[서버폰 P5 561c92c] board_lan / board_fenced_usb / receipt / transport fence / result review
            │  (학생↔게임 Wi-Fi 직접, PC 미경유)
            ▼
[게임 호스트 6e34cc8] 판정 권위
[호자보드 기존 도구] TTCoins 원장·명부 정본 (runtime-src/system/coins.js, server.ps1) — 브로커는 직접 쓰지 않음
```

브로커 동작 모드(`cmd/boardnative/main.go:6-25`). 모드 플래그는 서로 배타적이고, 프로필 잠금을 먼저 잡는다.

| 모드 | 진입 | 용도 | 네트워크 |
|---|---|---|---|
| legacy(플래그 없음) | `OpenBroker` (`NB/broker.go:30`) | 기존 LAN 직접 P5 | P5 LAN TLS |
| `--dual-trial` | `OpenDualBroker` (`NB/dual_broker_windows.go:9`) | 학교 후보: USB 우선, Supabase 예비 | adb loopback, P5 TLS, Supabase wss |
| `--usb-only-trial` | `OpenUSBOnlyBroker` (`NB/usb_only_windows.go:53`) | 클라우드 없는 USB 전용 | adb loopback, P5 TLS |
| `--dual-provision(-pair)`, `--usb-only-pair` | 1회 실행 후 종료 | 페어링·프로필 생성(PowerShell 스크립트가 호출) | P5 pair API |

---

## 2. Windows 필수 기능 및 의존성 목록

| 구분 | 항목 | 근거 | 권한 | 재배포·출처 상태 |
|---|---|---|---|---|
| OS API | `crypt32` CryptProtect/UnprotectData (CurrentUser, UI_FORBIDDEN, entropy 없음) | `NB/store_windows.go:15-33` | 일반 사용자 | OS |
| OS API | `kernel32` MoveFileExW(9), OpenProcess(QUERY_LIMITED\|SYNCHRONIZE), QueryFullProcessImageNameW, WaitForSingleObject, CreateFile(share 0) | store_windows, adb_owner_windows, profile_windows | 일반 사용자, 동일 사용자 프로세스 | OS |
| OS API | `iphlpapi` GetExtendedTcpTable(LISTENER) | `NB/adb_owner_windows.go:19-56` | 일반 사용자 | OS |
| OS API | `advapi32` SDDL → 보안 서술자(p5-session.json 소유자 전용) | `NB/dual_pair_provision_windows.go` | 일반 사용자 | OS |
| 런타임 | .NET Framework 4.x, WinForms | 런처 | — | OS 구성요소. 이 PC: Release 533509(4.8.1) |
| 런타임 | WebView2 Runtime + SDK DLL 3종(Core/WinForms/Loader) | 기본 payload | — | MS 재배포 조건 확인 필요(B1). 이 PC: Runtime 159.0.4402.55 |
| 외부 프로그램 | ADB 서버(adb.exe, platform-tools) | 사용자가 따로 설치. 브로커는 실행하지 않고 소켓으로만 대화 | 일반 사용자 | **동봉 금지 유지**(SDK 약관). 이 PC: PATH에 없음 |
| 드라이버 | 폰 USB/ADB 드라이버 | OS/제조사 | 설치에 관리자 권한 필요 가능 | 자동 설치 금지 |
| 네트워크 | 127.0.0.1:5037(adb), 127.0.0.1:<ADB가 할당한 포트>(forward), 폰 P5 `:28864` TLS(논리 주소), `https://<20자>.supabase.co` wss | client.go, private_realtime_exchange.go | 아웃바운드만, 수신 포트 없음 | 프록시 미사용(`Proxy:nil`) |
| 파일 | 프로필 디렉터리(DPAPI 파일 5종 + lock + p5-session.json 평문 ACL), `%TEMP%\hoja-webview-lab-*` 브로커 추출본, `.board-*.tmp` | §T02 | 일반 사용자 | — |
| Go | 표준 라이브러리만 사용(go.mod require 0), go1.23.12, CGO_ENABLED=1 | V3 검토 문서 | — | BSD. 고지 파일 필요 여부 B1 |
| C# 소스 | launcher 1e4f826 `tools/webview-lab/*.cs`, M76 pipe/dialog/embedded, HL 패치 | workflow | — | 저장소 라이선스 파일 없음(B1 기록) |

관리자 권한, 서비스, 레지스트리 쓰기, 시작프로그램 등록, 설치 프로그램은 **사용하지 않는다**(정적 확인). 자기 복제나 지속성 코드도 없다.

---

## 3. 기존 시험의 검증 범위

인용 근거: CI [49991691975](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49991691975) (workflow `board-functional-regression.yml` @7fee7fa, 고정 e65a10f, P5 561c92c).

| job | 실제 실행 내용 | 결과(기록) |
|---|---|---|
| native (windows-2025) | `native-broker`의 `go test -count=1 -v ./...`, `go vet` | 상위 63 PASS / 4 SKIP |
| native (ubuntu-24.04) | 같은 테스트 + `go test -race` | 54 PASS / 4 SKIP, race·vet PASS |
| board-adapter | `node --test hockey-board.test.cjs hockey-native-adapter.test.cjs` (8+5) | 13/13 |
| pinned-process-integration | P5 561c92c를 `-tags windowsfieldpair`로 빌드한 뒤 `TestPinnedP5ProcessUSB`와 `TestPinnedP5ProcessUSBOnly`를 race로 실행 | 2/2 |

Windows가 Ubuntu보다 9개 많은 것은 `//go:build windows` 테스트 파일 6개 때문이다: profile, store, adb_owner, usb_only_windows, endpoint_rebind_windows, dual_pair_provision_windows.

이전 증거 중 재사용할 수 있는 것:
- CI 49922289438: 학교 키트 빌드, 런처 smoke, 원본 units에서 P5 프로세스 2/2.
- CI 49947340677: 동일 소스 2회 재현 빌드에서 SHA 일치.
- CI 49982130425: 파일 신뢰 검사 도구 6/6.

**기존 CI가 다루지 않는 것(중요):**
- **실제 학교 키트가 쓰는 UI JS가 7fee7fa 회귀에 포함되지 않았다.** 해당 파일: `M76/native-webview-bootstrap.js`, `native-room-adapter.js`, `room-workspace.js`, `HL/../dual-minimal-ui.test.cjs`. 13/13은 하키 보드 JS만 다룬다.
- C# 쪽 전체: `Allowed()`, `Own()`/epoch fence, 리소스 추출·SHA 검증, stdin 파이프 왕복. csc 컴파일은 49922289438 smoke에서만 했다.
- 끝까지 실행되지 않은 opt-in 테스트:
  - `TestPinnedP5SealedPeer`(`HOJA_SEALED_P5_TEST_BIN`)
  - `TestHostedPrivateRelayOptIn`(`HOJA_RELAY_PROBE_*`): Windows와 GITHUB_ACTIONS에서는 의도적으로 실패하므로 CI에서는 실행할 수 없다.
- 실제 adb.exe 프로토콜·버전(가짜 서버만 썼다), 물리 폰, RSA, 실제 Supabase, 실제 DPAPI 사용자 전환이나 프로필 초기화.
- 버블 브로커(P5 94de67d `cmd/boardnative`)는 학교 키트에 포함돼 있지만 7fee7fa 회귀 대상이 아니다.

---

## 4. 미검증 기능 목록

| # | 항목 | 관련 T | 비고 |
|---|---|---|---|
| U1 | 물리 USB: 실제 adb.exe와 폰, RSA 승인, 단절·재연결, 오프라인 흔들림, 장치 2대 | T04 T07 | B3 |
| U2 | PC 재부팅이나 adb 서버 재시작 뒤 프로필 재사용(현재 설계상 실패 예상, D1) | T04 T02 | 설계 결함 |
| U3 | 서버폰 P5 재시작 뒤 dual 프로필(현재 설계상 실패 예상, D3) | T06 T07 | 설계 결함 |
| U4 | JWT 만료 뒤 브로커 기동(현재 설계상 실패 예상, D4) | T06 T01 | 설계 결함 |
| U5 | 브로커가 강제 종료된 뒤 남은 adb forward 처리(HOLD 예상, D8) | T08 | |
| U6 | 실제 Supabase(RLS, Android 피어, 학교 프록시·방화벽·TLS 검사) | T06 | |
| U7 | 학교 키트 UI JS 회귀, C# 허용 목록·fence·추출 단위 시험 | T09 | CI만으로 가능 |
| U8 | `confirm-result-review` 끝-끝 경로(학교 키트에는 없음) | T09 T11 | §7.1 |
| U9 | 다른 Windows 사용자, 로밍·복원 솔루션(재부팅 시 초기화) 환경의 DPAPI | T03 | 학교 PC 특성 |
| U10 | 실제 경기 중 전환·복귀와 결과 ACK, 원장 정산, 22인 | T12 | B4 |
| U11 | 버블 브로커(94de67d) 기능과 학교 키트 안에서의 실제 사용 여부 | T12 | 출처 범위 |
| U12 | 기존 호자보드(TeacherTools 런처·서버) 동시 실행 영향 | T12 | |

---

## 5. 기능별 시험 설계 (T01–T12)

항목 형식: ①소스·함수 ②필요성 ③외부 의존성 ④권한·자원 ⑤정상 시험 ⑥장애 시험 ⑦기존 CI ⑧추가 검증 ⑨예상 부작용 ⑩판정 기준.
시험 실행 위치 구분:
- **[CI]** GitHub runner에서 실행. 학교 PC에서 실행 파일을 만들지 않는다.
- **[현장]** 학교 B2 승인 뒤 승인된 PC에서 실행.

### T01 프로세스 시작 및 정상 종료
① `cmd/boardnative/main.go`의 `run`(6-24)과 `main`(25). `NB/broker.go`의 `Serve`(대략 213-228). C#은 `M76/native-webview-pipe.cs`의 `Start`(52-61), `Stop`(62), `Send`(64-73).
② 교사 UI와 브로커를 분리한 경계. 자격·네트워크를 WebView 밖에 둔다.
③ .NET 4, WebView2.
④ 자식 프로세스 1개, stdin/stdout/stderr.
⑤ 다음을 확인한다:
- 모드별 정상 기동 → `identity`/`current` 응답 → stdin EOF → exit 0.
- 종료 뒤 lock 해제와 forward 제거.
⑥ 다음 장애를 넣는다:
- 상대 경로나 따옴표가 들어간 프로필, 모드 플래그 2개 → PROFILE_ARGUMENT.
- 잘못된 frame, 중복 id, BOM 두 번, 8 KB 초과 → PIPE_FRAME 후 exit 1.
- 브로커 처리 40초 초과 vs C# 42초.
- 런처 비정상 종료 시 자식이 남는 시간.
⑦ `TestPipeSchemaAndSecretNonDisclosure`와 `TestSingleStreamLeadingUTF8Preamble`은 PASS. `main.run` 플래그 배타성은 직접 시험한 적이 없다(usb-only-board.yml에서 빈 stdin과 충돌 플래그만 확인).
⑧ 다음을 추가한다:
- [CI] `run()` 표 기반 단위 시험(인자 조합 전체).
- [CI] C# Stop 후 자식이 종료되는지, Job 객체가 없을 때 고아 프로세스가 남는지.
- [현장] 작업 관리자로 자식 1개와 종료 확인.
⑨ legacy 경로의 200 ms 뒤 Kill은 진행 중 명령을 끊는다. intent journal이 복구를 맡는다.
⑩ PASS: 모든 인자 오류가 fail-closed이고, 종료 뒤 남은 프로세스·forward·lock이 0. HOLD: 고아 프로세스 또는 forward 잔존.

### T02 설정·상태 파일 저장 및 복원
① 프로필 파일과 원자 교체:
- 파일과 함수: `board.dat` `SaveCredential`/`LoadCredential`(store_windows.go:34-56), `intent.dat` Journal(manager.go:31-43), `transition.dat`(transition_journal.go:21-39), `usb.dat`(usb_only_windows.go:20-29), `dual.dat`(dual_provision_windows.go), `p5-session.json` 평문 + 소유자 ACL(dual_pair_provision_windows.go:10-26).
- 원자 교체 `saveProtected`: 임시 파일 → Sync → MoveFileExW(REPLACE\|WRITE_THROUGH).
② 재시작 뒤 같은 보드·같은 미확정 명령을 복원하고, 중복 명령을 막는다.
③ NTFS.
④ 프로필 디렉터리(사용자 쓰기 권한).
⑤ 저장 → 재기동 → 같은 자격과 intent 복원. 정상 종료 뒤 재실행해도 재페어링이 필요 없다.
⑥ 다음 장애를 넣는다:
- 0바이트, 잘림, 64 KB 초과, 다른 owner의 intent → PROFILE_OPEN.
- MoveFileEx 직전·직후 강제 종료.
- `board.dat`만 있고 `usb.dat`가 없는 반쪽 저장.
- `.board-*.tmp` 누적.
- 디스크 가득 참.
⑦ PASS(Windows CI): `TestCurrentUserDPAPIRoundTripAndReplacement`, `TestDPAPIJournalSurvivesNativeRestartAndRejectsDifferentOwner`, `TestUSBOnlyDPAPICommitRestoreAndRefusals`, rebind transaction 2종, `TestPairHandoffCreateNew`. 이식 가능한 fake 시험: `TestPersistedHandoffAcrossBoardRestart` 외.
⑧ [CI] 잘림·0바이트·tmp 잔존 시험, 반쪽 저장의 명시 복구 절차 시험(현재 절차 없음 → 설계 필요). [현장] 학교 PC 복원 솔루션 사용 여부 조사.
⑨ 모든 손상이 PROFILE_OPEN으로 끝나 교사가 스스로 복구할 수 없다. `p5-session.json` 평문 파일이 프로비저닝 뒤에도 남는다(D13).
⑩ PASS: 손상은 모두 fail-closed이고 데이터 손실·중복 송신이 없으며 복구 절차가 문서화돼 있다. HOLD: 복구 절차 미정 또는 평문 잔존을 승인하지 않음.

### T03 DPAPI 인증정보 보호
① `NB/store_windows.go:15-33` `protect`/`unprotect`. `store_other.go`는 항상 오류.
② 보드 토큰, TLS pin, Supabase JWT·세션 키를 평문 없이 보관한다.
③ Windows 사용자 프로필 마스터키.
④ 현재 사용자 범위. entropy가 없어 같은 사용자의 다른 프로세스도 복호화할 수 있다(CurrentUser DPAPI의 본래 한계).
⑤ 저장 → 같은 사용자로 복원. 파일에 평문 토큰이 없는지 문자열 검사.
⑥ 다른 사용자, 다른 PC로 복사, 마스터키 손실·프로필 재생성 → 모두 복호화 실패 → PROFILE_OPEN(정상 fail-closed).
⑦ Windows CI round-trip과 다른 owner 거절 PASS.
⑧ 다음을 추가한다:
- [CI] 두 번째 로컬 사용자로 복호화 실패 확인(runner에서 계정 생성 가능 여부 확인 필요).
- [현장] 학교 계정 형태 기록(도메인, 로밍, 공용 계정, 재부팅 시 복원).
⑨ 공용 계정이나 복원 솔루션을 쓰는 PC에서는 매일 재페어링이 필요할 수 있다.
⑩ PASS: 평문 비밀 0(승인된 예외 제외), 다른 사용자는 복호화 실패. HOLD: 학교 계정 정책 때문에 자격이 유지되지 않음.

### T04 ADB 및 USB 연결 관리
① adb 관련 함수:
- `adb_socket_runner.go` `fixedADBRequest`(13-39): 허용 요청 5종(get-serialno, devices-l, list-forward, transport-id forward norebind tcp:0→tcp:28866, killforward).
- `adb_owner_windows.go` `newPinnedWindowsOwner`(72-105)와 `check`(57).
- `adb_board_link.go` `newADBBoardLink`(56)와 `Close`(86-93).
- `approved_usb_observer.go` `observe`(16-45).
- 페어링 시 adb 고정: `HL/Run-USBOnly-Isolated.ps1:98-110`(Run-Dual도 같은 방식).
② USB 우선 경로. adb shell, 설치, 임의 포워딩은 쓰지 않는다.
③ 사용자가 설치한 adb 서버(5037). 고정 포트 이후 지원 버전(platform-tools 대략 28 이상)이 필요한지 확인해야 한다.
④ 동일 사용자 프로세스 조회(관리자 불필요), TCP 테이블 조회, loopback 접속.
⑤ 다음을 확인한다:
- 승인 폰 1대에서 forward 생성 → TLS → `current`.
- 2초 간격 건강 검사.
- 종료 시 자기 forward만 제거.
⑥ 다음 장애를 넣는다:
- adb 미설치, unauthorized, offline, 2대 연결, 에뮬레이터.
- 다른 PID가 5037 점유, IPv6 와일드카드 listener.
- **adb 재시작(PID 변경)과 PC 재부팅**.
- 이전 강제 종료로 남은 forward.
- 느린 adb 응답(1.5초 초과).
⑦ PASS(가짜 adb 서버 기준): `TestFixedADBSocketRequests`, `TestADBSocketActualLoopbackProtocol`, `TestADBSocketFailClosed`, `TestADBBoard*`, `TestApprovedObserverNoDeviceVersusTrustFailure`, Windows owner 시험 2종.
⑧ 다음을 추가한다:
- [CI] PID 변경, forward 잔존, offline 흔들림 상태 전이 시험.
- [CI] 실제 Google platform-tools adb를 runner에서 장치 없이 띄워 `devices -l`과 `list-forward` 프로토콜 호환을 확인(다운로드 출처·SHA 고정).
- [현장] B3.
⑨ 다음 부작용이 예상된다:
- 현재 설계에서는 **재부팅마다 재페어링**(D1).
- 일시적 offline이나 장치 2대가 **종료형 HOLD**로 처리된다(D6).
- forward가 남으면 HOLD(D8).
- adb의 SHA를 페어링 순간 5037을 점유한 프로세스에서 받아 그대로 신뢰한다(TOFU, D2). 코드 주석(adb_owner_windows.go:69-71)과 어긋난다.
⑩ PASS:
- 허용 요청 외 0, shell·install 0, 자기 소유가 아닌 forward 제거 0.
- 재부팅 뒤 같은 adb 경로·해시로 재연결.
HOLD: 재부팅 뒤 재페어링이 필요하거나, 일시 상태가 종료형 HOLD가 됨.

### T05 TLS 인증 및 서버폰 통신
① `NB/client.go`:
- `newClientTransport`(46-59): pin + `VerifyHostname(IP)` + 유효기간, TLS1.2 이상, redirect 거부, 128 KB 제한, 타임아웃 3/12/15초.
- 호출 경로(64-70)와 헤더(Bearer, X-Hoja-Board-ID, P5-Boot, Transport-Epoch).
- `board_link.go`: 엔드포인트 포트 28864 고정, 다이얼 주소 고정.
- P5 쪽 `board_lan.go`, `board_fenced_usb.go:15-55`, `board_transport_fence.go:25-47`.
② 서버폰 신원 고정. 다른 서버를 자동으로 신뢰하지 않는다.
③ 폰의 자체 서명 인증서, 폰의 Wi-Fi IP(SAN).
④ 아웃바운드 TLS.
⑤ `me`/`current`/`rooms/*`/`receipt`/`invitation`이 정상 응답하고, 명령 ID와 expectedRevision을 적용한다.
⑥ 다음 장애를 넣는다:
- pin 불일치, 만료, SAN 불일치, redirect, 오래된 revision, 오래된 epoch, 잘못된 boot 헤더.
- **폰 DHCP IP 변경**.
- **학교 PC 시계 오차**.
⑦ PASS: `TestPinnedTransportAndBoardScope`, `TestBoardLinkPinnedAndNoFallback`, `TestBoardLinkExpiredCert`, `TestBoardLinkLostMutationReplyKeepsOriginalIntent`, `TestFencedUSBClientHeadersAndOldEpoch`, P5 프로세스 2/2.
⑧ 다음을 추가한다:
- [CI] 시계 ±N분 오차 시나리오.
- [CI] IP 변경 뒤 rebind 경로 끝-끝(현재 rebind는 결과 확인 기록을 요구하므로 §7.1과 연결됨).
- [현장] 학교 Wi-Fi DHCP 예약 가능 여부.
⑨ 폰 IP가 바뀌면 rebind가 필요하다. 학교 키트에서는 rebind 전제 조건(결과 확인)을 충족할 수 없다.
⑩ PASS: 신원 불일치는 모두 거절되고 fallback 0. HOLD: IP 변경 시 복구 경로 없음.

### T06 Supabase 중계 통신
① 관련 함수:
- `NB/private_realtime_exchange.go`: 호스트 검사(34), wss(105), 수동 WebSocket, `Proxy:nil`(134).
- `NB/minimal_relay_client.go:110-115`: 허용 kind = ready/activate/state/receipt/command(setup/ready/start).
- `NB/minimal_handoff.go`, `NB/dual_broker.go:24-31` `dualProfile.valid`(JWT 유효기간 포함).
- P5 `board_relay_standby.go`.
② USB가 끊겼을 때 최소 교사 제어.
③ Supabase Realtime(private channel, RLS), 사용자 JWT, publishable key.
④ 아웃바운드 HTTPS/wss. 시스템 루트 CA를 쓰고 프록시는 쓰지 않는다.
⑤ 다음을 확인한다:
- USB 안정 상태에서 relay 연결 0.
- 단절 뒤 일회성 교환으로 상태 조회, setup/ready/start.
- 학생 정보 송신 0. 봉인된 payload만 나간다.
⑥ 다음 장애를 넣는다:
- JWT 만료(기동 전, 수업 중).
- RLS 거부, 다른 세션, 재전송, 순서 뒤바뀐 응답.
- **학교 프록시 필수 환경**, TLS 검사 장비.
- Supabase 장애 → waiting-usb.
⑦ PASS(가짜 소켓): `TestPrivateRealtimeOnDemand`, `TestPrivateRealtimeDenials`, `TestMinimalClientReplyValidation`, `TestReadinessBoundedAndExact`, `TestDualPipeCachedMinimalNoPoll`, `TestDualProfileRequiresBoardBootAndUserJWT`. **sealed peer와 hosted relay는 CI 미실행.**
⑧ 다음을 추가한다:
- [CI] `HOJA_SEALED_P5_TEST_BIN` 경로를 회귀에 포함.
- [별도 승인] 시험용 Supabase 프로젝트로 hosted probe 실행. Mac 또는 비 CI 환경이 필요하고 운영 프로젝트는 금지.
- [현장] 학교망에서 `*.supabase.co:443` 도달 여부와 프록시 강제 여부만 조사(브라우저 접속 수준. 실행 파일 불필요).
⑨ JWT 만료나 P5 재시작이 **dual 브로커 전체 기동 실패**로 이어진다(D3, D4).
⑩ PASS: 최소 메시지만 나가고, USB 안정 시 relay 0이며, JWT 만료 시 USB 경로는 유지된다. HOLD: 학교망 차단이나 프록시 강제, 또는 D3·D4 미해결.

### T07 USB 단절·자동 전환·복귀
① 관련 함수:
- `NB/automatic_coordinator.go` `step`(71-117). 상태: usb / switching / supabase / waiting-usb / returning / hold.
- 복귀는 같은 관찰이 2회 연속돼야 한다(96). **단절은 1회 관찰로 바로 전환한다(디바운스 없음).**
- `NB/minimal_handoff.go` `enterMinimal`·`returnFromMinimal`(90-127).
- `NB/usb_only.go` `usbOnlyCoordinator.step`(79-96).
- `NB/dual_broker.go:53-90`: 전환 중에는 모든 명령이 errAutoHold.
② PO 요구사항: USB 우선 → 단절 시 자동 전환 → 자동 복귀.
③ T04·T05·T06 전부.
④ 고루틴 1개, 2초 주기 검사.
⑤ USB→cloud→USB를 경기 중에 반복한다. 전환 순간 명령 잠금, epoch 증가, 복귀 뒤 상세 snapshot.
⑥ 다음 장애를 넣는다:
- 1초 미만의 순간 단절.
- 단절·복귀 반복 플래핑(호출량 제한).
- 양쪽 모두 불가.
- 전환 중 미확정 명령.
- 이전 경로의 지연 패킷.
- P5 재시작.
- 다른 폰으로 복귀 시도.
⑦ PASS: `TestAutomaticCoordinatorNoIdleRelayAndSingleLoss`, `…UnverifiedNeverFallsBack`, `…DebouncesAuthenticatedReturn`, USB-only 4종, 전환 영속 2종, P5 프로세스 2/2(합성 link).
⑧ [CI] 순간 단절과 플래핑 시나리오. 단절 디바운스 도입 여부는 GPT 결정(D7). [현장] B3: 실제 케이블 분리 10회 이상, 경기 중 포함.
⑨ 순간 단절마다 epoch가 바뀌고 cloud 교환이 일어난다. HOLD는 종료형이라 브로커를 재시작해야 한다.
⑩ PASS: 학생 경기가 끊기지 않고, 미확정 재전송 0, USB 안정 시 relay 0, 복귀 뒤 같은 boot·fence. HOLD: 일시 상태로 종료형 HOLD에 빠지거나 epoch가 과도하게 증가.

### T08 자식 프로세스 및 자원 정리
① 운영 Go 코드에는 `exec.Command`가 없다(시험 전용 3곳만 env 게이트로 존재). adb forward 정리는 `adbBoardLink.Close`, dual 정리는 `stopDual`(dual_broker_windows.go:44-50). C#은 `Stop`. **Job 객체가 없다.**
② 학교 PC에 프로세스나 포워딩을 남기지 않는다.
③ adb 서버.
④ 프로세스 핸들, 소켓, forward 1개, 임시 파일.
⑤ 정상 종료 뒤 브로커 프로세스 0, 자기 forward 0, 열린 핸들 0, `%TEMP%` 추출본 처리 방침 확인.
⑥ 런처 강제 종료, 브로커 강제 종료, 로그오프, 절전·복귀, 진행 중 명령이 있을 때 종료.
⑦ 정상 경로만 간접 PASS. 강제 종료와 잔존 자원은 미시험.
⑧ 다음을 추가한다:
- [CI, Windows] 가짜 adb로 브로커 kill 뒤 forward 잔존 → 재기동이 HOLD로 끝나는지 재현(D8 근거 확정).
- [CI] Job 객체 KILL_ON_JOB_CLOSE 후보 비교.
- [현장] 종료 뒤 `adb forward --list`(읽기만).
⑨ forward 잔존 → 다음 기동 HOLD. `.board-*.tmp`와 `%TEMP%` 추출본이 누적된다.
⑩ PASS: 모든 종료 경로 뒤 잔존 0, 또는 다음 기동 때 자기 잔존물만 검증 뒤 정리. HOLD: 수동 정리가 필요함.

### T09 C# WebView와 Go 브로커 IPC
① 관련 함수:
- `M76/native-webview-pipe.cs`: `Own`(23), `Allowed`(36-51), `OnMessage`(74-90), 응답 제한 131072, epoch fence.
- `M76/native-webview-bootstrap.js:8`: JS 허용 목록.
- `M76/native-embedded-broker.cs`: `Materialize`(13-24), `Verify`(25-30).
- `HL/patch_hockey_launcher.py`(34-66, 129-147): dual 모드에서 M76 pipe와 하키 브로커를 결합.
- 문서 허용: `launcher-src/tools/webview-lab/field-provider-policy.cs:37-38`.
- Go 측: `NB/broker.go` `runLegacy`, `NB/dual_broker.go` `run`.
② 페이지가 자격·소켓에 닿지 못하게 막는 보안 경계.
③ WebView2, .NET.
④ `%TEMP%`에 PE를 생성, 자식 stdin/stdout 사용.
⑤ 허용 명령별 정상 왕복. 명령 표는 아래와 같다.

| 명령 | 학교 키트 JS 호출 | C# 허용 | Go | P5 |
|---|---|---|---|---|
| identity | bootstrap initialize | O | runLegacy → Me | `me` |
| current | room-workspace → adapter.current | O | Refresh, supabase에서는 캐시 | `current` |
| retry | **호출처 없음** | O | Manager.Retry | `receipt` |
| recover | room-workspace:103 | O | Manager.Recover | `receipt`, `receipt/abandon` |
| open / open-linked | room-workspace:111 | O(버블 2–22, 하키 짝수 2–22·90초) | OpenGameRoom / OpenLinkedGameRoom | `rooms/open` |
| setup/ready/start | room-workspace:119 | O | RoomAction | `rooms/*` |
| invitation | room-workspace:91 | O | Invitation | `rooms/invitation` |
| minimal-refresh/action | room-workspace:101 | dualTrial에서만 | dual supabase | relay |
| transport-status | 없음 | X | dual_broker.go:62 | — |
| **confirm-result-review** | **없음** | **X** | broker.go:195-201 → ConfirmReview | `result/review` → `result/confirm` |

⑥ 다음 장애를 넣는다:
- 허용 외 명령, 인자 키 초과·누락, 범위 밖 seats·duration.
- 다른 출처 문서, 탐색 중 응답(fence).
- 동시 요청, 응답 id 불일치, 131 KB 초과 응답.
- 추출본 변조나 reparse point.
⑦ 기존 CI에는 csc smoke(49922289438)만 있다. 7fee7fa에 C#·학교 JS는 없다.
⑧ [CI] 다음을 추가한다:
- `Allowed()`를 csc로 컴파일한 단위 하니스(표 기반, 허용·거절 전부).
- M76 JS 시험 묶음 전체를 e65a10f 고정으로 재실행.
- JS·C#·Go 세 허용 목록의 **일치 검사**(목록 추출·비교 스크립트). 불일치 발견 시 FAIL.
⑨ 허용 목록이 세 곳에 따로 있어 이번 같은 계열 간 차이가 재발할 수 있다.
⑩ PASS: 세 목록이 문서화된 계약과 일치하고, 거절 시험이 모두 통과하며, fence 시험이 통과한다. HOLD: 의도하지 않은 불일치가 남아 있음.

### T10 프로필 잠금 및 중복 실행 방지
① `NB/profile_windows.go:3-10` `LockProfile`: `CreateFile(native-owner.lock, share=0, OPEN_ALWAYS)`, 핸들 수명 = 잠금 수명. C#은 `busy` 플래그.
② 같은 프로필을 두 브로커가 동시에 쓰지 못하게 막는다(journal·DPAPI 일관성).
③ NTFS.
④ 파일 핸들.
⑤ 두 번째 실행은 PROFILE_LOCK. 크래시 뒤에는 OS가 핸들을 해제하므로 재실행된다.
⑥ 다음 장애를 넣는다:
- 런처 2개 동시 실행(서로 다른 프로필 경로면 둘 다 기동 → 같은 폰·forward를 두고 경쟁하는지 확인).
- 백신·백업 프로그램이 lock 파일을 열고 있는 상태(거짓 중복).
- 다른 사용자가 같은 경로를 쓰는 경우.
⑦ `TestSingleNativeProfileOwner` PASS(같은 프로세스 안 핸들 2개).
⑧ [CI] 실제 프로세스 2개 시험. 런처 단일 인스턴스(named mutex 등) 필요성은 GPT 판단. [현장] V3 실시간 검사가 lock 파일을 점유하는지 관찰(읽기만).
⑨ 프로필 경로가 다르면 브로커 2개가 같은 폰을 두고 경쟁할 수 있다. 장치 2대 규칙이 아닌 forward 규칙으로 HOLD된다.
⑩ PASS: 같은 프로필 중복 0, 런처 중복 시 정책대로 거절. HOLD: 거짓 잠금이 재현됨.

### T11 미확정 명령 및 결과 복구
① 관련 함수:
- `NB/manager.go`: `begin`(104, 송신 전 영속), `refresh`(78-96), `Retry`(134), `Recover`(144).
- `NB/transition_journal.go`, `NB/minimal_handoff.go:50`.
- P5: `board_receipt_state.go`(missing / abandoned / pending / committed), `abandonMissingBoardCommand`(tombstone 상한 10,000).
- 결과 확인: `NB/result_review.go`(read digest → confirm), P5 `board_result_review.go`.
② 중복 명령, 중복 정산, 결과 유실을 막는다.
③ P5 영속 저장소.
④ DPAPI journal.
⑤ 응답 유실 → 재기동 → receipt 대조 → committed 정리. 명시 Recover로 missing을 abandon 처리.
⑥ 다음 장애를 넣는다:
- 저장 중 강제 종료, P5 재시작(새 boot → missing 정리).
- 전환 중 미확정 명령, tombstone 상한 도달.
- **UI에서 retry 호출처 없음**(pending일 때 교사가 할 수 있는 동작 확인).
⑦ PASS: `TestLostReplyReconcilesWithoutReplayAcrossNativeRestart`, `TestExplicitRetryUsesOriginalBodyAndID`, `TestDurableJournalFailureAndNewBootMissing`, `TestExplicitRecoverRetiresMissingWithoutReplaying`, `TestUSBOnlyNoAutomaticResend`, `TestMinimalHandoffSingleJournal`, `TestUncertainHandoffUSBRecovery`, `TestConfirmResultReviewScope`.
⑧ [CI] 학교 키트 UI의 pending/missing 화면과 Recover 흐름 JS 시험. tombstone 상한 동작. [현장] B4에서 강제 단절 직전 명령.
⑨ pending 상태가 길어지면 교사 화면이 읽기 전용으로 고정된다.
⑩ PASS: 자동 재전송 0, 중복 실행 0, 모든 미확정에 교사 복구 경로가 있다. HOLD: 복구 경로가 없는 상태가 존재함.

### T12 전체 통합 동작
① 런처 + 브로커 2종 + P5 + 게임 + 기존 호자보드.
② 출시 관문 B3·B4.
③ 위 전부와 학교망.
④ 위 전부.
⑤ 순서는 다음과 같다(학교 실기표 준수, 합성 학생만):
1. 1폰 8자리 페어링.
2. 버블 120초와 하키 90초 각 2인.
3. 경기 중 케이블 분리 → 최소 모드 → 복귀.
4. 결과 확인.
5. 정상 종료와 정리.
6. 이어서 22인.
⑥ 다음 장애를 넣는다:
- 경기 중 런처 종료(학생 경기는 계속돼야 함).
- PC 재부팅 뒤 같은 날 재사용.
- 폰 앱 재시작.
- Wi-Fi 격리.
- 기존 TeacherTools 동시 실행.
⑦ 합성 프로세스 2/2만 있다. 실제 Windows 통합은 0.
⑧ 전부 신규. B2 승인 뒤에만 실행한다.
⑨ 원장(TTCoins) 연동은 별도 승인 관문이다. 이번 범위에서는 원장에 쓰지 않는다.
⑩ PASS: 학교 실기표 항목 전부 PASS로 기록. 하나라도 HOLD면 출시 HOLD.

---

## 6. 학교 Windows 정상 보안 검증 절차

### 6.1 이 PC에서 관찰한 사실(2026-12-17, 읽기 전용 조회)

**OS·권한:** Windows 11 Education 22631. 현재 사용자는 **관리자가 아니다**.

**보안 제품과 정책:**
- 보안 제품: AhnLab V3 Endpoint Security 9.0(productState 266240), Windows Defender(397568).
- AhnLab 서비스: EPP Agent/SelfProtect/WatchDog, ESA Agent, Privacy Management, V3Svc가 실행 중이다. **중앙관리형(EPP)이므로 정책 권한은 학교 IT에 있다.**
- AppLocker: 적용 중인 규칙 없음.
- CodeIntegrity Active 정책 파일: 6개(내용 미확인).
- PowerShell 실행 정책: Machine/User 정책 미지정.

**런타임 설치 상태:**
- 설치됨: .NET 4.8.1, WebView2 159.0.4402.55.
- 없음: `adb`, `go`, `py`.

**이 PC에 이미 있는 HOJA 실행 파일. 이번에 실행하지 않았고, 시험 근거로도 쓰지 않는다:**
- `Downloads\HOJA_Relay_v016_Windows_시험용\HOJA_Relay_Lab.exe`:
  - SHA256 `fd4022246dd51e54041270d56e2e35eec1091f6a466616f9222d374ea980050a`이며, 같은 폴더의 SHA256.txt와 일치한다.
  - NotSigned.
  - 같은 폴더의 txt 파일들에는 Zone.Identifier(ZoneId=3)가 있지만, **exe에는 없다**. 경위는 미확인.
- `hoja\build-lp\`, `hoja\field-usbonly\`: 12-12~12-15에 로컬 빌드했거나 키트에서 꺼낸 브로커·런처들.
  - 예: `hoja-board-usbonly.exe` 10,718,720 B, 8,799,744 B.
  - CI 산출물과 크기·해시가 다르다. 출처 검토를 받지 않은 파일이다.
  - **시험·배포에 쓰지 않는다.** 정리(삭제)는 사용자 승인 사항이다.

### 6.2 대상 정의
"정상 통합 후보"는 §8의 P1~P3 수정을 반영한 뒤 GPT가 지정하는 **단일 commit과 단일 workflow run**이다. 현재 e65a10f 키트는 D1·D3·D4 때문에 기능적으로 완성된 후보가 아니다. 따라서 보안 검증 대상으로 올리지 않는 것을 권고한다(PO 결정).

### 6.3 절차(S0–S8)

| 단계 | 내용 | 수행 | 판정 |
|---|---|---|---|
| S0 승인 | 학교 IT·관리자에게 시험 범위 서면 승인(PC 지정, 계정, 기간, 폰, 망). 승인 없으면 중단 | PO | 승인서 유무 |
| S1 출처 | 소스 commit 전부(브로커 2종 + 런처 + 패치 스크립트 + workflow), runner image, Go·csc 버전, 독립 재빌드 2회 SHA 일치. 런처 리소스의 내장 브로커 SHA는 **CI 로그나 별도 CI 추출 step**으로 확인(학교 PC에서 추출하지 않음) | GPT [CI] | 전부 일치 PASS |
| S2 인벤토리 | ZIP SHA → 파일별 SHA·크기 전수 비교. **런타임 생성 파일(%TEMP% 추출본, 프로필 파일)도 목록에 명시**. 검증 스크립트는 Python이 필요 없는 PowerShell 5.1 읽기 전용 버전으로 준비(이 PC에 Python 없음) | 현장(읽기만) | 전수 일치 |
| S3 의존성·재배포 | WebView2 SDK DLL 재배포 조건, Go 표준 라이브러리 BSD 고지, QR vendor Apache NOTICE, ADB 비동봉(사용자 설치 경로와 공식 SHA 목록), 저장소 라이선스 결정 | GPT·PO | 문서화 완료 |
| S4 파일 신뢰 | 기존 `Test-WindowsReleaseFile.ps1`(506ede5)로 Authenticode 상태·MOTW·설치 위치 기록. 서명이 없으면 "미서명"으로 그대로 기록하고 B1 HOLD 유지 | 현장(읽기만) | 기록 완료 |
| S5 V3 정상 검사 | 학교 IT가 **현재 엔진·패턴 그대로** 승인 폴더의 정확한 패키지를 수동 검사. 엔진·패턴 버전과 결과 기록. 탐지 시 **즉시 중단, 실행하지 않음, HOLD**. 오진 신고는 학교 IT 또는 PO 결정(외부 전송) | 학교 IT | 미탐지 + 학교 IT 승인 |
| S6 승인 후 실행 | 일반 사용자, 격리 root, 합성 데이터. 실행 중 실시간 탐지가 나면 즉시 종료하고 HOLD | 현장 | B3 계속 |
| S7 기존 호자보드 영향 | 기존 TeacherTools 런처·서버를 함께 실행. 포트(17439 등) 충돌, 기존 데이터 파일 변경 0(해시 전후 비교), 기존 기능 smoke | 현장 | 변경 0 |
| S8 정리 | 소유 프로세스 종료, forward 제거, USB 디버깅 OFF, 격리 root는 증거로 보존(삭제는 별도 승인) | 현장 | 잔존 0 |

**금지 사항(유지):**
- 보안 설정 변경, 검사 제외 등록, 검역소 복원, 우회 실행.
- 기능 제거나 실행 파일 변형으로 탐지 여부를 반복 비교하는 일.
- 유료 인증서 구매를 전제로 삼는 일.
- 격리된 파일을 다시 실행하는 일.

### 6.4 배포 구조 개선 후보(탐지 목적이 아닌 정상 근거)
- **R1 고정 설치 경로:**
  - 현재는 첫 실행 시 리소스에서 미서명 PE를 `%TEMP%`에 생성한 뒤 실행한다.
  - 문제는 세 가지다: 인벤토리에 없는 런타임 생성 실행 파일, `%TEMP%` 실행을 막는 기관 정책(AppLocker·WDAC 기본 규칙 관행)과 충돌 가능성, 감사의 어려움.
  - 대안: 설치판의 고정 경로(`%LOCALAPPDATA%\Programs\...` 또는 승인된 설치 위치)에 정적 파일로 배포하고, 해시는 manifest로 검증한다.
  - 효과는 S2·S4 검증 가능성으로 판정한다. V3 결과로 판정하지 않는다.
- **R2 느슨한 프로비저닝 exe 제거:**
  - 현재는 같은 브로커를 `hoja-board-dual-provision.exe`로 별도 배포하고, PowerShell 스크립트가 stdin으로 페어링 정보를 넣는다.
  - 대안: 런처의 네이티브 페어링 대화상자(`native-pair-dialog.cs`, 현재 dual에서 비활성)로 일원화한다. 그러면 학교 PC에서 PowerShell 스크립트를 실행할 필요가 없어지고 배포 실행 파일 수가 줄어든다.
- **R3 사용하지 않는 구성요소 제외:**
  - dual 학교 모드에서 버블 브로커(94de67d)가 실제로 쓰이는지 확인한다(U11).
  - 쓰이지 않으면 학교판 빌드에서 빼서 공격면과 출처 범위를 줄인다.
- R1~R3은 PO 승인 뒤 GPT 설계 범위다. 이번에는 구현하지 않는다.

---

## 7. 발견한 코드 불일치 및 잠재 오류

### 7.1 `confirm-result-review`

**층별 존재 여부:**

| 층 | 학교 키트(M76/하키 계열) | dual-board-candidate 계열(학교 키트 미포함) |
|---|---|---|
| UI 버튼·문구 | 없음 | `dual-workspace.js:26` "결과 확인" |
| JS 상태 투영 | `native-room-adapter.js`가 reviewAvailable/resultReviewed를 버림. `canOpenNext = phase==="results"` | `dual-native-adapter.js:31-36,50`. 확인 전에는 새 경기 개설 불가 |
| JS 허용 목록 | `native-webview-bootstrap.js:8`에 없음 | `dual-bootstrap.js:8`에 있음(90초) |
| C# 허용 목록 | `native-webview-pipe.cs:36-51`에 없음 | `dual-webview-pipe.cs:45`에 인자 검사 + `:85` **네이티브 MessageBox 확인**(기본값 '아니오', 30초, fence 재확인) |
| Go | `broker.go:195-201` + `result_review.go`: Refresh → 범위 검증 → `result/review`로 digest 읽기 → 같은 digest만 `result/confirm`. `deletionAuthorized=false` 강제 | 같음 |
| P5 | `board_lan.go:75-82`, `board_result_review.go`: 영속 receipt, 같은 receipt는 멱등, 상이하면 conflict, 상한 10,000 | 같음 |

**P5가 확인 기록을 쓰는 곳(561c92c 정적 확인):**
- `board_current.go:76`: 투영 필드.
- `board_revoke_guard.go` `boardSettledForDisconnect`: 해당 보드의 모든 버블·하키 방에 확인 receipt가 있어야 한다. 이 함수는 `revokeBoard`(`board_pairing.go:104`)와 `boardPairingSafe`(:75, :84, 같은 보드 ID 재페어링)에서 쓰인다.
- 브로커 `endpoint_rebind.go:20`: 폰 IP나 인증서가 바뀔 때 쓰는 rebind도 확인을 요구한다.
- `retention_audit.go:39`: 보존 감사에서 확인이 없으면 미정산으로 집계한다.
- **새 경기 개설(`rooms/open`)은 서버에서 확인을 요구하지 않는다.**

**영향(학교 키트 기준):**
- (a) 경기 결과의 영속성과 ACK는 확인 기록과 무관하다(`res.Acked` 기반). 결과는 유실되지 않는다.
- (b) TTCoins 정산과도 현재 연결돼 있지 않다. 원장 연동은 별도 관문이다.
- (c) **첫 버블·하키 결과 이후 그 보드는 해지, 같은 ID 재페어링, 주소 재바인딩이 모두 영구히 막힌다.** 위 D1·D3 때문에 재페어링이 자주 필요한 현재 설계에서는 이 문제가 바로 운영 장애로 이어진다. 새 보드 ID로 우회하면 학급별 이력이 끊긴다.
- (d) 보존 감사에서 미정산이 계속 쌓인다.

**권고:** 허용 목록에 한 줄을 추가하는 방식은 하지 않는다. dual-board-candidate의 계약 전체를 학교 계열로 옮기는 별도 후보로 처리한다:
1. JS 투영 필드.
2. UI 버튼.
3. C# 네이티브 확인창. 페이지 단독으로는 확정할 수 없게 한다.
4. 타임아웃 정합: JS 90초 ≥ MessageBox 30초 + C# Send 42초. Go 40초 안에 P5 호출 2회.
5. Supabase 모드에서는 거절(기존 `dual_broker_test.go:12` 유지).
6. 끝-끝 시험: 확인 전 해지·재페어링·rebind 거절, 확인 뒤 허용, 응답 유실 뒤 `current`로 복구(자동 재전송 없음), boot 변경 시 거절, 다른 학급 결과 거절.

**PO·GPT 결정이 필요한 사항:**
- ① 학교판에서 "확인 전 새 경기 개설 금지"(dual 계열 방식)를 적용할지. 교실 흐름에 영향이 있다.
- ② 확인을 TTCoins 지급의 전제로 삼을지. 현재 P5 주석상 확인은 "지급·삭제 권한 아님"이다.

### 7.2 잠재 오류·설계 결함(정적 확인. 실기 재현 전)

| ID | 내용 | 근거 | 영향 | 대안(결정 필요) |
|---|---|---|---|---|
| D1 | 프로필에 adb **PID** 고정 | `usb_only.go:29`, `dual_broker.go:25`, `adb_owner_windows.go:72`, README 6단계 | PC 재부팅이나 adb 재시작마다 새 root에서 재페어링. **정식 운영 차단** | PID 대신 승인된 adb **경로+SHA** 고정. 기동할 때마다 5037 소유 PID를 재해석하고 같은 경로·해시·단일 loopback listener를 검증. 보안 수준은 동일 |
| D2 | adb SHA를 페어링 순간 5037 점유 프로세스에서 그대로 채택(TOFU) | `Run-USBOnly-Isolated.ps1:98-110` vs 주석 `adb_owner_windows.go:69-71` | 악성 프로세스를 승인할 여지, 주석과 불일치 | 공식 platform-tools 버전별 SHA 허용 목록을 인벤토리에 두고 교사 확인 |
| D3 | dual 프로필이 P5 boot에 고정 | `dual_broker_windows.go:19` | 폰 앱 재시작 → 재프로비저닝 | 보드 자격과 P5 서버 신원(pin)에 묶고, boot 변경은 journal의 "새 boot missing" 규칙으로 복구 |
| D4 | JWT 만료 시 dual 브로커 기동 실패 | `dual_broker.go:24-31` `valid` | USB가 멀쩡해도 교사 제어 불가 | relay 유효성은 최소 모드 진입 때만 판단. 만료되면 "예비 경로 없음"으로 표시하고 USB 운영은 유지. 갱신 절차 설계 |
| D5 | dual 기동 시 USB 필수 | `dual_broker_windows.go:19` | 케이블 없이 켜면 보드가 열리지 않음(규격의 "둘 다 불가 시 오프라인 표시"와 다름) | waiting-usb 상태로 읽기 전용 기동 |
| D6 | unauthorized, offline, 장치 2대, 느린 adb가 **종료형 HOLD** | `approved_usb_observer.go:22`, `automatic_coordinator.go:76` | 재연결 순간의 일시 상태로 재시작 필요 | 신원 불일치만 HOLD, 일시 상태는 unavailable로 분류하고 횟수 제한 |
| D7 | 단절 디바운스 없음(복귀는 2회) | `automatic_coordinator.go` | 순간 단절마다 epoch 증가, cloud 교환 | 2회 관찰 디바운스. 그동안 명령은 이미 잠겨 있으므로 안전 영향 없음 |
| D8 | 강제 종료 뒤 남은 forward → 다음 기동 HOLD | `approved_usb_observer.go:32` | 수동 adb 조작 필요 | 소유 forward의 로컬 포트를 journal에 기록하고, 다음 기동 때 소유 검증 뒤 그 포트만 제거 |
| D9 | C#에 Job 객체 없음, legacy 200 ms Kill | `native-webview-pipe.cs:62` | 고아 프로세스, 진행 중 명령 절단 | KILL_ON_JOB_CLOSE, 대기 시간 정합 |
| D10 | 모든 HTTP에 `Proxy:nil` | client.go:50, private_realtime_exchange.go:134 | 프록시 필수 학교망에서 relay 불가 | 학교망 조사 결과에 따라 결정. P5 LAN·USB는 영향 없음 |
| D11 | `confirm-result-review` 계열 차이 | §7.1 | 위 참조 | 위 참조 |
| D12 | 학교 키트에 출처가 다른 브로커 2종(94de67d / e65a10f) | workflow:83,85 | 출처·회귀 범위가 불완전 | 고정 표에 94de67d 추가, 미사용이면 제외(R3) |
| D13 | `p5-session.json` 평문이 프로비저닝 뒤에도 남음 | dual_pair_provision_windows.go | 민감도 낮은 정보지만 잔존 | 사용 뒤 삭제 또는 DPAPI 저장 |
| D14 | retry의 UI 호출처 없음, `transport-status`는 C#에서 비허용 | room-workspace.js, pipe | pending 시 교사 선택지가 recover뿐 | 의도인지 GPT 확인 |
| D15 | 문서 표현 "non-secret inputs"(usb-only-pair)는 일회 코드를 포함 | GPT 기존 지적 | 문서 오해 | 문구 수정 |
| D16 | usb-only 패치가 `dualTrial=true`로 전달되어 minimal-* 명령이 C#을 통과 | `patch_usbonly_launcher.py:38-57` | Go `runUSBOnly`가 거절하는지 미확인 | [CI] 거절 시험 추가 |

**`InsecureSkipVerify:true` + `VerifyConnection` 고정 방식 자체는 결함이 아니다.** pin, SAN, 유효기간을 모두 검사한다.

---

## 8. 후속 구현 작업의 우선순위

| 순위 | 작업 | 성격 | 담당(제안) |
|---|---|---|---|
| P0 | §10 결정 사항 확정 | 결정 | PO·GPT |
| P1 | 시험 전용 CI 보강(운영 코드 불변): 학교 키트 JS 전체 재실행, C# `Allowed` 하니스, 세 허용 목록 일치 검사, D8·D16 재현 시험, sealed peer 포함, 버블 브로커 94de67d 회귀 | 시험만 | Claude/Codex |
| P2 | 기능 결함 수정 후보(독립 브랜치): D1, D3, D4, D5, D6, D7, D8 — 설계 §12 | 코드 | GPT 설계 → 구현 |
| P3 | 결과 확인 계약을 학교 계열로 이식(§7.1) | 코드 + UI | GPT·PO(UI) |
| P4 | 배포 구조 R1~R3, 인벤토리·NOTICE·PowerShell 검증기 | 빌드 | GPT |
| P5 | 정상 통합 후보 단일 고정 → S1~S5 | 관문 | GPT + 학교 IT |
| P6 | B3 물리 USB 1대 → B4 2인 → 22인 | 현장 | Codex(Windows) + 사용자 |

P1은 P2보다 먼저 한다. 수정 전 결함을 시험으로 고정하면, 수정 효과를 회귀 시험으로 증명할 수 있다. **P1은 2026-12-18 완료(§11).**

## 9. 예상 작업량(에이전트 작업 기준, 현장 대기 제외)

| 작업 | 규모 |
|---|---|
| P1 CI 보강 | 1–1.5일. workflow 1–2개, 하니스 소스 |
| P2 D1/D3/D4/D5 | 2–3일. 상태 전이와 영속 형식이 바뀌므로 migration 정책 포함 |
| P2 D6/D7/D8 | 1–1.5일 |
| P3 결과 확인 이식 | 1–2일. UI 문구 승인은 별도 |
| P4 R1~R3 + 인벤토리 | 2–3일. 설치판 경로는 기존 native-v2 배포와 맞춰야 함 |
| S1–S5 | 문서 0.5일 + 학교 IT 일정 |
| B3/B4 | 현장 반나절 × 2–3회 |

## 10. 사용자 승인이 필요한 사항

1. **현재 e65a10f 키트를 학교 보안 검증 대상에서 제외**하고, D1·D3·D4·D5 수정 후보를 "정상 통합 후보"로 삼을지.
2. P1(시험 전용 CI 추가) 착수. 운영 코드 불변, GitHub runner에서만 빌드한다.
3. P2 결함 수정 후보 착수, 그리고 D1·D3·D4 대안 방향(위 표) 채택 여부.
4. 결과 확인: (a) 학교 계열 이식 여부 (b) 확인 전 새 경기 개설 금지 여부 (c) 확인과 코인 지급의 관계.
5. 배포 구조 R1(고정 설치 경로), R2(프로비저닝 exe 제거, 네이티브 페어링), R3(미사용 브로커 제외) 검토 착수.
6. 학교 IT에 S0~S5 협조 요청(학교 IT 연락은 사용자가 수행), 그리고 V3 오진 신고 여부(외부 전송).
7. 이 PC에 남아 있는 미검토 로컬 빌드(`hoja\build-lp`, `hoja\field-usbonly`)와 v016 사본의 처리. 보존 또는 삭제, 삭제는 별도 확인.
8. 학교망에서 `*.supabase.co` 도달 여부와 프록시 강제 여부를 브라우저 수준에서 조사할지.

---

## 11. P1 재현 시험 결과 (2026-12-18, CI 근거)

### 11.1 실행 근거와 판정 규칙

- 브랜치 `claude/broker-validation-plan-20261217`, workflow `.github/workflows/broker-validation-p1.yml`, 시험 자산 `tools/broker-validation/`.
- 고정 소스는 읽기 전용으로 checkout하고 시험 파일만 CI 실행 시 복사한다. **운영 코드·고정 후보·APK·데이터 변경 없음. artifact 업로드·배포 없음. 학교 PC에서는 빌드·실행 없음.**
- 최종 근거 run: [50185271196](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50185271196) (`632dbd69`, 23/23 job success). 이전 run 50003252334(`cc9635da`), 50003833731(`3db7538c`), 50005194376(`14e6c1da`), 50181641804(`d1d30524`), 50183325474(`0af7a78a`), 50183358695(`91524f22`)도 모두 harness 오류 없이 완료(1회차 T10만 harness 오류 → 수정).
- 판정 규칙: 결과는 `HOJA_RESULT <ID> <결과>` 줄과 notice annotation으로 남긴다.
  - `REPRODUCED`/`NOT_REPRODUCED`: 결함 재현 여부. **예상된 결함 재현은 job 성공(green)으로 끝난다.**
  - `PASS`/`FAIL`: 정상 기능 기대치. `OBSERVED`: 판정 없이 관찰값만 기록.
  - **job 실패(red)는 CI·harness 오류만 뜻한다**(`t.Fatal`, 빌드 실패, 결과 줄 없음).
- 시험 환경: Windows 결함 재현은 windows-2025 runner. 별도 프로세스로 띄운 **가짜 ADB 서버**(시험 바이너리 사본 `platform-tools\adb.exe`, ADB smart-socket 부분집합 구현, 실제 PID·프로세스 종료·TCP listener 소유·파일 해시 제공)와 고정 인증서를 쓰는 **합성 P5 TLS 서버**를 쓴다. 실제 P5 동작은 Ubuntu에서 **실제 P5 561c92c / 94de67d 프로세스**로 따로 확인한다. Supabase는 접속하지 않는다(합성 호스트를 runner hosts에서 127.0.0.1로 고정).
- **정상 기능 검증과 V3 보안 판정은 분리한다.** 이 결과는 GitHub runner의 기능 근거이며 학교 PC·V3 판정(§6 S0–S8)을 대신하지 않는다.

### 11.2 결함별 재현 결과

| 결함 | 시험 ID | 결과 | 관찰 |
|---|---|---|---|
| D1 adb PID 고정 | D1a | REPRODUCED | adb 재시작 뒤 기존 usb-only 프로필 재기동 실패(`USB-only trial profile unavailable`) |
| | D1c | REPRODUCED | dual 프로필도 재기동 실패(`approved local process unverified`) |
| | D1d | REPRODUCED | 실행 중 브로커: adb 정상 종료 → `offline` → 새 adb 기동(같은 경로·해시·포트, 기기 연결) 뒤에도 `offline` 유지. 자동 복구 없음 |
| | D1-PROBE | PASS | 새 PID로 같은 경로·SHA·포트 소유 검증은 통과. **막는 것은 저장된 PID뿐** |
| | D1-DIAG / DIAG2 | OBSERVED | 관찰자 단위: 정상 종료는 `lost`, coordinator는 `usb→offline`. 관찰 1회 15–40 ms |
| | D1b | REPRODUCED(신규 관찰) | **관찰 진행 중 adb가 죽으면 종료형 `hold`**. 4회 중 3회 hold, 1회 offline(타이밍 의존). 정적 분석의 "정상 종료=offline"은 맞지만, 요청 도중 종료는 hold로 떨어지는 경로가 추가로 확인됨 |
| D3 boot 고정 | D3-REAL | REPRODUCED | **실제 P5 프로세스** 재시작: boot가 바뀌고 기존 보드 자격은 그대로 인증됨 |
| | D3a | REPRODUCED | 등록 유지 상태에서 dual 프로필 재기동 실패(boot 불일치) |
| | D3b | OBSERVED | 실행 중 dual 브로커는 P5 재시작 시 `hold` |
| | D3-PROBE | PASS | 같은 등록의 usb-only 프로필은 재시작 뒤 정상 기동(boot 미고정) |
| D4 JWT 만료 | D4a | REPRODUCED | 만료 JWT로 dual 기동 실패. **ADB 요청 0, P5 요청 0** — USB는 시도조차 안 함 |
| | D4b | REPRODUCED | 세션 중 JWT 만료 뒤 일반 USB 단절 → `hold`, USB 복귀 뒤에도 `hold` |
| | D4c | OBSERVED | 대조: JWT 유효·relay 도달 불가면 `waiting-usb` → USB 복귀 시 `usb` 정상 복귀 |
| D5 USB 필수 기동 | D5 | REPRODUCED | 승인된 relay 프로필·기기 없음 → dual 기동 실패 |
| | D5-PROBE / CONTROL | PASS | usb-only는 `usbWaiting`으로 기동. 같은 dual 프로필은 기기 연결 시 기동 |
| D6 일시 상태 HOLD | D6-offline / unauthorized / two | REPRODUCED | 짧은 offline·unauthorized·기기 2대 뒤 정상 기기로 돌아와도 종료형 `hold`. 종료 뒤 남은 forward 0 |
| D7 단절 디바운스 없음 | D7 | REPRODUCED | 2.5초 이하 1회 부재로 즉시 `waiting-usb` 전환, fence epoch +1, 재활성화 1회 |
| D8 잔존 forward | D8 / D8-CONTROL | REPRODUCED / PASS | 죽은 프로세스가 남긴 같은 serial→tcp:28866 forward가 있으면 기동 즉시 hold. 제거하면 정상 |
| D16 usb-only minimal-* | D16 | NOT_REPRODUCED | Go `runUSBOnly`가 minimal-*를 거절. **정적 우려 해소, 결함에서 제외** |

### 11.3 결과 확인(`confirm-result-review`) 누락의 실제 영향 — 실제 P5 561c92c 프로세스

시험: 실제 P5 + USB-only 브로커 pipe로 open→setup→ready→start, 합성 게임 호스트(P5 HMAC 제어 계약 구현)가 결과 제출, P5가 결과 ACK까지 진행한 뒤 확인 전후를 비교.

| ID | 결과 | 내용 |
|---|---|---|
| R0 | 설정 성공 | 실제 흐름으로 결과 생성: `results`, `reviewAvailable=true`, `resultReviewed=false`, 호스트 거절 0 |
| R1 | REPRODUCED | 확인 전 관리자 해지 → HTTP 409 `unsettled board rooms`, 보드 토큰 유지 |
| R2 | REPRODUCED | 확인 전 같은 보드 ID 재페어링 승인 거절(409), commit 0, 기존 토큰 유지 |
| R3 | ALLOWED(위험 확인) | **확인 전 새 경기 개설이 허용된다.** 그 뒤 옛 결과가 current에서 사라지고, **브로커는 옛 방 결과를 더는 확인할 수 없다**(현재 방만 확인 가능). 해지는 계속 409 → 학교 키트 경로로는 해지·재페어링·서버폰 교체가 영구 차단 |
| R4 | PASS | 결과는 확인 전·P5 재시작·확인 뒤·해지 뒤 모두 보존(유실 없음) |
| R5 | PASS | 브로커로 확인하면 receipt 1건, P5 재시작 뒤 유지, 같은 ID 재페어링·해지·해지 뒤 재페어링 정상, 이력 유지 |
| R6 | PASS | 틀린 boot·resultId·digest·토큰·타 학급 보드는 모두 거절, 중복 확인은 멱등(receipt 1건 유지) |

결론: 정적 분석 §7.1(c)가 실제 프로세스에서 확인됐다. 결과 자체는 유실되지 않지만, 학교 키트(확인 기능 없음)로 한 경기라도 마치면 그 보드는 **해지·재페어링·서버폰 교체가 막힌다.** 게다가 R3 때문에 다음 경기를 열면 브로커로는 되돌릴 수도 없다.

### 11.4 버블 브로커 94de67d 회귀(기존 검증 누락분)

- 기존 단위 시험: Windows 13/13, Ubuntu 10/10 PASS, vet·race 통과.
- 실제 P5 94de67d 프로세스 연동(B00–B36): 페어링 거절 경로·단일 사용 claim·자격 검증·19종 인자 거절·미확정 명령 journal·retry·recover·P5 재시작 뒤 복구·pipe NDJSON·frame 재사용 차단·해지 뒤 차단 **모두 PASS**.
  - 제약: DPAPI가 Windows 전용이라 Linux에서는 `OpenBroker`·로컬 저장 단계는 OBSERVED로 기록하고, 같은 패키지의 Broker를 메모리 저장소로 구성해 pipe 경로를 시험했다. Windows 저장 경로는 기존 Windows 단위 시험이 담당.
  - B14 OBSERVED: claim 뒤 로컬 저장이 실패하면 그 토큰은 되찾을 수 없고 재페어링이 필요(단일 사용 claim 설계상 정상, 운영 안내 필요).
  - B36: 해지된 보드의 `current`는 403이 아닌 409로 거절된다(P5 94de67d의 오류 매핑). 차단은 정상, 시험 기대치를 수정함.
- **신규 불일치 D17**: 학교 키트 기본 모드에서 C# pipe와 UI는 `open-linked`(명부 연동 버블 방)를 허용·호출하지만, 실제로 들어가는 버블 브로커 94de67d에는 `open-linked`가 없다(I4.BUBBLE-LINKED). 해당 경로는 브로커에서 "unknown operation"으로 끝난다.

### 11.5 나머지 T01–T12 보강 결과

| 범위 | 결과 |
|---|---|
| T01 진입점 인자·잠금 단계 | Windows 7/7, Ubuntu 5/5 PASS |
| T02 손상·부분 보호 파일 | 4/4 fail-closed PASS, 원자 저장 뒤 임시 파일 0 |
| T10 프로세스 간 프로필 잠금 | 다른 프로세스가 잡은 잠금 거절, 강제 종료 시 OS가 해제 PASS |
| T09 C# `Allowed()` (고정 launcher 1e4f826 + 패치 생성본을 실제 csc로 컴파일, 리플렉션 호출) | 계약 605건 PASS, FAIL 0. **I1 REPRODUCED: 학교·하키·usb-only 모든 pipe 변형(L/D/H/HD/UL/UD/U)이 Go 기준 유효 인자의 `confirm-result-review`를 거절.** I2: 모든 변형이 `transport-status` 거절(페이지가 전송 모드를 조회 못 함). I3: 학교 키트는 usb-only 패치를 적용하지 않음, dual 플래그 시 minimal-* 허용(설계대로). 생성 소스 SHA는 annotation에 기록 |
| T09 계층 일치(UI/bootstrap/C#/Go/버블 16 op) | 경로별 불일치 30건 OBSERVED(review·transport-status·open-linked·retry/recover 등). 상세는 run annotation |
| 학교 키트 JS(M76·하키 14파일) | 14/14 PASS. 브라우저·실호스트 e2e 5종은 의도적으로 제외(기존 Windows e2e 담당) |
| 기존 고정 suite + P1 파일 동시 실행 | Windows 75, Ubuntu 66 PASS, vet 0 — 시험 파일이 기존 시험을 방해하지 않음 |

미보강(이번 단계 범위 밖, 이유 명시): T03 DPAPI 다른 계정 복호 불가(별도 사용자 세션 필요), T06 실제 Supabase(운영 자원·키 사용 금지), T08 C# Job 객체·고아 프로세스(런처 실행 필요), T12 물리 기기·학교 PC(B3/B4 현장 관문).

### 11.6 정적 분석 재검토

- **확정**: D1, D3, D4, D5, D6, D7, D8, 결과 확인 영향(§7.1 c).
- **수정**: D1의 실행 중 거동은 "정상 종료=offline(영구)"에 더해 "요청 중 종료=종료형 hold"가 있다(D1b). 수정 설계는 두 경로 모두 다룬다.
- **기각**: D16(Go가 거절).
- **추가**: D17(open-linked 불일치), R3(확인 전 새 경기 개설 허용 → 브로커 확인 불가).

---

## 12. 결함별 수정 설계·의존성·병렬 범위 (P2 착수 전 제출, 구현 미착수)

원칙: 아래는 설계 제안이다. 담당 배정과 착수는 PO·GPT 승인 뒤. 모든 수정은 **인증·권한·fence·receipt·중복 정산 방지 규칙을 약화하지 않는다.** 각 수정의 수용 기준은 §11의 `REPRODUCED` 시험을 `PASS` 기대치로 뒤집은 회귀 시험이다(같은 workflow에 추가).

### 12.1 요구사항 ↔ 수정 항목

| 요구사항 | 수정 항목 | 근거 결함 |
|---|---|---|
| PC 재부팅 후 재페어링 없이 복구 | F1 | D1, D2 |
| ADB 재시작 후 인증 유지·자동 복구 | F1, F2 | D1, D1b |
| 서버폰 앱 재시작 후 등록 재사용 | F3 | D3 |
| Supabase 장애·JWT 만료가 USB에 무영향 | F4 | D4 |
| USB 없이 승인된 Supabase로 시작 | F5 | D5 |
| USB 연결 시 USB 우선 복귀 | 현행 유지 + F2·F4 회귀 | D4c에서 정상 확인 |
| 일시 단절과 실제 해제 구분 | F2 | D6, D7 |
| 비정상 종료 뒤 자원 정리·재연결 | F6, F7 | D8, D9 |
| 결과 확인 뒤 재등록·서버폰 교체 | F8 | I1, R1–R3 |
| 모든 복구에서 인증·권한·중복 정산 유지 | 공통 불변식 + R6·fence 회귀 | 전체 |

### 12.2 수정 항목 설계

- **F0 프로필 v2 스키마(선행, 공통).** usb-only·dual 프로필에서 `adbPid`, `boot`를 제거하고 버전 2로 올린다. v1은 읽기 전용 이전(migration): 보드 자격·pin·serial·ADB 경로/SHA만 가져오고 PID·boot는 버린다. 다운그레이드 불가 표시. 변경 파일: `usb_only.go`, `dual_broker.go`, `usb_only_windows.go`, `dual_broker_windows.go`, provision 계열.
- **F1 ADB 소유자 재해결(D1·D2).** 검증 단위를 "PID"에서 "승인된 경로 + SHA + 127.0.0.1:포트 단일 listener 소유"로 바꾼다. 매 검사에서 현재 listener 소유 PID를 찾아 경로·SHA를 다시 확인하고, 일치하면 새 핸들로 교체한다(교체 사실은 진단 단계명으로만 기록). D2(TOFU): 승인 SHA는 페어링 순간의 5037 점유자에서 채택하지 않고, 승인된 platform-tools 목록(배포 manifest 고정 SHA) 또는 사용자가 확인한 경로의 해시만 허용. **결정 필요: ADB 출처(동봉 vs 사용자 설치)와 허용 SHA 목록 관리 주체.** 변경 파일: `adb_owner_windows.go`, `adb_socket_runner.go`(검사 훅), F0.
- **F2 단절 분류·디바운스(D1b·D6·D7).** (a) 요청 실패 직후 소유자 검사를 다시 하여 "승인 adb 종료/교체"면 hold가 아닌 `lost`로 분류(D1b). (b) offline·unauthorized·기기 2대·일시 ADB 오류는 "일시 미확인"으로 분류해 제한 시간(예: 10초, 5회 관찰) 안에서만 재시도하고, 초과 시 hold. (c) 단절은 연속 2회 관찰(≈2–4초)로 확정한 뒤 전환(D7). 그동안 명령은 이미 잠겨 있으므로 안전성 손실 없음. **종료형 hold는 신뢰 실패(다른 serial·외부 forward·인증서 불일치·자격 불일치)로 한정.** 변경 파일: `approved_usb_observer.go`, `automatic_coordinator.go`, `usb_only.go`(step).
- **F3 boot 비고정(D3).** dual 기동 시 boot 일치 대신 "같은 보드 자격으로 `Me` 성공 + 같은 인증서 pin"으로 P5 신원을 확인한다. boot 변경은 정상 사건으로 처리: journal의 이전 boot pending/missing 명령은 기존 P5 receipt API(`abandon`/조회)로 정리하고, 미확정 동안은 읽기 전용, 새 boot에서 epoch 0부터 fence 재활성화. 실행 중 브로커의 boot 변경도 hold 대신 같은 절차로 재활성화(자동 재전송 금지 유지). 변경 파일: `dual_broker_windows.go`, `fenced_usb_transport.go`, `manager.go`(journal 정리), `automatic_coordinator.go`.
- **F4 relay 지연 검증(D4).** 프로필 로드는 relay 설정의 **구조**만 검사하고 JWT 유효기간은 최소 모드 진입 순간에만 판단한다. 만료면 cloud 불가 → `waiting-usb`(D4c와 같은 경로)이고 hold가 아니다. USB 경로는 relay 상태와 무관. JWT 갱신 경로(재발급 계약)는 별도 설계 — **Supabase 측 계약이라 GPT 승인 필요.** 변경 파일: `dual_broker.go`(valid 분리), `automatic_coordinator.go`(cloud 오류 분류).
- **F5 USB 없이 기동(D5).** OpenDualBroker가 `usbAvailable`을 요구하지 않는다. 기기 없음이면 `waiting-usb`로 기동하고, 승인된 relay가 유효하면 최소 모드로 진입. P5 신원·boot는 relay 측 확인값을 쓰고, USB가 오면 F3 절차로 USB 우선 복귀. **의존: F0, F3, F4.** 변경 파일: `dual_broker_windows.go`, `automatic_coordinator.go`.
- **F6 소유 forward 정리(D8).** 생성한 forward의 로컬 포트·serial·transport를 보호 저장소에 기록하고, 다음 기동 때 기록과 정확히 일치하는 forward만 제거한다. 기록과 다른 forward는 지금처럼 hold. 변경 파일: `adb_board_link.go`, `approved_usb_observer.go`, journal 저장.
- **F7 런처 자식 프로세스 정리(D9).** C# 런처에 Job 객체(KILL_ON_JOB_CLOSE)를 두고 종료 대기 시간을 Go 정리 시간 이상으로 맞춘다. 변경 파일: C# pipe(`native-webview-pipe.cs` 계열). **런처 담당 범위.**
- **F8 결과 확인 계약 이식(I1·R1–R3).** dual-board-candidate의 계약(JS 투영, UI 버튼, C# 인자 검사 + 네이티브 확인창, 타임아웃 정합)을 학교 계열로 옮긴다. R3 대응은 **PO 결정 ①**이 필요하다: (가) 확인 전 새 경기 개설 금지(UI·P5 정책), 또는 (나) 현재 방이 아닌 미확인 결과도 브로커가 조회·확인할 수 있게 P5에 "미확인 결과 목록" 조회를 추가(P5 = Android 저장소 변경). 이미 막힌 보드의 복구용 관리자 절차도 함께 정의. 변경 파일: M76/하키 JS·UI, C# pipe, (나) 선택 시 P5.
- **F9 open-linked 정합(D17).** 학교 키트에서 명부 연동 버블 방을 쓸지 결정 뒤, (가) 버블 브로커에 `open-linked` 추가 또는 (나) 학교 pipe·UI에서 제거. **PO·GPT 결정 필요.**

### 12.3 의존성

```
F0 ─┬─> F1 ──> F2 ──> F6
    └─> F3 ──┐
        F4 ──┴─> F5
F7 (독립, C#)
F8 (독립, JS/UI/C# [+P5]; PO 결정 ① 선행)
F9 (독립, PO·GPT 결정 선행)
```

- F1과 F2는 같은 관찰자·검사 파일을 고치므로 순서대로(같은 담당).
- F2·F3·F4·F5가 모두 `automatic_coordinator.go`를 건드린다. 이 파일은 한 담당이 순서대로 맡는다(F2 → F3 → F4 → F5). F4의 `dual_broker.go` valid 분리, F3의 journal 정리는 coordinator와 별개로 먼저 진행할 수 있다.
- F6은 F1(새 소유자 모델)과 F2(분류) 뒤.

### 12.4 병렬 작업 범위

| 작업선 | 내용 | 파일 경계 | 다른 작업선과 동시 진행 |
|---|---|---|---|
| A. Go 전송·소유자 | F0 → F1 → F2 → F6 | `adb_*`, `approved_usb_observer.go`, `usb_only*.go`, 프로필 | B와 `automatic_coordinator.go` 공유 → 이 파일만 순서 조정 |
| B. Go dual 기동 | F3(journal 정리 먼저) → F4 → F5 | `dual_broker*.go`, `fenced_usb_transport.go`, `manager.go` | A의 F0 완료 뒤 착수 |
| C. C# 런처 | F7 + F8의 C# 부분(+F9 결정 시) | C# pipe·launcher | A·B와 완전 병렬 |
| D. JS/UI | F8의 JS 투영·버튼(UI 문구는 PO 승인) | M76·하키 JS | A·B·C와 병렬. C와 op 이름·인자 계약만 공유 |
| E. P5(선택) | F8 (나) 미확인 결과 조회 | Android 저장소 serverpool-p5 | PO 결정 ① 뒤. 다른 작업선과 병렬 |
| F. 시험 | §11 재현 시험을 PASS 기대치 회귀로 전환, F3·F5용 실제 P5 재시작 시험 추가 | `tools/broker-validation/` | 모든 작업선과 병렬로 먼저 작성 가능 |

권장 순서: F(회귀 기대치) → A·C·D 동시 → B(F0 뒤) → 통합 후보 1개 고정 → §6 학교 관문(S1–S5)·B3/B4. 예상 규모는 §9와 같다(P2 3–4일, P3 1–2일). 담당 제안은 AGENTS 기본 역할 기준: Go 브로커 설계 GPT, Windows 구현·실기 Codex, P5(Android) Claude Code — 사용자 개별 위임이 우선.

### 12.5 착수 전 결정이 필요한 사항

1. F1: ADB 출처(동봉 vs 사용자 설치)와 허용 SHA 목록 관리 주체.
2. F2: 일시 상태 재시도 제한값(제안: 10초·5회)과 단절 확정 관찰 횟수(제안: 2회).
3. F4: JWT 갱신 계약(Supabase 측) — 이번 수정에서는 "만료 시 USB 무영향"까지만 하고 갱신은 별도로 할지.
4. F8: PO 결정 ①(확인 전 새 경기 개설 금지 vs P5 미확인 결과 조회 추가), 이미 막힌 보드의 관리자 복구 절차.
5. F9: 학교 키트의 `open-linked` 존치 여부.
6. 프로필 v1→v2 이전 정책(자동 이전 vs 재프로비저닝 1회 허용).

## 13. P2·P3 구현 결과 (2026-12-18, PO 승인 범위: 독립 후보 브랜치 구현·CI만, 학교 배포 미승인)

### 13.1 브랜치·커밋 (main, e65a10f, 정식 보드, APK 무변경)
| 브랜치 | 기준 | 커밋 | 내용 |
|---|---|---|---|
| `candidate/broker-p2-20261218` | e65a10f | 57373900 → 3d08a582 → df10bd04 → c4747328 | Go 브로커 F0–F6, 브로커 측 F8 사전 차단, 수용 시험 |
| `candidate/board-ui-p3-20261218` | e65a10f | c1dabf93 → 8c75fb8c → ce862e10 | F7 Job object·정상 종료, F8 결과 확인 UI·C# 승인, F9 open-linked 계약 |
| `candidate/p5-review-gate-20261218` | 561c92c | ea3d3c3c | F8 P5 서버 권한 경계, 미확인 결과 보드 복구 투영 |
| `integration/p2-p3-20261218` | e65a10f | b24b9f96(병합) → becba0ff → 0bc80184 | 브로커+UI 병합, 실 P5 공정 시험은 ea3d3c3c 사용 |

`automatic_coordinator.go`는 Claude Code 단일 담당으로 순차 수정했다(다른 작업자 미수정).

### 13.2 CI 근거 (GitHub runner 합성 환경, 학교 PC 실행 없음)
- 통합: 브로커 [50223851847](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50223851847) success (ubuntu 74 PASS/0 FAIL·vet 0, windows success), UI [50223851907](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50223851907) success (node-units, windows-host-pipe).
- 개별 후보: 브로커 [50222831413](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50222831413), UI [50222824955](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50222824955), P5 [50190717895](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50190717895) 모두 success.
- 중간 실패와 처리(정상 결함 판정과 CI 오류 구분):
  - 50190712923: Windows에서 P5(windowsfieldpair) 빌드 불가(Unix 전용 syscall) → **CI 구성 오류**, P5 공정 시험을 Linux로 한정.
  - 같은 실행 Linux 2건 실패: 기존 시험 "boot-only hold"는 F3 정책 변경으로 기대값 변경 대상(전용 F3 시험으로 대체), 마이그레이션 시험 메모리 저장소 결함(**시험 코드 결함**) → 수정.
  - 50191234380·50192646152: Windows D1b가 여전히 hold → **제품 결함**. 원인은 종료 중인 ADB의 listener 행이 남아 재획득이 "외부 소유자"로 오판하는 경합. 종료 확정 폴링·종료된 PID 판별을 추가해 해소(c4747328).
  - UI 50192119154·50193476791: 첫 실행은 로그 비공개로 원인 미표시 → 워크플로에 주석 출력 추가, 다음 실행에서 C# 이름 검사가 lone surrogate를 허용하는 **제품 결함** 확인 → 수정(ce862e10).

### 13.3 P1 재현 결함 → 신규 후보 PASS (Windows 실제 별도 fake-ADB 프로세스 + 핀 고정 TLS 합성 P5)
| 결함 | P1 | 신규 후보 결과 ID (모두 PASS) |
|---|---|---|
| D1 ADB 재시작·PC 재부팅 | 재현 | D1a(새 PID로 재기동), D1b(진행 중 단계와 경합), D1c(dual), D1d(정지 후 새 서버), F1-UNAPPROVED(인벤토리 외 해시 → hold), D1-F1-OBSERVER, D1b-RACE |
| D3 서버폰 재시작 | 재현 | D3b(실행 중 새 boot·새 epoch, 재전송 없음), D3a(재기동), F3-WIPED(fence 유실 시 hold); 실 P5 공정 시험에서 "F3 P5 restart recovered with fresh epoch, no resend" |
| D4 JWT 만료 | 재현 | D4a(만료 JWT로 USB 정상 기동), D4b(단절 시 waiting-usb·명령 차단, 복귀 시 usb), D4-F4(손실 구간당 1회 시도, 무한 재시도 없음) |
| D5 USB 없이 시작 | 재현 | D5(identity만 대기, current/open 차단, P5 요청 0), D5-ARRIVE |
| D6 일시 상태 | 재현 | D6-offline/-unauthorized/-two(즉시 차단 후 복귀, forward 잔존 0), D6-PERSIST(10초·5회 초과 시 hold) |
| D7 단절 디바운스 | 재현 | D7(1.5초 단절: epoch·활성화 변화 0, checking 중 명령 차단) |
| D8 잔존 forward | 재현 | D8(기록된 자기 잔존만 제거 후 활성화, 종료 시 기록 삭제), D8-FOREIGN(미기록 잔존은 건드리지 않고 거부) |
| F0 프로필 이전 | — | F0-OPEN-MIGRATED, F0-MIGRATE-USB/DUAL, F0-RECOVERY(백업 후 중단·쓰기 실패·원본 손상·백업 불일치·타 보드·미지 버전), F0-HOLD(신뢰 불명 시 HOLD, 파일 무변경) |
| F8 결과 확인 | R1–R3 재현 | P5: 직접 API 우회 open 409 "result review required"·영수증 미생성, 미확인 결과 가장 오래된 것부터 투영(복구), 보드·학급 격리, 재시작 내구성, 하키 / 브로커: F8-BROKER(저널 기록 전 차단) / UI·C#: 승인 대화상자 시험 seam 포함 하네스 통과 |
| F9 명부 연동 | I4·D17 | UI·C# open-linked 형태를 Go 계약과 일치, 하키·버블 22석, 하네스 통과 |
| F7 C# 자식 프로세스 | — | Job object kill-on-close, stdin 종료 후 6초 대기·강제 종료 하네스 통과 |

판정 원칙: 합성 환경 PASS는 기능 정상 동작 근거이며, **V3 보안 판정·실기기 시험이 아니다.**

### 13.4 정책 반영 요약
- ADB: 별도 설치 유지, 자동 설치 없음. 실제 포트 소유 PID를 찾고 경로·파일 SHA256(승인 인벤토리)·listener 소유·기기 serial/transport를 독립 확인한 뒤에만 신뢰. 인벤토리는 `adb_inventory.go`에서 개발자가 관리하며 **현재 비어 있음**.
- 단절: 첫 미확인 관찰에서 즉시 명령 차단, 연속 2회 손실 확인 후 전환, 일시 상태 10초·5회 창. `transport-tuning.json`(선택, 잘못되면 기동 거부)으로 현장 조정. 보안 실패는 조정 대상이 아니며 즉시 hold.
- Supabase: JWT 자동 갱신 미구현. 만료 시 예비 경로만 비활성, USB 정상. 실패를 숨기는 재시도 없음.
- 결과 확인: UI·브로커·P5 3단 강제. 기존 미확인 결과 보드는 P5 투영으로 기존 확인 흐름에서 해소. 코인 지급과 분리, 삭제·정산 없음.
- 프로필: v1→v2 자동 이전, 백업·무결성·중단 복구, 불명확 시 HOLD. board.dat·intent.dat·운영 데이터 무변경.
- 실행 중 boot·epoch·receipt 검증 유지, 미확정 명령 자동 재전송 없음.

### 13.5 잔여 HOLD·제한
1. **ADB 승인 해시 인벤토리 비어 있음**: 실제 platform-tools adb.exe 해시를 별도 승인 후 추가하기 전에는 현장 페어링·기동·이전이 HOLD(의도된 동작).
2. 클라우드(minimal) 모드 중 P5 재시작은 자동 복구하지 않고 hold. USB 모드 재시작만 F3 대상.
3. USB 없이 시작 시 클라우드 단독 냉시동은 제공하지 않음(저장 boot를 신뢰하지 않으므로). USB 확인 전까지 실행 불가 상태 유지.
4. forward 할당 직후·기록 직전에 강제 종료되면 미기록 잔존이 남아 다음 기동이 hold(D8-FOREIGN 경로). 수동 정리 필요.
5. P5 Supabase minimal 투영은 가장 오래된 미확인 결과를 보여주지 않음(개설 차단은 적용). 계단·협동 게임은 결과 확인 계약 없음.
6. 좌석 상한 22로 통일(기존 비-dual 20), C# 이름 검사는 Go보다 엄격(U+FFFD·lone surrogate·미할당 문자 거부).
7. 학교 키트 구성 변경(버블도 e65a10f 계열 브로커 사용), 실제 배포 단일 후보 선정, 학교 V3 보안 검사, 실기기 시험은 **별도 승인 단계**. 학교 배포 미승인.
8. PC 재부팅 직후 ADB 미기동 상태로 기동(지연 소유자)은 구현했으나 전용 수용 시험은 없음.

## 14. 후속 설계: USB 없는 기동의 클라우드 신원 검증, 클라우드 모드 중 서버폰 재시작 (2026-12-18, 설계만·미구현)

### 14.1 현재 제약 (소스 근거)
- P5 예비 경로 세션은 **부팅마다 묶여 있다**. 휴대폰의 세션 파일 `Boot`가 현재 부팅과 다르면 수신기를 거부하고(`board_private_realtime.go:159`), 봉인 relay도 같은 부팅만 받는다(`board_sealed_relay.go:48`). AAD는 `HOJA-P5-SEALED-RELAY-V2/<board>/<boot>/<session>`(`board_sealed_relay.go:55`, 브로커 `minimal_relay_client.go:69`).
- 그래서 서버폰 앱이 재시작하면 예비 경로가 USB로 재프로비저닝될 때까지 영구히 끊긴다. 이전 부팅의 cloud fence로는 수신기가 깨어나지 않고, 이전 부팅 명의의 변경도 거부된다(`board_standby_restart_fence_test.go:11`). **안전하지만 복구가 없다.**
- 브로커 v2 프로필은 boot를 저장하지 않으므로(F0) 저장 boot로 접속하는 방식은 원천적으로 불가능하다. 이 성질은 유지한다.
- 구현하려면 휴대폰 쪽 P5(APK)를 바꿔야 한다. 현재 승인 범위(APK 변경 금지)를 넘으므로 **설계만 제출**하고, 구현은 별도 승인을 받는다.

### 14.2 공통 구성요소: 실시간 부팅 증명(live-boot attestation, relay v3)
1. **신원 근거**: board.dat에 고정된 P5 TLS 인증서 공개키(USB 페어링 때 고정, 기존 신뢰 근거와 같다). Supabase JWT는 채널 입장권일 뿐 신뢰 근거가 아니다.
2. **장기 relay 비밀 RK**: 기존 relay Key(32B)·session ID를 부팅과 분리해 USB 경로에서만 프로비저닝·교체한다. 휴대폰은 DPAPI 대신 앱 전용 저장소에 둔다(현 세션 파일과 같은 위치·권한).
3. **증명 교환 (명령 아님, 상태 변경 없음)**:
   - 브로커 → `hello{board, session, Nb(32B 난수)}`, RK에서 파생한 handshake 키로 봉인, AAD `V3-HELLO/<board>/<session>`.
   - P5 → `attest{liveBoot, fence(board), revision, Np, Nb}`. P5 TLS 개인키로 **서명**하고 RK로 봉인한다.
   - 브로커는 ① 고정 공개키 서명, ② Nb 일치(재생 방지), ③ board·session 일치, ④ fence 형식을 검증한다. 하나라도 실패하면 보안 실패로 보고 **hold**한다(일시 장애로 취급하지 않음).
   - 이후 세션 키 = HKDF(RK, Nb‖Np‖liveBoot), AAD `V3/<board>/<liveBoot>/<session>/<Nb>`. 부팅마다, 세션마다 새로 만든다.
4. **회전**: 증명마다 Nb/Np가 새로 생기므로 이전 세션 패킷은 복호화되지 않는다. 기존 epoch fence의 CAS는 그대로 둔다.

### 14.3 항목 2 — USB 없이 시작할 때 (cold cloud start)
전제: 프로필 v2와 board.dat를 검증한다(F0). ADB는 없거나 단절 상태이고, JWT는 미만료여야 한다. 자동 갱신은 하지 않는다(정책 3). JWT가 만료됐으면 cold start를 시도하지 않고 현재처럼 실행 불가 상태로 USB를 기다린다.

| 단계 | 동작 | 실패 시 |
|---|---|---|
| C1 | identity만 허용하는 기존 startup 게이트 유지. current/open/명령 차단 | — |
| C2 | Supabase 채널 입장 1회(재시도는 정해진 횟수만, 무한 재시도 없음) | waiting-usb + 사유 표시 |
| C3 | 14.2 증명으로 liveBoot 획득 | 서명·nonce 불일치 → hold |
| C4 | 서버 fence 확인: `{path:"usb", boot:any, epoch:E}`이고 마지막 요청 ID가 intent/전이 저널의 것과 일치해야 한다. 휴대폰은 fence를 영속 저장하므로 PC만 재부팅한 경우에도 남아 있다 | 불일치·유실 → hold (F3-WIPED와 동일 원칙) |
| C5 | 미확정 intent: boot가 liveBoot와 다르면 재전송 없이 은퇴. 같으면 receipt 조회만 | 조회 실패 → 해당 intent 미해결 표시, 명령 차단 |
| C6 | `activate{path:"supabase", expectedEpoch:E, requestID:새 ID}` CAS → E+1 | 실패 → 읽기 전용(waiting-usb) |
| C7 | 성공 후에만 읽기·명령 허용(minimal 모드 기능 범위). 결과 확인 게이트(F8)는 P5 쪽에서 그대로 강제 | — |
| C8 | USB가 나중에 오면 기존 return 경로로 USB 복귀(liveBoot 일치 확인) | — |

- 저장 boot는 쓰지 않는다. liveBoot는 매번 서명된 증명으로만 얻는다.
- 교사 화면: "USB 없음, 예비 경로 확인 중 → 예비 경로로 연결됨(제한 기능)" 순서로 표시. C2~C6 중에는 명령 버튼을 비활성화한다.

### 14.4 항목 3 — 클라우드 모드 중 서버폰 앱 재시작
| 단계 | 브로커 | P5 (재시작 후) |
|---|---|---|
| R1 | relay 무응답·복호 실패 → `checking-cloud`, 명령 즉시 차단 | 영속 fence `{supabase, oldBoot, E, reqID}` 유지 |
| R2 | 정해진 간격으로 hello 재증명(예: 5초 간격 최대 6회 = 30초, 설정 가능하나 보안 실패는 조정 대상 아님) | fence가 supabase이고 RK가 있으면 수신기를 **증명 전용 모드**로 기동: hello/attest/rebind만 받고 명령·읽기는 거부 (현 `TestStandbyPreviousBootCloudFenceDoesNotWakeReceiver`는 이 계약에 맞게 바꾼다) |
| R3 | attest.liveBoot ≠ 세션 boot → 재시작 확인. 서버 fence가 정확히 자기 것(oldBoot, E, 자기 reqID)일 때만 진행 | — |
| R4 | `rebind{expectedEpoch:E, requestID:새 ID}` → 새 fence `{supabase, liveBoot, E+1}` | 기존 activate와 같은 CAS. 이전 부팅 명의의 지연 패킷은 epoch/AAD로 거부 |
| R5 | 미확정 명령은 **재전송하지 않는다**. receipt로 committed/missing만 판정하고, missing은 교사의 명시적 Retry/Recover로만 처리 | receipt 영속(기존) |
| R6 | 횟수를 넘기거나, JWT가 만료됐거나, fence가 불일치·유실되면 → waiting-usb(명령 차단). 보안 검증 실패는 hold | — |
| R7 | USB 복귀 시 liveBoot 기준 F3식 CAS로 USB 재활성화(현 `returnFromMinimal`의 `state.Boot!=h.client.boot` 조건을 "증명된 liveBoot + 자기 fence"로 대체) | — |

### 14.5 구현 단위와 승인 필요 사항
- 브로커: relay v3 클라이언트, cold-start 상태기, checking-cloud 상태(`automatic_coordinator.go` 단일 담당).
- P5(APK 포함): 서명 증명, RK 저장·교체, 증명 전용 수신기 모드, rebind. **APK 변경 승인 필요.**
- 합성 시험 계획: 서명 위조·nonce 재생·이전 부팅 패킷·fence 유실·JWT 만료·재증명 초과·미확정 명령 비재전송·USB 복귀 CAS.
- 하위 호환: v2 relay를 쓰는 기존 휴대폰과 짝지으면 v3 기능을 끄고 현재 동작(재시작 시 hold/waiting-usb)을 유지한다.

## 15. 배포 후보 확정 전 후속 작업 결과 (2026-12-18, 독립 후보·CI·설계만)

### 15.1 브랜치·커밋
| 브랜치 | 최종 | 변경 |
|---|---|---|
| `candidate/broker-p2-20261218` | eac6ca5b | 기동 대기에도 일시 상태 창 적용, 재부팅·ADB 지연 기동 회귀 시험 |
| `candidate/p5-review-gate-20261218` | 6d8d4ede | 결과 확인 관문을 "확인 가능한 결과"로 한정, 확인할 수 없는 옛 방은 차단하지 않고 읽기 전용 보고 |
| `candidate/e2e-p3-20261218` | a4898e8f | F8·F9 끝까지 연결 시험(JS→C#→Go→실 P5), 계단·협동 범위 문서 |
| `integration/p2-p3-20261218` | a4898e8f | 위 전부 통합. 실 P5 공정 시험은 6d8d4ede 사용 |

### 15.2 항목별 결과
1. **재부팅 직후 ADB 미기동 상태로 시작** — PASS (Windows 실 별도 ADB 프로세스):
   - `D1-BOOT-USB`: ADB 없이 기동하면 identity만 대기하고 current/open을 차단하며 P5 요청은 0건이다. ADB가 새 PID로 늦게 뜨면 재등록 없이 복구된다(board.dat·usb.dat 바이트 무변경, epoch 증가).
   - `D1-BOOT-AUTHORIZING`: ADB 직후 휴대폰이 authorizing 상태여도 대기를 유지한다.
   - `D1-BOOT-DUAL`: dual도 동일하다.
   - `D1-BOOT-PERSIST`: 기동 시 unauthorized가 창(10초·5회)을 넘기면 hold다(무한 대기 없음).
   - `D1-BOOT-GATE`: 단위 시험.
   - **발견·수정**: 이전 후보는 기동 대기 중 authorizing/connecting을 즉시 영구 hold로 처리했다. 그래서 재부팅 직후 휴대폰이 인증 중이면 보드를 다시 시작해야 했다. 기동 대기에도 운영 중과 같은 일시 상태 창을 적용했다.
2. **USB 없는 기동의 클라우드 신원 검증** — 설계 제출(§14.2·14.3). P5 고정 인증서 키 서명 + nonce 기반 실시간 부팅 증명. 저장 boot 미사용, JWT 만료 시 시도 없음. APK 변경이 필요해 구현은 별도 승인 대상이다.
3. **클라우드 모드 중 서버폰 재시작** — 설계 제출(§14.4). 증명 전용 수신기, 자기 fence CAS rebind, 미확정 명령 비재전송, 재시도 상한. 구현은 별도 승인 대상이다.
4. **F8·F9 끝까지 연결** — PASS:
   - JS 어댑터 출력 = 단일 fixture = C# `Allowed()` 허용 = Go 엄격 디코더 수용(`E2E-CHAIN-JS-*`, `CHAIN.*`, `E2E-CHAIN-GO-*`, 변조 10종 거부 `E2E-CHAIN-GO-STRICT-CONTROLS`).
   - 실 P5(6d8d4ede) 공정 시험, 버블·하키 각각:
     - `E2E-F9-*-OPEN-LINKED/ROSTER-FROZEN/NEXT-OPEN`: 명부 고정이 게임 호스트까지 전달된다.
     - `E2E-F8-*-RESULT-ACKED/BROKER-OPEN-REFUSED/P5-OPEN-REFUSED`: UI 우회 직접 API는 409.
     - `E2E-F8-*-RESTART-STILL-REQUIRED/STALE-BOOT-REFUSED/CONFIRM/RECEIPT-DURABLE/NO-LEDGER-CHANGE`
   - 구 P5(561c92c) → 신 P5 교체 시의 막힌 보드 복구: `E2E-F8-STUCK-*`(가장 오래된 미확인부터 투영, 확인 후 개설, 삭제 0).
   - **계단·협동**: 결과 확인·명부 대상이 아니다(P5 `rosterGame`=버블·하키, 학교 키트 pipe는 개설 자체를 거부). 확인 관문 밖에 두기를 권고한다. 근거: [HOJA_STAIRS_COOP_REVIEW_SCOPE_20261218.md](HOJA_STAIRS_COOP_REVIEW_SCOPE_20261218.md). 단, 미확인 버블·하키 결과가 있으면 계단·협동 개설도 막힌다.
5. **서버폰 1대 기본 구성·기존 명부/원장 호환** — 정적 감사 결과 유지된다([배포 준비 §4](HOJA_BROKER_DEPLOY_PREP_20261218.md)). 결과 확인은 확인 receipt만 기록하고 코인·원장을 건드리지 않는다(`E2E-F8-*-NO-LEDGER-CHANGE`). 프로필 이전은 board.dat·intent.dat를 바꾸지 않는다.
   - **발견·수정**: 개설 관문이 확인 증거 조건보다 넓어서, 증거를 만들 수 없는 옛 완료 방이 보드를 영구 차단할 수 있었다. 6d8d4ede에서 해소했다(`TestBoardReviewGateLegacyUnreviewableDoesNotBlockForever`).

### 15.3 배포 준비 (문서: [HOJA_BROKER_DEPLOY_PREP_20261218.md](HOJA_BROKER_DEPLOY_PREP_20261218.md))
- 키트 구성: 현재 학교 키트 workflow는 아직 통합 후보를 가리키지 않는다. 필요한 workflow 수정 W1–W7은 제안만 했고 미적용이다.
- ADB SHA256 승인 절차 A1–A8: 학교 PC 밖에서 2인이 확인하고, 항목당 PR 하나, CI 재계산, 버전마다 별도 승인. 브로커는 해시를 학습·자동 등록하지 않는다.
- 설치 경로·프로필 파일 인벤토리·출처 확인 체크리스트 P1–P9. V3 판정은 기록만 하고 우회하지 않는다.
- **배포 순서 제약**: 새 APK(P5 결과 확인 관문)를 확인 UI가 없는 구 Windows 키트보다 먼저 배포하면 안 된다. Windows 키트를 먼저 또는 동시에 배포한다.
