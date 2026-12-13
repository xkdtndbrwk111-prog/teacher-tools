"""Hockey copy of multigame76/native_overlay_inventory.py; records the extra embedded hockey broker source."""
import hashlib,json,sys
from pathlib import Path
base=Path(sys.argv[1]);out=Path(sys.argv[2])
names=["bin/HOJA-Native-Launch-Lab.exe","local/TeacherToolsLocal/dashboard.html","local/TeacherToolsLocal/release.json","local/TeacherToolsLocal/update-ui.js"]
files=[]
for n in names:
    p=out/n;assert p.is_file()
    raw=p.read_bytes();prior=base/n
    files.append(dict(path=n,bytes=len(raw),sha256=hashlib.sha256(raw).hexdigest(),baselineSha256=hashlib.sha256(prior.read_bytes()).hexdigest() if prior.is_file() else None))
assert sorted(str(p.relative_to(out)).replace("\\","/") for p in out.rglob("*") if p.is_file())==sorted(names)
(out/"overlay-NOT-RELEASE.json").write_text(json.dumps(dict(kind="isolated-hockey-native-overlay",baseVersion="1.66.75",sourceCommit="1e4f826a9c364d7a7e342259dd3e1206fa9426e8",launcherBlob="c93bd0af8284f36a66c1d6aea34f814e7f27a50b",brokerCommit="94de67d93da9a783f8cd250651eab05e8af3b775",hockeyBrokerSource=sys.argv[3],hockeyCandidate=True,publishReady=False,files=files),indent=2),encoding="utf-8")
