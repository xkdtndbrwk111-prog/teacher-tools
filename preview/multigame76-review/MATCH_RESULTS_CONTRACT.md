# Multiplayer results and intra-class team contract (review)
Status: HTML design review and allocation/projection prototype. Not wired to the production host or Android server.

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
