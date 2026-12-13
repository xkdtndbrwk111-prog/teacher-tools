from pathlib import Path
import zipfile,hashlib,re,sys
from bundle_room_qr import bundle
root=Path(__file__).parent
archive=Path(sys.argv[1]);out=Path(sys.argv[2]);assert hashlib.sha256(archive.read_bytes()).hexdigest()=="25dac8c760533c1ee487f3f36922783d8f08b578b09e99df0062ceca13552eb3"
with zipfile.ZipFile(archive) as z:
    dash=z.read("payload/local/TeacherToolsLocal/dashboard.html").decode("utf-8-sig")
assert dash.count('id="openMiniGames"')==1 and dash.count('id="hoja-multigame-board-foundation"')==1
# Exact baseline anchors, no global mutation of null-valued data.
def replace(old,new):
    global dash
    assert dash.count(old)==1,old
    dash=dash.replace(old,new,1)
replace("let layoutPhase=undefined,qrValue='';","let layoutPhase=undefined,qrValue='',settingsRegistered=undefined;")
replace("else if(layoutPhase!==p&&!pair){settingsBox.hidden=false;settingsToggle.setAttribute('aria-expanded','true');}","else if(layoutPhase!==p||settingsRegistered!==!!pair){settingsBox.hidden=!!pair;settingsToggle.setAttribute('aria-expanded',String(!settingsBox.hidden));settingsRegistered=!!pair;}")
replace("new Date(s.lastPeerAt).toLocaleTimeString('ko-KR')","(Number.isFinite(s.lastPeerAt)&&s.lastPeerAt>0?new Date(s.lastPeerAt).toLocaleTimeString('ko-KR'):'확인 중')")
replace("pair ? cv : null, h('div', { class: 'row' }","...(pair?[cv]:[]), h('div', { class: 'row' }")
replace("return {phase:r.phase,remainingSec:sec,confirmed,final:!!final,rows,canInvite:","const liveRows=!final?root.Hoja15LiveProjection?.read(r):null;return {phase:r.phase,remainingSec:sec,confirmed,final:!!final,live:!!liveRows,rows:liveRows??rows,canInvite:")
replace("if(!s.final)card.append(el('p','남은 시간은 마지막 확인 상태 기준입니다. 학생별 점수와 문제 진행은 현재 서버폰에서 전송하지 않습니다.','hoja-display-muted'));","if(!s.final&&!s.live)card.append(el('p','학생별 실시간 정보 연결을 확인 중입니다. 남은 시간은 마지막 확인 상태 기준입니다.','hoja-display-muted'));")
replace("p.rank+'위 · '+p.number+'번'","p.rank+'위 · '+p.number+'번'+(p.name?' '+p.name:'')")
replace("p.correct+'/'+p.answered+' 정답 · '+(p.complete?'완료':'미완료')","p.correct+'/'+p.answered+' 정답 · '+(p.complete?'완료':s.live?(p.online?(p.playing?'진행 중':'대기 중'):'재접속 대기'):'미완료')")
replace("if(!s.rows.length)card.append(el('p','저장된 학생 결과가 없습니다.'));","if(!s.rows.length)card.append(el('p',s.live?'아직 입장한 학생이 없습니다.':'저장된 학생 결과가 없습니다.'));")
# Keep the internal launcher for the existing panel and result recovery, not a visible tool.
replace('<button data-app="hoja" id="hojaCsLaunch" type="button">🎮 호자게임</button>','<button id="hojaCsLaunch" type="button" hidden tabindex="-1" aria-hidden="true" style="display:none!important">🎮 호자게임</button>')
assert 'data-app="hoja" id="hojaCsLaunch"' not in dash
# Reuse the authenticated game's exact original cartridge skin and subject PNGs.
source=root.parents[1]/"stable/hoja15-live/v0.7-beta2/index.html"
import subprocess
original_bytes=subprocess.check_output(["git","-C",str(root.parents[1]),"cat-file","blob","HEAD:stable/hoja15-live/v0.7-beta2/index.html"])
assert hashlib.sha256(original_bytes).hexdigest()=="26b423819223938a382dfef36d3cd5e8e6845a578980e845c5bd3e58dc75b97e"
original=original_bytes.decode("utf-8").replace("\r\n","\n")
match=re.search(r'const HOJA_SUBJECT_EMOJI = Object\.freeze\((\{[^\r\n]+\})\);',original)
assert match
import json
icons=json.loads(match.group(1))
assert set(icons)=={"국어","수학","사회","과학","영어"} and all(v.startswith("data:image/png;base64,") for v in icons.values())
base=original.split("</style>",1)[0]
skin=[]
for selector in [".hcPak",".hcPak:hover,.hcPak:focus-visible",".hcPak:disabled",".hcPak.isSelected",".hcPak:before",".hcPak:after",".hcFace",".hcEmblem",".hcFace strong",".hcFace small",".hcSubjectIcon"]:
    m=re.search(r"(?m)^"+re.escape(selector)+r"\{([^{}]*)\}",base)
    assert m,selector
    skin.append(",".join("#hojaCs .hcCatalog "+s for s in selector.split(","))+"{"+m.group(1)+"}")
cartridge_css="\n".join(skin)+"\n"+(root/"cartridge-ui.css").read_text(encoding="utf-8")
assert "</style" not in cartridge_css.lower()
start=dash.index("  const group=(label,items,value,onChange)=>")
end_picker=dash.index("  const chosen=()=>UNITS.filter",start)
assert dash.count("  const group=(label,items,value,onChange)=>")==1
assert dash.count("  const chosen=()=>UNITS.filter")==1
replacement="  const HOJA_BOARD_SUBJECT_ICONS=Object.freeze("+json.dumps(icons,ensure_ascii=False)+");\n"+(root/"cartridge-picker.js").read_text(encoding="utf-8")+"\n"
assert "</script" not in replacement.lower()
dash=dash[:start]+replacement+dash[end_picker:]
replace("h('section',{class:'setup-main'},h('h3',{},'단원 선택'),h('p',{class:'hint'},'학년과 과목을 선택하세요. 최대 5개 단원.'),picker,unitBox)","h('section',{class:'setup-main hcCatalog'},picker,unitBox,selectionTray,infoPanel)")
replace("if(e.key!=='Escape'||(document.getElementById('hojaDisplayOverlay')","if(e.key==='Escape'&&!infoPanel.hidden&&panel.classList.contains('on')){e.preventDefault();e.stopImmediatePropagation();closeCartridgeInfo();return;}if(e.key!=='Escape'||(document.getElementById('hojaDisplayOverlay')")

scripts=[(root/n).read_text(encoding="utf-8") for n in ("toolbar.js","shared-roster.js","game-modes.js","hoja15-display.js","bubble-board-projection.js","native-room-adapter.js","room-workspace.js","room-workspace-mount.js","native-webview-bootstrap.js")]
scripts.insert(0,bundle(root.parents[1]))
assert all("</script" not in s.lower() for s in scripts)
end=list(re.finditer(r"</body\s*>",dash,re.I));assert len(end)==1
i=end[0].start();out.mkdir(parents=True,exist_ok=True);(out/"dashboard.html").write_text(dash[:i]+'<style id="hoja76-cartridge-style">'+cartridge_css+'</style>\n<script id="hoja76-candidate">'+"\n;\n".join(scripts)+'</script>\n'+dash[i:],encoding="utf-8")
print("75 exact baseline -> 76 toolbar candidate")
