# HOJA CURRENT — 현재 작업 상태
갱신: 2026-12-20 KST · 정식 배포 HOLD.

[AGENTS](../AGENTS.md) · [통합 지도](HOJA_INTEGRATION_MAP.md) · [HISTORY](HOJA_MULTIGAME_HANDOFF.md) · [12/20 압축 전 원문](CURRENT_ARCHIVE_20261220.md) · [12/17 보관본](CURRENT_ARCHIVE_20261217.md) · [12/16 보관본](CURRENT_ARCHIVE_20261216.md). CURRENT는 최신 상태와 다음 작업만 관리한다. 과거 기록의 다음 작업은 현재 지시가 아니다.

## 1. 최신 PO 범위 및 담당
- **게임센터: 21명+봇 및 22인 종합 실기 시험 준비까지만.** 21명 홀수 대진에 봇 지원 필요. 새 게임/정식 배포/다학급 확장 착수 보류. [당면 실행 계획·시험표](HOJA_GAME_CENTER_FIELD_PREP_20261220.md) · [후속 로드맵](HOJA_GAME_CENTER_FUTURE_ROADMAP.md). 실기 실행 가능 여부가 우선, 시험 이후 확정·배포는 별도 PO 결정.
- 게임센터 담당: 학생 UI/PhoneClient/등록/방/교사 경기/게임 엔진·격리 백엔드 및 시험. APK/USB 담당: 실제 Android·Windows, 자동 연결/복구, Supabase 최소 전환/복귀, 실제 보드 원장·현장 키트/시험. 동일 책임자·핀 확인; 다른 담당 작업 덮어쓰기 금지.
- 공통 접점: [Phone API V0.1](HOJA_GAME_CENTER_PHONE_API_V01.md) · [이중 경로](HOJA_DUAL_TRANSPORT_CANDIDATE.md). 학생은 승인된 서버폰만 통신; 보드 TTCoins 최종 원장, P5 인증/실행권/예약·receipt, 호스트 권위 판정. 미확정 재차감/재실행 금지, 0코인도 온라인 인증·원장 필수. 운영 원장·USB·Supabase 직접 접근 금지. [독립 후보·통합 소유권 인계](HOJA_GAME_CENTER_INTEGRATION_HANDOFF_20261220.md).

## 2. 게임센터 — 최신 후보 및 다음 작업
| 범위 | 고정 후보 / CI | 상태 |
|---|---|---|
| 개인전 5종·reload | [f13e614](https://github.com/xkdtndbrwk111-prog/hoja-minigames/commit/f13e614597123dff1eeab0e88abe3ef4589343f0) / [50416164714](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/50416164714) | 15/15 + reload 6/6 PASS |
| 멀티 장애·후속 경기 | [dff32d8](https://github.com/xkdtndbrwk111-prog/hoja-minigames/commit/dff32d89d47ffdc09afd0e6b9ce2db5b02b530eb) / [50446498399](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/50446498399) | Bubble/Hockey 9/9 PASS |
| G1 reload/연결 복구 | [1939c6af](https://github.com/xkdtndbrwk111-prog/hoja-minigames/commit/1939c6af4b0dbe10502d920b47ceb1a381fcc3f8) / [50632662631](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/50632662631) | Bubble/Hockey 6/6 actual HTTPS 동일 문서 live input 재접속, 중복 실행/차감 없이 복구 PASS. 전체 reload read-only, active 재플레이 미지원 |
| G2 3모드 | [dc80b29](https://github.com/xkdtndbrwk111-prog/hoja-minigames/commit/dc80b29a027cab2de436a3e384c8ad1dd9d9d682) / [50588661539](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/50588661539), [84d1b834](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/84d1b834d08d2d940ade7d153c32c0fdc0070e10) / [50589130790](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50589130790) | 실제 frontend 모듈+합성 권위·backend durable arbitration 후보 PASS. 실제 P5 mount 미완료 |
| G3 인증 scope | [4122744](https://github.com/xkdtndbrwk111-prog/hoja-minigames/commit/4122744d2d9e11552bb67aa57846680322f01729) / [50589091594](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/50589091594), [ba14bf7](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/ba14bf7962f9fe5e1fa8bbaffdb5e5a12e0d66b0) / [50588861821](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50588861821) | 실제 Chromium 2 stale tabs 차단·fresh doc 승인 및 backend 후보 PASS |
| G1/G2/G3 프런트 결합 | [3a810c8](https://github.com/xkdtndbrwk111-prog/hoja-minigames/commit/3a810c8f4f5df94757f1726f43b2a960a1989656) / [50632795791](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/50632795791) | 6/6 CI PASS: G2 구성·실제 stale browser·fenced Bubble/Hockey 6경로. 동일 문서 reconnect 결합 [6b96430](https://github.com/xkdtndbrwk111-prog/hoja-minigames/commit/6b96430711c23f593184869d2e461a540ed87cf2) / [50633256310](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/50633256310) CI 진행 |
| G4 원장·정책 | [9fa30c4](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/9fa30c4ca1a85be0f50476b91be671ac4c413093) / [50589005472](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50589005472) | 50/50 PASS, 21/22 fsync+재시작·손상 원장 fail-closed 격리 시험 |
| G5 21+봇 | [b487d1b](https://github.com/xkdtndbrwk111-prog/hoja-minigames/commit/b487d1ba606041ac45cb906bd908a2df3a2069bd) / [50589220171](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/50589220171), [5d90107](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/5d9010734af5a2d93daec0e357a0f3d2c6014ae3) / [50589182880](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50589182880) | native 격리 WS 21+1/22+0(11대진), 인간 결과·P5 parse boundary PASS. 실제 mixed signed start/ACK 미지원 |
| G6 독립 21/22 | [c00766b](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/c00766b52eff6fcb2bebad8a643bc2ec2837e915) / [50588912353](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50588912353) | 21/22 distinct 등록·HTTPS 개인전 grant·receipt·재시작 2/2 PASS, 중복 debit 0. 실제 3모드/기기 미검증 |
| G3/4/6 결합 | [14239a2](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/14239a2abb4b48fc903c07fe3fc2ce9aa2a48a3a) / [50589219637](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50589219637) | 동일 tree 5/5 CI PASS, 개별 suite 합성 회귀; 단일 P5/3모드 통합 아님 |
| G7 실기 기록 검증 | [6c36e540](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/6c36e540c6459abc06e8769a15385a7e2acbf635) / [50588847903](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50588847903) | Windows/Linux 2/2 CI, 16 조건 PASS, read-only와 실제 rejoin 증거 분리 |

- 모두 격리 후보 CI/시험 인증·원장 결과이며 단일 실제 통합 실행판·교실 PASS가 아니다. 이전 후보·공통 owner·회귀 상세는 [HISTORY](HOJA_MULTIGAME_HANDOFF.md)와 [보관본 §2](CURRENT_ARCHIVE_20261220.md#2-최신-작업--게임센터). 운영 grant 0.
- 다음: G1/G2/G3 프런트 후보 결합·actual HTTPS 회귀, 실기 인계. 실제 P5 실행권/봇 계약/full reload active reattach/원장 및 USB/APK는 [통합 인계](HOJA_GAME_CENTER_INTEGRATION_HANDOFF_20261220.md)에 따라 별도 담당과 계약·핀 합류; 중복 구현 금지. 최종 3모드·봇·21/22 실기/실원장/학교 보안 HOLD.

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
