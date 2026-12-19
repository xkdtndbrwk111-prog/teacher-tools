"""Air hockey layer on top of the pinned 76 launcher patch. Candidate only.

Input: the output of tools/multigame76/patch_native_launcher.py (unchanged).
Output folder receives:
  native-launch.hockey.cs   launcher with a second, separate hockey bridge
  hockey-webview-pipe.cs    HojaNativePipe copy with its own message channel
  hockey-embedded-broker.cs HojaEmbeddedBroker copy with its own resource/path
  hockey-pair-dialog.cs     HojaNativePairDialog copy bound to the hockey pipe
The 76 sources are copied by exact unique replacement so TLS pin, pairing,
command journal and room/revision checks stay in the Go broker unchanged.
Everything new is behind NATIVE_HOCKEY_CANDIDATE and hockey-candidate.flag.
"""
import sys
from pathlib import Path

src, outdir = Path(sys.argv[1]), Path(sys.argv[2])
here = Path(__file__).resolve().parent
m76 = here.parents[1] / "multigame76"
outdir.mkdir(parents=True, exist_ok=True)


def edit(text, pairs, name):
    for a, b in pairs:
        assert text.count(a) == 1, (name, a[:80])
        text = text.replace(a, b, 1)
    return text


def read(p):
    return p.read_text(encoding="utf-8-sig").replace("\r\n", "\n")


# --- separate pipe: distinct class, message kinds, embedded-broker check and open policy
pipe = edit(read(m76 / "native-webview-pipe.cs"), [
    ("internal sealed class HojaNativePipe : IDisposable {", "internal sealed class HojaHockeyPipe : IDisposable {"),
    ("public HojaNativePipe(CoreWebView2 c,", "public HojaHockeyPipe(CoreWebView2 c,"),
    ('!Object.Equals(d["kind"],"hoja-native-request")', '!Object.Equals(d["kind"],"hoja-hockey-native-request")'),
    ('kind="hoja-native-reply"', 'kind="hoja-hockey-native-reply"'),
    ("  if(dualTrial)verifyTrial(exe);else HojaEmbeddedBroker.Verify(exe);", "  if(dualTrial)verifyTrial(exe);else HojaHockeyEmbeddedBroker.Verify(exe);"),
    # Own paired event: the 76 Puzzle Bubble bootstrap must not re-initialize on hockey pairing.
    ("window.dispatchEvent(new Event('hoja-native-paired'))", "window.dispatchEvent(new Event('hoja-hockey-native-paired'))"),
    ('window.dispatchEvent(new Event(\\"hoja-native-paired\\"))', 'window.dispatchEvent(new Event(\\"hoja-hockey-native-paired\\"))'),
    ('case "open-linked":return LinkedRoster(a,"puzzle-bubble",22)||(dualTrial&&LinkedRoster(a,"air-hockey",22));', 'case "open-linked":return LinkedRoster(a,"air-hockey",22);'),
    # Hockey candidate contract: even 2..22 seats (Go validOpenGame), fixed 90 s. Nothing else may open.
    ('''#if NATIVE_EMBEDDED_BROKER
   case "open":return (((Keys(a,"seats","durationMs"))||(dualTrial&&Keys(a,"game","seats","durationMs")&&Object.Equals(a["game"],"puzzle-bubble")))&&Int(a["seats"],2,22)&&Int(a["durationMs"],10000,300000))||(dualTrial&&Keys(a,"game","seats","durationMs")&&Object.Equals(a["game"],"air-hockey")&&Int(a["seats"],2,22)&&(int)a["seats"]%2==0&&Int(a["durationMs"],90000,90000));
#else''', '''#if NATIVE_EMBEDDED_BROKER
   case "open":return Keys(a,"game","seats","durationMs")&&Object.Equals(a["game"],"air-hockey")&&Int(a["seats"],2,22)&&(int)a["seats"]%2==0&&Int(a["durationMs"],90000,90000);
#else'''),
], "pipe")
assert "hoja-native-re" not in pipe
# Result review contract and job-bound broker are inherited unchanged from the 76 pipe.
assert pipe.count('case "confirm-result-review":') == 1 and pipe.count("JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE") == 2
(outdir / "hockey-webview-pipe.cs").write_text(pipe, encoding="utf-8")

broker = edit(read(m76 / "native-embedded-broker.cs"), [
    ("internal static class HojaEmbeddedBroker {", "internal static class HojaHockeyEmbeddedBroker {"),
    ('const string Resource="Hoja.NativeBoard.Broker";', 'const string Resource="Hoja.NativeBoard.HockeyBroker";'),
    ('string parent=Path.Combine(root,"multigame-native-broker");', 'string parent=Path.Combine(root,"hockey-native-broker");'),
    ('string exe=Path.Combine(dir,"hoja-board-native-candidate.exe");', 'string exe=Path.Combine(dir,"hoja-board-hockey-candidate.exe");'),
    ('Path.GetFileName(exe)!="hoja-board-native-candidate.exe"', 'Path.GetFileName(exe)!="hoja-board-hockey-candidate.exe"'),
    ('Path.GetFileName(parent)!="multigame-native-broker"', 'Path.GetFileName(parent)!="hockey-native-broker"'),
], "broker")
(outdir / "hockey-embedded-broker.cs").write_text(broker, encoding="utf-8")

dialog = read(m76 / "native-pair-dialog.cs")
assert dialog.count("HojaNativePairDialog") == 2 and dialog.count("HojaNativePipe") == 2
dialog = dialog.replace("HojaNativePairDialog", "HojaHockeyPairDialog").replace("HojaNativePipe", "HojaHockeyPipe")
(outdir / "hockey-pair-dialog.cs").write_text(dialog, encoding="utf-8")

# --- launcher
s = read(src)
HFLAG = 'Path.Combine(root,"hockey-candidate.flag")'
s = edit(s, [
    ("    HojaNativePipe multigamePipe;\n", "    HojaNativePipe multigamePipe;\n#if NATIVE_HOCKEY_CANDIDATE\n    HojaHockeyPipe hockeyPipe;\n#endif\n"),
    ("            if(multigamePipe!=null){multigamePipe.Dispose();multigamePipe=null;}\n",
     "            if(multigamePipe!=null){multigamePipe.Dispose();multigamePipe=null;}\n#if NATIVE_HOCKEY_CANDIDATE\n            if(hockeyPipe!=null){hockeyPipe.Dispose();hockeyPipe=null;}\n#endif\n"),
    # Tray entry exists only when the kit/teacher already wrote the flag: no web or default enabling.
    ("        boardTrayMenu.Items.Add(new ToolStripSeparator());\n        boardTrayMenu.Items.Add(boardTrayExit);",
     """#if NATIVE_HOCKEY_CANDIDATE
        if(File.Exists(""" + HFLAG + """)){
            var hockey=new ToolStripMenuItem("에어하키 메인 서버 연결");
            hockey.Click+=(s,e)=>{
                if((Control.ModifierKeys&Keys.Shift)==Keys.Shift){
                    if(MessageBox.Show(this,"에어하키 시험 기능을 끌까요? 경기를 종료한 뒤 호자보드를 다시 시작하세요.","호자보드",MessageBoxButtons.YesNo)==DialogResult.Yes){try{File.Delete(""" + HFLAG + """);}catch(Exception){MessageBox.Show(this,"설정을 변경할 수 없습니다.","호자보드");}}return;
                }
                if(hockeyPipe==null){MessageBox.Show(this,"에어하키 서버 연결 모듈을 확인하세요.","호자보드");return;}
                RestoreBoardFromTray();
                using(var dialog=new HojaHockeyPairDialog(hockeyPipe))dialog.ShowDialog(this);
            };
            boardTrayMenu.Items.Add(hockey);
        }
#endif
        boardTrayMenu.Items.Add(new ToolStripSeparator());
        boardTrayMenu.Items.Add(boardTrayExit);"""),
    ("""            }catch(Exception ex){ServerLog("native-multigame.log","Native bridge unavailable "+ex.GetType().Name);}
        }
#endif""", """            }catch(Exception ex){ServerLog("native-multigame.log","Native bridge unavailable "+ex.GetType().Name);}
        }
#if NATIVE_HOCKEY_CANDIDATE
        // Separate opt-in, separate broker binary, profile and message channel.
        if(File.Exists(""" + HFLAG + """)){
            try{
                string hexe=HojaHockeyEmbeddedBroker.Materialize(root);
                hockeyPipe=new HojaHockeyPipe(core,MultigameBoardDocument,hexe,Path.Combine(root,"hockey-native-profile"));
                await core.AddScriptToExecuteOnDocumentCreatedAsync("if(window===top&&location.origin==='http://127.0.0.1:17439'&&location.pathname==='/')Object.defineProperty(window,'__hojaHockeyCandidate',{value:true,writable:false,configurable:false});");
                core.Settings.IsWebMessageEnabled=true;
            }catch(Exception ex){ServerLog("native-hockey.log","Hockey bridge unavailable "+ex.GetType().Name);}
        }
#endif
#endif"""),
    ('Require(boardTray!=null&&boardTray.Visible&&boardTray.Icon!=null&&boardTrayMenu.Items.Count==4,"Hoja tray available");\n        if(candidateTray)Require(boardTrayMenu.Items[1].Text=="멀티게임 메인 서버 연결"&&boardTrayMenu.Items[0]==boardTrayOpen&&boardTrayMenu.Items[3]==boardTrayExit,"multigame tray layout");',
     """#if NATIVE_HOCKEY_CANDIDATE
        bool hockeyTray=File.Exists(""" + HFLAG + """);int trayCount=boardTrayMenu.Items.Count;
        Require(boardTray!=null&&boardTray.Visible&&boardTray.Icon!=null&&trayCount==(hockeyTray?5:4),"Hoja tray available");
        if(candidateTray)Require(boardTrayMenu.Items[1].Text=="멀티게임 메인 서버 연결"&&boardTrayMenu.Items[0]==boardTrayOpen&&boardTrayMenu.Items[trayCount-1]==boardTrayExit,"multigame tray layout");
        if(hockeyTray)Require(boardTrayMenu.Items[2].Text=="에어하키 메인 서버 연결"&&boardTrayMenu.Items[trayCount-1]==boardTrayExit,"hockey tray layout");
#else
        Require(boardTray!=null&&boardTray.Visible&&boardTray.Icon!=null&&boardTrayMenu.Items.Count==4,"Hoja tray available");
        if(candidateTray)Require(boardTrayMenu.Items[1].Text=="멀티게임 메인 서버 연결"&&boardTrayMenu.Items[0]==boardTrayOpen&&boardTrayMenu.Items[3]==boardTrayExit,"multigame tray layout");
#endif"""),
], "launcher")

# --- Explicit isolated single-owner USB/relay trial.
# Do not create two managers for one class. Require multigame flag and
# NO hockey flag. Invalid flag combination starts neither broker.
s = edit(s, [
    ('''        if(File.Exists(Path.Combine(root,"multigame-candidate.flag"))){
            try{
                string exe=HojaEmbeddedBroker.Materialize(root);
                multigamePipe=new HojaNativePipe(core,MultigameBoardDocument,exe,Path.Combine(root,"multigame-native-profile"));''',
     '''        bool dualTrial=File.Exists(Path.Combine(root,"dual-transport-trial.flag"));
        bool hockeyTrial=File.Exists(Path.Combine(root,"hockey-candidate.flag"));
        if(File.Exists(Path.Combine(root,"multigame-candidate.flag"))&&(!dualTrial||!hockeyTrial)){
            try{
                string exe;
                if(dualTrial){
                    exe=HojaHockeyEmbeddedBroker.Materialize(root);
                    multigamePipe=new HojaNativePipe(core,MultigameBoardDocument,exe,Path.Combine(root,"dual-native-profile"),null,true,HojaHockeyEmbeddedBroker.Verify);
                }else{
                    exe=HojaEmbeddedBroker.Materialize(root);
                    multigamePipe=new HojaNativePipe(core,MultigameBoardDocument,exe,Path.Combine(root,"multigame-native-profile"));
                }'''),
    ('await core.AddScriptToExecuteOnDocumentCreatedAsync("if(window===top&&location.origin===\'http://127.0.0.1:17439\'&&location.pathname===\'/\')Object.defineProperty(window,\'__hojaReleasePilot\',{value:true,writable:false,configurable:false});");',
     '''if(dualTrial)await core.AddScriptToExecuteOnDocumentCreatedAsync("if(window===top&&location.origin==='http://127.0.0.1:17439'&&location.pathname==='/')Object.defineProperty(window,'__hojaDualTransportTrial',{value:true,writable:false,configurable:false});");
                await core.AddScriptToExecuteOnDocumentCreatedAsync("if(window===top&&location.origin==='http://127.0.0.1:17439'&&location.pathname==='/')Object.defineProperty(window,'__hojaReleasePilot',{value:true,writable:false,configurable:false});");'''),
    ('''        if(File.Exists(Path.Combine(root,"hockey-candidate.flag"))){
            try{
                string hexe=HojaHockeyEmbeddedBroker.Materialize(root);''',
     '''        if(!dualTrial&&File.Exists(Path.Combine(root,"hockey-candidate.flag"))){
            try{
                string hexe=HojaHockeyEmbeddedBroker.Materialize(root);'''),
], "dual-single-owner")

ci = (here / "hockey-ci-steps.cs.txt").read_text(encoding="utf-8")
anchor = "        // Explicit isolated update fixture: exercise actual dashboard memo persistence."
s = edit(s, [(anchor, "#if NATIVE_HOCKEY_CANDIDATE\n" + ci + "\n#endif\n" + anchor)], "ci")
(outdir / "native-launch.hockey.cs").write_text(s, encoding="utf-8")
print("HOCKEY_LAUNCHER_SOURCES_READY separate flag, pipe channel, broker resource and profile")
