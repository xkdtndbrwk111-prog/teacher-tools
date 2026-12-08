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
assert m["version"]=="1.66.64"
archive=feed/m["file"]
assert digest(archive.read_bytes())==m["sha256"]=="144386cd12a3e970bc7e909b4932e53cec5104eb94a0acbdc53a6a75d4fc76e3"
env=json.loads((feed/"latest.json").read_bytes())
raw=base64.b64decode(env["payload"],validate=True)
verify_signature(raw,base64.b64decode(env["signature"],validate=True))
signed=json.loads(raw);assert signed["version"]=="1.66.64"
package=tmp/"candidate";package.mkdir(parents=True)
with zipfile.ZipFile(archive) as z:
    assert z.testzip() is None and all(not Path(n).is_absolute() and ".." not in Path(n).parts for n in z.namelist())
    z.extractall(package)
version,files=read_package(package)
assert version=="1.66.64" and len(files)==33
assert {x["path"]:x["sha256"] for x in signed["files"]}=={n:digest(v) for n,v in files.items()}
runtime=package/"payload/local/TeacherToolsLocal"
for name in ["dashboard.html","release.json"]:
    p=runtime/name
    b=p.read_bytes();assert b"1.66.64" in b
    p.write_bytes(b.replace(b"1.66.64",b"1.66.65"))
p=runtime/"dashboard.html"
s=p.read_text(encoding="utf-8-sig")
def once(old,new):
    global s
    assert s.count(old)==1,old
    s=s.replace(old,new)
once('</style><script id="tt-noise-script">',(here/'bar.css').read_text(encoding='utf-8')+'</style><script id="tt-noise-script">')
# Use the same shared SVG registry and title normalization as other widgets.
once("   volume:'<path", "   megaphone:'<path d=\"M3 9v6h5l11 5V4L8 9H3Z\"/><path d=\"m7 15 2 5h3l-2-4M22 9v6\"/>',\n   volume:'<path")
once("photos:'image',house:'home'};","photos:'image',house:'home',noise:'megaphone'};")
# The bar's h2 uses display:contents, so keep the icon inside the actual title span.
old="const heading=card.querySelector(':scope > h2, :scope > .row > h2');"
assert s.count(old)==2
s=s.replace(old,"const heading=card.querySelector(':scope > h2 > .tt-noise-title')||card.querySelector(':scope > h2, :scope > .row > h2');")

# 1.66.65: complete shared SVG coverage, including dynamic checklist and QR widgets.
for old,new in json.loads("[[\"   volume:'<path\",\"   calendarClock:'<rect x=\\\"3\\\" y=\\\"5\\\" width=\\\"18\\\" height=\\\"16\\\" rx=\\\"2\\\"/><path d=\\\"M7 3v4M17 3v4M3 10h18M12 13v3l2 1\\\"/><circle cx=\\\"12\\\" cy=\\\"16\\\" r=\\\"4\\\"/>',\\n   grapes:'<path d=\\\"M12 6c0-3 3-4 6-4-1 3-3 5-6 5M12 6 9 3\\\"/><circle cx=\\\"9\\\" cy=\\\"9\\\" r=\\\"3\\\"/><circle cx=\\\"15\\\" cy=\\\"9\\\" r=\\\"3\\\"/><circle cx=\\\"6\\\" cy=\\\"14\\\" r=\\\"3\\\"/><circle cx=\\\"12\\\" cy=\\\"14\\\" r=\\\"3\\\"/><circle cx=\\\"18\\\" cy=\\\"14\\\" r=\\\"3\\\"/><circle cx=\\\"9\\\" cy=\\\"19\\\" r=\\\"3\\\"/><circle cx=\\\"15\\\" cy=\\\"19\\\" r=\\\"3\\\"/>',\\n   qrCode:'<rect x=\\\"3\\\" y=\\\"3\\\" width=\\\"6\\\" height=\\\"6\\\" rx=\\\".5\\\"/><rect x=\\\"15\\\" y=\\\"3\\\" width=\\\"6\\\" height=\\\"6\\\" rx=\\\".5\\\"/><rect x=\\\"3\\\" y=\\\"15\\\" width=\\\"6\\\" height=\\\"6\\\" rx=\\\".5\\\"/><path d=\\\"M6 6h.01M18 6h.01M6 18h.01M12 3v6M3 12h6M12 12h3v3h3v-3h3M12 18v3h3M18 18h3v3\\\"/>',\\n   listCheck:'<rect x=\\\"4\\\" y=\\\"3\\\" width=\\\"16\\\" height=\\\"18\\\" rx=\\\"2\\\"/><path d=\\\"m7 8 1.5 1.5L11 7M13 9h4m-10 6 1.5 1.5L11 14M13 16h4\\\"/>',\\n   volume:'<path\"],[\"photos:'image',house:'home',noise:'megaphone'};\",\"photos:'image',house:'home',noise:'megaphone',timer:'timer',dday:'calendarClock',podo:'grapes',checklist:'listCheck',qr:'qrCode'};\"],[\"weather:'🌤',photos:'🖼'};\",\"weather:'🌤',photos:'🖼',dday:'📅',qr:'▦',checklist:'✅'};\"],[\" const layoutIcons={...cardIcons};\",\" const layoutIcons={...cardIcons};\\n const widgetKind=id=>id?.startsWith('memo-')?'memo':id?.startsWith('draw-')?'paint':id?.startsWith('qr-')?'qr':id?.startsWith('checklist-')?'checklist':id;\\n const widgetIcon=id=>layoutIcons[widgetKind(id)]||(widgetKind(id)==='paint'?'palette':null);\"],[\"const kind=id.startsWith('memo-')?'memo':id.startsWith('draw-')?'paint':id;\",\"const kind=widgetKind(id);\"],[\"if(heading)putIcon(heading,name,[cardGlyphs[kind]||'🎨']);\",\"if(heading)putIcon(heading,name,[kind==='paint'?'🎨':cardGlyphs[kind]]);\"],[\"const name=layoutIcons[id];if(name){\",\"const name=widgetIcon(id);if(name){\"],[\"const name=button.hasAttribute('data-add-memo')?'memo':button.hasAttribute('data-add-draw')?'palette':layoutIcons[id];\",\"const name=button.hasAttribute('data-add-memo')?'memo':button.hasAttribute('data-add-draw')?'palette':button.hasAttribute('data-add-qr-extra')?'qrCode':button.hasAttribute('data-add-checklist-extra')?'listCheck':widgetIcon(id);\"],[\"removePrefix(button,[id?cardGlyphs[id]:button.hasAttribute('data-add-memo')?'📝':'🎨']);\",\"removePrefix(button,[id?cardGlyphs[id]:button.hasAttribute('data-add-memo')?'📝':button.hasAttribute('data-add-draw')?'🎨':'＋']);\"],[\"const kind=id.startsWith('memo-')?'memo':id.startsWith('draw-')?'palette':layoutIcons[id];\",\"const kind=widgetIcon(id);\"],[\" window.ttNormalizeDashboardIcons=normalizeAll;\",\" window.ttNormalizeDashboardIcons=normalizeAll;\\n // Keep frequently refreshed text labels safe, with exactly one decorative SVG.\\n window.ttSetWidgetLabel=(element,name,value)=>{if(!element)return;if(element.textContent!==value)element.textContent=value;putIcon(element,name)};\"],[\"tw.querySelector('.tt-tw-head span').textContent=isTimer?'타이머':'스톱워치';\",\"window.ttSetWidgetLabel(tw.querySelector('.tt-tw-head span'),'timer',isTimer?'타이머':'스톱워치');\"],[\"name.textContent=l.title;name.title=l.title;\",\"window.ttSetWidgetLabel(name,'listCheck',l.title);name.title=l.title;\"],[\"label.textContent=new URL(href).hostname;qrCard.setAttribute\",\"window.ttSetWidgetLabel(label,'qrCode',new URL(href).hostname);qrCard.setAttribute\"],[\"label.textContent='QR 링크를 등록해 주세요';qrCard.setAttribute\",\"window.ttSetWidgetLabel(label,'qrCode','QR 링크를 등록해 주세요');qrCard.setAttribute\"],[\"label.textContent=item.title||'QR 링크';label.title=item.title||'QR 링크';\",\"window.ttSetWidgetLabel(label,'qrCode',item.title||'QR 링크');label.title=item.title||'QR 링크';\"],[\"l.append(c,title);priorWidgets.append(l)\",\"l.append(c,title);l.insertAdjacentHTML('afterbegin',window.ttIcon(item.kind==='check'?'listCheck':'qrCode'));priorWidgets.append(l)\"],[\"b.textContent=label;b.onclick=()=>{settings.close();fn()};multiActions.append(b)\",\"window.ttSetWidgetLabel(b,label.includes('QR')?'qrCode':'listCheck',label.replace(/^＋\\\\s*/,''));b.onclick=()=>{settings.close();fn()};multiActions.append(b)\"],[\".tools button .tt-icon,.card h2 .tt-icon{margin-right:7px}\",\".tools button .tt-icon,.card h2 .tt-icon{margin-right:7px}\\n.tt-tw-head>span>.tt-icon,.tt-check-title>.tt-icon,.tt-multi-add button>.tt-icon{margin-right:6px}\\n#ttDashQrLabel>.tt-icon,.tt-qr-extra-label>.tt-icon{margin-right:3px;width:1em;height:1em}\"]]"):
    once(old,new)
old="const heading=card.querySelector(':scope > h2 > .tt-noise-title')||card.querySelector(':scope > h2, :scope > .row > h2');"
new="const heading=card.querySelector(':scope > h2 > .tt-noise-title')||card.querySelector(':scope > .tt-tw-head > span, :scope > .podo-sheet > .podo-head > h2, :scope > .tt-dash-head > h2, :scope > h2, :scope > .row > h2');"
assert s.count(old)==2
s=s.replace(old,new)
# All built-in widget IDs must have a shared SVG mapping.
registry=re.search(r'const cardIcons=\{([^}]+)\};',s).group(1)
widget_ids=re.findall(r"(\w+):\{name:",re.search(r'const WIDGETS=\{(.*?)\};',s,re.S).group(1))
assert len(widget_ids)==14 and all(re.search(r'\b'+id+r':',registry) for id in widget_ids)

# Normalize edit-mode movement across every widget, including management-button cards.
for old,new in json.loads("[[\"@keyframes widget-wiggle{from{rotate:-.18deg}to{rotate:.18deg}}\",\"@keyframes widget-wiggle{from{rotate:calc(-1 * var(--tt-wiggle-angle,.18deg))}to{rotate:var(--tt-wiggle-angle,.18deg)}}\"],[\".layout-editing .card:has(>.tt-widget-manage){animation:none!important;rotate:0deg!important}\",\"\"],[\"body.layout-editing .photo-card.tt-photo-rail-open{animation:none!important;rotate:0deg!important}\",\"\"],[\"// Cards know their own size, so content can follow what the teacher chose.\",\"// Keep the vertical excursion of each horizontal edge near 0.8 CSS px, regardless of width.\\nfunction ttWidgetWiggleAngle(width){return Math.min(.5,Math.asin(Math.min(1,1.6/Math.max(1,width)))*180/Math.PI)}\\nfunction ttWidgetWiggle(card){const width=card.offsetWidth;if(width>0)card.style.setProperty('--tt-wiggle-angle',ttWidgetWiggleAngle(width)+'deg')}\\n// Cards know their own size, so content can follow what the teacher chose.\"],[\"const card=e.target,w=e.contentRect.width,h=e.contentRect.height;\",\"const card=e.target,w=e.contentRect.width,h=e.contentRect.height;\\n ttWidgetWiggle(card);\"],[\"widgetCard(id).append(over);\",\"const card=widgetCard(id);if(!card)continue;ttWidgetWiggle(card);card.append(over);\"],[\"#ttEditRails .tt-rail .tt-rail-title{pointer-events:auto;cursor:pointer;touch-action:manipulation}\",\"#ttEditRails .tt-rail .tt-rail-title{pointer-events:auto;cursor:move;touch-action:none;user-select:none}\"],[\" const {card,target}=layoutDrag;\\n card.classList.remove('dragging');card.style.translate='';target.remove();\\n document.body.classList.remove('layout-dragging');\\n layoutDrag=null;\",\" const {card,target,capture,pointer}=layoutDrag;\\n layoutDrag=null;\\n if(capture?.hasPointerCapture?.(pointer)){try{capture.releasePointerCapture(pointer)}catch{}}\\n card.classList.remove('dragging');card.style.translate='';target.remove();\\n document.body.classList.remove('layout-dragging');\"],[\"gridBox.addEventListener('pointerdown',e=>{\\n const over=e.target.closest?.('.w-edit');\\n if(!over||e.target.closest('.w-x,.w-front,.w-back')||layoutDrag)return;\\n e.preventDefault();\\n const id=over.dataset.w,card=widgetCard(id),box=gridBox.getBoundingClientRect(),style=getComputedStyle(gridBox);\",\"function ttBeginWidgetDrag(e,over,capture=over,handle=null){\\n if(!document.body.classList.contains('layout-editing')||!over||layoutDrag||e.button!==0||e.isPrimary===false)return false;\\n const id=over.dataset.w,card=widgetCard(id);if(!card||card.hidden||!layout.items[id]||GRID_CELL<=0)return false;\\n e.preventDefault();\\n const style=getComputedStyle(gridBox);\"],[\" const handle=e.target.closest('.w-h'),target=document.createElement('div');\",\" const target=document.createElement('div');\"],[\"layoutDrag={id,card,over,target,pointer:e.pointerId\",\"layoutDrag={id,card,over,target,capture,pointer:e.pointerId\"],[\" over.setPointerCapture(e.pointerId);\",\" try{capture.setPointerCapture(e.pointerId)}catch{}\"],[\" target.style.gridArea=card.style.gridArea;\\n});\\ngridBox.addEventListener('pointermove',e=>{\",\" target.style.gridArea=card.style.gridArea;\\n return true;\\n}\\ngridBox.addEventListener('pointerdown',e=>{\\n const over=e.target.closest?.('.w-edit');\\n if(!over||e.target.closest('.w-x,.w-front,.w-back'))return;\\n ttBeginWidgetDrag(e,over,over,e.target.closest('.w-h'));\\n});\\nwindow.addEventListener('pointermove',e=>{\"],[\"gridBox.addEventListener('pointerup',e=>layoutDrop(e,true));\\ngridBox.addEventListener('pointercancel',e=>layoutDrop(e,false));\",\"window.addEventListener('pointerup',e=>layoutDrop(e,true));\\nwindow.addEventListener('pointercancel',e=>layoutDrop(e,false));\\nwindow.addEventListener('lostpointercapture',e=>{if(layoutDrag?.capture===e.target)layoutDrop(e,false)});\\nwindow.addEventListener('blur',()=>{if(layoutDrag)layoutDrop({pointerId:layoutDrag.pointer},false)});\"],[\"label.title='선택하여 맨 앞으로';label.onclick=e=>{e.stopPropagation();layoutSelect(id)};\",\"label.title='끌어서 이동 · 클릭하여 맨 앞으로';label.onpointerdown=e=>{if(e.button!==0||e.isPrimary===false||layoutDrag)return;const overlay=widgetCard(id)?.querySelector('.w-edit');if(!overlay)return;layoutSelect(id);ttBeginWidgetDrag(e,overlay,label);};label.onclick=e=>{e.stopPropagation();layoutSelect(id)};\"],[\"rail.style.zIndex=String(layout.items[id].z||0);\",\"rail.style.zIndex=String(card.classList.contains('dragging')?1000:layout.items[id].z||0);\"],[\"grid.addEventListener('pointermove',moveRails);\",\"window.addEventListener('pointermove',moveRails);\"]]"):
    once(old,new)

assert 'id="ttNoiseCurrent"' in s and 'id="ttNoiseBest"' in s and 'class="tt-noise-title"' in s
p.write_text(s,encoding="utf-8")
p=runtime/"update-ui.js";s=p.read_text(encoding="utf-8-sig")
from html import escape
pat=r'(<div id="ttRecentChanges" data-retention="3">)(.*?)(</div>)'
match=re.search(pat,s,re.S)
assert match
entries=re.findall(r'<h4>V(.*?)</h4><ul[^>]*>.*?</ul>',match.group(2),re.S)
assert entries==["1.66.64","1.66.63","1.66.62"]
previous=re.findall(r'<h4>V.*?</h4><ul[^>]*>.*?</ul>',match.group(2),re.S)
notes=["가로형 소음 측정기 화면 구성 개선","전체 위젯의 아이콘 디자인 통일","위젯 편집 시 이동 및 흔들림 개선"]
current='<h4>V1.66.65</h4><ul style="padding-inline-start:1.25em;line-height:1.8">'+''.join('<li>'+escape(n)+'</li>' for n in notes)+'</ul>'
s=s[:match.start(2)]+current+''.join(previous[:2])+s[match.end(2):]
p.write_text(s,encoding="utf-8")
m=json.loads((package/"manifest.json").read_bytes().decode("utf-8-sig"))
for x in m["files"]:
    data=(package/"payload"/x["path"]).read_bytes()
    x.update(sha256=digest(data),bytes=len(data))
(package/"manifest.json").write_text(json.dumps(m,ensure_ascii=False,indent=2),encoding="utf-8")
v1,newfiles=read_package(package)
assert v1=="1.66.65" and files.keys()==newfiles.keys()
assert {n for n in files if files[n]!=newfiles[n]}=={"local/TeacherToolsLocal/dashboard.html","local/TeacherToolsLocal/release.json","local/TeacherToolsLocal/update-ui.js"}
with zipfile.ZipFile(tmp/"HOJA-NativeOnly-1.66.65-TEST-ONLY.zip","w",zipfile.ZIP_DEFLATED) as z:
    for f in sorted(package.rglob("*")):
        if f.is_file():z.write(f,f.relative_to(package).as_posix())
print("PASS signed 1.66.64 baseline and exact three-file horizontal noise layout refinements")
