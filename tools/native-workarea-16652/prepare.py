import json,hashlib,sys,zipfile,base64,re
from pathlib import Path
here=Path(__file__).resolve().parent
root=here.parent.parent
tmp=Path(sys.argv[1])
native=root/"native-source/tools/webview-lab"
sys.path.insert(0,str(native))
from native_dual_track import verify_signature
from native_update_candidate import read_package,digest
feed=root/"stable/native-v1"
m=json.loads((feed/"installer.json").read_bytes())
assert m["version"]=="1.66.51"
archive=feed/m["file"]
assert digest(archive.read_bytes())==m["sha256"]=="d5bb763853dc1d398cb5b2ac1d477edcb66e031ae674fac50d35ff3364e446dc"
env=json.loads((feed/"latest.json").read_bytes())
raw=base64.b64decode(env["payload"],validate=True)
verify_signature(raw,base64.b64decode(env["signature"],validate=True))
signed=json.loads(raw);assert signed["version"]=="1.66.51"
package=tmp/"candidate";package.mkdir(parents=True)
with zipfile.ZipFile(archive) as z:
    assert z.testzip() is None and all(not Path(n).is_absolute() and ".." not in Path(n).parts for n in z.namelist())
    z.extractall(package)
version,files=read_package(package)
assert version=="1.66.51" and len(files)==33
assert {x["path"]:x["sha256"] for x in signed["files"]}=={n:digest(v) for n,v in files.items()}
runtime=package/"payload/local/TeacherToolsLocal"
for name in ["dashboard.html","release.json"]:
    p=runtime/name
    b=p.read_bytes();assert b"1.66.51" in b
    p.write_bytes(b.replace(b"1.66.51",b"1.66.52"))
p=runtime/"update-ui.js";s=p.read_text(encoding="utf-8-sig")
notes=json.loads((here/"notes.json").read_text(encoding="utf-8"))
assert s.count(notes["old"])==1
p.write_bytes(s.replace(notes["old"],notes["new"]).encode("utf-8"))
source=native/"native-launch.cs";s=source.read_text(encoding="utf-8-sig")
for edit in json.loads((here/"patches.json").read_text(encoding="utf-8")):
    a,b=edit["old"].replace("\r\n","\n"),edit["new"].replace("\r\n","\n")
    assert s.count(a)==edit["count"],a[:100]
    s=s.replace(a,b)
source.write_bytes(s.encode("utf-8"))
print("PASS exact signed 1.66.51 base and work-area source anchors")
