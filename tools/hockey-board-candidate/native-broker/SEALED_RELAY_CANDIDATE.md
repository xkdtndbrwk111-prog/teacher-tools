# Native sealed minimal relay — isolated candidate
Native counterpart to P5 098c686d. AES-GCM direction keys, AAD board/boot/session,
fresh request IDs, authenticated response validation, bounded typed projection.
Cross-process fixture uses the pinned actual P5 handler and a synthetic room,
not a real Supabase service or USB cable. No production configuration.

Manager handoff seam serializes with the original journal, disables legacy
full-read operations while on minimal mode, and persists before existing-room
commands. Pending/missing never automatically replay. Full USB restore is
allowed only after old relay close, authenticated epoch advance, and a complete
read. Failure leaves the manager blocked; lost activation reply and pending
USB-return recovery, automatic observations/debounce, UI and DPAPI provisioning
remain to implement/test. The handoff methods are not connected to the UI.
No cloud open, QR, roster, detailed state, or final personal results.
No periodic requests. Actual private Realtime exchange, lifecycle, Android
trigger and qualification remain separate blockers.
