# Dual handoff restart recovery — isolated candidate

The existing protected intent.dat remains the only game-command journal.
transition.dat is a separate CurrentUser DPAPI record bound to the paired
credential, boot, session and sealed key. It is durably written before
cloud readiness/activation and before USB return CAS; clearing requires
verified USB full-state and resolved original command receipt. A lost
return reply is reconciled by exact saved ID/epoch. A foreign/unknown
fence or changed P5 boot is never adopted. No automatic game-command
retry. If clearing fails, control stays locked.

On Windows process restart, require approved original ADB owner and
USB reconnection, authenticated matching P5 boot, unexpired profile.
If record exists, recover by exact saved old/proposed cloud/proposed
USB return fence; restore only USB, no cloud send/activation from restart.
If the original receipt is pending/missing, remain in returning mode
and read-only reconciliation on subsequent USB checks. If USB is absent,
profile expired, ADB PID replaced, or P5 restarted, startup fails closed.
Cold restart while still cloud-only is intentionally not implemented.
No physical/cloud trial or production change. Tests simulate rebuilding
the Manager from the persisted transition and command journal at lost
cloud/USB reply boundaries; Windows DPAPI storage qualification on a
real host is still required.
