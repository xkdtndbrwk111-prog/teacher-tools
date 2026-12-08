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
assert m["version"]=="1.66.65"
archive=feed/m["file"]
assert digest(archive.read_bytes())==m["sha256"]=="88f602f04ea8059f816294822a70c1a5f1b8199f1de8be8e066073ca5a8ab0a8"
env=json.loads((feed/"latest.json").read_bytes())
raw=base64.b64decode(env["payload"],validate=True)
verify_signature(raw,base64.b64decode(env["signature"],validate=True))
signed=json.loads(raw);assert signed["version"]=="1.66.65"
package=tmp/"candidate";package.mkdir(parents=True)
with zipfile.ZipFile(archive) as z:
    assert z.testzip() is None and all(not Path(n).is_absolute() and ".." not in Path(n).parts for n in z.namelist())
    z.extractall(package)
version,files=read_package(package)
assert version=="1.66.65" and len(files)==33
assert {x["path"]:x["sha256"] for x in signed["files"]}=={n:digest(v) for n,v in files.items()}
runtime=package/"payload/local/TeacherToolsLocal"
for name in ["dashboard.html","release.json"]:
    p=runtime/name
    b=p.read_bytes();assert b"1.66.65" in b
    p.write_bytes(b.replace(b"1.66.65",b"1.66.66"))
p=runtime/"dashboard.html"
s=p.read_text(encoding="utf-8-sig")
def once(old,new):
    global s
    assert s.count(old)==1,old
    s=s.replace(old,new)
# Round display only; leave the verified three-row horizontal layout intact.
once('</style><script id="tt-noise-script">',(here/'round.css').read_text(encoding='utf-8')+'</style><script id="tt-noise-script">')
once('WIDGETS.noise.min=[6,4]; // actual square grid; half the old 12x9 minimum.','WIDGETS.noise.min=[8,5]; // minimum legible noise widget footprint.')
once("if(id==='podo'&&r.h===2", """if(id==='noise'&&[r.x,r.y,r.w,r.h].every(Number.isInteger)&&r.w>0&&r.h>0&&r.y>=0&&r.y+r.h<=GRID_ROWS){const w=Math.max(r.w,8),h=Math.max(r.h,5);r={...r,x:r.x,y:Math.min(r.y,GRID_ROWS-h),w,h}}
   if(id==='podo'&&r.h===2""")
once('<small id="ttNoiseInfo">시작 버튼을 누르면 마이크를 사용합니다.</small>','<small id="ttNoiseInfo" role="status" aria-live="polite"></small>')
once("info.textContent=reason==='꺼짐'?(micLive()?'마이크 연결 유지 · 측정 중지':'시작 버튼을 누르면 마이크를 사용합니다.'):reason","info.textContent=reason==='꺼짐'?'':reason")
once("const preset=q('ttNoisePreset'),options=q('ttNoiseOptions'),settings=q('ttNoiseSettings');","""const preset=q('ttNoisePreset'),options=q('ttNoiseOptions'),settings=q('ttNoiseSettings');
new MutationObserver(()=>{const msg=info.textContent;button.title=msg||button.textContent;if(/못했|끊겼|허용하고|읽지 못/.test(msg))window.ttNotice?.(msg)}).observe(info,{childList:true,characterData:true,subtree:true});""")

assert 'id="ttNoiseCurrent"' in s and 'id="ttNoiseBest"' in s and 'class="tt-noise-title"' in s
p.write_text(s,encoding="utf-8")
p=runtime/"update-ui.js";s=p.read_text(encoding="utf-8-sig")
from html import escape
pat=r'(<div id="ttRecentChanges" data-retention="3">)(.*?)(</div>)'
match=re.search(pat,s,re.S)
assert match
entries=re.findall(r'<h4>V(.*?)</h4><ul[^>]*>.*?</ul>',match.group(2),re.S)
assert entries==["1.66.65","1.66.64","1.66.63"]
previous=re.findall(r'<h4>V.*?</h4><ul[^>]*>.*?</ul>',match.group(2),re.S)
notes=["원형 소음 측정기 게이지 및 기록 가독성 개선","소음 측정기 최소 크기 및 버튼 배치 개선"]
current='<h4>V1.66.66</h4><ul style="padding-inline-start:1.25em;line-height:1.8">'+''.join('<li>'+escape(n)+'</li>' for n in notes)+'</ul>'
s=s[:match.start(2)]+current+''.join(previous[:2])+s[match.end(2):]
p.write_text(s,encoding="utf-8")
m=json.loads((package/"manifest.json").read_bytes().decode("utf-8-sig"))
for x in m["files"]:
    data=(package/"payload"/x["path"]).read_bytes()
    x.update(sha256=digest(data),bytes=len(data))
(package/"manifest.json").write_text(json.dumps(m,ensure_ascii=False,indent=2),encoding="utf-8")
v1,newfiles=read_package(package)
assert v1=="1.66.66" and files.keys()==newfiles.keys()
assert {n for n in files if files[n]!=newfiles[n]}=={"local/TeacherToolsLocal/dashboard.html","local/TeacherToolsLocal/release.json","local/TeacherToolsLocal/update-ui.js"}
with zipfile.ZipFile(tmp/"HOJA-NativeOnly-1.66.66-TEST-ONLY.zip","w",zipfile.ZIP_DEFLATED) as z:
    for f in sorted(package.rglob("*")):
        if f.is_file():z.write(f,f.relative_to(package).as_posix())
print("PASS signed 1.66.65 baseline and exact three-file round noise layout refinements")
