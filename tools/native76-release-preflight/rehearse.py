"""Exact frozen 76 overlay / signed 75 native-v2 baseline parity rehearsal.
No installation, signing, public feed, or production flag enablement.
"""
import argparse,base64,hashlib,json,re,sys,zipfile
from pathlib import Path
sys.path.insert(0,str(Path("native-source/tools/webview-lab").resolve()))
from native_dual_track import verify_signature
from native_update_candidate import program,RELEASE

BASE="25dac8c760533c1ee487f3f36922783d8f08b578b09e99df0062ceca13552eb3"
FIELD="48fe7c4e16cc08943756a9ee4b1c83cc82d6f18c16b1182458b1bf89ba7dee32"
BOARD="f96345b5920f487a8d16189d4ea6d865ebbb4a7c"
EXPECTED={"bin/HOJA-Native-Launch-Lab.exe",RELEASE,"local/TeacherToolsLocal/dashboard.html","local/TeacherToolsLocal/update-ui.js"}
def digest(b):return hashlib.sha256(b).hexdigest()
def require(ok,reason):
    if not ok:raise ValueError(reason)
def unique(pairs):
    d={}
    for k,v in pairs:
        require(k not in d,"duplicate JSON field")
        d[k]=v
    return d
def doc(b):return json.loads(b.decode("utf-8-sig"),object_pairs_hook=unique)
def archive(path,expected):
    raw=path.read_bytes()
    require(digest(raw)==expected,"archive identity")
    with zipfile.ZipFile(path) as z:
        files={}
        folded=set()
        for i in z.infolist():
            n=i.filename
            require(re.fullmatch(r"[A-Za-z0-9_.-]+(?:/[A-Za-z0-9_.-]+)*/?",n) is not None and ".." not in n.split("/") and "." not in n.split("/"),"unsafe archive name")
            require(n.casefold() not in folded,"duplicate archive name");folded.add(n.casefold())
            require((i.external_attr>>16)&0o170000 !=0o120000,"symlink")
            if not i.is_dir():
                require(0<i.file_size<=16*1024*1024,"file size")
                files[n]=z.read(i)
        require(sum(map(len,files.values()))<=64*1024*1024,"total archive size")
        return files
def entries(files):
    return [{"path":n,"sha256":digest(b),"bytes":len(b)} for n,b in sorted(files.items())]
def inventory(rows):
    require(isinstance(rows,list),"inventory")
    d={}
    for x in rows:
        require(set(x)=={"path","sha256","bytes"},"inventory fields")
        n=x["path"]
        require(n not in d and (program(n) or n=="Setup.exe") and re.fullmatch(r"[a-f0-9]{64}",x["sha256"]) and type(x["bytes"]) is int and 0<x["bytes"]<=16*1024*1024,"inventory member")
        d[n]=(x["sha256"],x["bytes"])
    return d
def hashes(files):return {n:(digest(b),len(b)) for n,b in files.items()}
def main(base,field,out):
    # Inputs are independently pinned publisher archive and successful field CI artifact.
    m=doc((base/"installer.json").read_bytes())
    require(m["version"]=="1.66.75" and m["sha256"]==BASE and m["file"]=="HOJA-NativeOnly-1.66.75.zip","stable manifest drift")
    a=archive(base/m["file"],BASE)
    wrap=doc((base/"latest.json").read_bytes())
    require(set(wrap)=={"payload","signature"},"signed baseline envelope")
    raw=base64.b64decode(wrap["payload"],validate=True)
    verify_signature(raw,base64.b64decode(wrap["signature"],validate=True))
    s=doc(raw)
    require(s["schema"]=="TT-NATIVE-SNAPSHOT-2" and s["channel"]=="native-v2" and s["kernel"]==2 and s["version"]=="1.66.75","native-v2 baseline")
    old={n[8:]:b for n,b in a.items() if n.startswith("payload/")}
    require(len(old)==33 and inventory(s["files"])==hashes({**old,"Setup.exe":a["Setup.exe"]}),"signed base parity")
    for n,h in inventory(s["files"]).items():
        require((base/"blobs"/(h[0]+".bin")).read_bytes()==(a["Setup.exe"] if n=="Setup.exe" else old[n]),"stable blob mismatch")
    k=archive(field,FIELD);meta=doc(k["field-inventory.json"])
    require(meta["kind"]=="isolated-field-test-NOT-RELEASE" and meta["publishReady"] is False and meta["baseVersion"]=="1.66.75" and meta["brokerCommit"]==BOARD,"candidate identity")
    new={n[8:]:b for n,b in k.items() if n.startswith("payload/")}
    require(len(new)==33 and inventory(meta["files"])==hashes(new) and old.keys()==new.keys(),"field inventory parity")
    require({n for n in new if new[n]!=old[n]}==EXPECTED,"unexpected payload delta")
    require(doc(new[RELEASE])["version"]=="1.66.76","candidate version")
    require(b"hoja76-release-pilot" in new["local/TeacherToolsLocal/dashboard.html"],"missing candidate")
    require(a["Setup.exe"][:2]==b"MZ" and new["bin/HOJA-Native-Launch-Lab.exe"][:2]==b"MZ","PE magic")
    # Rehearsal only: 75 Setup is retained, not asserted to be a 76 fresh installer.
    # The four changed files include field-only launcher flags/CI hooks. Never sign this snapshot.
    snap={"schema":"TT-NATIVE-SNAPSHOT-2","channel":"native-v2","kernel":2,"version":"1.66.76","bases":[digest(old[RELEASE])],"files":entries({**new,"Setup.exe":a["Setup.exe"]})}
    payload=json.dumps(snap,ensure_ascii=True,separators=(",",":")).encode("ascii")
    require(len(payload)<=262144,"snapshot size")
    out.mkdir(parents=True,exist_ok=False)
    (out/"UNSIGNED-REHEARSAL-DO-NOT-SIGN.json").write_bytes(payload)
    report={"status":"REHEARSAL_ONLY","publishReady":False,"baseline":"1.66.75","target":"1.66.76","source":BOARD,"baseline_signature_verified":True,"base_files":34,"candidate_payload_files":33,"changed_files":sorted(EXPECTED),"snapshot_sha256":digest(payload),"blockers":["physical LAN and device load","release-only launcher and manual install path","production Android package and signer","student roster retention and deletion","signed exact installed/update and rollback tests"],"setup_reused_for_rehearsal_only":True}
    (out/"report.json").write_text(json.dumps(report,indent=2),encoding="utf-8")
    print(json.dumps(report,indent=2))
if __name__=="__main__":
    p=argparse.ArgumentParser()
    for n in ("base","field","out"):p.add_argument(n,type=Path)
    a=p.parse_args();main(a.base,a.field,a.out)
