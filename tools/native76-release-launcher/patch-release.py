"""Generate release-shape launcher from exact audited field patch; no field activation or new CI pairing hooks."""
import subprocess,sys
from pathlib import Path
source,out=map(Path,sys.argv[1:3])
here=Path(__file__).resolve().parent
temp=out.with_suffix(".field.cs")
subprocess.run([sys.executable,str(here.parent/"multigame76/patch_native_launcher.py"),str(source),str(temp)],check=True)
s=temp.read_text(encoding="utf-8");temp.unlink()
def span(a,b,repl):
    global s
    assert s.count(a)==1 and s.count(b)==1,(a,b)
    i=s.index(a);j=s.index(b,i);assert j>i
    s=s[:i]+repl+s[j:]
span('        if(File.Exists(Path.Combine(root,"multigame-candidate.flag"))){\n            var connect=','\n#endif\n        boardTrayMenu.Items.Add(new ToolStripSeparator());','''        var connect=new ToolStripMenuItem("멀티게임 메인 서버 연결");
        connect.Click+=(sender,eventArgs)=>{
            if(multigamePipe==null){MessageBox.Show(this,"서버 연결 모듈을 확인하세요.","호자보드");return;}
            RestoreBoardFromTray();
            using(var dialog=new HojaNativePairDialog(multigamePipe))dialog.ShowDialog(this);
        };
        boardTrayMenu.Items.Add(connect);''')
span('        // This opt-in is only in the unsigned isolated overlay. Production','\n#endif\n', '') if False else None
a='        // This opt-in is only in the unsigned isolated overlay. Production'
i=s.index(a);j=s.index('\n#endif',i)
s=s[:i]+'''        // Enabled in the release-shaped binary; connection is native teacher-approved only.
        try{
            string exe=HojaEmbeddedBroker.Materialize(root);
            multigamePipe=new HojaNativePipe(core,MultigameBoardDocument,exe,Path.Combine(root,"multigame-native-profile"));
            await core.AddScriptToExecuteOnDocumentCreatedAsync("if(window===top&&location.origin==='http://127.0.0.1:17439'&&location.pathname==='/')Object.defineProperty(window,'__hojaReleasePilot',{value:true,writable:false,configurable:false});");
            core.Settings.IsWebMessageEnabled=true;
        }catch(Exception ex){ServerLog("native-multigame.log","Native bridge unavailable "+ex.GetType().Name);}'''+s[j:]
span('#if NATIVE_MULTIGAME_CANDIDATE\n    async Task MultigameWait','    [STAThread] static int Main(string[] args){','')
span('#if NATIVE_MULTIGAME_CANDIDATE\n        if(Environment.GetEnvironmentVariable("GITHUB_ACTIONS")=="true"&&File.Exists(Path.Combine(root,"multigame-ci-paired.flag")))','        // Explicit isolated update fixture: exercise actual dashboard memo persistence.','''#if NATIVE_MULTIGAME_CANDIDATE
        if(multigamePipe!=null)Require(await core.ExecuteScriptAsync("!!window.HojaDualNativeAdapter&&!!window.HojaDualWorkspace&&!!window.HojaRoomQR")=="true","multigame release dashboard identity");
#endif
''')
a='        bool candidateTray=File.Exists(Path.Combine(root,"multigame-candidate.flag"));\n'
assert s.count(a)==1;s=s.replace(a,'')
assert s.count('if(candidateTray)Require(')==1;s=s.replace('if(candidateTray)Require(','Require(')
for bad in ('multigame-candidate.flag','multigame-ci-paired.flag','multigame-ci-real-host.flag','multigame-release-off.flag','multigame-ci-smoke.flag','HOJA_CI_REAL_HOST_INFO','MultigameClick','MultigameWait','시험 기능 켜기'):
    assert bad not in s,bad
out.write_text(s,encoding="utf-8")
print("PASS release-shaped launcher source: teacher native pairing only; new multigame CI hooks absent")
