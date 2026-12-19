"""PHONE-RESTORE-DASHBOARD: the backup/restore hook on the real baseline dashboard.

usage: check_phone_restore_guide.py <HOJA-NativeOnly zip>
- the patched page differs from the baseline only by the three hook edits and
  the one guide script block (existing restore UX otherwise byte-identical);
- registration files, relay credentials and keys are not in any backup
  allow-list (the backup collects only fixed localStorage keys and 5 files);
- the launcher sets the page flag only for a committed registration.
"""
import re
import sys
import zipfile
from pathlib import Path

here = Path(__file__).resolve().parent
sys.path.insert(0, str(here))
import phone_restore_guide as g  # noqa: E402

errors = []
z = zipfile.ZipFile(sys.argv[1])
base = z.read("payload/local/TeacherToolsLocal/dashboard.html").decode("utf-8")
out = g.patch(base)

# Undo exactly the known insertions -> must equal the baseline.
undone = out.replace(g.block(), "", 1)
for a, b in g.EDITS:
    if undone.count(b) != 1:
        errors.append("edit missing: " + a[:40])
    undone = undone.replace(b, a, 1)
if undone != base:
    errors.append("patched dashboard differs beyond the three hooks and the guide block")
if out.replace(g.block(), "", 1).count("phoneRegistered") != 0:
    errors.append("dashboard must not name the marker; only the guide script does")

# Backup allow-lists never reach registration/credential/key material.
secret = re.compile(r"board\.dat|dual\.dat|relay\.dat|usb\.dat|intent\.dat|transition\.dat|forward\.dat|p5-session|adbkey|dual-native-profile", re.I)
m = re.search(r"const fileNames=\[([^\]]*)\]", base)
if not m or set(re.findall(r"'([^']+)'", m.group(1))) != {"school.json", "weather-place.json", "seating.json", "coins.log", "notice.log"}:
    errors.append("backup file allow-list changed")
for name in ("fullKeys", "reusableKeys"):
    k = re.search(r"const %s=\[([^\]]*)\]" % name, base)
    if not k or secret.search(k.group(1)):
        errors.append("backup key list %s unexpected" % name)
srv = (here.parents[2] / "runtime-src/system/server.ps1").read_text(encoding="utf-8-sig")
lists = re.findall(r"\$names=@\(('[^)]*)\)", srv)
if len(lists) != 2 or any(set(re.findall(r"'([^']+)'", l)) != {"school.json", "weather-place.json", "seating.json", "coins.log", "notice.log"} for l in lists):
    errors.append("server.ps1 backup allow-list changed")

# Guide script: one boolean only, gated on the dual trial page.
js = (here / "phone-restore-guide.js").read_text(encoding="utf-8")
if "{phoneRegistered:true}" not in js or "__hojaDualTransportTrial!==true" not in js:
    errors.append("guide marker/gate")
code = "\n".join(l for l in js.splitlines() if not l.lstrip().startswith("//"))
if re.search(r"boardId|classId|token|\bcode\b", code):
    errors.append("guide script must not read identifiers")
if re.search(r"\bIP\b|인증서|ADB|JWT|토큰", g.block()):
    errors.append("technical words in teacher text")

# Launcher: flag registered only when Paired(root).
pp = (here / "patch_dual_native_pair.py").read_text(encoding="utf-8")
lines = [l for l in pp.splitlines() if "AddScriptToExecuteOnDocumentCreatedAsync(HojaBoardSetup.PhoneRegisteredScript)" in l]
if len(lines) != 2 or not all("if(HojaBoardSetup.Paired(root))" in l for l in lines):
    errors.append("launcher page flag must be gated on a committed registration")
dlg = (here / "dual-native-pair-dialog.cs").read_text(encoding="utf-8")
if "'__hojaPhoneRegistered',{value:true,writable:false,configurable:false}" not in dlg:
    errors.append("page flag script")

if errors:
    for e in errors:
        print("ERROR", e)
    sys.exit(1)
print("HOJA_RESULT PHONE-RESTORE-DASHBOARD PASS three_hooks_only_backup_allowlists_exclude_registration_flag_gated_on_paired")
