# Dual Windows launcher candidate — NOT RELEASE

Single-board trial only, default off. Builds the existing pinned isolated
Windows launcher, embeds the current dual-capable native broker as the
verified hockey resource, and routes the multigame pipe to it only when
`multigame-candidate.flag` AND `dual-transport-trial.flag` are present and
`hockey-candidate.flag` is absent. The regular multigame and hockey
branches keep the prior broker and profile. In dual mode the isolated
profile is `dual-native-profile`; no native pairing dialog can pair it
(the trusted provisioning step must prepare protected board.dat and
dual.dat first). No flag, profile or credentials created automatically.
If dual and hockey flags coexist, neither manager starts. This is initially
a single multigame/Puzzle Bubble trial, not a combined all-game migration.

The native host verifies the alternate embedded executable before each
start and sends the fixed --dual-trial switch. No web-supplied command-line
flags or credentials. Explicit host shutdown allows up to 5s for cleanup;
then normal process kill behavior. Existing field-kit smokes still run
without the new flag, to detect regressions; actual dual flag and live ADB
or cloud run require approved local profile. UI remains read-only in
minimal mode. Do not use in production or alongside Codex's health client.

Next: trusted provisioning (DPAPI/boot-bound credentials and private RLS),
real flag-mode E2E fixture and durable handoff restart recovery.
