"""Static check of the teacher pairing dialog (teacher UX 2026-12-18). NOT RELEASE.

The teacher view must offer exactly one input (the 8-digit code) and plain
Korean, action-focused messages: no server address, certificate, fingerprint,
board/class ID entry, ADB location, relay file, JWT or IP wording, and no
file picker. Technical fields live only in HojaBoardDiagnosticsDialog.
Every PAIR_* stage the broker can print has its own teacher message.
"""
import re
import sys
from pathlib import Path

here = Path(__file__).resolve().parent
cs = (here / "dual-native-pair-dialog.cs").read_text(encoding="utf-8")
go = (here.parent / "native-broker/internal/nativeboard/dual_native_pair.go").read_text(encoding="utf-8")

def section(start, end):
    i = cs.index(start)
    j = cs.index(end, i) if end else len(cs)
    return cs[i:j]

teacher = section("internal sealed class HojaDualNativePairDialog", "internal sealed class HojaBoardDiagnosticsDialog")
messages = section("internal static string Message(string stage)", "internal static string ConfirmCode")
fail = []
if teacher.count("new TextBox()") != 1:
    fail.append("teacher dialog must have exactly one TextBox (the code)")
if "OpenFileDialog" in cs:
    fail.append("no file picker in the teacher flow")
# Integration regression (2026-12-19): every Korean string outside the admin
# diagnostics dialog may reach the teacher (setup helpers, replace confirm,
# auto connection line, relay/pairing additions merged later), so scan them all.
diag = section("internal sealed class HojaBoardDiagnosticsDialog", "\n}\n")
outside = cs.replace(diag, "")
korean = re.findall(r'"([^"\n]*[가-힣][^"\n]*)"', outside)
banned = re.compile(r"(IP|ADB|adb|JWT|jwt|JSON|json|인증서|지문|주소|토큰|Supabase|세션|포트|28864|보드 ID|학급 ID|예비 경로|PROFILE_)")
if len(korean) < 25:
    fail.append("teacher strings not found (%d)" % len(korean))
for text in korean:
    m = banned.search(text)
    if m:
        fail.append("technical word %r in teacher text: %s" % (m.group(0), text))
stages = set(re.findall(r'PairStage\w+="(PAIR_[A-Z0-9_]+)"', go))
if len(stages) < 13:
    fail.append("stage list not found in broker source")
for st in sorted(stages - {"PAIR_FAILED"}):
    if '"%s"' % st not in messages:
        fail.append("no teacher message for " + st)
# Field 2026-12-19 round 3: a registration committed in the dialog starts the
# paired board at once (not on close) and shows plain success; the "already
# registered / restart" text only for a registration that existed before.
patch = (here / "patch_dual_native_pair.py").read_text(encoding="utf-8")
done = teacher[teacher.index("  if(committed){"):]
done = done[:done.index("  else Fail(stage);")]
consts = {n: re.search(r'internal const string %s="([^"]*)"' % n, cs) for n in ("PairDoneText", "PairDoneWaitingText", "PairDoneStartingText")}
pair_done = []
if any(v is None for v in consts.values()):
    pair_done.append("success texts missing")
else:
    for n, v in consts.items():
        if not v.group(1).startswith("등록 완료") or "다시 시작" in v.group(1):
            pair_done.append("%s must be plain success without restart wording" % n)
if "await AfterCommit()" not in done or "PairDoneText" not in done or "PAIR_ALREADY_PAIRED" in done or "ShowState(null)" in done:
    pair_done.append("commit branch must start the board and show success, not the already-registered text")
wire = patch[patch.index("new HojaDualNativePairDialog("):]
if "pair.AfterCommit=" not in wire or wire.index("pair.AfterCommit=") > wire.index("pair.ShowDialog(this)") or '"dialog-commit"' not in wire or "!pair.BoardStarted" not in wire:
    pair_done.append("launcher must set AfterCommit before ShowDialog; close path only as fallback")
fail += pair_done
# USB registration (PO 2026-12-20): the teacher dialog asks the phone (no
# code); code entry opens only from admin diagnostics; the board page card and
# phone notice are plain Korean; no teacher text sends people to the tray.
usb = []
if "bool codeEntryMode=false" not in teacher or "code.Visible=false" not in teacher:
    usb.append("teacher dialog must default to the USB request without the code box")
opens = re.findall(r"OpenDualPairDialog\((true|false),(true|false)\)", patch)
if sorted(opens) != sorted([("false", "false"), ("true", "false"), ("false", "true")]):
    usb.append("dialog entries must be tray/board USB and diagnostics code only: %r" % opens)
if 'd.OpenCodeEntry=()=>OpenDualPairDialog(true,false)' not in patch:
    usb.append("code entry must be wired only from the admin diagnostics dialog")
page = (here / "phone-connect-card.js").read_text(encoding="utf-8")
restore = (here / "phone-restore-guide.js").read_text(encoding="utf-8")
page_korean = re.findall(r"'([^'\n]*[가-힣][^'\n]*)'", page.replace("\\'", "")) + re.findall(r"'([^'\n]*[가-힣][^'\n]*)'", restore.replace("\\'", ""))
if len(page_korean) < 6:
    usb.append("board page texts not found (%d)" % len(page_korean))
tray = re.compile(r"(알림 영역|트레이|오른쪽 아래|멀티게임 메인 서버 연결)")
for text in page_korean + korean:
    m = banned.search(text) or tray.search(text)
    if m:
        usb.append("teacher text %r: %s" % (m.group(0), text))
for key in ("휴대폰 연결하기", "휴대폰이 연결되었습니다 · 등록하기", "'등록'"):
    if key not in page:
        usb.append("board page text missing: " + key)
if "guide.Visible=!paired;" not in teacher:
    usb.append("registered dialog must hide the step guide above the result")
fail += usb
if fail:
    for f in fail:
        print("::error title=UX-TEACHER-DIALOG::" + f)
    sys.exit(1)
print("HOJA_RESULT UX-TEACHER-DIALOG PASS code_only_input_%d_stages_have_korean_actions_no_technical_words" % len(stages))
print("HOJA_RESULT INTEG-TEACHER-TEXT PASS %d_teacher_strings_scanned_no_IP_ADB_JWT_JSON_certificate_terms" % len(korean))
print("HOJA_RESULT UX-USB-REGISTER-TEXT PASS usb_request_default_code_entry_admin_only_%d_board_page_texts_no_tray_or_technical_words" % len(page_korean))
print("HOJA_RESULT UX-PAIR-DONE-ON-COMMIT PASS board_started_in_commit_branch_plain_success_already_registered_only_preexisting")
