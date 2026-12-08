"""Repair signed cumulative update bases without changing target installer.
Use verified historical manifests and exact retained installer archives."""
import base64,json,sys,zipfile,tempfile,subprocess
from pathlib import Path
native=Path("native-source/tools/webview-lab")
publisher=native/"native_update_candidate.py"
edits=json.loads(Path("tools/native-book-title-16651/updater-patches.json").read_text(encoding="utf-8"))[publisher.name]
source=publisher.read_text(encoding="utf-8-sig")
for edit in edits:
    assert source.count(edit["old"])==edit["count"]
    source=source.replace(edit["old"],edit["new"])
publisher.write_text(source,encoding="utf-8")
sys.path.insert(0,str(native.resolve()))
from native_update_candidate import read_package,digest,mutable,RELEASE
from native_dual_track import verify_signature
feed=Path("stable/native-v1")
history={
"1.66.51":"bfb7127807af031c9b758a369f50f861b4a05ded",
"1.66.52":"2b72779ea97d7936dc5cb9ca6af09be7a991790d",
"1.66.53":"985fa8b0dff4a71df4ef6b5b322b6d5c7061a484",
"1.66.54":"8a5344ec73ecf2709db5cdbd0d6e0f20a53c24d6",
"1.66.55":"96ba78aab64ca58e6dd2c434c36e8e96ea3a4c13",
"1.66.56":"825e0812b1a3249b1a9481e62f8722b0ec5ab7e3",
"1.66.57":"16455e00aa21dc2609efb6538f39894c0d1a97de",
"1.66.58":"77f9d70e62fdbb2a5185e5faa0dbd81e13c53f6c"}
def checked(raw):
    env=json.loads(raw)
    payload=base64.b64decode(env["payload"],validate=True)
    verify_signature(payload,base64.b64decode(env["signature"],validate=True))
    m=json.loads(payload)
    assert m["schema"]=="TT-NATIVE-SNAPSHOT-1" and m["channel"]=="online-pilot" and m["kernel"]==1
    return m
def historical(ref,path):
    return subprocess.check_output(["git","show",ref+":"+str(path)])
def package(v,m,root,meta):
    archive=feed/meta["file"]
    assert meta["version"]==v and meta["file"]=="HOJA-NativeOnly-"+v+".zip"
    assert digest(archive.read_bytes())==meta["sha256"]
    with zipfile.ZipFile(archive) as z:
        names=z.namelist()
        assert z.testzip() is None and len(names)==len(set(names)) and all(not Path(n).is_absolute() and ".." not in Path(n).parts for n in names)
        z.extractall(root)
    version,files=read_package(root)
    assert version==v and len(files)==33
    assert {f["path"]:(f["sha256"],f["bytes"]) for f in m["files"]}=={n:(digest(b),len(b)) for n,b in files.items()}
    return files
def cumulative_bases(target,old_packages):
    """Every compatible signed managed release must be accepted; never silently drop a base."""
    bases={digest(target[RELEASE])}
    for files in old_packages:
        assert files.keys()==target.keys()
        assert all(files[n]==target[n] for n in files if not mutable(n))
        bases.add(digest(files[RELEASE]))
    assert len(bases)<=80
    return sorted(bases)
d=Path(sys.argv[1]);action=sys.argv[2]
current_raw=(feed/"latest.json").read_bytes()
current=checked(current_raw)
assert current["version"]=="1.66.58"
meta=json.loads((feed/"installer.json").read_bytes())
assert meta["sha256"]=="b9aab49bcf33eec230c4fc9adfce2c3292899057c0ff5d7b5f54e2c8e6092a63"
if action=="prepare":
    d.mkdir(parents=True,exist_ok=True)
    with tempfile.TemporaryDirectory() as tmp:
        root=Path(tmp)
        target=package("1.66.58",current,root/"target",meta)
        old=[]
        for v,ref in history.items():
            m=checked(historical(ref,feed/"latest.json"))
            assert m["version"]==v
            oldmeta=json.loads(historical(ref,feed/"installer.json"))
            p=root/v
            files=package(v,m,p,oldmeta)
            assert (p/"Setup.exe").read_bytes()==(root/"target/Setup.exe").read_bytes()
            old.append(files)
            print("PASS historical signed inventory",v,digest(files[RELEASE]))
        bases=cumulative_bases(target,old)
        assert len(bases)==8 and set(current["bases"])<=set(bases)
        assert "3169aa7803d038cbd9e7c7a73641920ab83655e02397de1d5aebfdc384f3d5cf" in bases
        current["bases"]=bases
        raw=json.dumps(current,ensure_ascii=True,separators=(",",":")).encode("ascii")
        (d/"payload.json").write_bytes(raw)
        (d/"report.json").write_text(json.dumps({"old_envelope":digest(current_raw),"payload":digest(raw),"versions":list(history),"bases":bases,"installer":meta["sha256"]}))
        print("PASS cumulative base approval 1.66.51 through 1.66.58; installer unchanged")
elif action=="verify":
    raw=(d/"payload.json").read_bytes()
    sig=(d/"signature.bin").read_bytes()
    verify_signature(raw,sig)
    report=json.loads((d/"report.json").read_bytes())
    assert digest(current_raw)==report["old_envelope"] and digest(raw)==report["payload"]
    repaired=json.loads(raw)
    assert repaired["bases"]==report["bases"] and len(repaired["bases"])==8
    assert {k:v for k,v in current.items() if k!="bases"}=={k:v for k,v in repaired.items() if k!="bases"}
    assert set(current["bases"])<=set(repaired["bases"])
    for f in repaired["files"]:
        if mutable(f["path"]):
            b=feed/"blobs"/(f["sha256"]+".bin")
            assert digest(b.read_bytes())==f["sha256"] and b.stat().st_size==f["bytes"]
    assert digest((feed/meta["file"]).read_bytes())==meta["sha256"]==report["installer"]
    (feed/"latest.json").write_text(json.dumps({"payload":base64.b64encode(raw).decode(),"signature":base64.b64encode(sig).decode()},separators=(",",":")),encoding="ascii")
    print("PASS repaired signed manifest only; all existing blobs and installer verified")
else:raise ValueError(action)
