import hashlib,json,zipfile,sys,base64
from pathlib import Path
from patch import patch
root=Path.cwd()
sys.path.insert(0,str(root/'native-source/tools/webview-lab'))
from native_dual_track import verify_signature
from native_update_candidate import read_package,digest
feed=root/'stable/native-v1'
m=json.loads((feed/'installer.json').read_bytes())
assert m['version']=='1.66.73'
z=feed/m['file']
assert digest(z.read_bytes())==m['sha256']=='693ba98fdd9ce104cb734c3a819780cd8f1f61dcbb3b67ae686a8b07f9605cfc'
env=json.loads((feed/'latest.json').read_bytes())
raw=base64.b64decode(env['payload'],validate=True)
verify_signature(raw,base64.b64decode(env['signature'],validate=True))
signed=json.loads(raw)
out=Path(sys.argv[1]);out.mkdir(parents=True,exist_ok=True)
tmp=out/'baseline';tmp.mkdir()
with zipfile.ZipFile(z) as f:
    names=f.namelist()
    assert len(names)==len(set(names)) and f.testzip() is None
    assert all(not Path(n).is_absolute() and '..' not in Path(n).parts and '\\' not in n for n in names)
    f.extractall(tmp)
version,files=read_package(tmp)
assert version==signed['version']=='1.66.73' and len(files)==33
assert {x['path']:x['sha256'] for x in signed['files']}=={n:digest(b) for n,b in files.items()}
b=(tmp/'payload/local/TeacherToolsLocal/dashboard.html').read_bytes()
(out/'dashboard-candidate.html').write_bytes(patch(b))
print('PASS signed 1.66.73 baseline; dashboard preview only; no installable release')
