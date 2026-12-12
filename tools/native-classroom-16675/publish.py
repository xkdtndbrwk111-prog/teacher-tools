"""75 foundation publication; exact tested artifact, pinned signatures, no signing key access."""
import base64,json,sys,zipfile,hashlib,shutil,re
from pathlib import Path
sys.path.insert(0,str(Path("native-source/tools/webview-lab").resolve()))
from native_update_candidate import read_package,digest,RELEASE
from native_dual_track import verify_signature
ROOT=Path(sys.argv[1]);ACTION=sys.argv[2]
SOURCE="78079b6b96790985421ef95c6e32feb50f4281ca"
ARTIFACT=16623582586
ARTIFACT_SHA="b59c8c2d654d4f20fc5cd097e8b2ae2e4ca6ef57396619a4bd063a6c77925e7d"
SETUP_SHA="74e1a6e687522cced9c77eb98ae215294ef7768073cb6d1b12cdfe245b3ee45b"
MIG_SHA="51b1dcc8f333798374914d6ffcbcfb1d4f92db21f422ae676f51448655fd9c32"
SNAP_SHA="00038aa46445855951f1e95a3c225b52c5c30b0fe3f5c913ea486b9d66d597d3"
DASH_SHA="b6d7ae14a84895e7b219e45417dc47701973063468c345da268fcd2009887609"
BASE_SHA="cc61be4b49112f66f59c3079a5660e879ba570c6154dcd3f99fecaae05a59123"
def extract(path,dest):
    with zipfile.ZipFile(path) as z:
        names=z.namelist();assert len(names)==len(set(names)) and z.testzip() is None
        assert all(not Path(n).is_absolute() and ".." not in Path(n).parts and chr(92) not in n for n in names)
        z.extractall(dest)
def checked(candidate):
    package=candidate/"package"
    meta=json.loads((candidate/"report.json").read_bytes())
    assert meta=={"version":"1.66.75","base":"1.66.74","scope":"native-v2-foundation","puzzleBubbleAvailable":False,"setup_sha256":SETUP_SHA,"migration_sha256":MIG_SHA,"snapshot_sha256":SNAP_SHA,"dashboard_sha256":DASH_SHA,"source":SOURCE}
    assert digest((package/"Setup.exe").read_bytes())==SETUP_SHA
    assert digest((candidate/"migration.json").read_bytes())==MIG_SHA
    assert digest((candidate/"snapshot.json").read_bytes())==SNAP_SHA
    v,b=read_package(package);assert v=="1.66.75" and len(b)==33
    assert digest(b["local/TeacherToolsLocal/dashboard.html"])==DASH_SHA
    oldzip=Path("stable/native-v1/HOJA-NativeOnly-1.66.74.zip")
    assert digest(oldzip.read_bytes())==BASE_SHA
    with zipfile.ZipFile(oldzip) as z:
        a={n:z.read("payload/"+n) for n in b}
        oldsetup=z.read("Setup.exe")
    source=(package/"migration-source-signed.json").read_bytes()
    assert source==Path("stable/native-v1/latest.json").read_bytes()
    e=json.loads(source);raw=base64.b64decode(e["payload"],validate=True);verify_signature(raw,base64.b64decode(e["signature"],validate=True))
    assert json.loads(raw)["version"]=="1.66.74"
    assert {x["path"]:x["sha256"] for x in json.loads(raw)["files"]}=={n:digest(v) for n,v in a.items()}
    assert {n for n in b if b[n]!=a[n]}=={"local/TeacherToolsLocal/"+n for n in ("dashboard.html","release.json","update-ui.js")}
    m=json.loads((candidate/"migration.json").read_bytes())
    assert m=={"schema":"HOJA-NATIVE-MIGRATION-2","from":"1.66.74","fromReleaseSha256":digest(a[RELEASE]),"fromSnapshotSha256":digest(source),"fromSetupSha256":digest(oldsetup),"to":"1.66.75","manifestSha256":digest((package/"manifest.json").read_bytes()),"setupSha256":SETUP_SHA}
    files={**b,"Setup.exe":(package/"Setup.exe").read_bytes()}
    s=json.loads((candidate/"snapshot.json").read_bytes())
    assert s=={"schema":"TT-NATIVE-SNAPSHOT-2","channel":"native-v2","kernel":2,"version":"1.66.75","bases":[digest(b[RELEASE])],"files":[{"path":n,"sha256":digest(v),"bytes":len(v)} for n,v in sorted(files.items())]}
    dash=b["local/TeacherToolsLocal/dashboard.html"].decode("utf-8")
    assert "['puzzle-bubble','퍼즐버블','생존 경쟁',false]" in dash and "HojaBoardAdmission" not in dash and "HOJA_MULTIGAME_TEST" not in dash
    assert "manifestUrl: 'https://xkdtndbrwk111-prog.github.io/teacher-tools/stable/hoja15-live/v0.7-beta2/manifest.json'" in dash
    return package,files
def envelope(raw,signature):
    verify_signature(raw,signature)
    return json.dumps({"payload":base64.b64encode(raw).decode(),"signature":base64.b64encode(signature).decode()},separators=(",",":")).encode("ascii")
candidate=ROOT/"candidate"
if ACTION=="prepare":
    meta=json.loads((ROOT/"artifact-meta.json").read_bytes())
    assert meta["id"]==ARTIFACT and meta["digest"]=="sha256:"+ARTIFACT_SHA and meta["workflow_run"]["head_sha"]==SOURCE and not meta["expired"]
    assert digest((ROOT/"artifact.zip").read_bytes())==ARTIFACT_SHA
    extract(ROOT/"artifact.zip",candidate)
    checked(candidate)
    print("PASS exact artifact and 34-file native-v2 snapshot, 74 source identity, no test bridge")
elif ACTION=="stage":
    package,files=checked(candidate)
    public=ROOT/"public";public.mkdir()
    m=envelope((candidate/"migration.json").read_bytes(),(ROOT/"signatures/migration.sig").read_bytes())
    s=envelope((candidate/"snapshot.json").read_bytes(),(ROOT/"signatures/snapshot.sig").read_bytes())
    (package/"migration-signed.json").write_bytes(m)
    archive=public/"HOJA-NativeOnly-1.66.75.zip"
    with zipfile.ZipFile(archive,"w",zipfile.ZIP_DEFLATED,compresslevel=9) as z:
        for f in sorted(package.rglob("*")):
            if f.is_file():z.write(f,f.relative_to(package).as_posix())
    (public/"installer.json").write_text(json.dumps({"version":"1.66.75","file":archive.name,"sha256":digest(archive.read_bytes()),"bytes":archive.stat().st_size,"scope":"native-v2-foundation","migration":"manual-once","puzzleBubbleAvailable":False},indent=2),encoding="utf-8")
    (public/"latest.json").write_bytes(s)
    (public/"blobs").mkdir()
    for n,v in files.items():(public/"blobs"/(digest(v)+".bin")).write_bytes(v)
    print("PASS signed foundation release staged", (public/"installer.json").read_text())
elif ACTION=="verify":
    public=ROOT/"public";m=json.loads((public/"installer.json").read_bytes());archive=public/m["file"]
    assert m["version"]=="1.66.75" and m["scope"]=="native-v2-foundation" and m["puzzleBubbleAvailable"] is False and digest(archive.read_bytes())==m["sha256"] and archive.stat().st_size==m["bytes"]
    s=json.loads((public/"latest.json").read_bytes());raw=base64.b64decode(s["payload"],validate=True);verify_signature(raw,base64.b64decode(s["signature"],validate=True));assert digest(raw)==SNAP_SHA
    with zipfile.ZipFile(archive) as z:
        assert len(z.namelist())==len(set(z.namelist())) and z.testzip() is None
        e=json.loads(z.read("migration-signed.json"));d=base64.b64decode(e["payload"],validate=True);verify_signature(d,base64.b64decode(e["signature"],validate=True));assert digest(d)==MIG_SHA
        assert digest(z.read("manifest.json"))==json.loads(d)["manifestSha256"]
        for f in json.loads(raw)["files"]:
            n=f["path"];b=z.read(n if n=="Setup.exe" else "payload/"+n)
            assert digest(b)==f["sha256"] and len(b)==f["bytes"] and b==(public/"blobs"/(f["sha256"]+".bin")).read_bytes()
    print("PASS signed release parity")
else:raise ValueError(ACTION)
