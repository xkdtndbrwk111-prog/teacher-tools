# 브로커 V3 탐지 오탐 검토 근거 — 2026-12-17 (NOT RELEASE)
작성: Claude Code (정적 분석만, 바이너리 실행 없음). 검토 요청: GPT(빌드·계약 정본 판단), 이후 사용자/학교 IT.

## 탐지 사실
- AhnLab V3 Endpoint Security 9.0 진단명 `Trojan/Win.Ekocit.C5537895`, 대상 `hoja-board-dual-provision.exe`, 탐지·격리 2026-12-17 09:41:19 (사용자가 V3 검역소에서 확인).
- 대상 바이너리: Windows artifact 17057071384 내 dualFiles, 8,809,472 B, SHA256 `c38a143d061984faf4188d3891e142ef3ecf2b471f002e79430e19e360ff846c` (field-inventory.json 및 현장 35/35 검증과 일치 = CI 산출물 그대로, 현장 변조 아님).
- 사용자가 이후 검역소에서 강제 복원함(사용자 보고). 에이전트는 복원·예외·백신 비활성화를 하지 않았음. 복원 파일의 위치·해시는 이 문서 작성 시점에 미확인 → **실행 전 반드시 위 SHA256 재확인**.

## 출처·빌드
- 소스: `teacher-tools@e65a10f71f81846a0d679018923fa6aacebee24f` `tools/hockey-board-candidate/native-broker` (`cmd/boardnative`), 모듈 `hoja-p5-main`, `go.mod`에 `require` 없음 → **외부 Go 모듈 의존성 0, 표준 라이브러리 + syscall만**.
- 빌드: GitHub Actions `actions/setup-go@v5` go-version `1.23.x` → 실제 `go1.23.12`; `go build -trimpath -o hoja-board-native-candidate.exe ./cmd/boardnative` (dual-board-windows / dual-native-launcher 계열 workflow), `package_hockey_field.py`가 `hoja-board-dual-provision.exe`로 이름만 바꿔 복사. 패커/난독화(UPX, garble) 없음, `-ldflags` 없음.
- 바이너리 내장 buildinfo: `-buildmode=exe -compiler=gc -trimpath=true CGO_ENABLED=1 GOOS=windows GOARCH=amd64 GOAMD64=v1 vcs.revision=e65a10f… vcs.time=2026-12-16T22:35:02Z vcs.modified=true`.
- PE: x64 console(subsystem 3), TimeDateStamp 0, **Authenticode 서명 없음**. 엔트로피 8.0 구간은 `.zdebug_info/.zdebug_loc/.zdebug_ranges/.zdebug_abbrev`(Go 기본 zlib 압축 DWARF)이며 코드 패킹 아님. `.symtab` 존재(심볼 미제거).

## 이전 버전과 비교 (정적)
| 항목 | 이전 673fc4f 빌드 | 현재 e65a10f 빌드 |
|---|---|---|
| SHA256 / 크기 | `542061e2…955d` / 8,748,544 | `c38a143d…846c` / 8,809,472 (+60,928) |
| Go / 플래그 / CGO | go1.23.12, -trimpath, CGO 1 | 동일 |
| 섹션 구성 | .text .rdata .data .pdata .xdata .zdebug_* .idata .reloc .symtab | 동일 |
| DLL 문자열 | ws2_32, advapi32, bcryptprimitives, winmm, iphlpapi, kernel32, ntdll, psapi, secur32, shell32 | 동일 |
| 서명 | 없음 | 없음 |
| 이 PC V3 | 12-14 생성 파일 현재까지 미격리 | 추출 6초 후 격리 |
- 주의: 이전 빌드는 12-15 Prepare에서 해시 검증만 했고 **실제 실행 기록은 없음**("시험 보드/P5 미실행"). "이전에 정상 실행된 버전"이 아니라 "탐지되지 않은 이전 빌드"임.
- 소스 차이 673fc4f..e65a10f (`native-broker`): 13파일 +832/−3, 비테스트 코드 약 340행. 신규 `usb_only.go`, `usb_only_windows.go`, `usb_only_startup.go`, `usb_only_other.go`: 명시 플래그 `--usb-only-trial`/`--usb-only-pair` 추가, 클라우드 경로 없는 USB 전용 코디네이터, 기존 DPAPI 저장·ADB 소유자 검증 재사용. `automatic_coordinator.go` 복귀 펜스 재확인 8행, `main.go` 플래그 상호배제, `broker.go`/`dual_broker.go` 분기 추가. **새 Windows API·새 DLL·새 외부 네트워크 대상·자기복제/지속성/권한상승 코드 없음.**

## 휴리스틱 오탐 가능 요인 (기존부터 존재하는 정상 기능)
- `crypt32!CryptProtectData/CryptUnprotectData` (CurrentUser DPAPI로 보드 토큰 저장) — 자격증명 탈취 계열 시그니처와 유사.
- `kernel32!OpenProcess(PROCESS_QUERY_LIMITED_INFORMATION|SYNCHRONIZE)` + `QueryFullProcessImageNameW` + `iphlpapi!GetExtendedTcpTable` — 승인된 adb.exe 소유 PID/경로/포트 검증용이지만 프로세스·연결 열거 패턴.
- `advapi32!ConvertStringSecurityDescriptorToSecurityDescriptorW`(소유자 전용 ACL 파일 생성), `MoveFileExW` 원자 교체.
- `crypto/tls` `InsecureSkipVerify:true` + `VerifyConnection`으로 인증서 DER SHA256 핀 고정(사설 P5 인증서), 127.0.0.1 ADB 포워드 TCP, stdin 파이프 프로토콜, HTTPS(Supabase 최소 중계).
- 미서명 + 콘솔 + Go 정적 바이너리 + 학교/교육 PC에서 낮은 평판(신규 해시).
- 추정: `Ekocit`은 진단명 형태상 패밀리/휴리스틱 계열로 보이나 AhnLab 공개 정의를 확인하지 못함 — 근거 아님.

## 남은 확인 (GPT/사용자)
1. GPT: CI run 49922289438 로그에서 브로커 빌드 단계·`vcs.modified=true` 원인(작업트리 변경 파일) 확인, 동일 커밋 재빌드 시 바이트 재현성 확인.
2. GPT: e65a10f 비테스트 변경 340행 코드 리뷰 결론(위 정적 판단 교차 검증).
3. 사용자/학교 IT: AhnLab 오진 신고(샘플 또는 해시 제출은 외부 전송이므로 사용자 결정), 학교 정책상 예외 여부는 학교 IT 권한. 에이전트는 예외 등록·비활성화·복원 하지 않음.
4. 장기: 서명된 빌드(코드 서명) 또는 `-ldflags "-s -w"` 비교 빌드로 탐지 변화 확인은 별도 승인 후보 작업.
5. 현장: 복원 파일 SHA256 재확인 전 실행 금지. 설치·페어링·경기는 HOLD 유지.


## GPT 독립 교차 검토 — 2026-12-17 KST (재현성 PASS / 현장 HOLD)

검토 범위: 원본 Windows CI 로그, 고정 Go 브로커 소스의 변경 비테스트 8개 파일 전체(345행 추가/2행 삭제), 관련 기존 ADB·TLS·DPAPI·fence 구현, 회귀 로그 및 별도 컴파일 전용 재현 감사. 기존 학교 키트/앱/운영판 변경 없음.

### 1. 원본 빌드 로그와 dirty 표시
- [원본 Windows CI 49922289438](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49922289438), Windows job 153863817293: `windows-2025` 이미지 `20261207.335.1`, Go 1.23.12 windows/amd64, CGO_ENABLED=1, GOAMD64=v1. 원래 checkout e65a10f 뒤 동일 저장소 별도 ref를 루트 아래 `launcher-source/`(1e4f826)와 `p5-source/`(94de67d)에 checkout. 고정 ref 빌드 명령은 `go build -trimpath -o "$d/hoja-board-hockey-candidate.exe" ./cmd/boardnative`. 두 디렉터리는 e65a10f의 .gitignore에 없음. 원본 로그에는 빌드 직전 git status가 없어 그 시점 tracked 파일 상태 자체를 과거 증거로 확정하지 않음.
- Go의 VCS status 구현은 git status --porcelain 출력이 비어 있지 않으면 dirty로 표시함: [Go 공식 소스](https://go.dev/src/cmd/go/internal/vcs/vcs.go). 컴파일 입력과 무관한 untracked 폴더로도 발생 가능.
- [독립 재현 감사 49947340677](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49947340677), job 153950242014: 별도 audit/hoja-broker-build-provenance-20261217 브랜치(워크플로 커밋 70d33553e30c14ada61a938b35d76f2cbab5bcd6), 원래 e65a10f 고정 checkout 및 원본과 동일한 보조 checkout·Actions 버전·runner image·Go 버전·build flags. 최초 checkout clean, 추가 checkout 이후와 마지막 상태 모두 **`?? launcher-source/`, `?? p5-source/`만 출력**, tracked/staged diff 검사 PASS. 동일 조건에서 두 차례 별도로 컴파일하고 파일 SHA/크기와 내장 buildinfo를 읽은 뒤 즉시 삭제. 결과물 실행·업로드·배포 없음.
- 감사 결과: 두 컴파일 모두 **8,809,472 bytes / SHA256 c38a143d061984faf4188d3891e142ef3ecf2b471f002e79430e19e360ff846c**, vcs.revision=e65a10f71f81846a0d679018923fa6aacebee24f, vcs.modified=true. 두 결과 간 일치 PASS, 원본 학교 키트의 해시와 일치 PASS. **재현된 dirty 표시는 보조 checkout 두 개로 설명되며, 소스 변조 가설을 지지하는 증거는 발견되지 않았다.** 과거 작업트리 전부를 직접 조사한 것은 아니나, 깨끗한 고정 소스에서 해당 바이너리를 바이트 단위로 재현했다는 것이 더 강한 출처 근거임.

### 2. 변경 코드 검토
비교: [673fc4f..e65a10f](https://github.com/xkdtndbrwk111-prog/teacher-tools/compare/673fc4ff79ef61559f60131d08031c7739e16b10...e65a10f71f81846a0d679018923fa6aacebee24f), native-broker 13파일(테스트 포함 +832/-3). 비테스트 8개 파일 대상:
- main.go: 명시적 USB-only 옵션 및 기존 옵션과 상호 배제, 기존 profile lock/pipe 사용.
- usb_only.go: 동일 credential, P5 boot 및 서버가 발급한 정확한 fence 검증; 단절 시 blocked transport, 신뢰 실패 시 terminal HOLD. 연결 복구는 동일 fence 검증 후 허용. 자동 명령 재전송 없음; 기존 journal/manager 사용. USB-only 경로에는 cloud factory를 생성하지 않음(단, 같은 바이너리의 다른 명시적 dual 모드에는 기존 Supabase 경로가 포함됨).
- usb_only_windows.go: 별도 절대 경로·canonical profile 이름 검사, 기존 DPAPI CurrentUser 저장/로드 및 기존 ADB owner·serial 검증 재사용. 보호된 board.dat/usb.dat 두 파일, 중간 실패 시 profile open 거절. 새 syscall/DLL 또는 외부 목적지 추가 없음.
- usb_only_startup.go, usb_only_other.go: 초기 identity 이외 명령 금지, 신뢰 실패 HOLD, Windows 이외 거절.
- broker.go, dual_broker.go: 위 명시적 분기 추가; 기존 dual pipe 경로 유지.
- automatic_coordinator.go: 복귀 직전 동일한 인증 상태를 연속 확인하고 알려진 fence만 허용, 이후 기존 returnFromMinimal이 boot 및 fence를 재확인. 평상시 cloud polling 또는 자동 replay 추가 없음.
- 교차 확인한 기존 helper: adb_owner_windows.go는 승인된 adb.exe PID·경로·SHA와 loopback listener 검증을 위한 읽기 권한만 사용, adb_socket_runner.go/adb_board_link.go는 허용된 ADB 요청과 고정 P5 포워드만 사용. board_link.go/client.go는 논리 TLS 주소 및 SHA256 cert pin, hostname/SAN, 유효기간 검사와 redirect 거부. store_windows.go DPAPI CurrentUser. go.mod 외부 모듈 require 없음.
- 원본 units job 153863817883: TestPinnedP5ProcessUSB 및 TestPinnedP5ProcessUSBOnly PASS, go test -race ./... 및 go vet 성공. Windows broker suite와 기존 CI smoke도 성공. **현장 V3 판정이나 전체 보안 감사의 대체 아님.**
- 리뷰 판단: 이번 변경에서 악성 행위(임의 파일 수집·외부 전송·지속성·권한 상승 또는 보안 설정 변경)를 새로 추가한 근거를 찾지 못함. 전체 기존 코드/컴파일러/호스트의 안전성을 증명하거나 탐지 분류를 확정한 것은 아님. 보완 노트(별도 개발 검토): `usb-only-pair` 설명의 "non-secret inputs" 표현은 일회 코드까지 포함하므로 적절하지 않음; 실제 코드 보호 유지. 두 파일의 부분 저장은 fail-closed이나 정식판 전 명시 복구 절차 필요. 이번 탐지에 대응하기 위한 코드 변경은 하지 않음.

### 3. 판정과 다음 관문
- 출처/동일성 및 비교 코드 검토: PASS(위 명시 범위). 오탐 가능성을 뒷받침하는 근거가 크게 강화됨. **V3 오탐 확정 / 실행 허용은 NOT CONFIRMED.**
- AhnLab 공식 [오진 신고 안내](https://ask.ahnlab.com/hc/ko/articles/900002412366): 의심되는 샘플의 공식 접수·분석 결과를 통해 판정. 학교 IT 권한/사용자 승인에 따라 제출할 것. 이번 감사에서 AhnLab/외부 분석 사이트에 파일이나 해시를 제출하지 않았고 V3 설정·격리·복원·예외 변경 없음. 앞서 제안된 탐지 변화 목적의 별도 바이너리 수정/패킹/심볼 제거 비교는 본 감사에서 추진하지 않고 정상 보안 검토를 우선함.
- 학교 현장 HOLD 지속. 신규 브로커 부재/재격리 추정은 기존 Claude Code 기록 그대로이며 현장 재확인하지 않음. 정상 보안 검토 및 승인 전 복원/설치/페어링/실경기 실행 금지.
