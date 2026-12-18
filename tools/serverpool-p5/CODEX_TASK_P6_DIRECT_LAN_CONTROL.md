# Codex 작업 지시 — P6-C 직접 LAN 교사 제어

우선 이 문서와 아래 자료를 읽고 구현한다. 목적은 ADB forward를 제거하고 Windows 호자보드가 S25 P5 메인 서버를 직접 HTTPS로 제어하게 하는 것이다.

## 0. 작업 전 반드시 확인할 기준

### Repositories / pinned refs
1. teacher-tools — P5 server/controller
   - 작업 브랜치: candidate/p6-direct-lan-control-20261213
   - 시작점: candidate/p6-display-20261212 @ a3a41ee8617aebf47f3b1fb81ca59577509da307
   - CI baseline: 48982931870 SUCCESS
   - 기준 파일: tools/serverpool-p5/{main.go,http.go,core.go,discovery.go,binding.go,display.go,cmd/p6bridge/main.go,*_test.go}
2. hoja-minigames — game host
   - 작업 브랜치: candidate/p6-control-plane-20261213
   - 시작점: candidate/bubble-team-76-20261213 @ d936b27c0e3730fd2252caa52ef7d916c43bca5a
   - CI baseline: 49072261232 SUCCESS
   - 기준 파일: multiplayer/go-engine-probe/{host.go,host-entry.mjs,pool-discovery.go,pool-display.go,pool-*.go}, multiplayer/platform/{PHONE_HOST_ABI.md,POOL_BINDING_CANDIDATE.md,MATCH_TRANSPORT.md}
3. teacher-tools board UI proposal:
   - candidate/multigame-76-roster-20261213
   - tools/multigame76/ROOM_WORKSPACE_CONTRACT.md
   - UI contract only. Do not assume it is an implemented remote API.
4. HOJA-CLASSROOM-ANDROID:
   - candidate/serverpool-integration-20261212
   - debug-only P2 hello/prove wrapper only. Do not modify this repo, release APK, signing, official app, or Supabase in this task.

Read also:
- teacher-tools issue #178: https://github.com/xkdtndbrwk111-prog/teacher-tools/issues/178
- P5 spec: tools/serverpool-p5/P6_DIRECT_LAN_CONTROL_SPEC.md
- Game-side spec: multiplayer/platform/POOL_CONTROL_CANDIDATE.md

## 1. Scope and non-goals

Implement the direct LAN control plane in isolated candidate branches only.

Target topology:
- Windows HojaBoard Native Bridge ↔ S25 P5 over authenticated HTTPS/LAN.
- S25 P5 ↔ Flip5 game host over a separate authenticated HTTPS/LAN control endpoint.
- Student Pixel/iPad browsers ↔ Flip5 student HTTP/WS directly.
- P5 never relays student game packets.
- Existing read-only P5 /display/v1/events remains read-only and retains its own token.
- P5 /v1 admin API remains loopback-only. Do not expose global AdminToken or game admin bearer to LAN or browser.

Do not change game physics, rendering, audio, character balance, canonical BubbleSurvival rules, student admission policy, official Android APK, 1.66.75 operating board, production signing, or Supabase fallback. Do not publish or install a release build.

## 2. Before coding: report a source-grounded plan

Inspect actual code at the pinned refs and report:
- exact current P5 listener and display TLS configuration;
- exact game host student listener and pool hello/prove/display routes;
- exact loopback-only admin operations currently used by p6bridge;
- current binding/result schema and limitations;
- native Windows integration point and how it is packaged.
Do not infer a route from docs if the source disagrees. If the current local working tree has newer uncommitted work, preserve it and report before checkout/merge.

## 3. Implement the server-to-game control channel first

In hoja-minigames:
- Add a separate private TLS control listener to the Go game host, preferably on the same private Wi-Fi IP and a configured dedicated port.
- Expose only a strict allowlist under /pool/v1/control. Do not expose /api/admin/* on LAN.
- Add a per-host 32-byte ControlSecret and certificate pin. This secret MUST differ from P2 discovery secret, pool-display key, student player tokens, P5 admin token, and board token.
- TLS >=1.2, exact Host, IP SAN, redirect/proxy rejection, bounded JSON, rate limit, no Origin/CORS, private IPv4 only.
- Signed request fields: schema, serverId, hostBoot, commandId, nonce, expiresAt, action, reservationId, payload, payloadSha256, mac.
- HMAC domain: hoja-pool-control-v1. Canonical field order and method/path are fixed and unit-tested. Response is signed with a separate domain hoja-pool-control-response-v1.
- nonce is one-use, expiry <=5 seconds, replay rejected. commandId is durable/idempotent for mutations: same ID+same digest returns the same receipt; same ID+different digest returns conflict.
- Verify serverId and hostBoot against the actual running process. Host reboot invalidates old reservations; never let an old command act on a new boot.
- Allow only required operations: capabilities/status, setup, invitations, prepare/start, release/cancel-waiting, results, resultAck. Add end/rematch only if canonical host ABI has safe explicit semantics; otherwise advertise unsupported.
- Keep student HTTP/WS endpoint unchanged and direct. Do not send student packets through P5.
- Add control capability response from the actual running build: game IDs, supported modes, max classes, max seats, rounds, formats, result/ack support. Unknown is unsupported.
- Preserve P2 discovery and pool-display wire compatibility. If new control endpoint metadata is added to hello, version it; do not silently alter the P2 HMAC canonical payload.

## 4. Move trusted orchestration into P5

In teacher-tools:
- Extend P5, not the Windows sidecar, to own server selection, reservation, bind-intent, game setup, bind-game, start, roster sync, result fetch, durable result storage and game resultAck.
- Reuse existing binding.go invariants; preserve exact raw game result record text and keep game digest separate from P5 envelope digest.
- P5 uses P2 discovery only to authenticate server identity. It uses the new ControlSecret/TLS pin for game commands.
- Persist setup intent before sending setup. Never blindly retry ambiguous setup/start. Read authoritative status/receipt and reconcile.
- Store game result durably before ACKing game host. ACK is idempotent and retried only for the same resultId+digest.
- Extend P5 persisted state with safe version migration; retain existing rooms/results. Corrupt/unknown state fails closed.
- P5 must not expose the game admin bearer or P5 global AdminToken to Windows.
- Do not allow the teacher to choose serverId. Select an eligible server from authenticated runtime capability and capacity.
- Keep one authoritative room owner and boot/epoch fencing.

## 5. Add board-scoped direct LAN control on S25

Use the existing P5 TLS display listener/certificate if safe to share; otherwise justify a separate listener and document the port. Keep existing /display/v1/events unchanged.

Add /control/v1 routes with per-board authentication, not the global readToken:
- one-time pairing claim/complete;
- public room list;
- current room;
- open private/public room;
- join public room;
- room snapshot;
- class ready;
- start;
- invitation for this board's own class only;
- close/cancel waiting room;
- result read;
- event subscription/SSE.
Do not implement unsupported end/rematch as fake success.

Pairing:
- Generate a short-lived one-use code locally on S25, with attempt limit and explicit teacher approval.
- The board submits a stable random boardId and its locally configured class identity.
- Teacher approval binds boardId to classId/classLabel on S25.
- Issue a random 256-bit board token once; store only its SHA-256 hash on P5.
- Windows Native Bridge stores token with DPAPI CurrentUser. No token in JS, localStorage, URL, logs, or QR.
- Revoke/re-pair supported.
- For the first isolated field trial, a local-only P5 admin command over ADB shell may open/approve pairing. This is provisioning only: no ADB forward and no ongoing live control via ADB. Do not modify the official Android app in this task.

Board access:
- Each board is bound to exactly one authorized class scope.
- Private rooms are never returned by public list/notification.
- Public room notifications include room metadata only, no names/tokens.
- Each participating board receives only its own class QR/entry token.
- Board commands carry commandId, expectedRevision, and body digest. Reconcile ambiguous timeout by reading snapshot; never blindly replay mutations.
- Board reconnect restores current room, never auto-creates a new one.
- Per-board responses are filtered. Own-class names may be mapped from local roster; other classes expose number/status only.

## 6. Capability gates and honest UI behavior

Current host-entry setup allows individual with one class or class with two classes, one round. It does NOT yet allow team mode in the Go host setup adapter, 4+ class, or tournament/multi-round. Keep supports=false for those until host ABI changes and tests pass. Do not alter canonical game rules to force them through.

- private individual: enable only when runtime capability confirms it.
- public two-class battle: enable only when runtime capability confirms it.
- private team: disabled until Go host setup supports team.
- 4-class public: disabled until host maxClasses >= 4.
- tournament/multi-round: disabled until durable multi-round result and rematch semantics exist.
- active end/rematch: disabled until explicit authoritative host operations exist.
- waiting close is allowed only when no participant/active round exists.

The room model must use a generic class array and support future class counts without hardcoding two classes into persistence. Runtime capability still limits current UI.

## 7. Windows Native Bridge integration

After the P5 API is implemented and tested:
- Implement the smallest safe native integration point in the candidate Windows HojaBoard host.
- Native Bridge connects directly to S25 HTTPS using pinned certificate and board token.
- Browser JS calls only same-origin local routes and exposes window.HojaMultigameTransport.roomWorkspace per ROOM_WORKSPACE_CONTRACT.md.
- Do not connect browser JS directly to remote P5 or Flip5.
- Native bridge handles auth, TLS pin, SSE reconnect, request IDs, command receipts, and local roster mapping.
- The board token stays in DPAPI-protected native storage.
- No P5/game admin bearer in Windows config. No ADB forward. Do not modify the stable 1.66.75 installer. Create a separate candidate artifact only.
- If the existing native source/package cannot be safely modified without replacing the installed server, stop and provide a minimal separate candidate native sidecar plan. Do not patch stable files.

## 8. Test gates

### Unit/security
- P2 discovery unchanged and existing HMAC vectors still pass.
- Wrong ControlSecret, wrong board token, wrong class, expired nonce, replay nonce, wrong boot, stale epoch, tampered body, wrong Host, forwarded headers, Origin, redirect, certificate pin mismatch, oversized payload, unknown action all fail closed.
- command idempotency: same ID/body stable receipt; same ID/different body conflict.
- setup intent persisted before request; lost response reconciles; no duplicate setup/start.
- game result original bytes/digest preserved; P5 durable write before game ACK; duplicate result/ACK safe.
- board list never leaks private rooms; invitation returns own class only; other class names/tokens never leak.
- schema migration preserves old P5 rooms/results.

### E2E processes
Run P5, game host, and Windows native bridge as separate processes with generated test certificates and synthetic IDs/names. Do not use ADB forwards.
- board pair -> open private individual -> invitation -> student join -> start -> live status -> finish -> result -> ACK.
- two distinct synthetic board identities -> public room open -> other board joins -> each gets only its own QR -> finish.
- board bridge restart, P5 restart, game host restart/boot change; assert exact expected recovery/quarantine.
- assert student WS is directly connected to game host and remains alive if P5/board process stops.
- assert no normal Supabase traffic.
- run Go tests with race detector, game JS/Go host tests, native bridge tests, and full CI.

### Physical trial (only after CI success and explicit user approval)
Windows wired PC, S25 main, Flip5 game, Pixel 1, iPad:
- Windows -> S25 control HTTPS, direct LAN, no ADB forward.
- S25 -> Flip5 control HTTPS, direct LAN.
- Pixel/iPad -> Flip5 student HTTP/WS direct.
- actual QR, student selection, inputs/ACK, scoreboard, result save/ACK, board reconnect.
- use synthetic test names first; do not use real student names until privacy scope is verified.
- redact IP, serial, tokens, names, certificates from public logs.
- iPad Safari automation is optional. If Windows cannot automate Safari, user may operate iPad manually while Codex captures server ACK/logs. Do not block Android tests on Safari automation.

## 9. Stop conditions and final report

Stop and report HOLD if:
- P5/game source or actual Android process differs from pinned assumptions;
- certificate pin, ControlSecret, pairing approval, board class scope cannot be verified;
- current room/result schema cannot preserve durable binding;
- active room would be silently released/reassigned after host boot change;
- production branch/package would need to be overwritten;
- any secret or real student identity would be exposed.

Do not deploy to stable/main, publish APK, update official board installer, change Supabase, or run a live student match.

At completion report:
- exact commits and branches in both repos;
- API route/schema and capability matrix;
- CI run IDs and test counts;
- binary SHA-256 and source commit;
- proof ADB forward count is zero for live control;
- proof game traffic is direct to Flip5;
- proof normal Supabase request count is zero;
- known unsupported modes and remaining physical tests.

Do not claim the P6-C full field trial is complete until the physical gate passes.
