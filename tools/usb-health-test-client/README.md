# usb-health-test-client — 2 s USB health / 8 s silence trial (TEST ONLY)

Not the HOJA board, not GPT's automatic transition manager, not for release.
It stands in for the board's 2 s USB health request so the P5 trigger
`relay.usbSilenceMs=8000` can be tested on a phone. Owner of the phones,
cable, ADB server and forwards: **Codex**. Synthetic data only.

What it can do (nothing else):
- `pair`: `POST /board/v1/pair/request` + `/board/v1/pair/claim` (teacher approves on the phone).
- `health`: `GET /board/v1/transport/state` every `-interval` (2 s), optional pause.
- `once`: one `GET /board/v1/transport/state`.
It never calls transport/activate, rooms, receipts, results, the admin API or
Supabase, and never runs `adb`. Trust is the certificate SHA-256 pin shown on
the phone; the connection goes only to `127.0.0.1:<forward port>` and presents
the logical host `<phone Wi-Fi IP>:28864`.

Pins: P5 `candidate/p5-unified-usb-relay-20261214` 382233c (CI 49263486364),
Android `claude/usb-detach-standby-20261214` 30949be, test app
`kr.hoja.classroom.usbunified`, APK SHA-256
`3570a593ae7e68d632fcdfe91af530797fe269df359392c806ebe2456524eb3b`.

## Build
Go 1.23+ (stdlib only):
```
cd tools/usb-health-test-client
go test ./...
GOOS=windows GOARCH=amd64 go build -o usb-health-test-client.exe .   # classroom/home Windows PC
go build -o usb-health-test-client .                                  # macOS/Linux
```
CI workflow `usb-health-test-client.yml` also uploads Windows/macOS/Linux binaries.

## Do not run together with
- GPT's native board / automatic transition manager on the same phone app:
  one board per class, and two health senders would hide silence.
- Another board already paired to this test app's class (pairing conflicts:
  revoke it first or use a fresh install of the test app).

## Procedure (per phone: S25, then Z Flip5)
1. Install the test app, 단일폰 시험 준비·시작 on Wi-Fi, cable to the PC,
   USB debugging on, RSA allowed.
2. Create one exact forward (record its number; remove only this one later):
   `adb -s <serial> forward tcp:0 tcp:28866` → prints the local port.
3. On the phone: tap the server notification → 교실 서버 관리 → 호자보드 연결 코드.
   Note 서버 `IP:28864`, 인증서 지문 (pin), 8-digit 연결 코드 (valid 120 s).
4. PC: `usb-health-test-client pair -forward 127.0.0.1:<port> -host <IP>:28864 -pin <지문> -code <코드>`
   then on the phone 교실 서버 관리 → 연결 요청 확인·승인. The client writes
   `usb-health-test-creds.json` (0600). Synthetic board; delete it after the trial.
5. Baseline: `usb-health-test-client health -duration 60s > baseline.jsonl`.
   Phone "USB·클라우드 대기 상태": 수신기 꺼짐, no 8초 line. Every line status 200.
6. Silence: `usb-health-test-client health -duration 60s -pause-after 20s -pause-for 14s > silence.jsonl`.
   Watch the status button around 29–31 s: 수신기 켜짐 and
   "케이블은 연결됐지만 보드 응답 8초 이상 없음"; after 34 s it must go back to
   꺼짐 (켜짐 +1, 꺼짐 +1). Expected trigger: 8 s after the last 200 line,
   plus up to 1 s.
7. Short pause below threshold: `-pause-after 20s -pause-for 6s` → no change
   (gap 6–8 s < 8 s; counters unchanged).
8. ADB-only loss with cable in (run `health -duration 120s` in another window):
   a. `adb -s <serial> forward --remove tcp:<port>` → client lines show transport
      errors; ~8–9 s later 수신기 켜짐. Re-create a forward (new port) and start
      a new `health` with an edited `forward` in the creds file → 꺼짐.
   b. `adb kill-server` (only if no other test uses this ADB server) → same
      expectation; `adb start-server`, re-authorize if asked, new forward.
   c. USB debugging off, then 설정 → USB 디버깅 권한 승인 취소: the phone's own
      detector reports 분리 within ~1.5 s (debugging off) — record which path
      triggered (분리 vs 8초 무응답).
9. Screen off / battery saver: repeat 5 and 6 with the screen locked (read the
   status after unlocking) and with battery saver on; record trigger time.
10. After the client stops sending, the 8 s rule will start the receiver again
   (expected). Stop the test server from the app afterwards.
11. Clean up: remove only your forward (`adb forward --remove tcp:<port>`),
   delete `usb-health-test-creds.json`. Keep the apps installed.

Record per run: phone, Android version, JSONL files, time of last 200 line,
time 수신기 켜짐/꺼짐 seen, counters before/after. This app is probe mode:
"수신기 켜짐" is NOT a Supabase switch success.

## Verified by Claude (2026-12-14, macOS, no phone)
Unit tests with a fake TLS P5 (route allowlist, pin mismatch sends nothing,
Host header, pairing wait, pause schedule). Real P5 382233c process with
`relay:{mode:"probe",usbSilenceMs:8000}`, its USB listener 127.0.0.1:28866
used directly (no ADB): real pairing + admin approval, health every 2 s with
a 14 s pause after 10 s: last request ≈8 s, `usbSilent`/receiver on at
≈17 s, off at ≈24.5 s right after requests resumed (starts 1, stops 1);
13/13 requests 200, max latency 6 ms.
