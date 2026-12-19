# HOJA 릴레이 인증정보 자동 발급 설계 (2026-12-18, 후보 — 배포 아님)

브랜치: `candidate/relay-auto-issue-20261218`(보드·서버), `candidate/relay-auto-issue-p5-20261218`(P5, review-gate 계열 기반)
관련: `HOJA_DUAL_TRANSPORT_CANDIDATE.md`, `HOJA_HOME_FIELD_RESULT_20261218.md` #12, `tools/hoja-private-relay-trial/`

## 1. 목표와 원칙

- 교사는 JWT·JSON·비밀번호를 입력하거나 파일로 옮기지 않는다. 교사가 하는 일은 지금처럼 **8자리 코드 + 휴대폰 승인**뿐이다.
- 관리자 비밀키(service_role / secret key)는 어떤 클라이언트(보드, APK, 키트)에도 없다. 비밀키는 Supabase Edge Function 실행 환경 안에만 있다.
- 학급별·페어링별 권한 분리를 유지한다. 한 페어링의 보드와 P5만 자기 토픽에 들어갈 수 있고, 외부인·다른 세션은 거부된다.
- 추가 유료 서버 없음. 기존 HOJA-Classroom-Relay 프로젝트의 Auth + Edge Function + RLS만 쓴다.
- **갱신은 완전 자동**: 오늘 만든 페어링은 다음 날, PC/휴대폰 재부팅 후, 프로그램 업데이트 후에도 교사 조치 없이 클라우드 모드가 된다(PO 수락 조건).

## 2. 구조 요약

```
 [보드 PC]                      [Supabase: HOJA-Classroom-Relay]                 [P5 휴대폰]
 페어링(코드+승인) 성공
   └ issue(binding) ──────────▶ Edge Function hoja-relay-issue-trial
                                 · 보드용 Auth 사용자+세션 생성 (서버에서 secret key 사용)
                                 · 무작위 토픽 hoja-p5-v2-<48hex>, membership(board)
   ◀── 보드 세션(access+refresh) + 1회용 P5 티켓
 relay.dat(DPAPI) 저장
   └ USB(인증된 보드 API) POST /board/v1/relay/provision {session,key,ticket} ──▶
                                                                    claim(ticket, binding) ──▶ Function
                                 · P5용 Auth 사용자+세션, membership(p5)  ◀────────
                                                                    p5-session.json + relay-auth.json(0600) 자동 작성
 갱신: Auth refresh_token(표준)  ─────────────────────────────────  갱신: 동일
 임대 연장: renew (매시간 확인, 7일 이내면 연장)                         Realtime 채널에는 access_token push
```

- **binding** = SHA-256("hoja-relay-binding-v1\n" + 보드ID). 클라우드에는 보드 ID 원문이 가지 않는다. 티켓은 같은 binding으로만 쓸 수 있다.
- membership은 기존 시험 스키마와 같은 모양(토픽·측·Auth 사용자·**Auth 세션**·만료·회수)이다. refresh 해도 Supabase 세션 ID는 바뀌지 않으므로 membership이 그대로 유효하다.
- 토픽 접두어(`hoja-p5-v2-`)와 봉인(sealed) P5 프로토콜은 바꾸지 않았다. 기존 Realtime 클라이언트 코드는 토큰 출처만 바뀐다.

## 3. 위협 모델

| 위협 | 대응 |
|---|---|
| 클라이언트에서 관리자 키 추출 | 클라이언트에는 프로젝트 URL과 공개(publishable) 키만 있다. CI가 브로커·런처에 secret 키 문자열이 없음을 검사. |
| 아무나 issue 호출(인증 없음) | 서버가 토픽을 무작위로 고르므로 남의 토픽에 들어갈 수 없다(새 빈 토픽만 생김). 남용은 킬 스위치(기본 OFF), 시간당 전체 30·출처별 4회 제한(IP는 해시만 저장)으로 묶는다. |
| 다른 학급/외부인 토픽 참여 | Realtime 정책이 "자기 membership 행이 있는 토픽"만 허용. membership은 RLS로 자기 사용자+자기 세션 행만 보인다. 로컬 PostgreSQL CI에서 외부인·다른 세션·다른 토픽 거부 확인. |
| 티켓 탈취 | 티켓은 USB 인증 채널로만 전달, DB에는 해시만, 1회용, 24시간 만료, binding 일치 필요. 실패한 claim은 티켓을 소모하지 않음(잘못된 binding). |
| refresh token 탈취/재사용 | Supabase의 재사용 감지(이전 토큰 재사용 시 세션 폐기). 보드는 새 refresh token을 **먼저 저장한 뒤** 사용. 저장 실패는 진단 메뉴에 표시. |
| 보드 교체/분실 | 새 보드와 다시 페어링하면 P5가 이전 페어링을 revoke → 이전 보드·이전 P5 Auth 사용자 삭제(refresh 불가), membership 회수. 봉인 키도 새로 생성. |
| 휴대폰 교체 | 보드가 새 티켓을 받아 새 휴대폰에 전달. 새 P5가 claim하면 이전 P5 사용자는 삭제된다. 그 전까지 이전 P5는 계속 동작(끊김 없음). |
| 회수 후 이미 열린 소켓 | Realtime 권한은 join 시점 판정이며 연결 동안 캐시된다(즉시 차단 보장 없음). 짧은 access token(현재 프로젝트 900초) 만료 + 봉인 프로토콜의 boot/epoch/키 펜스가 즉시 방어선. 기존 문서의 한계와 같다. |
| 방치된 페어링 | 임대(lease) 60일. 사용 중이면 매시간 확인으로 자동 연장(방학 대비 60일). 만료·회수 후 1일 지나면 sweep가 Auth 사용자까지 정리. |

## 4. 흐름

### 4.1 최초 등록 (교사: 코드 + 휴대폰 승인만)
1. 기존 네이티브 페어링이 코드 청구·승인·USB boot 확인을 끝낸다.
2. 페어링 흐름이 `ObtainRelayForPairing(ctx, defaultRelayIssueHTTP(), boardID)`를 부른다 → 보드 grant + P5 티켓.
3. 보드 grant를 `commitRelayGrant(profile, grant)`로 `relay.dat`(DPAPI)에 저장하고, `dual.dat`의 relay 필드는 `relayPairing.profileRelay()`(endpoint·publishable·session; JWT 칸은 구조용 자리표시)로 채운다. 봉인 키는 지금처럼 보드가 새로 만든다.
4. 다음 USB 활성화(곧바로 일어남) 때 브로커가 `ensureP5Relay`로 P5에 키·세션·티켓을 USB로 보낸다. P5는 백그라운드에서 claim하고 세션 파일을 스스로 쓴다. 교사가 가져오기(import)할 파일이 없다.
5. 인터넷이 없거나 발급이 꺼져 있으면 USB 페어링은 그대로 성공하고 클라우드 예비 경로만 "준비 중"으로 남는다(아래 5장).

### 4.2 자동 갱신 (다음 날·재부팅·업데이트)
- **보드**: 브로커 시작 시 `relay.dat`을 읽어 token source를 만든다. 지금 바로, 그리고 매시간: access token 만료 5분 전이면 refresh(새 refresh token 먼저 저장), 임대가 7일 이내면 renew. 클라우드 교환 때마다 새 토큰 사용.
- **P5**: `relay-auth.json`이 있으면 수신기 시작 시 새 토큰을 받고, 실행 중에는 1분마다 확인해 바뀐 토큰을 채널에 `access_token`으로 보낸다.
- **휴대폰 재부팅(P5 boot 변경)**: P5 상태가 `rebind`가 되고, 보드가 매시간(및 활성화 때) USB로 키를 다시 보낸다(티켓·클라우드 호출 없음). P5는 현재 boot로 세션 파일을 다시 쓴다.
- **PC 재부팅·프로그램 업데이트**: `relay.dat`(DPAPI, 사용자 프로필)·P5 앱 전용 저장소의 두 파일은 그대로 남는다. 형식 버전 1.

### 4.3 USB → 클라우드 → USB
변경 없음(기존 자동 전환/펜스). 달라진 점은 클라우드 클라이언트가 만들어질 때(`makeCloudFrom`) 저장된 JWT 대신 token source의 새 토큰을 쓰는 것뿐이다. USB 복귀 뒤 늦게 온 클라우드 패킷은 기존 epoch 펜스가 거부한다.

### 4.4 교체 / 회수
- 보드 교체: 새 보드 페어링 → 새 issue → P5 provision 시 이전 세션과 다르면 이전 페어링 revoke.
- 휴대폰 교체: 상태 `none` → 보드가 `ticket` 요청 → 새 P5 claim → 이전 P5 사용자 삭제.
- 명시적 회수(관리자 진단): 어느 쪽이든 `revoke` 호출 → 양쪽 Auth 사용자 삭제, membership 회수.

## 5. 각 측이 저장하는 것

| 위치 | 파일 | 내용 | 보호 |
|---|---|---|---|
| 보드 PC | `dual.dat` (기존) | ADB·endpoint·publishable·session·봉인 키 | DPAPI |
| 보드 PC | `relay.dat` (신규) | endpoint, publishable, session, side=board, access/refresh token, leaseUntil | DPAPI |
| P5 | `p5-session.json` (기존 형식 8키) | endpoint, publishable, jwt, session, board, token, boot, key — **P5가 직접 작성** | 0600 앱 전용 |
| P5 | `relay-auth.json` (신규) | side=p5 grant (refresh token 포함) | 0600 앱 전용 |
| 클라우드 | `hoja_relay_issue_trial.*` | binding 해시, 티켓 해시, 토픽, Auth 사용자/세션 ID, 임대, 출처 해시 | RLS, 클라이언트 접근은 자기 membership 행 SELECT만 |

## 6. 다른 세션이 부를 인터페이스

브로커(`internal/nativeboard`, 플랫폼 공통):
- `ObtainRelayForPairing(ctx, defaultRelayIssueHTTP(), boardID) (relayPairing, error)` — 승인 성공 직후 1회.
- `relayPairing.profileRelay() pairRelay` — `dual.dat` relay 필드. (`pairProvision.valid`의 "2–20분 JWT" 검사는 자동 발급 경로에선 적용하지 않아야 함 → Windows 보드 UX 세션의 페어링 코드에서 조정 필요.)
- Windows: `commitRelayGrant(profile, relayGrant) error`.
- 이후는 자동: `OpenDualBroker`가 `relay.dat`을 열어 매시간 upkeep + `ensureP5Relay` 실행.
- 진단용: `(*relayTokenSource).Status()` → `{ready, needsReissue, unsaved, leaseUntil}` (토큰 값 없음).

P5(`tools/serverpool-p5`, USB 보드 리스너 전용, 보드 토큰 인증):
- `POST /board/v1/relay/provision {endpoint,publishable,session,key,ticket}` → `{"relay":"pending"}`; `ticket:""`이면 같은 세션 boot 재바인딩 → `{"relay":"ready"}` 또는 409.
- `GET /board/v1/relay/status` → `{"relay":"none|pending|ready|rebind|refused|retry","session":...}`.
- 진단용: `p5RelayStatus(file)`.
- Android 앱의 수동 import(`RelaySession`)는 더 이상 필요 없다. 앱 쪽 정리는 Android/P5 UX 세션 몫.

## 7. 실패 시 교사에게 보일 문구(제안)

교사 화면에는 기술 용어를 쓰지 않는다. 자세한 값은 관리자 진단 메뉴에만.

| 상황 | 교사 문구 | 자동 동작 |
|---|---|---|
| 발급 꺼짐/인터넷 없음 | "케이블 연결로 수업할 수 있어요. 무선 예비 연결은 인터넷이 되면 자동으로 준비됩니다." | 다음 USB 접촉·매시간 재시도 |
| P5 준비 중 | (표시 안 함) | 상태 확인 반복 |
| 클라우드가 페어링 거부(회수·장기 미사용) | "무선 예비 연결을 다시 준비해야 해요. 휴대폰을 케이블로 연결한 채 '다시 연결'을 눌러 주세요." | 현재 후보에선 재페어링 필요(8장 한계) |
| 저장 실패 | (표시 안 함) | 진단 메뉴 `unsaved` |

## 8. 검증 상태 (PASS는 실제로 확인한 것만)

확인됨:
- CI(로컬 PostgreSQL 17): 마이그레이션 + 소유자 게이트 Realtime 정책 + 상태기계 단언 — 킬 스위치, 속도 제한, 1회용 티켓, binding 불일치, 만료 티켓, P5 티켓 발급 금지, renew, 휴대폰 교체, 임대 만료, revoke, sweep, anon/authenticated/service_role의 함수·테이블 접근 거부, 외부인·다른 세션·다른 토픽의 읽기/쓰기 거부. 재적용 거부.
- CI(Deno 2): Edge Function 로직(인메모리 대체) — 전체 흐름, 엄격 입력, 입력 값 비반사, 실패 시 Auth 사용자 정리; `deno check index.ts`.
- CI(Go 1.23.12, Ubuntu+Windows): 브로커 grant 엄격 파싱, HTTP 클라이언트(발급/refresh 세션 고정/renew/ticket/revoke 상태 매핑), token source(저장 후 사용, 오프라인, 거부, 임대 연장), 새 토큰 사용 교환, USB 전달·rebind, upkeep 종료. Windows `go vet`(relay.dat 저장 포함).
- CI(Go, P5, race): claim 엄격 파싱, provision 파일 0600·이전 페어링 revoke, 거부 시 파일 미작성, 비동기 provision·상태·보드 인증, P5 재시작 후 rebind, 수신기 access_token push, P5 전체 테스트.
- 실제 프로젝트(HOJA-Classroom-Relay): 새 스키마 `hoja_relay_issue_trial` 적용(발급 OFF, 행 0), 권한 확인(anon 스키마 사용 불가, authenticated는 함수·pairing 접근 불가), 기존 Realtime 정책 2개 그대로. Edge Function 배포(v1, verify_jwt=false) 후 실호출: 발급 → 503 disabled, 미지 티켓 claim → 403(함수의 DB 연결·함수 실행 확인), 위조 bearer renew → 401. Auth 사용자 생성 0건.

확인 안 됨(현장/소유자 게이트):
- 실제 Auth 사용자 생성·로그인·refresh·삭제(발급 ON 필요) — `relay.hoja.invalid` 이메일 도메인이 Auth 검증을 통과하는지 포함.
- `realtime_policy_owner_gate.sql` 미적용 → 실제 Realtime join 허용/거부 미확인. 적용은 소유자 승인 필요(realtime 스키마 변경).
- 프로젝트 Auth의 세션 시간 제한(timebox/inactivity) 설정값 미확인. 설정돼 있으면 refresh 체인이 그 시간에 끊긴다 → 소유자가 값 확인 필요(변경 금지 지시에 따라 건드리지 않음).
- Windows 실제 DPAPI `relay.dat` 왕복, 실기기 P5 provision/rebind, 다음 날·재부팅 후 클라우드 전환 현장 시험.
- 페어링 흐름 연결(`ObtainRelayForPairing` 호출·`commitRelayGrant`)은 Windows 보드 UX 세션 파일에 속해 아직 연결 안 됨.

알려진 한계:
- 클라우드가 페어링을 거부(refresh token 상실·회수·60일 이상 미사용)하면 자동 재발급은 아직 없다: 새 토픽은 `dual.dat`의 session 변경이 필요해 페어링 파일 소유 세션과 함께 설계해야 한다(후속).
- Supabase Auth 시간당 로그인 제한이 많은 학급 동시 등록 시 걸릴 수 있다(현재 시험 규모에선 문제 없음).

## 9. 소유자 작업(시험을 위해)
1. Auth 세션 시간 제한 설정값 확인(변경 없이 기록).
2. `realtime_policy_owner_gate.sql` 검토·적용 승인.
3. 시험 기간만 `update hoja_relay_issue_trial.settings set enabled = true;` → 끝나면 `false`.

---

## 10. 통합 후보 반영 (2026-12-19, `candidate/integ-relay-20261219`)

기준: `candidate/teacher-integration-20261219` @ 2b6bdd81(보드 UX + 릴레이 두 브랜치 + P5 보드 교체). 이 절이 4.1·6·7·8장의 해당 내용보다 우선한다.

### 10.1 바뀐 모델: 토픽은 보드가 정한다
- 등록 때 보드가 무작위 192비트 세션(토픽 `hoja-p5-v2-<48hex>`)과 새 봉인 키를 만들어 `dual.dat`에 둔다. `dual.dat`에는 JWT가 없다(`automaticRelay()`).
- `issue {action, binding, session}`: 처음이면 새 페어링, **같은 binding + 같은 토픽**이면 재발급(이전 보드·P5 Auth 사용자 삭제, P5는 새 티켓). 다른 binding이면 403. 그래서 등록은 인터넷 없이도 끝나고, 복구는 같은 토픽으로 다시 발급한다.
- 명시적 종료(revoke)는 토픽 **묘비(`revoked_topic`)**를 남긴다. 묘비 토픽은 410 `revoked`로 응답하고 다시 발급되지 않는다. 묘비는 sweep 후에도 남는다. 새 등록은 항상 새 토픽.
- 이전 수동 시험 스키마(`hoja_relay_trial`)에 있는 토픽은 발급하지 않는다(403). 발급이 자기가 만들지 않은 채널에 권한을 더하지 않게 하는 장치.

### 10.2 등록 흐름 (교사 화면)
- 페어링 창에서 릴레이 입력·가져오기·인계 단계, "2–20분 JWT" 검사를 없앴다. 단계 13개, 기술 용어 없음(`check_teacher_dialog.py` PASS).
- 휴대폰 승인 → `board.dat`·`dual.dat` 저장(COMMITTED) → 바로 클라우드 단계(최대 15초): 발급 → `relay.dat` 저장 → 인증된 USB로 P5에 티켓 전달. 결과는 한 줄:
  - 성공: "무선 예비 연결 준비 완료"
  - 그 외 전부: "무선 예비 연결은 인터넷이 연결되면 자동으로 준비됩니다"
- 클라우드 단계 실패는 등록을 되돌리지 않는다. 브로커의 relay 관리자가 백그라운드에서 마저 한다.

### 10.3 자동 복구 / 복구하지 않는 경우
- 보드 relay 관리자 상태: `ready` / `pending`(오프라인 등록) / `lost`(클라우드가 세션 거부: 토큰 분실·refresh 체인 끊김·60일 미사용) / `revoked`(최종).
- 재발급은 **P5가 USB 보드 API(고정 인증서 TLS + 저장된 보드 토큰)로 `relay/status`에 답한 직후에만** 한다 = 기존 신뢰(등록된 보드 ID·페어링 비밀·P5 boot)를 다시 확인한 뒤. 클라우드 쪽도 비밀 토픽 + binding이 맞아야 한다.
- P5가 자기 세션을 거부당하면 상태 `lost`를 보고하고, 보드가 새 티켓을 주면 지운다.
- **복구 안 함**: 410 `revoked`(보드 등록 해제·보드 교체·재페어링으로 끝난 토픽) → 보드는 영구 중지, 재시도 없음. P5는 보드 등록 해제/교체 시 그 보드의 클라우드 페어링을 revoke하고(오프라인이면 1분→1시간 백오프로 재시도, 재시작 후에도 이어서) 로컬 세션 파일을 지운다.
- 백오프: 실패 시 1분에서 두 배씩, 최대 1시간. 성공하면 초기화.

### 10.4 오프라인 내성
- 네트워크 호출은 관리자 전용 세마포(문맥 취소 가능)로 직렬화되고, 상태 잠금은 네트워크 호출 동안 잡지 않는다. `Status()`는 절대 막히지 않고, `Config()`는 준비 안 됐으면 즉시 반환.
- USB 페어링·USB 인증·방 열기·경기·결과 확인 경로는 발급 서버를 부르지 않는다.

### 10.5 Supabase (HOJA-Classroom-Relay) 조사·적용 결과 — 2026-12-19
- 읽은 것: 테이블 있는 스키마는 auth·storage·realtime·vault·supabase_migrations와 시험 스키마 2개뿐(public 앱 테이블 없음 → 이 프로젝트에 게임센터 데이터·채널 정책 없음). Realtime publication 테이블 0개.
- 적용 전 `realtime.messages` 정책: `trial_receive_broadcast`(SELECT), `trial_send_broadcast`(INSERT) — 둘 다 authenticated, broadcast, 토픽 `^hoja-p5-v2-[a-f0-9]{48}$` + `hoja_relay_trial.membership` 존재. `hoja_relay_trial`: 행 8, 토픽 4.
- 소유자 게이트 검토: 새 정책 2개는 같은 접두어 정규식으로 고정, 허용만 추가(OR), 조건은 `hoja_relay_issue_trial.membership` 행 존재(RLS상 자기 사용자+세션 행만 보임). 기존 4개 토픽은 위 10.1 장치로 발급 불가 → 다른 토픽 권한 변화 없음. authenticated가 두 스키마 USAGE·membership SELECT를 이미 가져 정책 평가 오류로 다른 join이 깨질 위험 없음. → **적용함**(마이그레이션 `hoja_relay_issue_realtime_owner_gate`). 적용 후 정책 4개.
- 복구 마이그레이션 `hoja_relay_issue_recover` 적용, Edge Function v2 배포(verify_jwt=false). 실호출: issue → 503 disabled, 키 누락 → 400, 위조 bearer 없는 renew → 401.
- 상태: **발급 스위치 OFF**, pairing 0, 묘비 0, `relay.hoja.invalid` Auth 사용자 0. authenticated는 새 함수 실행·묘비 조회 불가, service_role도 함수 실행 불가(함수는 소유자 연결로만).
- Auth 설정(세션 timebox·inactivity, refresh token 재사용 간격)과 Realtime 설정: MCP로 읽을 수 있는 읽기 전용 경로가 없어 **미확인**(설정 변경 없음). 소유자가 대시보드에서 확인 필요 — timebox/inactivity가 켜져 있으면 그 시간에 세션이 끊기지만, 이제는 `lost` → USB 재확인 후 자동 재발급으로 복구된다.

### 10.6 검증 상태 (통합 브랜치)
확인됨(CI): SQL 단언(첫 발급, P5 claim, 탈취 거부, 재발급 시 이전 세션·티켓 무효, revoke 묘비·sweep 후 유지, 묘비 토픽 create 거부, 같은 보드 새 토픽 허용, 수동 시험 토픽 거부, 스위치 OFF, 클라이언트 접근 거부, 재적용 거부); Deno 로직(복구 재발급, 탈취 거부, revoke→410 포함 경합, 새 토픽); Go 브로커(Ubuntu+Windows: USB 재확인 후 발급, 분실 세션 자동 복구, 명시적 회수 미복구, 백오프 상한, 발급 서버 멈춤 중 호출 비차단, 등록 비차단, 발급 서버 멈춤 중 USB 경기 응답 900 ms 미만 후 자동 완료); P5(race: lost 보고·해제, 보드 해제 시 클라우드 revoke 재시도, 발급 서버 멈춤 중 USB 비차단); 교사 창 문구 검사.
확인 안 됨(현장): 발급 ON 상태의 실제 Auth 사용자 생성·로그인·refresh·삭제, 실제 Realtime join 허용/거부, Windows 실기 DPAPI·실기 P5, 다음 날·재부팅·업데이트 후 클라우드 전환, 실제 60일/토큰 분실 복구, Auth 세션 설정값.
알려진 한계: 보드 해제 시 양쪽 모두 살아 있는 세션이 없으면 묘비를 쓸 수 없다(옛 보드는 USB 재확인을 못 하므로 로컬에선 복구 불가지만, 토픽을 아는 쪽이 클라우드에 issue를 부를 수는 있음). Realtime 권한은 join 시점 판정(회수 즉시 차단은 봉인 펜스가 담당).
