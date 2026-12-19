// HOJA relay automatic credential issuance — Edge Function runtime wrapper.
// Server-side secrets come only from the platform environment of this
// function (SUPABASE_SECRET_KEYS / SUPABASE_SERVICE_ROLE_KEY, SUPABASE_DB_URL)
// and never leave it. Deploy with verify_jwt=false: the function does its own
// authorization (publishable keys are not JWTs).
import postgres from "npm:postgres@3.4.5";
import { createClient } from "npm:@supabase/supabase-js@2.49.4";
import { Buffer } from "node:buffer";
import { type Deps, handle, hex, type Session } from "./logic.ts";

function envKey(json: string, legacy: string): string {
  const raw = Deno.env.get(json);
  if (raw) {
    try {
      const v = JSON.parse(raw);
      if (typeof v?.default === "string" && v.default) return v.default;
    } catch { /* fall through */ }
  }
  const l = Deno.env.get(legacy);
  if (!l) throw new Error("missing platform key");
  return l;
}

const URL_ = Deno.env.get("SUPABASE_URL")!;
const SECRET = envKey("SUPABASE_SECRET_KEYS", "SUPABASE_SERVICE_ROLE_KEY");
const PUBLISHABLE = envKey("SUPABASE_PUBLISHABLE_KEYS", "SUPABASE_ANON_KEY");
const sql = postgres(Deno.env.get("SUPABASE_DB_URL")!, { max: 1, prepare: false, idle_timeout: 20 });
const noPersist = { auth: { persistSession: false, autoRefreshToken: false, detectSessionInUrl: false } };
const admin = createClient(URL_, SECRET, noPersist);
const S = "hoja_relay_issue_trial";

function claims(token: string): Record<string, unknown> | null {
  try {
    const p = token.split(".")[1];
    const b = atob(p.replace(/-/g, "+").replace(/_/g, "/") + "=".repeat((4 - (p.length % 4)) % 4));
    return JSON.parse(b);
  } catch {
    return null;
  }
}
const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/;
const buf = (b: Uint8Array) => Buffer.from(b);
const iso = (v: unknown) => (v instanceof Date ? v.toISOString() : String(v));

const deps: Deps = {
  now: () => Date.now(),
  random: (n) => crypto.getRandomValues(new Uint8Array(n)),
  sha256: async (b) => new Uint8Array(await crypto.subtle.digest("SHA-256", new Uint8Array(b))),
  issuingEnabled: async () => (await sql`select ${sql(S)}.issuing_enabled() as v`)[0].v === true,
  admitIssue: async (src) => (await sql`select ${sql(S)}.admit_issue(${buf(src)}) as v`)[0].v === true,
  issueState: async (topic, binding) => {
    const v = String((await sql`select ${sql(S)}.issue_state(${topic}, ${buf(binding)}) as v`)[0].v);
    if (v === "new" || v === "reissue" || v === "revoked" || v === "conflict") return v;
    throw new Error("unexpected state");
  },
  issuePairing: async (topic, binding, user, session, th) => {
    const r = (await sql`select status, lease, old_users from ${sql(S)}.issue_pairing(${topic}, ${buf(binding)}, ${user}::uuid, ${session}::uuid, ${buf(th)})`)[0];
    if (r.status === "revoked" || r.status === "conflict") return { status: r.status };
    if (r.status !== "ok" || !r.lease) throw new Error("unexpected issue result");
    return { status: "ok", lease: iso(r.lease), oldUsers: (r.old_users ?? []).map((u: unknown) => String(u)) };
  },
  consumeTicket: async (th, binding) =>
    (await sql`select ${sql(S)}.consume_ticket(${buf(th)}, ${buf(binding)}) as v`)[0].v ?? null,
  attachP5: async (topic, user, session) =>
    (await sql`select ${sql(S)}.attach_p5(${topic}, ${user}::uuid, ${session}::uuid) as v`)[0].v ?? null,
  memberOf: async (user, session) => {
    const r = await sql`select topic, side, lease_until from ${sql(S)}.member_of(${user}::uuid, ${session}::uuid)`;
    return r.length ? { topic: r[0].topic, side: r[0].side, leaseUntil: iso(r[0].lease_until) } : null;
  },
  renew: async (user, session) => {
    const v = (await sql`select ${sql(S)}.renew(${user}::uuid, ${session}::uuid) as v`)[0].v;
    return v ? iso(v) : null;
  },
  newTicket: async (user, session, th) =>
    (await sql`select ${sql(S)}.new_ticket(${user}::uuid, ${session}::uuid, ${buf(th)}) as v`)[0].v ?? null,
  revoke: async (user, session) =>
    (await sql`select u from ${sql(S)}.revoke_pairing(${user}::uuid, ${session}::uuid) u`).map((r) => String(r.u)),
  sweep: async () => (await sql`select u from ${sql(S)}.sweep(20) u`).map((r) => String(r.u)),

  // A fresh synthetic Auth user per side and pairing. Its random password is
  // used exactly once here to open the session and is never stored or sent.
  createSession: async (side): Promise<Session> => {
    const email = `relay-${side}-${hex(crypto.getRandomValues(new Uint8Array(12)))}@relay.hoja.invalid`;
    const password = hex(crypto.getRandomValues(new Uint8Array(32)));
    const c = await admin.auth.admin.createUser({ email, password, email_confirm: true, app_metadata: { hoja_relay: side } });
    if (c.error || !c.data.user) throw new Error("create user failed");
    const userId = c.data.user.id;
    try {
      const pub = createClient(URL_, PUBLISHABLE, noPersist);
      const s = await pub.auth.signInWithPassword({ email, password });
      const t = s.data.session;
      const cl = t ? claims(t.access_token) : null;
      if (s.error || !t || !cl || cl.sub !== userId || typeof cl.session_id !== "string" || !UUID.test(cl.session_id)) {
        throw new Error("session failed");
      }
      return { userId, sessionId: cl.session_id, accessToken: t.access_token, refreshToken: t.refresh_token, expiresAt: Number(cl.exp) };
    } catch (e) {
      await admin.auth.admin.deleteUser(userId).catch(() => {});
      throw e;
    }
  },
  // Auth validates signature, expiry and the live session; claims are read
  // only after that succeeded.
  verify: async (token) => {
    const r = await admin.auth.getUser(token);
    if (r.error || !r.data.user) return null;
    const cl = claims(token);
    if (!cl || cl.sub !== r.data.user.id || cl.role !== "authenticated" || typeof cl.session_id !== "string" || !UUID.test(cl.session_id)) {
      return null;
    }
    if (typeof cl.exp !== "number" || cl.exp * 1000 <= Date.now()) return null;
    return { userId: r.data.user.id, sessionId: cl.session_id };
  },
  deleteUser: async (id) => {
    const r = await admin.auth.admin.deleteUser(id);
    if (r.error) throw new Error("delete failed");
  },
};

Deno.serve((req) => handle(req, deps));
