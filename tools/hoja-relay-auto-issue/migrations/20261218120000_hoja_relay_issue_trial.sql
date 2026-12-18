-- HOJA relay automatic credential issuance — trial namespace only.
-- Applies ONLY to a new schema hoja_relay_issue_trial on the approved
-- HOJA-Classroom-Relay project. It does not touch auth.*, realtime.*,
-- hoja_relay_trial or any existing row. Realtime policies are a separate,
-- owner-gated file (realtime_policy_owner_gate.sql), never applied here.
--
-- Only the Edge Function (server side, database owner connection) calls the
-- state functions below. Clients get: SELECT of their OWN membership row
-- (needed by the owner-gated Realtime policy). Nothing else.
begin;
do $guard$
begin
  if exists(select 1 from pg_namespace where nspname='hoja_relay_issue_trial') then
    raise exception 'hoja_relay_issue_trial already exists; refuse to replace';
  end if;
end
$guard$;

create schema hoja_relay_issue_trial;
revoke all on schema hoja_relay_issue_trial from public, anon, authenticated, service_role;

-- Kill switch and limits. Issuance is OFF until the owner turns it on.
create table hoja_relay_issue_trial.settings(
  id int primary key check (id=1),
  enabled boolean not null default false,
  global_per_hour int not null default 30 check (global_per_hour between 0 and 1000),
  per_source_per_hour int not null default 4 check (per_source_per_hour between 0 and 100),
  lease_days int not null default 60 check (lease_days between 1 and 120),
  ticket_hours int not null default 24 check (ticket_hours between 1 and 72)
);
insert into hoja_relay_issue_trial.settings(id) values (1);

-- One pairing = one board ID ↔ one P5, one random topic.
-- binding = SHA-256("hoja-relay-binding-v1\n" || boardId); the raw board ID
-- never reaches the cloud. ticket_hash = SHA-256(one-time P5 ticket).
create table hoja_relay_issue_trial.pairing(
  topic text primary key check (topic ~ '^hoja-p5-v2-[a-f0-9]{48}$'),
  binding bytea not null check (octet_length(binding)=32),
  board_user uuid not null unique,
  p5_user uuid unique,
  ticket_hash bytea unique check (octet_length(ticket_hash)=32),
  ticket_expires_at timestamptz,
  lease_until timestamptz not null,
  created_at timestamptz not null default now(),
  revoked_at timestamptz,
  check ((ticket_hash is null)=(ticket_expires_at is null))
);

-- Same shape and meaning as hoja_relay_trial.membership (reused design):
-- one row per side, bound to the Auth user AND the Auth session.
create table hoja_relay_issue_trial.membership(
  topic text not null references hoja_relay_issue_trial.pairing(topic) on delete cascade,
  side text not null check (side in ('board','p5')),
  user_id uuid not null unique,
  auth_session_id uuid not null unique,
  expires_at timestamptz not null,
  revoked boolean not null default false,
  primary key (topic, side)
);

-- Abuse bound for the unauthenticated issue call. source = SHA-256 of the
-- caller address; no raw IP is stored. Rows older than 1 h are pruned.
create table hoja_relay_issue_trial.issue_log(
  at timestamptz not null default now(),
  source bytea not null check (octet_length(source)=32)
);
create index issue_log_at on hoja_relay_issue_trial.issue_log(at);
create index issue_log_source on hoja_relay_issue_trial.issue_log(source, at);

alter table hoja_relay_issue_trial.settings enable row level security;
alter table hoja_relay_issue_trial.pairing enable row level security;
alter table hoja_relay_issue_trial.membership enable row level security;
alter table hoja_relay_issue_trial.issue_log enable row level security;
revoke all on all tables in schema hoja_relay_issue_trial from public, anon, authenticated, service_role;

grant usage on schema hoja_relay_issue_trial to authenticated;
grant select on hoja_relay_issue_trial.membership to authenticated;
create policy own_membership on hoja_relay_issue_trial.membership
  for select to authenticated using (
    user_id = (select auth.uid())
    and auth_session_id::text = (select auth.jwt()->>'session_id')
    and not revoked
    and expires_at > statement_timestamp()
  );

-- ---------------------------------------------------------------- state ---
-- All functions: SECURITY INVOKER, empty search_path, EXECUTE revoked from
-- client roles. Called only by the Edge Function's owner connection.

create function hoja_relay_issue_trial.admit_issue(p_source bytea)
returns boolean language plpgsql set search_path = '' as $$
declare s hoja_relay_issue_trial.settings; g int; n int;
begin
  if octet_length(p_source) <> 32 then return false; end if;
  perform pg_advisory_xact_lock(hashtext('hoja_relay_issue_trial.admit'));
  select * into s from hoja_relay_issue_trial.settings where id=1;
  if not found or not s.enabled then return false; end if;
  delete from hoja_relay_issue_trial.issue_log where at < now() - interval '1 hour';
  select count(*) into g from hoja_relay_issue_trial.issue_log;
  select count(*) into n from hoja_relay_issue_trial.issue_log where source=p_source;
  if g >= s.global_per_hour or n >= s.per_source_per_hour then return false; end if;
  insert into hoja_relay_issue_trial.issue_log(source) values (p_source);
  return true;
end $$;

create function hoja_relay_issue_trial.issuing_enabled()
returns boolean language sql stable set search_path = '' as $$
  select coalesce((select enabled from hoja_relay_issue_trial.settings where id=1), false)
$$;

create function hoja_relay_issue_trial.create_pairing(
  p_topic text, p_binding bytea, p_board_user uuid, p_board_session uuid, p_ticket_hash bytea)
returns timestamptz language plpgsql set search_path = '' as $$
declare s hoja_relay_issue_trial.settings; lease timestamptz;
begin
  select * into s from hoja_relay_issue_trial.settings where id=1;
  if not found or not s.enabled then raise exception 'issuing disabled'; end if;
  lease := now() + make_interval(days => s.lease_days);
  insert into hoja_relay_issue_trial.pairing(topic, binding, board_user, ticket_hash, ticket_expires_at, lease_until)
    values (p_topic, p_binding, p_board_user, p_ticket_hash, now() + make_interval(hours => s.ticket_hours), lease);
  insert into hoja_relay_issue_trial.membership(topic, side, user_id, auth_session_id, expires_at)
    values (p_topic, 'board', p_board_user, p_board_session, lease);
  return lease;
end $$;

-- Consumes the one-time ticket (even if the later P5 session creation fails;
-- the board then asks for a new ticket automatically).
create function hoja_relay_issue_trial.consume_ticket(p_ticket_hash bytea, p_binding bytea)
returns text language plpgsql set search_path = '' as $$
declare t text;
begin
  update hoja_relay_issue_trial.pairing
     set ticket_hash = null, ticket_expires_at = null
   where ticket_hash = p_ticket_hash
     and binding = p_binding
     and ticket_expires_at > now()
     and revoked_at is null
     and lease_until > now()
  returning topic into t;
  return t; -- null = unknown, expired, used, wrong binding or revoked
end $$;

-- Attaches the newly created P5 session; returns the replaced P5 user (to be
-- deleted by the caller so its refresh token dies), or null.
create function hoja_relay_issue_trial.attach_p5(p_topic text, p_user uuid, p_session uuid)
returns uuid language plpgsql set search_path = '' as $$
declare old uuid; lease timestamptz;
begin
  select p5_user, lease_until into old, lease from hoja_relay_issue_trial.pairing
   where topic = p_topic and revoked_at is null and lease_until > now() for update;
  if not found then raise exception 'pairing unavailable'; end if;
  delete from hoja_relay_issue_trial.membership where topic = p_topic and side = 'p5';
  update hoja_relay_issue_trial.pairing set p5_user = p_user where topic = p_topic;
  insert into hoja_relay_issue_trial.membership(topic, side, user_id, auth_session_id, expires_at)
    values (p_topic, 'p5', p_user, p_session, lease);
  return old;
end $$;

-- Caller identity must already be verified by Auth (user + session of a
-- valid access token). Returns the active membership or nothing.
create function hoja_relay_issue_trial.member_of(p_user uuid, p_session uuid)
returns table(topic text, side text, lease_until timestamptz)
language sql stable set search_path = '' as $$
  select m.topic, m.side, p.lease_until
    from hoja_relay_issue_trial.membership m
    join hoja_relay_issue_trial.pairing p on p.topic = m.topic
   where m.user_id = p_user and m.auth_session_id = p_session
     and not m.revoked and p.revoked_at is null
     and m.expires_at > now() and p.lease_until > now()
$$;

-- Extends the lease of the caller's pairing (both sides). Null = denied.
create function hoja_relay_issue_trial.renew(p_user uuid, p_session uuid)
returns timestamptz language plpgsql set search_path = '' as $$
declare t text; lease timestamptz; d int;
begin
  select m.topic into t from hoja_relay_issue_trial.member_of(p_user, p_session) m;
  if t is null then return null; end if;
  select lease_days into d from hoja_relay_issue_trial.settings where id=1;
  lease := now() + make_interval(days => d);
  update hoja_relay_issue_trial.pairing set lease_until = lease where topic = t and revoked_at is null;
  update hoja_relay_issue_trial.membership set expires_at = lease where topic = t and not revoked;
  return lease;
end $$;

-- Board side only: a fresh one-time P5 ticket (phone replaced, or P5 lost
-- its credentials). The current P5 keeps working until the new one claims.
create function hoja_relay_issue_trial.new_ticket(p_user uuid, p_session uuid, p_ticket_hash bytea)
returns text language plpgsql set search_path = '' as $$
declare t text; h int;
begin
  select m.topic into t from hoja_relay_issue_trial.member_of(p_user, p_session) m where m.side = 'board';
  if t is null then return null; end if;
  select ticket_hours into h from hoja_relay_issue_trial.settings where id=1;
  update hoja_relay_issue_trial.pairing
     set ticket_hash = p_ticket_hash, ticket_expires_at = now() + make_interval(hours => h)
   where topic = t;
  return t;
end $$;

-- Either side may end its own pairing (board replaced, phone re-paired).
-- Returns the Auth users the caller must delete (kills refresh tokens).
create function hoja_relay_issue_trial.revoke_pairing(p_user uuid, p_session uuid)
returns setof uuid language plpgsql set search_path = '' as $$
declare t text;
begin
  select m.topic into t from hoja_relay_issue_trial.membership m
    join hoja_relay_issue_trial.pairing p on p.topic = m.topic
   where m.user_id = p_user and m.auth_session_id = p_session and not m.revoked and p.revoked_at is null;
  if t is null then return; end if;
  update hoja_relay_issue_trial.pairing set revoked_at = now(), ticket_hash = null, ticket_expires_at = null where topic = t;
  update hoja_relay_issue_trial.membership set revoked = true where topic = t;
  return query select board_user from hoja_relay_issue_trial.pairing where topic = t
               union all
               select p5_user from hoja_relay_issue_trial.pairing where topic = t and p5_user is not null;
end $$;

-- Housekeeping: pairings revoked or past lease for more than a day are
-- removed; returns their Auth users for deletion.
create function hoja_relay_issue_trial.sweep(p_limit int default 20)
returns setof uuid language plpgsql set search_path = '' as $$
declare r record;
begin
  for r in select topic, board_user, p5_user from hoja_relay_issue_trial.pairing
            where coalesce(revoked_at, lease_until) < now() - interval '1 day'
            order by coalesce(revoked_at, lease_until) limit greatest(1, least(p_limit, 100))
            for update skip locked loop
    delete from hoja_relay_issue_trial.pairing where topic = r.topic;
    return next r.board_user;
    if r.p5_user is not null then return next r.p5_user; end if;
  end loop;
end $$;

revoke all on all functions in schema hoja_relay_issue_trial from public, anon, authenticated, service_role;
commit;
