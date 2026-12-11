"""1.66.73 isolated candidate: UI-only changes; keep all R5 transport names."""
import json, re
from pathlib import Path
URL="https://xkdtndbrwk111-prog.github.io/teacher-tools/stable/hoja15-live/v0.7-beta1/manifest.json"
HERE=Path(__file__).resolve().parent
def patch(data):
    s=data.decode("utf-8")
    def once(old,new):
        nonlocal s
        assert s.count(old)==1,repr(old[:180])
        s=s.replace(old,new)
    once("manifestUrl: ''","manifestUrl: '"+URL+"'")
    cfg="  let cfg = { ...DEFAULTS, ...load(CFG_KEY, {}) };"
    once(cfg,cfg+"\n  if (typeof cfg.manifestUrl !== 'string' || !cfg.manifestUrl.trim()) cfg.manifestUrl = DEFAULTS.manifestUrl;")
    # Keep original names exact; structured display rows from the pinned R5 catalog.
    m=re.search(r"window\.HOJA_CLASSROOM_UNITS=(\[.*?\]);",s)
    old=json.loads(m.group(1));new=json.loads((HERE/"units.json").read_text(encoding="utf-8"))
    assert len(old)==len(new)==38 and [u["name"] for u in old]==[u["name"] for u in new]
    once(m.group(0),"window.HOJA_CLASSROOM_UNITS="+json.dumps(new,ensure_ascii=False,separators=(",",":"))+";")
    start=s.index("  // Unit picker (names identical to the server catalog naming rule).")
    end=s.index("\n  const btn =",start)
    s=s[:start]+(HERE/"picker.js").read_text(encoding="utf-8")+s[end:]
    once("h('div', { class: 'top' }, h('h2', {}, '호자게임 1.5'), conn),","h('div', { class: 'top' }, h('h2', {}, '호자게임 1.5'), conn, msg, h('button', { type: 'button', class: 'sub', style:'margin-left:auto', onclick: () => panel.classList.remove('on') }, '닫기')),")
    once("unitBox,\n        h('div', { class: 'row' }, '수업 시간(분)","picker, unitBox,\n        h('div', { class: 'row' }, '수업 시간(분)")
    once("resultsBox)),\n    h('div', { class: 'foot' }, msg, h('button', { type: 'button', class: 'sub', onclick: () => panel.classList.remove('on') }, '닫기')));","resultsBox)));")
    once("#hojaCs .foot{flex:0 0 auto;padding:12px 24px;display:flex;justify-content:flex-end;gap:12px;border-top:1px solid #2c4258}","#hojaCs .top .msg{flex:1;font-size:15px;overflow-wrap:anywhere}#hojaCs .picker button{min-height:42px;font-size:15px;padding:0 12px}#hojaCs .picker button[aria-pressed=true]{background:#ffd85e;color:#10253c}#hojaCs .picker .selection{font-size:14px;color:#bad1df}#hojaCs .picker .selection button{min-height:32px;min-width:32px;font-size:13px;padding:0 8px}")
    # Keep diagnostic config API, but do not render the long address or its editor in normal UI.
    once("pairBox,manifestSettings,", "pairBox,")
    once("콘텐츠 주소(manifestUrl)가 설정되지 않았어요. 개발 설정을 확인해 주세요.", "게임 콘텐츠 설정을 확인할 수 없어요. 호자보드를 업데이트해 주세요.")
    once("MANIFEST_INVALID: '콘텐츠 주소를 확인해 주세요.'", "MANIFEST_INVALID: '게임 콘텐츠를 확인할 수 없어요. 호자보드와 서버폰을 업데이트해 주세요.'")
    # Local unlink only; current server protocol lacks verified mutual revocation.
    once("    if (round) return say('게임을 닫은 뒤에 새 연결을 만들 수 있어요.');","    if (round || busy || batchBusy) return say('게임과 결과 저장을 마친 뒤 연결을 변경해 주세요.');\n    if (pair && !window.confirm('기존 서버폰 앱에서도 연결을 해제한 뒤 새 기기를 연결해 주세요. 새 QR을 만들까요?')) return;")
    once("  const rid = p =>","  function disconnectPair() {\n    if(round || busy || batchBusy) return say('게임과 결과 저장을 마친 뒤 연결을 해제해 주세요.');\n    if(!pair || !window.confirm('이 호자보드의 연결 정보를 삭제합니다. 서버폰 앱에서도 기존 연결을 해제해 주세요.')) return;\n    pair='';save(PAIR_KEY,pair);startLink();link=null;say('이 호자보드의 연결을 해제했어요.');render();\n  }\n  const rid = p =>")
    once("pair ? '새 연결 QR 만들기' : '연결 QR 만들기'","pair ? '기기 변경' : '연결 QR 만들기'")
    once("}, '새 연결 QR 만들기')));","}, '기기 변경')));")
    once("    const p = round && round.phase;\n    const r = remainingNow();","    if(pair)pairBox.append(h('button',{type:'button',class:'sub',disabled:!!round||busy||batchBusy,onclick:disconnectPair},'연결 해제'));\n    const p = round && round.phase;\n    const r = remainingNow();")
    return s.replace("1.66.72","1.66.73").encode("utf-8")
