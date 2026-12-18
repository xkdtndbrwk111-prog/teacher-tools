-- Disposable local PostgreSQL ONLY (CI service container). Minimal stand-ins
-- for Supabase auth/realtime helpers; never run against a hosted project.
create role anon nologin;
create role authenticated nologin;
create role service_role nologin;
create schema auth;
create schema realtime;
create function auth.jwt() returns jsonb language sql stable as
 $$select coalesce(nullif(current_setting('request.jwt.claims',true),''),'{}')::jsonb$$;
create function auth.uid() returns uuid language sql stable as
 $$select (auth.jwt()->>'sub')::uuid$$;
create function realtime.topic() returns text language sql stable as
 $$select current_setting('realtime.topic',true)$$;
grant usage on schema auth, realtime to anon, authenticated;
create table realtime.messages(extension text not null);
alter table realtime.messages enable row level security;
grant select, insert on realtime.messages to anon, authenticated;
insert into realtime.messages values ('broadcast'), ('presence');
