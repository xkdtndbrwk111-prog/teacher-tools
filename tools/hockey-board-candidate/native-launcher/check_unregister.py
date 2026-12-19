"""UNREGISTER-TRAY: static shape of "이 PC 등록 정보 삭제" (PO 2026-12-20).

- one tray item with that exact text, dual trial only (next to 관리자 진단);
- one confirmation screen saying the phone must register again;
- the paired broker is stopped and held BEFORE any file is deleted;
- deletion is DeleteRegistration (fixed names in dual-native-profile only);
- no network / phone / P5 call and no .android path in the code.
"""
import re
import sys
from pathlib import Path

here = Path(__file__).resolve().parent
errors = []
pp = (here / "patch_dual_native_pair.py").read_text(encoding="utf-8")
dlg = (here / "dual-native-pair-dialog.cs").read_text(encoding="utf-8")
pipe = (here.parents[1] / "multigame76" / "native-webview-pipe.cs").read_text(encoding="utf-8-sig")


def code(text):
    return "\n".join(l.split("//")[0] if not l.lstrip().startswith("//") else "" for l in text.splitlines())


if pp.count('new ToolStripMenuItem("이 PC 등록 정보 삭제")') != 1:
    errors.append("tray item text")
i = pp.find("async void UnregisterThisPc(){")
body = pp[i:pp.find("// CI only", i)]
order = [body.find(x) for x in ("ConfirmUnregister(this)", "HoldForUnregister()", "DeleteRegistration(root)", "ResumeAfterUnregister(")]
if i < 0 or min(order) < 0 or order != sorted(order):
    errors.append("order must be confirm -> stop/hold broker -> delete -> resume")
if "if(!held)" not in body:
    errors.append("busy board must abort before deleting")
if re.search(r"Send\(|http|Pair|p5|P5", code(body)):
    errors.append("no phone/P5/network call in unregister")
m = re.search(r'UnregisterConfirmText="([^"]*)"', dlg)
if not m or "다시 등록" not in m.group(1) or "새 코드" not in m.group(1):
    errors.append("confirmation must say the phone has to register again")
for text in re.findall(r'Unregister\w*Text="([^"]*)"', dlg):
    if re.search(r"\bIP\b|ADB|JWT|인증서|토큰|token|\.dat|profile", text, re.I):
        errors.append("technical words: " + text[:30])
d = dlg[dlg.find("internal static string DeleteRegistration"):dlg.find("internal static bool ConfirmUnregister")]
if "FileShare.None" not in d or "native-owner.lock" not in d or "RegistrationPaths(root)" not in d:
    errors.append("delete must hold the broker profile lock and use the fixed list")
if ".android" in code(dlg) or ".android" in code(body) or "USERPROFILE" in code(dlg):
    errors.append("must not reference the user's .android folder")
if "if(busy||held||!Allowed(op,a))" not in pipe or "public bool HoldForUnregister()" not in pipe:
    errors.append("pipe hold refuses page requests")
if errors:
    for e in errors:
        print("ERROR", e)
    sys.exit(1)
print("HOJA_RESULT UNREGISTER-TRAY PASS one_item_one_confirmation_broker_held_before_delete_local_only_no_android_path")
