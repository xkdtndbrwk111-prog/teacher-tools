"""Publish the exact Windows-tested 1.66.62 native update from 1.66.60."""
import base64,json,sys,zipfile,tempfile,shutil
from pathlib import Path
# Apply the exact publisher allowlist change used in the successful Windows candidate.
native=Path("native-source/tools/webview-lab")
publisher=native/"native_update_candidate.py"
edits=json.loads((Path(__file__).parent.parent/"native-book-title-16651/updater-patches.json").read_text(encoding="utf-8"))[publisher.name]
source=publisher.read_text(encoding="utf-8-sig")
for edit in edits:
    assert source.count(edit["old"])==edit["count"]
    source=source.replace(edit["old"],edit["new"])
publisher.write_text(source,encoding="utf-8")
sys.path.insert(0,str(Path("native-source/tools/webview-lab").resolve()))
from native_update_candidate import read_package,digest,mutable,RELEASE
from native_dual_track import stage,verify_signature
assert mutable("bin/HOJA-Native-Server.exe") and mutable("local/TeacherToolsLocal/asset-book-reader-host.zip")
assert not mutable("Setup.exe") and not mutable("local/TeacherToolsLocal/seating.json")
d=Path(sys.argv[1]);action=sys.argv[2]
feed=Path("stable/native-v1")
old=json.loads((feed/"installer.json").read_bytes())
assert old["version"]=="1.66.60" and old["sha256"]=="a3e9cf09774c9e5e371dc55adc84e208ba81f91760d96d96ad73a1efd984c55c"
assert digest((feed/old["file"]).read_bytes())==old["sha256"]
out=d/"candidate"
if action=="prepare":
    artifact=d/"artifact.zip"
    assert "sha256:"+digest(artifact.read_bytes())==json.loads((d/"meta.json").read_bytes())["digest"]
    with zipfile.ZipFile(artifact) as z:
        assert z.testzip() is None and z.namelist()==["HOJA-NativeOnly-1.66.62-TEST-ONLY.zip"]
        installer=z.read(z.namelist()[0])
    out.mkdir()
    name="HOJA-NativeOnly-1.66.62.zip"
    (out/name).write_bytes(installer)
    with tempfile.TemporaryDirectory() as temp:
        base=Path(temp)/"old";new=Path(temp)/"new"
        for archive,dest in [(feed/old["file"],base),(out/name,new)]:
            with zipfile.ZipFile(archive) as z:
                names=z.namelist()
                assert len(names)==len(set(names)) and z.testzip() is None
                assert all(not Path(n).is_absolute() and ".." not in Path(n).parts for n in names)
                z.extractall(dest)
        v0,a=read_package(base);v1,b=read_package(new)
        assert v0=="1.66.60" and v1=="1.66.62" and a.keys()==b.keys() and len(b)==33
        assert set(n for n in b if a[n]!=b[n])=={"local/TeacherToolsLocal/dashboard.html","local/TeacherToolsLocal/release.json","local/TeacherToolsLocal/update-ui.js","bin/HOJA-Native-Launch-Lab.exe"}
        assert (base/"Setup.exe").read_bytes()==(new/"Setup.exe").read_bytes()
        assert (new/"SmartScreen.svg").read_bytes()==(base/"SmartScreen.svg").read_bytes()
        assert (new/"READ-ME.md").read_bytes()==(base/"READ-ME.md").read_bytes()
        env=json.loads((feed/"latest.json").read_bytes())
        raw=base64.b64decode(env["payload"],validate=True)
        verify_signature(raw,base64.b64decode(env["signature"],validate=True))
        assert json.loads(raw)["version"]==v0
        assert {x["path"]:x["sha256"] for x in json.loads(raw)["files"]}=={n:digest(v) for n,v in a.items()}
        # Carry forward all compatible previously verified and signed bases.
        prior=json.loads(raw)
        bases=sorted(set(prior['bases']) | {digest(a[RELEASE]),digest(b[RELEASE])})
        assert len(prior['bases'])==10 and len(bases)==11 and len(bases)<=80
        assert '3169aa7803d038cbd9e7c7a73641920ab83655e02397de1d5aebfdc384f3d5cf' in bases
        manifest={"schema":"TT-NATIVE-SNAPSHOT-1","channel":"online-pilot","kernel":1,"version":v1,
                  "bases":bases,"files":[{"path":n,"sha256":digest(v),"bytes":len(v)} for n,v in sorted(b.items())]}
        unsigned=out/"unsigned-native-v1";(unsigned/"blobs").mkdir(parents=True)
        raw=json.dumps(manifest,ensure_ascii=True,separators=(",",":")).encode("ascii")
        (unsigned/"payload.json").write_bytes(raw)
        for n,v in b.items():
            if mutable(n):(unsigned/"blobs"/(digest(v)+".bin")).write_bytes(v)
        report={"base":v0,"target":v1,"installer":name,"installer_sha256":digest(installer),"payload_sha256":digest(raw),"bases":manifest["bases"],"migration":"automatic-native-update"}
        (out/"release-report.json").write_text(json.dumps(report,indent=2),encoding="utf-8")
        print("PASS exact tested artifact, signed old inventory, only approved binaries and web files changed")
elif action=="stage":
    raw=(out/"unsigned-native-v1/payload.json").read_bytes()
    sig=(d/"signature/signature.bin").read_bytes()
    verify_signature(raw,sig)
    signed=d/"signed.json"
    signed.write_text(json.dumps({"payload":base64.b64encode(raw).decode(),"signature":base64.b64encode(sig).decode()},separators=(",",":")),encoding="ascii")
    stage(out,signed,d/"public")
    print("PASS exact installer, production-signed baseline and update blobs")
else:raise ValueError(action)
