# 1.66.48 immediate update candidate

Base: signed production 1.66.47, native sources at 616116fac378054b215f79a40b460cdeb66a494d.

- Default automatic startup checks, including fresh installation; explicit opt-out still respected.
- Manual request consumed by owning launcher during running board. Verify signed manifest and download/prepare transaction before requesting a graceful close. Apply only after owned processes stop, then restart and confirm readiness; rollback if confirmation fails.
- Equal signed version is a successful no-update check; older version is never applied. Last successful verified server check is separate from operation status. UI shows checking/downloading/installing/failure.
- New native launcher/server baseline is required. Existing ordinary feed disallows changes to native binaries. Do not publish the candidate to stable until a safe existing signed-install migration, dual-baseline routing and regression are proven. No security-policy bypass or data reset.
- CI candidate must compile both native executables and exercise startup, actual manual request consumption, restart, rollback, no-update and offline fallback. Synthetic signatures used only in CI.
