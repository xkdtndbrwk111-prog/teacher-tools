"""Patch exact 1.66.74 installed dashboard into a non-installable candidate preview."""
from pathlib import Path
import hashlib,zipfile,sys,re
ROOT=Path(__file__).resolve().parent
archive=Path(sys.argv[1]);out=Path(sys.argv[2])
assert hashlib.sha256(archive.read_bytes()).hexdigest()=="cc61be4b49112f66f59c3079a5660e879ba570c6154dcd3f99fecaae05a59123"
with zipfile.ZipFile(archive) as z:
    assert z.testzip() is None
    prefix="payload/local/TeacherToolsLocal/"
    html=z.read(prefix+"dashboard.html").decode("utf-8-sig")
    assert html.count('id="openMiniGames"')==1
    assert "HojaBoardAdmission" not in html
    assert "window.TTQR=" in html
    sources=[(ROOT/n).read_text(encoding="utf-8") for n in ("board-admission.js","board-control.js","board-prize.js","board-recovery.js","board-direct.js","board-qr.js","board-panel.js","board-display.js","board-games.js")]
    assert all("</script" not in s.lower() for s in sources)
    # Preserve all archived HOJA 1.5 commands, pairing and ledger; only hook display.
    for old,new in [
        ("if (op === 'end') say", "if (op === 'start' && round?.phase === 'running') window.HojaGameHub?.showHoja();\n    if (op === 'end') say"),
        # Preserve the original final podium/table and previous-result view. The active shared display also shows final rows.
        ("if(e.key!=='Escape')return;const top=[board,sq,panel]", "if(e.key!=='Escape'||(document.getElementById('hojaDisplayOverlay')&&!document.getElementById('hojaDisplayOverlay').hidden))return;const top=[board,sq,panel]"),
        ("return { pair: !!pair, round, status: lastStatus, results };", "return { pair: !!pair, round, status: lastStatus, results, needsSync };")
    ]:
        assert html.count(old)==1,old
        html=html.replace(old,new)
    end=list(re.finditer(r"</body\s*>",html,re.I))
    assert len(end)==1
    pos=end[0].start()
    injected='<script id="hoja-multigame-board-candidate">'+ "\n;\n".join(sources)+"</script>\n"
    out.mkdir(parents=True,exist_ok=True)
    (out/"dashboard-preview.html").write_text(html[:pos]+injected+html[pos:],encoding="utf-8")
    (out/"coins.js").write_bytes(z.read(prefix+"coins.js"))
print("PASS exact 1.66.74 archive and isolated dashboard preview patch; no installer mutation")
