"""Publish only the exact Windows-tested HOJA classroom 1.66.72 candidate."""
import base64,json,sys,zipfile,tempfile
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
from native_dual_track import stage,verify_signature
assert mutable("bin/HOJA-Native-Server.exe") and mutable("local/TeacherToolsLocal/asset-book-reader-host.zip")
assert not mutable("Setup.exe") and not mutable("local/TeacherToolsLocal/seating.json")
d=Path(sys.argv[1]);action=sys.argv[2]
feed=Path("stable/native-v1")
old=json.loads((feed/"installer.json").read_bytes())
assert old["version"]=="1.66.71" and old["sha256"]=="4d9af9cd476c09c10b8214926e1ff9f61a82481550bb01203214a2d6de490f83"
assert digest((feed/old["file"]).read_bytes())==old["sha256"]
expected={"local/TeacherToolsLocal/dashboard.html":"8ba84d9af080f36cee738028e19998a41595b870841b3f8ffd03d9ff0d620d8d","local/TeacherToolsLocal/release.json":"3f2f47d633a9e721e5e9490d449ccefcb553f820d4848467658418412ddbcdb5","local/TeacherToolsLocal/update-ui.js":"a4b5811f91237ffb6763e8f78a13ed5a33cb78ce2fa4240692499a0cf96f50cc"}
out=d/"candidate"
if action=="prepare":
    artifact=d/"artifact.zip"
    meta=json.loads((d/"meta.json").read_bytes())
    assert "sha256:"+digest(artifact.read_bytes())==meta["digest"]
    with zipfile.ZipFile(artifact) as z:
        assert z.testzip() is None and z.namelist()==["HOJA-NativeOnly-1.66.72-TEST-ONLY.zip"]
        installer=z.read(z.namelist()[0])
    out.mkdir()
    name="HOJA-NativeOnly-1.66.72.zip"
    (out/name).write_bytes(installer)
    with tempfile.TemporaryDirectory() as temp:
        base=Path(temp)/"old";new=Path(temp)/"new"
        for archive,dest in [(feed/old["file"],base),(out/name,new)]:
            with zipfile.ZipFile(archive) as z:
                names=z.namelist()
                assert len(names)==len(set(names)) and z.testzip() is None
                assert all(not Path(n).is_absolute() and ".." not in Path(n).parts and "\\" not in n for n in names)
                z.extractall(dest)
        v0,a=read_package(base);v1,b=read_package(new)
        assert v0=="1.66.71" and v1=="1.66.72" and a.keys()==b.keys() and len(b)==33
        assert {n for n in b if a[n]!=b[n]}==set(expected)
        assert {n:digest(b[n]) for n in expected}==expected
        for n in ["Setup.exe","SmartScreen.svg","READ-ME.md"]:
            assert (base/n).read_bytes()==(new/n).read_bytes()
        env=json.loads((feed/"latest.json").read_bytes())
        raw=base64.b64decode(env["payload"],validate=True)
        verify_signature(raw,base64.b64decode(env["signature"],validate=True))
        prior=json.loads(raw)
        assert prior["version"]==v0 and {x["path"]:x["sha256"] for x in prior["files"]}=={n:digest(v) for n,v in a.items()}
        bases=sorted(set(prior["bases"])|{digest(a[RELEASE]),digest(b[RELEASE])})
        assert len(prior["bases"])==20 and len(bases)==21 and len(bases)<=80
        manifest={"schema":"TT-NATIVE-SNAPSHOT-1","channel":"online-pilot","kernel":1,"version":v1,"bases":bases,"files":[{"path":n,"sha256":digest(v),"bytes":len(v)} for n,v in sorted(b.items())]}
        unsigned=out/"unsigned-native-v1";(unsigned/"blobs").mkdir(parents=True)
        raw=json.dumps(manifest,ensure_ascii=True,separators=(",",":")).encode("ascii")
        (unsigned/"payload.json").write_bytes(raw)
        for n,v in b.items():
            if mutable(n):(unsigned/"blobs"/(digest(v)+".bin")).write_bytes(v)
        report={"base":v0,"target":v1,"installer":name,"installer_sha256":digest(installer),"payload_sha256":digest(raw),"bases":bases,"migration":"automatic-native-update","windows_run":48712634168}
        (out/"release-report.json").write_text(json.dumps(report,indent=2),encoding="utf-8")
        print("PASS tested Windows artifact, signed baseline, three exact target hashes, unchanged native and setup files")
elif action=="stage":
    raw=(out/"unsigned-native-v1/payload.json").read_bytes()
    sig=(d/"signature/signature.bin").read_bytes()
    verify_signature(raw,sig)
    signed=d/"signed.json"
    signed.write_text(json.dumps({"payload":base64.b64encode(raw).decode(),"signature":base64.b64encode(sig).decode()},separators=(",",":")),encoding="ascii")
    stage(out,signed,d/"public")
    print("PASS identical installer and signed update feed")
else:raise ValueError(action)
