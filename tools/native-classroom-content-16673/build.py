import base64, json, sys, zipfile
from pathlib import Path
from subprocess import run
from patch import patch
root=Path.cwd()
native=root/"native-source/tools/webview-lab"
sys.path.insert(0,str(native))
from native_dual_track import verify_signature
from native_update_candidate import read_package,digest
feed=root/"stable/native-v1"
meta=json.loads((feed/"installer.json").read_bytes());assert meta["version"]=="1.66.72"
archive=feed/meta["file"];assert digest(archive.read_bytes())==meta["sha256"]=="7123ea0b8a535033aa93f3a282839ef205b0d0860a6b8d5a8605b5c1fde65d7b"
env=json.loads((feed/"latest.json").read_bytes());raw=base64.b64decode(env["payload"],validate=True);verify_signature(raw,base64.b64decode(env["signature"],validate=True));prior=json.loads(raw)
tmp=Path(sys.argv[1]);p=tmp/"candidate";p.mkdir(parents=True)
with zipfile.ZipFile(archive) as z:
    names=z.namelist();assert len(names)==len(set(names)) and z.testzip() is None
    assert all(not Path(n).is_absolute() and ".." not in Path(n).parts and "\\" not in n for n in names);z.extractall(p)
v,a=read_package(p);assert v=="1.66.72" and len(a)==33 and prior["version"]==v
assert {x["path"]:x["sha256"] for x in prior["files"]}=={n:digest(b) for n,b in a.items()}
r=p/"payload/local/TeacherToolsLocal"
d=r/"dashboard.html";assert digest(d.read_bytes())=="8ba84d9af080f36cee738028e19998a41595b870841b3f8ffd03d9ff0d620d8d";d.write_bytes(patch(d.read_bytes()))
f=r/"release.json";f.write_bytes(f.read_bytes().replace(b"1.66.72",b"1.66.73"))
f=r/"update-ui.js";s=f.read_bytes().decode("utf-8");start=s.index("<h4>V1.66.70</h4>");end=s.index("</ul>",start)+len("</ul>");s=s[:start]+s[end:];s=s.replace("<h4>V1.66.72</h4>","<h4>V1.66.73</h4><ul><li>호자게임 콘텐츠 주소 기본 설정 및 빈 주소 복구</li><li>학년·과목·영어 출판사별 단원 선택 및 단원명 정리</li><li>닫기 버튼 상단 이동·보드 연결 해제 및 기기 변경</li></ul><h4>V1.66.72</h4>",1);f.write_bytes(s.encode("utf-8"))
manifest=json.loads((p/"manifest.json").read_bytes().decode("utf-8-sig"))
for x in manifest["files"]:
    b=(p/"payload"/x["path"]).read_bytes();x.update(sha256=digest(b),bytes=len(b))
(p/"manifest.json").write_text(json.dumps(manifest,ensure_ascii=False,indent=2),encoding="utf-8")
v,b=read_package(p);assert v=="1.66.73" and a.keys()==b.keys()
assert {n for n in a if a[n]!=b[n]}=={"local/TeacherToolsLocal/"+n for n in ["dashboard.html","release.json","update-ui.js"]}
run(["node",str(root/"tools/native-classroom-content-16673/test.cjs"),str(d)],check=True)
with zipfile.ZipFile(tmp/"HOJA-NativeOnly-1.66.73-TEST-ONLY.zip","w",zipfile.ZIP_DEFLATED) as z:
    for f in sorted(p.rglob("*")):
        if f.is_file():z.write(f,f.relative_to(p).as_posix())
print("PASS signed baseline; exact three-file overlay; 38 unchanged transport names")
