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
assert m["version"]=="1.66.70"
archive=feed/m["file"]
assert digest(archive.read_bytes())==m["sha256"]=="6f7d01daecb5d2a896f3003407dc45a90e0f14971474e38f5de11c49cb73c9e8"
env=json.loads((feed/"latest.json").read_bytes())
raw=base64.b64decode(env["payload"],validate=True)
verify_signature(raw,base64.b64decode(env["signature"],validate=True))
signed=json.loads(raw);assert signed["version"]=="1.66.70"
package=tmp/"candidate";package.mkdir(parents=True)
with zipfile.ZipFile(archive) as z:
    assert z.testzip() is None and all(not Path(n).is_absolute() and ".." not in Path(n).parts for n in z.namelist())
    z.extractall(package)
version,files=read_package(package)
assert version=="1.66.70" and len(files)==33
assert {x["path"]:x["sha256"] for x in signed["files"]}=={n:digest(v) for n,v in files.items()}
runtime=package/"payload/local/TeacherToolsLocal"
for name in ["dashboard.html","release.json"]:
    p=runtime/name
    b=p.read_bytes();assert b"1.66.70" in b
    p.write_bytes(b.replace(b"1.66.70",b"1.66.71"))
p=runtime/"dashboard.html"
s=p.read_text(encoding="utf-8-sig")
def once(old,new):
    global s
    assert s.count(old)==1,old
    s=s.replace(old,new)

once('</head><body>', '<style id="tt-day-editor-16671">'+"/* V1.66.71: education day editor only; no white header panel and readable action buttons. */\n#dayEditor>.row:first-child{position:static;top:auto;z-index:auto;background:transparent;border:0;padding:0}\n#dayEditor>.tools{display:grid;grid-template-columns:minmax(0,1fr) minmax(0,1fr) minmax(0,1.25fr);grid-auto-rows:auto;gap:10px;align-items:stretch}\n#dayEditor>.tools>button{width:100%;min-width:0;min-height:64px;margin:0;padding:8px 4px;font-size:24px;line-height:1.2;font-weight:700;white-space:normal;overflow-wrap:anywhere}\n#dayEditor #ttDayToDday{margin-left:0;font-size:20px}\n@media(max-width:420px){#dayEditor>.tools>button{font-size:20px;min-height:56px}#dayEditor #ttDayToDday{font-size:18px}}\n"+'</style></head><body>')
assert 'id="ttNoiseCurrent"' in s and 'id="ttNoiseBest"' in s and 'class="tt-noise-title"' in s
p.write_text(s,encoding="utf-8")
p=runtime/"update-ui.js";s=p.read_text(encoding="utf-8-sig")
from html import escape
pat=r'(<div id="ttRecentChanges" data-retention="3">)(.*?)(</div>)'
match=re.search(pat,s,re.S)
assert match
entries=re.findall(r'<h4>V(.*?)</h4><ul[^>]*>.*?</ul>',match.group(2),re.S)
assert entries==["1.66.70","1.66.69","1.66.68"]
previous=re.findall(r'<h4>V.*?</h4><ul[^>]*>.*?</ul>',match.group(2),re.S)
notes=["교육활동 날짜 편집창 제목 영역의 흰색 박스 제거","저장·취소 글자 확대 및 D-day 복사 버튼 확대"]
current='<h4>V1.66.71</h4><ul style="padding-inline-start:1.25em;line-height:1.8">'+''.join('<li>'+escape(n)+'</li>' for n in notes)+'</ul>'
s=s[:match.start(2)]+current+''.join(previous[:2])+s[match.end(2):]
p.write_text(s,encoding="utf-8")
m=json.loads((package/"manifest.json").read_bytes().decode("utf-8-sig"))
for x in m["files"]:
    data=(package/"payload"/x["path"]).read_bytes()
    x.update(sha256=digest(data),bytes=len(data))
(package/"manifest.json").write_text(json.dumps(m,ensure_ascii=False,indent=2),encoding="utf-8")
v1,newfiles=read_package(package)
assert v1=="1.66.71" and files.keys()==newfiles.keys()
assert {n for n in files if files[n]!=newfiles[n]}=={"local/TeacherToolsLocal/dashboard.html","local/TeacherToolsLocal/release.json","local/TeacherToolsLocal/update-ui.js"}
with zipfile.ZipFile(tmp/"HOJA-NativeOnly-1.66.71-TEST-ONLY.zip","w",zipfile.ZIP_DEFLATED) as z:
    for f in sorted(package.rglob("*")):
        if f.is_file():z.write(f,f.relative_to(package).as_posix())
print("PASS signed 1.66.70 baseline and exact three-file education day editor changes")
