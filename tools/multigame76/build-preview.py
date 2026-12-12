from pathlib import Path
import zipfile,hashlib,re,sys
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
scripts=[(root/n).read_text(encoding="utf-8") for n in ("toolbar.js","shared-roster.js","game-modes.js","hoja15-display.js")]
assert all("</script" not in s.lower() for s in scripts)
end=list(re.finditer(r"</body\s*>",dash,re.I));assert len(end)==1
i=end[0].start();out.mkdir(parents=True,exist_ok=True);(out/"dashboard.html").write_text(dash[:i]+'<script id="hoja76-candidate">'+"\n;\n".join(scripts)+'</script>\n'+dash[i:],encoding="utf-8")
print("75 exact baseline -> 76 toolbar candidate")
