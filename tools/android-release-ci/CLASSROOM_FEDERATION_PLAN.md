# HOJA LAN classroom federation — design candidate (2026-12-11)

Status: PROPOSED / NOT IMPLEMENTED. Existing single-class mode and published APK remain unchanged.
Baseline: Board 1.66.73; Android 0.17-beta1 (kr.hoja.classroom, versionCode 21);
content v0.7-beta1; R5 question bank. Actual Android source must be transferred to the dedicated
private repository before implementation. No keys or student data belong in Git.

## Product behavior
- One paired Board and server phone per classroom, unchanged.
- Teacher A opens an optional LAN joint-class game. Teacher B opens HOJA Game on their own Board,
  discovers open sessions, chooses A's game, and requests participation. Host accepts.
- Teacher B's own phone prepares the same signed game content and question selection, then B's
  Board shows a local student QR for B's server. Each class serves its own students.
- Host starts, pauses, resumes, adjusts time and finishes the joint round. Participating teachers
  retain local roster and result delivery responsibility. No additional Supabase traffic during play.
- Local student-position HUD stays local. Cross-class data is limited to optional aggregate status
  and final scores needed for joint standings. Do not export names, permanent student IDs or rosters.
- Individual/class rankings are a follow-up UI; decide scoring rule before production release.

## Proposed architecture (verify against real source)
- Prefer Android LAN service discovery (DNS-SD/mDNS) with Board discovering through its paired phone
  over the existing authenticated control channel. Do not assume a browser/WebView can directly
  browse mDNS. Avoid Windows native networking changes if possible.
- Advertisements carry minimal transient session ID, protocol compatibility and endpoint metadata;
  no pairing tokens, roster or student data. Do not assume same SSID implies reachability or school identity.
- Fallback: explicit host endpoint/invitation QR or code when multicast is blocked, subject to
  actual peer reachability. No cloud relay in v1.
- Host-mediated admission with expiring high-entropy session credentials; authenticate commands
  and peer results, prevent replay, reject unapproved peers. Verify LAN transport and credential
  exposure risk against existing protocol. Pairing credential remains scoped to local Board/phone.
- Pin signed content identity, selected cartridge IDs and question package digests; reject mismatch.
  Check whether seed/order must also be shared for identical question sequence.
- Each phone locally serves cached, verified content. No host-to-student file fanout across classes.
- Ready barrier before start, authoritative host round ID and command sequence, synchronized
  deadline with clock-offset handling. Idempotent commands and snapshots after reconnect.
- On transient peer loss: keep local state, clearly indicate desync; reconcile authoritative
  state on reconnect. Define/test pause and deadline conflict policy before release.
  No automatic leader election in first candidate.
- Final result batch keyed by joint round + class session ID, durable retries and deduplication.
  Keep existing local Board ACK-after-persistence and no cross-class ledger writes.
  Share only permitted transient participant keys and scores for rankings; missing class results
  explicitly marked pending/incomplete, never treated as zero.

## Compatibility and rollout
1. Private source repo handoff, reproduce release build and existing tests first.
2. Separate protocol capability negotiation; legacy Board/APK continue single-class mode.
3. Candidate APK and Board feature-gated, no production publication until both pass.
4. Two-class mock/real LAN test, 30+30 devices or simulated clients plus actual devices.
   Test concurrent file delivery, start/pause/resume/finish, duplicate numbers, reconnect,
   host loss, app restart, digest mismatch, duplicate final delivery, blocked multicast fallback,
   unchanged single-class behavior and zero additional Supabase messages during play.
5. Measure phone CPU/memory, network throughput, latency, temperature/battery, and AP contention.
   Expand to 90/120 students only after evidence. Do not claim current 30-client test proves this.
6. Publish matched Board and APK versions only after approval; retain previous release records.
   APK update uses the existing production app signing key and increased versionCode.

Non-goals: question-bank schema migration, Internet multi-school matchmaking, public server directory,
automatic failover, cross-class live position fanout, or changing the existing 1:1 pairing rule.
