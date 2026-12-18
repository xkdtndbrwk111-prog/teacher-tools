-- Local PostgreSQL assertions for the issuance state machine and the
-- owner-gated Realtime policies. Synthetic UUIDs only.
\set ON_ERROR_STOP 1
create function public.t_can(p_sub uuid, p_sid uuid, p_topic text, p_insert boolean)
returns boolean language plpgsql as $$
declare n int; ok boolean;
begin
  perform set_config('request.jwt.claims', json_build_object('sub',p_sub,'session_id',p_sid,'role','authenticated')::text, true);
  perform set_config('realtime.topic', p_topic, true);
  set local role authenticated;
  if p_insert then
    begin insert into realtime.messages values ('broadcast'); ok := true;
    exception when insufficient_privilege then ok := false; end;
  else
    select count(*) into n from realtime.messages where extension='broadcast'; ok := n > 0;
  end if;
  reset role;
  return ok;
end $$;
create function public.t_assert(c boolean, msg text) returns void language plpgsql as $$
begin if c is distinct from true then raise exception 'ASSERT FAILED: %', msg; end if; end $$;
create function public.h(t text) returns bytea language sql as $$select sha256(convert_to(t,'UTF8'))$$;

begin;
-- Synthetic identities.
\set tA '''hoja-p5-v2-aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa'''
\set tB '''hoja-p5-v2-bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb'''
\set b1 '''00000000-0000-4000-8000-0000000000b1'''
\set s1 '''00000000-0000-4000-8000-0000000000a1'''
\set p1 '''00000000-0000-4000-8000-0000000000c1'''
\set sp1 '''00000000-0000-4000-8000-0000000000d1'''
\set p2 '''00000000-0000-4000-8000-0000000000c2'''
\set sp2 '''00000000-0000-4000-8000-0000000000d2'''
\set out '''00000000-0000-4000-8000-0000000000e1'''
\set sout '''00000000-0000-4000-8000-0000000000f1'''

-- 1. Kill switch: off by default.
select t_assert(not hoja_relay_issue_trial.issuing_enabled(), 'disabled by default');
select t_assert(not hoja_relay_issue_trial.admit_issue(h('ip1')), 'disabled admits nothing');
do $$ begin
  perform hoja_relay_issue_trial.create_pairing('hoja-p5-v2-'||repeat('c',48), sha256('x'), gen_random_uuid(), gen_random_uuid(), sha256('t'));
  raise exception 'ASSERT FAILED: create_pairing while disabled';
exception when raise_exception then
  if sqlerrm like 'ASSERT FAILED%' then raise; end if;
end $$;

-- 2. Rate limit per source and globally.
update hoja_relay_issue_trial.settings set enabled = true, per_source_per_hour = 2, global_per_hour = 3;
select t_assert(hoja_relay_issue_trial.admit_issue(h('ip1')), 'ip1 #1');
select t_assert(hoja_relay_issue_trial.admit_issue(h('ip1')), 'ip1 #2');
select t_assert(not hoja_relay_issue_trial.admit_issue(h('ip1')), 'ip1 #3 limited');
select t_assert(hoja_relay_issue_trial.admit_issue(h('ip2')), 'ip2 #1');
select t_assert(not hoja_relay_issue_trial.admit_issue(h('ip3')), 'global limit');
select t_assert(not hoja_relay_issue_trial.admit_issue('\x00'::bytea), 'bad source');

-- 3. Pairing A: board issued, P5 ticket outstanding.
select t_assert(hoja_relay_issue_trial.create_pairing(:tA, h('bind-A'), :b1::uuid, :s1::uuid, h('ticket-A1')) > now() + interval '13 days', 'lease 14 d');
select t_assert(t_can(:b1::uuid, :s1::uuid, :tA, false), 'board reads A');
select t_assert(t_can(:b1::uuid, :s1::uuid, :tA, true), 'board sends A');
select t_assert(not t_can(:b1::uuid, :sout::uuid, :tA, false), 'board user, wrong session denied');
select t_assert(not t_can(:out::uuid, :sout::uuid, :tA, false), 'outsider read denied');
select t_assert(not t_can(:out::uuid, :sout::uuid, :tA, true), 'outsider send denied');
select t_assert(not t_can(:b1::uuid, :s1::uuid, :tB, false), 'board on other topic denied');
select t_assert(not t_can(:p1::uuid, :sp1::uuid, :tA, false), 'unclaimed P5 denied');

-- 4. Ticket: wrong binding / wrong ticket refused and NOT consumed.
select t_assert(hoja_relay_issue_trial.consume_ticket(h('ticket-A1'), h('bind-X')) is null, 'wrong binding');
select t_assert(hoja_relay_issue_trial.consume_ticket(h('ticket-ZZ'), h('bind-A')) is null, 'wrong ticket');
select t_assert(hoja_relay_issue_trial.consume_ticket(h('ticket-A1'), h('bind-A')) = :tA, 'claim ok');
select t_assert(hoja_relay_issue_trial.consume_ticket(h('ticket-A1'), h('bind-A')) is null, 'one-time ticket');
select t_assert(hoja_relay_issue_trial.attach_p5(:tA, :p1::uuid, :sp1::uuid) is null, 'first P5 attach');
select t_assert(t_can(:p1::uuid, :sp1::uuid, :tA, false), 'P5 reads A');
select t_assert(t_can(:p1::uuid, :sp1::uuid, :tA, true), 'P5 sends A');
select t_assert(not t_can(:p1::uuid, :s1::uuid, :tA, false), 'P5 user with board session denied');

-- 5. Expired ticket refused.
select t_assert(hoja_relay_issue_trial.new_ticket(:b1::uuid, :s1::uuid, h('ticket-A2')) = :tA, 'board new ticket');
update hoja_relay_issue_trial.pairing set ticket_expires_at = now() - interval '1 second' where topic = :tA;
select t_assert(hoja_relay_issue_trial.consume_ticket(h('ticket-A2'), h('bind-A')) is null, 'expired ticket');

-- 6. Only the board may ask for a ticket; outsiders get nothing.
select t_assert(hoja_relay_issue_trial.new_ticket(:p1::uuid, :sp1::uuid, h('ticket-p5')) is null, 'P5 cannot mint ticket');
select t_assert(hoja_relay_issue_trial.new_ticket(:out::uuid, :sout::uuid, h('ticket-o')) is null, 'outsider cannot mint ticket');

-- 7. Renew: members only, extends both rows.
update hoja_relay_issue_trial.pairing set lease_until = now() + interval '1 day' where topic = :tA;
update hoja_relay_issue_trial.membership set expires_at = now() + interval '1 day' where topic = :tA;
select t_assert(hoja_relay_issue_trial.renew(:out::uuid, :sout::uuid) is null, 'outsider renew denied');
select t_assert(hoja_relay_issue_trial.renew(:b1::uuid, :sout::uuid) is null, 'wrong session renew denied');
select t_assert(hoja_relay_issue_trial.renew(:p1::uuid, :sp1::uuid) > now() + interval '13 days', 'P5 renew');
select t_assert((select min(expires_at) from hoja_relay_issue_trial.membership where topic = :tA) > now() + interval '13 days', 'both rows extended');

-- 8. Phone replaced: new ticket, new P5 claims, old P5 returned for deletion and denied.
select t_assert(hoja_relay_issue_trial.new_ticket(:b1::uuid, :s1::uuid, h('ticket-A3')) = :tA, 'ticket for new phone');
select t_assert(t_can(:p1::uuid, :sp1::uuid, :tA, false), 'old P5 still works until claim');
select t_assert(hoja_relay_issue_trial.consume_ticket(h('ticket-A3'), h('bind-A')) = :tA, 'new phone claim');
select t_assert(hoja_relay_issue_trial.attach_p5(:tA, :p2::uuid, :sp2::uuid) = :p1::uuid, 'old P5 user returned');
select t_assert(not t_can(:p1::uuid, :sp1::uuid, :tA, false), 'old P5 denied');
select t_assert(t_can(:p2::uuid, :sp2::uuid, :tA, false), 'new P5 allowed');

-- 9. Lease expiry denies without any revoke.
update hoja_relay_issue_trial.membership set expires_at = now() - interval '1 second' where topic = :tA and side = 'board';
select t_assert(not t_can(:b1::uuid, :s1::uuid, :tA, false), 'expired membership denied');
select t_assert(hoja_relay_issue_trial.renew(:b1::uuid, :s1::uuid) is null, 'expired member cannot self-renew');
select t_assert(hoja_relay_issue_trial.renew(:p2::uuid, :sp2::uuid) is not null, 'P5 renew restores both');
select t_assert(t_can(:b1::uuid, :s1::uuid, :tA, false), 'board back after peer renew');

-- 10. Revoke (board replaced): both users returned, everything denied.
select t_assert((select count(*) from hoja_relay_issue_trial.revoke_pairing(:out::uuid, :sout::uuid)) = 0, 'outsider revoke nothing');
select t_assert((select array_agg(u order by u) from hoja_relay_issue_trial.revoke_pairing(:p2::uuid, :sp2::uuid) u) = array[:b1::uuid, :p2::uuid], 'revoke returns both users');
select t_assert(not t_can(:b1::uuid, :s1::uuid, :tA, false), 'board denied after revoke');
select t_assert(not t_can(:p2::uuid, :sp2::uuid, :tA, true), 'P5 denied after revoke');
select t_assert(hoja_relay_issue_trial.renew(:b1::uuid, :s1::uuid) is null, 'no renew after revoke');
select t_assert(hoja_relay_issue_trial.new_ticket(:b1::uuid, :s1::uuid, h('ticket-A4')) is null, 'no ticket after revoke');
select t_assert((select count(*) from hoja_relay_issue_trial.revoke_pairing(:b1::uuid, :s1::uuid)) = 0, 'revoke idempotent');

-- 11. Sweep removes old pairings and returns their users.
update hoja_relay_issue_trial.pairing set revoked_at = now() - interval '2 days' where topic = :tA;
select t_assert((select count(*) from hoja_relay_issue_trial.sweep(10)) = 2, 'sweep returns users');
select t_assert(not exists(select 1 from hoja_relay_issue_trial.membership where topic = :tA), 'sweep cascades');

-- 12. Clients cannot call state functions or read pairing/settings/log.
do $$
declare stmts text[] := array[
  'select hoja_relay_issue_trial.admit_issue(sha256(''x''))',
  'select hoja_relay_issue_trial.renew(gen_random_uuid(), gen_random_uuid())',
  'select * from hoja_relay_issue_trial.pairing',
  'select * from hoja_relay_issue_trial.settings',
  'select * from hoja_relay_issue_trial.issue_log',
  'insert into hoja_relay_issue_trial.membership values (''hoja-p5-v2-'||repeat('d',48)||''',''board'',gen_random_uuid(),gen_random_uuid(),now()+interval ''1 day'',false)',
  'update hoja_relay_issue_trial.membership set revoked = false',
  'update hoja_relay_issue_trial.settings set enabled = true'];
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
select 'hoja relay auto-issue SQL assertions passed' as result;
