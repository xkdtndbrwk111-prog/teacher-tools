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
                if((Control.ModifierKeys&Keys.Shift)==Keys.Shift){
                    if(MessageBox.Show(this,"시험 기능을 끌까요? 경기를 종료한 뒤 호자보드를 다시 시작하세요.","호자보드",MessageBoxButtons.YesNo)==DialogResult.Yes){try{File.Delete(Path.Combine(root,"multigame-candidate.flag"));}catch(Exception){MessageBox.Show(this,"설정을 변경할 수 없습니다.","호자보드");}}return;
                }
                if(multigamePipe==null){MessageBox.Show(this,"서버 연결 모듈을 확인하세요.","호자보드");return;}
                RestoreBoardFromTray();
                using(var dialog=new HojaNativePairDialog(multigamePipe))dialog.ShowDialog(this);
            };
            boardTrayMenu.Items.Add(connect);
        }else{
            var enable=new ToolStripMenuItem("멀티게임 시험 기능 켜기");
            enable.Click+=(s,e)=>{
                if(MessageBox.Show(this,"퍼즐버블 시험 기능을 켤까요? 호자보드를 완전히 종료한 뒤 다시 실행하면 적용됩니다.","호자보드",MessageBoxButtons.YesNo,MessageBoxIcon.Question)==DialogResult.Yes){
                    try{File.WriteAllText(Path.Combine(root,"multigame-candidate.flag"),"teacher-opt-in");}catch(Exception){MessageBox.Show(this,"시험 기능을 켤 수 없습니다.","호자보드");}
                }
            };
            boardTrayMenu.Items.Add(enable);
        }
#endif""")
replace("        core.Settings.AreHostObjectsAllowed=false;core.Settings.IsWebMessageEnabled=false;","""        core.Settings.AreHostObjectsAllowed=false;core.Settings.IsWebMessageEnabled=false;
#if NATIVE_MULTIGAME_CANDIDATE
        // This opt-in is only in the unsigned isolated overlay. Production
        // release files remain unchanged; no auto-enable or web pairing.
        if(File.Exists(Path.Combine(root,"multigame-candidate.flag"))){
            try{
                string exe=HojaEmbeddedBroker.Materialize(root);
                multigamePipe=new HojaNativePipe(core,MultigameBoardDocument,exe,Path.Combine(root,"multigame-native-profile"));
                await core.AddScriptToExecuteOnDocumentCreatedAsync("if(window===top&&location.origin==='http://127.0.0.1:17439'&&location.pathname==='/')Object.defineProperty(window,'__hojaReleasePilot',{value:true,writable:false,configurable:false});");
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
        Require(boardTray!=null&&boardTray.Visible&&boardTray.Icon!=null&&boardTrayMenu.Items.Count==4,"Hoja tray available");
        if(candidateTray)Require(boardTrayMenu.Items[1].Text=="멀티게임 메인 서버 연결"&&boardTrayMenu.Items[0]==boardTrayOpen&&boardTrayMenu.Items[3]==boardTrayExit,"multigame tray layout");
#else
        Require(boardTray!=null&&boardTray.Visible&&boardTray.Icon!=null&&boardTrayMenu.Items.Count==3,"Hoja tray available");
#endif""")
replace("    [STAThread] static int Main(string[] args){","""#if NATIVE_MULTIGAME_CANDIDATE
    async Task MultigameWait(CoreWebView2 core,string exp,string stage){
        for(int n=0;n<100;n++){if(await core.ExecuteScriptAsync(exp)=="true")return;await Task.Delay(200);}
        throw new IOException("multigame DOM stage "+stage);
    }
    async Task MultigameClick(CoreWebView2 core,string label,bool qr=false){
        string target=new System.Web.Script.Serialization.JavaScriptSerializer().Serialize(label);
        string selector=qr?".rw-qr button":".hoja-room-workspace button";
        string search="[...document.querySelectorAll('"+selector+"')].find(x=>!x.disabled&&x.textContent.trim()==="+target+")";
        await MultigameWait(core,"!!("+search+")","button "+label);
        Require(await core.ExecuteScriptAsync("(()=>{const b="+search+";if(!b)return false;b.click();return true})()")=="true","multigame click "+label);
    }
#endif
    [STAThread] static int Main(string[] args){""")
identity_anchor='        // Explicit isolated update fixture: exercise actual dashboard memo persistence.'
replace(identity_anchor,"""#if NATIVE_MULTIGAME_CANDIDATE
        if(Environment.GetEnvironmentVariable("GITHUB_ACTIONS")=="true"&&File.Exists(Path.Combine(root,"multigame-ci-paired.flag"))){
            bool realHost=File.Exists(Path.Combine(root,"multigame-ci-real-host.flag"));
            var infoPath=realHost?Environment.GetEnvironmentVariable("HOJA_CI_REAL_HOST_INFO"):Path.Combine(root,"multigame-ci-fixture.json");
            var fixture=new System.Web.Script.Serialization.JavaScriptSerializer().Deserialize<System.Collections.Generic.Dictionary<string,string>>(File.ReadAllText(infoPath));
            bool stairs=realHost&&fixture.ContainsKey("game")&&fixture["game"]=="infinite-stairs";
            bool fish=realHost&&fixture.ContainsKey("game")&&fixture["game"]=="fish-bread";
            bool dance=realHost&&fixture.ContainsKey("game")&&fixture["game"]=="dance";
            bool coop=fish||dance;
            bool linkedFixture=realHost&&fixture.ContainsKey("linkedRoster")&&fixture["linkedRoster"]=="true";
            string seats=realHost&&fixture.ContainsKey("seats")?fixture["seats"]:"2";
            Require(seats=="20"&&!coop&&!stairs||seats=="2"||seats=="4"&&fish,"invalid test seats");
            Require(multigamePipe!=null,"multigame bridge missing");
            if(mode=="window"){
                await Task.Delay(1000);
                await multigamePipe.PairRequest(fixture["endpoint"],fixture["pin"],fixture["code"]);
                bool denied=false;try{await multigamePipe.PairClaim();}catch(InvalidOperationException){denied=true;}
                Require(denied,"pair claim before teacher approval");
                if(realHost){File.WriteAllText(infoPath+".approval-request","yes");for(int n=0;n<100&&!File.Exists(infoPath+".approved");n++)await Task.Delay(100);Require(File.Exists(infoPath+".approved"),"P5 admin approval timeout");}
                else File.WriteAllText(infoPath+".approved","yes");
                await multigamePipe.PairClaim();
            }
            await MultigameWait(core,"!!window.HojaMultigameTransport?.roomWorkspace","paired transport");
            Require(await core.ExecuteScriptAsync(@"(()=>{const d=document.getElementById('hojaGameChooser');if(!d)return false;if(!d.open)d.showModal();return true})()")=="true","actual chooser unavailable");
            if(mode=="window"){
                await MultigameWait(core,"[...document.querySelectorAll('.hoja-room-workspace button')].some(x=>!x.disabled&&x.textContent==='방 만들기')","home");
                await MultigameClick(core,"방 만들기");
                await MultigameWait(core,"!!document.querySelector('[data-rw-open]')","setup");
                Require(await core.ExecuteScriptAsync(@"(()=>{const inputs=[...document.querySelectorAll('.hoja-room-workspace input[type=number]')];if(inputs.length!==2)return false;inputs[0].value='90';inputs[0].dispatchEvent(new Event('input',{bubbles:true}));inputs[1].value='25';inputs[1].dispatchEvent(new Event('input',{bubbles:true}));return true})()")=="true","actual setup inputs");
                if(coop){
                    await MultigameClick(core,fish?"붕어빵 가게":"댄스 게임");
                    await MultigameClick(core,seats+"인 협동");
                    await MultigameWait(core,"document.querySelector('.hoja-room-workspace')?.textContent.includes('정원 전원이 접속해야 시작')","cooperative setup");
                }else if(stairs){
                    await MultigameClick(core,"무한의 계단");
                    Require(await core.ExecuteScriptAsync(@"(()=>{const inputs=[...document.querySelectorAll('.hoja-room-workspace input[type=number]')];return inputs[0].value==='40'&&inputs[0].disabled&&inputs[1].value==='25'})()")=="true","stairs setup duration");
                }else if(realHost)Require(await core.ExecuteScriptAsync("(()=>{const inputs=[...document.querySelectorAll('.hoja-room-workspace input[type=number]')];inputs[0].value='"+(seats=="20"?"90":"30")+"';inputs[0].dispatchEvent(new Event('input',{bubbles:true}));inputs[1].value='"+(linkedFixture?seats:seats=="20"?"20":"25")+"';inputs[1].dispatchEvent(new Event('input',{bubbles:true}));return true})()")=="true","real duration and capacity");
                if(linkedFixture){
                    await MultigameWait(core,"document.querySelectorAll('.hoja-room-workspace input[type=checkbox]').length===25","linked roster selection");
                    for(int i=0;i<int.Parse(seats);i++)Require(await core.ExecuteScriptAsync("(()=>{const c=document.querySelectorAll('.hoja-room-workspace input[type=checkbox]')["+i+"];if(!c||c.checked||c.disabled)return false;c.click();return true})()")=="true","select bubble participant");
                }
                await MultigameWait(core,"document.querySelector('[data-rw-open]')?.disabled===false","open enabled");
                Require(await core.ExecuteScriptAsync("document.querySelector('[data-rw-open]').click();true")=="true","open click");
                await MultigameClick(core,"입장 대기실 준비");
                await MultigameClick(core,"우리 반 접속 QR");
                await MultigameWait(core,"!!document.querySelector('.rw-qr canvas')&&document.querySelector('.rw-qr canvas').width>=200","QR canvas");
                if(realHost){var data=await core.ExecuteScriptAsync("document.querySelector('.rw-qr canvas').toDataURL('image/png')");File.WriteAllText(infoPath+".qr.json",data);}
                await MultigameClick(core,"닫기",true);
                if(realHost&&seats=="20")await MultigameWait(core,"document.querySelectorAll('.rw-groups .rw-student').length===20&&!document.querySelector('.rw-groups').textContent.includes('재접속 대기')","all twenty connected before start");
                await MultigameClick(core,"준비 완료");
                await MultigameClick(core,"경기 시작");
            }
            if(realHost){
                await MultigameWait(core,coop?"!!document.querySelector('.rw-time')&&document.querySelector('.rw-time').textContent!=='--:--'&&document.querySelectorAll('.rw-groups .rw-student.cooperating').length==="+seats+"&&document.querySelector('.rw-shared-metrics')?.textContent.includes('공동 성과')":stairs?"!!document.querySelector('.rw-time')&&document.querySelector('.rw-time').textContent!=='--:--'&&document.querySelectorAll('.rw-student.racing').length===2":"!!document.querySelector('.rw-time')&&document.querySelector('.rw-time').textContent!=='--:--'&&document.querySelectorAll('.rw-student.alive').length==="+seats,"real live student tiles");
                if(linkedFixture)await MultigameWait(core,"document.querySelector('.rw-groups')?.textContent.includes('가상학생가')&&document.querySelector('.rw-groups')?.textContent.includes('가상학생나')","verified live names");
                File.WriteAllText(infoPath+".playing","yes");
                if(stairs){await MultigameWait(core,"[...document.querySelectorAll('.rw-student.racing small')].some(x=>parseInt(x.textContent,10)>0&&x.textContent.includes('층'))","real live floor");File.WriteAllText(infoPath+".floor","yes");}
            }else await MultigameWait(core,"document.querySelector('.rw-time')?.textContent==='01:27'&&document.querySelectorAll('.rw-student').length===2&&document.querySelector('.rw-student.out')?.textContent.includes('3점')","live student tiles");
            await MultigameClick(core,"접속 QR");
            await MultigameWait(core,"!!document.querySelector('.rw-qr canvas')&&document.querySelector('.rw-qr')?.textContent.includes('기존 참가 학생 재접속 전용')","rejoin QR");
            await MultigameClick(core,"닫기",true);
            if(realHost){
                bool complete=false;string resultCheck=coop?"document.querySelector('.hoja-room-workspace')?.textContent.includes('서버 결과 저장 확인')&&document.querySelector('.rw-shared-metrics')?.textContent.includes('최종 공동 성과')&&document.querySelectorAll('.rw-groups .rw-student.finished').length==="+seats+"&&!document.querySelector('.hoja-room-workspace').textContent.includes('최종 점수 · 점수순')":stairs?"document.querySelector('.hoja-room-workspace')?.textContent.includes('서버 결과 저장 확인')&&document.querySelector('.hoja-room-workspace')?.textContent.includes('최종 순위')&&document.querySelectorAll('.rw-student.finished').length===2&&[...document.querySelectorAll('.rw-student.finished small')].every(x=>x.textContent.includes('층')||x.textContent.includes('재접속 대기'))":"document.querySelector('.hoja-room-workspace')?.textContent.includes('서버 결과 저장 확인')&&document.querySelector('.hoja-room-workspace')?.textContent.includes('최종 점수 · 점수순')&&document.querySelectorAll('.rw-groups .rw-student').length==="+seats;for(int n=0;n<850&&!complete;n++){complete=await core.ExecuteScriptAsync(resultCheck)=="true";if(!complete)await Task.Delay(200);}
                Require(complete,"actual final result display");
                if(linkedFixture)await MultigameWait(core,"document.querySelector('.rw-groups')?.textContent.includes('가상학생가')&&document.querySelector('.rw-groups')?.textContent.includes('가상학생나')&&document.querySelector('.hoja-room-workspace')?.textContent.includes('최종 점수 · 점수순')","verified final names");
                File.WriteAllText(infoPath+".results","yes");
                File.WriteAllText(Path.Combine(root,"multigame-ci-smoke.result"),"PASS actual Windows dashboard + actual P5 + actual game host + QR-decoded synthetic students + durable final display");
            }else File.WriteAllText(Path.Combine(root,"multigame-ci-smoke.result"),"PASS actual dashboard DOM controls, paired broker, QR canvas, student tiles and mode restart against TLS wire fixture");
        }
        if(Environment.GetEnvironmentVariable("GITHUB_ACTIONS")=="true"&&File.Exists(Path.Combine(root,"multigame-release-off.flag"))){
            Require(multigamePipe==null&&!Directory.Exists(Path.Combine(root,"multigame-native-broker")),"default-off broker must not start or extract");
            Require(await core.ExecuteScriptAsync("typeof window.HojaNativeRoomAdapter==='undefined'&&typeof window.HojaRoomWorkspace==='undefined'&&!!document.getElementById('hojaGameChooser')")=="true","default-off legacy dashboard");
            File.WriteAllText(Path.Combine(root,"multigame-ci-smoke.result"),"PASS release default off, legacy dashboard intact");
        }
        if(Environment.GetEnvironmentVariable("GITHUB_ACTIONS")=="true"&&File.Exists(Path.Combine(root,"multigame-ci-smoke.flag"))&&!File.Exists(Path.Combine(root,"multigame-ci-paired.flag"))&&!File.Exists(Path.Combine(root,"multigame-release-off.flag"))){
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
