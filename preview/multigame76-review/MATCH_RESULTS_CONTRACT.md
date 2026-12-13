# Multiplayer results and intra-class team contract (review)
Status: HTML design review and allocation/projection prototype. Not wired to the production host or Android server.

## Transport priority — latest PO decision (2026-12-13)
- Primary path: HojaBoard communicates directly with the main server phone. Room discovery/notifications, class registration, QR, controls, display and results must work without Supabase in the normal path. Student traffic goes directly to game server phones.
- Retain Supabase only as an emergency fallback capability; do not remove existing compatible transport. Trigger, automatic/manual failover and exact payloads require separate approval; no per-student live cloud relay. Verify school LAN reachability and authorization rather than assuming direct access or impossibility. Test normal flow with zero Supabase messages; verify fallback separately.

## Room visibility and game mode — approved direction (2026-12-13)
Room visibility and competition mode are independent dimensions, not aliases.
- scope=private: owner class only; never register in the public discovery feed and never notify other boards. Allowed initial modes: individual, team.
- scope=public: authorized school/community boards may discover and join; initial mode: class. Public does NOT imply internet-wide discovery. Exact school membership/LAN discovery boundary must be verified against deployment infrastructure. Public individual/tournament is a future extension, not enabled now.
- Host teacher creates a public room; room coordinator publishes a single room listing and idempotent notification to eligible other boards. Notice is room title/game/host class/state only, no student roster, seat tokens or personal information.
- Teacher 2 opens multiplayer, sees the public room, selects join using their own authenticated board/class identity. Coordinator atomically registers class membership and issues a unique class-scoped invitation/QR for that class. Retrying returns the existing membership/grant (or rotates it explicitly), never creates a second copy of the class. Only that teacher's own board displays their QR.
- Teacher 1's QR registers class 1; teacher 2's QR registers class 2; other participating teachers use their own QR. No student class selector; grant is bound to roomId, classId and validity window; server enforces the association. Same student number across classes is valid, duplicate seats within a class are not.
- Each joined teacher supplies their own local roster to the authorized admission channel; if unavailable, choose number then mandatory name. Linked names are immutable; unlinked name rule: Hangul 1–4 or ASCII Latin up to 8, mixed weighted length <=8 (Hangul=2, Latin=1). No roster or names in discovery/notification payloads. Freeze admitted human identities and game group membership when host starts.
- Proposed authority: creator teacher controls start/rematch/room close; participating teachers control their own QR, roster, and local readiness. Host sees participating-class readiness and counts. Late new-class joins are closed at start; existing admitted players can reconnect via their existing credentials. No automatic cross-class join on notification.
- Lifecycle: open -> waiting (class joins, player admission) -> playing -> results -> waiting for rematch or closed. Announce once on open; remove/disable stale listing on start, cancellation, expiry or closure. Clear local notification when room closes. Host loss/recovery and exact discovery service remain implementation gates.
- The board coordinator handles room discovery, class grants, membership and results; game server handles actual simulation. Students connect to the game server, not a teacher-operated room discovery UI. Use the existing server-pool architecture where possible; no production connection is claimed by this review.

## Mode vs admission
- individual: all participating humans compete individually.
- class: classId is the competing group, each HojaBoard issues its own class-bound QR.
- team: one physical class / one QR / one roster; after admission the host freezes participants and assigns distinct teamId (blue/red). Never rewrite classId or create a fake second class/QR.
- Use admitted, name-confirmed humans, not every student on the roster. Preview uses deterministic seeded shuffle; teacher-controlled assignment can be added later.
- Odd N: ceil(N/2) humans on one team; floor(N/2) humans and one server-owned bot on the other. 21 => 11 vs 10+1. Even N => no bot. Freeze assignments per match.
- Bot uses a synthetic internal ID, no human student number, no QR or student credential; visibly marked BOT. Exclude from human attendance, individual awards, student coin/record settlement. Bot is a real competing slot for team survival. Real server bot controller must use normal game commands/physics; no privileged attacks or arbitrary score injection. Difficulty and end-of-game timeout rule remain to be confirmed.
- Team-only attack/defense routing and victory must use teamId in team mode; classId remains admission and roster scope. Current SurvivalSession hardcodes classId and must be migrated before live team play.

## Result screens
- Student: winner/outcome, own record, team/class aggregate or individual series ranking, wait for teacher. A supporting/eliminated student still shares the team's win.
- HojaBoard: class/team survival groups and named participants; individual series ranking; human-only contribution awards; teacher actions for rematch/game change/end.
- Use the server's frozen result, not local client-calculated victory. Current timeout has no winner; render draw unless a later confirmed rules change supplies a winner.
- Result HTML uses synthetic examples only. No production data or real command dispatch. Actual board and player transitions, bot difficulty, privacy/authorization of cross-class names, settlement, rejoin and device tests remain release gates.
