"""USB-only isolated trial layer on top of the dual/hockey launcher patch. NOT RELEASE.

Inputs : <hockey-out-dir> (output of patch_hockey_launcher.py) <multigame76 native-webview-pipe.cs>
Outputs: <hockey-out-dir>/native-launch.usbonly.cs and usbonly-webview-pipe.cs

Behaviour:
  usb-only-trial.flag alone (plus multigame-candidate.flag) starts the SAME
  single-owner dual UI path (same broker binary, same Allowed() surface, same
  verifier) but passes --usb-only-trial and the separate
  usb-only-native-profile directory. minimal-* (cloud) operations are not
  allowed by the host. usb-only + dual (or hockey) flag => neither starts.
  Without usb-only-trial.flag the launcher is byte-for-byte the dual one
  except for the added flag checks, so the dual mode is unchanged.
"""
import sys
from pathlib import Path

out, pipe_src = Path(sys.argv[1]), Path(sys.argv[2])


def edit(text, pairs, name):
    for a, b in pairs:
        assert text.count(a) == 1, (name, a[:90])
        text = text.replace(a, b, 1)
    return text


def read(p):
    return p.read_text(encoding="utf-8-sig").replace("\r\n", "\n")


pipe = edit(read(pipe_src), [
    ("readonly bool dualTrial;", "readonly bool dualTrial,usbOnlyTrial;"),
    ("Action<string> diagnostic=null,bool dualTrial=false,Action<string> verifyTrial=null) {\n  this.dualTrial=dualTrial;",
     "Action<string> diagnostic=null,bool dualTrial=false,Action<string> verifyTrial=null,bool usbOnlyTrial=false) {\n  if(usbOnlyTrial&&!dualTrial)throw new InvalidOperationException(\"usb-only trial requires isolated trial host\");\n  this.dualTrial=dualTrial;this.usbOnlyTrial=usbOnlyTrial;"),
    ('case "minimal-refresh":return dualTrial&&Keys(a);', 'case "minimal-refresh":return dualTrial&&!usbOnlyTrial&&Keys(a);'),
    ('case "minimal-action":return dualTrial&&Keys(a,"roomId","action")', 'case "minimal-action":return dualTrial&&!usbOnlyTrial&&Keys(a,"roomId","action")'),
    ('Arguments="--profile \\""+profile+"\\""+(dualTrial?" --dual-trial":"")',
     'Arguments="--profile \\""+profile+"\\""+(usbOnlyTrial?" --usb-only-trial":dualTrial?" --dual-trial":"")'),
], "pipe")
assert pipe.count("--usb-only-trial") == 1 and pipe.count("--dual-trial") == 1
(out / "usbonly-webview-pipe.cs").write_text(pipe, encoding="utf-8")

s = edit(read(out / "native-launch.hockey.cs"), [
    ('''        bool dualTrial=File.Exists(Path.Combine(root,"dual-transport-trial.flag"));
        bool hockeyTrial=File.Exists(Path.Combine(root,"hockey-candidate.flag"));
        if(File.Exists(Path.Combine(root,"multigame-candidate.flag"))&&(!dualTrial||!hockeyTrial)){''',
     '''        bool usbOnlyTrial=File.Exists(Path.Combine(root,"usb-only-trial.flag"));
        bool dualFlag=File.Exists(Path.Combine(root,"dual-transport-trial.flag"));
        bool hockeyTrial=File.Exists(Path.Combine(root,"hockey-candidate.flag"));
        // usb-only reuses the single-owner trial UI; any combination with the
        // dual or separate hockey flag is ambiguous and starts no broker.
        bool trialConflict=usbOnlyTrial&&(dualFlag||hockeyTrial);
        bool dualTrial=dualFlag||usbOnlyTrial;
        if(File.Exists(Path.Combine(root,"multigame-candidate.flag"))&&!trialConflict&&(!dualTrial||!hockeyTrial)){'''),
    ('multigamePipe=new HojaNativePipe(core,MultigameBoardDocument,exe,Path.Combine(root,"dual-native-profile"),null,true,HojaHockeyEmbeddedBroker.Verify);',
     'multigamePipe=new HojaNativePipe(core,MultigameBoardDocument,exe,Path.Combine(root,usbOnlyTrial?"usb-only-native-profile":"dual-native-profile"),null,true,HojaHockeyEmbeddedBroker.Verify,usbOnlyTrial);'),
    ('''        if(!dualTrial&&File.Exists(Path.Combine(root,"hockey-candidate.flag"))){''',
     '''        if(!dualTrial&&!trialConflict&&File.Exists(Path.Combine(root,"hockey-candidate.flag"))){'''),
], "launcher")
# Separate host-only flag: legacy and dual bootstrap behaviour is unchanged.
s = edit(s, [
    ('''                if(dualTrial)await core.AddScriptToExecuteOnDocumentCreatedAsync("if(window===top&&location.origin==='http://127.0.0.1:17439'&&location.pathname==='/')Object.defineProperty(window,'__hojaDualTransportTrial',{value:true,writable:false,configurable:false});");''',
     '''                if(usbOnlyTrial)await core.AddScriptToExecuteOnDocumentCreatedAsync("if(window===top&&location.origin==='http://127.0.0.1:17439'&&location.pathname==='/')Object.defineProperty(window,'__hojaUSBOnlyTrial',{value:true,writable:false,configurable:false});");
                if(dualTrial)await core.AddScriptToExecuteOnDocumentCreatedAsync("if(window===top&&location.origin==='http://127.0.0.1:17439'&&location.pathname==='/')Object.defineProperty(window,'__hojaDualTransportTrial',{value:true,writable:false,configurable:false});");'''),
], "usb-only bootstrap flag")
(out / "native-launch.usbonly.cs").write_text(s, encoding="utf-8")
print("USB_ONLY_LAUNCHER_SOURCES_READY explicit flag, separate profile, no cloud host operations")
