"""Combine exact tested launcher payload and reviewed reset-capable Setup; unsigned, NOT RELEASE."""
import base64,hashlib,json,re,sys,zipfile
from pathlib import Path
sys.path.insert(0,str(Path("native-source/tools/webview-lab").resolve()))
from native_dual_track import verify_signature
from native_update_candidate import program,RELEASE
BASE="25dac8c760533c1ee487f3f36922783d8f08b578b09e99df0062ceca13552eb3"
ART="d93e7eb70ceb09454c56d2526a4197eec0dc22f7e941700d03c49e792b4b63c7"
def sha(b):return hashlib.sha256(b).hexdigest()
def readzip(path,expected):
    assert sha(path.read_bytes())==expected,"zip digest"
    with zipfile.ZipFile(path) as z:
        names=set();result={}
        for i in z.infolist():
            n=i.filename
            assert re.fullmatch(r"[A-Za-z0-9_.-]+(?:/[A-Za-z0-9_.-]+)*/?",n) and not {"..","."}.intersection(n.split("/"))
            assert n.casefold() not in names;names.add(n.casefold())
            assert (i.external_attr>>16)&0o170000!=0o120000
            if not i.is_dir():
                assert 0<i.file_size<=16*1024*1024
                result[n]=z.read(i)
        assert sum(map(len,result.values()))<=64*1024*1024
        return result
def inv(d):
    return [{"path":n,"sha256":sha(b),"bytes":len(b)} for n,b in sorted(d.items())]
def payload(z):
    p={n[8:]:b for n,b in z.items() if n.startswith("payload/")}
    assert len(p)==34 and all(program(n) or n=="Setup.exe" for n in p)
    return p
base,field,setup,out=map(Path,sys.argv[1:5])
a=readzip(base,BASE)
old={n[8:]:b for n,b in a.items() if n.startswith("payload/")}
old["Setup.exe"]=a["Setup.exe"]
signed=json.loads((base.parent/"latest.json").read_bytes())
raw=base64.b64decode(signed["payload"],validate=True)
verify_signature(raw,base64.b64decode(signed["signature"],validate=True))
s=json.loads(raw)
assert s["schema"]=="TT-NATIVE-SNAPSHOT-2" and s["version"]=="1.66.75" and s["files"]==inv(old)
f=readzip(field,ART)
new=payload(f)
prior=json.loads(f["snapshot-TEST-KEY-ONLY.json"])
assert prior["schema"]=="TT-NATIVE-SNAPSHOT-2" and prior["channel"]=="native-v2" and prior["version"]=="1.66.76" and prior["bases"]==[sha(old[RELEASE])] and prior["files"]==inv(new)
assert old.keys()==new.keys() and new["Setup.exe"]==old["Setup.exe"]
delta={"bin/HOJA-Native-Launch-Lab.exe",RELEASE,"local/TeacherToolsLocal/dashboard.html","local/TeacherToolsLocal/update-ui.js"}
assert {n for n in old if old[n]!=new[n]}==delta
new["Setup.exe"]=setup.read_bytes()
assert new["Setup.exe"][:2]==b"MZ" and new["Setup.exe"]!=old["Setup.exe"]
delta.add("Setup.exe")
assert {n for n in old if old[n]!=new[n]}==delta
snap={**prior,"files":inv(new)}
out.mkdir(parents=True,exist_ok=False)
for n,b in new.items():
    p=out/"payload"/n;p.parent.mkdir(parents=True,exist_ok=True);p.write_bytes(b)
    p=out/"blobs"/(sha(b)+".bin");p.parent.mkdir(exist_ok=True);p.write_bytes(b)
raw=json.dumps(snap,ensure_ascii=True,separators=(",",":")).encode("ascii")
(out/"snapshot-TEST-KEY-ONLY.json").write_bytes(raw)
(out/"report.json").write_text(json.dumps({"publishReady":False,"scope":"combined unsigned CI candidate","base":"1.66.75","target":"1.66.76","source_artifact":16708717185,"changed_files":sorted(delta),"setup_sha256":sha(new["Setup.exe"]),"snapshot_sha256":sha(raw),"manual_install":"not yet implemented","launcher_reused_exact_bytes":True},indent=2))
print("PASS exact validated board bytes + new reset-capable Setup; 34 files, five deltas")
