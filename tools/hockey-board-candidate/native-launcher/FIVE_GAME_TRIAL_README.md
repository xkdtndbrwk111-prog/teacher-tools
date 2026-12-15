# Five-game Windows board candidate — NOT RELEASE

This is an unsigned isolated Windows board payload, **not an installer or update**.
Never replace an existing school trial or the operational board. The previous frozen two-game USB kit is the first field-test priority.

- Base: exact signed 1.66.75 archive checked by SHA-256.
- UI/native broker: candidate/five-game-workspace-20261215 at 16a2fe569ff4a88793fd1ecd99e86c10344b4486, plus build-only changes.
- Extra roster option: compiled only in this isolated candidate; requires trusted dual-trial native startup, tagged broker identity, authenticated P5, and matching game host capability.
- The existing frozen Android field APK starts only Bubble and Hockey; do not use it with this kit. Only the matching five-game candidate with verified CI, hashes and separate approval may be used. Do not run two server apps concurrently. First finish the frozen USB-only gate.
- Required separate P5 source: c87828cd084c0b1bbbca5874c5ef7ed90b1b2e21 (hockeyclass extrarostertrial).
- Required separate game host: 35294bc9c67f105c9ac86b256eb08e42ce9e49f2 (extrarostertrial), approved reusable option. Android candidate bf5a9c1ba8ea1a8cf27930c090990ab21806a685 (package kr.hoja.classroom.fivegame, schema HOJA-PROVISION-2, combined-only, two seats per game). Idle VM optimization opted in by that candidate. APK CI and field verification/installation remain separate.
- Prepare only creates a new private test directory; it does not start a process. Do not run/modify phone or provision until authorized. No production credentials or student data.

CI smoke uses isolated synthetic baseline/default-off/unpaired paths. This package does not prove physical USB, five-game actual WebView2, Android hosting, or max-capacity performance. Use only two seats per game; no production credentials. Actual private-relay profile requires an authorized synthetic trial, never dummy tokens.
