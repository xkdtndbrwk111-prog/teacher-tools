-- Local fixture checks exact membership, expiry, revoke, cross-topic,
-- anon/foreign identities, presence, and attempted membership mutation.
\set ON_ERROR_STOP on
insert into hoja_relay_trial.membership(topic,side,user_id,auth_session_id,expires_at)
values
 ('hoja-p5-v2-'||repeat('a',48),'board','00000000-0000-0000-0000-000000000001','10000000-0000-0000-0000-000000000001',now()+interval '10 minutes'),
 ('hoja-p5-v2-'||repeat('a',48),'p5','00000000-0000-0000-0000-000000000002','10000000-0000-0000-0000-000000000002',now()+interval '10 minutes'),
 ('hoja-p5-v2-'||repeat('b',48),'board','00000000-0000-0000-0000-000000000003','10000000-0000-0000-0000-000000000003',now()-interval '1 minute');
create function public.check_relay(expected boolean) returns void
language plpgsql security invoker as $$
declare n integer; inserted boolean:=false;
begin
 select count(*) into n from realtime.messages where extension='broadcast';
 if (n>0)<>expected then raise exception 'read mismatch'; end if;
 if exists(select 1 from realtime.messages where extension='presence') then raise exception 'presence read allowed'; end if;
 begin
  insert into realtime.messages values('broadcast');
  inserted:=true;
 exception when insufficient_privilege then null;
 end;
 if inserted<>expected then raise exception 'write mismatch'; end if;
 begin
  insert into realtime.messages values('presence');
  raise exception 'presence write allowed';
 exception when insufficient_privilege then null;
 end;
end $$;
set role authenticated;
select set_config('request.jwt.claims','{"sub":"00000000-0000-0000-0000-000000000001","session_id":"10000000-0000-0000-0000-000000000001"}',false);
select set_config('realtime.topic','hoja-p5-v2-'||repeat('a',48),false);
select public.check_relay(true);
do $$begin
 begin update hoja_relay_trial.membership set revoked=false; raise exception 'membership write allowed';
 exception when insufficient_privilege then null; end;
end$$;
select set_config('realtime.topic','hoja-p5-v2-'||repeat('b',48),false);
select public.check_relay(false);
select set_config('realtime.topic','hoja-p5-v2-'||repeat('a',48),false);
select set_config('request.jwt.claims','{"sub":"00000000-0000-0000-0000-000000000002","session_id":"10000000-0000-0000-0000-000000000002"}',false);
select public.check_relay(true);
select set_config('request.jwt.claims','{"sub":"00000000-0000-0000-0000-000000000002","session_id":"10000000-0000-0000-0000-000000000099"}',false);
select public.check_relay(false);
select set_config('request.jwt.claims','{"sub":"00000000-0000-0000-0000-000000000099","session_id":"10000000-0000-0000-0000-000000000099","user_metadata":{"topic":"hoja-p5-v2-aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}}',false);
select public.check_relay(false);
select set_config('realtime.topic','hoja-p5-v2-'||repeat('b',48),false);
select set_config('request.jwt.claims','{"sub":"00000000-0000-0000-0000-000000000003","session_id":"10000000-0000-0000-0000-000000000003"}',false);
select public.check_relay(false);
reset role;
update hoja_relay_trial.membership set revoked=true where side='board';
set role authenticated;
select set_config('realtime.topic','hoja-p5-v2-'||repeat('a',48),false);
select set_config('request.jwt.claims','{"sub":"00000000-0000-0000-0000-000000000001","session_id":"10000000-0000-0000-0000-000000000001"}',false);
select public.check_relay(false);
reset role;
set role anon;
select public.check_relay(false);
reset role;
