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
assert m["version"]=="1.66.66"
archive=feed/m["file"]
assert digest(archive.read_bytes())==m["sha256"]=="fa0ed533fb2e3052a8deec50254e3e31f0dfbe275abad2bf7ecb5ef0822b1863"
env=json.loads((feed/"latest.json").read_bytes())
raw=base64.b64decode(env["payload"],validate=True)
verify_signature(raw,base64.b64decode(env["signature"],validate=True))
signed=json.loads(raw);assert signed["version"]=="1.66.66"
package=tmp/"candidate";package.mkdir(parents=True)
with zipfile.ZipFile(archive) as z:
    assert z.testzip() is None and all(not Path(n).is_absolute() and ".." not in Path(n).parts for n in z.namelist())
    z.extractall(package)
version,files=read_package(package)
assert version=="1.66.66" and len(files)==33
assert {x["path"]:x["sha256"] for x in signed["files"]}=={n:digest(v) for n,v in files.items()}
runtime=package/"payload/local/TeacherToolsLocal"
for name in ["dashboard.html","release.json"]:
    p=runtime/name
    b=p.read_bytes();assert b"1.66.66" in b
    p.write_bytes(b.replace(b"1.66.66",b"1.66.67"))
p=runtime/"dashboard.html"
s=p.read_text(encoding="utf-8-sig")
def once(old,new):
    global s
    assert s.count(old)==1,old
    s=s.replace(old,new)

for old,new in json.loads("[[\"<div class=\\\"tt-week-links\\\" hidden><a hidden id=\\\"ttWeekNeis\\\" target=\\\"_blank\\\" rel=\\\"noopener noreferrer\\\" title=\\\"주간학습 양식 사본 만들기\\\">나이스</a><a hidden id=\\\"ttWeekSheet\\\" target=\\\"_blank\\\" rel=\\\"noopener noreferrer\\\" title=\\\"연결된 구글 시트 열기\\\">구글시트</a></div>\",\"<div class=\\\"tt-week-refresh-slot\\\"><button type=\\\"button\\\" id=\\\"ttWeekRefresh\\\" class=\\\"tt-week-refresh\\\" title=\\\"시간표 새로고침\\\" aria-label=\\\"시간표 새로고침\\\" disabled style=\\\"visibility:hidden\\\"><svg viewBox=\\\"0 0 24 24\\\" fill=\\\"none\\\" stroke=\\\"currentColor\\\" stroke-width=\\\"1.8\\\" stroke-linecap=\\\"round\\\" stroke-linejoin=\\\"round\\\" aria-hidden=\\\"true\\\"><path d=\\\"M20 11a8 8 0 1 0-2 6M20 4v7h-7\\\"/></svg></button></div>\"],[\"<script id=\\\"tt-week-links-script\\\">\\n(()=>{const neis=document.getElementById('ttWeekNeis'),sheet=document.getElementById('ttWeekSheet');if(!neis||!sheet)return;\\nlet loaded=false;const valid=id=>typeof id==='string'&&/^[A-Za-z0-9_-]{20,80}$/.test(id);\\nconst url=(id,action)=>'https://docs.google.com/spreadsheets/d/'+id+'/'+action;\\nfetch('/api/school',{cache:'no-store'}).then(r=>{if(!r.ok)throw Error('school');return r.json()}).then(d=>{if(valid(d.template))neis.href=url(d.template,'copy');if(valid(d.school?.sheet))sheet.href=url(d.school.sheet,'edit');const connected=valid(d.school?.sheet);neis.hidden=!d.school||connected;sheet.hidden=!d.school||!connected;neis.parentElement.hidden=!d.school;loaded=true}).catch(()=>{});\\nfor(const a of [neis,sheet]){a.tabIndex=0;a.addEventListener('click',e=>{e.stopPropagation();if(a.hasAttribute('href'))return;e.preventDefault();alert(!loaded?'시간표 연결 정보를 읽지 못했습니다. 호자보드를 다시 실행해 주세요.':a===sheet?'설정 → 학교·학급에서 주간학습 구글 시트를 먼저 연결해 주세요.':'주간학습 양식 링크를 찾지 못했습니다.');});a.addEventListener('keydown',e=>{if(e.key==='Enter'&&!a.hasAttribute('href')){e.preventDefault();a.click()}})}\\nconst name=document.getElementById('weekName'),title=document.getElementById('weekTitle');if(name&&title){const sync=()=>{title.title=name.textContent};new MutationObserver(sync).observe(name,{childList:true,characterData:true,subtree:true});sync()}\\n})();</script>\",\"<script id=\\\"tt-week-links-script\\\">\\n(()=>{\\nconst button=document.getElementById('ttWeekRefresh'),name=document.getElementById('weekName'),title=document.getElementById('weekTitle');\\nif(!button)return;\\nlet sheetMode=false,refreshing=false,sourceSequence=0;\\nfunction syncButton(){button.style.visibility=sheetMode?'visible':'hidden';button.disabled=!sheetMode||refreshing}\\nasync function syncSource(){const seq=++sourceSequence;try{const r=await fetch('/api/school',{cache:'no-store'});if(!r.ok)throw Error('school');const d=await r.json();if(seq!==sourceSequence)return;sheetMode=typeof d.school?.sheet==='string'&&/^[A-Za-z0-9_-]{20,80}$/.test(d.school.sheet)}catch{if(seq!==sourceSequence)return;sheetMode=false}syncButton()}\\nbutton.addEventListener('click',async e=>{e.stopPropagation();if(!sheetMode||refreshing||document.body.classList.contains('layout-editing'))return;refreshing=true;syncButton();const svg=button.querySelector('svg');let animation=null;try{if(!matchMedia('(prefers-reduced-motion: reduce)').matches)animation=svg.animate([{transform:'rotate(0deg)'},{transform:'rotate(360deg)'}],{duration:600,easing:'ease-in-out'});await Promise.all([loadData('week'),animation?.finished.catch(()=>{})]);}finally{refreshing=false;syncButton()}});\\nif(name&&title){const sync=()=>{title.title=name.textContent};new MutationObserver(sync).observe(name,{childList:true,characterData:true,subtree:true});sync()}\\ndocument.getElementById('settings')?.addEventListener('close',syncSource);syncSource();\\n})();</script>\"],[\"async function loadData(){weekAlertConfirmed=false;\",\"async function loadData(only=null){weekAlertConfirmed=false;\"],[\"['events','/api/events?date='+local]];function apply\",\"['events','/api/events?date='+local]];if(only==='week')jobs=jobs.filter(([name])=>name==='week');function apply\"],[\"b.textContent=modeConfig[k].name;b.title=modeConfig[k].name;b.dataset.tone=tones[i];\",\"const label=document.createElement('span');label.className='tt-noise-preset-label';label.textContent=modeConfig[k].name;b.replaceChildren(label);b.insertAdjacentHTML('beforeend',ttNoisePresetIcon(i+1));b.title=modeConfig[k].name;b.setAttribute('aria-label',modeConfig[k].name);b.dataset.tone=tones[i];\"],[\"function ttNoiseRoundGeometry(width,top,bottom,boxes,stackWidth,stackHeight){\",\"function ttNoisePresetIcon(rank){const n=Math.max(1,Math.min(5,rank));return '<svg class=\\\"tt-noise-preset-icon\\\" viewBox=\\\"0 0 36 24\\\" fill=\\\"none\\\" stroke=\\\"currentColor\\\" stroke-width=\\\"1.8\\\" stroke-linecap=\\\"round\\\" stroke-linejoin=\\\"round\\\" aria-hidden=\\\"true\\\"><path d=\\\"M2 9v6h5l9 5V4L7 9H2Zm5 6 2 5h3l-2-4\\\"/>'+Array.from({length:n},(_,i)=>{const x=19+i*3.6,y=3+i*1.2;return '<path d=\\\"M'+x+' '+(12-y)+' Q'+(x+2.3)+' 12 '+x+' '+(12+y)+'\\\"/>'}).join('')+'</svg>'}\\nfunction ttNoiseRoundGeometry(width,top,bottom,boxes,stackWidth,stackHeight){\"]]"):
    once(old,new)
once('</style><script id="tt-noise-script">',(here/'noise.css').read_text(encoding='utf-8')+'</style><script id="tt-noise-script">')
once('</style><script id="tt-week-links-script">',(here/'week.css').read_text(encoding='utf-8')+'</style><script id="tt-week-links-script">')
for old,new in json.loads("[[\"let roundFitQueued=false;\",\"let roundFitQueued=false;\\nconst presetMeasure=document.createElement('canvas').getContext('2d');\\nfunction fitNoisePresets(){\\n if(card.hidden||!modes.clientWidth||!modes.children.length)return;\\n const buttons=[...modes.children],gap=parseFloat(getComputedStyle(modes).columnGap)||3,available=(modes.clientWidth-gap*(buttons.length-1))/buttons.length;\\n let needed=0;\\n for(const b of buttons){const cs=getComputedStyle(b);presetMeasure.font=cs.fontWeight+' '+cs.fontSize+' '+cs.fontFamily;needed=Math.max(needed,presetMeasure.measureText(b.title).width+8+2*parseFloat(cs.borderLeftWidth||0))}\\n const small=card.dataset.shape==='round'?card.clientHeight<190:card.clientHeight<100;\\n card.dataset.presetIcons=small||needed>available?'1':'0';\\n}\\nnew MutationObserver(()=>queueRoundNoise()).observe(modes,{childList:true,subtree:true});\\n\"],[\"roundFitQueued=false;\\n if(card.hidden||card.dataset.shape!=='round'\",\"roundFitQueued=false;\\n fitNoisePresets();\\n if(card.hidden||card.dataset.shape!=='round'\"]]"):
    once(old,new)
assert 'id="ttNoiseCurrent"' in s and 'id="ttNoiseBest"' in s and 'class="tt-noise-title"' in s
p.write_text(s,encoding="utf-8")
p=runtime/"update-ui.js";s=p.read_text(encoding="utf-8-sig")
from html import escape
pat=r'(<div id="ttRecentChanges" data-retention="3">)(.*?)(</div>)'
match=re.search(pat,s,re.S)
assert match
entries=re.findall(r'<h4>V(.*?)</h4><ul[^>]*>.*?</ul>',match.group(2),re.S)
assert entries==["1.66.66","1.66.65","1.66.64"]
previous=re.findall(r'<h4>V.*?</h4><ul[^>]*>.*?</ul>',match.group(2),re.S)
notes=["소음 측정기 제목·상태·프리셋 가독성 개선 및 작은 크기 벡터 표시","시간표 상단 새로고침 버튼 및 회전 애니메이션 추가"]
current='<h4>V1.66.67</h4><ul style="padding-inline-start:1.25em;line-height:1.8">'+''.join('<li>'+escape(n)+'</li>' for n in notes)+'</ul>'
s=s[:match.start(2)]+current+''.join(previous[:2])+s[match.end(2):]
p.write_text(s,encoding="utf-8")
m=json.loads((package/"manifest.json").read_bytes().decode("utf-8-sig"))
for x in m["files"]:
    data=(package/"payload"/x["path"]).read_bytes()
    x.update(sha256=digest(data),bytes=len(data))
(package/"manifest.json").write_text(json.dumps(m,ensure_ascii=False,indent=2),encoding="utf-8")
v1,newfiles=read_package(package)
assert v1=="1.66.67" and files.keys()==newfiles.keys()
assert {n for n in files if files[n]!=newfiles[n]}=={"local/TeacherToolsLocal/dashboard.html","local/TeacherToolsLocal/release.json","local/TeacherToolsLocal/update-ui.js"}
with zipfile.ZipFile(tmp/"HOJA-NativeOnly-1.66.67-TEST-ONLY.zip","w",zipfile.ZIP_DEFLATED) as z:
    for f in sorted(package.rglob("*")):
        if f.is_file():z.write(f,f.relative_to(package).as_posix())
print("PASS signed 1.66.66 baseline and exact three-file noise and timetable refinements")
