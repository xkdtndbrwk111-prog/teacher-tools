# HOJA 보드 Windows 정식 설치 구조 검토 (2026-12-21)

검토 문서 · 코드·빌드 변경 없음 · NOT RELEASE

목적(PO): "V3의 탐지를 피하기 위한 변경이 아니라, 정상 소프트웨어로서 투명하고 검증 가능한 배포 구조를 만드는 것."
이 문서는 V3 설정 변경이나 탐지 회피를 다루지 않는다. 브로커의 기능과 보안 계약(승인 ADB 인벤토리 digest, OS RSA, 일회용 코드/휴대폰 승인, 시리얼 고정, DPAPI 프로필)은 그대로 둔다.

표기: **[사실]** 코드·CI·보존본에서 확인한 것 (출처 표기). **[가설]** 확인되지 않은 추정. **[제안]** 이 검토의 권고.

---

## 1. 현재 구조 (사실)

### 1.1 키트와 실행 경로
- **[사실]** 키트는 CI 아티팩트 zip이다 (`usb-auto-private-relay-windows.yml`). 구성은 `payload/bin`(런처 `HOJA-Native-Launch-Lab.exe`, `HOJA-Native-Server.exe`, WebView2 DLL 3개, LICENSE), `payload/local/TeacherToolsLocal/*`, `field-inventory.json`, `Run-Dual-Isolated.ps1` 등이다.
- **[사실]** `Run-Dual-Isolated.ps1 -Stage Prepare`의 동작:
  - payload 전체를 `field-inventory.json`의 크기·SHA-256과 대조한다. 재분석 지점(reparse point)은 거부하고, 목록에 없는 파일이 있으면 실패한다.
  - `%TEMP%\hoja-webview-lab-<guid32>`를 현재 사용자 전용 ACL로 만들고 `bin`, `local`을 복사한다.
  - `-Stage Run`은 같은 검사를 다시 한 뒤 `bin\HOJA-Native-Server.exe`와 `bin\HOJA-Native-Launch-Lab.exe`를 `Start-Process`로 띄운다. 이때 `LOCALAPPDATA`, `HOJA_LAB_ROOT`를 trial root로 바꾼다.
  - 교사는 이 PS1을 직접 실행한다 (`DUAL_FIELD_README.md`).

### 1.2 브로커 실체화 (`tools/multigame76/native-embedded-broker.cs`, 하키판은 `patch_hockey_launcher.py`가 이름만 바꿈)
- **[사실]** 런처 안에 manifest resource로 브로커 두 개가 들어 있다: `Hoja.NativeBoard.Broker`, `Hoja.NativeBoard.HockeyBroker`.
- **[사실]** `Materialize(root)`의 순서:
  1. root 재분석 검사(`Plain`)
  2. resource SHA-256 계산
  3. `<root>\hockey-native-broker\<sha>\` 생성(각 단계 Plain)
  4. 실행 파일이 없으면 `<guid>.tmp`에 쓰고 Flush 후 다시 읽어 해시 대조
  5. `File.Move` → `hoja-board-native-candidate.exe`
  6. `Verify(exe)`
- **[사실]** `Verify(exe)`가 확인하는 것:
  - 파일 이름, 디렉터리 이름 = resource sha, 부모 이름이 고정 문자열인지
  - root·부모·sha 디렉터리·exe 전부 재분석 지점이 아닌지
  - 파일 내용 SHA-256 = resource SHA-256
- **[사실]** 파이프(`native-webview-pipe.cs:123`)는 브로커 child를 시작할 때마다 `Verify`(듀얼판은 `HojaHockeyEmbeddedBroker.Verify`)를 다시 부른다. 무결성 기준(expected sha)은 **런처 바이트 자체**다.

### 1.3 보존본 A/B (`C:\Users\kkokk\HOJA-field-20261219\preserve-v3-20261221`, 읽기만 함)

| | A 오전 (bdd60226) | B 오후 (cd570f8a) |
|---|---|---|
| 런처 SHA-256 | cea8c7db… | 179242d1… |
| 내장 브로커 SHA-256 (두 resource 동일) | cac33e0c… (9,118,208 B) | 9624241d… (9,124,864 B) |
| HOJA-Native-Server.exe | 5d48bae9… | 5d48bae9… (동일) |
| Authenticode | 런처·서버 NotSigned | 런처·서버 NotSigned |
| WebView2 DLL 3개 | Microsoft 서명 Valid | 동일 |
| V3 | 탐지 없음 | 실체화 순간 브로커 격리 (Trojan/Win.Ekocit.C5537895) |

- **[사실]** 두 inventory의 `launcherBlob`은 같다(c93bd0af). 그런데 런처 SHA는 다르다. 브로커가 resource로 들어 있어서, 브로커만 바뀌어도 런처 바이트가 바뀐다.
- **[사실]** 같은 브로커 바이트가 런처 안에 두 번 들어 있다(약 9.1 MB × 2). 런처 18.8 MB 중 대부분이 이것이다.
- **[사실]** 브로커 빌드는 재현 가능하다. `go 1.23.12` + `-trimpath`로 GOCACHE를 분리해 두 번 빌드하고 일치를 게이트로 건다(KIT.REPRO_BROKER).
- **[사실]** 런처 빌드는 재현 불가능하다. `csc v4.0.30319`에는 `/deterministic`이 없어 PE 타임스탬프가 들어간다. 워크플로도 "Recorded, not gating"으로 경고만 남긴다(KIT.REPRO_LAUNCHER). 따라서 "CI는 이미 재현 가능"이라는 전제는 **브로커에만** 맞다.

### 1.4 탐지 원인 (가설, 구분 불가)
- **[가설 H1 평판]** B 브로커는 새 해시의 미서명 실행 파일이라 평판이 없다. A는 같은 구조인데 탐지되지 않았으므로, 구조만으로는 설명되지 않고 특정 바이트·점수 쪽에 무게가 있다.
- **[가설 H2 행위]** "미서명 exe가 사용자 쓰기 가능 경로(%TEMP% 아래)에 다른 exe를 써서 바로 실행"은 드로퍼와 같은 모양이다. 휴리스틱 점수에 더해졌을 수 있다.
- **[가설 H3 내용]** 브로커가 하는 일 자체(ADB 소켓, TCP 테이블·프로세스 경로 조회, DPAPI)가 특징점이 됐을 수 있다.
- 벤더 답변 없이는 셋을 구분할 수 없다. **[제안]** AhnLab 공식 오진 신고 채널에 B 브로커 해시(9624241d…)와 출처를 제출한다. 출처는 공개 커밋, CI run 50708602965, 재현 빌드 기록이다. 이것은 회피가 아니라 정상 절차다.

---

## 2. 브로커: 설치 파일 vs 실행 시 실체화

### 2.1 비교

| 기준 | 실행 시 실체화 (현재) | 설치된 일반 파일 (제안) |
|---|---|---|
| 출처 | 실행 파일이 런처 내부에 숨어 있어 디스크 검사·서명 검사 대상이 실행 직전에야 생김 | 키트·설치본에 보이는 파일. 해시·서명을 설치 전에 누구나 확인 가능 |
| 무결성 | expected sha = 런처 resource. 시작마다 Verify | expected sha = 런처에 빌드 시 박은 상수(또는 서명된 manifest). 시작마다 Verify (동등) |
| 갱신 | 브로커만 바뀌어도 런처 전체가 새 바이트 | 바뀐 파일만 교체 |
| 실패 복구 | 실체화 실패(격리 포함) 시 브로커 없음. 재시도하면 같은 파일을 다시 씀 | 설치 단계에서 실패가 드러남. 실행 중에는 쓰기 없음 |
| 서명 | 내장 브로커는 서명해도 런처가 다시 쓴 사본을 실행 | 배포된 그 파일이 그대로 실행됨. 서명이 실행 시점까지 유지 |

**[제안]** 브로커를 설치된 일반 파일로 배포하고, 실행 시 실체화(쓰기 후 실행)는 없앤다.

### 2.2 같은 무결성을 유지하는 방법 (제안)
- 런처 빌드 시 브로커 SHA-256을 **상수로 컴파일**한다. 지금의 resource 해시와 같은 신뢰 기준이고, 런처 바이트가 기준이라는 점도 같다.
  - 대안: 서명된 `manifest.json`. 서명 도입 뒤에 검토한다.
- 기존 검사를 그대로 둔다:
  - 고정 경로: 런처와 같은 버전 디렉터리의 `bin\hoja-board-native.exe`.
  - 모든 상위 디렉터리와 exe의 재분석 지점 거부(`Plain`).
  - 일반 파일 여부, 크기 상한, 내용 SHA-256 일치.
  - 시작마다 Verify(현행 파이프 호출 유지).
- 확인과 실행 사이에 파일이 바뀌는 문제(TOCTOU) 축소:
  - **[제안]** Verify부터 `Process.Start`까지 브로커 파일을 `FileShare.Read`(쓰기·삭제 공유 거부) 핸들로 열어 둔다.
  - **[가설]** 이 핸들이 있어도 이미지 로드(실행)는 허용될 것이다. 설계 전에 CI 테스트로 확인해야 한다.
- 교체된 브로커(해시 불일치), 링크된 경로, 추가 파일이 있으면 시작을 거부하고 지금처럼 이름 붙은 단계 + 교사용 문구로 보고한다.
- 브로커가 하는 검사(승인 adb digest, 소유자 확인 등)는 변경하지 않는다.

---

## 3. 설치 위치

| 위치 | 관리자 권한 | 쓰기 가능 주체 | 학교 보안과의 관계 |
|---|---|---|---|
| `%LOCALAPPDATA%\Programs\HOJA\` (사용자별) | 불필요 | 해당 사용자 프로세스 전부 | 교사 계정에 관리자 권한이 없어도 설치 가능. 단, AppLocker 기본 규칙은 Program Files·Windows만 실행 허용하므로 그런 PC에서는 실행 차단될 수 있음 |
| `%ProgramFiles%\HOJA\` (기기 전체) | 필요 | 관리자만 | 무결성은 더 강함. 학교 전산 담당이 배포(MSI·GPO)해야 함 |
| `%TEMP%\…` (현재 trial) | 불필요 | 사용자 | 임시 폴더 실행은 정상 설치로 보기 어렵고 정리 도구에 지워질 수 있음 |

- **[사실]** AppLocker 기본 규칙의 범위는 Microsoft 문서 기준이다.
- **[가설]** 실제 학교 PC가 AppLocker/SRP/WDAC를 쓰는지, 실행 정책이 무엇인지는 모른다. 현장 확인이 필요하다(6.3).
- **[제안]** 두 가지 경로를 같은 레이아웃으로 둔다.
  - 기본은 사용자별 `%LOCALAPPDATA%\Programs\HOJA\`.
  - 전산 담당이 있는 학교에는 같은 레이아웃의 기기 전체 설치(`%ProgramFiles%\HOJA\`)를 제공한다.
- 데이터(프로필, 로그)는 실행 파일과 분리해 `%LOCALAPPDATA%\HOJA\data\`에 둔다.
  - **[사실]** 프로필은 DPAPI CurrentUser로 보호된다(`store_windows.go`). 따라서 기기 전체 설치에서도 데이터는 사용자별이다.

제안 레이아웃:
```
%LOCALAPPDATA%\Programs\HOJA\
  current.json                    ← 활성 버전 포인터 (버전 id + 런처 SHA)
  versions\1.67.0-cd570f8a\
    bin\HOJA-Native-Launch-Lab.exe
    bin\hoja-board-native.exe     ← 설치된 브로커 (실체화 없음)
    bin\HOJA-Native-Server.exe
    bin\Microsoft.Web.WebView2.*.dll, WebView2Loader.dll
    web\…                         ← 현재 local/TeacherToolsLocal 내용
    inventory.json                ← 파일별 크기·SHA-256 (현 field-inventory 형식)
  versions\1.66.75-bdd60226\      ← 직전 버전 (롤백용, 최대 2개 유지)
%LOCALAPPDATA%\HOJA\data\
  dual-native-profile\, logs\, …  ← 버전과 무관, 사용자 전용 ACL
```

---

## 4. 설치 도구, 갱신, 롤백, PS1

### 4.1 설치 도구
| | zip + PS1 (현재) | 사용자별 설치 exe (Inno Setup `PrivilegesRequired=lowest` 등) | MSI (WiX) |
|---|---|---|---|
| 관리자 | 불필요 | 불필요 | 기기 전체는 필요, 전산 배포(GPO/Intune)에 적합 |
| 실행 정책 영향 | PS1은 `Restricted`/`AllSigned` 정책에서 막힘 | 없음 | 없음 |
| 서명 | PS1도 Authenticode 서명 필요 | 설치 exe 1개 서명 | MSI 서명 |
| 제거·바로가기 | 수동 | 시작 메뉴·제거 등록 | 표준 |

**[제안]** 단계별로 간다.
1. 1단계는 지금처럼 zip을 쓰되, 실행 시 실체화를 없앤 레이아웃으로 바꾼다.
2. 2단계에서 서명된 사용자별 설치 exe를 만든다.
3. 전산 배포 요구가 있으면 같은 페이로드로 MSI를 추가한다.

### 4.2 원자적 갱신과 롤백 (제안)
1. 새 버전을 `versions\<new>\`에 풀고, 전체 inventory 대조와 서명 확인을 통과해야 다음으로 간다. 실패하면 디렉터리를 지우고 현재 버전을 유지한다.
2. 포인터를 바꾼다: `current.json.tmp`를 쓰고 Flush한 뒤 `File.Replace`(또는 `MoveFileEx(REPLACE_EXISTING|WRITE_THROUGH)`)로 교체한다. 실행 중인 exe는 덮어쓰지 않는다. 버전 디렉터리를 나누는 목적이 이것이다.
3. 다음 시작부터 새 버전을 쓴다. 시작 자가점검(브로커 Verify, 서버 시작, 보드 ready)이 실패하면 포인터를 직전 버전으로 되돌리고 교사용 문구를 보여 준다.
4. 프로필 형식이 바뀌는 버전이면 전환 전에 `data\backup\<old>\`에 복사한다. 롤백할 때는 이 사본을 쓴다. **[사실]** 현재 프로필에는 버전 필드가 있다(journal `Version:1` 등).

### 4.3 PS1의 위치
- **[제안]** 교사 실행 경로는 시작 메뉴 바로가기 → 런처로 바꾼다. 지금 PS1이 하는 일은 런처나 설치기로 옮긴다:
  - trial root·flag 설정은 `data\` 아래 설정 파일로 옮긴다.
  - 파일 대조는 설치기와 런처 자가점검이 맡는다.
  - ACL 설정은 설치기가 맡는다.
- `Run-*-Isolated.ps1`은 CI·개발용 격리 실험 도구로만 남긴다(배포본에서 제외).

---

## 5. 코드 서명

### 5.1 서명 대상
- 런처, 브로커, 서버, 설치 exe/MSI는 반드시 서명한다. PS1을 배포본에 남긴다면 PS1도 서명한다. 모두 RFC 3161 타임스탬프를 붙인다.
- WebView2 DLL은 이미 Microsoft 서명이다 **[사실]**.
- 서명은 빌드 뒤 단계로 둔다. 재현성 비교는 **서명 전 바이트**로 하고, inventory에는 서명 전 SHA와 서명 후 SHA를 둘 다 기록한다.

### 5.2 OV와 EV (구매 전 재확인 필요)
- **[사실, 공개 기준]** 2023년 6월부터 코드 서명 인증서(OV 포함)의 개인 키는 하드웨어(토큰/HSM)에 보관해야 한다. GitHub 호스티드 러너에는 토큰을 꽂을 수 없으므로, CI 서명에는 CA의 클라우드 HSM 서명 서비스가 필요하다. 그렇지 않으면 소유자가 로컬에서 서명해야 한다.
- **[사실, Microsoft 발표 기준]** 2024년부터 SmartScreen은 EV 인증서에 즉시 평판을 주지 않는다. 즉 OV와 EV의 평판 차이가 줄었다.
- **[가설]** 비용은 대략 연 수십만 원대(OV)에서 그 이상(EV) 수준이며, 토큰·클라우드 서명 비용이 따로 든다. CA와 국가별로 차이가 크다. Microsoft의 클라우드 서명 서비스는 지역·조직 자격 제한이 있어 한국 개인·소규모 조직이 쓸 수 있는지 확인이 필요하다.
- **[제안]** 먼저 OV로 시작한다. 클라우드 HSM 서명을 CI의 별도 승인 단계(environment 보호)에 둔다.
- 결정이 필요한 것: **인증서 명의**(개인 또는 단체, 배포 주체와 일치해야 함), 키 보관 책임자, 갱신 담당. 이것은 PO 결정 사항이다.

### 5.3 한계
- 서명은 출처를 보증할 뿐 탐지가 없음을 보증하지 않는다. 서명된 파일도 휴리스틱·평판으로 탐지될 수 있다.
- 평판은 같은 인증서로 배포한 이력이 쌓여야 생긴다.
- 서명 뒤에도 V3 탐지가 나오면 오진 신고로 처리한다. 회피 목적의 변경은 하지 않는다.

---

## 6. 바뀐 것만 다시 빌드하기, 이전 계획, 시험

### 6.1 바이트 동일성 (제안)
- 브로커를 런처에서 꺼낸다(2장). 그러면 브로커 변경이 런처 바이트를 바꾸지 않는다. **[사실]** A→B에서 런처 소스(launcherBlob)는 같았는데 런처 SHA가 바뀌었다.
- 런처를 결정적 빌드로 바꾼다. Roslyn `csc /deterministic`(.NET Framework 4.8 대상)으로 옮기면 PE 타임스탬프가 고정된다 **[가설: 런처 소스 변경 없이 컴파일러만 교체 가능한지 CI로 확인 필요]**. 그 전까지는 런처 소스 해시를 키로 이전 서명본을 재사용한다(내용 주소 캐시).
- 서버(`HOJA-Native-Server.exe`)는 이미 A/B 동일하다 **[사실]**. 기준 zip에서 그대로 가져오는 현재 방식을 유지한다.
- 키트 inventory에 파일별 "이전 키트와 동일/변경" 표시를 남긴다. 변경 파일만 새 서명과 새 평판 대상이 된다.

### 6.2 이전 계획
- **0단계 (코드 변경 없음)**
  - A/B 보존본은 그대로 둔다.
  - B 브로커를 오진 신고한다.
  - 학교 PC 정책을 조사한다(6.3).
- **1단계 (서명 없이 구조만)**
  - 브로커를 `bin\hoja-board-native.exe` 파일로 배포한다.
  - 런처는 컴파일된 SHA 상수로 Verify하고, 실체화 코드를 제거한다.
  - 런처 안의 브로커 resource 2개도 제거한다(런처 약 18 MB → 약 0.5 MB 예상 **[가설]**).
  - 키트는 아직 zip + 현 inventory 형식이다.
  - 기존 trial root와 profile 처리:
    - 같은 사용자라면 DPAPI 프로필을 그대로 복사해 쓸 수 있다 **[가설: journal owner가 자격증명 해시라 경로와 무관할 것, 테스트 필요]**.
    - 안 되면 USB 자동 등록으로 다시 등록한다(이미 검증된 경로).
- **2단계**
  - 런처·브로커·서버·설치 exe에 OV 서명을 한다.
  - `%LOCALAPPDATA%\Programs\HOJA\versions\…` + `current.json` 레이아웃과 시작 메뉴 바로가기를 만든다.
  - PS1은 교사 경로에서 뺀다.
- **3단계**
  - 결정적 런처 빌드를 한다.
  - 필요하면 전산 배포용 기기 전체 MSI를 만든다.

### 6.3 시험
- **CI**
  - 레이아웃: 브로커 파일 SHA = 런처 상수인지.
  - 거부: 브로커 교체, 재분석 지점(디렉터리·파일), 추가 파일, 누락 → 이름 붙은 단계로 거부되는지.
  - 시작마다 Verify가 호출되는지.
  - `FileShare.Read` 핸들을 쥔 채 실행이 가능한지(2.2 가설 확인).
  - 갱신: 새 버전 설치 중 실패 → 현재 버전 유지. 포인터 교체 뒤 자가점검 실패 → 자동 롤백. 실행 중 갱신은 다음 시작에 반영되는지.
  - 서명: `Get-AuthenticodeSignature` = Valid. 서명 전 바이트 재현성 게이트(브로커, 결정적 런처 도입 후 런처).
  - 비관리자 계정으로 사용자별 경로에서 실행하는 스모크.
  - 기존 회귀(KIT-RUN-AFTER-COMMIT, D5/D8, USB 등록)를 유지한다.
- **현장 (학교 PC, V3 실시간 검사 켠 상태 그대로)**
  - 설치, 첫 실행, 브로커 시작, 재시작, 갱신, 롤백을 차례로 해 보고 V3 이벤트 로그를 기록한다.
  - 실행 정책(`Get-ExecutionPolicy -List`), AppLocker/SRP 적용 여부, `%LOCALAPPDATA%\Programs` 실행 허용 여부를 확인한다.
  - 다운로드 시 SmartScreen 표시를 확인한다.
  - 관리자 권한이 없는 교사 계정에서 확인한다.

---

## 6A. 로컬 빌드·시험과 해시 기록 (CI 증명 대체)

배경(PO, 2026-12-21): GitHub Actions 실행 시간이 거의 소진되었고 계정 artifact 저장 한도도 이미 찼다. 이후 빌드·시험은 로컬에서 하는 것을 기본으로 한다.

**[사실]** 지금까지는 다음을 CI가 증명했다:
- run id와 커밋 SHA
- 브로커 재현 빌드 일치(KIT.REPRO_BROKER)
- `HOJA_KIT` notice: 런처, 브로커 resource, inventory SHA
- GitHub artifact digest. 보존 README에 "ZIP SHA256 = GitHub digest"로 기록되어 있다.

로컬 빌드에는 이런 제3자 기록이 없다. 그래서 아래 기록을 남겨 "이 바이트가 이 소스에서 나왔다"를 나중에 누구나 다시 확인할 수 있게 한다.

### 6A.1 빌드 환경 고정 (제안)
- 깨끗한 checkout에서만 빌드한다. 별도 worktree를 쓰고 `git status --porcelain`이 비어 있어야 한다. 기록하는 것은 커밋 SHA 하나다.
- 도구 버전을 기록하고 일치를 확인한다:
  - Go 1.23.12. CI와 같은 버전이고 `go version` 출력을 기록한다. `GOFLAGS`, `CGO_ENABLED`, `GOOS/GOARCH`를 명시한다.
  - `csc` 경로와 버전.
  - Python, Node 버전.
  - 기준 zip `HOJA-NativeOnly-1.66.75.zip`의 SHA-256 25dac8c7…. 워크플로가 이미 대조하는 값이다.
- 빌드 스크립트는 워크플로의 PowerShell 단계를 그대로 옮긴 로컬 스크립트 하나로 만든다. 별도 로직을 만들지 않는다. CI와 로컬이 같은 명령을 쓰게 하기 위해서다.

### 6A.2 재현성 확인을 로컬에서
- 브로커는 GOCACHE를 분리해 두 번 빌드하고 SHA 일치를 게이트로 둔다(현 CI와 동일).
- 가능하면 **다른 PC 또는 다른 사용자 계정에서 한 번 더** 빌드해 같은 SHA가 나오는지 본다. 같은 커밋과 같은 Go 버전이면 바이트가 같아야 한다. 일치하면 단일 PC 변조에 대한 독립 확인이 된다.
- 런처는 결정적 빌드(6.1)를 도입하기 전까지 재현되지 않는다 **[사실]**. 그동안은 런처를 빌드한 PC와 사람, 빌드 시각을 기록하고, 런처 소스가 바뀌지 않았으면 이전에 기록된 런처를 그대로 재사용한다.

### 6A.3 빌드 기록 파일 (제안 형식)
키트마다 `build-record.json`을 만들어 키트와 함께 보관한다. CI artifact를 쓰지 않으므로 보존본 폴더처럼 로컬과 별도 백업에 둔다.
```json
{
  "kind": "hoja-local-build-record-v1",
  "commit": "<40 hex>", "treeClean": true,
  "builtBy": "<담당자 이름 또는 역할>", "machine": "<PC 식별 이름>", "builtAt": "<ISO-8601>",
  "tools": {"go": "go1.23.12 windows/amd64", "csc": "4.0.30319…", "python": "…", "node": "…"},
  "baselineZipSha256": "25dac8c7…",
  "files": [{"path": "bin/hoja-board-native.exe", "bytes": 0, "sha256": "…", "reproducedBy": ["<PC1>", "<PC2>"], "sameAsPrevious": true}],
  "tests": [{"id": "ROOM-CANCEL-WIRE", "result": "PASS"}],
  "kitZipSha256": "…"
}
```
- `files`는 지금의 `field-inventory.json`과 같은 형식(path, bytes, sha256)이다. 런처의 자가점검과 설치기 대조는 이 값을 그대로 쓴다.
- 시험 결과는 지금처럼 `HOJA_RESULT <ID> PASS|FAIL` 줄을 로그에서 모아 넣는다. 통과하지 않은 시험을 PASS로 적지 않는다. 돌리지 못한 시험은 `NOT_RUN`으로 적는다.

### 6A.4 기록을 위변조로부터 지키기
- **[제안]** `build-record.json`의 SHA-256을 리포지토리에 커밋한다. 예: `docs/builds/<date>-<commit>.json`에 기록 전체를 커밋하거나, git 태그 메시지에 해시를 넣는다. 그러면 "그날 기록된 값"이 git 이력으로 고정된다. 커밋 push는 Actions 실행 시간을 쓰지 않는다. 단, 그 경로가 워크플로 트리거에 걸리지 않는지 먼저 확인한다.
- 코드 서명을 도입하면 서명 단계가 기록을 대신 증명하는 장치가 된다(5장). 서명 직전에 `build-record.json`의 SHA를 재현성 확인과 함께 다시 대조하고, 서명 후 SHA도 기록에 추가한다.
- 서명 전에는 기록에 개인 키 서명이 없다. 따라서 무결성의 근거는 (1) git에 고정된 해시와 (2) 독립 재빌드 일치, 이 둘뿐이다. 이 한계를 보고서에 그대로 적는다.

### 6A.5 로컬 시험 범위
- Go: Windows 전용 시험(`*_windows_test.go`, ADB 에뮬레이터 포함)과 일반 시험을 `go test ./...`로 돌린다. Linux 시험은 WSL이 있으면 돌리고, 없으면 `NOT_RUN`으로 기록한다.
- Node: `node --test`로 보드 UI 시험을 돌린다. Node가 지금 로컬에 없으므로 설치가 필요하다 **[사실: 이 세션 PC에 Go·Node 없음]**.
- 런처: csc 컴파일, 패처 실행, `check_*.py`를 돌린다. 이 부분은 지금도 로컬에서 하고 있다.
- 키트 스모크(`Run-Dual-Isolated.ps1 -Stage Prepare/Run`, overlay smoke)는 CI 러너처럼 실행 이력이 없는 **별도 시험 계정이나 VM**에서 돌린다. 담당자 본인의 실제 프로필에서는 돌리지 않는다.

## 7. 요약 권고
1. 실행 시 실체화(쓰기 후 실행)를 없애고, 브로커를 보이는 설치 파일로 배포한다. 무결성은 런처에 컴파일된 SHA와 현행 Plain·해시·시작마다 Verify로 같은 수준을 유지한다.
2. 기본 설치는 사용자별 `%LOCALAPPDATA%\Programs\HOJA\versions\<id>\` + 원자적 포인터로 하고, 직전 버전을 롤백용으로 보관한다. 데이터는 `%LOCALAPPDATA%\HOJA\data\`로 분리한다. 기기 전체 설치는 전산 배포 선택지로 둔다.
3. 런처·브로커·서버·설치기에 OV 서명과 타임스탬프를 넣는다. CI에서는 클라우드 HSM을 쓰고, 명의와 키 책임자는 PO가 결정한다. 서명은 탐지 없음을 보장하지 않는다.
4. 브로커를 분리하고 런처를 결정적 빌드로 바꿔, 바뀐 파일만 새 바이트가 되게 한다.
5. 지금 할 수 있는 것은 B 브로커 오진 신고와 학교 PC 정책 조사다.
6. CI 대신 로컬에서 빌드·시험한다. 깨끗한 checkout, 도구 버전 고정, 브로커 이중(가능하면 다른 PC) 재현 빌드를 거치고, `build-record.json`을 만들어 그 해시를 git에 고정한다. 서명을 도입하면 서명 단계에서 다시 대조한다.
