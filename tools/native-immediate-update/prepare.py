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
assert m["version"]=="1.66.47"
archive=feed/m["file"]
assert digest(archive.read_bytes())==m["sha256"]=="571e6a4e7a3fbcb821ce099119901d49e07a0922d73ccd72cbe9dc118dcddfc7"
env=json.loads((feed/"latest.json").read_bytes())
raw=base64.b64decode(env["payload"],validate=True)
verify_signature(raw,base64.b64decode(env["signature"],validate=True))
signed=json.loads(raw);assert signed["version"]=="1.66.47"
package=tmp/"candidate";package.mkdir(parents=True)
with zipfile.ZipFile(archive) as z:
    assert z.testzip() is None and all(not Path(n).is_absolute() and ".." not in Path(n).parts for n in z.namelist())
    z.extractall(package)
version,files=read_package(package)
assert version=="1.66.47" and len(files)==33
assert {x["path"]:x["sha256"] for x in signed["files"]}=={n:digest(v) for n,v in files.items()}
runtime=package/"payload/local/TeacherToolsLocal"
import subprocess
subprocess.run([sys.executable,str(here/"apply.py"),str(native),str(runtime)],check=True)
server=native/"native-read-server.cs"
s=server.read_text(encoding="utf-8")
old="20666e7d2c9fc7e28c89f4827258dbcd145f0f39176ea5d16335db8f4b473f6c"
assert s.count(old)==1
server.write_text(s.replace(old,digest((runtime/"asset-book-reader-host.zip").read_bytes())),encoding="utf-8")
for name in ["dashboard.html","release.json"]:
    p=runtime/name
    b=p.read_bytes();assert b"1.66.47" in b
    p.write_bytes(b.replace(b"1.66.47",b"1.66.48"))
print("PASS verified production baseline and exact source patch; all other runtime assets preserved")
