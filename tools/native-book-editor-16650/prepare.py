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
assert m["version"]=="1.66.49"
archive=feed/m["file"]
assert digest(archive.read_bytes())==m["sha256"]=="f88e909a917693bb29d65d9b7801ddf2443e62bb84d80b3f3cef158c91558d8e"
env=json.loads((feed/"latest.json").read_bytes())
raw=base64.b64decode(env["payload"],validate=True)
verify_signature(raw,base64.b64decode(env["signature"],validate=True))
signed=json.loads(raw);assert signed["version"]=="1.66.49"
package=tmp/"candidate";package.mkdir(parents=True)
with zipfile.ZipFile(archive) as z:
    assert z.testzip() is None and all(not Path(n).is_absolute() and ".." not in Path(n).parts for n in z.namelist())
    z.extractall(package)
version,files=read_package(package)
assert version=="1.66.49" and len(files)==33
assert {x["path"]:x["sha256"] for x in signed["files"]}=={n:digest(v) for n,v in files.items()}
runtime=package/"payload/local/TeacherToolsLocal"
import subprocess
subprocess.run([sys.executable,str(here/"apply.py"),str(runtime)],check=True)
for name in ["dashboard.html","release.json"]:
    p=runtime/name
    b=p.read_bytes();assert b"1.66.49" in b
    p.write_bytes(b.replace(b"1.66.49",b"1.66.50"))
bundle=tmp/"reader";bundle.mkdir()
with zipfile.ZipFile(runtime/"asset-book-reader-host.zip") as z:
    assert z.testzip() is None and all(not Path(n).is_absolute() and ".." not in Path(n).parts for n in z.namelist())
    z.extractall(bundle)
assert (bundle/"BookReader.exe").is_file()
print("PASS exact signed 1.66.49 baseline, prepared book reader sources")
