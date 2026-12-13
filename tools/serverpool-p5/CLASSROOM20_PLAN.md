# HOJA classroom pilot — 2026-12-14 (NOT RELEASE)

Priority: Puzzle Bubble -> Air Hockey -> HOJA 1.5. This specific kit is **Puzzle Bubble only**. Air hockey is separate H2 development, not qualified for this kit.

## Exact build pair
- Windows full isolated kit: teacher-tools run 49108270507, artifact 16673816898 (8/8 PASS); P5 broker source 94de67d93da9a783f8cd250651eab05e8af3b775; archive SHA256 09a391df9349d48833f59dc692ca6da0bfeda6805822ad09ec3dd15a5294e896.
- Phone binaries: unchanged P5 implementation from 94de67d93da9a783f8cd250651eab05e8af3b775, game ceb1a64dc1d3950827fb52455c0ab0945f3608c8; pilot branch adds only test/provisioning/documentation/workflow. Download the successful classroom20 artifact, verify SHA256SUMS. Do not mix older phone kit.
- S25 main P5, Flip5 game host, Windows board, Pixel1 and iPad smoke students. Mac or approved technician PC with authorized ADB and OpenSSL; no forwarding. If Windows application control blocks any executable, stop and obtain authorized execution from school IT; do not bypass policy. If the Mac is used to provision, it must remain connected for the helper session. Use unique temporary dirs only; no APK/profile/update changes.
- Do not start until Claude's owned device tests are stopped and ports free. Never kill unrelated processes.

## Field gate before students
1. Verify archive/inventory and binaries; run the isolated Windows kit normally, without changing execution policy. Confirm private LAN reachability and allowed ports (S25 28864, Flip5 28862/28863). ADB only for setup.
2. Run `node field-lan-setup.mjs main=<authorized-S25-serial> game=<authorized-Flip5-serial> expectedP5=<P5_SOURCE_COMMIT contents>` from the extracted phone kit. Use fresh credentials, approve only exact board. Helper config is 20 seats, bubble only. Keep credentials and actual serials out of logs.
3. Real QR scan on two student devices, character selection, live shots/attacks, score and timer, reconnect, final durable ACK. Use aliases T01/T02, no student real names, no rewards. Stop on any fail. Restart test-owned phone processes fresh before 20-player room if needed; no destructive restart during student play.
4. Open private individual Puzzle Bubble, set expected 20, 90 seconds; prepare, display class QR, all 20 joined and connected, then start. Students use T01–T20 / numbered seats, no formal grades. If fewer than 20, teacher decides whether to proceed with smaller pilot; record actual count. First round no forced server failure.
5. Record only aggregate joins, connection drops, visible stalls, latency if measured, final student count, ACK, CPU/thermal if available. Student browser/board failure: stop introducing new matches, restore normal lesson. Do not treat synthetic success as Wi-Fi/phone validation.
6. Optional separate small technical recovery match after class. Keep normal installed board untouched. Stop only owned processes and clean temporary files; no shared credentials in reports.

Go/no-go: actual board->P5 auth, P5->game, two actual student devices, student UX and saved result must pass first. If Windows policy remains blocked or student LAN isolation prevents access, do not run the 20-student trial. No security weakening or production rollout.

Air hockey follows only after portable H2 runtime, game host WS, student renderer, per-match isolation, real device and multi-duel orchestration qualify. HOJA1.5 follows with independent LIVE engine.
