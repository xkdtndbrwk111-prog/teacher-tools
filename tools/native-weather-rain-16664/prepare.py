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
# Keep the source cloud and all other icon effects. Replace only the ordinary rain overlay.
once(" const wxIcons={};",(here/"rain.js").read_text(encoding="utf-8")+"\n const wxIcons={};")
once("    if(name==='drizzle'){\n     const q=o.fall.getContext('2d');q.clearRect(19,band,13,32-band);o.speed=.5;\n    }","    if(['drizzle','light_rain','heavy_rain'].includes(name))o.rainName=name;\n    if(name==='drizzle'||name==='light_rain'){const top=o.top.getContext('2d'),edge=top.getImageData(0,0,32,32);wxCleanCloudEdge(edge.data);top.putImageData(edge,0,0);}")
once("wxPaint(g,o,f);g.restore();","wxPaint(g,o,f,cv.dataset.rate===''||cv.dataset.rate==null?null:Number(cv.dataset.rate));g.restore();")
once(" function wxPaint(g,o,f){"," function wxPaint(g,o,f,rate=null){")
once("  // For rain/snow, keep the original motion and a completely stationary cloud.","  if(o.rainName){g.drawImage(o.top,0,0);wxRainParticles(g,o.rainName==='heavy_rain'?22:o.band,f,wxRainProfile(o.rainName,rate));return}\n  // For snow and sleet, keep the original motion and a completely stationary cloud.")
once(" const icon=(name,big)=>ICON[name]?", " const icon=(name,big,rate=null)=>ICON[name]?")
once('data-ic="${name}" width="34"', 'data-ic="${name}" data-rate="${Number.isFinite(rate)?rate:\'\'}" width="34"')
once("wind:w.current?.wind_speed_10m,night}","wind:w.current?.wind_speed_10m,rainRate:wxRainRate(w.current,d.source),night}")
once('data-ic="${ic}" data-want="hud"', 'data-ic="${ic}" data-rate="${Number.isFinite(s.cur.rainRate)?s.cur.rainRate:\'\'}" data-want="hud"')
once('${icon(ic,true)}<div><b class="wx-temp">','${icon(ic,true,s.cur.rainRate)}<div><b class="wx-temp">')
assert 'function wxStormRain' in s and 'wxRainParticles(g,o.rainName' in s
p.write_text(s,encoding="utf-8")
p=runtime/"update-ui.js";s=p.read_text(encoding="utf-8-sig")
from html import escape
pat=r'(<div id="ttRecentChanges" data-retention="3">)(.*?)(</div>)'
match=re.search(pat,s,re.S)
assert match
entries=re.findall(r'<h4>V(.*?)</h4><ul[^>]*>.*?</ul>',match.group(2),re.S)
assert entries==["1.66.63","1.66.62","1.66.60"]
previous=re.findall(r'<h4>V.*?</h4><ul[^>]*>.*?</ul>',match.group(2),re.S)
notes=["날씨 그림의 비 애니메이션을 항상 세 줄의 독립적인 빗방울로 통일","약한 비는 작고 느린 빗방울, 강한 비는 길고 빠르며 밀도 높은 빗방울","먹구름 아래 고정된 파란 픽셀 3개 정리 및 강수량에 따른 애니메이션 강도 적용"]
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
