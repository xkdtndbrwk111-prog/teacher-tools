"""Exact public 75 archive and previously passed 76 overlay, no production writes."""
import base64, hashlib, json, sys, zipfile, shutil
from pathlib import Path
root=Path.cwd()
sys.path.insert(0,str(root/"native-source/tools/webview-lab"))
from native_dual_track import verify_signature
from native_update_candidate import read_package,digest
work=Path(sys.argv[1]);work.mkdir()
archive=root/"stable/native-v2/HOJA-NativeOnly-1.66.75.zip"
assert digest(archive.read_bytes())=="25dac8c760533c1ee487f3f36922783d8f08b578b09e99df0062ceca13552eb3"
def unpack(archive,dest):
    with zipfile.ZipFile(archive) as z:
        names=z.namelist();assert len(names)==len(set(names)) and z.testzip() is None
        assert all(not Path(n).is_absolute() and ":" not in n and ".." not in Path(n).parts and chr(92) not in n for n in names)
        z.extractall(dest)
package=work/"base";unpack(archive,package)
v,files=read_package(package);assert v=="1.66.75" and len(files)==33
env=json.loads((root/"stable/native-v2/latest.json").read_bytes());raw=base64.b64decode(env["payload"],validate=True);verify_signature(raw,base64.b64decode(env["signature"],validate=True))
snapshot=json.loads(raw);assert snapshot["version"]=="1.66.75" and snapshot["schema"]=="TT-NATIVE-SNAPSHOT-2"
files["Setup.exe"]=(package/"Setup.exe").read_bytes()
assert {x["path"]:(x["sha256"],x["bytes"]) for x in snapshot["files"]}=={n:(digest(b),len(b)) for n,b in files.items()}
overlay=work/"overlay";candidate=Path(sys.argv[2]);assert digest(candidate.read_bytes())=="e89a99491caee0678e62c2b7459c71c631d1f81e87d980899566a5267274ddb3"
unpack(candidate,overlay)
meta=json.loads((overlay/"overlay-NOT-RELEASE.json").read_bytes());assert meta["publishReady"] is False
allowed={"bin/HOJA-Native-Launch-Lab.exe","local/TeacherToolsLocal/dashboard.html","local/TeacherToolsLocal/release.json","local/TeacherToolsLocal/update-ui.js"}
assert {f["path"] for f in meta["files"]}==allowed
assert {f.relative_to(overlay).as_posix() for f in overlay.rglob("*") if f.is_file()}==allowed|{"overlay-NOT-RELEASE.json"}
for f in meta["files"]:
    n=f["path"];b=(overlay/n).read_bytes();assert digest(b)==f["sha256"] and len(b)==f["bytes"] and digest(files[n])==f["baselineSha256"]
rootdir=work/"hoja-webview-lab-8e9c39e709d14f2c9bf1dfd77f6ad5e1";shutil.copytree(package/"payload",rootdir)
for n in ("manifest.json","Setup.exe"):shutil.copyfile(package/n,rootdir/n)
shutil.copyfile(package/"Setup.exe",rootdir/"HOJA-Start.exe")
shutil.copyfile(package/"migration-signed.json",rootdir/"native-migration-origin.json")
print("PASS exact publisher-signed 75 base + exact previously tested 76 overlay; 34 fixed snapshot paths")
