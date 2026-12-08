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
assert m["version"]=="1.66.62"
archive=feed/m["file"]
assert digest(archive.read_bytes())==m["sha256"]=="da2552950548e7d22df2a15ca035c24e9bc0612208c67be80bad467130668143"
env=json.loads((feed/"latest.json").read_bytes())
raw=base64.b64decode(env["payload"],validate=True)
verify_signature(raw,base64.b64decode(env["signature"],validate=True))
signed=json.loads(raw);assert signed["version"]=="1.66.62"
package=tmp/"candidate";package.mkdir(parents=True)
with zipfile.ZipFile(archive) as z:
    assert z.testzip() is None and all(not Path(n).is_absolute() and ".." not in Path(n).parts for n in z.namelist())
    z.extractall(package)
version,files=read_package(package)
assert version=="1.66.62" and len(files)==33
assert {x["path"]:x["sha256"] for x in signed["files"]}=={n:digest(v) for n,v in files.items()}
runtime=package/"payload/local/TeacherToolsLocal"
for name in ["dashboard.html","release.json"]:
    p=runtime/name
    b=p.read_bytes();assert b"1.66.62" in b
    p.write_bytes(b.replace(b"1.66.62",b"1.66.63"))
p=runtime/"dashboard.html"
s=p.read_text(encoding="utf-8-sig")
def once(old,new):
    global s
    assert s.count(old)==1,old
    s=s.replace(old,new)
once('</style><script id="tt-noise-script">',(here/'refine.css').read_text(encoding='utf-8')+'</style><script id="tt-noise-script">')
once("if(e.target.closest?.('.spk-vol'))return;","if(e.target.closest?.('.spk-vol,.tt-noise-meter,#ttNoiseHandle'))return;")
# Yellow: one departure after 2 seconds of accumulated over-limit exposure; red retains immediate flock escape after 1.2 seconds.
once("s.quiet=band==='quiet'?s.quiet+dt:0;s.mid=band==='mid'?s.mid+dt:0;s.loud=band==='loud'?s.loud+dt:0;","s.quiet=band==='quiet'?s.quiet+dt:0;s.mid=band==='mid'?s.mid+dt:0;s.loud=band==='loud'?s.loud+dt:0;\n if(band==='mid'){s.over=(s.over||0)+dt;s.below=0}else if(band==='loud'){s.over=0;s.below=0}else{s.below=(s.below||0)+dt;if(s.below>=300)s.over=0}")
once("else if(s.mid>=1800&&count>0&&now-s.depart>=1800){action='one';s.depart=now;","else if(band==='mid'&&s.over>=2000&&count>0&&now-s.depart>=2000){action='one';s.depart=now;s.over=0;")
once("if(res.action==='all')queueFlee(present,t);","if(res.action==='all'){quietBand=false;feedGroup=null;queueFlee(present,t)}")
# Once the user adjusts the threshold, stale policy time must not carry across criteria.
once("modeConfig[selectedMode].limit=+threshold.value;updateLimit()","modeConfig[selectedMode].limit=+threshold.value;policy=ttNoiseState();updateLimit()")
assert "builtinSparrow.src='data:image/png;base64," in s and "function socialTick" in s
p.write_text(s,encoding="utf-8")
p=runtime/"update-ui.js";s=p.read_text(encoding="utf-8-sig")
from html import escape
pat=r'(<div id="ttRecentChanges" data-retention="3">)(.*?)(</div>)'
match=re.search(pat,s,re.S)
assert match
entries=re.findall(r'<h4>V(.*?)</h4><ul[^>]*>.*?</ul>',match.group(2),re.S)
assert entries==["1.66.62","1.66.60","1.66.59"]
previous=re.findall(r'<h4>V.*?</h4><ul[^>]*>.*?</ul>',match.group(2),re.S)
notes=["노란색은 2초 유예 후 2초마다 한 마리씩 이륙, 빨간색은 1.2초 후 전부 이륙","원형 소음 게이지 중앙에 현재·오늘 최대 기록 배치","소음 기준 드래그와 위젯 편집 길게 누르기 분리","프리셋 버튼을 공통 버튼 색상 설정과 연동"]
current='<h4>V1.66.63</h4><ul style="padding-inline-start:1.25em;line-height:1.8">'+''.join('<li>'+escape(n)+'</li>' for n in notes)+'</ul>'
s=s[:match.start(2)]+current+''.join(previous[:2])+s[match.end(2):]
p.write_text(s,encoding="utf-8")
m=json.loads((package/"manifest.json").read_bytes().decode("utf-8-sig"))
for x in m["files"]:
    data=(package/"payload"/x["path"]).read_bytes()
    x.update(sha256=digest(data),bytes=len(data))
(package/"manifest.json").write_text(json.dumps(m,ensure_ascii=False,indent=2),encoding="utf-8")
v1,newfiles=read_package(package)
assert v1=="1.66.63" and files.keys()==newfiles.keys()
assert {n for n in files if files[n]!=newfiles[n]}=={"local/TeacherToolsLocal/dashboard.html","local/TeacherToolsLocal/release.json","local/TeacherToolsLocal/update-ui.js"}
with zipfile.ZipFile(tmp/"HOJA-NativeOnly-1.66.63-TEST-ONLY.zip","w",zipfile.ZIP_DEFLATED) as z:
    for f in sorted(package.rglob("*")):
        if f.is_file():z.write(f,f.relative_to(package).as_posix())
print("PASS signed 1.66.62 baseline and exact three-file noise refinements")
