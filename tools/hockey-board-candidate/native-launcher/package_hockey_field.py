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

# Only dual workflow supplies the exact same executable embedded in launcher.
if len(sys.argv)==5:
    broker=Path(sys.argv[4])
    shutil.copyfile(broker,out/"hoja-board-dual-provision.exe")
    shutil.copyfile(root.parents[1]/"hoja-private-relay-trial"/"provision_pair_local.py",out/"provision_pair_local.py")
    for name in ("Run-Dual-Isolated.ps1","DUAL_FIELD_README.md"):
        shutil.copyfile(root/name,out/name)
    manifest["dualTrial"]=True
    manifest["extraRosterTrial"]=True
    manifest["p5Candidate"]="c87828cd084c0b1bbbca5874c5ef7ed90b1b2e21"
    manifest["gameCandidate"]="35294bc9c67f105c9ac86b256eb08e42ce9e49f2"
    manifest["androidCandidate"]="bf5a9c1ba8ea1a8cf27930c090990ab21806a685"
    manifest["androidPackage"]="kr.hoja.classroom.fivegame"
    manifest["trialSeatsPerGame"]=2
    manifest["provisionSchema"]="HOJA-PROVISION-2"
    shutil.copyfile(root/"FIVE_GAME_TRIAL_README.md",out/"FIVE_GAME_TRIAL_README.md")
    manifest["dualFiles"]=[dict(path=n,bytes=(out/n).stat().st_size,sha256=hashlib.sha256((out/n).read_bytes()).hexdigest()) for n in ("hoja-board-dual-provision.exe","provision_pair_local.py")]
    (out/"field-inventory.json").write_text(json.dumps(manifest,indent=2),encoding="utf-8")
