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
assert old["sha256"]==sha(archive.read_bytes())=="c511081218dfa5d31f4b6905e81c611ff9d2c4fedbeecd40dac0b05927800e3a", "installer baseline changed"
signed=(feed/"latest.json").read_bytes()
env=json.loads(signed)
raw=base64.b64decode(env["payload"],validate=True)
verify_signature(raw,base64.b64decode(env["signature"],validate=True))
manifest=json.loads(raw)
assert manifest["version"]==old["version"] and manifest["schema"]=="TT-NATIVE-SNAPSHOT-1"
picture=Path("hoja-board/SmartScreen.svg").read_bytes()
from xml.etree import ElementTree as ET
image=ET.fromstring(picture)
assert image.tag=="{http://www.w3.org/2000/svg}svg" and image.find("{http://www.w3.org/2000/svg}ellipse") is not None
assert not Path("hoja-board/SmartScreen.webp").exists()
guide=Path("tools/install-guide/smartscreen.md").read_text(encoding="utf-8")
assert "![Windows의 PC 보호 화면" in guide and "(SmartScreen.svg)" in guide
assert 'src="SmartScreen.svg"' in Path("hoja-board/index.html").read_text(encoding="utf-8")
with TemporaryDirectory() as tmp:
    root=Path(tmp)/"old"
    with zipfile.ZipFile(archive) as z:
        names=z.namelist()
        assert len(names)==len(set(names)) and "READ-ME.md" in names and "SmartScreen.webp" in names and "SmartScreen.svg" not in names
        assert all(not Path(n).is_absolute() and ".." not in Path(n).parts for n in names)
        assert z.testzip() is None
        z.extractall(root)
        version,files=read_package(root)
        assert version==old["version"]
        assert {f["path"]:(f["bytes"],f["sha256"]) for f in manifest["files"]}=={n:(len(b),sha(b)) for n,b in files.items()}
        original=z.read("READ-ME.md").decode("utf-8-sig")
        marker="## Windows의 PC 보호(SmartScreen) 화면이 나타나는 경우"
        assert original.count(marker)==1 and "(SmartScreen.webp)" in original
        updated=(original.split(marker)[0].rstrip()+"\n\n"+guide.rstrip()+"\n").encode("utf-8")
        candidate=Path(tmp)/"new.zip"
        with zipfile.ZipFile(candidate,"x",zipfile.ZIP_DEFLATED,compresslevel=9) as out:
            for info in z.infolist():
                if info.filename!="SmartScreen.webp":
                    out.writestr(copy.copy(info),updated if info.filename=="READ-ME.md" else z.read(info.filename))
            out.writestr("SmartScreen.svg",picture)
        with zipfile.ZipFile(candidate) as out:
            assert out.testzip() is None
            assert set(out.namelist())==(set(names)-{"SmartScreen.webp"})|{"SmartScreen.svg"}
            for n in names:
                if n not in {"READ-ME.md","SmartScreen.webp"}: assert z.read(n)==out.read(n),n
            assert out.read("READ-ME.md")==updated and out.read("SmartScreen.svg")==picture and "SmartScreen.webp" not in out.namelist()
            out.extractall(Path(tmp)/"new")
        assert read_package(Path(tmp)/"new")== (version,files)
    content=candidate.read_bytes()
    archive.write_bytes(content)
    old.update(sha256=sha(content),bytes=len(content))
    meta_path.write_text(json.dumps(old,indent=2)+"\n",encoding="utf-8")
    assert (feed/"latest.json").read_bytes()==signed
print("PASS: signed snapshot and all original executable/payload/manifest bytes unchanged; only README and SmartScreen image updated; installer metadata hash verified")
