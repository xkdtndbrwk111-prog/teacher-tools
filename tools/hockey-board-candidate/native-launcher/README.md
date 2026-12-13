# 에어하키 호자보드 네이티브 통합 후보 (Claude) — 배포판 아님

브랜치 `claude/hockey-board-native-20261214`, 기반 Codex 보드 후보 `e6c1902`(76 시험판 `e70d66a` 위).
Codex 브랜치, 76 퍼즐버블 파일, 기존 퍼즐버블·에어하키 키트는 수정하지 않았다.

## 구조
- `patch_hockey_launcher.py`: 76 `patch_native_launcher.py` 결과에 에어하키 층을 추가. 76의 파이프·브로커·연결 대화상자를
  정확한 단일 치환으로 복사해 `HojaHockeyPipe`/`HojaHockeyEmbeddedBroker`/`HojaHockeyPairDialog` 생성.
  - 별도 메시지 종류 `hoja-hockey-native-request/reply`, 별도 페어링 이벤트, 별도 리소스 `Hoja.NativeBoard.HockeyBroker`,
    별도 추출 폴더 `hockey-native-broker/<sha256>`, 별도 프로필 `hockey-native-profile`.
  - `open`은 `air-hockey`, 짝수 2~20명, 90000ms만 허용. 나머지 명령 검증은 76 파이프와 동일.
  - 활성 조건: 컴파일 정의 `NATIVE_HOCKEY_CANDIDATE` + 격리 루트의 `hockey-candidate.flag`. 웹페이지에서 켤 수 없음, 트레이 항목은 플래그가 있을 때만.
  - 신뢰 표시 `__hojaHockeyCandidate`는 `http://127.0.0.1:17439/` 최상위 문서에만 네이티브가 주입.
- `build-hockey-pilot.py`: 76 시험판 대시보드 결과 + 표시가 있을 때만 실행되는 하키 블록 1개(Codex `hockey-board.js`, `hockey-native-adapter.js`,
  `hockey-workspace.js`, `hockey-webview-bootstrap.js`(메시지 종류만 치환), 기존 오프라인 QR 번들, "에어하키 시험" 버튼·대화상자).
- TLS 핀·보드 인증·명령 저널·방/리비전 검증은 Codex 브로커(`../native-broker`) Go 코드 그대로.
- `hockey-ci-steps.cs.txt`: CI 전용(GITHUB_ACTIONS + 플래그) 대시보드 조작 단계. `hockey-real-host-e2e.mjs`: 실제 P5·게임 호스트·가상 학생 드라이버.
- 키트: `Run-Hockey-Isolated.ps1`, `HOCKEY_FIELD_README.md`, `package_hockey_field.py`, `hockey_overlay_inventory.py`, `hockey-overlay-smoke.ps1`.

## 검증 결과 (2026-12-14)
- [CI 49128982777](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49128982777) @ `269e706`: units, hockey-launcher, 실제 서버 E2E 2명·20명 모두 SUCCESS (Windows Server 2025 runner, 실제 WebView2 런처·브로커).
  20명은 이전 실행 49122784093(`ed210c0`), 49124329864(`9594eb1`)에서도 통과. 2명 초기 실패는 시험 순서 문제(보드 시계 확인 전에 계획된 끊김을 실행)였고 `269e706`에서 수정.
- [시험 키트](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49128982777/artifacts/16682591373) `hockey-board-isolated-field-kit-NOT-RELEASE`, 12.7MB, sha256 `c163ac66…20d3`(ZIP), 14일 보존.
- 로컬: Codex JS 13/13, 브로커 `go test` 통과, Chrome 모의 페어링 후 재마운트 확인(Windows 검증 아님).

## 재현
- CI: `.github/workflows/hockey-board-native-candidate.yml` (브랜치 push 또는 workflow_dispatch).
  - `hockey-launcher` (windows-2025): 런처 컴파일(퍼즐버블·하키 브로커 둘 다 리소스), 하키 꺼짐/켜짐 스모크, 수정 없는 76 퍼즐버블 스모크 2종, 키트 포장·업로드.
  - `hockey-real-host-e2e` (windows-2025, 2명·20명): P5 `7bbbde4`(`hoja_ci_windows hockeyclass`), 게임 `1d45f90`(`serve-hockey-class-pool`),
    키트 런처가 실제 대시보드 버튼으로 진행: 페어링 승인 → 경기 개설 → 대기실 → QR(PNG를 jsQR로 해독해 학생 입장) → 준비 → 시작 →
    실시간 시계 → 재접속 전용 QR → 학생 끊김 시 '재접속 대기'·재접속 후 재개 → 경기 중 P5 재시작(중단 중 화면 숨김, 재시작 후 실시간 복귀) →
    확정 결과 → 결과 후 P5 재시작(중단 중 숨김, 같은 결과 복원) → 정상 종료.
- 로컬(Mac) 빌드: Python 3.9는 76 패치의 긴 줄을 못 읽어 `run_py.py`로 실행. 교차 빌드는 Windows 검증이 아니다.
- CI 로그는 관리자 권한이 필요해 실패 원인은 check-run annotation(`::error`)으로 남긴다.

## 남은 장애 요인
- 실제 Windows 교실 PC·학교 LAN·실제 휴대폰 QR 스캔·S25/Flip5 서버폰 미검증(Actions Windows runner + 같은 러너의 가상 학생만).
- 가상 학생은 골을 넣지 않아 라이브 점수 변화는 대개 0:0(결과 문구에 점수 변화 관측 여부 표시). 결과는 시간 종료 무승부.
- 이름·학급 색·토너먼트는 서버 계약 전이라 비활성(번호 표시). 명부 연결은 GPT 담당.
- 76 시험판과 같은 정식 서명·설치판·자동 업데이트 경로 없음. 퍼즐버블과 하키를 동시에 켠 상태의 실제 서버 시험은 미실시(각각 별도 브로커·프로필·페어링).
