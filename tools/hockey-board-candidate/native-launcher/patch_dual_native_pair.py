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
                if(%s){OpenDualPairDialog(false,false);return;}
#endif
""" % DUAL + anchor, "multigame tray pairing anchor")

# 2. Separate admin diagnostics tray item (dual native trial with multigame only).
anchor = "        boardTrayMenu.Items.Add(new ToolStripSeparator());\n        boardTrayMenu.Items.Add(boardTrayExit);\n"
once(anchor, """#if NATIVE_DUAL_NATIVE_PAIR
        if(DualNativeDiagnosticsTray()){
            var diagnostics=new ToolStripMenuItem("관리자 진단");
            diagnostics.Click+=(s,e)=>{
                RestoreBoardFromTray();
                using(var d=new HojaBoardDiagnosticsDialog(root,()=>HojaHockeyEmbeddedBroker.Materialize(root))){d.OpenCodeEntry=()=>OpenDualPairDialog(true,false);d.ShowDialog(this);}
            };
            boardTrayMenu.Items.Add(diagnostics);
            var unregister=new ToolStripMenuItem("이 PC 등록 정보 삭제");
            unregister.Click+=(s,e)=>{RestoreBoardFromTray();UnregisterThisPc();};
            boardTrayMenu.Items.Add(unregister);
        }
#endif
""" + anchor, "tray separator anchor")
anchor = "    void ConfigureBoardTray(){\n"
once(anchor, """    bool DualNativeDiagnosticsTray(){return File.Exists(Path.Combine(root,"multigame-candidate.flag"))&&%s;}
    // Field fix 2026-12-19: a registration committed while the board runs is
    // used at once. The paired broker starts over the same pipe and the page
    // re-initializes; no board restart, nothing re-sent.
    async Task<bool> ActivateDualAfterRegistration(string why){
        try{
            if(multigamePipe==null){HojaBoardSetup.Log(root,"pair: activate skipped (no bridge) via "+why);return false;}
            // Future page loads see the registration (backup marker); the open
            // page learns it from the 'hoja-native-paired' event below.
            if(HojaBoardSetup.Paired(root)){try{phoneFlagScripts.Add(await browser.CoreWebView2.AddScriptToExecuteOnDocumentCreatedAsync(HojaBoardSetup.PhoneRegisteredScript));}catch(Exception ex){HojaBoardSetup.Log(root,"pair: page flag error "+ex.GetType().Name);}}
            bool ok=await multigamePipe.ActivatePaired();
            HojaBoardSetup.Log(root,"pair: paired broker started after registration via "+why+" identity="+(ok?"ok":"unavailable")+"; board page notified");
            return ok;
        }catch(Exception ex){HojaBoardSetup.Log(root,"pair: activate error "+ex.GetType().Name);return false;}
    }
    // One registration dialog for every entry: the board's '등록' button and
    // phone notice (USB request, auto start), the tray item (USB request), and
    // admin diagnostics (code entry fallback). Started on commit, inside the
    // dialog (not on close); on close only if the commit path did not run it.
    bool pairDialogOpen;
    void OpenDualPairDialog(bool codeEntry,bool autoStart){
        if(pairDialogOpen)return;
        pairDialogOpen=true;
        try{
            bool wasPaired=HojaBoardSetup.Paired(root);
            using(var pair=new HojaDualNativePairDialog(root,()=>HojaHockeyEmbeddedBroker.Materialize(root),codeEntry)){
                pair.AutoStart=autoStart&&!wasPaired;
                pair.AfterCommit=()=>ActivateDualAfterRegistration("dialog-commit");
                pair.ShowDialog(this);
                if(!wasPaired&&!pair.BoardStarted&&HojaBoardSetup.Paired(root)){var _=ActivateDualAfterRegistration("dialog-close");}
            }
        }finally{pairDialogOpen=false;}
    }
    // Board page '등록' (card under 멀티게임 or the phone notice): one fixed
    // message from the board document only; it can only open the native
    // dialog, which asks the phone. The phone approval gates registration.
    void OnBoardRegisterRequest(object sender,CoreWebView2WebMessageReceivedEventArgs e){
        try{
            if(!MultigameBoardDocument(e.Source))return;
            string raw;try{raw=e.TryGetWebMessageAsString();}catch{return;}
            if(raw!=HojaBoardSetup.BoardRegisterMessage)return;
            if(pairDialogOpen||HojaBoardSetup.Paired(root))return;
            HojaBoardSetup.Log(root,"pair: register requested on the board");
            BeginInvoke((Action)(()=>{RestoreBoardFromTray();OpenDualPairDialog(false,true);}));
        }catch(Exception ex){HojaBoardSetup.Log(root,"pair: register request error "+ex.GetType().Name);}
    }
    // Paired broker could not verify the phone connection server (field
    // 2026-12-20): one plain message per board run; the broker is started
    // again on the next board request, nothing is killed.
    int adbNoticeShown;
    void BoardBrokerStage(string stage){
        if(stage!="ADB_FOREIGN"&&stage!="ADB_NOT_APPROVED"&&stage!="USB_HOLD")return;
        if(System.Threading.Interlocked.Exchange(ref adbNoticeShown,1)==1)return;
        try{BeginInvoke((Action)(()=>MessageBox.Show(this,HojaBoardSetup.Message(stage),"호자보드",MessageBoxButtons.OK,MessageBoxIcon.Information)));}catch{}
    }
    HojaPhoneAttachWatcher phoneWatch;
    async void NotifyHojaPhoneAttached(){
        try{
            if(IsDisposed||pairDialogOpen||HojaBoardSetup.Paired(root))return;
            var core=browser.CoreWebView2;
            if(core!=null&&MultigameBoardDocument(core.Source))await core.ExecuteScriptAsync("window.dispatchEvent(new Event('hoja-phone-attached'))");
            HojaBoardSetup.Log(root,"phone watch: board notice shown");
        }catch(Exception ex){HojaBoardSetup.Log(root,"phone watch: notice error "+ex.GetType().Name);}
    }
    readonly System.Collections.Generic.List<string> phoneFlagScripts=new System.Collections.Generic.List<string>();
    // "이 PC 등록 정보 삭제" (PO 2026-12-20): one confirmation, the paired
    // broker is stopped and held, only the registration files in
    // dual-native-profile are removed (HojaBoardSetup.DeleteRegistration), the
    // page flag is withdrawn and the page reloads unpaired. Local only: no
    // message to the phone or P5; the user's .android key folder is never touched.
    async void UnregisterThisPc(){
        const string title="호자보드";
        try{
            if(HojaBoardSetup.RegistrationPaths(root).Count==0){MessageBox.Show(this,HojaBoardSetup.UnregisterNoneText,title);return;}
            if(!HojaBoardSetup.ConfirmUnregister(this))return;
            HojaBoardSetup.Log(root,"unregister: confirmed on PC");
            bool held=false;
            if(multigamePipe!=null){
                held=multigamePipe.HoldForUnregister();
                if(!held){HojaBoardSetup.Log(root,"unregister: board busy");MessageBox.Show(this,HojaBoardSetup.Message("PROFILE_LOCK"),title);return;}
                HojaBoardSetup.Log(root,"unregister: paired broker stopped");
            }
            // C# 5: no await in finally; DeleteRegistration does not throw.
            string stage="UNREGISTER_FAILED";
            try{stage=HojaBoardSetup.DeleteRegistration(root);}catch(Exception ex){HojaBoardSetup.Log(root,"unregister: delete error "+ex.GetType().Name);}
            if(stage==null){foreach(var id in phoneFlagScripts){try{browser.CoreWebView2.RemoveScriptToExecuteOnDocumentCreated(id);}catch{}}phoneFlagScripts.Clear();}
            if(held)await multigamePipe.ResumeAfterUnregister(stage==null);
            HojaBoardSetup.Log(root,"unregister: "+(stage??"done"));
            MessageBox.Show(this,stage==null?HojaBoardSetup.UnregisterDoneText:stage=="PROFILE_LOCK"?HojaBoardSetup.Message("PROFILE_LOCK"):stage=="NONE"?HojaBoardSetup.UnregisterNoneText:HojaBoardSetup.UnregisterFailText,title);
        }catch(Exception ex){HojaBoardSetup.Log(root,"unregister: error "+ex.GetType().Name);try{MessageBox.Show(this,HojaBoardSetup.UnregisterFailText,title);}catch{}}
    }
    // CI only (GITHUB_ACTIONS + ci-activate-after-pair.flag): the kit smoke
    // writes the profile while the board runs, then the trigger; the same
    // post-registration path as the dialog runs. Never active in the field.
    async void DualCiRegistrationWatch(){
        bool wasPaired=HojaBoardSetup.Paired(root);
        for(int n=0;n<1200&&!IsDisposed;n++){
            if(File.Exists(Path.Combine(root,"ci-pair-committed.trigger"))){
                if(!wasPaired&&HojaBoardSetup.Paired(root))await ActivateDualAfterRegistration("ci");
                else HojaBoardSetup.Log(root,"pair: ci trigger ignored (paired at start or profile incomplete)");
                return;
            }
            await Task.Delay(100);
        }
    }
""" % DUAL + anchor, "tray method anchor")

# 3. Tray layout self-check counts the diagnostics and delete-registration items.
anchor = 'trayCount==(hockeyTray?5:4),"Hoja tray available");'
once(anchor, 'trayCount==(hockeyTray?5:4)+(DualNativeDiagnosticsTray()?2:0),"Hoja tray available");', "tray count check")

# 4. Board start in the dual trial: approved kit ADB server in the background;
#    broker stage lines (fixed NATIVE_BOARD_UNAVAILABLE codes, fixed USB stage
#    names "usb: <stage>" from NATIVE_BOARD_USB) and broker exit
#    go to the non-secret board-pair.log; CI-only registration watch (see above).
anchor = '                    multigamePipe=new HojaNativePipe(core,MultigameBoardDocument,exe,Path.Combine(root,"dual-native-profile"),null,true,HojaHockeyEmbeddedBroker.Verify);\n'
once(anchor, """#if NATIVE_DUAL_NATIVE_PAIR
                    multigamePipe=new HojaNativePipe(core,MultigameBoardDocument,exe,Path.Combine(root,"dual-native-profile"),x=>{if(x.StartsWith("NATIVE_BOARD_UNAVAILABLE ",StringComparison.Ordinal)){HojaBoardSetup.Log(root,"board: broker "+x.Substring(25));BoardBrokerStage(x.Substring(25));}else if(x.StartsWith("NATIVE_BOARD_USB ",StringComparison.Ordinal))HojaBoardSetup.Log(root,"usb: "+x.Substring(17));else if(x=="child EOF")HojaBoardSetup.Log(root,"board: broker exited");},true,HojaHockeyEmbeddedBroker.Verify);
                    if(HojaBoardSetup.Paired(root)){HojaBoardSetup.EnsureAdbServerInBackground(root,exe);phoneFlagScripts.Add(await core.AddScriptToExecuteOnDocumentCreatedAsync(HojaBoardSetup.PhoneRegisteredScript));}
                    if(Environment.GetEnvironmentVariable("GITHUB_ACTIONS")=="true"&&File.Exists(Path.Combine(root,"ci-activate-after-pair.flag")))DualCiRegistrationWatch();
                    core.WebMessageReceived+=OnBoardRegisterRequest;
                    {string brokerExe=exe;phoneWatch=new HojaPhoneAttachWatcher(root,()=>brokerExe,()=>BeginInvoke((Action)NotifyHojaPhoneAttached));phoneWatch.Start();}
#else
""" + anchor + """#endif
""", "dual broker start anchor")

assert s.count("new HojaDualNativePairDialog(") == 1 and s.count("OpenDualPairDialog(") == 4 and s.count("HojaBoardSetup.PhoneRegisteredScript") == 2 and s.count("UnregisterThisPc()") == 2 and s.count("HojaDualNativePairDialog") == 1 and s.count("ActivateDualAfterRegistration(") == 4 and s.count("HojaBoardDiagnosticsDialog") == 1
(out / "native-launch.dualpair.cs").write_text(s, encoding="utf-8")
print("DUAL_NATIVE_PAIR_LAUNCHER_SOURCE_READY pairing tray item reused, admin diagnostics item added")
