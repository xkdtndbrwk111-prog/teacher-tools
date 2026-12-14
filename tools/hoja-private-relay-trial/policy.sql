-- ISOLATED TEST PROJECT ONLY. Not an automatic migration.
-- Run as project administrator after checking project identity, public
-- channel setting OFF, and private schema is not exposed through Data API.
-- Abort rather than replace an existing Realtime policy or shared schema.
begin;
do $guard$
begin
 if to_regclass('realtime.messages') is null
   or not exists(select 1 from pg_class where oid='realtime.messages'::regclass and relrowsecurity)
   or exists(select 1 from pg_policies where schemaname='realtime' and tablename='messages')
   or exists(select 1 from pg_namespace where nspname='hoja_relay_trial') then
  raise exception 'isolation precondition failed';
 end if;
end
$guard$;
create schema hoja_relay_trial;
revoke all on schema hoja_relay_trial from public, anon, authenticated;
create table hoja_relay_trial.membership(
 topic text not null check(topic ~ '^hoja-p5-v2-[a-f0-9]{48}$'),
 side text not null check(side in ('board','p5')),
 user_id uuid not null,
 auth_session_id uuid not null,
 expires_at timestamptz not null,
 revoked boolean not null default false,
 primary key(topic,side),
 unique(topic,user_id),
 unique(topic,auth_session_id)
);
alter table hoja_relay_trial.membership enable row level security;
revoke all on hoja_relay_trial.membership from public, anon, authenticated;
grant usage on schema hoja_relay_trial to authenticated;
grant select on hoja_relay_trial.membership to authenticated;
create policy trial_own_membership on hoja_relay_trial.membership
 for select to authenticated using (
 user_id=(select auth.uid())
 and auth_session_id::text=(select auth.jwt()->>'session_id')
 and not revoked and expires_at>statement_timestamp()
);
-- Only join-time authorization. The Realtime service caches permissions
-- until a new JWT or connection; no claim of per-message revocation.
create policy trial_receive_broadcast on realtime.messages
 for select to authenticated using (
 extension='broadcast'
 and (select realtime.topic()) ~ '^hoja-p5-v2-[a-f0-9]{48}$'
 and exists(select 1 from hoja_relay_trial.membership m
            where m.topic=(select realtime.topic()))
);
create policy trial_send_broadcast on realtime.messages
 for insert to authenticated with check (
 extension='broadcast'
 and (select realtime.topic()) ~ '^hoja-p5-v2-[a-f0-9]{48}$'
 and exists(select 1 from hoja_relay_trial.membership m
            where m.topic=(select realtime.topic()))
);
commit;
