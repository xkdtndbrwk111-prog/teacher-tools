-- OWNER GATE — NOT APPLIED BY CLAUDE, NOT A MIGRATION.
-- Adds two Realtime Authorization policies so members of
-- hoja_relay_issue_trial.membership can join their own private topic.
-- This touches realtime.messages (shared Realtime schema), so it needs the
-- project owner's explicit approval after reading the impact note:
--   * additive only: two new permissive policies, existing
--     hoja_relay_trial policies stay as they are (policies are OR-ed);
--   * matches only private broadcast on topics hoja-p5-v2-<48 hex>;
--   * the membership row is visible only to its own Auth user + session
--     (RLS own_membership), so "exists" == "this caller is a live member".
-- Join-time authorization only: Realtime caches the decision for the
-- connection (until a new access_token or reconnect). Revocation therefore
-- takes effect at the next join/token push; the sealed P5 epoch/key fence is
-- the immediate guard.
begin;
do $guard$
begin
  if to_regclass('hoja_relay_issue_trial.membership') is null
     or exists(select 1 from pg_policies where schemaname='realtime' and tablename='messages'
               and policyname in ('hoja_issue_receive_broadcast','hoja_issue_send_broadcast')) then
    raise exception 'owner gate precondition failed';
  end if;
end
$guard$;
create policy hoja_issue_receive_broadcast on realtime.messages
  for select to authenticated using (
    extension = 'broadcast'
    and (select realtime.topic()) ~ '^hoja-p5-v2-[a-f0-9]{48}$'
    and exists(select 1 from hoja_relay_issue_trial.membership m where m.topic = (select realtime.topic()))
  );
create policy hoja_issue_send_broadcast on realtime.messages
  for insert to authenticated with check (
    extension = 'broadcast'
    and (select realtime.topic()) ~ '^hoja-p5-v2-[a-f0-9]{48}$'
    and exists(select 1 from hoja_relay_issue_trial.membership m where m.topic = (select realtime.topic()))
  );
commit;
