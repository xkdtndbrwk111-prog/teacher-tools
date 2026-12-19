-- HOJA relay automatic issuance — recovery and revoke tombstones
-- (candidate/integ-relay-20261219). Same trial namespace only; nothing
-- outside hoja_relay_issue_trial is touched. Requires the 20261218 migration.
--
-- Change of model: the board chooses its pairing topic (random 192-bit
-- session) at registration and stores it in its protected profile; P5 learns
-- it over the authenticated USB link. Issuance binds Auth sessions to that
-- topic. So a board whose cloud session was lost (token lost, refresh chain
-- broken, 60-day idle) can re-issue for the SAME topic, which requires
-- knowing the secret topic AND the binding, and the board only tries after
-- P5 re-authenticated it over USB.
--
-- An explicit end of a pairing (revoke by either side: board unregistered,
-- board replaced on P5, P5 re-paired) writes a tombstone for the topic.
-- A tombstoned topic is never issued again: issue answers "revoked" and the
-- board stops recovering. A new registration always uses a new topic.
begin;
do $guard$
begin
  if not exists(select 1 from pg_namespace where nspname='hoja_relay_issue_trial') then
    raise exception 'hoja_relay_issue_trial missing; apply 20261218120000 first';
  end if;
  if exists(select 1 from pg_class c join pg_namespace n on n.oid=c.relnamespace
             where n.nspname='hoja_relay_issue_trial' and c.relname='revoked_topic') then
    raise exception 'recovery migration already applied';
  end if;
end
$guard$;

-- Tombstones outlive sweep() (separate table, no foreign key).
create table hoja_relay_issue_trial.revoked_topic(
  topic text primary key check (topic ~ '^hoja-p5-v2-[a-f0-9]{48}$'),
  at timestamptz not null default now()
);
alter table hoja_relay_issue_trial.revoked_topic enable row level security;
revoke all on hoja_relay_issue_trial.revoked_topic from public, anon, authenticated, service_role;

-- Cheap pre-check before any Auth user is created:
-- new | reissue | revoked | conflict (topic held by another binding or by
-- the earlier manual trial schema).
create function hoja_relay_issue_trial.issue_state(p_topic text, p_binding bytea)
returns text language plpgsql stable set search_path = '' as $$
declare legacy boolean := false;
begin
  if exists(select 1 from hoja_relay_issue_trial.revoked_topic r where r.topic = p_topic)
     or exists(select 1 from hoja_relay_issue_trial.pairing p where p.topic = p_topic and p.revoked_at is not null) then
    return 'revoked';
  end if;
  if exists(select 1 from hoja_relay_issue_trial.pairing p where p.topic = p_topic and p.binding <> p_binding) then
    return 'conflict';
  end if;
  -- Never a topic of the earlier manual trial (same prefix, other schema):
  -- issuance must not add access to any channel it did not create.
  if to_regclass('hoja_relay_trial.membership') is not null then
    execute 'select exists(select 1 from hoja_relay_trial.membership m where m.topic = $1)' into legacy using p_topic;
    if legacy then return 'conflict'; end if;
  end if;
  if exists(select 1 from hoja_relay_issue_trial.pairing p where p.topic = p_topic) then
    return 'reissue';
  end if;
  return 'new';
end $$;

-- The first issuance must never revive a tombstoned topic either.
create or replace function hoja_relay_issue_trial.create_pairing(
  p_topic text, p_binding bytea, p_board_user uuid, p_board_session uuid, p_ticket_hash bytea)
returns timestamptz language plpgsql set search_path = '' as $$
declare s hoja_relay_issue_trial.settings; lease timestamptz;
begin
  select * into s from hoja_relay_issue_trial.settings where id=1;
  if not found or not s.enabled then raise exception 'issuing disabled'; end if;
  if exists(select 1 from hoja_relay_issue_trial.revoked_topic where topic = p_topic) then
    raise exception 'topic revoked';
  end if;
  lease := now() + make_interval(days => s.lease_days);
  insert into hoja_relay_issue_trial.pairing(topic, binding, board_user, ticket_hash, ticket_expires_at, lease_until)
    values (p_topic, p_binding, p_board_user, p_ticket_hash, now() + make_interval(hours => s.ticket_hours), lease);
  insert into hoja_relay_issue_trial.membership(topic, side, user_id, auth_session_id, expires_at)
    values (p_topic, 'board', p_board_user, p_board_session, lease);
  return lease;
end $$;

-- Issue or re-issue for the board's topic. Re-issue (same binding, not
-- revoked) replaces the old row: both old Auth users are returned for
-- deletion (their refresh tokens die) and P5 must claim a new ticket.
-- status: ok | revoked | conflict. Never raises for those outcomes.
create function hoja_relay_issue_trial.issue_pairing(
  p_topic text, p_binding bytea, p_board_user uuid, p_board_session uuid, p_ticket_hash bytea)
returns table(status text, lease timestamptz, old_users uuid[])
language plpgsql set search_path = '' as $$
declare st text; olds uuid[] := '{}';
begin
  perform pg_advisory_xact_lock(hashtext('hoja_relay_issue_trial.topic:' || p_topic));
  st := hoja_relay_issue_trial.issue_state(p_topic, p_binding);
  if st in ('revoked', 'conflict') then
    return query select st, null::timestamptz, olds;
    return;
  end if;
  if st = 'reissue' then
    select array_remove(array[p.board_user, p.p5_user], null) into olds
      from hoja_relay_issue_trial.pairing p where p.topic = p_topic for update;
    delete from hoja_relay_issue_trial.pairing where topic = p_topic;
  end if;
  return query select 'ok'::text,
    hoja_relay_issue_trial.create_pairing(p_topic, p_binding, p_board_user, p_board_session, p_ticket_hash),
    olds;
end $$;

-- Revoke now also writes the tombstone (explicit end; never auto-recovered).
create or replace function hoja_relay_issue_trial.revoke_pairing(p_user uuid, p_session uuid)
returns setof uuid language plpgsql set search_path = '' as $$
declare t text;
begin
  select m.topic into t from hoja_relay_issue_trial.membership m
    join hoja_relay_issue_trial.pairing p on p.topic = m.topic
   where m.user_id = p_user and m.auth_session_id = p_session and not m.revoked and p.revoked_at is null;
  if t is null then return; end if;
  insert into hoja_relay_issue_trial.revoked_topic(topic) values (t) on conflict do nothing;
  update hoja_relay_issue_trial.pairing set revoked_at = now(), ticket_hash = null, ticket_expires_at = null where topic = t;
  update hoja_relay_issue_trial.membership set revoked = true where topic = t;
  return query select board_user from hoja_relay_issue_trial.pairing where topic = t
               union all
               select p5_user from hoja_relay_issue_trial.pairing where topic = t and p5_user is not null;
end $$;

revoke all on all functions in schema hoja_relay_issue_trial from public, anon, authenticated, service_role;
commit;
