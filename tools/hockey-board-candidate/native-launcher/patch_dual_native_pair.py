"""P4 native dual pairing layer (R2) on top of patch_hockey_launcher.py output. NOT RELEASE.

Input : <hockey-out-dir> containing native-launch.hockey.cs
Output: <hockey-out-dir>/native-launch.dualpair.cs

In the dual school trial (dual-transport-trial.flag, no usb-only flag) the
existing tray item "멀티게임 메인 서버 연결" opens HojaDualNativePairDialog,
which runs the launcher's OWN embedded, digest-verified hockey broker with
--dual-native-pair. The LAN HojaNativePairDialog is unreachable in dual mode
anyway (the pipe refuses pair-request when dualTrial). Tray layout and item
count are unchanged; every other mode is byte-for-byte the hockey launcher.
Compiled only with NATIVE_DUAL_NATIVE_PAIR.
"""
import sys
from pathlib import Path

out = Path(sys.argv[1])
src = out / "native-launch.hockey.cs"
s = src.read_text(encoding="utf-8-sig").replace("\r\n", "\n")
anchor = "                using(var dialog=new HojaNativePairDialog(multigamePipe))dialog.ShowDialog(this);\n"
assert s.count(anchor) == 1, "multigame tray pairing anchor"
s = s.replace(anchor, """#if NATIVE_DUAL_NATIVE_PAIR
                if(File.Exists(Path.Combine(root,"dual-transport-trial.flag"))&&!File.Exists(Path.Combine(root,"usb-only-trial.flag"))&&!File.Exists(Path.Combine(root,"hockey-candidate.flag"))){
                    using(var pair=new HojaDualNativePairDialog(root,()=>HojaHockeyEmbeddedBroker.Materialize(root)))pair.ShowDialog(this);
                    return;
                }
#endif
""" + anchor, 1)
assert s.count("HojaDualNativePairDialog") == 1
(out / "native-launch.dualpair.cs").write_text(s, encoding="utf-8")
print("DUAL_NATIVE_PAIR_LAUNCHER_SOURCE_READY tray item reused, layout unchanged")
