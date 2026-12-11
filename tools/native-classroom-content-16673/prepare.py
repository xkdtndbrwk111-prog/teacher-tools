"""Prepare source-only content default overlay against exact released 1.66.72."""
import hashlib,json,sys,zipfile
from pathlib import Path
from subprocess import run

root=Path.cwd()
feed=root/"stable/native-v1"
meta=json.loads((feed/"installer.json").read_bytes())
assert meta["version"]=="1.66.72"
archive=feed/meta["file"]
def sha(b):return hashlib.sha256(b).hexdigest()
assert sha(archive.read_bytes())==meta["sha256"]=="7123ea0b8a535033aa93f3a282839ef205b0d0860a6b8d5a8605b5c1fde65d7b"
path="payload/local/TeacherToolsLocal/dashboard.html"
with zipfile.ZipFile(archive) as z:
    assert z.testzip() is None and z.namelist().count(path)==1
    b=z.read(path)
assert sha(b)=="8ba84d9af080f36cee738028e19998a41595b870841b3f8ffd03d9ff0d620d8d"
url="https://xkdtndbrwk111-prog.github.io/teacher-tools/stable/hoja15-live/v0.7-beta1/manifest.json"
old=b"manifestUrl: ''"
new=("manifestUrl: '"+url+"'").encode()
old_cfg=b"let cfg = { ...DEFAULTS, ...load(CFG_KEY, {}) };"
new_cfg=old_cfg+b"\n  if (typeof cfg.manifestUrl !== 'string' || !cfg.manifestUrl.trim()) cfg.manifestUrl = DEFAULTS.manifestUrl;"
for old_part,new_part in [(old,new),(old_cfg,new_cfg)]:
    assert b.count(old_part)==1
    b=b.replace(old_part,new_part)
out=Path(sys.argv[1])
out.mkdir(parents=True,exist_ok=False)
(out/"dashboard.html").write_bytes(b)
# Source-only overlay: do not advertise a release/version or overwrite signed installer.
(out/"report.json").write_text(json.dumps({"base":"1.66.72","status":"SOURCE_ONLY_NOT_PUBLISHED","dashboardSha256":sha(b),"manifestUrl":url},indent=2)+"\n")
run(["node",str(root/"tools/native-classroom-content-16673/test.cjs"),str(out/"dashboard.html")],check=True)
print("PASS exact production base and manifest default overlay")
