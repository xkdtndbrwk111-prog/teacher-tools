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
out.write_text(s,encoding="utf-8")
