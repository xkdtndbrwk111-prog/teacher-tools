# Five-game Android integration handoff — candidate only (2026-12-15)

Owner boundary: Claude Code handles Android lifecycle/provisioning; Codex handles authorized physical device trials. GPT owns shared contracts and Windows board. Do not alter the frozen school USB kit or the current operational app. First finish the existing two-game USB gate. No actual device/install/publish permission is implied.

## Verified inputs
- P5 `d84635ca55ad3daea7fb98671a16e8b9aefecbda`, build tags `hockeyclass extrarostertrial`.
- Game host `ae4e131692ad07ec48a200c3572651b85fb6491c` in hoja-minigames, build tag `extrarostertrial`; explicit reusable option. Native host per-game capability and ACK-gated rearm already verified.
- Windows candidate `c599fff8386269e7da6c94787fd7716212184768` (separate branch, build in progress).
- P5/host actual timed separate-process [single](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49442173168) and [two-round](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49442958656) trials 4/4 each; V3 setup/projection [UI](https://github.com/xkdtndbrwk111-prog/teacher-tools/actions/runs/49443665050) PASS. No physical device proof.

## Current Android gaps (frozen Android 6b7d171)
- PoolService starts and validates only bubble/hockey, discovery uses discover-bubble/discover-hockey.
- PoolProvision fixed provisioning schema and enrollment contains only field-game/field-hockey; current cert and PIN are shared per approved private deployment, server/control secrets must remain distinct.
- PoolAdminPanel and PoolAdminHttp currently expose only two host discovery/status actions.
- Do not reuse old credential envelopes silently. Propose a versioned strictly validated isolated schema; retain older accepted modes/roles without migration or downgrade. Review local provisioning helper and allowed admin requests together.
- Keep P5 fixed board TLS Wi-Fi :28864 / USB loopback :28866 and existing student/control endpoints untouched. Design a nonconflicting per-game student/control allocation, bind to approved private interface and enforce exact host IDs/capacity. No new public endpoints, no extra ADB command.
- Same physical device group for all colocated hosts; P5 continues to enforce exclusive game reservation. Single phone default. Do not assume that five idle JVM/Go/JS engines plus a live game fit memory/thermal budget; measure idle and running resource costs first. If needed, propose explicit on-demand host lifecycle with authenticated readiness and no stale boot/receipt, rather than weakening limits. Avoid allowing five simultaneous games.
- Engine contract: stairs 40 s, 2..30; fish 120 s, 2/4; dance 63 s, 2. These are validation maxima, not phone capacity claims. Initial trial should use the tested small configurations, then qualify capacity with measurements.
- Keep HOJA1.5 runtime and existing assets separate. Never send name/score/QR over minimal cloud path.

## Acceptance gates
1. Isolated Android branch; pinned ARM64 PIE build with tags above. Existing two-game configuration remains valid; new feature default off. No signer change on installed app; separate candidate artifact with signer/hash report, no install.
2. Provisioning positive/negative tests (unknown host, duplicate secret, conflicting endpoint, wrong role/class, tampered envelope, stale boot), admin allowlist, start/stop/rollback, single-device group exclusion.
3. Actual Android synthetic small matches each, separate new roster/QR/session/results/ACK for two consecutive matches; no real students. P5 restore, process failure and resource measurements. Test both no roster and linked roster where contract permits.
4. Full Windows candidate with approved USB/relay fencing only after existing USB gate; QR, V3 result and verified next-game flow, no detail in minimal mode. Verify reconnect and no automatic uncertain-command replay. 22-seat existing games and larger stairs load remain separate qualification.
5. Separate approval for APK deployment, operational configuration, and any physical test. No production secrets or data in source/log/artifact.

This is an implementation handoff, not a claim that Claude Code or Codex has started work.
