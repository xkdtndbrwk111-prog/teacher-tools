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
