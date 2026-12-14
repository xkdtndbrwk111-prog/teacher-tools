"""Prepare unsigned release-shaped payload; retain exact signed 75 setup for transaction test only."""
import hashlib,json,sys,zipfile
from pathlib import Path
base,overlay,out=map(Path,sys.argv[1:4])
def sha(b):return hashlib.sha256(b).hexdigest()
assert sha(base.read_bytes())=="25dac8c760533c1ee487f3f36922783d8f08b578b09e99df0062ceca13552eb3"
with zipfile.ZipFile(base) as z:
    old={n[8:]:z.read(n) for n in z.namelist() if n.startswith("payload/") and not n.endswith("/")}
    setup=z.read("Setup.exe")
prefix="local/TeacherToolsLocal/"
delta={"bin/HOJA-Native-Launch-Lab.exe",prefix+"dashboard.html",prefix+"release.json",prefix+"update-ui.js"}
assert len(old)==33 and set(p.relative_to(overlay).as_posix() for p in overlay.rglob("*") if p.is_file())==delta
new={**old,**{n:(overlay/n).read_bytes() for n in delta}}
u=new[prefix+"update-ui.js"].decode("utf-8")
a="퍼즐버블 · 에어하키 통합 시험 기능 (기본 꺼짐)"
assert u.count(a)==1
new[prefix+"update-ui.js"]=u.replace(a,"퍼즐버블 · 에어하키 통합 멀티게임 (자기 학급 최대 22명)").encode("utf-8")
assert json.loads(new[prefix+"release.json"])["version"]=="1.66.76"
assert {n for n in old if old[n]!=new[n]}==delta
assert b"hoja76-release-pilot" in new[prefix+"dashboard.html"]
out.mkdir(parents=True,exist_ok=False)
for n,b in {**new,"Setup.exe":setup}.items():
    p=out/"payload"/n;p.parent.mkdir(parents=True,exist_ok=True);p.write_bytes(b)
snapshot={"schema":"TT-NATIVE-SNAPSHOT-2","channel":"native-v2","kernel":2,"version":"1.66.76","bases":[sha(old[prefix+"release.json"])],"files":[{"path":n,"sha256":sha(b),"bytes":len(b)} for n,b in sorted({**new,"Setup.exe":setup}.items())]}
(out/"snapshot-TEST-KEY-ONLY.json").write_text(json.dumps(snapshot,separators=(",",":")),encoding="ascii")
(out/"report.json").write_text(json.dumps({"scope":"release-shape CI ONLY","publishReady":False,"setup":"75 exact bootstrap retained for update transaction only; not 76 fresh installer","changed_files":sorted(delta),"snapshot_sha256":sha((out/"snapshot-TEST-KEY-ONLY.json").read_bytes())},indent=2))
print("PASS release-shaped 34-file update payload prepared")
