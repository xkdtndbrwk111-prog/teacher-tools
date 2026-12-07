"""Publish only the exact Windows-tested 1.66.50 baseline; no old-kernel upgrade."""
import base64,json,sys,zipfile,tempfile,shutil
from pathlib import Path
sys.path.insert(0,str(Path("native-source/tools/webview-lab").resolve()))
from native_update_candidate import read_package,digest,mutable,RELEASE
from native_dual_track import stage,verify_signature
d=Path(sys.argv[1]);action=sys.argv[2]
feed=Path("stable/native-v1")
old=json.loads((feed/"installer.json").read_bytes())
assert old["version"]=="1.66.49" and old["sha256"]=="f88e909a917693bb29d65d9b7801ddf2443e62bb84d80b3f3cef158c91558d8e"
assert digest((feed/old["file"]).read_bytes())==old["sha256"]
out=d/"candidate"
if action=="prepare":
    artifact=d/"artifact.zip"
    assert digest(artifact.read_bytes())=="4f34ff778e9a7ed0910f64497d38d8995e197538421ca7402b9816dca9edb31a"
    with zipfile.ZipFile(artifact) as z:
        assert z.testzip() is None and z.namelist()==["HOJA-NativeOnly-1.66.50-TEST-ONLY.zip"]
        installer=z.read(z.namelist()[0])
    out.mkdir()
    name="HOJA-NativeOnly-1.66.50.zip"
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
        assert v0=="1.66.49" and v1=="1.66.50" and a.keys()==b.keys() and len(b)==33
        assert set(n for n in b if a[n]!=b[n])=={"bin/HOJA-Native-Server.exe","local/TeacherToolsLocal/asset-book-reader-host.zip","local/TeacherToolsLocal/dashboard.html","local/TeacherToolsLocal/release.json","local/TeacherToolsLocal/update-ui.js"}
        assert (base/"Setup.exe").read_bytes()==(new/"Setup.exe").read_bytes()
        assert (new/"SmartScreen.svg").read_bytes()==(base/"SmartScreen.svg").read_bytes()
        assert (new/"READ-ME.md").read_bytes()==(base/"READ-ME.md").read_bytes()
        env=json.loads((feed/"latest.json").read_bytes())
        raw=base64.b64decode(env["payload"],validate=True)
        verify_signature(raw,base64.b64decode(env["signature"],validate=True))
        assert json.loads(raw)["version"]==v0
        assert {x["path"]:x["sha256"] for x in json.loads(raw)["files"]}=={n:digest(v) for n,v in a.items()}
        # Baseline receipt: only the new release identity is approved. A 1.66.49
        # kernel cannot apply native replacements; never pretend it can.
        manifest={"schema":"TT-NATIVE-SNAPSHOT-1","channel":"online-pilot","kernel":1,"version":v1,
                  "bases":[digest(b[RELEASE])],"files":[{"path":n,"sha256":digest(v),"bytes":len(v)} for n,v in sorted(b.items())]}
        unsigned=out/"unsigned-native-v1";(unsigned/"blobs").mkdir(parents=True)
        raw=json.dumps(manifest,ensure_ascii=True,separators=(",",":")).encode("ascii")
        (unsigned/"payload.json").write_bytes(raw)
        for n,v in b.items():
            if mutable(n):(unsigned/"blobs"/(digest(v)+".bin")).write_bytes(v)
        report={"base":v0,"target":v1,"installer":name,"installer_sha256":digest(installer),"payload_sha256":digest(raw),"bases":manifest["bases"],"migration":"manual-native-baseline"}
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
