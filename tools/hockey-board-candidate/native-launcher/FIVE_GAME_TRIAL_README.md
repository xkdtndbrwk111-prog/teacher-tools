# Five-game Windows board candidate — NOT RELEASE

This is an unsigned isolated Windows board payload, **not an installer or update**.
Never replace an existing school trial or the operational board. The previous frozen two-game USB kit is the first field-test priority.

- Base: exact signed 1.66.75 archive checked by SHA-256.
- UI/native broker: candidate/five-game-workspace-20261215 at 16a2fe569ff4a88793fd1ecd99e86c10344b4486, plus build-only changes.
- Extra roster option: compiled only in this isolated candidate; requires trusted dual-trial native startup, tagged broker identity, authenticated P5, and matching game host capability.
- The existing Android field APK starts only Bubble and Hockey. It cannot provide all five games. Do not run this new kit against that APK as a five-game trial.
- Required separate P5 source: d84635ca55ad3daea7fb98671a16e8b9aefecbda (hockeyclass extrarostertrial).
- Required separate game host: ae4e131692ad07ec48a200c3572651b85fb6491c (extrarostertrial), approved reusable option. Android role lifecycle, provisioning, port assignment, capacity and APK signer/installation need separate approval and testing.
- Prepare only creates a new private test directory; it does not start a process. Do not run/modify phone or provision until authorized. No production credentials or student data.

CI smoke uses isolated synthetic baseline/default-off/unpaired paths. This package does not prove physical USB, five-game actual WebView2, Android hosting, or max-capacity performance.
