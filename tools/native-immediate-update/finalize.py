import json,sys,zipfile
from pathlib import Path
root=Path(sys.argv[1]);p=root/"candidate"
import hashlib
def sha(data):return hashlib.sha256(data).hexdigest()
m=json.loads((p/"manifest.json").read_bytes().decode("utf-8-sig"))
for x in m["files"]:
    b=(p/"payload"/x["path"]).read_bytes()
    x.update(sha256=sha(b),bytes=len(b))
(p/"manifest.json").write_text(json.dumps(m,ensure_ascii=False,indent=2),encoding="utf-8")
assert len(m["files"])==33
assert (p/"SmartScreen.svg").is_file()
with zipfile.ZipFile(root/"HOJA-NativeOnly-1.66.48-TEST-ONLY.zip","w",zipfile.ZIP_DEFLATED) as z:
    for f in sorted(p.rglob("*")):
        if f.is_file():z.write(f,f.relative_to(p).as_posix())
print("PASS candidate inventory rebuilt, test-only archive created")
