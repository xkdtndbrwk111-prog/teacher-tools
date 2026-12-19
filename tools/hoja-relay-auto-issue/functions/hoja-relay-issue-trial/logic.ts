// HOJA relay automatic credential issuance — request logic (pure, testable).
// The runtime wrapper (index.ts) supplies Deps backed by the project
// database (owner connection) and the Auth admin API (secret key, server
// side only). Clients never receive any key beyond their own session.
//
// Actions (POST JSON, at most 2 KiB, exact keys):
//   issue  {action, binding, session}  no bearer; rate-limited; kill switch.
//          session = the board-chosen pairing topic (48 hex). Same topic and
//          binding again = re-issue (recovery). A revoked topic answers
//          410 "revoked" and is never issued again.
//   claim  {action, ticket, binding}   no bearer; one-time ticket
//   renew  {action}                    bearer = caller's access token
//   ticket {action}                    bearer = board access token
//   revoke {action}                    bearer = either side's access token
// Errors carry only a fixed code; no input value is echoed or logged.

export type Session = {
  userId: string;
  sessionId: string;
  accessToken: string;
  refreshToken: string;
  expiresAt: number; // unix seconds of the access token
};
export type Verified = { userId: string; sessionId: string };

export interface Deps {
  now(): number; // unix ms
  random(n: number): Uint8Array;
  sha256(b: Uint8Array): Promise<Uint8Array>;
  // database (hoja_relay_issue_trial.*)
  issuingEnabled(): Promise<boolean>;
  admitIssue(source: Uint8Array): Promise<boolean>;
  issueState(topic: string, binding: Uint8Array): Promise<"new" | "reissue" | "revoked" | "conflict">;
  issuePairing(topic: string, binding: Uint8Array, user: string, session: string, ticketHash: Uint8Array): Promise<
    { status: "ok"; lease: string; oldUsers: string[] } | { status: "revoked" | "conflict" }
  >;
  consumeTicket(ticketHash: Uint8Array, binding: Uint8Array): Promise<string | null>;
  attachP5(topic: string, user: string, session: string): Promise<string | null>;
  memberOf(user: string, session: string): Promise<{ topic: string; side: string; leaseUntil: string } | null>;
  renew(user: string, session: string): Promise<string | null>;
  newTicket(user: string, session: string, ticketHash: Uint8Array): Promise<string | null>;
  revoke(user: string, session: string): Promise<string[]>;
  sweep(): Promise<string[]>;
  // Auth (admin, server side)
  createSession(side: "board" | "p5"): Promise<Session>;
  verify(accessToken: string): Promise<Verified | null>;
  deleteUser(userId: string): Promise<void>;
}

const HEX = /^[0-9a-f]+$/;
const MAX_BODY = 2048;

export function hex(b: Uint8Array): string {
  return Array.from(b, (x) => x.toString(16).padStart(2, "0")).join("");
}
export function unhex(s: string): Uint8Array {
  const out = new Uint8Array(s.length / 2);
  for (let i = 0; i < out.length; i++) out[i] = parseInt(s.slice(i * 2, i * 2 + 2), 16);
  return out;
}
function isHex(s: unknown, n: number): s is string {
  return typeof s === "string" && s.length === n && HEX.test(s);
}

function reply(status: number, body: Record<string, unknown>): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: {
      "Content-Type": "application/json",
      "Cache-Control": "no-store",
      "X-Content-Type-Options": "nosniff",
    },
  });
}
const fail = (status: number, code: string) => reply(status, { v: 1, error: code });

async function readBody(req: Request): Promise<Record<string, unknown> | null> {
  if (req.method !== "POST") return null;
  const ct = req.headers.get("content-type") ?? "";
  if (!ct.toLowerCase().startsWith("application/json")) return null;
  const len = Number(req.headers.get("content-length") ?? "0");
  if (len > MAX_BODY) return null;
  const raw = new Uint8Array(await req.arrayBuffer());
  if (raw.length === 0 || raw.length > MAX_BODY) return null;
  try {
    const v = JSON.parse(new TextDecoder("utf-8", { fatal: true }).decode(raw));
    return v && typeof v === "object" && !Array.isArray(v) ? v : null;
  } catch {
    return null;
  }
}
function exactKeys(v: Record<string, unknown>, keys: string[]): boolean {
  const k = Object.keys(v);
  return k.length === keys.length && keys.every((x) => Object.prototype.hasOwnProperty.call(v, x));
}
function bearer(req: Request): string | null {
  const h = req.headers.get("authorization") ?? "";
  const m = /^Bearer ([A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+)$/.exec(h);
  return m && m[1].length <= 8192 ? m[1] : null;
}
export function sourceOf(req: Request): string {
  // First hop added by the platform edge; only used as a rate-limit bucket.
  const f = req.headers.get("x-forwarded-for") ?? "";
  return (f.split(",")[0] ?? "").trim().slice(0, 64) || "unknown";
}
function grant(s: Session) {
  return { accessToken: s.accessToken, refreshToken: s.refreshToken, expiresAt: s.expiresAt };
}

async function safeDelete(d: Deps, users: (string | null | undefined)[]) {
  for (const u of users) {
    if (!u) continue;
    try {
      await d.deleteUser(u);
    } catch {
      // Left for sweep(); membership is already revoked/removed.
    }
  }
}

export async function handle(req: Request, d: Deps): Promise<Response> {
  const body = await readBody(req);
  if (!body || typeof body.action !== "string") return fail(400, "bad_request");
  const enc = new TextEncoder();
  try {
    switch (body.action) {
      case "issue": {
        if (!exactKeys(body, ["action", "binding", "session"]) || !isHex(body.binding, 64) || !isHex(body.session, 48)) {
          return fail(400, "bad_request");
        }
        if (!(await d.issuingEnabled())) return fail(503, "disabled");
        const src = await d.sha256(enc.encode("hoja-relay-source-v1\n" + sourceOf(req)));
        if (!(await d.admitIssue(src))) return fail(429, "busy");
        // Opportunistic cleanup of long-dead pairings (tombstones stay).
        await safeDelete(d, await d.sweep().catch(() => []));
        const topic = "hoja-p5-v2-" + body.session;
        const binding = unhex(body.binding);
        // Before any Auth user exists: an ended pairing is final.
        const pre = await d.issueState(topic, binding);
        if (pre === "revoked") return fail(410, "revoked");
        if (pre === "conflict") return fail(403, "denied");
        const ticket = hex(d.random(32));
        const board = await d.createSession("board");
        let r: Awaited<ReturnType<Deps["issuePairing"]>>;
        try {
          r = await d.issuePairing(topic, binding, board.userId, board.sessionId, await d.sha256(enc.encode(ticket)));
        } catch {
          await safeDelete(d, [board.userId]);
          return fail(503, "unavailable");
        }
        if (r.status !== "ok") {
          await safeDelete(d, [board.userId]);
          return r.status === "revoked" ? fail(410, "revoked") : fail(403, "denied");
        }
        // Re-issue: the replaced sessions (board and P5) end now.
        await safeDelete(d, r.oldUsers);
        return reply(200, {
          v: 1,
          session: body.session,
          leaseUntil: r.lease,
          board: grant(board),
          p5Ticket: ticket,
        });
      }
      case "claim": {
        if (!exactKeys(body, ["action", "ticket", "binding"]) || !isHex(body.ticket, 64) || !isHex(body.binding, 64)) {
          return fail(400, "bad_request");
        }
        const topic = await d.consumeTicket(await d.sha256(enc.encode(body.ticket)), unhex(body.binding));
        if (!topic) return fail(403, "denied");
        const p5 = await d.createSession("p5");
        let old: string | null;
        try {
          old = await d.attachP5(topic, p5.userId, p5.sessionId);
        } catch {
          await safeDelete(d, [p5.userId]);
          return fail(503, "unavailable");
        }
        await safeDelete(d, [old]);
        const m = await d.memberOf(p5.userId, p5.sessionId);
        return reply(200, {
          v: 1,
          session: topic.slice("hoja-p5-v2-".length),
          leaseUntil: m?.leaseUntil ?? null,
          p5: grant(p5),
        });
      }
      case "renew":
      case "ticket":
      case "revoke": {
        if (!exactKeys(body, ["action"])) return fail(400, "bad_request");
        const token = bearer(req);
        if (!token) return fail(401, "denied");
        const who = await d.verify(token);
        if (!who) return fail(401, "denied");
        if (body.action === "renew") {
          const lease = await d.renew(who.userId, who.sessionId);
          return lease ? reply(200, { v: 1, leaseUntil: lease }) : fail(403, "denied");
        }
        if (body.action === "ticket") {
          const ticket = hex(d.random(32));
          const topic = await d.newTicket(who.userId, who.sessionId, await d.sha256(enc.encode(ticket)));
          return topic ? reply(200, { v: 1, p5Ticket: ticket }) : fail(403, "denied");
        }
        const users = await d.revoke(who.userId, who.sessionId);
        await safeDelete(d, users);
        return reply(200, { v: 1, revoked: users.length > 0 });
      }
      default:
        return fail(400, "bad_request");
    }
  } catch {
    return fail(503, "unavailable");
  }
}
