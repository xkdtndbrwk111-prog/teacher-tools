// deno test --allow-none logic_test.ts — in-memory fake of DB + Auth.
import { assert, assertEquals } from "jsr:@std/assert@1";
import { type Deps, handle, hex, type Session } from "./logic.ts";

type Pair = { binding: string; board: string; p5: string | null; ticket: string | null; revoked: boolean };
function fake(opts: { enabled?: boolean; admit?: boolean } = {}) {
  let n = 0;
  const pairs = new Map<string, Pair>();
  const members = new Map<string, { topic: string; side: string; session: string }>(); // user -> m
  const tokens = new Map<string, { user: string; session: string }>();
  const tombstones = new Set<string>();
  const deleted: string[] = [];
  const state = (topic: string, binding: Uint8Array) => {
    const p = pairs.get(topic);
    if (tombstones.has(topic) || p?.revoked) return "revoked" as const;
    if (p && p.binding !== hex(binding)) return "conflict" as const;
    return p ? ("reissue" as const) : ("new" as const);
  };
  const d: Deps = {
    now: () => 0,
    random: (k) => {
      n++;
      return new Uint8Array(k).fill(n);
    },
    sha256: async (b) => new Uint8Array(await crypto.subtle.digest("SHA-256", new Uint8Array(b))),
    issuingEnabled: async () => opts.enabled ?? true,
    admitIssue: async () => opts.admit ?? true,
    sweep: async () => [],
    issueState: async (topic, binding) => state(topic, binding),
    issuePairing: async (topic, binding, user, session, th) => {
      const st = state(topic, binding);
      if (st === "revoked" || st === "conflict") return { status: st };
      const old = pairs.get(topic);
      const oldUsers = old ? [old.board, ...(old.p5 ? [old.p5] : [])] : [];
      for (const u of oldUsers) members.delete(u);
      pairs.set(topic, { binding: hex(binding), board: user, p5: null, ticket: hex(th), revoked: false });
      members.set(user, { topic, side: "board", session });
      return { status: "ok", lease: "2027-01-01T00:00:00.000Z", oldUsers };
    },
    consumeTicket: async (th, binding) => {
      for (const [t, p] of pairs) {
        if (!p.revoked && p.ticket === hex(th) && p.binding === hex(binding)) {
          p.ticket = null;
          return t;
        }
      }
      return null;
    },
    attachP5: async (topic, user, session) => {
      const p = pairs.get(topic)!;
      const old = p.p5;
      if (old) members.delete(old);
      p.p5 = user;
      members.set(user, { topic, side: "p5", session });
      return old;
    },
    memberOf: async (user, session) => {
      const m = members.get(user);
      return m && m.session === session && !pairs.get(m.topic)!.revoked
        ? { topic: m.topic, side: m.side, leaseUntil: "2027-01-01T00:00:00.000Z" }
        : null;
    },
    renew: async (user, session) => ((await d.memberOf(user, session)) ? "2027-02-01T00:00:00.000Z" : null),
    newTicket: async (user, session, th) => {
      const m = await d.memberOf(user, session);
      if (!m || m.side !== "board") return null;
      pairs.get(m.topic)!.ticket = hex(th);
      return m.topic;
    },
    revoke: async (user, session) => {
      const m = await d.memberOf(user, session);
      if (!m) return [];
      const p = pairs.get(m.topic)!;
      p.revoked = true;
      tombstones.add(m.topic);
      return [p.board, ...(p.p5 ? [p.p5] : [])];
    },
    createSession: async (side): Promise<Session> => {
      n++;
      const s: Session = {
        userId: `${side}-user-${n}`,
        sessionId: `${side}-session-${n}`,
        accessToken: `h.${side}${n}.s`,
        refreshToken: `r-${side}-${n}`,
        expiresAt: 900,
      };
      tokens.set(s.accessToken, { user: s.userId, session: s.sessionId });
      return s;
    },
    verify: async (t) => {
      const v = tokens.get(t);
      return v ? { userId: v.user, sessionId: v.session } : null;
    },
    deleteUser: async (id) => {
      deleted.push(id);
    },
  };
  return { d, pairs, deleted, tombstones };
}
const BIND = "ab".repeat(32);
const SESS = "5e".repeat(24);
function post(body: unknown, bearer?: string, raw?: string) {
  const h: Record<string, string> = { "content-type": "application/json", "x-forwarded-for": "203.0.113.7, 10.0.0.1" };
  if (bearer) h.authorization = "Bearer " + bearer;
  return new Request("https://x/functions/v1/hoja-relay-issue-trial", { method: "POST", headers: h, body: raw ?? JSON.stringify(body) });
}
async function json(r: Response) {
  return { status: r.status, body: await r.json() };
}

Deno.test("issue → claim → renew → ticket → replace phone → revoke", async () => {
  const f = fake();
  const i = await json(await handle(post({ action: "issue", binding: BIND, session: SESS }), f.d));
  assertEquals(i.status, 200);
  assertEquals(i.body.session, SESS); // the board-chosen topic
  assert(/^[0-9a-f]{64}$/.test(i.body.p5Ticket));
  assertEquals(Object.keys(i.body.board).sort(), ["accessToken", "expiresAt", "refreshToken"]);
  assert(!JSON.stringify(i.body).includes("secret"));

  // wrong binding refused, ticket still usable
  assertEquals((await handle(post({ action: "claim", ticket: i.body.p5Ticket, binding: "cd".repeat(32) }), f.d)).status, 403);
  const c = await json(await handle(post({ action: "claim", ticket: i.body.p5Ticket, binding: BIND }), f.d));
  assertEquals(c.status, 200);
  assertEquals(c.body.session, i.body.session);
  // one-time
  assertEquals((await handle(post({ action: "claim", ticket: i.body.p5Ticket, binding: BIND }), f.d)).status, 403);

  assertEquals((await handle(post({ action: "renew" }, c.body.p5.accessToken), f.d)).status, 200);
  assertEquals((await handle(post({ action: "renew" }, "a.b.c"), f.d)).status, 401);
  assertEquals((await handle(post({ action: "renew" }), f.d)).status, 401);
  // P5 cannot mint a ticket; board can
  assertEquals((await handle(post({ action: "ticket" }, c.body.p5.accessToken), f.d)).status, 403);
  const t = await json(await handle(post({ action: "ticket" }, i.body.board.accessToken), f.d));
  assertEquals(t.status, 200);
  const c2 = await json(await handle(post({ action: "claim", ticket: t.body.p5Ticket, binding: BIND }), f.d));
  assertEquals(c2.status, 200);
  assert(f.deleted.includes("p5-user-" + c.body.p5.refreshToken.split("-")[2]), "old P5 user deleted");

  const r = await json(await handle(post({ action: "revoke" }, i.body.board.accessToken), f.d));
  assertEquals(r.body.revoked, true);
  assertEquals((await handle(post({ action: "renew" }, c2.body.p5.accessToken), f.d)).status, 403);
});

Deno.test("kill switch and rate limit", async () => {
  assertEquals(await json(await handle(post({ action: "issue", binding: BIND, session: SESS }), fake({ enabled: false }).d)), { status: 503, body: { v: 1, error: "disabled" } });
  assertEquals((await handle(post({ action: "issue", binding: BIND, session: SESS }), fake({ admit: false }).d)).status, 429);
});

Deno.test("strict input", async () => {
  const f = fake();
  for (const b of [
    { action: "issue" },
    { action: "issue", binding: BIND },
    { action: "issue", binding: BIND, session: SESS, extra: 1 },
    { action: "issue", binding: BIND.toUpperCase(), session: SESS },
    { action: "issue", binding: BIND, session: "ab" },
    { action: "issue", binding: BIND, session: SESS.toUpperCase() },
    { action: "claim", ticket: "00", binding: BIND },
    { action: "renew", x: 1 },
    { action: "nope" },
    [],
  ]) {
    assertEquals((await handle(post(b), f.d)).status, 400, JSON.stringify(b));
  }
  assertEquals((await handle(post(null, undefined, "{"), f.d)).status, 400);
  assertEquals((await handle(post(null, undefined, JSON.stringify({ action: "issue", binding: "a".repeat(3000) })), f.d)).status, 400);
  const g = new Request("https://x", { method: "GET" });
  assertEquals((await handle(g, f.d)).status, 400);
  const err = await (await handle(post({ action: "claim", ticket: "zz".repeat(32), binding: BIND }), f.d)).text();
  assert(!err.includes("zz"), "no input echo");
});

Deno.test("failure after board session cleans up the Auth user", async () => {
  const f = fake();
  f.d.issuePairing = () => Promise.reject(new Error("db"));
  const r = await handle(post({ action: "issue", binding: BIND, session: SESS }), f.d);
  assertEquals(r.status, 503);
  assertEquals(f.deleted.length, 1);
});

Deno.test("recovery: lost board session re-issues the same topic; old sessions end", async () => {
  const f = fake();
  const i = await json(await handle(post({ action: "issue", binding: BIND, session: SESS }), f.d));
  const c = await json(await handle(post({ action: "claim", ticket: i.body.p5Ticket, binding: BIND }), f.d));
  assertEquals(c.status, 200);
  // Board lost its tokens: same binding + same topic again.
  const r = await json(await handle(post({ action: "issue", binding: BIND, session: SESS }), f.d));
  assertEquals(r.status, 200);
  assertEquals(r.body.session, SESS);
  assert(r.body.board.accessToken !== i.body.board.accessToken);
  // Both old Auth users are deleted (old refresh tokens die).
  const oldBoard = "board-user-" + i.body.board.refreshToken.split("-")[2];
  const oldP5 = "p5-user-" + c.body.p5.refreshToken.split("-")[2];
  assert(f.deleted.includes(oldBoard) && f.deleted.includes(oldP5), "old users deleted");
  // The old P5 session is no longer a member; the new ticket works.
  assertEquals((await handle(post({ action: "renew" }, c.body.p5.accessToken), f.d)).status, 403);
  assertEquals((await handle(post({ action: "claim", ticket: i.body.p5Ticket, binding: BIND }), f.d)).status, 403);
  assertEquals((await handle(post({ action: "claim", ticket: r.body.p5Ticket, binding: BIND }), f.d)).status, 200);
});

Deno.test("another binding cannot take over a live topic", async () => {
  const f = fake();
  await handle(post({ action: "issue", binding: BIND, session: SESS }), f.d);
  const before = f.deleted.length;
  const x = await json(await handle(post({ action: "issue", binding: "cd".repeat(32), session: SESS }), f.d));
  assertEquals(x, { status: 403, body: { v: 1, error: "denied" } });
  assertEquals(f.deleted.length, before, "no Auth user created or deleted");
});

Deno.test("explicit revoke is final: issue answers 410 revoked", async () => {
  const f = fake();
  const i = await json(await handle(post({ action: "issue", binding: BIND, session: SESS }), f.d));
  const c = await json(await handle(post({ action: "claim", ticket: i.body.p5Ticket, binding: BIND }), f.d));
  // P5 ends the pairing (board replaced / unregistered).
  assertEquals((await json(await handle(post({ action: "revoke" }, c.body.p5.accessToken), f.d))).body.revoked, true);
  const r = await json(await handle(post({ action: "issue", binding: BIND, session: SESS }), f.d));
  assertEquals(r, { status: 410, body: { v: 1, error: "revoked" } });
  // A race that slips past the pre-check is still refused and cleaned up.
  const g = fake();
  await handle(post({ action: "issue", binding: BIND, session: SESS }), g.d);
  g.d.issueState = async () => "reissue";
  g.tombstones.add("hoja-p5-v2-" + SESS);
  const n = g.deleted.length;
  assertEquals((await handle(post({ action: "issue", binding: BIND, session: SESS }), g.d)).status, 410);
  assertEquals(g.deleted.length, n + 1, "new board user removed");
  // A new registration (new topic) of the same board is unaffected.
  assertEquals((await handle(post({ action: "issue", binding: BIND, session: "7a".repeat(24) }), f.d)).status, 200);
});
