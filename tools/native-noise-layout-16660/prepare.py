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
assert m["version"]=="1.66.59"
archive=feed/m["file"]
assert digest(archive.read_bytes())==m["sha256"]=="49d0f7d4d878f748d00d680dc603c742a9acea951a03f654cc02bb773650fcf8"
env=json.loads((feed/"latest.json").read_bytes())
raw=base64.b64decode(env["payload"],validate=True)
verify_signature(raw,base64.b64decode(env["signature"],validate=True))
signed=json.loads(raw);assert signed["version"]=="1.66.59"
package=tmp/"candidate";package.mkdir(parents=True)
with zipfile.ZipFile(archive) as z:
    assert z.testzip() is None and all(not Path(n).is_absolute() and ".." not in Path(n).parts for n in z.namelist())
    z.extractall(package)
version,files=read_package(package)
assert version=="1.66.59" and len(files)==33
assert {x["path"]:x["sha256"] for x in signed["files"]}=={n:digest(v) for n,v in files.items()}
runtime=package/"payload/local/TeacherToolsLocal"
for name in ["dashboard.html","release.json"]:
    p=runtime/name
    b=p.read_bytes();assert b"1.66.59" in b
    p.write_bytes(b.replace(b"1.66.59",b"1.66.60"))
p=runtime/"dashboard.html"
s=p.read_text(encoding="utf-8-sig")
def once(old,new):
    global s
    assert s.count(old)==1,old
    s=s.replace(old,new)
once('<h2>소음 측정기 <small id="ttNoiseState">','<h2><span class="tt-noise-title">소음 측정기</span><small id="ttNoiseState">')
once('<button type="button" id="ttNoiseSettings" aria-expanded="false">설정</button>','<button type="button" id="ttNoiseSettings" aria-expanded="false" aria-label="소음 측정기 설정"></button>')
once('</style><script id="tt-noise-script">',(here/'layout.css').read_text(encoding='utf-8')+'</style><script id="tt-noise-script">')
once("settings.onclick=()=>options.hidden?openSettings():closeSettings();","settings.onclick=()=>options.hidden?openSettings():closeSettings();\nif(typeof window.ttIcon==='function')settings.innerHTML=window.ttIcon('settings');else settings.textContent='설정';")
once("if(!e.target.closest('main.grid,body>header'))return;\n  const subject=", "if(!e.target.closest('main.grid,body>header'))return;\n  if(e.target.closest?.('.spk-vol'))return; // volume gesture owns the pointer, before capture-phase hold timer\n  const subject=")
assert "window.ttIcon" in s and "window.ttIcon('settings')" in s
assert "builtinSparrow.src='data:image/png;base64," in s and "function socialTick" in s
p.write_text(s,encoding="utf-8")
p=runtime/"update-ui.js";s=p.read_text(encoding="utf-8-sig")
from html import escape
pat=r'(<div id="ttRecentChanges" data-retention="3">)(.*?)(</div>)'
match=re.search(pat,s,re.S)
assert match
entries=re.findall(r'<h4>V(.*?)</h4><ul[^>]*>.*?</ul>',match.group(2),re.S)
assert entries==["1.66.59","1.66.58","1.66.57"]
previous=re.findall(r'<h4>V.*?</h4><ul[^>]*>.*?</ul>',match.group(2),re.S)
notes=["소음 측정기 설정 버튼을 가로형·세로형 모두 작은 공통 벡터 아이콘으로 통일","소음 측정기 제목 높이 및 줄 간격 확보로 잘림 방지","작은 원형 위젯의 게이지·시작 버튼·프리셋 배치 개선","스피커 볼륨 길게 누르기와 위젯 편집 분리 및 손가락 커서 적용"]
current='<h4>V1.66.60</h4><ul style="padding-inline-start:1.25em;line-height:1.8">'+''.join('<li>'+escape(n)+'</li>' for n in notes)+'</ul>'
s=s[:match.start(2)]+current+''.join(previous[:2])+s[match.end(2):]
p.write_text(s,encoding="utf-8")
m=json.loads((package/"manifest.json").read_bytes().decode("utf-8-sig"))
for x in m["files"]:
    data=(package/"payload"/x["path"]).read_bytes()
    x.update(sha256=digest(data),bytes=len(data))
(package/"manifest.json").write_text(json.dumps(m,ensure_ascii=False,indent=2),encoding="utf-8")
v1,newfiles=read_package(package)
assert v1=="1.66.60" and files.keys()==newfiles.keys()
assert {n for n in files if files[n]!=newfiles[n]}=={"local/TeacherToolsLocal/dashboard.html","local/TeacherToolsLocal/release.json","local/TeacherToolsLocal/update-ui.js"}
with zipfile.ZipFile(tmp/"HOJA-NativeOnly-1.66.60-TEST-ONLY.zip","w",zipfile.ZIP_DEFLATED) as z:
    for f in sorted(package.rglob("*")):
        if f.is_file():z.write(f,f.relative_to(package).as_posix())
print("PASS signed 1.66.59 baseline, responsive noise widget layout and shared settings vector, exact three-file change, 1.66.60 package")
