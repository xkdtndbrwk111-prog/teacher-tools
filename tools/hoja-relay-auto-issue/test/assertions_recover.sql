-- Recovery (re-issue for the same topic) and revoke tombstones.
-- Runs after assertions.sql (uses its helper functions). Synthetic UUIDs only.
\set ON_ERROR_STOP 1
begin;
\set tR '''hoja-p5-v2-111111111111111111111111111111111111111111111111'''
\set tS '''hoja-p5-v2-222222222222222222222222222222222222222222222222'''
\set b1 '''00000000-0000-4000-8000-0000000001b1'''
\set s1 '''00000000-0000-4000-8000-0000000001a1'''
\set b2 '''00000000-0000-4000-8000-0000000001b2'''
\set s2 '''00000000-0000-4000-8000-0000000001a2'''
\set p1 '''00000000-0000-4000-8000-0000000001c1'''
\set sp1 '''00000000-0000-4000-8000-0000000001d1'''
\set x1 '''00000000-0000-4000-8000-0000000001e1'''
\set sx1 '''00000000-0000-4000-8000-0000000001f1'''
update hoja_relay_issue_trial.settings set enabled = true;

-- 1. First issue for the board-chosen topic.
select t_assert(hoja_relay_issue_trial.issue_state(:tR, h('bind-R')) = 'new', 'state new');
select t_assert((select status from hoja_relay_issue_trial.issue_pairing(:tR, h('bind-R'), :b1::uuid, :s1::uuid, h('tk-R1'))) = 'ok', 'first issue ok');
select t_assert(hoja_relay_issue_trial.consume_ticket(h('tk-R1'), h('bind-R')) = :tR, 'P5 claim');
select t_assert(hoja_relay_issue_trial.attach_p5(:tR, :p1::uuid, :sp1::uuid) is null, 'P5 attached');
select t_assert(t_can(:b1::uuid, :s1::uuid, :tR, true) and t_can(:p1::uuid, :sp1::uuid, :tR, false), 'both members');

-- 2. Another binding cannot take over a live topic.
select t_assert(hoja_relay_issue_trial.issue_state(:tR, h('bind-OTHER')) = 'conflict', 'state conflict');
select t_assert((select status from hoja_relay_issue_trial.issue_pairing(:tR, h('bind-OTHER'), :x1::uuid, :sx1::uuid, h('tk-X'))) = 'conflict', 'takeover refused');
select t_assert(not t_can(:x1::uuid, :sx1::uuid, :tR, false), 'takeover not a member');
select t_assert(t_can(:b1::uuid, :s1::uuid, :tR, false), 'board unaffected by takeover attempt');

-- 3. Lost board session (60-day idle): re-issue for the same topic and binding.
update hoja_relay_issue_trial.pairing set lease_until = now() - interval '1 second' where topic = :tR;
update hoja_relay_issue_trial.membership set expires_at = now() - interval '1 second' where topic = :tR;
select t_assert(not t_can(:b1::uuid, :s1::uuid, :tR, false), 'idle pairing denied');
select t_assert(hoja_relay_issue_trial.issue_state(:tR, h('bind-R')) = 'reissue', 'state reissue');
select t_assert((select array_agg(u order by u) from unnest((select old_users from hoja_relay_issue_trial.issue_pairing(:tR, h('bind-R'), :b2::uuid, :s2::uuid, h('tk-R2')))) u) = array[:b1::uuid, :p1::uuid], 'reissue returns old users');
select t_assert(t_can(:b2::uuid, :s2::uuid, :tR, true), 'new board session member');
select t_assert(not t_can(:b1::uuid, :s1::uuid, :tR, false), 'old board session gone');
select t_assert(not t_can(:p1::uuid, :sp1::uuid, :tR, false), 'old P5 session gone (new ticket needed)');
select t_assert(hoja_relay_issue_trial.consume_ticket(h('tk-R1'), h('bind-R')) is null, 'old ticket dead');
select t_assert(hoja_relay_issue_trial.consume_ticket(h('tk-R2'), h('bind-R')) = :tR, 'new ticket works');
select t_assert(hoja_relay_issue_trial.attach_p5(:tR, :p1::uuid, :sp1::uuid) is null, 'P5 re-attached');

-- 4. Explicit revoke: tombstone; re-issue answers revoked, even after sweep.
select t_assert((select count(*) from hoja_relay_issue_trial.revoke_pairing(:p1::uuid, :sp1::uuid)) = 2, 'revoke');
select t_assert(exists(select 1 from hoja_relay_issue_trial.revoked_topic where topic = :tR), 'tombstone written');
select t_assert(hoja_relay_issue_trial.issue_state(:tR, h('bind-R')) = 'revoked', 'state revoked');
select t_assert((select status from hoja_relay_issue_trial.issue_pairing(:tR, h('bind-R'), :x1::uuid, :sx1::uuid, h('tk-R3'))) = 'revoked', 'reissue after revoke refused');
update hoja_relay_issue_trial.pairing set revoked_at = now() - interval '2 days' where topic = :tR;
select t_assert((select count(*) from hoja_relay_issue_trial.sweep(10)) = 2, 'sweep');
select t_assert(hoja_relay_issue_trial.issue_state(:tR, h('bind-R')) = 'revoked', 'tombstone survives sweep');
select t_assert((select status from hoja_relay_issue_trial.issue_pairing(:tR, h('bind-R'), :x1::uuid, :sx1::uuid, h('tk-R4'))) = 'revoked', 'still refused after sweep');
do $$ begin
  perform hoja_relay_issue_trial.create_pairing('hoja-p5-v2-'||repeat('1',48), sha256('bind-R'), gen_random_uuid(), gen_random_uuid(), sha256('t9'));
  raise exception 'ASSERT FAILED: create_pairing revived a tombstoned topic';
exception when raise_exception then
  if sqlerrm like 'ASSERT FAILED%' then raise; end if;
end $$;

-- 5. Re-registration of the same board uses a new topic: unaffected.
select t_assert((select status from hoja_relay_issue_trial.issue_pairing(:tS, h('bind-R'), :x1::uuid, :sx1::uuid, h('tk-S1'))) = 'ok', 'new topic same board ok');

-- 5b. A topic of the earlier manual trial schema is never issued.
create schema hoja_relay_trial;
create table hoja_relay_trial.membership(topic text);
insert into hoja_relay_trial.membership values ('hoja-p5-v2-'||repeat('4',48));
select t_assert(hoja_relay_issue_trial.issue_state('hoja-p5-v2-'||repeat('4',48), h('bind-L')) = 'conflict', 'legacy trial topic refused');
select t_assert((select status from hoja_relay_issue_trial.issue_pairing('hoja-p5-v2-'||repeat('4',48), h('bind-L'), gen_random_uuid(), gen_random_uuid(), h('tk-L'))) = 'conflict', 'legacy trial topic not issued');
select t_assert(not exists(select 1 from hoja_relay_issue_trial.pairing where topic = 'hoja-p5-v2-'||repeat('4',48)), 'no membership for legacy topic');

-- 6. Disabled switch blocks re-issue as well (raises, Edge Function -> 503).
update hoja_relay_issue_trial.settings set enabled = false;
do $$ begin
  perform hoja_relay_issue_trial.issue_pairing('hoja-p5-v2-'||repeat('3',48), sha256('b'), gen_random_uuid(), gen_random_uuid(), sha256('t'));
  raise exception 'ASSERT FAILED: issue while disabled';
exception when raise_exception then
  if sqlerrm like 'ASSERT FAILED%' then raise; end if;
end $$;

-- 7. Clients cannot call the new functions or read tombstones.
do $$
declare stmts text[] := array[
  'select hoja_relay_issue_trial.issue_state(''x'', sha256(''x''))',
  'select * from hoja_relay_issue_trial.issue_pairing(''x'', sha256(''x''), gen_random_uuid(), gen_random_uuid(), sha256(''t''))',
  'select * from hoja_relay_issue_trial.revoked_topic',
  'delete from hoja_relay_issue_trial.revoked_topic'];
  s text; r text;
begin
  foreach r in array array['anon','authenticated','service_role'] loop
    foreach s in array stmts loop
      begin
        execute 'set local role ' || r;
        execute s;
        reset role;
        raise exception 'ASSERT FAILED: % allowed: %', r, s;
      exception when insufficient_privilege then reset role;
      end;
    end loop;
  end loop;
end $$;
rollback;
select 'hoja relay recovery SQL assertions passed' as result;
