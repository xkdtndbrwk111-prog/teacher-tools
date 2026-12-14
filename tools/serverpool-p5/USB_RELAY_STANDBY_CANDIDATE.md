# USB-detach cold standby for the P5 relay receiver — candidate only

Branch `claude/p5-usb-standby-20261214`, based on the sealed relay candidate
098c686. Default off: nothing changes unless the board config has both
`dualTransport:true` and a `relay` object.

## What it does
- The phone app watches its own USB data link (Android `USB_STATE`: connected,
  configured and the ADB function) and reports it to P5 over the existing
  loopback admin API with the admin bearer token:
  `POST /v1/usb-link {"state":"present"|"lost","seq":N}`; `GET /v1/usb-link`
  returns counters only (no secrets, no student data). `seq` must strictly
  increase within one P5 process; replays and stale reports get 409.
- P5 runs the relay receiver only while
  `USB lost || some board fence is on "supabase"`.
  A stable USB link means zero relay connections. A loss starts the receiver
  at once, before the board asks, so the board's relay activation can be
  received (the gap noted in the 12/14 handoff: a cold standby cannot receive
  without a receiver).
- A returning cable does not stop the receiver while the board is still on the
  relay. It stops after the board re-activates USB (fence back on `usb`), or at
  once if the board never left USB (a brief unplug).
- The link report is a hint only. It cannot move a fence, authenticate, open a
  room or touch board state; the existing epoch fence still rejects delayed
  relay packets after USB return.
- A receiver that fails is restarted with backoff 1s doubling to 30s, reset
  only after it stayed up for 30s, so a broken relay or flapping cable cannot
  hammer the relay service.

## Receiver modes
`relay.mode` picks a factory in `relayReceiverFactories`; unknown modes are
rejected at startup.
- `probe`: no network; marks the receiver running so phone detection and
  start/stop timing can be tested on a device.
- `private-realtime` (`board_relay_realtime.go`): the P5 peer of the wire in
  issue #178 comment 7694494148 / native candidate 0d2e80e. Topic
  `realtime:hoja-p5-v2-<48 hex session>`, vsn 1.0.0, join `private:true`,
  broadcast `ack:true,self:false`, presence off, `postgres_changes:[]`,
  `access_token` = short-lived authenticated JWT. Receives `hoja-p5-request`
  `{exchangeId,packet}` (exact two fields, 48-hex ID, strict standard base64,
  not `meta.replayed`), passes the sealed v2 bytes to the existing
  `sealedBoardRelay.handle`, and broadcasts `hoja-p5-reply` with the same
  `exchangeId`. Undecryptable packets get no reply. Duplicate deliveries get
  the cached reply (last 64) instead of re-execution. Phoenix heartbeat 25 s;
  `phx_error`/`phx_close`/system error/denied join end the run, and the
  controller restarts it with backoff. The join is dropped 60 s before JWT
  expiry; the restart re-reads the session file, so rotation means rewriting
  that file.
- Session file `relay.sessionFile`: absolute path, regular file, mode 0600,
  fields `endpoint` (`https://<20 chars>.supabase.co`), `publishable`
  (`sb_publishable_…`), `jwt`, `session`, `boardId`, `boardToken`, `key`
  (base64, 32 bytes). Same local-only JWT filter as the native candidate
  (role `authenticated`, `sub`, exp > now+60 s); the server JWT check and
  private-topic RLS are the real authorization. No provisioning exists yet:
  who issues the P5 JWT, how the board token and session key reach the phone,
  revocation and rotation all remain blockers. No credentials in Git or APK.

## Cable attached but USB path dead (review)
Phone-side USB_STATE stays "present" in these cases, so the physical hint
alone does not start the receiver:
1. PC ADB server killed/restarted, forward removed, board app crashed.
2. Phone RSA authorization revoked while the cable stays in.
3. P5 USB listener 127.0.0.1:28866 hung while P5 itself is alive.
4. PC asleep or locked, USB port suspended but the link still enumerated.
5. P5 process dead: the phone service already stops all children; nothing can
   receive, the board must show offline (unchanged).
For 1–4 the candidate adds an opt-in rule `relay.usbSilenceMs` (3000–600000,
0 = off): if an authenticated USB board request was seen before and none for
that long while the fence is on USB, the receiver starts (`usbSilent` in
status); the next authenticated USB request stops it again. It needs a
bounded board USB keepalive (for example `GET /board/v1/transport/state`)
shorter than the threshold, which is GPT's call; without it an idle board
would open the relay, so the default stays off. Board side must still treat
a failed relay exchange as offline, never as proof.

Receiver readiness (missed first broadcast): broadcasts are not stored. After
an unplug the phone needs about 1.5 s debounce plus socket+join time before
it can receive. A board request sent earlier is lost and the native candidate
fails closed after 15 s without retry. Suggested (board side decides): a
bounded new exchange after that timeout reusing the same activation
`requestId` (activation is idempotent), and measuring unplug→joined latency
on the real project.

## Mac-only test failures (explained)
`TestCrossRecordAuditExactAndFailClosed` and `TestOfflineAuditDoesNotWrite`
fail on macOS only. Cause: `t.TempDir()` is under `$TMPDIR=/var/folders/…`,
and `/var` is a symlink to `/private/var`. `crossFiles` and
`loadOfflineMain` deliberately reject any path whose `EvalSymlinks` differs.
Reproduce: `go test -run 'TestCrossRecordAudit|TestOfflineAudit' .` on macOS
fails; `TMPDIR=$(cd "$TMPDIR" && pwd -P) go test …` passes. Linux CI is not
affected. Test environment only, no code change made.

## Verified (2026-12-14, this Mac)
- `go vet ./...`; `go test -race ./...` all pass with the resolved TMPDIR.
- Receiver against a scripted Realtime socket: exact join config, activation
  through the relay moves the fence to supabase epoch 2, reply echoes
  exchangeId, wrong topic/replayed/extra field/reply event ignored,
  duplicate gets cached reply, denied join/phx_error/system error fail
  closed, heartbeat, JWT expiry restart, session file permission checks.
- USB silence rule: no relay before first USB contact, start on silence,
  stop on next USB contact.
- Real P5 process with `relay:{mode:"probe"}`, driven by the Android
  `PoolAdminHttp` Java client: listeners 28780/28864/127.0.0.1:28866; lost →
  receiving, replayed seq rejected, present → stopped (starts 1, stops 1).

Not verified: real phone, real board, ADB forward, real Supabase project
(no TLS WebSocket test against a real server), join latency.
