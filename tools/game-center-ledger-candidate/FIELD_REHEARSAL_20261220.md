# G4 — single-class ledger/time rehearsal candidate (2026-12-20)
 
Scope: isolated fixture only, based on exact backend f8913285aad7ba6c17b62a99132bb8d164afb214. No real board ledger, Android, USB, Supabase, operations, deployment, or frozen test pins changed.

## Findings and change
The existing adapter returned `committed` on replay of an already-charged request even when the trusted authority supplied a different fee for the same transaction/intent. This did not directly debit again, but an upper layer could incorrectly interpret it as a matching payment authorization. The candidate now returns `pending/FEE_MISMATCH` on such a charge replay, preserves the durable ledger, and only resolves the exact frozen fee; no compensating action or new UUID is created. Terminal receipts remain terminal. A mismatch is not proof of denial or a refund. Policy/quote freeze remains an upper-layer requirement.

## Local checks
Node 24.24.0; code fetched as pinned Git blobs; original canonical `coins.js` fb33573cc91c780aa3a82a89d307459ca36bf803 and `dashboard.html` 3c9d702891313920c5fb1fb6e26b97b30a04d2d4 unchanged and re-hashed.
- Baseline: existing ledger 18 + policy 7 + multiplayer barrier 10 = 35/35 PASS.
- Before fix: additional 7 named tests -> 24/25 adapter PASS; only fee mismatch test FAIL.
- After fix: 25 adapter + 7 policy + 10 barrier = 42/42 PASS.
- New cases: 21 real roster IDs (bot excluded, spare roster seat unaffected); 22 concurrent individual intents serialized by CAS and retried using exact IDs; 22 same-request retries after one lost reply (one debit batch); normal/fault settlement contention in both orders (one terminal); teacher-mode excluded from paid/free-play adapter and unauthenticated zero denied; warning boundary denies new charges, exact old readback retained; fee mismatch 0→3/3→0/3→4 blocked with no new write.

These tests use an in-memory compare-and-swap stand-in and real canonical TTCoins projection. They do not certify multiple simultaneous physical rooms/host slots, actual teacher free play, runtime deadline dispatch, actual board authority, bot gameplay, or 22-device operation. Numeric values are existing fixture values, not approved production defaults. Actual result precedence must still be determined by independently authenticated host authority before reaching this adapter.

## Remaining integration
Board remains authoritative. Existing outbound authenticated board↔P5 path only; no student/phone access to board /api/coins or /api/seating. Actual atomic append+readback with coin/seating revisions, actual stable student mapping, trusted policy/clock and registration/quote/roster generation, signed result/host-fence and final receipt/ACK reconciliation remain integration gates. Unknown/unverified outcomes remain pending, no invented refund time window. Confirmed actual ledger/field integration is HOLD until the separate APK/USB and board gate is approved.
