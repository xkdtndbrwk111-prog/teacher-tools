#!/usr/bin/env python3
"""Synthetic Windows operator helper. Never prints or persists combined credentials."""
import argparse
import hashlib
import ipaddress
import json
import ntpath
import os
from pathlib import Path
import re
import stat
import subprocess
import sys

ENDPOINT = "https://yrmxjqlnaqcjprmyfmio.supabase.co"
class Invalid(Exception):
    pass

def exact(obj, keys):
    if type(obj) is not dict or set(obj) != set(keys.split()):
        raise Invalid("unexpected input fields")
    return obj

def unique(pairs):
    d = {}
    for k, v in pairs:
        if k in d:
            raise Invalid("duplicate input field")
        d[k] = v
    return d

def load(path):
    p = Path(path)
    if not p.is_absolute() or p.resolve(strict=True) != p or p.is_symlink():
        raise Invalid("local canonical file required")
    st = p.stat()
    if not stat.S_ISREG(st.st_mode) or st.st_size > 65536:
        raise Invalid("invalid input file")
    if os.name == "posix" and (st.st_uid != os.getuid() or st.st_mode & 0o077):
        raise Invalid("owner-only input required")
    with p.open("rb") as f:
        raw = f.read(65537)
    if len(raw) > 65536:
        raise Invalid("input too large")
    return json.loads(raw, object_pairs_hook=unique)

def hexn(s, n):
    return isinstance(s, str) and re.fullmatch("[0-9a-f]{"+str(n)+"}",s) is not None

def combine(pair, probe, adb, class_id, label):
    exact(pair,"forward host pin boardId token")
    exact(probe,"endpoint publishable session boardJwt p5Jwt outsiderJwt wrongSessionJwt")
    exact(adb,"adbPid adbPort adbPath adbPin serial")
    host = pair["host"]
    if not isinstance(host,str) or not host.endswith(":28864") or not ipaddress.IPv4Address(host[:-6]).is_private:
        raise Invalid("invalid logical endpoint")
    if not all(hexn(pair[k], n) for k,n in (("pin",64),("boardId",48),("token",64))):
        raise Invalid("invalid paired credential")
    if not isinstance(class_id,str) or not re.fullmatch("[A-Za-z0-9_-]{1,64}",class_id) or not isinstance(label,str) or not label.strip() or len(label.encode("utf-8"))>160 or any(ord(c)<32 for c in label):
        raise Invalid("invalid approved class")
    if probe["endpoint"] != ENDPOINT or not hexn(probe["session"],48) or not isinstance(probe["publishable"],str) or not re.fullmatch("sb_publishable_[A-Za-z0-9_-]{8,240}",probe["publishable"]):
        raise Invalid("invalid trial relay")
    for k in ("boardJwt","p5Jwt"):
        if not isinstance(probe[k],str) or len(probe[k])>8192 or not re.fullmatch("[A-Za-z0-9_-]+\\.[A-Za-z0-9_-]+\\.[A-Za-z0-9_-]+",probe[k]):
            raise Invalid("invalid trial token")
    if probe["boardJwt"] == probe["p5Jwt"]:
        raise Invalid("distinct Auth sessions required")
    if type(adb["adbPid"]) is not int or not 0<adb["adbPid"]<2**32 or type(adb["adbPort"]) is not int or not 1024<=adb["adbPort"]<=65535 or not isinstance(adb["adbPath"],str) or not ntpath.isabs(adb["adbPath"]) or ntpath.basename(adb["adbPath"]).lower()!="adb.exe" or not hexn(adb["adbPin"],64) or not isinstance(adb["serial"],str) or not re.fullmatch("[A-Za-z0-9_-]{1,128}",adb["serial"]):
        raise Invalid("invalid approved ADB metadata")
    # Discard old forward; native verifier creates its own fixed mapping.
    # Do not carry outsider/wrong-session JWT, boot, key, or unrelated fields.
    return {"credential":{"endpoint":host,"pin":pair["pin"],"boardId":pair["boardId"],"token":pair["token"],"classId":class_id,"classLabel":label},
            "adb":adb,"relay":{k:probe[k] for k in ("endpoint","publishable","session","boardJwt","p5Jwt")}}

def main():
    ap=argparse.ArgumentParser(description=__doc__)
    for n in ("pairing","probe","adb","class-id","class-label","profile","broker","broker-sha256"):
        ap.add_argument("--"+n,required=True)
    ap.add_argument("--confirm-private-local-files",action="store_true")
    a=ap.parse_args()
    if os.name!="nt" or os.environ.get("GITHUB_ACTIONS") or not a.confirm_private_local_files:
        raise Invalid("approved local Windows operator only")
    # Operator must already have verified CurrentUser-only staging ACL and
    # approved the trusted executable digest; Python cannot prove the ACL.
    exe=Path(a.broker)
    profile=Path(a.profile)
    if not exe.is_absolute() or exe.resolve(strict=True)!=exe or exe.is_symlink() or exe.suffix.lower()!=".exe" or not profile.is_absolute() or profile.name!="dual-native-profile" or profile.resolve(strict=True)!=profile or not profile.is_dir():
        raise Invalid("canonical isolated paths required")
    if not hexn(a.broker_sha256,64):
        raise Invalid("approved broker digest required")
    with exe.open("rb") as f:
        if hashlib.file_digest(f,"sha256").hexdigest()!=a.broker_sha256:
            raise Invalid("broker digest mismatch")
    q=combine(load(a.pairing),load(a.probe),load(a.adb),a.class_id,a.class_label)
    # Never write the combined plaintext or show child output, even on failure.
    raw=bytearray(json.dumps(q,ensure_ascii=False,separators=(",",":")).encode("utf-8"))
    if len(raw)>32768:
        raise Invalid("combined input too large")
    try:
        result=subprocess.run([str(exe),"--dual-provision-pair","--profile",str(profile)],input=raw,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL,timeout=45,check=False)
        if result.returncode!=0:
            raise Invalid("native preparation refused")
    finally:
        raw[:]=b"\\0"*len(raw)
    print("Protected paired profile prepared. Import the phone handoff privately before launching.")

if __name__=="__main__":
    try:
        main()
    except (Invalid,ValueError,OSError,KeyboardInterrupt,subprocess.SubprocessError):
        print("Preparation refused; no credentials printed. Inspect only the isolated local profile.",file=sys.stderr)
        sys.exit(1)
