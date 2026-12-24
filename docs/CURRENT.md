# HOJA CURRENT — 현재 작업 상태
갱신: 2026-12-23 16시 KST(퇴근 전) · **로컬 통합 후보 kit40(앱 0.26.0)을 학교 S25에 업데이트 설치하고 새 시험 보드와 USB 등록까지 확인. 이 판의 게임은 아직 실제 학생 기기로 시험 안 함** · 실제 학생 기기 20~21대로 시험한 마지막 판은 kit35 · 모두 로컬 커밋, 원격·CI·배포 없음 · 정식 배포 HOLD.

[AGENTS](../AGENTS.md) · [통합 지도](HOJA_INTEGRATION_MAP.md) · [HISTORY](HOJA_MULTIGAME_HANDOFF.md) · [12/20 압축 전 원문](CURRENT_ARCHIVE_20261220.md) · [12/17 보관본](CURRENT_ARCHIVE_20261217.md) · [12/16 보관본](CURRENT_ARCHIVE_20261216.md). CURRENT는 최신 상태와 다음 작업만 관리한다. 과거 기록의 다음 작업은 현재 지시가 아니다.

## 1. 최신 PO 범위 및 담당
- **12/24 도메인 전환 독립 작업(담당 ChatGPT):** PO 승인 범위는 `candidate/hoja-domain-20261224` 분기·코드·push·CI까지. 기존 데이터 이전 없음(삭제도 없음). 기존 GitHub Pages와 서명 배포·업데이트 경로 보존. 후보 코드 `8c9da1a4`, Actions `51495325874` PASS(286파일, 단위 11/11, 실제 격리 Chrome 새 학급/명단 공유/성적 프레임, 공개 CORS HEAD). [상세 검증·잔여 승인 조건](HOJA_DOMAIN_TRANSITION_20261224.md). 운영 배포·DNS·기존 리다이렉트 수정은 최종 승인까지 HOLD. 다음: 별도 미리보기/실제 HTTPS, OAuth·서버·기기 연계 검증.
- **12/23 오후 PO 결정(아래보다 우선):** 보드 등록은 폰 "교실 서버 시작" 한 번 + 보드 "등록" 한 번(폰에서 다시 승인하지 않음). 경기 설정의 "호자보드 명단 / 인원만 정하기"는 "개인 기기 / 공용 기기"로 대체. 아직 없던 게임 모드는 모두 개발. 학생용 고정 주소는 도메인을 사서 해결(추천 `hoja.kr`, 결제는 PO가 직접, 아직 구입 전). 수정은 모아서 한꺼번에 한다.
- **12/23 낮 PO 결정:** 반 전체 경기는 따로 된 게임("다 함께")이 아니라 호자 점프·무한의 계단·호자 날개 안에서 고른다. 이 세 게임은 학생 기기에서 바로 처리하고 살짝 늦게 모아 보낸다(점수 속임 방지는 심각하게 다루지 않음). 전광판은 순위대로 학생 칸이 움직이고 1·2·3위를 강조하며, 끝나면 시상대. 토너먼트에서 끊기면 점수를 이어 가고, 승부가 안 나면 추첨하지 않고 교사가 정한다. 학생 기기 번호 기억은 400일. 화면 수정은 모아서 한꺼번에 한다.
- **12/23 새벽 PO 결정:** 개인·친구 게임은 한 사람 무조건 1코인. 토너먼트는 가능한 게임 모두, 부전승 우선(기다리는 학생의 컴퓨터 연습은 기록·코인 없음). 학생 기기는 보드 명단에서 이름을 한 번 고르고 고칠 수 있음. 리듬·댄스는 학생이 여는 게임에만. 배포판의 기능은 빠짐없이 유지. push·PR·Actions·정식 배포는 여전히 별도 승인.
- **12/22 PO 결정(아래 12/20 범위보다 우선):** 새 1:1 게임 7종을 켠 로컬 키트 kit18 우선 제작·시험. 이후 순서: 원인 조사 3건(완료) → USB 재연결·실제 태블릿 시험 → 개인전 5종(1코인, 환불은 배포 중 미니게임 규칙과 동일, 점수 미저장) → 호자게임 1.5 라이브(2.0과 분리, 기본 OFF). 무한의 계단·붕어빵·댄스 다팀/관전은 조사·설계만. 코드 push·PR·Actions·정식 배포는 별도 승인.
- **게임센터: 21명+봇 및 22인 종합 실기 시험 준비까지만.** 21명 홀수 대진에 봇 지원 필요. 새 게임/정식 배포/다학급 확장 착수 보류. [당면 실행 계획·시험표](HOJA_GAME_CENTER_FIELD_PREP_20261220.md) · [후속 로드맵](HOJA_GAME_CENTER_FUTURE_ROADMAP.md). 실기 실행 가능 여부가 우선, 시험 이후 확정·배포는 별도 PO 결정.
- 게임센터 담당: 학생 UI/PhoneClient/등록/방/교사 경기/게임 엔진·격리 백엔드 및 시험. APK/USB 담당: 실제 Android·Windows, 자동 연결/복구, Supabase 최소 전환/복귀, 실제 보드 원장·현장 키트/시험. 동일 책임자·핀 확인; 다른 담당 작업 덮어쓰기 금지.
- 공통 접점: [Phone API V0.1](HOJA_GAME_CENTER_PHONE_API_V01.md) · [이중 경로](HOJA_DUAL_TRANSPORT_CANDIDATE.md). 학생은 승인된 서버폰만 통신; 보드 TTCoins 최종 원장, P5 인증/실행권/예약·receipt, 호스트 권위 판정. 미확정 재차감/재실행 금지, 0코인도 온라인 인증·원장 필수. 운영 원장·USB·Supabase 직접 접근 금지. [독립 후보·통합 소유권 인계](HOJA_GAME_CENTER_INTEGRATION_HANDOFF_20261220.md).

## 2. 게임센터 — 최신 후보 및 다음 작업
- **12/21 독립 통합 준비:** [학교 기준선·실제 P5 API/manifest 감사](HOJA_GAME_CENTER_SCHOOL_GATE_AUDIT_20261220.md) 완료. 실제 P5 bc6bf3b5에 학생용 API 없음, 기존 교사/admin 인증 경계 재사용 금지. 학교 호스트 6e34cc8 21+봇 signed setup 미지원. 별도 후보 4종 신규 CI 11/11 PASS(아래); 생산 P5/Android/Windows/TTCoins 변경 없음. 통합은 학교 실기 관문 및 담당 합의 후.

| 범위 | 고정 후보 / CI | 상태 |
|---|---|---|
| 개인전 5종·reload | [f13e614](https://github.com/xkdtndbrwk111-prog/hoja-minigames/commit/f13e614597123dff1eeab0e88abe3ef4589343f0) / [50416164714](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/50416164714) | 15/15 + reload 6/6 PASS |
| 멀티 장애·후속 경기 | [dff32d8](https://github.com/xkdtndbrwk111-prog/hoja-minigames/commit/dff32d89d47ffdc09afd0e6b9ce2db5b02b530eb) / [50446498399](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/50446498399) | Bubble/Hockey 9/9 PASS |
| G1 reload/연결 복구 | [1939c6af](https://github.com/xkdtndbrwk111-prog/hoja-minigames/commit/1939c6af4b0dbe10502d920b47ceb1a381fcc3f8) / [50632662631](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/50632662631) | Bubble/Hockey 6/6 actual HTTPS 동일 문서 live input 재접속, 중복 실행/차감 없이 복구 PASS. 전체 reload read-only, active 재플레이 미지원 |
| G2 3모드 | [dc80b29](https://github.com/xkdtndbrwk111-prog/hoja-minigames/commit/dc80b29a027cab2de436a3e384c8ad1dd9d9d682) / [50588661539](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/50588661539), [84d1b834](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/84d1b834d08d2d940ade7d153c32c0fdc0070e10) / [50589130790](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50589130790) | 실제 frontend 모듈+합성 권위·backend durable arbitration 후보 PASS. 실제 P5 mount 미완료 |
| G3 인증 scope | [4122744](https://github.com/xkdtndbrwk111-prog/hoja-minigames/commit/4122744d2d9e11552bb67aa57846680322f01729) / [50589091594](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/50589091594), [ba14bf7](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/ba14bf7962f9fe5e1fa8bbaffdb5e5a12e0d66b0) / [50588861821](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50588861821) | 실제 Chromium 2 stale tabs 차단·fresh doc 승인 및 backend 후보 PASS |
| G1/G2/G3 프런트 결합 | [6b96430](https://github.com/xkdtndbrwk111-prog/hoja-minigames/commit/6b96430711c23f593184869d2e461a540ed87cf2) / [50633256310](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/50633256310) | **6/6 CI PASS**: G2 구성, G3 stale browser, fenced Bubble/Hockey 6경로·동일 문서 live reconnect. 이전 학생 frontend 기준선 |
| G4 원장·정책 | [9fa30c4](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/9fa30c4ca1a85be0f50476b91be671ac4c413093) / [50589005472](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50589005472) | 50/50 PASS, 21/22 fsync+재시작·손상 원장 fail-closed 격리 시험 |
| G5 21+봇 | [b487d1b](https://github.com/xkdtndbrwk111-prog/hoja-minigames/commit/b487d1ba606041ac45cb906bd908a2df3a2069bd) / [50589220171](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/50589220171), [5d90107](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/5d9010734af5a2d93daec0e357a0f3d2c6014ae3) / [50589182880](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50589182880) | native 격리 WS 21+1/22+0(11대진), 인간 결과·P5 parse boundary PASS. 실제 mixed signed start/ACK 미지원 |
| G6 독립 21/22 | [c00766b](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/c00766b52eff6fcb2bebad8a643bc2ec2837e915) / [50588912353](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50588912353) | 21/22 distinct 등록·HTTPS 개인전 grant·receipt·재시작 2/2 PASS, 중복 debit 0. 실제 3모드/기기 미검증 |
| G3/4/6 결합 | [14239a2](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/14239a2abb4b48fc903c07fe3fc2ce9aa2a48a3a) / [50589219637](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50589219637) | 동일 tree 5/5 CI PASS, 개별 suite 합성 회귀; 단일 P5/3모드 통합 아님 |
| G7 실기 기록 검증 | [6c36e540](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/6c36e540c6459abc06e8769a15385a7e2acbf635) / [50588847903](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50588847903) | Windows/Linux 2/2 CI, 16 조건 PASS, read-only와 실제 rejoin 증거 분리 |
| G1 boot read-only fence | [7561ffdd](https://github.com/xkdtndbrwk111-prog/hoja-minigames/commit/7561ffddacd7586c8ce7a896c0f507c657a375da) / [50675175401](https://github.com/xkdtndbrwk111-prog/hoja-minigames/actions/runs/50675175401) | 6/6 PASS; reload 전/실패/동시 호출에서 불필요 started/end mutation 차단, 기존 브라우저/호스트 회귀. full reload 실제 입력 복귀는 HOLD |
| G6 21/22 모드 순환 | [50531129](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/505311290cb13353d79da1ac7c2d55fbe9ed2c95) / [50675049031](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50675049031) | 2/2 PASS. 합성 권위 개인 7/8 + 친구 7방 → 전원 교사 → 전원 개인 21/22, 재시작 중복 dispatch 0; 실제 동시 7방 기능 증명 아님 |
| G5 실제 소스 고정 Hockey | [df008d30](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/df008d30167c704245074bde046c10c3e9c54e0a) / [50675200962](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50675200962) | 1/1 PASS 실제 bc6bf3b5+6e34cc8 Linux 빌드/22 WS/11대진·P5/host 재시작·인간 결과·ACK. 21+봇 기존 signed 거절 PASS(지원 아님) |
| G7 오프라인 빌드 일치 | [0ec77016](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/0ec77016f3aab91f16d22433e97a07698bfb3d71) / [50675127587](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50675127587) | Windows/Linux 2/2 PASS, 13개 단위 시험; 실제 학교 기록의 P5 핀 불일치 HOLD 검출, 파일 신뢰/실기 인증 대체 아님 |

- 모두 격리 후보 CI/시험 인증·원장 결과이며 단일 실제 통합 실행판·교실 PASS가 아니다. 이전 후보·공통 owner·회귀 상세는 [HISTORY](HOJA_MULTIGAME_HANDOFF.md)와 [보관본 §2](CURRENT_ARCHIVE_20261220.md#2-최신-작업--게임센터). 운영 grant 0.
- 다음: [통합 인계](HOJA_GAME_CENTER_INTEGRATION_HANDOFF_20261220.md)에 따라 P5/원장·USB/APK 실제 소유자와 pin/contract 합류. 학교 후보 및 기존 frontend 6b96430 보존, 새로운 7561ffdd는 별도 검증 후보, 실제 P5 공통 실행권·봇 signed setup/result ACK·full reload active reattach·실원장 결합은 별도 담당과 중복 구현 없이 진행. 이후 동일 조합 3모드·21+봇/22인 종합 시험 준비 및 실기. 현재 물리 기기/학교 보안/운영 HOLD.

## 3. APK/USB·호자보드 — 12/22 학교 실기 결과 및 별도 확인
- **12/23 16시 로컬 통합 후보 kit40 — 지금 쓰는 판 (상세는 [HISTORY 12/23 오후](HOJA_MULTIGAME_HANDOFF.md)):**
  - 짝: game 67125e0 · P5 c9f8282d · board 4f62f6ca · Android c6dc810(앱 0.26.0). **로컬 커밋, CI 증명 없음.** 앱과 보드는 함께 교체한다.
  - kit36 뒤에 바뀐 것: ① 한 번씩 눌러 등록 ② 개인 기기/공용 기기(공용은 수업마다 번호를 새로 고름), 학생이 정하는 표시 이름 ③ 팀전(파란 팀/빨간 팀: 퍼즐버블, 계단, 점프, 날개, 1.5, 1:1 게임) ④ 퍼즐버블 배틀로얄 1·3·5회전 ⑤ 퍼즐버블·계단·붕어빵 토너먼트 ⑥ 붕어빵 가게 여러 팀 동시 경기 ⑦ 아이패드에서 개인 게임 등록 뒤 멈추던 문제 수정(실제 아이패드로는 미확인).
  - S25 실측: 데이터를 유지한 업데이트 설치, 폰 승인 창 없이 등록(누른 뒤 5초). **첫 "등록"은 `PAIR_P5_UNREACHABLE`로 실패**하고 두 번째에 성공 → 폰 서버가 켜지는 중이었던 것으로 추정.
  - PC 확인: 가상 학생 21명+컴퓨터로 1:1 게임 전부, 새 토너먼트 3종은 브라우저로 우승 화면까지, 퍼즐버블 팀전·배틀로얄 3회전, 보드 중계 전체 시험 통과.
  - **미확인(실제 기기):** kit36~kit40의 게임 변경 전부(반 전체 계단의 첫 경기 끊김이 고쳐졌는지 포함), 공용 기기 방식, 아이패드 개인 게임, 토너먼트 10초·20초 끊김, 긴 시간 발열, 실제 학급 명부.
  - 알려진 점: 퍼즐버블 팀전은 시간이 다 되면 승리 팀을 정하지 않고 남은 학생 수만 보인다.
  - 다음: ① 등록 때 폰 서버가 켜질 때까지 보드가 기다렸다가 스스로 다시 시도 ② 집에서 kit40 기기 시험 ③ 도메인 구입 뒤 정식 인증서와 고정 주소 ④ 공개방(학급 대항전)은 미개발: 폰 한 대가 한 학급만 맡는 구조라 PO와 먼저 정한다.
  - 현장 주의: 서버폰의 주소가 바뀌면 학생이 번호를 다시 골라야 하므로 공유기에서 주소를 고정하는 것이 좋다. 1.5는 처음 들어올 때 기기마다 약 6MB를 받으므로 일찍 입장시킨다.
  - PO 결정 필요: 도메인 구입(정식 인증서용, 지금은 폰 자체 인증서라 학생 개인 게임에 경고가 뜸), 공개방(학급 대항전)을 만들지와 그 방식(코인 부담, 다른 반에 이름 공개), 처리 기록 보관 기간(지우지 않으면 약 2,500경기 뒤 새 방을 열 수 없음), 도중 종료 때 결과 보존 여부, 게임 중 원장이 바뀐 판의 처리, 토너먼트 60초 미접속 부전승.
  - 마지막 순서: 기존 배포판 호자보드에 통합(빠지는 기능 없이, 회귀 시험 포함). 미착수.
- **이전 로컬 후보(비교용, 상세는 HISTORY):** kit36(12/23 낮, 앱 0.24.0, 반 전체 경기를 게임 안으로), kit28(12/23 새벽, 개인·친구 게임·토너먼트·1.5 실시간을 집 시험용 폰에서 확인), kit18(12/22, 새 1:1 게임 7종). 앱과 보드를 서로 다른 판으로 섞지 않는다. 새 게임 방을 연 폰은 게임 기록을 지우지 않으면 kit17로 되돌릴 수 없다.
- **12/22 학교 실기 (APK/USB 담당 Claude Code, [결과 요약·원 보고서](field-20261221-22/README.md)):**
  - 22인: 학급 전원 퍼즐버블 21인 7판, 에어하키 22인 2판 모두 입장→시작→결과. 서버폰 CPU 최대 36%, 메모리 여유 3.8GB 이상, 경기 중 44℃. 에어하키 22인만 `slow-peer-queue-full` 4회·체감 지연 높음(게임센터 과제).
  - 끊김 원인: **학생 기기(아이패드 포함) Wi-Fi 25~30초 정지**, 페이지는 교사 조작 없이 다시 붙음. 12/21 "학교망 원인"·12/22 오전 "Safari 원인" 판정은 정정.
  - 수정: 서버폰 Wi-Fi 주소가 등록 때와 다르면 교실 서버가 켜지지 않던 문제 → Android [676f216](https://github.com/xkdtndbrwk111-prog/HOJA-CLASSROOM-ANDROID/commit/676f2166daaf1d83819c79e5f98298fd0de39529)+dbed1f8, P5 [bfbe04bc](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/bfbe04bc106e915e7b65c133ab3d2a235a4c4c04)(보드 `usbOnly`), 학교 A~E 5/5 PASS. 로컬 빌드 APK `e3335230…b55d`(no CI attestation, 로컬 debug 서명 `cda5f59b…`). 후보 브랜치만, main 미병합.
  - 남은 과제: 에어하키 22인 전송량·재연결 안내·기기별 익명 진단 번호(게임센터), P5 방 단계 기록 누락(APK/P5), 반복 끊김 기기 확인(현장). 보드 방 닫기 키트 cd570f8a는 V3 격리로 미검증, 배포 구조 HOLD.
- **보호 증거 지정(12/21 PO):** [V3 비교 빌드 A/B 보존 목록](HOJA_PROTECTED_BUILD_EVIDENCE_20261221.md). Windows A bdd60226/artifact 17370660156(학교 정상), B cd570f8a/artifact 17399447095(V3 탐지), 관련 APK 원본 삭제 금지. 별도 원본 백업 및 해시 확인 필요. A+로컬 APK 퍼즐버블 4인 완주, 에어하키 4인 실사용 FAIL; 정식 배포 HOLD.
- **12/21 4인 재시험 로컬 후보(Claude Code, Actions 저장 한도로 CI 업로드 실패 대체):**
  - 커밋: Android [2a8ab950](https://github.com/xkdtndbrwk111-prog/HOJA-CLASSROOM-ANDROID/commit/2a8ab95014919ee963b57220a36013d89320aaf4), P5 [de136984](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/de13698437b997db19959e7d9179522a0dd07d13)(방 닫기), game [8e74f502](https://github.com/xkdtndbrwk111-prog/hoja-minigames/commit/8e74f5028d87ccc24aadf986bd93980ac4ca6652).
  - 산출물: 결합 시험판 `usbrelayreviewlab`, APK SHA256 `0a884872…22d2`, signer `b94c8326…a9de`(임시 시험용 debug 키, PO 결정으로 보존하지 않음). 이후 로컬 빌드는 signer가 바뀌므로 시험 앱을 삭제 후 재설치하고 재등록해야 함.
  - 보드: 방 닫기 키트 [cd570f8a](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/cd570f8ac3fea68ec811d5b36242618938c76e93)/artifact 17399447095를 재사용(재빌드 없음). `rooms/cancel`·`canCancel` 계약이 일치함을 소스로 확인.
  - **이 조합은 새 시험 후보**다. 키트 inventory에는 이전 APK `697c…`가 적혀 있다. 기존 시험 앱을 삭제하고 설치한 뒤 다시 등록해야 한다.
  - 학교 실기: B는 V3 탐지로 중단. A+로컬 APK 퍼즐버블 4인 완주, 에어하키 4인 실사용 FAIL(12/22 재판정: 기기 Wi-Fi 정지, 위 12/22 항목). 자세한 근거는 보호 빌드 문서 참조. 절차는 [로컬 빌드](HOJA_LOCAL_APK_BUILD.md).
  - 학교 성공판(bdd60226/31358303)은 변경 없이 별도 보존한다.
- 최신 담당 보고: [검증 브랜치 CURRENT 43a13a61](https://github.com/xkdtndbrwk111-prog/teacher-tools/blob/43a13a61/docs/CURRENT.md). **가정 5차 실기·재시험 PASS; 12/21 학교 실기 예정, 학교 endpoint/V3 및 22인 NOT TESTED, 정식 배포 HOLD.** 최초 USB 자동 등록 약 20초, 단절→Supabase 약 6초, 재연결→USB 약 2초, 반복 연결, 12시간 후 인증 갱신, 재부팅 자동 ON 수정 후 PASS(담당 보고). 최신 APK의 디버깅 잔존 정리/배터리 안내는 CI만 통과, OS 강제 종료 후 자동 재시작 미구현. AOA HOLD. 시험 발급 OFF(담당 보고); 실제 DB/운영 설정 변경 금지.
- 학교 시험 지정 후보: Windows [bdd60226](https://github.com/xkdtndbrwk111-prog/teacher-tools/commit/bdd602263da3960c09c374c8d998582a7be2cd2a), Android [31358303](https://github.com/xkdtndbrwk111-prog/HOJA-CLASSROOM-ANDROID/commit/313583030a516c1037c732931bdf86696a73192e), 내장 P5 bc6bf3b5, game 6e34cc8. 직접 확인: [Windows 6/6](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50635546387) artifact 17370660156, [브로커/SQL/relay 4/4](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50635546268), [P5 1/1](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/50635546365), [Android 1/1](https://github.com/xkdtndbrwk111-prog/HOJA-CLASSROOM-ANDROID/actions/runs/50634973716) artifact 17369881836. APK 서명 변경에 따른 재등록 등 현장 절차·ADB 미포함은 담당 확인. Windows workflow P5 fde9e0d8 vs APK 내장 bc6bf3b5 핀 표기 차이(2 commits ahead, USB 등록 관련) 담당 확인 필요; 실제 장애로 확정하지 않음. 기존 학교 후보 및 동결 핀 교체/배포 승인 아님.
- 정상 학교 보안·V3 실행 관문 HOLD. [출시 선결 관문](HOJA_BROKER_RELEASE_GATE_20261217.md) 및 [격리 검토](HOJA_BROKER_V3_FP_REVIEW_20261217.md) 유지: 보안 우회 금지, 격리 시 중단 및 증거 보존. 시험 종료 시 Supabase 발급 OFF, 승인된 기간 외 활성화 금지. 실제 원장·학교 2인/21+봇/22인·재시작 복구 결과는 담당자가 별도 갱신. 과거 기록: [이전 main CURRENT](https://github.com/xkdtndbrwk111-prog/teacher-tools/blob/fdeef992/docs/CURRENT.md) 및 [보관본 §1](CURRENT_ARCHIVE_20261220.md#1-최신-작업--apkusb). 이 문서 반영으로 APK/Windows/P5·기기·실기 키트 변경 없음.

## 4. 공통 실기 및 후속 HOLD
- 학급당 서버폰 한 대 기본(P5+게임). 승인된 USB 우선 → 승인된 Supabase 최소 중계 → 동일 identity USB 복귀, 전환 시 쓰기 fence/미확정 재전송 금지. 학생 경기 Wi-Fi 직접 통신. 실제 22인, 21명+필요 봇, 원장·결과·부하·복구 실측 필수.
- [전광판 V3](HOJA_COMMON_SCOREBOARD_V3.md), 기존 [부하 CI 49463795221](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49463795221) 5게임/110 합성 seat admissions PASS, 실제 단일 S25 22인은 12/22 학교 실기에서 퍼즐버블 21인·에어하키 22인 결과까지 진행(지속 부하·장시간 발열은 미검증). Cloudflare 임시 터널 학교 정책 차단, Mac 대체 중계 후순위.
- 정식 출시 HOLD, 서명·rollback·학교 정책 및 실제 원장 검증, 실기 후 별도 승인. [반 대항전·서버풀](HOJA_FUTURE_MULTICLASS_SCENARIO.md) 및 장기 로드맵 HOLD; 복수폰/40명 부하/학교 서버풀/2~5개 반·전국 기록 착수 보류.

## 5. 기록 규칙
담당별 최신 상태만 교체. 상세 시험/오류/핀/artifact는 [HISTORY](HOJA_MULTIGAME_HANDOFF.md)와 날짜별 보관본에 기록. CI·실기·배포 구분. 동시 편집 시 최신 blob 확인. 운영 소스·데이터·동결 핀 별도 승인 없이 변경 금지.
