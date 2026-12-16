#!/usr/bin/env python3
"""Local-only synthetic session preparation; never an admin client."""
import argparse
import base64
import datetime as dt
import getpass
import json
import os
from pathlib import Path
import re
import secrets
import stat
import sys
import time
import subprocess
import urllib.request
import urllib.error
import uuid

ENDPOINT = "https://yrmxjqlnaqcjprmyfmio.supabase.co"
SIDES = ("board", "p5", "outsider")
class TrialError(Exception):
    pass
class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        raise TrialError("unexpected Auth redirect")

def auth_call(path, publishable, body=None, token=None):
    headers = {"apikey": publishable, "Content-Type": "application/json"}
    if token is not None:
        headers["Authorization"] = "Bearer " + token
    req = urllib.request.Request(ENDPOINT + path,
        data=None if body is None else json.dumps(body).encode(),
        headers=headers, method="GET" if body is None else "POST")
    try:
        with urllib.request.build_opener(NoRedirect()).open(req, timeout=15) as response:
            raw = response.read(65537)
            if len(raw) > 65536:
                raise TrialError("oversized Auth response")
            return json.loads(raw)
    except (OSError, ValueError, urllib.error.URLError):
        raise TrialError("Auth request failed; check approved project/account") from None

def claims(token, now, expired=False):
    if not isinstance(token, str) or len(token) > 8192:
        raise TrialError("invalid token shape")
    try:
        a, b, c = token.split(".")
        v = json.loads(base64.urlsafe_b64decode(b + "=" * (-len(b) % 4)))
        sub, sid = str(uuid.UUID(v["sub"])), str(uuid.UUID(v["session_id"]))
        exp = v["exp"]
        if not isinstance(exp, int) or v["role"] != "authenticated" or v["iss"] != ENDPOINT + "/auth/v1":
            raise ValueError()
        if expired:
            if exp >= now - 60:
                raise ValueError()
        elif not (now + 120 < exp <= now + 1200):
            raise TrialError("access token must expire in 2–20 minutes; wait or use approved short expiry")
        return sub, sid, exp
    except (ValueError, TypeError, KeyError, AttributeError):
        raise TrialError("invalid test token claims") from None

def sign_in(key, email, password, now, call=auth_call):
    # The only privileged operation is a normal sign-in to an existing
    # synthetic account. No service_role, admin API, signup or Auth SQL.
    v = call("/auth/v1/token?grant_type=password", key,
             {"email": email, "password": password})
    token = v.get("access_token")
    sub, sid, exp = claims(token, time.time())
    verified = call("/auth/v1/user", key, token=token)
    if verified.get("id") != sub or verified.get("email", "").casefold() != email.casefold():
        raise TrialError("Auth user verification mismatch")
    return token, sub, sid, exp

def write_new(path, content):
    fd = os.open(path, os.O_CREAT | os.O_EXCL | os.O_WRONLY | getattr(os, "O_NOFOLLOW", 0), 0o600)
    with os.fdopen(fd, "w", encoding="utf-8") as f:
        f.write(content)
        f.flush()
        os.fsync(f.fileno())

def protected_read(path):
    flags = os.O_RDONLY | getattr(os, "O_NOFOLLOW", 0)
    fd = os.open(path, flags)
    with os.fdopen(fd, "r", encoding="utf-8") as f:
        st = os.fstat(f.fileno())
        if not stat.S_ISREG(st.st_mode) or st.st_uid != os.getuid() or st.st_mode & 0o077 or st.st_size > 65536:
            raise TrialError("owner-only regular input required")
        return f.read(65537)

def membership_sql(session, records, now):
    # Validate all interpolated values rather than accepting arbitrary SQL.
    if not re.fullmatch(r"[0-9a-f]{48}", session):
        raise TrialError("bad session")
    vals = []
    for side in ("board", "p5"):
        _, sub, sid, exp = records[side]
        sub, sid = str(uuid.UUID(sub)), str(uuid.UUID(sid))
        end = exp
        vals.append(f"('hoja-p5-v2-{session}','{side}','{sub}'::uuid,'{sid}'::uuid,to_timestamp({end}))")
    return """-- Synthetic membership only. Run via authorized project SQL admin.
-- Requires actual Auth sessions. No passwords or access tokens.
begin;
insert into hoja_relay_trial.membership(topic,side,user_id,auth_session_id,expires_at)
select v.topic,v.side,v.uid,v.sid,v.expires_at
from (values
  """ + ",\n  ".join(vals) + """
) as v(topic,side,uid,sid,expires_at)
join auth.sessions s on s.id=v.sid and s.user_id=v.uid
join auth.users u on u.id=v.uid
where v.expires_at>now();
do $guard$ begin
 if (select count(*) from hoja_relay_trial.membership where topic='hoja-p5-v2-""" + session + """')<>2 then
  raise exception 'expected exactly two verified Auth sessions';
 end if;
end $guard$;
commit;
"""

def main():
    ap=argparse.ArgumentParser()
    ap.add_argument("--output", required=True, help="fresh absolute local directory outside repository")
    args=ap.parse_args()
    if os.name not in ("posix","nt") or not sys.stdin.isatty() or os.environ.get("GITHUB_ACTIONS"):
        raise TrialError("interactive approved local operator only")
    out=Path(args.output)
    if not out.is_absolute() or out.exists() or out.parent.resolve()!=out.parent:
        raise TrialError("new absolute non-symlinked directory required")
    if any((p/".git").exists() for p in (out.parent, *out.parent.parents)):
        raise TrialError("output must be outside repository")
    if os.name=="nt":
        if out.name!="auth" or out.parent.name!="field-inputs":
            raise TrialError("Windows output must be prepared field-inputs/auth")
        check=Path(__file__).resolve().parent/"Check-FieldRoot.ps1"
        subprocess.run(["powershell.exe","-NoProfile","-File",str(check),"-TrialRoot",str(out.parent.parent)],check=True)
        if not (out.parent/"pairing-ready.flag").is_file():
            raise TrialError("verified pairing required before minting tokens")
    key=getpass.getpass("Project publishable key (not secret/service_role): ")
    if not re.fullmatch(r"sb_publishable_[A-Za-z0-9_-]{8,240}", key):
        raise TrialError("publishable key required")
    print("Existing confirmed synthetic users only. No admin key, no registration.")
    credentials={}
    for name in SIDES:
        email=input(name+" synthetic email: ").strip()
        if not re.fullmatch(r"hoja-relay-trial[-+a-z0-9.]*@[a-z0-9.-]+\.[a-z]{2,}", email):
            raise TrialError("synthetic trial email prefix required")
        if email in [v[0] for v in credentials.values()]:
            raise TrialError("distinct accounts required")
        credentials[name]=(email,getpass.getpass(name+" password: "))
    if os.name=="nt":
        subprocess.run(["powershell.exe","-NoProfile","-File",str(check),"-TrialRoot",str(out.parent.parent),"-Mode","PrepareAuth"],check=True)
    else:
        os.mkdir(out,0o700)
    now=time.time()
    records={}
    for side in SIDES:
        records[side]=sign_in(key,*credentials[side],now)
    records["wrongSession"]=sign_in(key,*credentials["board"],now)
    credentials.clear()
    if len({records[k][1] for k in SIDES})!=3 or records["wrongSession"][1]!=records["board"][1] or len({v[2] for v in records.values()})!=4:
        raise TrialError("distinct Auth session verification failed")
    session=secrets.token_hex(24)
    data={"endpoint":ENDPOINT,"publishable":key,"session":session,
          "boardJwt":records["board"][0],"p5Jwt":records["p5"][0],
          "outsiderJwt":records["outsider"][0],"wrongSessionJwt":records["wrongSession"][0]}
    write_new(out/"membership.sql", membership_sql(session,records,now))
    write_new(out/"probe.json",json.dumps(data,indent=2))
    write_new(out/"future-expired-token.txt",records["board"][0])
    topic="hoja-p5-v2-"+session
    # Scoped administrator-only test steps, never automatically applied.
    board_sid=str(uuid.UUID(records["board"][2]))
    p5_sid=str(uuid.UUID(records["p5"][2]))
    write_new(out/"revoke-board.sql",f"update hoja_relay_trial.membership set revoked=true where topic='{topic}' and side='board' and auth_session_id='{board_sid}'::uuid and not revoked returning side,revoked;\n")
    write_new(out/"expire-p5.sql",f"update hoja_relay_trial.membership set expires_at=least(expires_at,now()+interval '30 seconds') where topic='{topic}' and side='p5' and auth_session_id='{p5_sid}'::uuid and not revoked and expires_at>now() returning side,expires_at;\n")
    if os.name=="nt":
        subprocess.run(["powershell.exe","-NoProfile","-File",str(check),"-TrialRoot",str(out.parent.parent),"-Mode","CheckAuth"],check=True)
    print("Private probe ready immediately after membership approval. Other stages are separate.")
    print("Only the generated scoped SQL files may be shared with authorized SQL operator. Keep all other files local.")
if __name__ == "__main__":
    try:
        main()
    except (TrialError,OSError,KeyboardInterrupt,subprocess.SubprocessError):
        print("Preparation stopped; no credentials printed. Inspect only the new local test directory.",file=sys.stderr)
        sys.exit(1)
