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
assert m["version"]=="1.66.68"
archive=feed/m["file"]
assert digest(archive.read_bytes())==m["sha256"]=="503a9e67f4e62f7f9c38c39f90aac426fc67ea506c576552422fc6cfa6f01699"
env=json.loads((feed/"latest.json").read_bytes())
raw=base64.b64decode(env["payload"],validate=True)
verify_signature(raw,base64.b64decode(env["signature"],validate=True))
signed=json.loads(raw);assert signed["version"]=="1.66.68"
package=tmp/"candidate";package.mkdir(parents=True)
with zipfile.ZipFile(archive) as z:
    assert z.testzip() is None and all(not Path(n).is_absolute() and ".." not in Path(n).parts for n in z.namelist())
    z.extractall(package)
version,files=read_package(package)
assert version=="1.66.68" and len(files)==33
assert {x["path"]:x["sha256"] for x in signed["files"]}=={n:digest(v) for n,v in files.items()}
runtime=package/"payload/local/TeacherToolsLocal"
for name in ["dashboard.html","release.json"]:
    p=runtime/name
    b=p.read_bytes();assert b"1.66.68" in b
    p.write_bytes(b.replace(b"1.66.68",b"1.66.69"))
p=runtime/"dashboard.html"
s=p.read_text(encoding="utf-8-sig")
def once(old,new):
    global s
    assert s.count(old)==1,old
    s=s.replace(old,new)

once('</style><script id="tt-noise-script">',"/* V1.66.69: square icon presets, matching ordinary dashboard control corners. */\nmain.grid>.tt-noise-card[data-preset-icons=\"1\"] #ttNoisePresets button{\n --tt-noise-icon-side:clamp(18px,min(14cqw,22cqh),44px);\n box-sizing:border-box;justify-self:center;align-self:center;\n width:min(100%,var(--tt-noise-icon-side));height:auto;aspect-ratio:1;\n min-width:0;min-height:0;padding:3px;border-radius:8px!important;\n}\nmain.grid>.tt-noise-card[data-shape=\"bar\"][data-preset-icons=\"1\"] #ttNoisePresets button{\n --tt-noise-icon-side:clamp(16px,min(14cqw,30cqh),44px);\n}\nmain.grid>.tt-noise-card[data-preset-icons=\"1\"] #ttNoisePresets .tt-noise-preset-icon{\n width:min(100%,36px);height:auto;max-height:100%;aspect-ratio:3/2;display:block;\n}\n"+'</style><script id="tt-noise-script">')
assert 'id="ttNoiseCurrent"' in s and 'id="ttNoiseBest"' in s and 'class="tt-noise-title"' in s
p.write_text(s,encoding="utf-8")
p=runtime/"update-ui.js";s=p.read_text(encoding="utf-8-sig")
from html import escape
pat=r'(<div id="ttRecentChanges" data-retention="3">)(.*?)(</div>)'
match=re.search(pat,s,re.S)
assert match
entries=re.findall(r'<h4>V(.*?)</h4><ul[^>]*>.*?</ul>',match.group(2),re.S)
assert entries==["1.66.68","1.66.67","1.66.66"]
previous=re.findall(r'<h4>V.*?</h4><ul[^>]*>.*?</ul>',match.group(2),re.S)
notes=["소음 측정기 아이콘 프리셋 정사각형 버튼 적용 및 모서리 곡률 통일","텍스트 프리셋 배치와 색상 유지"]
current='<h4>V1.66.69</h4><ul style="padding-inline-start:1.25em;line-height:1.8">'+''.join('<li>'+escape(n)+'</li>' for n in notes)+'</ul>'
s=s[:match.start(2)]+current+''.join(previous[:2])+s[match.end(2):]
p.write_text(s,encoding="utf-8")
m=json.loads((package/"manifest.json").read_bytes().decode("utf-8-sig"))
for x in m["files"]:
    data=(package/"payload"/x["path"]).read_bytes()
    x.update(sha256=digest(data),bytes=len(data))
(package/"manifest.json").write_text(json.dumps(m,ensure_ascii=False,indent=2),encoding="utf-8")
v1,newfiles=read_package(package)
assert v1=="1.66.69" and files.keys()==newfiles.keys()
assert {n for n in files if files[n]!=newfiles[n]}=={"local/TeacherToolsLocal/dashboard.html","local/TeacherToolsLocal/release.json","local/TeacherToolsLocal/update-ui.js"}
with zipfile.ZipFile(tmp/"HOJA-NativeOnly-1.66.69-TEST-ONLY.zip","w",zipfile.ZIP_DEFLATED) as z:
    for f in sorted(package.rglob("*")):
        if f.is_file():z.write(f,f.relative_to(package).as_posix())
print("PASS signed 1.66.68 baseline and exact three-file square icon preset changes")
