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
for old,new in json.loads("[[\"// V1.26 Hoja: the pixel Hoja walks\",\"// Shared top HUD clearance. Bottom HUD does not reserve the top of the screen.\\nfunction ttTopHudBottom(){if(document.body.classList.contains('hud-bottom'))return 0;const h=document.querySelector('body>header');if(!h||h.hidden||!h.getClientRects().length)return 0;return Math.max(0,h.getBoundingClientRect().bottom)}\\nfunction ttHudSafeFeet(feet,height){const bottom=ttTopHudBottom();return bottom<=0||feet-height>=bottom+1}\\nfunction ttHudJumpFeet(feet,height){const bottom=ttTopHudBottom();return bottom<=0?feet:Math.max(feet,bottom+height+1)}\\n// V1.26 Hoja: the pixel Hoja walks\"],[\"const REACH=.34;\",\"const REACH=.34;\\n // Reserve actual opaque sprite height (including a small expression margin).\\n const HOJA_CLEARANCE=Math.max(0,...Object.entries(FR).filter(([g])=>!g.startsWith('NAHAN')).flatMap(([,frames])=>frames.map(f=>{const top=f.findIndex(row=>row.trim());return top<0?0:63-top})));\\n const hojaHudHeight=()=>HOJA_CLEARANCE*S;\"],[\"if(r.width<64*S*1.4||(!all&&r.top<innerHeight*REACH))return null;\",\"if(r.width<64*S*1.4||(!all&&r.top<innerHeight*REACH)||!ttHudSafeFeet(Math.round(r.top+2),hojaHudHeight()))return null;\"],[\"top:r.top,room,card:c};\\n   if(!best\",\"top:r.top,room,card:c};\\n   if(!ttHudSafeFeet(s.feet,hojaHudHeight()))return;\\n   if(!best\"],[\"st.feet=j.y0+(j.y1-j.y0)*t-Math.sin(Math.PI*t)*Math.max(40*S,Math.abs(j.y1-j.y0)*.4);\",\"st.feet=ttHudJumpFeet(j.y0+(j.y1-j.y0)*t-Math.sin(Math.PI*t)*Math.max(40*S,Math.abs(j.y1-j.y0)*.4),hojaHudHeight());\"],[\"if(t>=1){st.feet=j.y1;st.jump=null;\",\"if(t>=1){st.feet=ttHudJumpFeet(j.y1,hojaHudHeight());st.jump=null;\"],[\"if(r.top<28*scale||r.width<48*scale\",\"if(r.top<28*scale||!ttHudSafeFeet(r.top+2,31*scale)||r.width<48*scale\"],[\"face:st.face}));\\n }\\n function noiseRideSpeak\",\"face:st.face})).filter(p=>ttHudSafeFeet(p.y,28*Math.max(1,Math.round(innerHeight*(devicePixelRatio||1)/540))/(devicePixelRatio||1)));\\n }\\n function noiseRideSpeak\"],[\"if(!p||p.x1-p.x0<24*S)return false;\\n  const dir=\",\"if(!p||p.x1-p.x0<24*S||!ttHudSafeFeet(p.y,hojaHudHeight()))return false;\\n  const dir=\"],[\"<path d=\\\"M20 11a8 8 0 1 0-2 6M20 4v7h-7\\\"/>\",\"<path d=\\\"M3 12a9 9 0 0 1 9-9 9.75 9.75 0 0 1 6.74 2.74L21 8M21 3v5h-5\\\"/><path d=\\\"M21 12a9 9 0 0 1-9 9 9.75 9.75 0 0 1-6.74-2.74L3 16M8 16H3v5\\\"/>\"]]"):
    once(old,new)
for old,new in json.loads("[[\"title=\\\"교과시간 · 1분 일찍 준비\\\">교과</small>\",\"title=\\\"교과시간 · 1분 일찍 준비\\\" aria-label=\\\"교과시간\\\">교</small>\"],[\"#week .schedule td:has(>.tt-special-tag){position:relative;padding-inline:1.08em!important}\",\"#week .schedule td:has(>.tt-special-tag){position:relative;padding-inline:.76em!important}\"],[\"#week .schedule .tt-special-tag{background:var(--tt-badge-blue-bg);color:var(--tt-badge-blue-fg);border-radius:var(--tt-badge-radius);padding:var(--tt-badge-pad);font-weight:var(--tt-badge-weight);opacity:1}\",\"#week .schedule .tt-special-tag{background:var(--tt-badge-blue-bg);color:var(--tt-badge-blue-fg);border-radius:.24em;padding:0;box-sizing:border-box;width:1.4em;height:1.4em;display:grid;place-items:center;font-weight:var(--tt-badge-weight);opacity:1}\"]]"):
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
notes=["소음 측정기 상단 제목·상태 고정 행 및 기록 글자 확대","측정 시작·중지 및 상태 변화 시 게이지와 기록 위치 고정","참새 대기 애니메이션 속도 절반으로 조정","호자·참새의 상단 HUD 침범 방지","시간표 새로고침 아이콘을 대칭형 벡터로 개선","교과시간 태그를 교 한 글자 정사각형으로 축소"]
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
