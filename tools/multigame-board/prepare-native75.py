"""V1.66.75 UI-only packaging rehearsal. No release signing, no publication, no test native binary."""
import base64, json, sys, zipfile, subprocess, re
from pathlib import Path
root=Path.cwd()
native=root/"native-source/tools/webview-lab"
sys.path.insert(0,str(native))
from native_dual_track import verify_signature
from native_update_candidate import read_package,digest,compose,build
feed=root/"stable/native-v1"
meta=json.loads((feed/"installer.json").read_bytes())
assert meta["version"]=="1.66.74"
archive=feed/meta["file"]
assert digest(archive.read_bytes())==meta["sha256"]=="cc61be4b49112f66f59c3079a5660e879ba570c6154dcd3f99fecaae05a59123"
env=json.loads((feed/"latest.json").read_bytes())
raw=base64.b64decode(env["payload"],validate=True)
verify_signature(raw,base64.b64decode(env["signature"],validate=True))
signed=json.loads(raw)
out=Path(sys.argv[1]);out.mkdir(parents=True,exist_ok=False)
base=out/"base";base.mkdir()
with zipfile.ZipFile(archive) as z:
    names=z.namelist()
    assert len(names)==len(set(names)) and z.testzip() is None
    assert all(not Path(n).is_absolute() and ".." not in Path(n).parts and chr(92) not in n for n in names)
    z.extractall(base)
v,a=read_package(base)
assert v==signed["version"]=="1.66.74" and len(a)==33
assert {x["path"]:x["sha256"] for x in signed["files"]}=={n:digest(b) for n,b in a.items()}
preview=out/"preview"
subprocess.run([sys.executable,str(root/"tools/multigame-board/preview.py"),str(archive),str(preview)],check=True)
prefix="local/TeacherToolsLocal/"
overlay=out/"overlay";local=overlay/prefix;local.mkdir(parents=True)
html=(preview/"dashboard-preview.html").read_text(encoding="utf-8")
assert html.count('id="hoja-multigame-board-candidate"')==1
assert "HOJA_MULTIGAME_TEST" not in html
(local/"dashboard.html").write_bytes(html.replace("1.66.74","1.66.75").encode("utf-8"))
release=a[prefix+"release.json"].decode("utf-8")
assert json.loads(release)["version"]=="1.66.74"
(local/"release.json").write_bytes(release.replace("1.66.74","1.66.75").encode("utf-8"))
update=a[prefix+"update-ui.js"].decode("utf-8")
start=update.index("<h4>V1.66.72</h4>")
end=update.index("</ul>",start)+len("</ul>")
update=update[:start]+update[end:]
needle="<h4>V1.66.74</h4>"
assert update.count(needle)==1
update=update.replace(needle,"<h4>V1.66.75</h4><ul><li>공통 멀티게임 메뉴 및 교실 전광판 UI 후보</li><li>우리 반 QR 임시 표시 및 경기 관리 복귀</li><li>운영 서버 연결 검증 전 시험 전용</li></ul>"+needle,1)
assert re.findall(r"<h4>V([0-9.]+)</h4>",update)==["1.66.75","1.66.74","1.66.73"]
(local/"update-ui.js").write_bytes(update.encode("utf-8"))
target=compose(base,overlay,out/"candidate")
v,b=read_package(target)
assert v=="1.66.75" and a.keys()==b.keys()
changed={n for n in a if a[n]!=b[n]}
assert changed=={prefix+n for n in ("dashboard.html","release.json","update-ui.js")}
assert all(a[n]==b[n] for n in a if n.startswith("bin/"))
report=build(base,target,out/"unsigned-feed")
assert set(report["changed_files"])==changed
report.update(releaseEligible=False,reason="UI packaging rehearsal only; production native control API and field verification missing. Existing updater does not accept changed native binaries.",baseInstallerSha256=meta["sha256"],nativeBinaryUnchanged=True)
(out/"REHEARSAL-REPORT.json").write_text(json.dumps(report,indent=2),encoding="utf-8")
subprocess.run(["node","--check",str(local/"update-ui.js")],check=True)
print("NATIVE75_UI_PACKAGE_REHEARSAL_PASS",json.dumps(report))
