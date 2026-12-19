"""Isolated hockey test dashboard = exact 76 pilot dashboard + one guarded block.

The block runs only when the trusted native host defined window.__hojaHockeyCandidate
(hockey-candidate.flag). Codex files are embedded unchanged except the bootstrap's
message kinds, renamed to the separate hockey channel by exact replacement.
"""
import json, re, subprocess, sys
from pathlib import Path

archive, out = Path(sys.argv[1]), Path(sys.argv[2])
here = Path(__file__).resolve().parent
cand = here.parent
m76 = cand.parent / "multigame76"
sys.path.insert(0, str(m76))
from bundle_room_qr import bundle  # noqa: E402

runner = here / "run_py.py"
subprocess.check_call([sys.executable, str(runner), str(m76 / "build-release-pilot.py"), str(archive), str(out)])
dash = (out / "dashboard.html").read_text(encoding="utf-8")


def read(name):
    return (cand / name).read_text(encoding="utf-8")


boot = read("hockey-webview-bootstrap.js")
for a, b in (("m.kind!=='hoja-native-reply'", "m.kind!=='hoja-hockey-native-reply'"),
             ("kind:'hoja-native-request'", "kind:'hoja-hockey-native-request'")):
    assert boot.count(a) == 1, a
    boot = boot.replace(a, b)
assert "hoja-native-re" not in boot

css = read("hockey-board.css")
shell_css = ("#hojaHockeyOpen{position:fixed;right:18px;bottom:18px;z-index:2147480000;font:600 18px system-ui;"
             "padding:12px 18px;border-radius:12px;border:1px solid #627894;background:#223a53;color:#edf3fb}"
             "#hojaHockeyDialog{width:min(96vw,1500px);max-height:92vh;border:0;border-radius:18px;padding:0;background:#172538}"
             "#hojaHockeyDialog::backdrop{background:#000b}#hojaHockeyClose{position:absolute;right:14px;top:12px}"
             "#hojaHockeyCandidate button,#hojaHockeyCandidate input{font:inherit;padding:10px 16px;margin:6px 6px 0 0;border-radius:9px}"
             ".hockey-qr{border:0;border-radius:18px;background:#fff9ee;color:#493321;text-align:center;padding:24px}")
shell = r"""(function(){'use strict';
const d=document;if(d.getElementById('hojaHockeyCandidate'))return;
const style=d.createElement('style');style.textContent=%s;d.head.append(style);
const open=d.createElement('button');open.id='hojaHockeyOpen';open.type='button';open.textContent='에어하키 시험';
const dlg=d.createElement('dialog');dlg.id='hojaHockeyDialog';
const close=d.createElement('button');close.id='hojaHockeyClose';close.type='button';close.textContent='닫기';close.onclick=()=>dlg.close();
const host=d.createElement('section');host.id='hojaHockeyCandidate';dlg.append(close,host);
open.onclick=()=>{if(!dlg.open)dlg.showModal();};d.body.append(open,dlg);
})();""" % json.dumps(css + shell_css, ensure_ascii=False)
# The Codex bootstrap reads identity once. After native pairing, run it again only
# if nothing was mounted (unpaired path leaves the host empty).
boot_fn = ("function hojaHockeyBoot(){\n" + boot + "\n}\nhojaHockeyBoot();\n"
           "window.addEventListener('hoja-hockey-native-paired',()=>{const h=document.getElementById('hojaHockeyCandidate');"
           "if(h&&!h.childElementCount)hojaHockeyBoot();});")
scripts = [bundle(cand.parents[1]), (m76 / "shared-roster.js").read_text(encoding="utf-8"), read("hockey-board.js"), read("hockey-native-adapter.js"), read("hockey-workspace.js"), shell, boot_fn]
assert all("</script" not in s.lower() for s in scripts)
end = list(re.finditer(r"</body\s*>", dash, re.I))
assert len(end) == 1 and dash.count('id="hoja76-release-pilot"') == 1
i = end[0].start()
block = ('<script id="hoja-hockey-candidate">if(window.__hojaHockeyCandidate===true&&window===window.top){\n'
         + "\n;\n".join(scripts) + "\n}</script>\n")
# Phone-registration backup marker + one-time replace guidance (dual trial only).
sys.path.insert(0, str(here))
from phone_restore_guide import patch as phone_restore_patch  # noqa: E402
page = phone_restore_patch(dash[:i] + block + dash[i:])
# USB registration entry points (multigame card + HOJA phone notice), dual trial only.
card = (here / "phone-connect-card.js").read_text(encoding="utf-8")
assert "</script" not in card.lower() and page.lower().count("</body") == 1
j = page.lower().rfind("</body")
page = page[:j] + '<script id="hoja-phone-connect-card">\n' + card + '\n</script>\n' + page[j:]
(out / "dashboard.html").write_text(page, encoding="utf-8")
upd = (out / "update-ui.js").read_text(encoding="utf-8")
anchor = "<li>퍼즐버블 멀티게임 시험 기능 (기본 꺼짐)</li>"
assert upd.count(anchor) == 1
(out / "update-ui.js").write_text(upd.replace(anchor, anchor + "<li>에어하키 격리 시험판 (기본 꺼짐, 배포 아님)</li>"), encoding="utf-8")
print("HOCKEY_PILOT_WEB_READY default-off, 76 Puzzle Bubble block and HOJA1.5 unchanged")
