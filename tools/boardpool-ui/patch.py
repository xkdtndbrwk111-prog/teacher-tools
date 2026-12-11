"""Exact UI-only overlay on 1.66.73. No live protocol or ledger changes."""
from pathlib import Path
HERE=Path(__file__).resolve().parent
def patch(data):
    s=data.decode('utf-8')
    start=s.index('/* HOJA board — classroom server panel')
    a=s.index('  const panel =',start)
    b=s.index('  const qStart=',a)
    old=s[a:b]
    assert "pairBox," in old and "picker, unitBox," in old and "resultsBox" in old and "msg" in old
    s=s[:a]+(HERE/'layout.js').read_text(encoding='utf-8')+s[b:]
    needle="  document.head.append(h('style', { id: 'hojaCsStyle' }, css));"
    assert s.count(needle)==1
    s=s.replace(needle,"  document.head.append(h('style', { id: 'hojaCsStyle' }, css+"+repr((HERE/'layout.css').read_text(encoding='utf-8'))+"));")
    needle="  setInterval(() => { if (panel.classList.contains('on') && round && round.phase === 'running') render(); }, 1000);"
    assert s.count(needle)==1
    s=s.replace(needle,"  "+needle.strip())
    # Update visibility after existing enable/disable logic and result render.
    marker="  setInterval(() => { if (panel.classList.contains('on') && round && round.phase === 'running') render(); }, 1000);"
    j=s.index(marker,start)
    k=s.rfind('  }',start,j)
    assert "게임이 끝나면 여기에 결과가 나와요." in s[k-200:k]
    s=s[:k]+"    updateStageView(p);\n"+s[k:]
    # On cancel/close also remove any stale QR from the existing full-screen layer.
    return s.encode('utf-8')
