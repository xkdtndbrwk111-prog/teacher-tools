"""Patch pinned native launcher source; never mutate the release archive.
Candidate only; intentionally requires the isolated field flag.
"""
import hashlib,sys,subprocess
from pathlib import Path
src=Path(sys.argv[1]);out=Path(sys.argv[2])
repo=src.resolve().parents[2]
raw=subprocess.check_output(['git','-C',str(repo),'cat-file','blob','HEAD:tools/webview-lab/native-launch.cs'])
assert hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\0"+raw).hexdigest()=="c93bd0af8284f36a66c1d6aea34f814e7f27a50b"
s=raw.decode("utf-8-sig").replace("\r\n","\n")
def replace(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b,1)
replace("    readonly WebView2 browser=new WebView2();","    readonly WebView2 browser=new WebView2();\n#if NATIVE_MULTIGAME_CANDIDATE\n    HojaNativePipe multigamePipe;\n#endif")
replace("            DisposeBoardTray();","""#if NATIVE_MULTIGAME_CANDIDATE
            if(multigamePipe!=null){multigamePipe.Dispose();multigamePipe=null;}
#endif
            DisposeBoardTray();""")
replace("        boardTrayMenu.Items.Add(boardTrayOpen);","""        boardTrayMenu.Items.Add(boardTrayOpen);
#if NATIVE_MULTIGAME_CANDIDATE
        if(File.Exists(Path.Combine(root,"multigame-candidate.flag"))){
            var connect=new ToolStripMenuItem("멀티게임 메인 서버 연결");
            connect.Click+=(s,e)=>{
                if(multigamePipe==null){MessageBox.Show(this,"서버 연결 모듈을 확인하세요.","호자보드");return;}
                RestoreBoardFromTray();
                using(var dialog=new HojaNativePairDialog(multigamePipe))dialog.ShowDialog(this);
            };
            boardTrayMenu.Items.Add(connect);
        }
#endif""")
replace("        core.Settings.AreHostObjectsAllowed=false;core.Settings.IsWebMessageEnabled=false;","""        core.Settings.AreHostObjectsAllowed=false;core.Settings.IsWebMessageEnabled=false;
#if NATIVE_MULTIGAME_CANDIDATE
        // This opt-in is only in the unsigned isolated overlay. Production
        // release files remain unchanged; no auto-enable or web pairing.
        if(File.Exists(Path.Combine(root,"multigame-candidate.flag"))){
            try{
                string exe=Path.Combine(AppDomain.CurrentDomain.BaseDirectory,"hoja-board-native-candidate.exe");
                multigamePipe=new HojaNativePipe(core,MultigameBoardDocument,exe,Path.Combine(root,"multigame-native-profile"));
                core.Settings.IsWebMessageEnabled=true;
            }catch(Exception ex){ServerLog("native-multigame.log","Native bridge unavailable "+ex.GetType().Name);}
        }
#endif""")
anchor="    [STAThread] static int Main(string[] args){"
replace(anchor,"""#if NATIVE_MULTIGAME_CANDIDATE
    static bool MultigameBoardDocument(string raw){
        if(FieldProviderPolicy.BoardDocument(raw,Origin))return true;
        // Only the existing wallpaper viewport inset form, never arbitrary queries.
        return raw!=null&&System.Text.RegularExpressions.Regex.IsMatch(raw,@"\\A"+System.Text.RegularExpressions.Regex.Escape(Origin)+@"/\\?inset=\\d{1,4},\\d{1,4},\\d{1,4},\\d{1,4}\\z");
    }
#endif
"""+anchor)
replace('Require(boardTray!=null&&boardTray.Visible&&boardTray.Icon!=null&&boardTrayMenu.Items.Count==3,"Hoja tray available");',"""#if NATIVE_MULTIGAME_CANDIDATE
        bool candidateTray=File.Exists(Path.Combine(root,"multigame-candidate.flag"));
        Require(boardTray!=null&&boardTray.Visible&&boardTray.Icon!=null&&boardTrayMenu.Items.Count==(candidateTray?4:3),"Hoja tray available");
        if(candidateTray)Require(boardTrayMenu.Items[1].Text=="멀티게임 메인 서버 연결"&&boardTrayMenu.Items[0]==boardTrayOpen&&boardTrayMenu.Items[3]==boardTrayExit,"multigame tray layout");
#else
        Require(boardTray!=null&&boardTray.Visible&&boardTray.Icon!=null&&boardTrayMenu.Items.Count==3,"Hoja tray available");
#endif""")
identity_anchor='        // Explicit isolated update fixture: exercise actual dashboard memo persistence.'
replace(identity_anchor,"""#if NATIVE_MULTIGAME_CANDIDATE
        if(Environment.GetEnvironmentVariable("GITHUB_ACTIONS")=="true"&&File.Exists(Path.Combine(root,"multigame-ci-smoke.flag"))){
            Require(multigamePipe!=null,"multigame bridge missing");
            Require(await core.ExecuteScriptAsync(@"(()=>{window.__nativeOverlayProbe=null;chrome.webview.addEventListener('message',e=>{if(e.data?.kind==='hoja-native-reply'&&e.data.id>=9100000)window.__nativeOverlayProbe=e.data;});return !!window.HojaNativeRoomAdapter&&!!window.HojaRoomQR&&!!window.HojaRoomWorkspace;})()")=="true","multigame scripts missing");
            bool identity=false;
            for(int probe=0;probe<20&&!identity;probe++){
                await core.ExecuteScriptAsync("chrome.webview.postMessage(JSON.stringify({kind:'hoja-native-request',id:"+(9100000+probe)+",op:'identity',args:{}}))");
                await Task.Delay(300);
                identity=await core.ExecuteScriptAsync("window.__nativeOverlayProbe?.ok===true&&window.__nativeOverlayProbe?.data?.paired===false")=="true";
            }
            Require(identity,"actual dashboard native identity");
            File.WriteAllText(Path.Combine(root,"multigame-ci-smoke.result"),"PASS actual 75 native server + dashboard + rebuilt launcher + unpaired broker");
        }
#endif
"""+identity_anchor)
out.write_text(s,encoding="utf-8")
