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
assert m["version"]=="1.66.67"
archive=feed/m["file"]
assert digest(archive.read_bytes())==m["sha256"]=="94bb841191960632797c89490c4c6298ec93abfdd6806264bd654358f902e2a4"
env=json.loads((feed/"latest.json").read_bytes())
raw=base64.b64decode(env["payload"],validate=True)
verify_signature(raw,base64.b64decode(env["signature"],validate=True))
signed=json.loads(raw);assert signed["version"]=="1.66.67"
package=tmp/"candidate";package.mkdir(parents=True)
with zipfile.ZipFile(archive) as z:
    assert z.testzip() is None and all(not Path(n).is_absolute() and ".." not in Path(n).parts for n in z.namelist())
    z.extractall(package)
version,files=read_package(package)
assert version=="1.66.67" and len(files)==33
assert {x["path"]:x["sha256"] for x in signed["files"]}=={n:digest(v) for n,v in files.items()}
runtime=package/"payload/local/TeacherToolsLocal"
for name in ["dashboard.html","release.json"]:
    p=runtime/name
    b=p.read_bytes();assert b"1.66.67" in b
    p.write_bytes(b.replace(b"1.66.67",b"1.66.68"))
p=runtime/"dashboard.html"
s=p.read_text(encoding="utf-8-sig")
def once(old,new):
    global s
    assert s.count(old)==1,old
    s=s.replace(old,new)

for old,new in json.loads("[[\"</small></h2><div class=\\\"tt-noise-meter\\\"\",\"</small></h2><div class=\\\"tt-noise-stage\\\"><div class=\\\"tt-noise-meter\\\"\"],[\"</strong></span></div></div><div id=\\\"ttNoisePresets\\\"\",\"</strong></span></div></div></div><div id=\\\"ttNoisePresets\\\"\"],[\"const roundRow=card.querySelector('.tt-noise-row'),roundTitle=card.querySelector('.tt-noise-title'),roundState=q('ttNoiseState');\",\"\"],[\"function fitRoundNoise(){\\n roundFitQueued=false;\\n fitNoisePresets();\\n if(card.hidden||card.dataset.shape!=='round'||!card.clientWidth||!roundRow.offsetWidth)return;\\n const padding=parseFloat(getComputedStyle(card).paddingTop)||5, gap=5;\\n const boxes=[roundTitle,roundState,settings].filter(el=>el.offsetWidth&&el.offsetHeight).map(el=>({left:el.offsetLeft,right:el.offsetLeft+el.offsetWidth,bottom:el.offsetTop+el.offsetHeight}));\\n const g=ttNoiseRoundGeometry(card.clientWidth,padding,modes.offsetTop-gap,boxes,roundRow.offsetWidth,roundRow.offsetHeight);\\n card.style.setProperty('--tt-noise-diameter',g.diameter+'px');card.style.setProperty('--tt-noise-top',g.top+'px');card.style.setProperty('--tt-noise-center',g.center+'px');card.style.setProperty('--tt-noise-record-scale',String(g.scale));\\n}\\nfunction queueRoundNoise(){if(!roundFitQueued){roundFitQueued=true;requestAnimationFrame(fitRoundNoise)}}\\nconst roundContentObserver=new ResizeObserver(queueRoundNoise);\\nfor(const el of [roundRow,roundTitle,roundState,settings,modes])roundContentObserver.observe(el);\\ndocument.fonts?.ready.then(queueRoundNoise);\\n\",\"function fitRoundNoise(){roundFitQueued=false;fitNoisePresets()}\\nfunction queueRoundNoise(){if(!roundFitQueued){roundFitQueued=true;requestAnimationFrame(fitRoundNoise)}}\\ndocument.fonts?.ready.then(queueRoundNoise);\\n\"],[\"q('ttNoiseCurrent').textContent=now+'초';q('ttNoiseBest').textContent=best+'초'\",\"const current=q('ttNoiseCurrent'),maximum=q('ttNoiseBest');current.textContent=now+'초';maximum.textContent=best+'초';current.dataset.digits=String(Math.min(6,String(now).length));maximum.dataset.digits=String(Math.min(6,String(best).length))\"]]"):
    once(old,new)
once('</style><script id="tt-noise-script">',(here/'fixed.css').read_text(encoding='utf-8')+'</style><script id="tt-noise-script">')
for old,new in json.loads("[[\"const [row,seq]=A[key],frame=seq[Math.floor((Math.max(0,age)+(key==='idle'?b.phase:0))/100)%seq.length]\",\"const [row,seq]=A[key],frame=seq[ttNoiseBirdFrame(key,age,b.phase,seq.length)]\"],[\"function ttNoisePresetIcon(rank){\",\"function ttNoiseBirdFrame(key,age,phase,length){const ms=['idle','idle2','idle3'].includes(key)?200:100;return Math.floor((Math.max(0,age)+(key==='idle'?phase:0))/ms)%length}\\nfunction ttNoisePresetIcon(rank){\"]]"):
    once(old,new)
assert 'id="ttNoiseCurrent"' in s and 'id="ttNoiseBest"' in s and 'class="tt-noise-title"' in s
p.write_text(s,encoding="utf-8")
p=runtime/"update-ui.js";s=p.read_text(encoding="utf-8-sig")
from html import escape
pat=r'(<div id="ttRecentChanges" data-retention="3">)(.*?)(</div>)'
match=re.search(pat,s,re.S)
assert match
entries=re.findall(r'<h4>V(.*?)</h4><ul[^>]*>.*?</ul>',match.group(2),re.S)
assert entries==["1.66.67","1.66.66","1.66.65"]
previous=re.findall(r'<h4>V.*?</h4><ul[^>]*>.*?</ul>',match.group(2),re.S)
notes=["소음 측정기 상단 제목·상태 고정 행 및 기록 글자 확대","측정 시작·중지 및 상태 변화 시 게이지와 기록 위치 고정","참새 대기 애니메이션 속도 절반으로 조정"]
current='<h4>V1.66.68</h4><ul style="padding-inline-start:1.25em;line-height:1.8">'+''.join('<li>'+escape(n)+'</li>' for n in notes)+'</ul>'
s=s[:match.start(2)]+current+''.join(previous[:2])+s[match.end(2):]
p.write_text(s,encoding="utf-8")
m=json.loads((package/"manifest.json").read_bytes().decode("utf-8-sig"))
for x in m["files"]:
    data=(package/"payload"/x["path"]).read_bytes()
    x.update(sha256=digest(data),bytes=len(data))
(package/"manifest.json").write_text(json.dumps(m,ensure_ascii=False,indent=2),encoding="utf-8")
v1,newfiles=read_package(package)
assert v1=="1.66.68" and files.keys()==newfiles.keys()
assert {n for n in files if files[n]!=newfiles[n]}=={"local/TeacherToolsLocal/dashboard.html","local/TeacherToolsLocal/release.json","local/TeacherToolsLocal/update-ui.js"}
with zipfile.ZipFile(tmp/"HOJA-NativeOnly-1.66.68-TEST-ONLY.zip","w",zipfile.ZIP_DEFLATED) as z:
    for f in sorted(package.rglob("*")):
        if f.is_file():z.write(f,f.relative_to(package).as_posix())
print("PASS signed 1.66.67 baseline and exact three-file fixed noise layout")
