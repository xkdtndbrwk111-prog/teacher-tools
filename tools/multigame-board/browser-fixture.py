"""Extract pinned dashboard runtime into a disposable test asset directory."""
from pathlib import Path
import hashlib, zipfile, sys, re
archive=Path(sys.argv[1]); out=Path(sys.argv[2])
assert hashlib.sha256(archive.read_bytes()).hexdigest()=="cc61be4b49112f66f59c3079a5660e879ba570c6154dcd3f99fecaae05a59123"
out.mkdir(parents=True,exist_ok=False)
prefix="payload/local/TeacherToolsLocal/"
with zipfile.ZipFile(archive) as z:
    assert z.testzip() is None
    for n in z.namelist():
        if not n.startswith(prefix):continue
        name=n[len(prefix):]
        if not re.fullmatch(r"[A-Za-z0-9_.-]+\.(js|css|png|webp|ico|zip|txt)",name):continue
        if name.endswith(".txt") and name!="classkit_QR_LICENSE.txt":continue
        (out/name).write_bytes(z.read(n))
for name in ("coins.js","coins-ui.js","podo.js","school.js","update-ui.js","presentation-board.js","presentation-board.css"):
    assert (out/name).is_file(),name
print("PASS pinned installed runtime asset fixture (no user data)")
