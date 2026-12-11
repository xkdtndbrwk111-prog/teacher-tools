import base64,hashlib,json,lzma,sys,zipfile
from pathlib import Path
root=Path.cwd()
tmp=Path(sys.argv[1])
native=root/"native-source/tools/webview-lab"
sys.path.insert(0,str(native))
from native_dual_track import verify_signature
from native_update_candidate import read_package,digest
feed=root/"stable/native-v1"
m=json.loads((feed/"installer.json").read_bytes())
assert m["version"]=="1.66.71"
archive=feed/m["file"]
assert digest(archive.read_bytes())==m["sha256"]=="4d9af9cd476c09c10b8214926e1ff9f61a82481550bb01203214a2d6de490f83"
env=json.loads((feed/"latest.json").read_bytes())
raw=base64.b64decode(env["payload"],validate=True)
verify_signature(raw,base64.b64decode(env["signature"],validate=True))
signed=json.loads(raw)
assert signed["version"]=="1.66.71" and signed["schema"]=="TT-NATIVE-SNAPSHOT-1"
package=tmp/"candidate"
package.mkdir(parents=True)
with zipfile.ZipFile(archive) as z:
    names=z.namelist()
    assert len(names)==len(set(names)) and z.testzip() is None
    assert all(not Path(n).is_absolute() and ".." not in Path(n).parts and "\\" not in n for n in names)
    z.extractall(package)
version,files=read_package(package)
assert version=="1.66.71" and len(files)==33
assert {x["path"]:x["sha256"] for x in signed["files"]}=={n:digest(v) for n,v in files.items()}
text=(root/"tools/native-classroom-16672/exact-delta.txt").read_text(encoding="ascii")
assert digest(text.encode("ascii"))=="746883308d68175986fbdb1a2be00d99056741a270a65eb4d01a14e40e88d739"
lines=text.splitlines()
assert lines[0]=="HOJA16672-XZ-JSON-V1"
delta=json.loads(lzma.decompress(base64.b64decode("".join(lines[1:]),validate=True)))
expected={
"dashboard.html":("49fffcab440d17296cbebbb7344a7b5265f7b3b3bb35a58065c19fa7d84e19fe","8ba84d9af080f36cee738028e19998a41595b870841b3f8ffd03d9ff0d620d8d"),
"release.json":("b30c4866e3e3ea3ffcab2b233637ac0487aba38fd58b8d2320ae20a134fec937","3f2f47d633a9e721e5e9490d449ccefcb553f820d4848467658418412ddbcdb5"),
"update-ui.js":("79a9af32a03ea127c89fadec0c499fb364aaf22318f943d4d0cd470aea48996b","a4b5811f91237ffb6763e8f78a13ed5a33cb78ce2fa4240692499a0cf96f50cc")}
assert set(delta)==set(expected)
runtime=package/"payload/local/TeacherToolsLocal"
for name,r in delta.items():
    before,after=expected[name]
    p=runtime/name
    b=p.read_bytes()
    assert digest(b)==r["before"]==before and r["after"]==after
    end=0
    for i,j,v in r["ops"]:
        assert type(i) is int and type(j) is int and end<=i<=j<=len(b)
        end=j
    for i,j,v in reversed(r["ops"]):
        b=b[:i]+base64.b64decode(v,validate=True)+b[j:]
    assert digest(b)==after
    p.write_bytes(b)
manifest=json.loads((package/"manifest.json").read_bytes().decode("utf-8-sig"))
for x in manifest["files"]:
    b=(package/"payload"/x["path"]).read_bytes()
    x.update(sha256=digest(b),bytes=len(b))
(package/"manifest.json").write_text(json.dumps(manifest,ensure_ascii=False,indent=2),encoding="utf-8")
v1,newfiles=read_package(package)
assert v1=="1.66.72" and files.keys()==newfiles.keys()
assert {n for n in files if files[n]!=newfiles[n]}=={"local/TeacherToolsLocal/"+n for n in expected}
with zipfile.ZipFile(tmp/"HOJA-NativeOnly-1.66.72-TEST-ONLY.zip","w",zipfile.ZIP_DEFLATED) as z:
    for p in sorted(package.rglob("*")):
        if p.is_file():z.write(p,p.relative_to(package).as_posix())
print("PASS production signature, 33 files, exact 3-file overlay and output version 1.66.72")
