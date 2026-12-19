"""Dashboard hook for the phone-registration backup marker (PO 2026-12-20). NOT RELEASE.

patch(dashboard_html) -> dashboard_html with exactly three insertions in the
audited backup/restore code plus one script block (phone-restore-guide.js):
  1. backup object: ...(window.__hojaPhoneRestore?.backupMarker()||{})
     -> adds phoneRegistered:true only on a registered dual-trial PC;
  2. restore: the decoded file is kept as hojaRaw (validate() unchanged);
  3. after a successful restore, before the existing alert+reload:
     window.__hojaPhoneRestore?.restored(hojaRaw).
Everything else in the page is byte-for-byte unchanged (checked by
check_phone_restore_guide.py).
"""
from pathlib import Path

HERE = Path(__file__).resolve().parent
SCRIPT_ID = "hoja-phone-restore-guide"

EDITS = (
    ("photosIncluded:false,values:collectValues(mode)",
     "photosIncluded:false,...(window.__hojaPhoneRestore?.backupMarker()||{}),values:collectValues(mode)"),
    ("const data=validate(await decodeBackup(file));",
     "const hojaRaw=await decodeBackup(file),data=validate(hojaRaw);"),
    ("alert((hasStudent?'학생 정보 포함':'학생 정보 제외')+' 백업을 불러왔습니다. 대시보드를 새로고침합니다.');location.reload();",
     "window.__hojaPhoneRestore?.restored(hojaRaw);alert((hasStudent?'학생 정보 포함':'학생 정보 제외')+' 백업을 불러왔습니다. 대시보드를 새로고침합니다.');location.reload();"),
)


def block():
    js = (HERE / "phone-restore-guide.js").read_text(encoding="utf-8")
    assert "</script" not in js.lower()
    return '<script id="%s">\n%s\n</script>\n' % (SCRIPT_ID, js)


def patch(dash):
    assert dash.count('id="%s"' % SCRIPT_ID) == 0, "already patched"
    for a, b in EDITS:
        assert dash.count(a) == 1, "anchor drift: " + a[:40]
        dash = dash.replace(a, b, 1)
    lower = dash.lower()
    i = lower.rfind("</body")
    assert i > 0 and lower.count("</body") == 1, "body end"
    return dash[:i] + block() + dash[i:]
