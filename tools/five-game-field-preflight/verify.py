"""Offline ZIP cross-check, not a launcher. Never extract or execute anything."""
import argparse
import hashlib
import io
import json
import re
import stat
import sys
import zipfile
from pathlib import Path, PurePosixPath

P5="43593129ce7440b2f067f00da83fd1c4e235938e"
GAME="35294bc9c67f105c9ac86b256eb08e42ce9e49f2"
ANDROID="f0699e0a253ac401fecfbfb4ab9fdc4e24d68ed0"
PACKAGE="kr.hoja.classroom.fivegame"
APK="HOJA-FiveGame-TEST-NOT-RELEASE.apk"
HEX=re.compile(r"[0-9a-f]{64}\Z")
def require(ok,reason):
    if not ok:
        raise ValueError(reason)
def digest(data):
    return hashlib.sha256(data).hexdigest()
def zipfiles(z):
    seen=set()
    files={}
    size=0
    for f in z.infolist():
        name=f.filename
        parts=PurePosixPath(name).parts
        require(parts and not name.startswith("/") and "\\" not in name and ":" not in name and all(p not in ("..",".") for p in parts),"unsafe zip path")
        k=name.rstrip("/").casefold()
        require(k not in seen,"duplicate zip path")
        seen.add(k)
        require(not stat.S_ISLNK(f.external_attr>>16) and not f.flag_bits&1,"symlink/encrypted zip member")
        size+=f.file_size
        require(size<=400*1024*1024,"archive too large")
        if not f.is_dir():
            files[name]=f
    require(z.testzip() is None,"zip CRC failure")
    return files
def checked_archive(path,expected):
    require(isinstance(expected,str) and HEX.fullmatch(expected),"expected trusted SHA-256 required")
    with Path(path).open("rb") as f:
        require(hashlib.file_digest(f,"sha256").hexdigest()==expected,"outer archive digest mismatch")
    z=zipfile.ZipFile(path)
    return z,zipfiles(z)
def check_file(z,files,name,sha,size=None):
    require(name in files and HEX.fullmatch(sha),"missing inventory member")
    if size is not None:
        require(files[name].file_size==size,"inventory size mismatch")
    require(digest(z.read(name))==sha,"inventory hash mismatch")
def check_windows(z,files):
    m=json.loads(z.read("field-inventory.json"))
    require(m.get("kind")=="isolated-field-test-NOT-RELEASE" and m.get("publishReady") is False and m.get("dualTrial") is True and m.get("extraRosterTrial") is True,"wrong Windows kit")
    require((m.get("p5Candidate"),m.get("gameCandidate"),m.get("androidCandidate"),m.get("androidPackage"),m.get("trialSeatsPerGame"),m.get("provisionSchema"))==(P5,GAME,ANDROID,PACKAGE,2,"HOJA-PROVISION-2"),"Windows/Android pin mismatch")
    require(len(m["files"])==33 and len(m["dualFiles"])==2,"unexpected inventory count")
    names=set()
    for f in m["files"]:
        n="payload/"+f["path"]
        require(n not in names and n!="payload/Setup.exe","duplicate or installer")
        names.add(n);check_file(z,files,n,f["sha256"],f["bytes"])
    require({n for n in files if n.startswith("payload/")}==names,"unexpected payload")
    require({f["path"] for f in m["dualFiles"]}=={"hoja-board-dual-provision.exe","provision_pair_local.py"},"dual components mismatch")
    for f in m["dualFiles"]:
        check_file(z,files,f["path"],f["sha256"],f["bytes"])
    require("Run-Dual-Isolated.ps1" in files,"missing trial launcher")
def check_android(z,files):
    require(z.read("P5_SOURCE_COMMIT").decode().strip()==P5 and z.read("GAME_SOURCE_COMMIT").decode().strip()==GAME,"Android engine pin mismatch")
    badging=z.read("badging.txt").decode()
    require("package: name='"+PACKAGE+"'" in badging and "versionName='0.19-rc1-five-game-synthetic'" in badging,"wrong Android package")
    expected={}
    for line in z.read("SHA256SUMS").decode().splitlines():
        m=re.fullmatch(r"([0-9a-f]{64})  ([A-Za-z0-9_.-]+)",line)
        require(m is not None,"invalid checksum line")
        h,n=m.groups();require(n not in expected,"duplicate checksum");expected[n]=h
    need={APK,"P5_SOURCE_COMMIT","GAME_SOURCE_COMMIT","badging.txt","signer.txt","provision-encrypted.mjs","libhoja_p5.so","libhoja_game.so"}
    require(set(expected)==need,"incomplete Android checksum inventory")
    for n,h in expected.items():
        if not n.endswith(".so"):
            check_file(z,files,n,h)
    apk=zipfile.ZipFile(io.BytesIO(z.read(APK)))
    try:
        af=zipfiles(apk)
        for n in ("libhoja_p5.so","libhoja_game.so"):
            check_file(apk,af,"lib/arm64-v8a/"+n,expected[n])
        require(not any("p5-session" in n or n.endswith(".hojasetup") or n.endswith(".code") for n in af),"unexpected session material")
    finally:
        apk.close()
    sign=z.read("signer.txt").decode()
    m=re.search(r"Signer #1 certificate SHA-256 digest:\s*([0-9a-fA-F]{64})",sign)
    require(m is not None,"missing CI signer metadata")
    return m.group(1).lower()
def main():
    p=argparse.ArgumentParser(description=__doc__)
    for key in ("windows-zip","windows-sha256","android-zip","android-sha256"):
        p.add_argument("--"+key,required=True)
    a=p.parse_args()
    w,wf=checked_archive(a.windows_zip,a.windows_sha256)
    try:
        check_windows(w,wf)
    finally:
        w.close()
    x,xf=checked_archive(a.android_zip,a.android_sha256)
    try:
        signer=check_android(x,xf)
    finally:
        x.close()
    print("PASS offline cross-check: exact pins, outer ZIP SHA256, CRC, inventories, embedded engine SHA256.")
    print("CI signer SHA256:",signer)
    print("NOT an install authorization. Verify APK signature independently on approved local machine; all physical gates remain separate.")
if __name__=="__main__":
    try:
        main()
    except (OSError,ValueError,KeyError,TypeError,zipfile.BadZipFile):
        print("REFUSED: invalid or mismatched trial archive.",file=sys.stderr)
        sys.exit(1)
