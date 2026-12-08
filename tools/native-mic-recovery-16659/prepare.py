import json,hashlib,sys,zipfile,base64,re
from pathlib import Path
here=Path(__file__).resolve().parent
root=here.parent.parent
tmp=Path(sys.argv[1])
native=root/"native-source/tools/webview-lab"
sys.path.insert(0,str(native))
from native_dual_track import verify_signature
from native_update_candidate import read_package,digest
feed=root/"stable/native-v1"
m=json.loads((feed/"installer.json").read_bytes())
assert m["version"]=="1.66.58"
archive=feed/m["file"]
assert digest(archive.read_bytes())==m["sha256"]=="b9aab49bcf33eec230c4fc9adfce2c3292899057c0ff5d7b5f54e2c8e6092a63"
env=json.loads((feed/"latest.json").read_bytes())
raw=base64.b64decode(env["payload"],validate=True)
verify_signature(raw,base64.b64decode(env["signature"],validate=True))
signed=json.loads(raw);assert signed["version"]=="1.66.58"
package=tmp/"candidate";package.mkdir(parents=True)
with zipfile.ZipFile(archive) as z:
    assert z.testzip() is None and all(not Path(n).is_absolute() and ".." not in Path(n).parts for n in z.namelist())
    z.extractall(package)
version,files=read_package(package)
assert version=="1.66.58" and len(files)==33
assert {x["path"]:x["sha256"] for x in signed["files"]}=={n:digest(v) for n,v in files.items()}
runtime=package/"payload/local/TeacherToolsLocal"
for name in ["dashboard.html","release.json"]:
    p=runtime/name
    b=p.read_bytes();assert b"1.66.58" in b
    p.write_bytes(b.replace(b"1.66.58",b"1.66.59"))
p=runtime/"dashboard.html"
s=p.read_text(encoding="utf-8-sig")
for patch in json.loads((here/"mic-patches.json").read_text(encoding="utf-8")):
    assert s.count(patch["old"])==1,patch["old"][:150]
    s=s.replace(patch["old"],patch["new"])
assert "builtinSparrow.src='data:image/png;base64," in s and "function socialTick" in s
p.write_text(s,encoding="utf-8")
p=runtime/"update-ui.js";s=p.read_text(encoding="utf-8-sig")
from html import escape
pat=r'(<div id="ttRecentChanges" data-retention="3">)(.*?)(</div>)'
match=re.search(pat,s,re.S)
assert match
entries=re.findall(r'<h4>V(.*?)</h4><ul[^>]*>.*?</ul>',match.group(2),re.S)
assert entries==["1.66.58","1.66.57","1.66.56"]
previous=re.findall(r'<h4>V.*?</h4><ul[^>]*>.*?</ul>',match.group(2),re.S)
notes=["마이크 측정 재개 시 오디오 분석 경로 재구성 및 무신호 자동 복구","업데이트 요청 접수·서버 확인 시각 분리 및 요청 처리 개선","이전 버전 건너뛰기 업데이트 검증 강화"]
current='<h4>V1.66.59</h4><ul style="padding-inline-start:1.25em;line-height:1.8">'+''.join('<li>'+escape(n)+'</li>' for n in notes)+'</ul>'
s=s[:match.start(2)]+current+''.join(previous[:2])+s[match.end(2):]
anchor="(()=>{'use strict';const p=document.querySelector('#ttUpdateNow')"
assert s.count(anchor)==1
s=(here/"update-controller.js").read_text(encoding="utf-8").rstrip()+"\n\n"+s[s.index(anchor):]
p.write_text(s,encoding="utf-8")
m=json.loads((package/"manifest.json").read_bytes().decode("utf-8-sig"))
for x in m["files"]:
    data=(package/"payload"/x["path"]).read_bytes()
    x.update(sha256=digest(data),bytes=len(data))
(package/"manifest.json").write_text(json.dumps(m,ensure_ascii=False,indent=2),encoding="utf-8")
v1,newfiles=read_package(package)
assert v1=="1.66.59" and files.keys()==newfiles.keys()
assert {n for n in files if files[n]!=newfiles[n]}=={"local/TeacherToolsLocal/dashboard.html","local/TeacherToolsLocal/release.json","local/TeacherToolsLocal/update-ui.js"}
with zipfile.ZipFile(tmp/"HOJA-NativeOnly-1.66.59-TEST-ONLY.zip","w",zipfile.ZIP_DEFLATED) as z:
    for f in sorted(package.rglob("*")):
        if f.is_file():z.write(f,f.relative_to(package).as_posix())
print("PASS signed 1.66.58 baseline, microphone recovery, serialized update requests and three release notes, exact three-file change, 1.66.59 package")
