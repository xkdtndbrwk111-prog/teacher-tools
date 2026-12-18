"""Hockey copy of multigame76/native_overlay_inventory.py; records the extra embedded hockey broker source.

usage: base out hockeyBrokerSource [brokerCommit resourceName=path ...]
P4 (W3): brokerCommit is the commit the embedded bubble resource was really
built from (was hard-coded 219d3d3c), and each embedded broker resource is
recorded with its own SHA-256 (deploy prep P3/H8), independent of the
launcher executable digest. Without the optional arguments the legacy
output is unchanged.
"""
import hashlib,json,re,sys
from pathlib import Path
base=Path(sys.argv[1]);out=Path(sys.argv[2])
names=["bin/HOJA-Native-Launch-Lab.exe","local/TeacherToolsLocal/dashboard.html","local/TeacherToolsLocal/release.json","local/TeacherToolsLocal/update-ui.js"]
files=[]
for n in names:
    p=out/n;assert p.is_file()
    raw=p.read_bytes();prior=base/n
    files.append(dict(path=n,bytes=len(raw),sha256=hashlib.sha256(raw).hexdigest(),baselineSha256=hashlib.sha256(prior.read_bytes()).hexdigest() if prior.is_file() else None))
assert sorted(str(p.relative_to(out)).replace("\\","/") for p in out.rglob("*") if p.is_file())==sorted(names)
broker="219d3d3c8bbdd24cbdb268b7cd5141cae071d949"
resources=None
if len(sys.argv)>4:
    broker=sys.argv[4];assert re.fullmatch("[0-9a-f]{40}",broker),"broker commit"
    resources=[]
    for arg in sys.argv[5:]:
        name,_,path=arg.partition("=");assert re.fullmatch(r"Hoja\.NativeBoard\.[A-Za-z]+",name) and path,"resource"
        raw=Path(path).read_bytes();resources.append(dict(name=name,bytes=len(raw),sha256=hashlib.sha256(raw).hexdigest()))
    assert len({r["name"] for r in resources})==len(resources)==2,"two embedded broker resources"
meta=dict(kind="isolated-hockey-native-overlay",baseVersion="1.66.75",sourceCommit="1e4f826a9c364d7a7e342259dd3e1206fa9426e8",launcherBlob="c93bd0af8284f36a66c1d6aea34f814e7f27a50b",brokerCommit=broker,hockeyBrokerSource=sys.argv[3],hockeyCandidate=True,publishReady=False,files=files)
if resources is not None:
    meta["embeddedResources"]=resources
(out/"overlay-NOT-RELEASE.json").write_text(json.dumps(meta,indent=2),encoding="utf-8")
