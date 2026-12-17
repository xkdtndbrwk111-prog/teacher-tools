# Native teacher enrollment contract
Design only; no executable changes. Based on e65a10f.
## Findings
native-pair-dialog.cs requires endpoint, SHA256 pin and 8 digit code. PairRequest/PairClaim in native-webview-pipe.cs explicitly reject dualTrial. The existing WebView operation allowlist intentionally excludes pairing. Do not remove these guards.
## Candidate
Native enrollment UI owns device selection, trusted endpoint/pin acquisition, explicit phone approval and protected provisioning. If trusted endpoint/pin acquisition is unavailable, show administrator setup required; never infer trust from USB presence. Preserve native-only secret handling and existing exact scope, single owner, recovery and no ambiguous claim replay. No browser access to credentials.
## Acceptance
No Python or PowerShell in teacher flow. One phone default. Cancel before request leaves profile unchanged; ambiguous claim enters recovery without retry. Wrong class/pin/boot denied. Existing profile remains unchanged on failure. USB and relay policy remains unchanged. No execution of quarantined files, no packaging changes intended to evade security. Separate candidate and security review before school use.
## Next implementation
Review Go field_pair_windows.go and provisioning mode to expose a narrowly scoped native enrollment contract; implement independent tests before connecting the dialog. No production changes.
