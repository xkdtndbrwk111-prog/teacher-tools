"""Hockey copy of multigame76/package_native_field.py: full isolated payload, not an installer."""
import hashlib,json,shutil,sys
from pathlib import Path
base,overlay,out=map(Path,sys.argv[1:4])
assert not out.exists()
payload=out/"payload"
shutil.copytree(base,payload)
meta=json.loads((overlay/"overlay-NOT-RELEASE.json").read_text(encoding="utf-8"))
assert meta["publishReady"] is False
for f in meta["files"]:
    src=overlay/f["path"];dst=payload/f["path"]
    assert hashlib.sha256(src.read_bytes()).hexdigest()==f["sha256"]
    if f["baselineSha256"] is not None:
        assert hashlib.sha256(dst.read_bytes()).hexdigest()==f["baselineSha256"]
    else:
        assert not dst.exists()
    shutil.copyfile(src,dst)
files=[]
for p in sorted(payload.rglob("*")):
    if p.is_file():
        raw=p.read_bytes();files.append(dict(path=p.relative_to(payload).as_posix(),bytes=len(raw),sha256=hashlib.sha256(raw).hexdigest()))
assert len(files)==33 and not (payload/"Setup.exe").exists()
manifest=dict(kind="isolated-field-test-NOT-RELEASE",hockeyCandidate=True,hockeyBrokerSource=meta["hockeyBrokerSource"],publishReady=False,baseVersion=meta["baseVersion"],brokerCommit=meta["brokerCommit"],launcherBlob=meta["launcherBlob"],files=files)
(out/"field-inventory.json").write_text(json.dumps(manifest,indent=2),encoding="utf-8")
root=Path(__file__).parent
for name in ("Run-Hockey-Isolated.ps1","HOCKEY_FIELD_README.md"):
    shutil.copyfile(root/name,out/name)
shutil.copyfile(root.parents[1]/"multigame76"/"Run-Isolated-Field.ps1",out/"Run-Isolated-Field.ps1")
print("Full isolated hockey field payload: "+str(len(files))+" verified files; NOT RELEASE")

# P4 native-pair dual kit (R2): no loose provisioning executable and no Python
# helper; pairing runs inside the launcher from its embedded broker. The
# matched Android/P5 identity comes from the workflow (W4), not this file.
if len(sys.argv)==6 and sys.argv[4]=="--native-pair":
    matched=json.loads(Path(sys.argv[5]).read_text(encoding="utf-8"))
    assert set(matched)=={"androidCommit","androidPackage","p5Commit","gameCommit","androidRun","androidArtifact","androidApkSha256"}
    for k in ("androidCommit","p5Commit","gameCommit"):
        assert isinstance(matched[k],str) and len(matched[k])==40 and all(c in "0123456789abcdef" for c in matched[k]),k
    # Android CI identity is recorded only when read from that run (private repo);
    # until then all three stay null and Run-Dual-Isolated refuses the Run stage.
    pending=[matched[k] is None for k in ("androidRun","androidArtifact","androidApkSha256")]
    assert all(pending) or (not any(pending) and isinstance(matched["androidApkSha256"],str) and len(matched["androidApkSha256"])==64 and all(c in "0123456789abcdef" for c in matched["androidApkSha256"]) and type(matched["androidRun"]) is int and type(matched["androidArtifact"]) is int)
    for name in ("Run-Dual-Isolated.ps1","DUAL_FIELD_README.md","WINDOWS_FIELD_RUN.md"):
        shutil.copyfile(root/name,out/name)
    manifest["dualTrial"]=True
    manifest["nativePairing"]=True
    manifest["embeddedResources"]=meta["embeddedResources"]
    manifest["matchedCandidate"]=matched
    manifest["dualFiles"]=[]
    (out/"field-inventory.json").write_text(json.dumps(manifest,indent=2),encoding="utf-8")
    print("Native-pair dual kit: no loose executable, no Python helper; NOT RELEASE")
# Only dual workflow supplies the exact same executable embedded in launcher.
elif len(sys.argv)==5:
    broker=Path(sys.argv[4])
    shutil.copyfile(broker,out/"hoja-board-dual-provision.exe")
    shutil.copyfile(root.parents[1]/"hoja-private-relay-trial"/"provision_pair_local.py",out/"provision_pair_local.py")
    for name in ("Run-Dual-Isolated.ps1","DUAL_FIELD_README.md","WINDOWS_FIELD_RUN.md"):
        shutil.copyfile(root/name,out/name)
    manifest["dualTrial"]=True
    manifest["matchedCandidate"] = dict(androidCommit="c9387c4fb08c6b596dcadcdb0fe0eea781674c0a", androidPackage="kr.hoja.classroom.usbrelayschoollab", p5Commit="561c92cee96c26d9f00e019027c33b10ad91cf09", gameCommit="6e34cc8b7b66d7ccac8f2731b22993daf4123386", androidRun=49823909983, androidArtifact=17013212097, androidApkSha256="3bc5e63fa49c9852a00572ba7744cffcba823feb8e945a285a89c7bf33d6cc11")
    manifest["dualFiles"]=[dict(path=n,bytes=(out/n).stat().st_size,sha256=hashlib.sha256((out/n).read_bytes()).hexdigest()) for n in ("hoja-board-dual-provision.exe","provision_pair_local.py")]
    (out/"field-inventory.json").write_text(json.dumps(manifest,indent=2),encoding="utf-8")
