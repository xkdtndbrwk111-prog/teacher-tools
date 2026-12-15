# Extra game linked roster — isolated P5 candidate
Pinned base P5 fcd803467e164d2397caa89c2c8634755e67171c; frozen game 6e34cc8b7b66d7ccac8f2731b22993daf4123386. The ordinary build does not enable new roster admission. The extra flag is a test-only candidate, not for APK packaging.
- Existing extra game outcome and live projection restricted seat numbers to 1..capacity; now the linked path validates the immutable selected numbers, including gaps and numbers > capacity. Unlinked path retains old range.
- Existing result identity/digest/ACK, class scope, and roster capability check remain. Race ties use server rank. Coop has no per-player score/rank.
- Remaining: host-specific signed capability advertisement and sparse admission/actual result tests, native broker whitelist and board adapter roster selection/projection for all 3 games, real P5/host E2E and Android/USB tests. Do not enable game creation or deploy from this branch. No operational data.
