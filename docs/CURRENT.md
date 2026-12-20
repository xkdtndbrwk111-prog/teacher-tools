# HOJA CURRENT — 현재 작업 상태
갱신: 2026-12-20 KST · 정식 배포 HOLD.

[AGENTS](../AGENTS.md) · [통합 지도](HOJA_INTEGRATION_MAP.md) · [HISTORY](HOJA_MULTIGAME_HANDOFF.md) · [12/20 압축 전 원문](CURRENT_ARCHIVE_20261220.md) · [12/17 보관본](CURRENT_ARCHIVE_20261217.md) · [12/16 보관본](CURRENT_ARCHIVE_20261216.md). CURRENT는 최신 상태와 다음 작업만 관리한다. 과거 기록의 다음 작업은 현재 지시가 아니다.

## 1. 최신 PO 범위 및 담당
- **게임센터: 21명+봇 및 22인 종합 실기 시험 준비까지만.** 21명 홀수 대진에 봇 지원 필요. 새 게임/정식 배포/다학급 확장 착수 보류. [당면 실행 계획·시험표](HOJA_GAME_CENTER_FIELD_PREP_20261220.md) · [후속 로드맵](HOJA_GAME_CENTER_FUTURE_ROADMAP.md). 실기 실행 가능 여부가 우선, 시험 이후 확정·배포는 별도 PO 결정.
- 게임센터 담당: 학생 UI/PhoneClient/등록/방/교사 경기/게임 엔진·격리 백엔드 및 시험. APK/USB 담당: 실제 Android·Windows, 자동 연결/복구, Supabase 최소 전환/복귀, 실제 보드 원장·현장 키트/시험. 동일 책임자·핀 확인; 다른 담당 작업 덮어쓰기 금지.
- 공통 접점: [Phone API V0.1](HOJA_GAME_CENTER_PHONE_API_V01.md) · [이중 경로](HOJA_DUAL_TRANSPORT_CANDIDATE.md). 학생은 승인된 서버폰만 통신; 보드 TTCoins 최종 원장, P5 인증/실행권/예약·receipt, 호스트 권위 판정. 미확정 재차감/재실행 금지, 0코인도 온라인 인증·원장 필수. 운영 원장·USB·Supabase 직접 접근 금지.

## 2. 게임센터 — 최신 후보 및 다음 작업
| 범위 | 고정 후보 / CI | 상태 |
|---|---|---|
| 개인전 5종·reload | [f13e614](https://github.com/xkdtndbrwk111-prog/hoja-minigames/commit/f13e614597123dff1eeab0e88abe3ef4589343f0) / [50416164714](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/50416164714) | 15/15 + reload 6/6 PASS |
| 멀티 장애·후속 경기 | [dff32d8](https://github.com/xkdtndbrwk111-prog/hoja-minigames/commit/dff32d89d47ffdc09afd0e6b9ce2db5b02b530eb) / [50446498399](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/50446498399) | Bubble/Hockey 9/9 PASS |
| G1 reload/deadline 결합 | [313e4e5](https://github.com/xkdtndbrwk111-prog/hoja-minigames/commit/313e4e5b356fa70d952b66b422960103255afd11) / [50570260836](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/50570260836) | Bubble/Hockey 6/6 actual HTTPS read-only 복구 PASS, deadline 단위 2조건; 경기 자체 재접속 미확인 |
| G3 인증 scope | [c6415343](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/c64153436800e6ee3f1b02b12971049cfd29f49f) / [50570455202](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50570455202), [107676d7](https://github.com/xkdtndbrwk111-prog/hoja-minigames/commit/107676d78c161aa232325dc87acd8139676dc396) / [50570580607](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/50570580607) | backend 3/3·frontend 2/2 jobs PASS, 서버 scope 및 Bubble 복구. 열린 문서 재등록 fence 미완료 |
| G4 원장·정책 | [7b280548](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/7b280548fcd085582b1d71b9a9a05d71571d3dc1) / [50570539997](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50570539997) | 42 계약/2 CI jobs PASS, 같은 UUID fee mismatch 보강, 합성 원장 |
| G5 21+봇 | [2b3268b](https://github.com/xkdtndbrwk111-prog/hoja-minigames/commit/2b3268b000ef592ec74077932b66eb34bf94de75) / [50570621580](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/50570621580) | canonical AI 및 22 인간석 boundary PASS. 21+봇 통합 미검증 |
| G7 실기 기록 검증 | [493337be](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/493337beb3840efd8fe9f24d9bcd46a945e1e2f3) / [50570475294](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50570475294) | Windows/Linux 2/2 CI PASS, 오프라인 기록 형식 검사 14조건, 실제 키트/물리 시험 미완료 |

- 모두 격리 후보 CI/시험 인증·원장 결과이며 단일 실제 통합 실행판·교실 PASS가 아니다. 이전 후보·공통 owner·회귀 상세는 [HISTORY](HOJA_MULTIGAME_HANDOFF.md)와 [보관본 §2](CURRENT_ARCHIVE_20261220.md#2-최신-작업--게임센터). 운영 grant 0.
- 재개 병렬 범위: G2 세 모드 단일 권위 결합, G3 stale 문서 fence, G5 native 21+봇, G6 독립 21/22 합성 부하, G1 active 재접속 확인. 최종 G6 통합 및 G7 호환 키트/실기 인계는 개별 후보 합류 후. 실제 원장·학교 Windows/서버폰 연결·보안 관문 및 실기는 별도 담당/HOLD.

## 3. APK/USB·호자보드 — 공통 main 기록의 최신 요약
- **V3 격리·정상 실행 관문 HOLD**. [출시 선결 관문](HOJA_BROKER_RELEASE_GATE_20261217.md): B0 출처 PASS, B1 서명/공급망·라이선스 HOLD, B2 정상 학교 endpoint HOLD, B3 물리 USB/A11·B4 22인 NOT TESTED, B5 편의 PAUSED. [격리 검토](HOJA_BROKER_V3_FP_REVIEW_20261217.md): 재빌드 SHA 일치, 오탐/안전 확정 아님. 사용자 별도 V3 조치 요청 없이 개발, 보안 우회 금지; 유료 인증서를 필수로 삼지 않음.
- 공통 main에 기록된 학교 실기 핀: Android c9387c4 / P5 561c92c / game 6e34cc8 / Windows e65a10f. CI Android 49823909983 / Windows 49922289438 SUCCESS, artifact 17013212097 / 17057071384, 키트 35/35·보충 7/7 무결성 PASS. [학교 실기표](HOJA_USB_SCHOOL_FIELD_20261217.md). A11 승인 실패 원인 미확정, 물리 Windows 설치·페어링·경기·전환/결과 ACK NOT TESTED/HOLD. 별도 담당의 신규 후보/실기 보고는 담당자가 확인 후 갱신.
- 기능 회귀 [7fee7fa](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/7fee7fa47a16dd268f9a68db01911db64b3b8824) / [49991691975](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49991691975) 4/4 jobs PASS, 물리/V3/운영 relay 미검증. [파일 신뢰 감사 506ede5](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/506ede5809ddd3ba863abfce3ae3f2eb95e3af1d) / 49982130425 PowerShell 5.1/7 각 6/6 PASS, 실제 승인 서명/ADB 라이선스 확인 전 HOLD. [Windows/P5 권한 감사](HOJA_WINDOWS_P5_OWNERSHIP_AUDIT_20261217.md): 역할 분리 유지, confirm-result-review 호출/ACK 영향 미검증.
- QR 편의 PAUSED: native e9a76cc / P5 837674a CI PASS; Android QR 시험 37f44aa / P5 c95375e / game 6e34cc8, CI 49977816187, artifact 17081925892 검증 PASS. 실제 launcher/카메라/USB/학교 실기 미완료, 기본 OFF; 기존 8자리 예비 수단·정상 RSA 승인 유지. 8자리 후보 c2ad11c / CI 49956576250 연결 17/17, 등록 15/15 PASS(합성).
- Mac 이전 실기: USB 자동 ON/OFF·재연결 PASS, Supabase 전환/복귀 5/5 PASS, 89fe3ad 게임 중 전환/복귀 및 중복 방지 PASS. 실제 학교 Windows/원장·16KB 실기 미검증. [자동 USB](HOJA_USB_AUTO_MAC_RUN_20261216.md) · [전환](HOJA_USB_RELAY_MAC_RETEST_RESULT_20261216.md) · [경기](HOJA_USB_RELAY_LIVE_GAME_RESULT_20261216.md).
- 다음: 정상 신뢰/학교 endpoint 관문 → 실제 USB/A11·2인 연결/결과 확인 → 보드 명부·원장·전광판 및 21/22인 실기. APK 담당과 교차 계약 확인. 상세 CI 실패·artifact·정확한 이전 핀은 [보관본 §1](CURRENT_ARCHIVE_20261220.md#1-최신-작업--apkusb). 이번 문서 작업으로 APK 상태·동결 핀 변경 없음.

## 4. 공통 실기 및 후속 HOLD
- 학급당 서버폰 한 대 기본(P5+게임). 승인된 USB 우선 → 승인된 Supabase 최소 중계 → 동일 identity USB 복귀, 전환 시 쓰기 fence/미확정 재전송 금지. 학생 경기 Wi-Fi 직접 통신. 실제 22인, 21명+필요 봇, 원장·결과·부하·복구 실측 필수.
- [전광판 V3](HOJA_COMMON_SCOREBOARD_V3.md), 기존 [부하 CI 49463795221](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49463795221) 5게임/110 합성 seat admissions PASS, 실제 단일 S25 지속 부하/발열/22인 미검증. Cloudflare 임시 터널 학교 정책 차단, Mac 대체 중계 후순위.
- 정식 출시 HOLD, 서명·rollback·학교 정책 및 실제 원장 검증, 실기 후 별도 승인. [반 대항전·서버풀](HOJA_FUTURE_MULTICLASS_SCENARIO.md) 및 장기 로드맵 HOLD; 복수폰/40명 부하/학교 서버풀/2~5개 반·전국 기록 착수 보류.

## 5. 기록 규칙
담당별 최신 상태만 교체. 상세 시험/오류/핀/artifact는 [HISTORY](HOJA_MULTIGAME_HANDOFF.md)와 날짜별 보관본에 기록. CI·실기·배포 구분. 동시 편집 시 최신 blob 확인. 운영 소스·데이터·동결 핀 별도 승인 없이 변경 금지.
