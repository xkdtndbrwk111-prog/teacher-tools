"""P4 native dual pairing layer (R2) on top of patch_hockey_launcher.py output. NOT RELEASE.

Input : <hockey-out-dir> containing native-launch.hockey.cs
Output: <hockey-out-dir>/native-launch.dualpair.cs

In the dual school trial (dual-transport-trial.flag, no usb-only flag) the
existing tray item "멀티게임 메인 서버 연결" opens HojaDualNativePairDialog,
which runs the launcher's OWN embedded, digest-verified hockey broker with
--dual-native-pair. The LAN HojaNativePairDialog is unreachable in dual mode
anyway (the pipe refuses pair-request when dualTrial).

Teacher UX (2026-12-18):
- one extra tray item "관리자 진단" (dual native trial only) opens the
  read-only HojaBoardDiagnosticsDialog; the tray layout checks count it;
- at board start in the dual trial the approved kit ADB server is started
  in the background (digest checked by the broker first), so a restart
  needs only USB + the phone's classroom server.
Every other mode is byte-for-byte the hockey launcher. Compiled only with
NATIVE_DUAL_NATIVE_PAIR.
"""
import sys
from pathlib import Path

out = Path(sys.argv[1])
src = out / "native-launch.hockey.cs"
s = src.read_text(encoding="utf-8-sig").replace("\r\n", "\n")


def once(anchor, replacement, what):
    global s
    assert s.count(anchor) == 1, what
    s = s.replace(anchor, replacement, 1)


DUAL = ('File.Exists(Path.Combine(root,"dual-transport-trial.flag"))'
        '&&!File.Exists(Path.Combine(root,"usb-only-trial.flag"))'
        '&&!File.Exists(Path.Combine(root,"hockey-candidate.flag"))')

# 1. Pairing tray item opens the teacher pairing dialog (unchanged entry).
anchor = "                using(var dialog=new HojaNativePairDialog(multigamePipe))dialog.ShowDialog(this);\n"
once(anchor, """#if NATIVE_DUAL_NATIVE_PAIR
                if(%s){
                    using(var pair=new HojaDualNativePairDialog(root,()=>HojaHockeyEmbeddedBroker.Materialize(root)))pair.ShowDialog(this);
                    return;
                }
#endif
""" % DUAL + anchor, "multigame tray pairing anchor")

# 2. Separate admin diagnostics tray item (dual native trial with multigame only).
anchor = "        boardTrayMenu.Items.Add(new ToolStripSeparator());\n        boardTrayMenu.Items.Add(boardTrayExit);\n"
once(anchor, """#if NATIVE_DUAL_NATIVE_PAIR
        if(DualNativeDiagnosticsTray()){
            var diagnostics=new ToolStripMenuItem("관리자 진단");
            diagnostics.Click+=(s,e)=>{
                RestoreBoardFromTray();
                using(var d=new HojaBoardDiagnosticsDialog(root,()=>HojaHockeyEmbeddedBroker.Materialize(root)))d.ShowDialog(this);
            };
            boardTrayMenu.Items.Add(diagnostics);
        }
#endif
""" + anchor, "tray separator anchor")
anchor = "    void ConfigureBoardTray(){\n"
once(anchor, """    bool DualNativeDiagnosticsTray(){return File.Exists(Path.Combine(root,"multigame-candidate.flag"))&&%s;}
""" % DUAL + anchor, "tray method anchor")

# 3. Tray layout self-check counts the diagnostics item.
anchor = 'trayCount==(hockeyTray?5:4),"Hoja tray available");'
once(anchor, 'trayCount==(hockeyTray?5:4)+(DualNativeDiagnosticsTray()?1:0),"Hoja tray available");', "tray count check")

# 4. Board start in the dual trial: approved kit ADB server in the background.
anchor = '                    multigamePipe=new HojaNativePipe(core,MultigameBoardDocument,exe,Path.Combine(root,"dual-native-profile"),null,true,HojaHockeyEmbeddedBroker.Verify);\n'
once(anchor, anchor + """#if NATIVE_DUAL_NATIVE_PAIR
                    if(HojaBoardSetup.Paired(root))HojaBoardSetup.EnsureAdbServerInBackground(root,exe);
#endif
""", "dual broker start anchor")

assert s.count("HojaDualNativePairDialog") == 1 and s.count("HojaBoardDiagnosticsDialog") == 1
(out / "native-launch.dualpair.cs").write_text(s, encoding="utf-8")
print("DUAL_NATIVE_PAIR_LAUNCHER_SOURCE_READY pairing tray item reused, admin diagnostics item added")
