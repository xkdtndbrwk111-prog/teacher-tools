"""Documentation-only repack. Preserve all executable and signed snapshot bytes."""
import base64, copy, hashlib, json, sys, zipfile
from pathlib import Path
sys.path.insert(0,str(Path("native-source/tools/webview-lab").resolve()))
from native_dual_track import verify_signature
from native_update_candidate import read_package
from tempfile import TemporaryDirectory

feed=Path("stable/native-v1")
meta_path=feed/"installer.json"
old=json.loads(meta_path.read_bytes())
assert old["version"]=="1.66.46" and old["file"]=="HOJA-NativeOnly-1.66.46.zip", "unexpected release"
archive=feed/old["file"]
def sha(b): return hashlib.sha256(b).hexdigest()
assert old["sha256"]==sha(archive.read_bytes())=="8e563788bdda4850aeee3de7c7fb6938759d8049855f300174c1cc2753c4970d", "installer baseline changed"
signed=(feed/"latest.json").read_bytes()
env=json.loads(signed)
raw=base64.b64decode(env["payload"],validate=True)
verify_signature(raw,base64.b64decode(env["signature"],validate=True))
manifest=json.loads(raw)
assert manifest["version"]==old["version"] and manifest["schema"]=="TT-NATIVE-SNAPSHOT-1"
picture=Path("hoja-board/SmartScreen.webp").read_bytes()
assert sha(picture)=="69d914e28714ebc4aff92dc6c787383bc0b1487301a40e100c50fe50e000f71a"
guide=Path("tools/install-guide/smartscreen.md").read_text(encoding="utf-8")
assert "![Windows의 PC 보호 화면" in guide and "(SmartScreen.webp)" in guide
assert 'src="SmartScreen.webp"' in Path("hoja-board/index.html").read_text(encoding="utf-8")
with TemporaryDirectory() as tmp:
    root=Path(tmp)/"old"
    with zipfile.ZipFile(archive) as z:
        names=z.namelist()
        assert len(names)==len(set(names)) and "READ-ME.md" in names and "SmartScreen.webp" not in names
        assert all(not Path(n).is_absolute() and ".." not in Path(n).parts for n in names)
        assert z.testzip() is None
        z.extractall(root)
        version,files=read_package(root)
        assert version==old["version"]
        assert {f["path"]:(f["bytes"],f["sha256"]) for f in manifest["files"]}=={n:(len(b),sha(b)) for n,b in files.items()}
        original=z.read("READ-ME.md").decode("utf-8-sig")
        assert "SmartScreen.webp" not in original
        updated=(original.rstrip()+"\n\n"+guide.rstrip()+"\n").encode("utf-8")
        candidate=Path(tmp)/"new.zip"
        with zipfile.ZipFile(candidate,"x",zipfile.ZIP_DEFLATED,compresslevel=9) as out:
            for info in z.infolist():
                out.writestr(copy.copy(info),updated if info.filename=="READ-ME.md" else z.read(info.filename))
            out.writestr("SmartScreen.webp",picture)
        with zipfile.ZipFile(candidate) as out:
            assert out.testzip() is None
            assert set(out.namelist())==set(names)|{"SmartScreen.webp"}
            for n in names:
                if n!="READ-ME.md": assert z.read(n)==out.read(n),n
            assert out.read("READ-ME.md")==updated and out.read("SmartScreen.webp")==picture
            out.extractall(Path(tmp)/"new")
        assert read_package(Path(tmp)/"new")== (version,files)
    content=candidate.read_bytes()
    archive.write_bytes(content)
    old.update(sha256=sha(content),bytes=len(content))
    meta_path.write_text(json.dumps(old,indent=2)+"\n",encoding="utf-8")
    assert (feed/"latest.json").read_bytes()==signed
print("PASS: signed snapshot and all original executable/payload/manifest bytes unchanged; only README and SmartScreen image updated; installer metadata hash verified")
