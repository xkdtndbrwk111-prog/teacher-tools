"""Materialize only the exact public signed 74 fixture in disposable CI storage."""
from pathlib import Path
import sys,base64,json,zipfile
root=Path.cwd()
sys.path.insert(0,str(root/"native-source/tools/webview-lab"))
from native_update_candidate import read_package,digest
from native_dual_track import verify_signature
feed=root/"stable/native-v1"
archive=feed/"HOJA-NativeOnly-1.66.74.zip"
assert digest(archive.read_bytes())=="cc61be4b49112f66f59c3079a5660e879ba570c6154dcd3f99fecaae05a59123"
env=(feed/"latest.json").read_bytes();e=json.loads(env)
raw=base64.b64decode(e["payload"],validate=True);verify_signature(raw,base64.b64decode(e["signature"],validate=True))
signed=json.loads(raw);assert signed["version"]=="1.66.74"
work=Path(sys.argv[1]);work.mkdir(parents=True,exist_ok=False)
base=work/"archive";base.mkdir()
with zipfile.ZipFile(archive) as z:
    names=z.namelist();assert len(names)==len(set(names)) and z.testzip() is None
    assert all(not Path(n).is_absolute() and ".." not in Path(n).parts and chr(92) not in n for n in names)
    z.extractall(base)
v,a=read_package(base);assert v=="1.66.74" and len(a)==33
assert {x["path"]:x["sha256"] for x in signed["files"]}=={n:digest(b) for n,b in a.items()}
import shutil
installed=work/"hoja-webview-lab-8e9c39e709d14f2c9bf1dfd77f6ad5e1"
shutil.copytree(base/"payload",installed)
for n in ("manifest.json","Setup.exe"):shutil.copyfile(base/n,installed/n)
(installed/"native-current-signed.json").write_bytes(env)
print("NATIVE74_SIGNED_FIXTURE_READY")
