# P6 field LAN test — isolated candidate, not a release

## Pinned hardware and boundary

- S25: main P5 only. Flip5: individual Puzzle Bubble game host only.
- Windows: isolated full Native launcher with private stdio broker, teacher-controlled pairing.
- Pixel 1 and iPad: student browsers, direct Wi-Fi HTTP/WebSocket to Flip5. Prefer actual Pixel+iPad, not two simulated seats.
- ADB permitted for copying test binaries, starting/stopping owned processes, logs and S25 loopback **provisioning only**. No adb forward/reverse or proxy for control/game traffic.
- No Supabase, no public backend, no real pupil data. Test names/seat numbers only.
- Existing APKs, signed board installation, profiles, shortcuts, update channel and existing app data untouched. Do not stop a process you did not create.

## Preparation (technician/field agent)

1. Verify artifact run success, source commits and every SHA256SUMS file. Use the paired game and P5 Android ARM64 binaries, plus exact Windows overlay identified in handoff. Do not substitute a release binary or expose secrets in logs/screenshots.
2. Identify private LAN IPv4 addresses from the actual devices. Check that Windows, S25, Flip5 and student devices are on a reachable classroom network; record anonymized subnet evidence. Verify designated test ports are free. Provision fresh dedicated temporary directories on both phones; no writing into existing app storage.
3. Generate fresh random P5 admin token, game discovery HMAC key, separate game control HMAC key, private-IP SAN certificates and pins. Bind game student/discovery endpoint to Flip5's private IPv4:28862 and control TLS endpoint to Flip5:28863. Bind P5 board TLS endpoint to S25:28864 and admin to S25 loopback:28780. Use current host command flags and config schemas in pinned source; never put tokens or admin control on student URLs. Android binaries are not APKs. Use ADB only to place/run files on their target phones.
4. Start actual game process and actual P5 main. Provision enrolled host through S25 loopback /v1/discover. Check online and eligible. Use loopback /v1/board/pair/open and approve only the exact intended board ID/class after native Windows pairing request; check preapproval claim rejection. Do not perform room open/setup/start through admin, since those must come from the board UI.
5. On Windows use isolated payload/profile (not installed production). Confirm candidate flag, original 75 local server, actual tray menu, and verified P5 IP SAN/certificate SHA-256. Enter the one-time 8-digit code through the native teacher dialog; approval on S25; check paired class label. Never expose credentials to JS. If board port 17439 is occupied, close the existing board normally before starting isolated test; do not kill unrelated listeners. No public/other-class controls should be usable.

## Acceptance (each item PASS/FAIL/NOT RUN, not inferred)

| Gate | Required evidence |
|---|---|
| Board→P5 | Real Windows tray pairing, exact own class, direct TLS LAN, pin checks. |
| P5→Flip5 | Actual discovery, signed capabilities/setup, reservation/session binding. |
| Room | Board opens private individual Puzzle Bubble, prepares lobby, teacher ready, starts; duplicate click does not duplicate room. |
| QR | Large own-class QR is scanned on both devices; exact private host URL and fragment; QR closes; no fresh joining after start. |
| Student | Pixel and iPad choose characters, play actual match, attacks visibly originate at game board, real sprite effects and separated HUD. |
| Display | Correct numbered student tiles, alive/out, score, remaining time, disconnect/rejoin; not only aggregate; no fake data on disconnect. |
| Reconnect | Re-scan own-class QR on existing student device, session restored, no second seat. |
| P5 restart | Owned P5 process restart during play; student gameplay/ACK continues; board recovers same room and newer read epoch. |
| Final | Exact saved result acknowledged once; actual winner separate from score ordering; restart restores same record. |
| Game restart | After durable result before ACK, test controlled recovery in a fresh match; do not disrupt unrelated devices. |
| Load | After 2 physical students, synthetic 20/30/60 separately; record p95 latency, FPS, CPU/memory, dropped inputs, display read cost. |
| Cleanup | Stop only owned test PIDs, remove isolated temporary dirs/secrets, retain anonymized logs and hashes, confirm existing app and updater unaffected. |

The field candidate supports only own-class individual Puzzle Bubble through the new bridge. HOJA 1.5 and other games need their separate host integrations; public room and team modes are not claimed. Actual student names, formal rankings and cross-class authority are not finalized. Stop on a failed gate and preserve evidence; do not downgrade auth, replace real calls with simulation, or release on the basis of these tests alone.

## Guided local provisioning

The field artifact now includes `field-admin-android-arm64` (loopback-only provisioning, no match mutations) and `field-lan-setup.mjs`. On the technician computer, extract the exact verified artifact, with Node 22+, ADB and PowerShell 7 available. On Windows the helper uses Windows CNG via .NET CertificateRequest for ephemeral ECDSA P-256 self-signed certificates with private-IP SANs, verifies the IP, curve, signature and key match, and derives the SHA-256 pin from DER; it does not call OpenSSL. Run:

```sh
node field-lan-setup.mjs main=<authorized-S25-serial> game=<authorized-Flip5-serial> expectedP5=<artifact-P5_SOURCE_COMMIT> pwsh=<absolute-path-to-pwsh.exe>
```

Use the actual authorized USB serials; do not put them into reports. Script checks model, WLAN address, ARM64, every packaged hash, then transfers verified binaries and creates dedicated configs/certificates. It provisions discovery over local S25 admin only and requests an explicit match of the Windows native pairing ID. All actual room/QR/start actions stay in the Windows board. `status` and `results` print sanitized aggregates; `restart-p5` explicitly restarts only the owned P5 candidate. `stop` terminates owned processes and removes temporary phone files. No ADB forwarding. If USB disconnects, ownership cannot be verified and cleanup may need manual inspection; do not kill arbitrary processes. This helper is syntax/unit tested, not a claim of actual device operation.
