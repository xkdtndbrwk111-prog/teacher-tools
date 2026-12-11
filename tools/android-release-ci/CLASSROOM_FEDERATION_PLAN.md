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

## Public room and class competition — product requirements (2026-12-11)
- Game creation offers ordinary/private (single-class; not advertised) and public (discoverable on reachable school LAN). Ordinary is the proposed default. Public does not mean Internet-accessible; joining still requires authenticated host acceptance. Advertise only joinable lobbies and withdraw discovery on start/close.
- Each participating Board supplies its existing configured class name (e.g. 5학년 1반, 5학년 2반). Host assigns an immutable per-round class session ID and distinct display color; names are display labels, not IDs. Prevent duplicate enrollment by the same class session; handle duplicate display names explicitly.
- On acceptance, each paired phone creates its own local student admission URL/QR with round and class-bound credentials; the host Board's QR belongs to host class, each guest Board's QR belongs to its own class. No student-facing class switch or arbitrary client-supplied class identity. Student chooses number from that local roster as usual; 1반 7번 and 2반 7번 are distinct. Local server is authoritative for class membership. A QR establishes intended class, not physical location or student identity; enforce roster/duplicate admission rules and expire admission tokens.
- Students download and play from their own class phone. Same content/version, question pool and scoring/time rules across classes. Host owns start/pause/resume/deadline/finish; guest teachers can display their own QR and local readiness. Freeze class membership and scoring cohort when host starts (proposed; late join policy requires review).
- Final scoreboard: class name and stable distinct color on every class panel and on each cross-class individual result row; accessible textual labels, not color alone. Class standings show mean score, participant count, total score and completeness. Personal results can show class label + student number rather than name; local ledger stores only its own students.
- Proposed class ranking: sum of authoritative final scores / number of students in the frozen participating cohort; nonparticipants/absentees not included; early exits retain their verified earned score instead of disappearing from denominator. Missing/unverified technical results remain pending, not fabricated zeros; no definitive winner until verified or explicit agreed adjudication. Compare unrounded means; equal means share rank. Exact late join, absence and technical-failure rules and whether individual cross-class rankings are enabled must be confirmed before implementation/release.
- Keep existing single-class games/results unchanged. First validation is two classes, different QR and colors, same student number across classes, unequal participation counts, disconnected player, pending class result, host-only control, and no cross-class ledger writes.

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

## Shared multiplayer mini-games — knockout tournament and spectator policy (2026-12-11)
Product direction, not implemented: existing local mini-games remain available. Future online 1:1 games use a shared single-elimination tournament service. Randomize bracket at admission close; run matches concurrently within each round subject to tested server capacity; advance only after all matches in that round have authoritative terminal results. Handle non-power-of-two participant counts via fair randomized byes (avoid repeat byes where possible); define timeout, draw, disconnect and rematch rules before release. Preserve participant class affiliation; do not assume a cross-class-only matchup rule. Display bracket and round status on Board and student devices. Eliminated players and early finishers may watch an active match without participating. Spectator endpoints are read-only, independently authenticated and authorized; do not accept gameplay inputs or expose private state/rosters. Prefer compact shared state snapshots over video; cap spectator update rates, per-match subscriptions, queue size and total egress. Separate bounded player/control and spectator queues; prioritize player inputs, authoritative simulation/control and reconnect traffic; drop stale spectator snapshots, lower spectator rate or suspend spectator feeds under measured load. Apply resource admission limits, including concurrent match and spectator counts, and measure Wi-Fi/AP contention; application-level priority is not a guarantee of wireless QoS. Suggested initial rates for testing only: spectators 2–5 Hz, game-specific player rates based on latency/physics requirements. Test 100 entrants as a target, not an established capacity, including maximum early-round matches, eliminated viewers, spectator churn, disconnects, and overload. Never let spectator backpressure block match simulation. No new Supabase realtime traffic during LAN play.
