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
`relay.mode` picks a factory in `relayReceiverFactories`. Only `probe` exists:
no network; it marks the receiver running so the phone detection and the
start/stop timing can be tested on a device. The real private Supabase
receiver (session provisioning, channel authorization, the sealed v2 adapter
wiring) is owned by the board/Supabase side and plugs in as another factory
with the same `Run(ctx)` contract. Unknown modes are rejected at startup.

## Verified (2026-12-14, this Mac)
- `go vet`; `go test -race` standby tests x5, full suite: only the two
  pre-existing macOS-only failures (`TestCrossRecordAuditExactAndFailClosed`,
  `TestOfflineAuditDoesNotWrite`), which fail identically on 098c686.
- Real P5 process with `relay:{mode:"probe"}`, driven by the Android
  `PoolAdminHttp` Java client: listeners 28780/28864/127.0.0.1:28866; lost →
  receiving, replayed seq rejected, present → stopped (starts 1, stops 1).

Not verified: real phone, real board, ADB forward, any Supabase traffic.
