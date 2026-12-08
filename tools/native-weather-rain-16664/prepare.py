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
assert m["version"]=="1.66.63"
archive=feed/m["file"]
assert digest(archive.read_bytes())==m["sha256"]=="128a051784cec68199d2e385fd7070efee891c68d5330e68904b553e79a59564"
env=json.loads((feed/"latest.json").read_bytes())
raw=base64.b64decode(env["payload"],validate=True)
verify_signature(raw,base64.b64decode(env["signature"],validate=True))
signed=json.loads(raw);assert signed["version"]=="1.66.63"
package=tmp/"candidate";package.mkdir(parents=True)
with zipfile.ZipFile(archive) as z:
    assert z.testzip() is None and all(not Path(n).is_absolute() and ".." not in Path(n).parts for n in z.namelist())
    z.extractall(package)
version,files=read_package(package)
assert version=="1.66.63" and len(files)==33
assert {x["path"]:x["sha256"] for x in signed["files"]}=={n:digest(v) for n,v in files.items()}
runtime=package/"payload/local/TeacherToolsLocal"
for name in ["dashboard.html","release.json"]:
    p=runtime/name
    b=p.read_bytes();assert b"1.66.63" in b
    p.write_bytes(b.replace(b"1.66.63",b"1.66.64"))
p=runtime/"dashboard.html"
s=p.read_text(encoding="utf-8-sig")
def once(old,new):
    global s
    assert s.count(old)==1,old
    s=s.replace(old,new)
# Retain original rain scrolling with centered 1/2/3 streaks; repair only the pixels and speed.
once(" const wxIcons={};",(here/"rain.js").read_text(encoding="utf-8")+"\n const wxIcons={};")
once("    if(o.kind==='thunder'){\n    // The old code cut", "    wxRepairRainArt(o,name);\n    if(o.kind==='thunder'){\n    // The old code cut")
once("g.drawImage(o.fall,0,s-h);g.restore();","g.drawImage(o.fall,0,s-h);g.restore();if(o.speed===2.4)g.drawImage(o.top,0,0);")
assert 'q.clearRect(19,band,13,32-band);o.speed=.5' in s
assert 'g.drawImage(o.fall,0,s);g.drawImage(o.fall,0,s-h)' in s
assert 'wxRainParticles' not in s

# A normal click on the track changes volume immediately; preserve pointer drag and mute.
once("vol.addEventListener('pointerdown',e=>{e.stopPropagation();if(e.target===mute)return;drag={id:e.pointerId,x:e.clientX,y:e.clientY,moved:false};vol.setPointerCapture(e.pointerId)});","vol.addEventListener('pointerdown',e=>{e.stopPropagation();if(e.button!==0||!e.isPrimary||e.target===mute||!ok||level===null||document.body.classList.contains('layout-editing'))return;drag={id:e.pointerId,x:e.clientX,y:e.clientY,moved:false};vol.setPointerCapture(e.pointerId);if(track.contains(e.target)){level=at(e);muted=false;draw();send({level,muted:false})}});")
once("vol.addEventListener('pointercancel',end);","vol.addEventListener('pointercancel',end);vol.addEventListener('lostpointercapture',end);")
once("// the upper half is a volume bar that changes only while a finger is held down and slid, so a stray tap\n// never makes the sound jump.","// the upper half changes volume on a track press or a drag.")

# Preserve the theme's shared status palette, not a single uniform button fill.
once('main.grid>.tt-noise-card #ttNoisePresets button{background:var(--control);color:var(--tt-ink-control-fill,var(--control-text));border-color:transparent;cursor:pointer}','main.grid>.tt-noise-card #ttNoisePresets button{background:var(--pb,var(--control));color:var(--pf,var(--tt-ink-control-fill,var(--control-text)));border-color:transparent;cursor:pointer}')
once('main.grid>.tt-noise-card #ttNoisePresets button[aria-pressed="true"]{background:var(--accent);color:var(--tt-ink-accent-fill,var(--control-text));border-color:currentColor;font-weight:800}','main.grid>.tt-noise-card #ttNoisePresets button[aria-pressed="true"]{background:var(--pb,var(--control));color:var(--pf,var(--tt-ink-control-fill,var(--control-text)));border-color:currentColor;font-weight:800}')
once('main.grid>.tt-noise-card[data-shape="round"] #ttNoiseCurrent{font-size:1.2em;color:var(--text-primary)}','main.grid>.tt-noise-card[data-shape="round"] #ttNoiseRecords span:first-child{flex-direction:column;gap:1px}main.grid>.tt-noise-card[data-shape="round"] #ttNoiseCurrent{font-size:2.6em;line-height:1;font-weight:800;color:var(--text-primary)}main.grid>.tt-noise-card[data-shape="bar"] #ttNoiseCurrent{font-size:1.6em;line-height:1;font-weight:800}main.grid>.tt-noise-card #ttNoisePresets button[data-tone="red"]{--pb:var(--tt-badge-red-bg);--pf:var(--tt-badge-red-fg)}')

p.write_text(s,encoding="utf-8")
p=runtime/"update-ui.js";s=p.read_text(encoding="utf-8-sig")
from html import escape
pat=r'(<div id="ttRecentChanges" data-retention="3">)(.*?)(</div>)'
match=re.search(pat,s,re.S)
assert match
entries=re.findall(r'<h4>V(.*?)</h4><ul[^>]*>.*?</ul>',match.group(2),re.S)
assert entries==["1.66.63","1.66.62","1.66.60"]
previous=re.findall(r'<h4>V.*?</h4><ul[^>]*>.*?</ul>',match.group(2),re.S)
notes=["기존 비 픽셀 에셋을 중앙 정렬된 1·2·3줄로 구성","구름 아랫면의 파란 픽셀 세 개 제거 및 먹구름 하단 윤곽선 1픽셀로 정리","빗방울 상단 윤곽선 보완 및 낙하 속도 0.6·1.2·2.4배 적용","소음 측정기 현재 기록 숫자 확대 및 최대 기록 크기 유지","소음 수준별 공통 색상 복원, 선택 프리셋 윤곽선 표시","스피커 음량 막대를 클릭하거나 드래그하여 즉시 조절"]
current='<h4>V1.66.64</h4><ul style="padding-inline-start:1.25em;line-height:1.8">'+''.join('<li>'+escape(n)+'</li>' for n in notes)+'</ul>'
s=s[:match.start(2)]+current+''.join(previous[:2])+s[match.end(2):]
p.write_text(s,encoding="utf-8")
m=json.loads((package/"manifest.json").read_bytes().decode("utf-8-sig"))
for x in m["files"]:
    data=(package/"payload"/x["path"]).read_bytes()
    x.update(sha256=digest(data),bytes=len(data))
(package/"manifest.json").write_text(json.dumps(m,ensure_ascii=False,indent=2),encoding="utf-8")
v1,newfiles=read_package(package)
assert v1=="1.66.64" and files.keys()==newfiles.keys()
assert {n for n in files if files[n]!=newfiles[n]}=={"local/TeacherToolsLocal/dashboard.html","local/TeacherToolsLocal/release.json","local/TeacherToolsLocal/update-ui.js"}
with zipfile.ZipFile(tmp/"HOJA-NativeOnly-1.66.64-TEST-ONLY.zip","w",zipfile.ZIP_DEFLATED) as z:
    for f in sorted(package.rglob("*")):
        if f.is_file():z.write(f,f.relative_to(package).as_posix())
print("PASS signed 1.66.63 baseline and exact three-file weather icon refinements")
