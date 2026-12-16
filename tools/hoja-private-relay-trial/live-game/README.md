# Mac live-game field kit — TEST ONLY
Use the verified APK 89fe3ad and existing synthetic test project. Do not change operational data or permissions without approval.
Install the browser dependency in this dedicated folder only (before minting tokens):
```sh
npm install --no-save --ignore-scripts playwright@1.51.1
node students.mjs --preflight --chrome "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
```
If Chrome is not installed, use the pinned Playwright Chromium: `npx playwright install chromium`; omit --chrome.
After a reserved room is set up with the board stand-in, use `ctl invite` to create the owner-only invite URL file. Do not print its contents. Run in a separate terminal:
```sh
node students.mjs --game puzzle-bubble --invite /absolute/private/invite-XXXXXX.url --out /absolute/private/bubble-students.jsonl --chrome "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
```
Use --game air-hockey and a new invite/output for second game. Tool joins two separate browser contexts, selects HOJA/SUMAKSAE, waits for the teacher's real start, performs repeated actual mouse inputs and records only whitelisted diagnostic counters, phase, tick and score where available. Default headless synthetic browsers; --headful optional. The agent still performs board actions, physical unplug/rearm, verification of durable result and cleanup. A browser finish is not proof of stored result. Never run a real class or log credential screens. Fixture CI is tool verification only, not a game/relay test.

Field repair: invite writes a private ASCII-suffix filename and reports any write failure; existing invitation must be removed explicitly after use. Bubble defaults to 4000ms varied aim (not a guaranteed long game); use --interval-ms 8000 --aim sweep for handoff timing and record actual gameplay. Hockey default 800ms. USB-only ctl result-status reads the existing authenticated review evidence (stored P5 result and game ACK required by P5) and boardReviewed flag without mutation; not proof of actual coin ledger or restart durability. No result confirmation/write is issued by this test tool.
