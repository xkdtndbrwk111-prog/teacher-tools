# Backend composition qualification candidate — 2026-12-20

Independent branch only. No operating backend/Android/Windows, original ledger, actual phone registration or release changes.

| Scope | Exact source commit | Prior CI |
|---|---|---|
| G3 registered recovery scope and generation fence | `ba14bf7962f9fe5e1fa8bbaffdb5e5a12e0d66b0` | 50588861821 |
| G4 ledger field/strict persistence | `9fa30c4ca1a85be0f50476b91be671ac4c413093` | 50589005472 |
| G6 solo concurrent HTTPS cohort, branch base | `c00766b52eff6fcb2bebad8a643bc2ec2837e915` | 50588912353 |

The G3 and G4 changed source/tests are directly copied where the G6 base blob matches the common ancestor or the files do not yet exist. No textual merge is required. Their branch-specific workflows are not duplicated; this branch runs a combined qualification workflow. G6 cohort fixture/test are unchanged. Exact pinned blobs:

| Path | Source blob SHA |
|---|---|
| `tools/game-center-student-auth-candidate/auth.go` | `9b1f432b367a418e2ac8e145c4bb61a1b06944a5` |
| `tools/game-center-student-auth-candidate/recovery_scope_test.go` | `68494c2f83f4f44f2150b81df406c1ed0d447393` |
| `tools/serverpool-p5/student_generation_fence.go` | `9e93b981c5c2403e5535264d761986c80f67b6c4` |
| `tools/serverpool-p5/student_generation_fence_test.go` | `979e5cf3341ff201ef2db9104cb1464a4dbc564d` |
| `tools/serverpool-p5/student_phone_endpoint.go` | `f8efd982a3245e3bb6a1ff1f905e51219ecf324c` |
| `tools/serverpool-p5/student_phone_endpoint_test.go` | `9744c89bcc0bd839544224644a7a59be86c38b95` |
| `tools/game-center-ledger-candidate/adapter.cjs` | `8c657989eb68d6c47087d72f0183fa4e7cd1638a` |
| `tools/game-center-ledger-candidate/persisted-rehearsal.test.cjs` | `308734d212783c7ed8ce0092b5dc575104a0ebcb` |
| `tools/game-center-multiplayer-candidate/barrier.test.cjs` | `f9a41d5d82d5780caccb4d03da3c7f8ba5202321` |
| `tools/game-center-ledger-candidate/worker-g6-fixture.cjs` | `8b1db01b07aadaaa4355f08562bc48e777ad4f0a` |
| `tools/game-center-student-auth-candidate/coordinator/g6_https_cohort_test.go` | `e1672f1b6032a151a9a8be108c322e3217b977d2` |

The G6 direct HTTPS fixture uses candidate registration, policy, solo coordinator and synthetic TTCoins worker. It does not mount the P5 generation-fenced endpoint. G3 fence qualification runs separately on the same source tree. G4 strict persistence and adapter/policy/room charge checks run on this same tree. Passing these jobs does not establish mode-neutral backend composition, gameplay, real device/phone latency, USB pairing or actual ledger writes. 21/22 classroom physical readiness remains a separate gate; no operating grant or release.
