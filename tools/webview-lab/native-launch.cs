using System;
using System.Diagnostics;
using System.Drawing;
using System.IO;
using System.Net;
using System.Runtime.InteropServices;
using System.Text;
using System.Threading.Tasks;
using System.Windows.Forms;
using Microsoft.Web.WebView2.Core;
using Microsoft.Web.WebView2.WinForms;

// Phase 3A research launcher. This executable accepts only the CI isolation root.
// The existing server remains a separate process. No production profile or updater access.
internal sealed class NativeBoardLaunch : Form {
#if NATIVE_ONLINE_PILOT
    const string Origin="http://127.0.0.1:17439";
    const string FieldGameOrigin="https://xkdtndbrwk111-prog.github.io";
#elif NATIVE_SHARE_LAB
    const string Origin="http://127.0.0.1:17451";
    const string FieldGameOrigin="http://127.0.0.1:4189";
#else
    const string Origin="http://127.0.0.1:17449";
#endif
#if NATIVE_ONLINE_PILOT
    static string Release,DisplayVersion;
#else
    const string Release="2026-11-25-V1.66.43-STABLE-PILOT";
    const string DisplayVersion="1.66.43";
#endif
    readonly string root,runtime,mode,modeFile,stopFile,resultFile;
    readonly WebView2 browser=new WebView2();
    readonly bool startOwned;
    readonly string migrationSource,updateToken;
    readonly bool migrationImportOnly,migrationVerifyPromoted;
    string updateJournal;
    bool migrationFirst,migrationServing;
    int migrationBinaryRequests;
    string migrationProfile,migrationMarker;
    Process ownedServer;
    IntPtr ownedJob=IntPtr.Zero;
    readonly object logLock=new object();
    readonly Timer heartbeat=new Timer();
    bool published,closing; int exitCode=1; long ownedWindow;
    Rectangle lastBounds;
#if NATIVE_FIELD_PILOT
    Process ownedBrowserProcess;
    int heartbeatPublishFailures,displayRefreshFailures;
    bool displayProbeDirty=true,audioProbeDirty;
    DateTime nextDisplayProbeUtc=DateTime.MinValue;
    bool rendererRecoveryActive;
    DateTime lastRendererRecoveryUtc=DateTime.MinValue;
    NotifyIcon boardTray;
    ContextMenuStrip boardTrayMenu;
    ToolStripMenuItem boardTrayOpen,boardTrayExit;
    System.Drawing.Icon boardBrandIcon;
    bool desktopLayerActive;
    [StructLayout(LayoutKind.Sequential)] struct DesktopWindowPos{public IntPtr hwnd,after;public int x,y,cx,cy;public uint flags;}
    [DllImport("user32.dll")] static extern IntPtr GetWindow(IntPtr h,uint cmd);
#endif
    bool webFullscreen;
    Rectangle fullscreenRestoreBounds;
    FormWindowState fullscreenRestoreState;
    FormBorderStyle fullscreenRestoreBorder;
    bool fullscreenRestoreTopMost;
    [DllImport("user32.dll",SetLastError=true)] static extern bool SetWindowPos(IntPtr h,IntPtr after,int x,int y,int w,int height,uint flags);
    [DllImport("user32.dll",EntryPoint="GetWindowLongW")] static extern int GetWindowLong(IntPtr h,int index);
    [DllImport("user32.dll",EntryPoint="SetWindowLongW")] static extern int SetWindowLong(IntPtr h,int index,int value);
    [DllImport("user32.dll")] static extern bool IsIconic(IntPtr h);
    [StructLayout(LayoutKind.Sequential)] struct JobBasic {
        public long PerProcessUserTimeLimit,PerJobUserTimeLimit;
        public uint LimitFlags;
        public UIntPtr MinimumWorkingSetSize,MaximumWorkingSetSize;
        public uint ActiveProcessLimit;
        public UIntPtr Affinity;
        public uint PriorityClass,SchedulingClass;
    }
    [StructLayout(LayoutKind.Sequential)] struct JobIo {
        public ulong ReadOperationCount,WriteOperationCount,OtherOperationCount,ReadTransferCount,WriteTransferCount,OtherTransferCount;
    }
    [StructLayout(LayoutKind.Sequential)] struct JobExtended {
        public JobBasic BasicLimitInformation;
        public JobIo IoInfo;
        public UIntPtr ProcessMemoryLimit,JobMemoryLimit,PeakProcessMemoryUsed,PeakJobMemoryUsed;
    }
    [DllImport("kernel32.dll",SetLastError=true,CharSet=CharSet.Unicode)] static extern IntPtr CreateJobObject(IntPtr attributes,string name);
    [DllImport("kernel32.dll",SetLastError=true)] static extern bool SetInformationJobObject(IntPtr job,int infoClass,ref JobExtended info,uint length);
    [DllImport("kernel32.dll",SetLastError=true)] static extern bool AssignProcessToJobObject(IntPtr job,IntPtr process);
    [DllImport("kernel32.dll",SetLastError=true)] static extern bool CloseHandle(IntPtr handle);
    void PrepareOwnedJob(){
        ownedJob=CreateJobObject(IntPtr.Zero,null);
        if(ownedJob==IntPtr.Zero)throw new System.ComponentModel.Win32Exception(Marshal.GetLastWin32Error(),"create owned job");
        var info=new JobExtended();info.BasicLimitInformation.LimitFlags=0x2000; // KILL_ON_JOB_CLOSE
        if(!SetInformationJobObject(ownedJob,9,ref info,(uint)Marshal.SizeOf(typeof(JobExtended))))
            throw new System.ComponentModel.Win32Exception(Marshal.GetLastWin32Error(),"configure owned job");
    }
    [DllImport("user32.dll")] static extern uint GetWindowThreadProcessId(IntPtr h,out uint pid);
    [DllImport("user32.dll")] static extern bool SetProcessDpiAwarenessContext(IntPtr value);
    NativeBoardLaunch(string root,string runtime,string mode,bool startOwned,string migrationSource,string updateToken,bool migrationImportOnly=false,bool migrationVerifyPromoted=false){
        this.migrationImportOnly=migrationImportOnly;this.migrationVerifyPromoted=migrationVerifyPromoted;
        this.updateToken=updateToken;
        this.startOwned=startOwned;this.migrationSource=migrationSource;
        this.root=root;this.runtime=runtime;this.mode=mode;
        modeFile=Path.Combine(runtime,"board-mode.json");
        stopFile=Path.Combine(root,"native-launch.stop");
        resultFile=Path.Combine(root,"native-launch.result");
#if NATIVE_FIELD_PILOT
        Text="HOJA WebView2 Field Pilot - isolated data / NOT production";
#else
        Text="HOJA native launcher lab";
#endif
        StartPosition=FormStartPosition.Manual;
        Screen screen=TargetScreen();
        Bounds=mode=="wallpaper"?screen.Bounds:new Rectangle(screen.WorkingArea.X+40,screen.WorkingArea.Y+40,Math.Min(1000,screen.WorkingArea.Width-80),Math.Min(700,screen.WorkingArea.Height-80));
        if(mode=="wallpaper"){FormBorderStyle=FormBorderStyle.None;ShowInTaskbar=false;}
#if NATIVE_FIELD_PILOT
        Bounds=screen.Bounds;FormBorderStyle=FormBorderStyle.None;TopMost=false;lastBounds=screen.Bounds;
        ShowInTaskbar=false;
        ConfigureBoardTray();
#endif
        browser.Dock=DockStyle.Fill;Controls.Add(browser);
        Shown+=async(s,e)=>{try{await StartBoard();}catch(Exception ex){
#if NATIVE_FIELD_MIGRATION_TEST
            // Record exception type and phase for the disposable fixture only.
            ServerLog("native-migration-trace.log","FAIL "+ex.GetType().Name+": "+ex.Message);
#endif
            Finish(1,"FAIL "+ex.Message);
        }};
        FormClosing+=(s,e)=>{NativeShareInput.Stop();
#if NATIVE_FIELD_PILOT
            if(!closing&&published)exitCode=0;
#endif
        };
        FormClosed+=(s,e)=>{heartbeat.Stop();RemoveOwnedMode();
#if NATIVE_FIELD_PILOT
            DisposeBoardTray();
#endif
        };
        heartbeat.Interval=1000;heartbeat.Tick+=(s,e)=>{try{
            if(File.Exists(stopFile)){Finish(0,"PASS native close "+mode);return;}
            if(startOwned&&ownedServer!=null&&ownedServer.HasExited){Finish(1,"FAIL owned server exited");return;}
#if NATIVE_FIELD_PILOT
            if(!IsIconic(Handle)&&(displayProbeDirty||DateTime.UtcNow>=nextDisplayProbeUtc||Bounds!=lastBounds)){
                displayProbeDirty=false;RefreshDisplayBounds();
                nextDisplayProbeUtc=DateTime.UtcNow.AddSeconds(displayRefreshFailures==0?5:1);
            }
            if(audioProbeDirty&&published){audioProbeDirty=false;NotifyAudioTopology();}
#else
            if(mode=="wallpaper"&&!IsIconic(Handle)){
                Rectangle next=TargetScreen().Bounds;
                if(next!=lastBounds){if(!SetWindowPos(Handle,IntPtr.Zero,next.X,next.Y,next.Width,next.Height,0x0014))throw new IOException("display resize");lastBounds=next;}
            }
#endif
            #if NATIVE_FIELD_PILOT
            RefreshModeHeartbeat();
            ConsumeOpenExisting();
            if(FieldSmokeAllowed()){
                string crashProbe=Path.Combine(root,"field-renderer-crash.trigger");
                if(File.Exists(crashProbe)){
                    File.Delete(crashProbe);
                    InjectRendererCrash();
                }
            }
            #else
            Publish();
            #endif
#if NATIVE_SHARE_LAB
#if !NATIVE_FIELD_PILOT
            string bookProbe=Path.Combine(root,"book-ui-test.fixture");
            if(mode=="window"&&File.Exists(bookProbe)){File.Delete(bookProbe);VerifyBookUi();}
            string meetingProbe=Path.Combine(root,"meeting-ui-test.fixture");
            if(mode=="window"&&File.Exists(meetingProbe)){File.Delete(meetingProbe);VerifyMeetingUi();}
            string mediaProbe=Path.Combine(root,"media-ui-test.fixture");
            if(mode=="window"&&File.Exists(mediaProbe)){File.Delete(mediaProbe);VerifyMediaUi();}
            if(mode=="wallpaper"){
                string pause=Path.Combine(root,"share-helper-stop.fixture");
                if(File.Exists(pause)){File.Delete(pause);NativeShareInput.Stop();}
                ConsumeShareRestart();
                string uiProbe=Path.Combine(root,"share-ui-test.fixture");
                if(File.Exists(uiProbe)){File.Delete(uiProbe);VerifyShareUi();}

            }
#else
            if(mode=="wallpaper")ConsumeShareRestart();
            string presentProbe=Path.Combine(root,"field-presentation-smoke.trigger");
            if(FieldSmokeAllowed()&&File.Exists(presentProbe)){
                File.Delete(presentProbe);DumpFieldPresentation();
            }
            string coinProbe=Path.Combine(root,"field-coin-smoke.trigger");
            if(FieldSmokeAllowed()&&File.Exists(coinProbe)){File.Delete(coinProbe);VerifyFieldCoins();}
#endif
#endif
        }catch(Exception ex){Finish(1,"FAIL heartbeat "+ex.Message);}};
    }
#if NATIVE_SHARE_LAB

    bool AllowedLocalMedia(string raw,string method){
        // Only an active, locally issued playback capability; never permit arbitrary loopback ports.
        if((method!="GET"&&method!="HEAD")||!File.Exists(Path.Combine(root,"media-write-fixture.flag")))return false;
        Uri u;if(!Uri.TryCreate(raw,UriKind.Absolute,out u)||u.Scheme!="http"||u.Host!="127.0.0.1"||u.Port==new Uri(Origin).Port||u.IsDefaultPort||u.UserInfo!=""||u.Query!=""||u.Fragment!="")return false;
        var m=System.Text.RegularExpressions.Regex.Match(u.AbsolutePath,@"\A/([a-f0-9]{32})/video\.mp4\z");
        if(!m.Success)return false;
        try{
            string media=Path.Combine(root,"local","TeacherToolsMedia"),play=Path.Combine(media,"playback"),dir=Path.Combine(play,m.Groups[1].Value),file=Path.Combine(dir,"port");
            foreach(string p in new[]{media,play,dir,file})if((File.GetAttributes(p)&FileAttributes.ReparsePoint)!=0)return false;
            if(File.Exists(Path.Combine(dir,"stop"))||new FileInfo(file).Length>16)return false;
            int port;return Int32.TryParse(File.ReadAllText(file).Trim(),out port)&&port==u.Port;
        }catch(IOException){return false;}catch(UnauthorizedAccessException){return false;}
    }
    bool bookUiTesting;
    async Task WaitBookUi(string expression,string label){
        var core=browser.CoreWebView2;
        for(int i=0;i<120;i++){
            if(await core.ExecuteScriptAsync(expression)=="true")return;
            await Task.Delay(100);
        }
        throw new IOException("Book UI timeout: "+label+" "+await core.ExecuteScriptAsync("JSON.stringify({open:window.__bookOpen,reply:window.__bookReply,status:window.__bookStatus,dialog:document.getElementById('ttMediaDialog').className})"));
    }
    void BookUiState(int page,int saved,int ack,bool valid,bool exit){
        var state=new System.Collections.Generic.Dictionary<string,object>{{"ready",true},{"closed",false},{"page",page},{"saved",saved},{"total",394},{"status","fixture"},{"manual",false},{"ack",ack},{"owned",true},{"visible",true},{"immersive",!exit},{"exitFull",exit},{"cleanControls",false},{"bookmarkValid",valid},{"seekFailed",false},{"seekPage",0},{"navigationMode","direct"}};
        string file=Path.Combine(root,"book-state-fixture.json"),tmp=file+".tmp";
        File.WriteAllText(tmp,new System.Web.Script.Serialization.JavaScriptSerializer().Serialize(state),new UTF8Encoding(false));
        if(File.Exists(file))File.Replace(tmp,file,null);else File.Move(tmp,file);
    }
    async void VerifyBookUi(){
        if(bookUiTesting)return;
        bookUiTesting=true;
        string result=Path.Combine(root,"book-ui-test.result");
        var core=browser.CoreWebView2;
        try{
            await core.ExecuteScriptAsync("(()=>{window.__bookFetch=window.fetch;window.__bookOpen=null;window.__bookReply=null;window.__bookStatus=null;window.__bookClose=false;window.fetch=async function(input,init){const p=String(input);if(p.startsWith('/api/book-reader/')&&init?.body){const x=JSON.parse(new TextDecoder().decode(Uint8Array.from(atob(init.body),c=>c.charCodeAt(0))));if(p.includes('/open'))window.__bookOpen=x;if(p.includes('/status'))window.__bookStatus=x;}const r=await window.__bookFetch.call(this,input,init);if(p.includes('/api/book-reader/status'))window.__bookReply=await r.clone().json();if(p.includes('/api/book-reader/close')&&r.ok)window.__bookClose=true;return r;};localStorage.setItem('tt-books-v1:mark:DAHbOZ_XOJI',JSON.stringify({page:125,at:1}));localStorage.removeItem('tt-books-v1:total:DAHbOZ_XOJI');document.getElementById('ttMediaOpen').click()})()");
            await WaitBookUi("!!document.querySelector('[data-media-tool=books]')","media menu");
            await core.ExecuteScriptAsync("document.querySelector('[data-media-tool=books]').click()");
            await WaitBookUi("!!document.querySelector('[data-book-id=DAHbOZ_XOJI] button')","book list");
            await core.ExecuteScriptAsync("document.querySelector('[data-book-id=DAHbOZ_XOJI] button').click()");
            await WaitBookUi("window.__bookOpen?.start===125&&window.__bookOpen.saved===125&&window.__bookOpen.interactive===true&&window.__bookOpen.layout.immersive===1&&window.__bookReply?.ok===true&&getComputedStyle(document.querySelector('#ttMediaDialog .mm-head')).display==='none'&&getComputedStyle(document.querySelector('#ttMediaDialog .mm-foot')).display==='none'","resume and automatic full-screen");
            BookUiState(2,2,0,false,false);
            await WaitBookUi("window.__bookReply?.page===2&&window.__bookReply.bookmarkValid===false&&JSON.parse(localStorage.getItem('tt-books-v1:mark:DAHbOZ_XOJI')).page===125","unconfirmed bookmark preserved");
            BookUiState(126,126,0,true,false);
            await WaitBookUi("JSON.parse(localStorage.getItem('tt-books-v1:mark:DAHbOZ_XOJI')).page===126","confirmed bookmark stored");
            BookUiState(126,126,0,true,true);
            await WaitBookUi("!document.getElementById('ttMediaDialog').classList.contains('mm-full')&&getComputedStyle(document.querySelector('#ttMediaDialog .mm-foot')).display!=='none'&&window.__bookStatus?.layout.immersive===0","reader Escape restores controls");
            BookUiState(126,126,0,true,false);
            await core.ExecuteScriptAsync("(()=>{const p=document.querySelector('#ttMediaDialog .mm-book-page');p.focus();p.value='200';p.dispatchEvent(new Event('input',{bubbles:true}));p.dispatchEvent(new KeyboardEvent('keydown',{key:'Enter',bubbles:true,cancelable:true}))})()");
            await WaitBookUi("window.__bookStatus?.command?.kind==='seek'&&window.__bookStatus.command.page===200&&window.__bookReply?.fixtureSeq===1","numeric seek request accepted");
            BookUiState(200,200,1,true,false);
            await WaitBookUi("JSON.parse(localStorage.getItem('tt-books-v1:mark:DAHbOZ_XOJI')).page===200&&document.querySelector('#ttMediaDialog .mm-book-page').value==='200'&&window.__bookReply?.ack===1&&window.__bookStatus?.command===null","seek acknowledged and saved");
            await core.ExecuteScriptAsync("document.getElementById('ttMediaClose').click()");
            await WaitBookUi("window.__bookClose===true&&!document.getElementById('ttMediaDialog').open","close session");
            File.Delete(Path.Combine(root,"book-state-fixture.json"));
            await core.ExecuteScriptAsync("window.__bookOpen=null;window.__bookReply=null;document.getElementById('ttMediaOpen').click()");
            await WaitBookUi("!!document.querySelector('[data-media-tool=books]')","reopen media");
            await core.ExecuteScriptAsync("document.querySelector('[data-media-tool=books]').click()");
            await WaitBookUi("!!document.querySelector('[data-book-id=DAHbOZ_XOJI] button')","reopen book list");
            await core.ExecuteScriptAsync("document.querySelector('[data-book-id=DAHbOZ_XOJI] button').click()");
            await WaitBookUi("window.__bookOpen?.start===200&&window.__bookOpen.saved===200&&window.__bookReply?.ok===true","reopen saved page");
            await core.ExecuteScriptAsync("document.getElementById('ttMediaClose').click()");
            await WaitBookUi("!document.getElementById('ttMediaDialog').open","final close");
            File.WriteAllText(result,"PASS actual native dashboard book UI: resume, hidden controls, unconfirmed/confirmed bookmark, Escape, seek ack, close and reopen (synthetic reader state)");
        }catch(Exception ex){File.WriteAllText(result,"FAIL "+ex.Message);}
        // Framework csc uses C# 5; await cannot appear in a finally block.
        try{await core.ExecuteScriptAsync("if(window.__bookFetch)window.fetch=window.__bookFetch");}catch{}
        bookUiTesting=false;
    }


    bool mediaUiTesting;
    async void VerifyMediaUi(){
        if(mediaUiTesting)return;mediaUiTesting=true;
        string result=Path.Combine(root,"media-ui-test.result");
        var core=browser.CoreWebView2;
        try{
            // Real locally generated WebM: no network and no downloaded copyrighted content.
            await core.ExecuteScriptAsync("(()=>{window.__mediaBlob=null;window.__mediaBlobError=null;(async()=>{try{const c=document.createElement('canvas');c.width=64;c.height=64;const x=c.getContext('2d'),s=c.captureStream(10),r=new MediaRecorder(s,{mimeType:'video/webm'}),chunks=[];r.ondataavailable=e=>{if(e.data.size)chunks.push(e.data)};r.onstop=()=>{s.getTracks().forEach(t=>t.stop());const f=new FileReader();f.onload=()=>window.__mediaBlob=f.result.split(',')[1];f.readAsDataURL(new Blob(chunks,{type:'video/webm'}))};r.start();let n=0;const t=setInterval(()=>{x.fillStyle=n++%2?'#137':'#eac';x.fillRect(0,0,64,64)},80);setTimeout(()=>{clearInterval(t);r.stop()},1200)}catch(e){window.__mediaBlobError=String(e)}})()})()");
            await WaitMeetingUi("typeof window.__mediaBlob==='string'&&window.__mediaBlob.length>50","generated WebM");
            string raw=await core.ExecuteScriptAsync("window.__mediaBlob");
            string encoded=new System.Web.Script.Serialization.JavaScriptSerializer().Deserialize<string>(raw);
            byte[] bytes=Convert.FromBase64String(encoded);
            Require(bytes.Length>50&&bytes.Length<1048576,"WebM fixture bounds");
            string lib=Path.Combine(root,"local","TeacherToolsMedia","library");
            File.WriteAllBytes(Path.Combine(lib,"LAB actual playback.webm"),bytes);
            await core.ExecuteScriptAsync("document.getElementById('ttMediaOpen').click()");
            await WaitMeetingUi("!!document.querySelector('[data-media-tool=youtube-downloader]')","downloader menu");
            await core.ExecuteScriptAsync("document.querySelector('[data-media-tool=youtube-downloader]').click()");
            await WaitMeetingUi("document.querySelector('[data-youtube-state]')?.textContent.includes('다운로드 준비 완료')&&[...document.querySelectorAll('[data-youtube-library] strong')].some(x=>x.textContent==='LAB actual playback')","media list and idle");
            await core.ExecuteScriptAsync("(()=>{const row=[...document.querySelectorAll('[data-youtube-library] .mm-book-row')].find(r=>r.querySelector('strong')?.textContent==='LAB actual playback');row.querySelector('button:last-child').click()})()");
            await WaitMeetingUi("(()=>{const v=document.querySelector('#ttMediaStage video');return !!v&&v.readyState>=2&&v.videoWidth===64&&v.videoHeight===64&&!v.error&&v.src.startsWith('http://127.0.0.1:')})()","actual decoded local WebM through private port");
            await core.ExecuteScriptAsync("document.getElementById('ttMediaClose').click()");
            await WaitMeetingUi("!document.getElementById('ttMediaDialog').open&&!document.querySelector('#ttMediaStage video')","offline video close");
            File.WriteAllText(result,"PASS native dashboard offline media library and actual generated WebM decode through original local worker, close");
        }catch(Exception ex){File.WriteAllText(result,"FAIL "+ex.Message);}
        mediaUiTesting=false;
    }
    bool meetingUiTesting;
    async Task WaitMeetingUi(string expression,string label){
        var core=browser.CoreWebView2;
        for(int i=0;i<100;i++){
            if(await core.ExecuteScriptAsync(expression)=="true")return;
            await Task.Delay(100);
        }
        throw new IOException("Meeting UI timeout: "+label+" "+await core.ExecuteScriptAsync("JSON.stringify({title:document.getElementById('ttMediaHeading').textContent,status:document.getElementById('ttMediaStatus').textContent,actions:document.getElementById('ttMediaActions').textContent})"));
    }
    async Task MeetingClick(string text){
        var js=new System.Web.Script.Serialization.JavaScriptSerializer().Serialize(text);
        var core=browser.CoreWebView2;
        Require(await core.ExecuteScriptAsync("(()=>{const b=[...document.querySelectorAll('#ttMediaDialog button')].find(x=>x.textContent.trim()==="+js+"&&!x.hidden&&!x.closest('[inert]'));if(!b)return false;b.click();return true})()")=="true","Meeting button "+text);
    }
    async Task OpenMeeting(bool settings){
        var core=browser.CoreWebView2;
        await core.ExecuteScriptAsync("document.getElementById('ttMediaOpen').click()");
        await WaitMeetingUi("!!document.querySelector('[data-media-tool=meeting] .mm-tile')","media home");
        await core.ExecuteScriptAsync("document.querySelector('[data-media-tool=meeting] .mm-tile').click()");
        await MeetingClick(settings?"개인화":"실행하기");
    }
    async void VerifyMeetingUi(){
        if(meetingUiTesting)return;meetingUiTesting=true;
        string result=Path.Combine(root,"meeting-ui-test.result");
        var core=browser.CoreWebView2;
        try{
            // Reset only the isolated test profile's meeting entry. Keep other stores untouched.
            await core.ExecuteScriptAsync("(()=>{window.__meetingSeed=false;const r=indexedDB.open('tt-multimedia-v1',1);r.onupgradeneeded=()=>r.result.createObjectStore('apps');r.onsuccess=()=>{const d=r.result,t=d.transaction('apps','readwrite');t.objectStore('apps').delete('meeting');t.oncomplete=()=>{d.close();window.__meetingSeed=true}}})()");
            await WaitMeetingUi("window.__meetingSeed===true","empty fixture");
            await OpenMeeting(false);
            await WaitMeetingUi("document.getElementById('ttMediaHeading').textContent.includes('회의 시작')&&[...document.querySelectorAll('#ttMediaActions button')].filter(x=>x.textContent.startsWith('애국가')).length===4&&!!document.querySelector('#ttMediaStage iframe[src*=\"canva.com\"]')","default opening and four anthem options");
            await MeetingClick("애국가 1절");
            await WaitMeetingUi("!!document.querySelector('#ttMediaStage iframe[src*=youtube]')","default anthem iframe");
            // Simulate provider events, not actual network/media playback.
            await core.ExecuteScriptAsync("(()=>{const f=document.querySelector('#ttMediaStage iframe');window.__meetingOld=f.contentWindow;const id=new URL(f.src).searchParams.get('widgetid');const emit=(source,origin,n)=>window.dispatchEvent(new MessageEvent('message',{source,origin,data:JSON.stringify({event:'onStateChange',id,info:n})}));emit(window,'https://www.youtube.com',1);emit(window,'https://www.youtube.com',0);emit(f.contentWindow,'https://invalid.example',1);emit(f.contentWindow,'https://invalid.example',0)})()");
            await Task.Delay(200);
            await WaitMeetingUi("document.getElementById('ttMediaHeading').textContent==='애국가 제창'","forged provider events rejected");
            await core.ExecuteScriptAsync("(()=>{const f=document.querySelector('#ttMediaStage iframe'),id=new URL(f.src).searchParams.get('widgetid');for(const n of [1,0])window.dispatchEvent(new MessageEvent('message',{source:f.contentWindow,origin:'https://www.youtube.com',data:JSON.stringify({event:'onStateChange',id,info:n})}))})()");
            await WaitMeetingUi("document.getElementById('ttMediaHeading').textContent.includes('교가 제외')&&[...document.querySelectorAll('#ttMediaActions button')].some(x=>x.textContent==='회의 종료')","no school song branch");
            await MeetingClick("회의 종료");
            await WaitMeetingUi("!document.getElementById('ttMediaDialog').open","default close");
            await OpenMeeting(true);
            await WaitMeetingUi("!!document.getElementById('ttMediaSlot2')","personalize");
            // Register using the unchanged settings UI, not a replacement database implementation.
            await core.ExecuteScriptAsync("(()=>{const put=(k)=>{const s=document.getElementById('ttMediaSlot'+k);s.closest('details').open=true;s.value='local';s.dispatchEvent(new Event('change'));const f=s.parentElement.querySelector('input[type=file]'),dt=new DataTransfer();dt.items.add(new File([new Uint8Array([1,2,3,4])],k+'-fixture.mp4',{type:'video/mp4'}));f.files=dt.files;f.dispatchEvent(new Event('change'))};put('2');put('song');const c=document.getElementById('ttMediaCanvaA');c.closest('details').open=true;c.value='https://www.canva.com/design/LAB_MEETING/LAB_KEY/view';c.dispatchEvent(new Event('change'))})()");
            await MeetingClick("저장");
            await WaitMeetingUi("!!document.querySelector('[data-media-tool=meeting] .mm-tile')","saved settings return");
            await core.ExecuteScriptAsync("document.getElementById('ttMediaClose').click()");
            await WaitMeetingUi("!document.getElementById('ttMediaDialog').open","close saved settings");
            await OpenMeeting(false);
            await WaitMeetingUi("document.getElementById('ttMediaHeading').textContent.includes('회의 시작')&&document.querySelector('#ttMediaStage iframe')?.src==='https://www.canva.com/design/LAB_MEETING/LAB_KEY/view?embed'&&[...document.querySelectorAll('#ttMediaActions button')].map(x=>x.textContent).join(',')==='애국가 2절'","reloaded personal Canva and selected anthem only");
            await MeetingClick("애국가 2절");
            await WaitMeetingUi("!!document.querySelector('#ttMediaStage video[src^=blob]')","stored local anthem blob");
            await core.ExecuteScriptAsync("window.__oldMeetingVideo=document.querySelector('#ttMediaStage video');window.__oldMeetingVideo.dispatchEvent(new Event('ended'))");
            await WaitMeetingUi("document.getElementById('ttMediaHeading').textContent.includes('교가 포함')&&[...document.querySelectorAll('#ttMediaActions button')].some(x=>x.textContent==='교가 재생')","registered school song branch");
            await MeetingClick("교가 재생");
            await WaitMeetingUi("!!document.querySelector('#ttMediaStage video[src^=blob]')&&document.getElementById('ttMediaHeading').textContent==='교가 제창'","stored school song blob");
            await core.ExecuteScriptAsync("window.__oldMeetingVideo.dispatchEvent(new Event('ended'))");
            await WaitMeetingUi("document.getElementById('ttMediaHeading').textContent==='교가 제창'","stale anthem event ignored");
            await core.ExecuteScriptAsync("document.querySelector('#ttMediaStage video').dispatchEvent(new Event('ended'))");
            await WaitMeetingUi("document.getElementById('ttMediaHeading').textContent.includes('폐회사')","school song completion");
            await MeetingClick("회의 종료");
            await WaitMeetingUi("!document.getElementById('ttMediaDialog').open&&!document.querySelector('#ttMediaStage video,#ttMediaStage iframe')","meeting cleanup");
            File.WriteAllText(result,"PASS native dashboard meeting default and personal settings, persisted local blobs, selected anthem, school-song branches, synthetic provider events and cleanup");
        }catch(Exception ex){File.WriteAllText(result,"FAIL "+ex.Message);}
        meetingUiTesting=false;
    }
    bool shareUiTesting;
    async Task WaitShareUi(string expression,string label){
        var core=browser.CoreWebView2;
        for(int i=0;i<120;i++){
            if(await core.ExecuteScriptAsync(expression)=="true")return;
            await Task.Delay(100);
        }
        throw new IOException("Share UI timeout: "+label+" "+await core.ExecuteScriptAsync("JSON.stringify({notice:document.getElementById('shareNotice').textContent,helper:document.getElementById('shareHelper').textContent,keyboard:document.getElementById('shareKeyboard').checked,cursor:document.getElementById('shareCursor').checked})"));
    }
    async void VerifyShareUi(){
        if(shareUiTesting)return;
        shareUiTesting=true;
        string result=Path.Combine(root,"share-ui-test.result");
        try{
            var core=browser.CoreWebView2;
            await core.ExecuteScriptAsync(@"(()=>{const q=id=>document.getElementById(id);if(!q('settings').open)q('settings').showModal();window.__labShareStatus=null;window.__labSharePoll=setInterval(async()=>{try{const r=await fetch('/api/share-input/status',{cache:'no-store'});window.__labShareStatus=r.ok?await r.json():null}catch{}},150)})()");
            await WaitShareUi("!document.getElementById('shareKeyboard').checked&&!document.getElementById('shareCursor').checked&&window.__labShareStatus?.running===true&&document.getElementById('shareHelper').textContent.includes('도우미 실행 중')","initial settings");
            foreach(var pair in new[]{"shareKeyboard:true:false","shareCursor:true:true","shareKeyboard:false:true","shareCursor:false:false"}){
                var p=pair.Split(':');
                await core.ExecuteScriptAsync("document.getElementById('"+p[0]+"').click()");
                await WaitShareUi("window.__labShareStatus?.running===true&&window.__labShareStatus.keyboard==="+p[1]+"&&window.__labShareStatus.cursor==="+p[2]+"&&window.__labShareStatus.hook==="+((p[1]=="true"||p[2]=="true")?"true":"false")+"&&document.getElementById('shareKeyboard').checked==="+p[1]+"&&document.getElementById('shareCursor').checked==="+p[2]+"&&document.getElementById('shareNotice').textContent.includes('저장했습니다')",pair);
            }
            // Both switches are off: the dashboard's automatic retry will not race manual restart.
            NativeShareInput.Stop();
            await core.ExecuteScriptAsync("document.getElementById('settings').close()");
            await Task.Delay(200);
            await core.ExecuteScriptAsync("document.getElementById('settings').showModal()");
            await WaitShareUi("window.__labShareStatus?.running===false&&document.getElementById('shareHelper').textContent.includes('도우미가 꺼져')","offline notice");
            await core.ExecuteScriptAsync("document.getElementById('shareRestart').click()");
            await WaitShareUi("window.__labShareStatus?.running===true&&window.__labShareStatus.hook===false&&document.getElementById('shareHelper').textContent.includes('도우미 실행 중')","manual restart");
            await core.ExecuteScriptAsync("clearInterval(window.__labSharePoll);document.getElementById('settings').close()");
            File.WriteAllText(result,"PASS actual dashboard share checkboxes, helper state, offline notice and manual restart");
        }catch(Exception ex){File.WriteAllText(result,"FAIL "+ex.Message);}
        finally{shareUiTesting=false;}
    }
    void ConsumeShareRestart(){
        string file=Path.Combine(runtime,"share-input-restart.json");
        string claimed=file+".claimed";
        if(!File.Exists(file))return;
        try{
            if(File.Exists(claimed))File.Delete(claimed);
            File.Move(file,claimed);
            if((File.GetAttributes(claimed)&FileAttributes.ReparsePoint)!=0||new FileInfo(claimed).Length>8192)return;
            var d=new System.Web.Script.Serialization.JavaScriptSerializer().Deserialize<System.Collections.Generic.Dictionary<string,object>>(File.ReadAllText(claimed));
            long issued;
            using(var self=Process.GetCurrentProcess()){
                if(Convert.ToInt32(d["pid"])!=self.Id||Convert.ToInt64(d["window"])!=Handle.ToInt64()||(string)d["mode"]!="wallpaper"||(string)d["release"]!=Release||(string)d["startTicks"]!=self.StartTime.ToUniversalTime().Ticks.ToString(System.Globalization.CultureInfo.InvariantCulture)||!Int64.TryParse((string)d["issuedTicks"],out issued))return;
            }
            long age=DateTime.UtcNow.Ticks-issued;
            if(age<0||age>TimeSpan.FromSeconds(10).Ticks)return;
            if(!NativeShareInput.IsActive)NativeShareInput.Start(Handle,Path.Combine(runtime,"share-input.json"),Release);
        }catch(Exception ex){ServerLog("share-restart.log","Rejected restart: "+ex.GetType().Name);}
        finally{try{File.Delete(claimed);}catch{}}
    }
#endif
#if NATIVE_FIELD_PILOT
    void ConfigureBoardTray(){
        boardBrandIcon=new System.Drawing.Icon(Path.Combine(runtime,"hoja.ico"));
        Icon=boardBrandIcon;
        boardTrayOpen=new ToolStripMenuItem("호자보드 열기");
        boardTrayExit=new ToolStripMenuItem("호자보드 완전 종료");
        boardTrayMenu=new ContextMenuStrip();
        boardTrayMenu.Items.Add(boardTrayOpen);
        boardTrayMenu.Items.Add(new ToolStripSeparator());
        boardTrayMenu.Items.Add(boardTrayExit);
        boardTray=new NotifyIcon(){Icon=boardBrandIcon,Text="호자보드 WebView2 (베타)",ContextMenuStrip=boardTrayMenu};
        boardTrayOpen.Click+=(s,e)=>RestoreBoardFromTray();
        boardTrayExit.Click+=(s,e)=>Finish(0,"PASS native tray exit");
        boardTray.DoubleClick+=(s,e)=>RestoreBoardFromTray();
        // A visible icon is published only once the actual board has been shown.
        Shown+=(s,e)=>{if(!closing)boardTray.Visible=true;};
    }
    // This remains a normal, interactive top-level desktop board, not a
    // WorkerW child. Keep its Z-order below ordinary application windows.
    async void NotifyAudioTopology(){
        try{if(!closing&&browser.CoreWebView2!=null)await browser.CoreWebView2.ExecuteScriptAsync("window.dispatchEvent(new Event('tt-native-audio-change'))");}
        catch(Exception ex){if(!closing)ServerLog("native-display.log","audio topology hint unavailable "+ex.GetType().Name);}
    }
    protected override void WndProc(ref Message m){
        // WM_DISPLAYCHANGE, WM_DEVICECHANGE and WM_POWERBROADCAST are hints, not a substitute for the watchdog.
        if(m.Msg==0x007E||m.Msg==0x0219||m.Msg==0x0218){displayProbeDirty=true;audioProbeDirty=true;}
        if(m.Msg==0x0021&&mode=="wallpaper"){
            int decision=NativeShareInput.MouseActivationDecision();
            if(decision!=0){m.Result=new IntPtr(decision);return;}
        }
        if(desktopLayerActive&&mode=="wallpaper"&&m.Msg==0x0046&&m.LParam!=IntPtr.Zero){
            var p=(DesktopWindowPos)Marshal.PtrToStructure(m.LParam,typeof(DesktopWindowPos));
            if((p.flags&0x0004)==0){p.after=new IntPtr(1);Marshal.StructureToPtr(p,m.LParam,false);}
        }
        base.WndProc(ref m);
    }
    void KeepDesktopLayer(){
        if(mode!="wallpaper"||!IsHandleCreated)return;
        TopMost=false;
        Require(SetWindowPos(Handle,new IntPtr(1),0,0,0,0,0x0013),"desktop bottom layer");
    }
    bool WindowAboveBoard(IntPtr other){
        for(IntPtr p=GetWindow(Handle,3);p!=IntPtr.Zero;p=GetWindow(p,3))if(p==other)return true;
        return false;
    }
    void RestoreBoardFromTray(){
        if(closing||IsDisposed)return;
        if(!Visible)Show();
        if(WindowState==FormWindowState.Minimized)WindowState=FormWindowState.Normal;
        Activate();
        if(mode=="wallpaper"&&!webFullscreen)KeepDesktopLayer();
    }
    void ConsumeOpenExisting(){
        string file=Path.Combine(runtime,"native-open-existing.json"),claimed=file+"."+Guid.NewGuid().ToString("N")+".claimed";
        if(!File.Exists(file))return;
        try{
            File.Move(file,claimed);
            if((File.GetAttributes(claimed)&FileAttributes.ReparsePoint)!=0||new FileInfo(claimed).Length>8192)return;
            var doc=new System.Web.Script.Serialization.JavaScriptSerializer().Deserialize<System.Collections.Generic.Dictionary<string,object>>(File.ReadAllText(claimed));
            using(var self=Process.GetCurrentProcess()){
                long issued;
                if(Convert.ToInt32(doc["pid"])!=self.Id||Convert.ToInt64(doc["window"])!=Handle.ToInt64()||(string)doc["release"]!=Release||(string)doc["startTicks"]!=self.StartTime.ToUniversalTime().Ticks.ToString()||!Int64.TryParse((string)doc["issuedTicks"],out issued))return;
                long age=DateTime.UtcNow.Ticks-issued;if(age<0||age>TimeSpan.FromSeconds(10).Ticks)return;
            }
            RestoreBoardFromTray();
            if(Environment.GetEnvironmentVariable("GITHUB_ACTIONS")=="true")File.WriteAllText(Path.Combine(root,"native-open-existing.result"),"PASS restored existing board "+Process.GetCurrentProcess().Id);
        }catch(Exception ex){ServerLog("native-open-existing.log","Rejected existing board signal "+ex.GetType().Name);}
        finally{try{if(File.Exists(claimed))File.Delete(claimed);}catch{}}
    }
    void DisposeBoardTray(){
        if(boardTray!=null){boardTray.Visible=false;boardTray.Dispose();boardTray=null;}
        if(boardTrayMenu!=null){boardTrayMenu.Dispose();boardTrayMenu=null;}
        if(boardBrandIcon!=null){boardBrandIcon.Dispose();boardBrandIcon=null;}
    }
#endif
    // WebView2's DOM fullscreen alone only fills its client area. Preserve the
    // host's original window state and expand on the currently occupied monitor.
    void SyncWebFullscreen(bool active){
        if(closing||IsDisposed||active==webFullscreen)return;
#if NATIVE_FIELD_PILOT
        if(mode=="wallpaper"){
            // Normal desktop board stays at the bottom. A deliberate browser
            // fullscreen action temporarily makes it a regular foreground
            // fullscreen window, without making it globally always-on-top.
            webFullscreen=active;
            desktopLayerActive=!active;
            if(active){
                var area=TargetScreen().Bounds;
                TopMost=false;
                Require(SetWindowPos(Handle,IntPtr.Zero,area.X,area.Y,area.Width,area.Height,0x0040),"wallpaper fullscreen foreground");
                Activate();
            }else KeepDesktopLayer();
            return;
        }
        // Field board is always monitor-sized; DOM fullscreen belongs to
        // individual media, never to the board's window mode.
        if(mode=="window"){webFullscreen=active;RefreshDisplayBounds();return;}
#endif
        if(mode!="window")return;
        if(active){
            Rectangle display=Screen.FromHandle(Handle).Bounds;
            fullscreenRestoreState=WindowState;
            fullscreenRestoreBounds=WindowState==FormWindowState.Normal?Bounds:RestoreBounds;
            fullscreenRestoreBorder=FormBorderStyle;fullscreenRestoreTopMost=TopMost;
            webFullscreen=true;
            WindowState=FormWindowState.Normal;FormBorderStyle=FormBorderStyle.None;
            Bounds=display;
#if NATIVE_FIELD_PILOT
            TopMost=false;
#else
            TopMost=true;
#endif
        }else{
            webFullscreen=false;
            WindowState=FormWindowState.Normal;FormBorderStyle=fullscreenRestoreBorder;
            Bounds=fullscreenRestoreBounds;TopMost=fullscreenRestoreTopMost;
            WindowState=fullscreenRestoreState;
        }
    }
#if NATIVE_FIELD_PILOT
    static int DisplayOrder(string device){
        var m=System.Text.RegularExpressions.Regex.Match(device??"",@"DISPLAY(\d+)$",System.Text.RegularExpressions.RegexOptions.IgnoreCase);
        int n;return m.Success&&Int32.TryParse(m.Groups[1].Value,out n)?n:Int32.MaxValue;
    }
    static int NextDisplay(string[] devices,string current){
        if(devices.Length<=1)return 0;
        int i=Array.FindIndex(devices,d=>String.Equals(d,current,StringComparison.OrdinalIgnoreCase));
        return (i+1)%devices.Length;
    }
    string BoardDisplay(bool cycle){
        var screens=Screen.AllScreens;
        Array.Sort(screens,(a,b)=>{int n=DisplayOrder(a.DeviceName).CompareTo(DisplayOrder(b.DeviceName));return n!=0?n:StringComparer.OrdinalIgnoreCase.Compare(a.DeviceName,b.DeviceName);});
        if(screens.Length==0)throw new IOException("no screen");
        Screen current=Screen.FromHandle(Handle);
        string[] ids=Array.ConvertAll(screens,x=>x.DeviceName);
        if(cycle&&screens.Length>1){
            Screen next=screens[NextDisplay(ids,current.DeviceName)];
            string file=Path.Combine(runtime,"display.txt"),tmp=file+"."+Guid.NewGuid().ToString("N")+".tmp";
            try{
                if(File.Exists(file)&&(File.GetAttributes(file)&FileAttributes.ReparsePoint)!=0)throw new IOException("linked display preference");
                File.WriteAllText(tmp,next.DeviceName,new UTF8Encoding(false));
                if(File.Exists(file))File.Replace(tmp,file,null);else File.Move(tmp,file);
            }finally{if(File.Exists(tmp))File.Delete(tmp);}
            SaveDisplayIdentity(next.DeviceName,MonitorIdentity(next.DeviceName));
            RefreshDisplayBounds();current=Screen.FromHandle(Handle);
        }
        int index=Array.FindIndex(ids,x=>String.Equals(x,current.DeviceName,StringComparison.OrdinalIgnoreCase));
        return new System.Web.Script.Serialization.JavaScriptSerializer().Serialize(new{count=screens.Length,number=DisplayOrder(current.DeviceName)==Int32.MaxValue?index+1:DisplayOrder(current.DeviceName),index=index+1});
    }
#endif
    // Windows monitor interface path is stronger than the GDI DISPLAY number.
    // A cloned/ambiguous output has no stable identity; keep the legacy preference.
    [StructLayout(LayoutKind.Sequential,CharSet=CharSet.Unicode)]
    struct MonitorDevice {
        public int cb;
        [MarshalAs(UnmanagedType.ByValTStr,SizeConst=32)] public string DeviceName;
        [MarshalAs(UnmanagedType.ByValTStr,SizeConst=128)] public string DeviceString;
        public int StateFlags;
        [MarshalAs(UnmanagedType.ByValTStr,SizeConst=128)] public string DeviceID;
        [MarshalAs(UnmanagedType.ByValTStr,SizeConst=128)] public string DeviceKey;
    }
    [DllImport("user32.dll",CharSet=CharSet.Unicode,EntryPoint="EnumDisplayDevicesW")]
    static extern bool EnumMonitorDevice(string device,uint index,ref MonitorDevice info,uint flags);
    static string MonitorIdentity(string device){
        string result="";
        for(uint i=0;i<64;i++){
            var info=new MonitorDevice();info.cb=Marshal.SizeOf(typeof(MonitorDevice));
            if(!EnumMonitorDevice(device,i,ref info,1))return result;
            if((info.StateFlags&1)==0||String.IsNullOrWhiteSpace(info.DeviceID))continue;
            if(info.DeviceID.Length>=127)return ""; // reject potentially truncated interface path
            // Two active targets on one GDI source (clone) are ambiguous.
            if(result!="")return "";
            result=info.DeviceID;
        }
        return "";
    }
    static int UniqueIdentityIndex(string[] identities,string preferred){
        if(String.IsNullOrWhiteSpace(preferred))return -1;
        int found=-1;
        for(int i=0;i<identities.Length;i++)if(String.Equals(identities[i],preferred,StringComparison.OrdinalIgnoreCase)){
            if(found>=0)return -1;found=i;
        }
        return found;
    }
    void SaveDisplayIdentity(string device,string identity){
        string file=Path.Combine(runtime,"display-identity.txt"),tmp=file+"."+Guid.NewGuid().ToString("N")+".tmp";
        try{
            if(File.Exists(file)&&(File.GetAttributes(file)&FileAttributes.ReparsePoint)!=0)throw new IOException("linked display identity");
            if(String.IsNullOrEmpty(identity)){if(File.Exists(file))File.Delete(file);return;}
            File.WriteAllText(tmp,device+"\n"+identity,new UTF8Encoding(false));
            if(File.Exists(file))File.Replace(tmp,file,null);else File.Move(tmp,file);
        }finally{if(File.Exists(tmp))File.Delete(tmp);}
    }
    static int PreferredDisplayIndex(string[] devices,string preferred,int primary){
        int i=Array.FindIndex(devices,d=>String.Equals(d,preferred,StringComparison.OrdinalIgnoreCase));
        return i>=0?i:primary;
    }
    Screen TargetScreen(){
        string path=Path.Combine(runtime,"display.txt");
        string device=File.Exists(path)?File.ReadAllText(path).Trim():"";
        Screen[] screens=Screen.AllScreens;
        int primary=Array.FindIndex(screens,s=>s.Primary);
        int index=PreferredDisplayIndex(Array.ConvertAll(screens,s=>s.DeviceName),device,primary);
#if NATIVE_FIELD_PILOT
        string identityFile=Path.Combine(runtime,"display-identity.txt");
        string preferred="";
        if(File.Exists(identityFile)&&(File.GetAttributes(identityFile)&FileAttributes.ReparsePoint)==0&&new FileInfo(identityFile).Length<=2048){
            string[] rows=File.ReadAllLines(identityFile);
            if(rows.Length==2&&String.Equals(rows[0],device,StringComparison.OrdinalIgnoreCase))preferred=rows[1];
        }
        string[] identities=Array.ConvertAll(screens,s=>MonitorIdentity(s.DeviceName));
        if(preferred!=""){
            int match=UniqueIdentityIndex(identities,preferred);
            // Do not select a different physical target merely because Windows reused its number.
            index=match>=0?match:primary;
        }else if(index>=0&&String.Equals(screens[index].DeviceName,device,StringComparison.OrdinalIgnoreCase)
            &&UniqueIdentityIndex(identities,identities[index])==index){
            try{SaveDisplayIdentity(device,identities[index]);}catch(IOException){}catch(UnauthorizedAccessException){}
        }
#endif
        return index>=0?screens[index]:Screen.PrimaryScreen;
    }
    static void Require(bool ok,string msg){if(!ok)throw new InvalidOperationException(msg);}
    static string Health(){
        var req=(HttpWebRequest)WebRequest.Create(Origin+"/health");
        req.Proxy=null;req.AllowAutoRedirect=false;req.Timeout=2000;req.ReadWriteTimeout=2000;
        using(var res=(HttpWebResponse)req.GetResponse())
        using(var reader=new StreamReader(res.GetResponseStream()))return reader.ReadToEnd();
    }
    static bool PortOccupied(){
        foreach(var ep in System.Net.NetworkInformation.IPGlobalProperties.GetIPGlobalProperties().GetActiveTcpListeners())if(ep.Port==17449)return true;
        return false;
    }
    static int ListenerPid(){
        var info=new ProcessStartInfo(Path.Combine(Environment.SystemDirectory,"netstat.exe"),"-ano -p TCP");
        info.UseShellExecute=false;info.CreateNoWindow=true;info.RedirectStandardOutput=true;
        using(var p=Process.Start(info)){
            string output=p.StandardOutput.ReadToEnd();p.WaitForExit();
            Require(p.ExitCode==0,"netstat failed");
            var matches=System.Text.RegularExpressions.Regex.Matches(output,@"(?m)^\s*TCP\s+127\.0\.0\.1:17449\s+\S+\s+LISTENING\s+(\d+)\s*$");
            Require(matches.Count<=1,"ambiguous server listener");
            return matches.Count==0?0:Int32.Parse(matches[0].Groups[1].Value);
        }
    }
    bool FieldSmokeAllowed(){
        if(Environment.GetEnvironmentVariable("GITHUB_ACTIONS")!="true"||!File.Exists(Path.Combine(root,"field-smoke.flag")))return false;
        string temp=Environment.GetEnvironmentVariable("RUNNER_TEMP");
        return !String.IsNullOrEmpty(temp)&&root.StartsWith(Path.GetFullPath(temp).TrimEnd(Path.DirectorySeparatorChar)+Path.DirectorySeparatorChar,StringComparison.OrdinalIgnoreCase);
    }
    void ServerLog(string filename,string line){
        if(line==null)return;
        lock(logLock){try{File.AppendAllText(Path.Combine(root,filename),line+Environment.NewLine,new UTF8Encoding(false));}catch{}}
    }
    async Task StartOwnedServer(){
        Require(!PortOccupied(),"occupied port; no existing process stopped");
        string script=Path.Combine(runtime,"server.ps1");
        Require(File.Exists(script),"server script missing");
        string exe=Path.Combine(Environment.SystemDirectory,@"WindowsPowerShell\v1.0\powershell.exe");
        var info=new ProcessStartInfo(exe,"-NoProfile -NonInteractive -ExecutionPolicy Bypass -File \""+script+"\" -Port 17449");
        info.WorkingDirectory=runtime;info.UseShellExecute=false;info.CreateNoWindow=true;
        info.RedirectStandardOutput=true;info.RedirectStandardError=true;
        PrepareOwnedJob();
        ownedServer=new Process();ownedServer.StartInfo=info;
        ownedServer.OutputDataReceived+=(s,e)=>ServerLog("native-server-out.log",e.Data);
        ownedServer.ErrorDataReceived+=(s,e)=>ServerLog("native-server-err.log",e.Data);
        Require(ownedServer.Start(),"server start");
        // Attach only the process just created, before reporting any readiness.
        // A non-inherited job handle closes when this launcher crashes.
        if(!AssignProcessToJobObject(ownedJob,ownedServer.Handle))
            throw new System.ComponentModel.Win32Exception(Marshal.GetLastWin32Error(),"assign owned server to job");
        ownedServer.BeginOutputReadLine();ownedServer.BeginErrorReadLine();
        File.WriteAllText(Path.Combine(root,"native-server.pid"),ownedServer.Id.ToString());
        for(int i=0;i<60;i++){
            Require(!ownedServer.HasExited,"owned server exited during startup");
            int pid=await Task.Run(()=>ListenerPid());
            if(pid!=0){
                Require(pid==ownedServer.Id,"port acquired by unrelated process");
                try{await Task.Run(()=>Health());return;}catch(WebException){}
            }
            await Task.Delay(250);
        }
        throw new IOException("owned server readiness timeout");
    }
    void StopOwnedServer(){
        try{
            if(ownedServer!=null){
                if(!ownedServer.HasExited)ownedServer.Kill();
                Require(ownedServer.WaitForExit(10000),"owned server exit timeout");
            }
        }finally{
            if(ownedServer!=null){ownedServer.Dispose();ownedServer=null;}
            if(ownedJob!=IntPtr.Zero){CloseHandle(ownedJob);ownedJob=IntPtr.Zero;}
        }
    }
    string ValidateUpdateJournal(){
        // Lab only: test the existing R8 token/version handshake, not the signature or rollback kernel.
        string tx=Path.Combine(runtime,"r8-transaction"),pending=Path.Combine(tx,"pending.json"),ready=Path.Combine(tx,"ready.json");
        Require(Directory.Exists(tx)&&File.Exists(pending)&&!File.Exists(ready),"update journal missing or already ready");
        Require((File.GetAttributes(tx)&FileAttributes.ReparsePoint)==0&&(File.GetAttributes(pending)&FileAttributes.ReparsePoint)==0,"linked update journal");
        Require(new FileInfo(pending).Length<=524288,"update journal too large");
        string raw=File.ReadAllText(pending);
        var d=new System.Web.Script.Serialization.JavaScriptSerializer().Deserialize<System.Collections.Generic.Dictionary<string,object>>(raw);
        Require(Convert.ToInt32(d["schema"])==1&&(string)d["token"]==updateToken&&(string)d["version"]=="1.66.43","update token/version mismatch");
        return raw;
    }
    void PublishUpdateReady(){
        if(updateToken==null)return;
        Require(ValidateUpdateJournal()==updateJournal,"update journal changed");
        string ready=Path.Combine(runtime,"r8-transaction","ready.json"),temp=ready+"."+Guid.NewGuid().ToString("N")+".tmp";
        byte[] bytes=Encoding.UTF8.GetBytes("{\"token\":\""+updateToken+"\",\"release\":\""+Release+"\"}");
        try{
            using(var stream=new FileStream(temp,FileMode.CreateNew,FileAccess.Write,FileShare.None)){
                stream.Write(bytes,0,bytes.Length);stream.Flush(true);
            }
            File.Move(temp,ready);
        }finally{if(File.Exists(temp))File.Delete(temp);}
    }
#if NATIVE_FIELD_PILOT
    CoreWebView2Frame fieldGameFrame;
    CoreWebView2Frame canvaBenchFrame;
    bool canvaBenchActive;
    int canvaBenchBlocked,canvaBenchAllowed;
    string canvaBenchNavigation="none";
    const string CanvaBenchUrl="https://www.canva.com/design/DAHbK9cH-I4/nM4K4QI4Pq-8XoJghlnFMQ/view?embed";
    bool CanvaBenchDocument(string raw){return canvaBenchActive&&raw==CanvaBenchUrl;}
    bool CanvaBenchResource(string raw,string method,bool document){
        if(!canvaBenchActive)return false;
        if(document)return method=="GET"&&CanvaBenchDocument(raw);
        Uri u;if(!Uri.TryCreate(raw,UriKind.Absolute,out u))return false;
        string h=u.Host;
        if(!(h=="canva.com"||h.EndsWith(".canva.com",StringComparison.Ordinal)||h=="canvausercontent.com"||h.EndsWith(".canvausercontent.com",StringComparison.Ordinal)||h=="canvacdn.com"||h.EndsWith(".canvacdn.com",StringComparison.Ordinal)))return false;
        return FieldProviderPolicy.Resource(raw,method,false);
    }
    // Disposable online CI only: same real view, warm cache, alternating focus states.
    // rAF is a scheduling proxy, not decoded video FPS or slide transition latency.
    async Task<string> CanvaBenchEval(CoreWebView2Frame frame,string js){
        var t=frame.ExecuteScriptAsync(js);
        if(await Task.WhenAny(t,Task.Delay(3000))!=t)throw new IOException("Canva frame script timeout");
        return await t;
    }
    async Task<string> VerifyCanvaBench(CoreWebView2 core){
        canvaBenchActive=true;canvaBenchBlocked=0;canvaBenchAllowed=0;canvaBenchNavigation="none";
        try{
            Require(await core.ExecuteScriptAsync("(()=>{document.getElementById('ttMediaOpen').click();return true})()")=="true","meeting launcher");
            await FieldBoardWait("!!document.querySelector('[data-media-tool=meeting] .mm-tile')&&document.getElementById('ttMediaDialog').open","meeting card",20);
            Require(await core.ExecuteScriptAsync("(()=>{const c=document.querySelector('[data-media-tool=meeting]');c.querySelector('.mm-tile').click();c.querySelector('.mm-back-actions button').click();return document.querySelector('#ttMediaStage iframe')?.src==='"+CanvaBenchUrl+"'})()")=="true","default Canva view");
            bool ready=false;string lastState="no frame";
            for(int i=0;i<20;i++){
                var frame=canvaBenchFrame;
                if(frame!=null)try{
                    // Canva can render a slide as ordinary decoded images, not only a canvas.
                    // A sizeable, visible visual in the exact design frame is required;
                    // small icons, unloaded images and login forms do not qualify.
                    const string probe=@"(()=>{const vw=innerWidth,vh=innerHeight;const visible=e=>{const r=e.getBoundingClientRect(),s=getComputedStyle(e);return r.width>=Math.max(200,vw*.25)&&r.height>=Math.max(100,vh*.20)&&r.right>0&&r.bottom>0&&r.left<vw&&r.top<vh&&s.display!=='none'&&s.visibility==='visible'&&Number(s.opacity)>0};const images=[...document.images].filter(e=>e.complete&&e.naturalWidth>=200&&e.naturalHeight>=100&&visible(e));const surfaces=[...document.querySelectorAll('canvas,svg image,[role=img]')].filter(visible);const signIn=!!document.querySelector('input[type=password]');const ok=location.href.startsWith('https://www.canva.com/design/DAHbK9cH-I4/')&&document.readyState==='complete'&&!document.hidden&&!signIn&&(images.length+surfaces.length>0);return {ok,origin:location.origin,ready:document.readyState,visible:!document.hidden,viewport:[vw,vh],images:document.images.length,visuals:images.map(e=>[e.naturalWidth,e.naturalHeight,Math.round(e.clientWidth),Math.round(e.clientHeight)]).slice(0,8),surfaces:surfaces.length,signIn,resources:performance.getEntriesByType('resource').length}})()";
                    lastState=await CanvaBenchEval(frame,probe);
                    var state=new System.Web.Script.Serialization.JavaScriptSerializer().DeserializeObject(lastState) as System.Collections.Generic.Dictionary<string,object>;
                    if(state!=null&&state.ContainsKey("ok")&&Object.Equals(state["ok"],true)){ready=true;break;}
                }catch(System.Runtime.InteropServices.COMException){}
                await Task.Delay(400);
            }
            if(!ready)return "CANVA BENCH INCONCLUSIVE: actual viewer not verified; nav="+canvaBenchNavigation+" allowed="+canvaBenchAllowed+" blocked="+canvaBenchBlocked+" state="+lastState;
            await core.ExecuteScriptAsync(@"(()=>{const style=[...document.querySelectorAll('style')].find(s=>s.textContent.includes('body:has(> #ttMediaDialog[open].mm-playing) #ttBackdrop'));if(!style)throw Error('focus style not found');window.__benchFocusOriginal=window.ttMediaFocusActive;window.__benchFocusStyle=style;return true})()");
            const string sample=@"(()=>{window.__hojaBenchSample=null;const gaps=[],start=performance.now();let prev=start;function tick(t){gaps.push(t-prev);prev=t;if(t-start<2400){requestAnimationFrame(tick);return}gaps.sort((a,b)=>a-b);window.__hojaBenchSample={elapsed:Math.round(t-start),frames:gaps.length,p50:Math.round(gaps[Math.floor(gaps.length*.5)]*10)/10,p95:Math.round(gaps[Math.floor(gaps.length*.95)]*10)/10,over50:gaps.filter(g=>g>50).length,visible:!document.hidden}}requestAnimationFrame(tick);return true})()";
            var output=new System.Collections.Generic.List<string>();
            foreach(bool enabled in new[]{false,true,true,false}){
                string state=enabled?"true":"false";
                Require(await core.ExecuteScriptAsync("(()=>{const on="+state+";window.__benchFocusStyle.sheet.disabled=!on;window.ttMediaFocusActive=on?window.__benchFocusOriginal:()=>false;return window.ttMediaFocusActive()===on&&getComputedStyle(document.getElementById('ttBackdrop')).visibility===(on?'hidden':'visible')})()")=="true","focus A/B switch");
                await Task.Delay(300);
                var frame=canvaBenchFrame;if(frame==null)throw new IOException("Canva frame lost");
                Require(await core.ExecuteScriptAsync(sample)=="true","parent sample start");
                Require(await CanvaBenchEval(frame,sample)=="true","viewer sample start");
                await Task.Delay(2700);
                string parent=await core.ExecuteScriptAsync("window.__hojaBenchSample");
                string child=await CanvaBenchEval(frame,"window.__hojaBenchSample");
                if(parent=="null"||child=="null"||parent.Contains("\"visible\":false")||child.Contains("\"visible\":false"))return "CANVA BENCH INCONCLUSIVE: incomplete or hidden frame sample";
                output.Add("{\"focus\":"+state+",\"board\":"+parent+",\"viewer\":"+child+"}");
            }
            return "CANVA BENCH LIVE RAF (proxy, ABBA): ["+String.Join(",",output)+"]; visual readiness="+lastState;
        }catch(Exception e){return "CANVA BENCH INCONCLUSIVE: "+e.GetType().Name+" "+e.Message;}
        finally{
            canvaBenchActive=false;canvaBenchFrame=null;
            // Restore and close below before returning to the remaining board tests.
        }
    }
    // Local synthetic playback measures the real board's decorative canvas work.
    // It does not claim to measure Canva's renderer, decoded video, or slide latency.
    async Task<string> VerifyLocalMediaBench(CoreWebView2 core){
        const string setup=@"(()=>{const d=document.getElementById('ttMediaDialog'),style=[...document.querySelectorAll('style')].find(s=>s.textContent.includes('body:has(> #ttMediaDialog[open].mm-playing) #ttBackdrop'));if(!d||d.open||!style)return false;window.__localBench={d,style,original:window.ttMediaFocusActive,methods:[],counts:{},running:true};const b=window.__localBench;const p=CanvasRenderingContext2D.prototype;for(const name of ['drawImage','fillRect','clearRect']){const orig=p[name];b.methods.push([name,orig]);p[name]=function(...a){const id=this.canvas?.id;if(id&&['ttBackdropScene','ttBackdropParticles','ttPhotoParticles','blackParticles','ttBlackScene'].includes(id))b.counts[id]=(b.counts[id]||0)+1;return orig.apply(this,a)}}const canvas=document.createElement('canvas');canvas.width=960;canvas.height=540;canvas.style.cssText='position:absolute;inset:0;width:100%;height:100%';const stage=document.getElementById('ttMediaStage');stage.append(canvas);b.canvas=canvas;const g=canvas.getContext('2d');function tick(t){if(!b.running)return;g.fillStyle='#101827';g.fillRect(0,0,960,540);for(let i=0;i<64;i++){g.fillStyle='hsl('+((i*17)%360)+',60%,60%)';g.fillRect((i*47+t*.08)%960,(i*31)%540,24,24)}requestAnimationFrame(tick)}d.classList.add('mm-playing');d.showModal();requestAnimationFrame(tick);return true})()";
        const string sample=@"(()=>{const b=window.__localBench;b.counts={};b.result=null;const gaps=[],start=performance.now();let prev=start;function tick(t){gaps.push(t-prev);prev=t;if(t-start<1600){requestAnimationFrame(tick);return}gaps.sort((a,b)=>a-b);b.result={elapsed:Math.round(t-start),frames:gaps.length,p50:gaps[Math.floor(gaps.length*.5)],p95:gaps[Math.floor(gaps.length*.95)],over50:gaps.filter(g=>g>50).length,decorativeCalls:b.counts,visible:!document.hidden}}requestAnimationFrame(tick);return true})()";
        try{
            Require(await core.ExecuteScriptAsync(setup)=="true","local media fixture");
            var results=new System.Collections.Generic.List<string>();
            foreach(bool enabled in new[]{false,true,true,false}){
                string state=enabled?"true":"false";
                Require(await core.ExecuteScriptAsync("(()=>{const b=window.__localBench,on="+state+";b.style.sheet.disabled=!on;window.ttMediaFocusActive=on?b.original:()=>false;return window.ttMediaFocusActive()===on&&getComputedStyle(document.getElementById('ttBackdrop')).visibility===(on?'hidden':'visible')})()")=="true","local focus switch");
                await Task.Delay(350);
                Require(await core.ExecuteScriptAsync(sample)=="true","local sample");
                await Task.Delay(1900);
                string value=await core.ExecuteScriptAsync("window.__localBench.result");
                if(value=="null"||value.Contains("\"visible\":false"))return "LOCAL MEDIA BENCH INCONCLUSIVE: sample incomplete";
                results.Add("{\"focus\":"+state+",\"sample\":"+value+"}");
            }
            return "LOCAL MEDIA BENCH (synthetic, ABBA): ["+String.Join(",",results)+"]";
        }catch(Exception e){return "LOCAL MEDIA BENCH INCONCLUSIVE: "+e.GetType().Name+" "+e.Message;}
    }
    async Task FieldFrameWait(string js,string label,int count){
        for(int i=0;i<count;i++){
            var f=fieldGameFrame;
            if(f!=null)try{if(await f.ExecuteScriptAsync(js)=="true")return;}catch(System.Runtime.InteropServices.COMException){}
            await Task.Delay(100);
        }
        throw new IOException("Field game timeout: "+label);
    }
    async Task FieldGameClick(string js){
        Require(fieldGameFrame!=null&&await fieldGameFrame.ExecuteScriptAsync(js)=="true","Field game control");
    }
    async void DumpFieldPresentation(){
        string file=Path.Combine(root,"field-presentation-smoke.result");
        try{
            string json=await browser.CoreWebView2.ExecuteScriptAsync(@"(()=>({trace:window.__fieldPresentationTraceLog||[],dialogs:[...document.querySelectorAll('dialog[open]')].map(d=>d.id),layoutEditing:document.body.classList.contains('layout-editing'),house:!!window.ttHouse?.isOpen?.(),open:!!document.getElementById('ttPresentation')?.open,loading:!document.getElementById('ttPresentationLoading')?.hidden}))()");
            File.WriteAllText(file,json);
        }catch(Exception ex){File.WriteAllText(file,"TRACE unavailable: "+ex.GetType().Name);}
    }
    async Task FieldBoardWait(string js,string label,int count){
        for(int i=0;i<count;i++){
            var core=browser.CoreWebView2;
            await core.ExecuteScriptAsync("window.__fieldLedgerCheck=null;Promise.resolve("+js+").then(v=>window.__fieldLedgerCheck=v===true,()=>window.__fieldLedgerCheck=false)");
            for(int n=0;n<10;n++){
                string v=await core.ExecuteScriptAsync("window.__fieldLedgerCheck");
                if(v=="true")return;
                if(v=="false")break;
                await Task.Delay(50);
            }
            await Task.Delay(100);
        }
        if(label=="automatic seasonal backdrop"){
            string diagnostic="unavailable";
            try{
                diagnostic=await browser.CoreWebView2.ExecuteScriptAsync(@"(()=>{const c=document.getElementById('ttBackdropScene'),b=document.getElementById('ttBackdrop');let pixel=null,pixelError=null;try{if(c)pixel=Array.from(c.getContext('2d').getImageData(384,128,1,1).data)}catch(e){pixelError=e.name}const state=e=>e?{hidden:e.hidden,display:getComputedStyle(e).display,visibility:getComputedStyle(e).visibility,rect:[e.clientWidth,e.clientHeight]}:null;return {canvas:state(c),backdrop:state(b),width:c?.width,height:c?.height,pixel,pixelError,documentHidden:document.hidden,focus:window.ttMediaFocusActive?.(),assets:performance.getEntriesByType('resource').filter(r=>/museum-[^/?]+[.](webp|png)/i.test(r.name)).slice(-20).map(r=>({name:new URL(r.name).pathname.split('/').pop(),status:r.responseStatus,bytes:r.decodedBodySize,duration:Math.round(r.duration)}))}})()");
            }catch(Exception ex){diagnostic=ex.GetType().Name;}
            throw new IOException("Field ledger timeout: "+label+"; backdrop diagnostics="+diagnostic);
        }
        throw new IOException("Field ledger timeout: "+label);
    }
    async void VerifyFieldCoins(){
        var core=browser.CoreWebView2;
        string result=Path.Combine(root,"field-coin-smoke.result");
        string failure=null;
        try{
            // Seed only the manager test's synthetic roster via the original ledger API.
            await core.ExecuteScriptAsync(@"window.__fieldSeed=null;(async()=>{try{
                const s=await TTCoins.snapshot(true),r=s.roster;
                if(r.className!=='FIELD TEST CLASS'||r.students.length!==2||!r.students.every(p=>/^field-test-[12]$/.test(p.id)))return false;
                const at=new Date().toISOString(),cls=r.cls;
                if(s.events.some(e=>e.cls===cls&&e.type==='spend'))return false;
                await TTCoins.commit(s,[{at,cls,type:'setting',enabled:true,cap:40,weeklyOn:false,weeklyAmount:0,weeklyDay:1},...r.students.map(p=>({at,cls,type:'grant',id:p.id,name:p.name,amount:14,source:'field-test'}))]);
                return TTCoins.balanceOf(TTCoins.stateOf(s.events,cls),'field-test-1')===14;
            }catch(e){return false}})().then(v=>window.__fieldSeed=v,()=>window.__fieldSeed=false)");
            await FieldBoardWait("window.__fieldSeed===true","synthetic coin seed",30);
            // Capture replies only; no synthetic protocol events or modified game internals.
            await core.ExecuteScriptAsync(@"(()=>{window.__fieldCoinReplies=[];window.addEventListener('message',e=>{
              if(e.origin==='"+FieldGameOrigin+@"'&&e.source===document.getElementById('miniFrame').contentWindow&&e.data?.type)window.__fieldCoinReplies.push(e.data.type);
            });document.getElementById('openMiniGames').click()})()");
            await FieldFrameWait("!!document.getElementById('menuScreen')&&!!document.getElementById('openStairs')","menu loaded",250);
            // Initial menu DOM may appear before the asynchronous roster arrives.
            // Starting the refresh with an empty class makes the real game reject
            // the subsequent class change. Observe the actual message first.
            await FieldFrameWait("(window.__fieldRosterTrace||[]).some(r=>r.version===4&&r.enabled&&r.session&&r.className==='FIELD TEST CLASS'&&r.studentIds.length===2&&r.studentIds.includes('field-test-1')&&r.studentIds.includes('field-test-2'))","initial real roster response",200);
            await FieldGameClick("(()=>{const b=document.getElementById('hofFirstLater');if(b&&b.getClientRects().length)b.click();return true})()");
            await FieldFrameWait("!document.getElementById('menuScreen').hidden&&!document.getElementById('openStairs').hidden","menu visible",120);
            // Observe actual controls, without fabricating protocol events.
            await FieldFrameWait("document.readyState==='complete'&&!document.getElementById('openStairs').disabled","stairs controls initialized",160);
            await FieldGameClick(@"(()=>{
                window.__fieldGameErrors=[];
                window.addEventListener('error',e=>{if(window.__fieldGameErrors.length<8)window.__fieldGameErrors.push(String(e.message||'error').slice(0,180))});
                window.addEventListener('unhandledrejection',e=>{if(window.__fieldGameErrors.length<8)window.__fieldGameErrors.push(String(e.reason?.message||e.reason||'rejection').slice(0,180))});
                const b=document.getElementById('openStairs');
                if(!b||b.disabled)return false;
                b.click();return true;
            })()");
            await FieldFrameWait("!document.getElementById('choiceScreen').hidden&&!!document.querySelector('#stageList .stage-card')","stairs choice",120);
            await FieldGameClick("(()=>{document.querySelector('#stageList .stage-card').click();return true})()");
            await FieldFrameWait("!document.getElementById('choiceScreen').hidden&&!document.getElementById('choiceStart').disabled","stage selection settled",40);
            await FieldGameClick("(()=>{document.getElementById('choiceStart').click();return true})()");
            await FieldFrameWait("(window.__fieldRosterTrace||[]).some(r=>Number.isInteger(r.readyReq)&&r.enabled&&r.studentIds.includes('field-test-1'))","fresh game gate roster reply",120);
            await FieldFrameWait("!document.getElementById('hofPicker').hidden&&!!document.querySelector('[data-student=field-test-1]:not([disabled])')","actual roster picker",80);
            await FieldGameClick("(()=>{document.querySelector('[data-student=field-test-1]').click();return true})()");
            await FieldFrameWait("!document.getElementById('stairsScreen').hidden","stairs entered",80);
            await FieldBoardWait(@"(async()=>{const s=await TTCoins.snapshot(true),c=s.roster.cls,e=s.events.filter(x=>x.cls===c&&x.type==='spend'&&x.id==='field-test-1');return e.length===1&&e[0].amount===-2&&TTCoins.balanceOf(TTCoins.stateOf(s.events,c),'field-test-1')===12})()","exact spend",30);
            // Exit within the existing refund window, without changing its policy.
            await FieldGameClick("(()=>{document.dispatchEvent(new KeyboardEvent('keydown',{key:'Escape',code:'Escape',bubbles:true}));return true})()");
            await FieldFrameWait("!document.getElementById('stOverlay').hidden&&[...document.querySelectorAll('#stOverlayActions button')].some(b=>b.textContent.includes('모음집'))","pause menu",20);
            await FieldGameClick("(()=>{[...document.querySelectorAll('#stOverlayActions button')].find(b=>b.textContent.includes('모음집')).click();return true})()");
            await FieldBoardWait(@"(async()=>{const s=await TTCoins.snapshot(true),c=s.roster.cls,e=s.events.filter(x=>x.cls===c&&x.id==='field-test-1'&&['spend','refund'].includes(x.type));return e.length===2&&e[0].charge===e[1].charge&&e[0].amount===-2&&e[1].amount===2&&TTCoins.balanceOf(TTCoins.stateOf(s.events,c),'field-test-1')===14})()","matched refund",80);
            await core.ExecuteScriptAsync("document.getElementById('miniBack').click()");
            File.WriteAllText(result,"PASS installed manager roster -> actual "+(FieldGameOrigin.StartsWith("https:")?"online":"packaged")+" game -> exact ledger spend and matched refund");
        }catch(Exception ex){failure=ex.Message;}
        // C# 5 compiler does not permit await inside a catch block.
        if(failure!=null){
            string trace="";
            try{
                if(fieldGameFrame!=null)trace=await fieldGameFrame.ExecuteScriptAsync(@"(()=>({ready:document.readyState,menuHidden:document.getElementById('menuScreen')?.hidden,choiceHidden:document.getElementById('choiceScreen')?.hidden,stageCount:document.querySelectorAll('#stageList .stage-card').length,buttonDisabled:document.getElementById('openStairs')?.disabled,pickerHidden:document.getElementById('hofPicker')?.hidden,rosterTrace:window.__fieldRosterTrace||[],errors:window.__fieldGameErrors||[]}))()");
                trace+=" replies="+await core.ExecuteScriptAsync("(window.__fieldCoinReplies||[]).slice(-20)");
            }catch{}
            File.WriteAllText(result,"FAIL "+failure+" trace="+trace);
        }
    }
    bool FieldGame(string raw){
        Uri u;
        #if NATIVE_ONLINE_PILOT
         if(!File.Exists(Path.Combine(root,"field-online.flag")))return false;
#else
         if(!File.Exists(Path.Combine(root,"game.static.ready")))return false;
#endif
         return Uri.TryCreate(raw,UriKind.Absolute,out u)&&u.GetLeftPart(UriPartial.Authority)==FieldGameOrigin&&u.UserInfo==""&&u.Fragment==""&&u.AbsolutePath=="/hoja-minigames/"&&System.Text.RegularExpressions.Regex.IsMatch(u.Query,@"\A\?mode=board&embed=dashboard&coin=4&fresh=[0-9]+-[0-9]+\z");
    }
#endif
    async Task StartBoard(){
        if(updateToken!=null)updateJournal=ValidateUpdateJournal();
#if NATIVE_SHARE_LAB
#if NATIVE_FIELD_MIGRATION_TEST
        Require(!startOwned&&migrationSource!=null&&updateToken==null&&MigrationHelperAllowed(root,migrationSource),"isolated field migration authorization");
#else
        Require(!startOwned&&migrationSource==null&&updateToken==null,"native share lab external server only");
#endif
#endif
        if(startOwned)await StartOwnedServer();
        string health=await Task.Run(()=>Health());
        var json=new System.Web.Script.Serialization.JavaScriptSerializer().Deserialize<System.Collections.Generic.Dictionary<string,object>>(health);
        Require(json.ContainsKey("service")&&(string)json["service"]=="teacher-tools-local"&&json.ContainsKey("release")&&(string)json["release"]==Release,"isolated health mismatch");
        string profile=Path.Combine(root,"native-profile");
        if(migrationSource!=null){
            migrationMarker=Path.Combine(root,"migration-"+migrationSource+".done");
            migrationFirst=!File.Exists(migrationMarker);
            if(migrationImportOnly)Require(migrationFirst,"import-only requires uncommitted profile");
            if(migrationVerifyPromoted)Require(!migrationFirst,"verify promoted requires import marker");
#if NATIVE_FIELD_MIGRATION_TEST
            // The packaged CI root is much deeper than the original research
            // root. Keep staging names short while preserving random identity
            // and source-specific validation. IndexedDB creates deeper paths.
            string prefix=migrationSource=="chrome"?"mc-":"me-";
#else
            string prefix="native-migration-"+migrationSource+"-";
#endif
            if(migrationFirst){
                migrationProfile=prefix+Guid.NewGuid().ToString("N");
                Require(!Directory.Exists(Path.Combine(root,migrationProfile)),"staging exists");
            }else{
                migrationProfile=File.ReadAllText(migrationMarker).Trim();
                Require(System.Text.RegularExpressions.Regex.IsMatch(migrationProfile,"^"+prefix+"[a-f0-9]{32}$")&&(migrationVerifyPromoted||Directory.Exists(Path.Combine(root,migrationProfile))),"invalid committed migration profile");
            }
            if(migrationVerifyPromoted){
                Require(!Directory.Exists(Path.Combine(root,migrationProfile))&&Directory.Exists(profile),"promoted profile path");
                Require((File.GetAttributes(profile)&FileAttributes.ReparsePoint)==0,"linked promoted profile");
            }else profile=Path.Combine(root,migrationProfile);
            File.WriteAllText(Path.Combine(root,"migration-"+migrationSource+".attempt"),migrationProfile);
        }
#if NATIVE_FIELD_MIGRATION_TEST
        ServerLog("native-migration-trace.log","create isolated WebView2 profile; pathChars="+profile.Length+"; indexedDBBaseChars="+Path.Combine(profile,"EBWebView","Default","IndexedDB","http_127.0.0.1_17439.indexeddb.leveldb").Length);
#endif
        var options=new CoreWebView2EnvironmentOptions("--disable-backgrounding-occluded-windows --disable-renderer-backgrounding --disable-background-timer-throttling");
        var env=await CoreWebView2Environment.CreateAsync(null,profile,options);
        await browser.EnsureCoreWebView2Async(env);
        var core=browser.CoreWebView2;
#if NATIVE_FIELD_PILOT
        // Keep the board at its configured geometry. This is browser zoom,
        // not the teacher's widget editor or an application-specific zoom.
        core.Settings.IsZoomControlEnabled=false;
        core.Settings.IsPinchZoomEnabled=false;
        browser.ZoomFactor=1.0;
        browser.ZoomFactorChanged+=(s,e)=>{if(Math.Abs(browser.ZoomFactor-1.0)>0.0001)browser.ZoomFactor=1.0;};
        // WebView2 resource interception does not reliably expose all browser-generated
        // Fetch Metadata headers. Bind the display command to this host's exact
        // top-level board document with an ephemeral capability, not a relaxed origin check.
        string displayCapability=Guid.NewGuid().ToString("N")+Guid.NewGuid().ToString("N");
        await core.AddScriptToExecuteOnDocumentCreatedAsync(@"(()=>{
          if(window!==window.top||location.origin!=='"+Origin+@"'||!((location.pathname==='/'&&(location.search===''||/^\?inset=\d{1,4},\d{1,4},\d{1,4},\d{1,4}$/.test(location.search)))||(location.pathname==='/index.html'&&location.search===''))||location.hash)return;
          // Suppress only the transient teaching-tool paint, without changing
          // its measured geometry or blocking the rest of the dashboard.
          let bootDone=false,bootObserver=null,bootTimer=0;
          const mountBoot=()=>{
            const html=document.documentElement;if(!html)return false;
            if(bootDone)return true;
            html.setAttribute('data-tt-tools-boot','');
            const style=document.createElement('style');
            style.textContent='html[data-tt-tools-boot] .grid>.card[data-widget=tools]>.tools{visibility:hidden!important}';
            html.appendChild(style);return true;
          };
          if(!mountBoot()){bootObserver=new MutationObserver(()=>{if(mountBoot())bootObserver.disconnect()});bootObserver.observe(document,{childList:true});}
          const reveal=(reason)=>{
            if(bootDone)return;bootDone=true;clearTimeout(bootTimer);bootObserver?.disconnect();
            document.documentElement?.removeAttribute('data-tt-tools-boot');window.__ttToolBootResult=reason;
          };
          bootTimer=setTimeout(()=>reveal('timeout'),6000);
          const settle=()=>{
            let previous='',stable=0;
            function frame(){
              if(bootDone)return;
              const card=document.querySelector('.grid>.card[data-widget=tools]'),area=card?.querySelector(':scope>.tools');
              if(!card||!area){requestAnimationFrame(frame);return}
              if(card.hidden||getComputedStyle(card).display==='none'){reveal('hidden');return}
              const vertical=card.dataset.toolsDirection==='vertical';
              const fitted=innerWidth<=900&&!vertical||!!area.style.getPropertyValue(vertical?'--tt-vertical-row':'--tt-square-tool');
              const tiles=[...area.querySelectorAll(':scope>button:not([hidden]),:scope>.spk-split:not([hidden])')].filter(b=>getComputedStyle(b).display!=='none');
              const icon=area.querySelector('button:not([hidden]) svg.tt-icon'),label=area.querySelector('button:not([hidden]) span:not(.tool-icon)');
              if(!fitted||!area.clientHeight||!tiles.length||!icon||!label||document.fonts?.status==='loading'){previous='';stable=0;requestAnimationFrame(frame);return}
              const key=JSON.stringify([innerWidth,innerHeight,area.clientWidth,area.clientHeight,icon.getBoundingClientRect().width,getComputedStyle(label).fontSize,...tiles.map(b=>[b.clientWidth,b.clientHeight])]);
              stable=key===previous?stable+1:0;previous=key;
              if(stable>=3){reveal('stable');return}requestAnimationFrame(frame);
            }
            requestAnimationFrame(frame);
          };
          const afterParse=()=>{Promise.resolve(document.fonts?.ready).catch(()=>{}).then(settle)};
          if(document.readyState==='loading')document.addEventListener('DOMContentLoaded',afterParse,{once:true});else afterParse();
          const original=window.fetch.bind(window);
          window.fetch=function(input,init){
            if(input!=='/api/native-board-display')return original(input,init);
            const headers=new Headers(init?.headers);headers.set('X-Hoja-Display-Capability','"+displayCapability+@"');
            return original(input,{...init,headers}).then(r=>{window.__ttNativeDisplayDiagnostic='HTTP '+r.status;return r},e=>{window.__ttNativeDisplayDiagnostic='network error';throw e});
          };
        })()");
        // Pin the process handle now, while the WebView2-owned PID is known.
        // Never search by executable name or terminate an unrelated browser.
        ownedBrowserProcess=Process.GetProcessById(checked((int)core.BrowserProcessId));
        var browserProcessHandle=ownedBrowserProcess.Handle;
        if(FieldSmokeAllowed()){
            await core.AddScriptToExecuteOnDocumentCreatedAsync(@"(()=>{
              if(location.origin!=='"+Origin+@"'||window.parent!==window)return;
              const log=[];window.__fieldPresentationTraceLog=log;
              window.__fieldPresentationTrace=(type,detail='')=>{
                if(log.length>=40)return;
                log.push({type,detail,dialogs:[...document.querySelectorAll('dialog[open]')].map(d=>d.id),layoutEditing:!!document.body?.classList.contains('layout-editing'),house:!!window.ttHouse?.isOpen?.()});
              };
              addEventListener('message',e=>{if(e.origin===location.origin&&e.source===document.getElementById('ttPresentationFrame')?.contentWindow&&['tt-present-ready','tt-present-rendered','tt-present-error'].includes(e.data?.type))window.__fieldPresentationTrace(e.data.type)});
            })()");
        }
        if(FieldSmokeAllowed()){
            await core.AddScriptToExecuteOnDocumentCreatedAsync(@"(()=>{
              if(window.parent===window||location.origin!=='"+FieldGameOrigin+@"'||location.pathname!=='/hoja-minigames/')return;
              const trace=[];Object.defineProperty(window,'__fieldRosterTrace',{value:trace});
              addEventListener('message',e=>{
                if(e.origin!=='"+Origin+@"'||e.source!==window.parent||e.data?.type!=='hoja-roster')return;
                const d=e.data;if(trace.length>=24)trace.shift();
                trace.push({version:d.version,enabled:d.enabled===true,readyReq:d.readyReq,className:d.className,studentIds:(d.students||[]).map(s=>s.id),session:typeof d.sessionId==='string'});
              });
            })()");
        }
        if(FieldSmokeAllowed())core.FrameCreated+=(s,e)=>{
            var f=e.Frame;
            f.NavigationStarting+=(x,y)=>{if(FieldGame(y.Uri))fieldGameFrame=f;if(CanvaBenchDocument(y.Uri)){canvaBenchFrame=f;canvaBenchNavigation="started";}};
            f.NavigationCompleted+=(x,y)=>{if(Object.ReferenceEquals(canvaBenchFrame,f))canvaBenchNavigation=y.IsSuccess?"success":y.WebErrorStatus.ToString();};
            f.Destroyed+=(x,y)=>{if(Object.ReferenceEquals(fieldGameFrame,f))fieldGameFrame=null;if(Object.ReferenceEquals(canvaBenchFrame,f))canvaBenchFrame=null;};
        };
#endif
        core.Settings.AreHostObjectsAllowed=false;core.Settings.IsWebMessageEnabled=false;
        core.ContainsFullScreenElementChanged+=(s,e)=>SyncWebFullscreen(core.ContainsFullScreenElement);
        core.Settings.AreDevToolsEnabled=false;core.Settings.AreDefaultContextMenusEnabled=false;
        core.NavigationStarting+=(s,e)=>{if(!Lab.Local(e.Uri))e.Cancel=true;};
        core.FrameNavigationStarting+=(s,e)=>{
            bool allowed=Lab.Local(e.Uri)||e.Uri=="about:blank";
#if NATIVE_FIELD_PILOT
            if(!allowed&&FieldGame(e.Uri))allowed=true;
            if(!allowed&&CanvaBenchDocument(e.Uri))allowed=true;
            if(!allowed&&File.Exists(Path.Combine(root,"field-provider-live.flag")))allowed=FieldProviderPolicy.Frame(e.Uri);
#endif
            if(!allowed)e.Cancel=true;
        };
        core.NewWindowRequested+=(s,e)=>{
            e.Handled=true;
#if NATIVE_FIELD_PILOT
            if(File.Exists(Path.Combine(root,"system-open-live.flag"))&&e.IsUserInitiated&&e.OriginalSourceFrameInfo!=null&&FieldProviderPolicy.BoardDocument(e.OriginalSourceFrameInfo.Source,Origin)&&FieldProviderPolicy.BoardDocument(core.Source,Origin)&&FieldProviderPolicy.ExternalLink(e.Uri)){
                try{using(var p=Process.Start(new ProcessStartInfo{FileName=e.Uri,UseShellExecute=true})){}}
                catch(System.ComponentModel.Win32Exception){MessageBox.Show(this,"브라우저를 열지 못했어요.","호자보드",MessageBoxButtons.OK,MessageBoxIcon.Warning);}
            }
#endif
        };
#if NATIVE_FIELD_PILOT
        // Frame permission events are handled here before the main permission event.
        core.FrameCreated+=(s,e)=>{e.Frame.PermissionRequested+=(x,y)=>{y.SavesInProfile=false;y.State=CoreWebView2PermissionState.Deny;y.Handled=true;};};
#endif
        core.PermissionRequested+=(s,e)=>{
            e.SavesInProfile=false;e.State=CoreWebView2PermissionState.Deny;
#if NATIVE_FIELD_PILOT
            if(File.Exists(Path.Combine(root,"field-system-live.flag"))&&e.PermissionKind==CoreWebView2PermissionKind.Microphone&&e.IsUserInitiated&&FieldProviderPolicy.BoardDocument(core.Source,Origin)&&(e.Uri==Origin||FieldProviderPolicy.BoardDocument(e.Uri,Origin))){
                if(MessageBox.Show(this,"수업 알림 음성 녹음을 위해 마이크를 이번에만 허용할까요?","호자보드 마이크",MessageBoxButtons.YesNo,MessageBoxIcon.Question,MessageBoxDefaultButton.Button2)==DialogResult.Yes)e.State=CoreWebView2PermissionState.Allow;
            }
#endif
        };
        core.DownloadStarting+=(s,e)=>{
            e.Cancel=true;e.Handled=true;
#if NATIVE_FIELD_PILOT
            string ext=FieldProviderPolicy.BoardSaveExtension(e.DownloadOperation.Uri,e.ResultFilePath,e.DownloadOperation.MimeType,Origin);
            if(File.Exists(Path.Combine(root,"field-transfer-live.flag"))&&FieldProviderPolicy.BoardDocument(core.Source,Origin)&&ext!=null){
                // Same-origin blob only; exact extension and MIME; explicit save path.
                using(var picker=new SaveFileDialog()){
                    picker.Filter="호자보드 파일 (*"+ext+")|*"+ext;picker.DefaultExt=ext.Substring(1);picker.AddExtension=true;picker.OverwritePrompt=true;
                    picker.FileName=Path.GetFileName(e.ResultFilePath);
                    if(picker.ShowDialog(this)==DialogResult.OK&&String.Equals(Path.GetExtension(picker.FileName),ext,StringComparison.OrdinalIgnoreCase)){
                        e.ResultFilePath=picker.FileName;e.Cancel=false;
                    }
                }
            }
#endif
        };
        core.AddWebResourceRequestedFilter("*",CoreWebView2WebResourceContext.All);
        core.WebResourceRequested+=(s,e)=>{
            if(migrationSource!=null&&e.Request.Uri==Origin+"/__lab_migration"){
                e.Response=env.CreateWebResourceResponse(new MemoryStream(Encoding.UTF8.GetBytes("<!doctype html><title>Isolated migration</title>")),200,"OK","Content-Type: text/html; charset=utf-8");return;
            }
            if(migrationSource!=null&&e.Request.Uri.StartsWith(Origin+"/__lab_migration/blob/",StringComparison.Ordinal)){
                string sha=e.Request.Uri.Substring((Origin+"/__lab_migration/blob/").Length);
                if(migrationServing&&core.Source==Origin+"/__lab_migration"&&e.Request.Method=="GET"&&System.Text.RegularExpressions.Regex.IsMatch(sha,"^[a-f0-9]{64}$")){
                    string file=Path.Combine(root,"migration-"+migrationSource+"-blobs",sha+".bin");
                    if(File.Exists(file)&&new FileInfo(file).Length<=4*1024*1024){
                        byte[] bytes=File.ReadAllBytes(file);
                        migrationBinaryRequests++;
                        e.Response=env.CreateWebResourceResponse(new MemoryStream(bytes),200,"OK","Content-Type: application/octet-stream\r\nCache-Control: no-store");return;
                    }
                }
                e.Response=env.CreateWebResourceResponse(new MemoryStream(),403,"Lab blocked","Content-Type: text/plain");return;
            }
#if NATIVE_FIELD_PILOT
            if(e.Request.Uri==Origin+"/api/native-board-display"){
                var headers=e.Request.Headers;
                bool boardDocument=FieldProviderPolicy.BoardDocument(core.Source,Origin)||System.Text.RegularExpressions.Regex.IsMatch(core.Source??"",@"\A"+System.Text.RegularExpressions.Regex.Escape(Origin)+@"/\?inset=\d{1,4},\d{1,4},\d{1,4},\d{1,4}\z");
                bool capability=headers.Contains("X-Hoja-Display-Capability")&&headers.GetHeader("X-Hoja-Display-Capability")==displayCapability;
                bool same=boardDocument&&capability&&(!headers.Contains("Sec-Fetch-Site")||headers.GetHeader("Sec-Fetch-Site")=="same-origin")&&(!headers.Contains("Origin")||headers.GetHeader("Origin")==Origin);
                bool get=e.Request.Method=="GET",post=e.Request.Method=="POST";
                int code=403;string body="{\"error\":\"forbidden\"}";
                if(same&&(get||post)&&e.ResourceContext!=CoreWebView2WebResourceContext.Document){
                    try{body=BoardDisplay(post);code=200;}catch(Exception ex){ServerLog("native-display.log","Display command "+ex.GetType().Name);code=503;body="{\"error\":\"display unavailable\"}";}
                }
                e.Response=env.CreateWebResourceResponse(new MemoryStream(Encoding.UTF8.GetBytes(body)),code,code==200?"OK":code==403?"Forbidden":"Unavailable","Content-Type: application/json; charset=utf-8\r\nCache-Control: no-store");return;
            }
#endif
            bool allowed=Lab.Allowed(e.Request.Uri,e.Request.Method);
#if NATIVE_SHARE_LAB
            if(!allowed&&e.ResourceContext==CoreWebView2WebResourceContext.Media)allowed=AllowedLocalMedia(e.Request.Uri,e.Request.Method);
#endif
#if NATIVE_FIELD_PILOT
            if(!allowed&&e.Request.Method=="GET"&&FieldGame(e.Request.Uri)&&e.ResourceContext==CoreWebView2WebResourceContext.Document)allowed=true;
            #if NATIVE_ONLINE_PILOT
             // Browser-generated CORS origin, exact RPC and method only. Never allow other Supabase routes.
             if(!allowed&&File.Exists(Path.Combine(root,"field-online.flag"))){
                 var headers=e.Request.Headers;
                 allowed=FieldProviderPolicy.GameHof(e.Request.Uri,e.Request.Method,headers.Contains("Origin")?headers.GetHeader("Origin"):"",headers.Contains("Access-Control-Request-Method")?headers.GetHeader("Access-Control-Request-Method"):"",e.ResourceContext==CoreWebView2WebResourceContext.Document);
             }
             // Passive assets within the exact public game path; other remote writes remain blocked.
             if(!allowed&&e.Request.Method=="GET"&&e.ResourceContext!=CoreWebView2WebResourceContext.Document){
                 Uri asset;
                 if(Uri.TryCreate(e.Request.Uri,UriKind.Absolute,out asset)&&asset.GetLeftPart(UriPartial.Authority)==FieldGameOrigin&&asset.UserInfo==""&&asset.AbsolutePath.StartsWith("/hoja-minigames/",StringComparison.Ordinal)&&System.Text.RegularExpressions.Regex.IsMatch(asset.AbsolutePath,@"\.(js|mjs|css|png|webp|jpg|jpeg|svg|mp3|wav|ogg|woff|woff2|json|ico)$",System.Text.RegularExpressions.RegexOptions.IgnoreCase))allowed=true;
             }
#endif
             if(!allowed&&e.Request.Uri==Origin+"/api/open-manager"&&e.Request.Method=="POST")allowed=true;
             if(!allowed&&CanvaBenchResource(e.Request.Uri,e.Request.Method,e.ResourceContext==CoreWebView2WebResourceContext.Document)){allowed=true;canvaBenchAllowed++;}
             else if(!allowed&&canvaBenchActive&&e.Request.Uri.StartsWith("https://",StringComparison.Ordinal))canvaBenchBlocked++;
            if(!allowed&&File.Exists(Path.Combine(root,"field-provider-live.flag")))allowed=FieldProviderPolicy.Resource(e.Request.Uri,e.Request.Method,e.ResourceContext==CoreWebView2WebResourceContext.Document);
#endif
            if(!allowed)e.Response=env.CreateWebResourceResponse(new MemoryStream(),403,"Lab blocked","Content-Type: text/plain");
        };
#if NATIVE_FIELD_PILOT
        core.ProcessFailed+=async(s,e)=>await RecoverRenderer(core,e.ProcessFailedKind);
#else
        core.ProcessFailed+=(s,e)=>Finish(1,"FAIL renderer "+e.ProcessFailedKind);
#endif
        if(mode=="wallpaper"){
            var screen=TargetScreen();var area=screen.Bounds;var work=screen.WorkingArea;
            int ex=GetWindowLong(Handle,-20);
            SetWindowLong(Handle,-20,(ex|0x00000080)&~0x00040000);
            Require(SetWindowPos(Handle,new IntPtr(1),area.X,area.Y,area.Width,area.Height,0x0070),"wallpaper position");
            lastBounds=area;
#if NATIVE_FIELD_PILOT
            desktopLayerActive=true;KeepDesktopLayer();
#endif
        }
        if(migrationSource!=null){
            string transfer=Path.Combine(root,"migration-"+migrationSource+".json");
            if(migrationVerifyPromoted)Require(File.Exists(transfer),"promoted verification envelope");
            if(migrationFirst||File.Exists(transfer))await VerifyMigration(core);
            else{
                // A completed profile is self-contained; old export must not be required to launch.
                Require(File.Exists(migrationMarker),"missing committed profile");
                File.WriteAllText(Path.Combine(root,"migration-"+migrationSource+".result"),"PASS committed profile starts without transfer files");
                File.WriteAllText(Path.Combine(root,"migration-"+migrationSource+".binary-count"),"0");
            }
            if(migrationVerifyPromoted){Finish(0,"PASS promoted profile exact storage readback");return;}
            if(migrationImportOnly){
                // The storage-neutral import has already read back every value
                // and blob. Do not open the dashboard or write a fixture memo.
                string temp=migrationMarker+"."+Guid.NewGuid().ToString("N")+".tmp";
                using(var stream=new FileStream(temp,FileMode.CreateNew,FileAccess.Write,FileShare.None)){
                    byte[] bytes=Encoding.UTF8.GetBytes(migrationProfile);stream.Write(bytes,0,bytes.Length);stream.Flush(true);
                }
                File.Move(temp,migrationMarker);
                Finish(0,"PASS import-only exact storage readback");return;
            }
            // Lab fault injection: terminate after complete import but before UI verification/commit.
            if(migrationFirst&&File.Exists(Path.Combine(root,"migration-"+migrationSource+".interrupt"))){
                File.WriteAllText(Path.Combine(root,"migration-"+migrationSource+".interrupted"),migrationProfile);
                Process.GetCurrentProcess().Kill();
                return;
            }
        }
        string url=Origin+"/";
        if(mode=="wallpaper"){var s=TargetScreen();var a=s.Bounds;var w=s.WorkingArea;url+="?inset="+(w.X-a.X)+","+(w.Y-a.Y)+","+(a.Right-w.Right)+","+(a.Bottom-w.Bottom);}
        var loaded=new TaskCompletionSource<bool>();
        core.NavigationCompleted+=(s,e)=>loaded.TrySetResult(e.IsSuccess);
        core.Navigate(url);
        Require(await Task.WhenAny(loaded.Task,Task.Delay(15000))==loaded.Task&&await loaded.Task,"dashboard navigation");
        Require(await core.ExecuteScriptAsync("!!document.getElementById('openMiniGames')&&document.documentElement.outerHTML.includes('"+DisplayVersion+"')")=="true","real dashboard identity");
        // Explicit isolated update fixture: exercise actual dashboard memo persistence.
        string profileProbe=Path.Combine(root,"update-profile-probe");
        if(Environment.GetEnvironmentVariable("GITHUB_ACTIONS")=="true"&&File.Exists(profileProbe)){
            string probe=File.ReadAllText(profileProbe).Trim();
            Require(probe=="seed"||probe=="verify"||probe=="empty","invalid update profile probe");
            if(probe=="seed")
                Require(await core.ExecuteScriptAsync("(()=>{const el=document.getElementById('notes');el.value='LAB update memo';el.dispatchEvent(new Event('input',{bubbles:true}));return localStorage.getItem('teacher-note')===el.value})()")=="true","seed update profile memo");
            else if(probe=="verify")
                Require(await core.ExecuteScriptAsync("document.getElementById('notes').value==='LAB update memo'&&localStorage.getItem('teacher-note')==='LAB update memo'")=="true","preserved update profile memo");
            else{
                // Real post-reset board, no mutation of storage or onboarding.
                bool fresh=false;
                for(int poll=0;poll<80&&!fresh;poll++){
                    fresh=await core.ExecuteScriptAsync("(()=>{const n=document.getElementById('notes'),v=localStorage.getItem('teacher-note');return !!n&&n.value!=='LAB update memo'&&(v===null||v==='')&&document.getElementById('schoolSetup')?.open===true})()")=="true";
                    if(!fresh)await Task.Delay(150);
                }
                Require(fresh,"fresh profile memo and school onboarding");
                File.WriteAllText(Path.Combine(root,"native-privacy-reopen.result"),"PASS real dashboard fresh memo and first-run school setup");
            }
        }
        if(migrationSource!=null){
            string note=migrationFirst?"LAB 메모":"LAB updated after migration";
            string verify="(()=>{const r=window.ttGridDebug?.().items.memo;return document.body.dataset.theme==='pink'&&document.getElementById('classHeading').textContent==='LAB "+migrationSource+" 교실'&&document.getElementById('notes').value==='"+note+"'&&r&&r.x===31&&r.y===20&&r.w===12&&r.h===5&&!r.off&&r.z===4})()";
            Require(await core.ExecuteScriptAsync(verify)=="true","migrated dashboard UI theme/name/memo/layout");
            if(note!="LAB updated after migration"){
                Require(await core.ExecuteScriptAsync("(()=>{const el=document.getElementById('notes');el.value='LAB updated after migration';el.dispatchEvent(new Event('input',{bubbles:true}));return localStorage.getItem('teacher-note')===el.value})()")=="true","actual dashboard memo edit");

            }
        }
        if(mode=="wallpaper")Require(FormBorderStyle==FormBorderStyle.None&&Bounds==TargetScreen().Bounds&&!ShowInTaskbar,"wallpaper geometry/frame");
#if NATIVE_FIELD_PILOT
        else Require(FormBorderStyle==FormBorderStyle.None&&Bounds==TargetScreen().Bounds&&!ShowInTaskbar,"fullscreen tray-only geometry/frame");
        Require(boardTray!=null&&boardTray.Visible&&boardTray.Icon!=null&&boardTrayMenu.Items.Count==3,"Hoja tray available");
#else
        else Require(FormBorderStyle==FormBorderStyle.Sizable&&ShowInTaskbar,"windowed geometry/frame");
#endif
        if(mode=="wallpaper")NativeShareInput.Start(Handle,Path.Combine(runtime,"share-input.json"),Release);
        if(migrationSource!=null&&migrationFirst){
            // Commit only after exact readback and actual dashboard UI validation, never overwrite a completed choice.
            string temp=migrationMarker+"."+Guid.NewGuid().ToString("N")+".tmp";
            using(var stream=new FileStream(temp,FileMode.CreateNew,FileAccess.Write,FileShare.None)){
                byte[] bytes=Encoding.UTF8.GetBytes(migrationProfile);
                stream.Write(bytes,0,bytes.Length);stream.Flush(true);
            }
            File.Move(temp,migrationMarker);
        }
        Publish();heartbeat.Start();
#if NATIVE_FIELD_PILOT
        string promotedProbe=Path.Combine(root,"field-promoted-profile.verify");
        if(Environment.GetEnvironmentVariable("GITHUB_ACTIONS")=="true"&&migrationSource==null&&File.Exists(promotedProbe)){
            string source=File.ReadAllText(promotedProbe).Trim();
            bool original=source=="chrome-original"||source=="edge-original";
            if(original)source=source.Substring(0,source.Length-9);
            Require(source=="chrome"||source=="edge","invalid promoted profile fixture");
            string expectedMemo=original?"LAB 메모":"LAB updated after migration";
            string verify="(()=>{const r=window.ttGridDebug?.().items.memo;return document.body.dataset.theme==='pink'&&document.getElementById('classHeading').textContent==='LAB "+source+" 교실'&&document.getElementById('notes').value==='"+expectedMemo+"'&&localStorage.getItem('teacher-note')==='"+expectedMemo+"'&&r&&r.x===31&&r.y===20&&r.w===12&&r.h===5&&!r.off&&r.z===4})()";
            Require(await core.ExecuteScriptAsync(verify)=="true","promoted profile dashboard readback");
            File.WriteAllText(Path.Combine(root,"field-promoted-profile.result"),"PASS ordinary board reads promoted "+source+" profile");
        }
        string shutdownProbe=Path.Combine(root,"field-shutdown-cycle.fixture");
        if(Environment.GetEnvironmentVariable("GITHUB_ACTIONS")=="true"&&File.Exists(shutdownProbe)){
            int cycle;
            Require(Int32.TryParse(File.ReadAllText(shutdownProbe).Trim(),out cycle)&&cycle>=1&&cycle<=21,"invalid shutdown cycle");
            if(cycle>1){
                string expected="LAB shutdown memo "+(cycle-1);
                Require(await core.ExecuteScriptAsync("document.getElementById('notes').value==='"+expected+"'&&localStorage.getItem('teacher-note')==='"+expected+"'")=="true","shutdown memo readback cycle "+cycle);
            }
            if(cycle<=20){
                string next="LAB shutdown memo "+cycle;
                Require(await core.ExecuteScriptAsync("(()=>{const el=document.getElementById('notes');el.value='"+next+"';el.dispatchEvent(new Event('input',{bubbles:true}));return localStorage.getItem('teacher-note')===el.value})()")=="true","shutdown memo write cycle "+cycle);
            }
            File.WriteAllText(Path.Combine(root,"field-shutdown-cycle.result"),"PASS memo cycle "+cycle);
            Finish(0,"PASS immediate shutdown cycle "+cycle);
            return;
        }
        if(FieldSmokeAllowed()){
            // CI first prepares an isolated school through the real server API.
            // Wait for the original school.js to finish initializing; do not dismiss
            // the onboarding dialog or bypass the presentation busy protection.
            if(Environment.GetEnvironmentVariable("GITHUB_ACTIONS")=="true"&&!String.IsNullOrEmpty(Environment.GetEnvironmentVariable("HOJA_FIELD_MANAGER_SMOKE"))){
                await FieldBoardWait("(()=>document.getElementById('schoolNow')?.textContent.startsWith('FIELD TEST SCHOOL ·')&&!document.getElementById('schoolSetup')?.open&&!document.querySelector('dialog[open]'))()","configured school and unobstructed board",100);
            }
            if(mode=="window"){
                await core.ExecuteScriptAsync("globalThis.__fieldAlarmElapsed=0;globalThis.__fieldAlarmStart=Date.now();setTimeout(()=>globalThis.__fieldAlarmElapsed=Date.now()-globalThis.__fieldAlarmStart,1000)");
                WindowState=FormWindowState.Minimized;
                await Task.Delay(2300);
                Require(await core.ExecuteScriptAsync("globalThis.__fieldAlarmElapsed>=800&&globalThis.__fieldAlarmElapsed<=5000")=="true","background board alarm timer");
                File.WriteAllText(Path.Combine(root,"field-background-timer.result"),"PASS minimized WebView2 alarm timer within five seconds");
                boardTrayOpen.PerformClick();
                Require(Visible&&WindowState!=FormWindowState.Minimized&&!ShowInTaskbar&&boardTray.Visible,"tray restore without taskbar button");
                File.WriteAllText(Path.Combine(root,"field-tray-smoke.result"),"PASS Hoja tray icon and menu restore");
            }
            if(mode=="wallpaper"){
                using(var foreground=new Form()){
                    foreground.Text="Independent application layer fixture";
                    foreground.StartPosition=FormStartPosition.Manual;
                    foreground.Bounds=new Rectangle(Bounds.X+40,Bounds.Y+40,280,160);
                    foreground.Show();foreground.Activate();
                    await Task.Delay(150);
                    Require(!TopMost&&WindowAboveBoard(foreground.Handle),"ordinary application above desktop board");
                    RestoreBoardFromTray();
                    await Task.Delay(150);
                    Require(!TopMost&&WindowAboveBoard(foreground.Handle),"tray restore must not cover ordinary application");
                    foreground.Close();
                }
                File.WriteAllText(Path.Combine(root,"field-desktop-layer.result"),"PASS normal application stays above desktop board and tray restore");
            }
            // Actual board button, same-origin native endpoint, persistent display,
            // no DOM fullscreen toggle, and unchanged native handle/layer.
            if(mode=="window"||mode=="wallpaper"){
                var before=Bounds;long hwnd=Handle.ToInt64();bool layer=desktopLayerActive;
                Require(FormBorderStyle==FormBorderStyle.None&&before==Screen.FromHandle(Handle).Bounds&&!TopMost,"always fullscreen board");
                Require(NextDisplay(new[]{"DISPLAY1","DISPLAY2","DISPLAY3"},"DISPLAY1")==1&&NextDisplay(new[]{"DISPLAY1","DISPLAY2","DISPLAY3"},"DISPLAY3")==0&&NextDisplay(new[]{"DISPLAY1"},"DISPLAY1")==0&&DisplayOrder("DISPLAY10")==10,"monitor cyclic order");
                Exception displayReadyError=null;
                try{
                    await FieldBoardWait("(()=>{const b=document.querySelector('[data-tool-key=\"fixed:전체화면\"]');return b?.textContent.includes('화면 전환')&&b.dataset.displayCount!==undefined})()","screen switch toolbar ready",80);
                }catch(Exception ex){displayReadyError=ex;}
                if(displayReadyError!=null){
                    string diagnostic=await core.ExecuteScriptAsync("(()=>{const b=document.querySelector('[data-tool-key=\"fixed:전체화면\"]');return {button:!!b,label:b?.textContent,count:b?.dataset.displayCount,bridge:typeof window.ttBoardDisplaySwitch,request:window.__ttNativeDisplayDiagnostic||'not observed'}})()");
                    throw new InvalidOperationException(displayReadyError.Message+"; "+diagnostic,displayReadyError);
                }
                // Bypass the capability-bearing relative fetch wrapper: direct requests
                // without the host capability must remain forbidden.
                await FieldBoardWait("(async()=>{const r=await fetch(location.origin+'/api/native-board-display',{cache:'no-store'});return r.status===403})()","display command without capability blocked",10);
                // Synthetic topology sequence: preference is independent of the temporary fallback.
                string preferred="DISPLAY2";
                Require(PreferredDisplayIndex(new[]{"DISPLAY1","DISPLAY2"},preferred,0)==1
                    &&PreferredDisplayIndex(new[]{"DISPLAY1"},preferred,0)==0
                    &&PreferredDisplayIndex(new[]{"DISPLAY1","DISPLAY2"},preferred,0)==1
                    &&PreferredDisplayIndex(new[]{"DISPLAY2","DISPLAY1"},preferred,1)==0
                    &&PreferredDisplayIndex(new[]{"DISPLAY1","DISPLAY3"},preferred,0)==0,"preferred display disconnect and reconnect selection");
                Require(UniqueIdentityIndex(new[]{"A","B"},"B")==1
                    &&UniqueIdentityIndex(new[]{"B","A"},"B")==0
                    &&UniqueIdentityIndex(new[]{"A"},"B")==-1
                    &&UniqueIdentityIndex(new[]{"B","B"},"B")==-1,"physical monitor identity selection");
                int count=Screen.AllScreens.Length;
                if(count==1)Require(await core.ExecuteScriptAsync("document.querySelector('[data-tool-key=\"fixed:전체화면\"]').disabled")== "true","one screen switch disabled");
                else{
                    string oldDevice=Screen.FromHandle(Handle).DeviceName;
                    await core.ExecuteScriptAsync("document.querySelector('[data-tool-key=\"fixed:전체화면\"]').click()");
                    for(int i=0;i<50&&Screen.FromHandle(Handle).DeviceName==oldDevice;i++)await Task.Delay(100);
                    Require(Screen.FromHandle(Handle).DeviceName!=oldDevice&&File.ReadAllText(Path.Combine(runtime,"display.txt")).Trim()==Screen.FromHandle(Handle).DeviceName,"screen switch and persistence");
                }
                Require(!webFullscreen&&FormBorderStyle==FormBorderStyle.None&&Bounds==Screen.FromHandle(Handle).Bounds&&Handle.ToInt64()==hwnd&&desktopLayerActive==layer&&!TopMost,"screen switch preserves board and layer");
                File.WriteAllText(Path.Combine(root,"field-fullscreen-smoke.result"),"PASS always fullscreen board, screen switch control, cyclic order and no window-mode transition");
            }
            // Exercise the real speaker settings UI with a disposable in-memory
            // provider. No physical Windows audio endpoint is ever changed.
            await core.ExecuteScriptAsync(@"window.__fieldSpeakerResult=null;(async()=>{const old=localStorage.getItem('class-speakers'),real=window.fetch,wait=ms=>new Promise(r=>setTimeout(r,ms));let devices=[{id:'field-speaker-a',name:'Field speaker A',current:true},{id:'field-speaker-b',name:'Field speaker B',current:false}],writes=[];const q=id=>document.getElementById(id),notice=()=>q('speakerNotice').textContent;window.fetch=async function(input,init){if(String(input)==='/api/speakers')return new Response(JSON.stringify({list:devices}),{headers:{'Content-Type':'application/json'}});if(String(input)==='/api/speakers/set'){const d=JSON.parse(new TextDecoder().decode(Uint8Array.from(atob(init.body),c=>c.charCodeAt(0))));writes.push(d.id);devices.forEach(x=>x.current=x.id===d.id);return new Response('{}');}return real.apply(this,arguments)};const until=async(f,stage)=>{for(let i=0;i<100;i++){if(f())return;await wait(100)}throw Error('speaker fixture timeout '+stage+' / '+notice()+' / title='+q('toggleSpeaker').title)};try{q('settings').showModal();q('speakerRefresh').click();await until(()=>[...q('speakerA').options].some(x=>x.value==='field-speaker-b'),'initial list');q('speakerA').value='field-speaker-a';q('speakerB').value='field-speaker-b';q('speakerLabelA').value='교실';q('speakerLabelB').value='칠판';q('speakerSave').click();const stored=localStorage.getItem('class-speakers');if(!stored||JSON.parse(stored).b.id!=='field-speaker-b')throw Error('speaker save');devices=devices.filter(x=>x.id!=='field-speaker-b');q('speakerRefresh').click();await until(()=>q('speakerB').selectedOptions[0]?.textContent.includes('연결 끊김'),'offline choice');if(q('speakerB').value!=='field-speaker-b'||localStorage.getItem('class-speakers')!==stored)throw Error('disconnected mapping erased');q('speakerSave').click();if(localStorage.getItem('class-speakers')!==stored)throw Error('offline save changed mapping');q('settings').close();q('toggleSpeaker').click();await wait(300);if(writes.length)throw Error('offline speaker switched');devices.push({id:'field-speaker-b',name:'Field speaker B',current:false});await until(()=>q('toggleSpeaker').title.includes('칠판 · 연결됨'),'reconnected tooltip');if(writes.length)throw Error('reconnection changed default');q('toggleSpeaker').click();await until(()=>writes.length===1&&writes[0]==='field-speaker-b','explicit switch');if(localStorage.getItem('class-speakers')!==stored)throw Error('reconnection changed settings');return 'ok'}finally{window.fetch=real;if(old===null)localStorage.removeItem('class-speakers');else localStorage.setItem('class-speakers',old);if(q('settings').open)q('settings').close()}})().then(v=>window.__fieldSpeakerResult=v,e=>window.__fieldSpeakerResult=String(e?.stack||e))");
            string speakerResult="null";
            for(int i=0;i<200&&speakerResult=="null";i++){await Task.Delay(100);speakerResult=await core.ExecuteScriptAsync("window.__fieldSpeakerResult");}
            Require(speakerResult=="\"ok\"","speaker disconnect/reconnect settings: "+speakerResult);
            // Restore both in-memory and persisted original settings by reloading
            // the isolated board before the remaining integration checks.
            await core.ExecuteScriptAsync("location.reload()");
            await FieldBoardWait("!!document.querySelector('[data-tool-key=\"fixed:전체화면\"]')&&document.readyState==='complete'","board after isolated audio test",100);
            File.WriteAllText(Path.Combine(root,"field-speaker-reconnect.result"),"PASS actual UI disconnect, offline save, reconnect without forced default change, switch restored");
            // Phase 8A: actual WebView2 request path, not direct HTTP from PowerShell.
            // Invalid URL must reach the real server's validation, never open an app.
            await FieldBoardWait(@"(async()=>{const f=await fetch('/api/fonts'),j=await f.json();const b=await fetch('/api/open-web',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({url:'file:///C:/Windows/notepad.exe'})});const bad=await b.json();const m=await fetch('/api/open-web');const w=await fetch('/api/fonts',{method:'POST'});return f.ok&&Array.isArray(j.list)&&j.list.length>0&&b.status===400&&bad.error==='url'&&m.status===403&&w.status===403})()","Phase 8A actual WebView fonts, open-web server URL validation and method guards",20);
            File.WriteAllText(Path.Combine(root,"field-8a-api.result"),"PASS actual WebView fonts, server URL rejection, wrong method rejection");
            await FieldBoardWait(@"(async()=>{const t=await fetch('/api/touch-check'),d=await t.json();const wrong=await fetch('/api/touch-check/fix');const u=await fetch('/api/update/status'),j=await u.json();return t.ok&&['single','unknown','ok','mismatch','none'].includes(d.status)&&d.screens>=1&&wrong.status===403&&u.ok&&typeof j.current==='string'&&j.manualSupported===false})()","Phase 8D actual touch and update status API",20);
            File.WriteAllText(Path.Combine(root,"field-8d-api.result"),"PASS actual WebView touch and native update status");
            Require(!core.Settings.IsZoomControlEnabled&&!core.Settings.IsPinchZoomEnabled&&Math.Abs(browser.ZoomFactor-1.0)<0.0001,"native board fixed page and pinch zoom");
            await FieldBoardWait("['stable','hidden'].includes(window.__ttToolBootResult)&&!document.documentElement.hasAttribute('data-tt-tools-boot')&&Math.abs((visualViewport?.scale||1)-1)<0.001","teaching tools reveal only after initial layout fit",60);
            File.WriteAllText(Path.Combine(root,"field-zoom-startup.result"),"PASS fixed native zoom and teaching-tool first fit gate");
            // Actual browser layout: regular tiles are square even in a short
            // horizontal widget; the speaker retains its two-column footprint.
            string square=await core.ExecuteScriptAsync(@"(()=>{const c=document.querySelector('.grid>.card[data-widget=tools]'),a=c?.querySelector('.tools');if(!a||innerWidth<=900||c.dataset.toolsDirection==='vertical')return 'skip';const b=[...a.querySelectorAll(':scope>button:not([hidden])')].map(x=>x.getBoundingClientRect()).filter(x=>x.width>0&&x.height>0);return b.length>0&&b.every(r=>Math.abs(r.width-r.height)<=1)?'ok':'bad'})()");
            Require(square=="\"ok\""||square=="\"skip\"","horizontal square teaching tools");
            // Resize a real saved-layout widget in memory, then restore it.
            // Check square tiles, increasing icon/label scale, and the useful
            // vertical area even when horizontal scrolling is required.
            await core.ExecuteScriptAsync(@"window.__fieldToolScaleResult=null;(async()=>{if(innerWidth<=900)return 'skip';const old={...layout.items.tools},dir=layout.toolsDirection;const card=widgetCard('tools'),a=card.querySelector('.tools');const frame=()=>new Promise(r=>requestAnimationFrame(()=>requestAnimationFrame(()=>requestAnimationFrame(r))));const visible=()=>[...a.querySelectorAll(':scope>button:not([hidden]),:scope>.spk-split:not([hidden])')].filter(e=>getComputedStyle(e).display!=='none');const sample=()=>{const all=visible(),tiles=all.filter(e=>!e.classList.contains('spk-split'));const t=tiles[0],i=t?.querySelector('svg.tt-icon.tool-icon-vector'),l=t?.querySelector('span:not(.tool-icon)'),sp=all.find(e=>e.classList.contains('spk-split'));if(!t||!i||!l||!sp)return null;const r=t.getBoundingClientRect(),sr=sp.getBoundingClientRect(),ar=a.getBoundingClientRect(),cr=card.getBoundingClientRect();const right=Math.max(...all.map(e=>e.getBoundingClientRect().right));return {width:r.width,height:r.height,icon:i.getBoundingClientRect().height,font:parseFloat(getComputedStyle(l).fontSize),area:a.clientHeight,panel:cr.width,tail:cr.right-right,units:all.reduce((n,e)=>n+(e===sp?2:1),0),square:tiles.every(e=>{const b=e.getBoundingClientRect();return Math.abs(b.width-b.height)<=1}),speaker:Math.abs(sr.height-r.height)<=1,noScroll:getComputedStyle(a).overflowX==='hidden'&&a.scrollWidth<=a.clientWidth+1&&all.every(e=>{const b=e.getBoundingClientRect();return b.left>=ar.left-1&&b.right<=ar.right+1}),inScreen:cr.left>=-1&&cr.right<=innerWidth+1}};let hidden=[];try{layout.toolsDirection='horizontal';const samples=[];for(const h of [2,4,5]){Object.assign(layout.items.tools,{...old,y:Math.min(old.y,GRID_ROWS-h),h});layoutApply();await frame();await frame();samples.push(sample())}const [s,m,b]=samples;const valid=v=>v&&v.square&&v.speaker&&v.noScroll&&v.inScreen&&v.tail>=-1&&v.tail<=8;const grow=samples.every(valid)&&m.height>s.height&&m.width>s.width&&m.icon>s.icon&&m.font>s.font&&b.height>=m.height;Object.assign(layout.items.tools,{...old,y:Math.min(old.y,GRID_ROWS-2),h:2});layoutApply();await frame();await frame();const before=sample(),pet=window.ttHoja,st=pet?.state,S=pet?.where().S,oldRect=card.getBoundingClientRect(),oldPath={card,y:Math.round(oldRect.top+2),x0:Math.ceil(oldRect.left+6),x1:Math.floor(oldRect.right-6-64*S)};hidden=visible().filter(e=>e.dataset.app&&!REQUIRED_APPS.has(e.dataset.app)&&!e.classList.contains('spk-split')).slice(0,3);if(!hidden.length)return 'no optional fixture tools';for(const e of hidden)e.hidden=true;await frame();await frame();const fewer=sample();if(!pet||!st||!S)return 'missing pet path';const savedState={...st},rect=card.getBoundingClientRect();let pathOK=false;try{Object.assign(st,{path:oldPath,x:oldPath.x1,feet:oldPath.y,act:'walk',to:{x:oldPath.x1,run:false},classNap:false,escape:null,exitDone:null,entering:false,sleeping:false,jump:null});pet.refreshRoamPath();const right=Math.floor(rect.right-6-64*S);pathOK=st.path.card===card&&st.path.x1===right&&st.x<=right&&(!st.to||st.to.x<=right)&&st.feet===Math.round(rect.top+2);}finally{Object.assign(st,savedState)}for(const e of hidden)e.hidden=false;hidden=[];await frame();await frame();const after=sample();const adapt=[before,fewer,after].every(valid)&&fewer.units<before.units&&fewer.panel<before.panel&&fewer.height===before.height&&Math.abs(after.panel-before.panel)<=1&&after.units===before.units;return grow&&adapt&&pathOK?'ok':JSON.stringify({samples,before,fewer,after,grow,adapt,pathOK})}finally{for(const e of hidden)e.hidden=false;layout.items.tools=old;layout.toolsDirection=dir;layoutApply();await frame()}})().then(v=>window.__fieldToolScaleResult=v,e=>window.__fieldToolScaleResult=String(e?.stack||e))");
            string toolScale="null";
            for(int i=0;i<100&&toolScale=="null";i++){
                await Task.Delay(100);
                toolScale=await core.ExecuteScriptAsync("window.__fieldToolScaleResult");
            }
            await core.ExecuteScriptAsync("delete window.__fieldToolScaleResult");
            Require(toolScale=="\"ok\""||toolScale=="\"skip\"","horizontal toolbar proportionate sizing: "+toolScale);
            Require(await core.ExecuteScriptAsync(@"(()=>{const box=document.getElementById('weatherBox'),f=document.createElement('div');f.className='wx-now';f.style.width='110px';f.innerHTML='<div><span class=wx-word>구름 조금</span></div>';box.append(f);const label=f.querySelector('.wx-word');const ok=getComputedStyle(label).whiteSpace==='nowrap'&&getComputedStyle(label).wordBreak==='keep-all';f.remove();return ok})()")=="true","weather word does not split");
            File.WriteAllText(Path.Combine(root,"field-compact-ui.result"),"PASS square horizontal tools and nonwrapping weather words");
            // Exercise the candidate overlay without contacting Canva or playing audio.
            await FieldBoardWait("(()=>{const c=document.getElementById('ttBackdropScene');return !!c&&!c.hidden&&c.getContext('2d').getImageData(384,128,1,1).data[3]===255})()","automatic seasonal backdrop",100);
            Require(await core.ExecuteScriptAsync("(()=>{const d=document.getElementById('ttMediaDialog');if(!d||d.open||typeof window.ttMediaFocusActive!=='function')return false;d.classList.add('mm-playing');d.showModal();const ok=window.ttMediaFocusActive()&&getComputedStyle(document.getElementById('ttBackdrop')).visibility==='hidden'&&getComputedStyle(d).backdropFilter==='none';d.close();d.classList.remove('mm-playing');return ok&&!window.ttMediaFocusActive()&&getComputedStyle(document.getElementById('ttBackdrop')).visibility!=='hidden'})()")=="true","media focus active and restored");
            // Decode the exact seven packaged voice clips in the real WebView2 engine, silently.
            await core.ExecuteScriptAsync(@"window.__fieldVoiceDecode=null;(async()=>{const script=[...document.scripts].find(s=>s.textContent.includes('const miniLessonVoiceBank=Object.freeze('));const match=script?.textContent.match(/const miniLessonVoiceBank=Object\.freeze\((\{[^}]+\})\);/);if(!match)throw Error('voice bank missing');const bank=JSON.parse(match[1]),ids=['HOJA','NAHANSANG','SUMAKSAE','GWANGGAETO_KING','MURYEONG_KING','BANGASAYUSANG','CHILJIDO_ELDER'];if(Object.keys(bank).length!==ids.length)throw Error('voice count');const ctx=new OfflineAudioContext(1,24000,24000);const report=[];for(const id of ids){const raw=Uint8Array.from(atob(bank[id]),c=>c.charCodeAt(0));const b=await ctx.decodeAudioData(raw.buffer);const samples=b.getChannelData(0);let peak=0;for(let i=0;i<samples.length;i++)peak=Math.max(peak,Math.abs(samples[i]));if(b.numberOfChannels!==1||b.duration<.5||b.duration>5.5||peak<.01)throw Error('invalid clip '+id);report.push({id,seconds:b.duration,bytes:raw.length})}return report})().then(v=>window.__fieldVoiceDecode=JSON.stringify(v),e=>window.__fieldVoiceDecode='FAIL '+String(e))");
            string voiceDecode="null";for(int i=0;i<100&&voiceDecode=="null";i++){await Task.Delay(100);voiceDecode=await core.ExecuteScriptAsync("window.__fieldVoiceDecode");}
            Require(voiceDecode!="null"&&!voiceDecode.Contains("FAIL"),"actual WebView2 farewell MP3 decode: "+voiceDecode);
            File.WriteAllText(Path.Combine(root,"field-farewell-voice.result"),"PASS seven packaged mono MP3 clips decoded in WebView2 (silent): "+voiceDecode);
            // Real shared PIN dialog in an isolated, deterministic lesson fixture.
            // Stub only the external game navigation for the permission lifecycle;
            // the following smoke still opens the actual game and checks its protocol.
            await core.ExecuteScriptAsync(@"window.__fieldMiniUnlockResult=null;(async()=>{
              const key='class-podo-board',periodKey='class-periods',originalPin=localStorage.getItem(key),originalPeriods=localStorage.getItem(periodKey),oldWeek=lastWeek,oldConfirmed=weekAlertConfirmed,oldTimes=periods,oldNow=Date.now,oldClock=seoulClock,oldOpen=miniOpen;
              const check=(value,msg)=>{if(!value)throw Error(msg)};
              const pause=()=>new Promise(r=>setTimeout(r,30));
              async function wait(fn,msg){for(let i=0;i<120;i++){if(fn())return;await pause()}throw Error(msg)}
              const q=id=>document.getElementById(id),pin='2468';
              const click=()=>q('miniLessonTeacherUnlock').click(),submit=v=>{q('podoPinInput').value=v;q('podoPinDialog').querySelector('form').requestSubmit()};
              const restore=(k,v)=>v===null?localStorage.removeItem(k):localStorage.setItem(k,v);
              let opens=0,now=Date.parse('2026-12-03T09:15:00+09:00');
              try{
                check(!miniDialog.open&&!window.ttRoutine?.locked?.(),'fixture board available');
                seoulClock=(d)=>d?oldClock(d):{date:'2026-12-03',day:4,md:'12/3',minute:555,second:0};
                Date.now=()=>now;
                lastWeek={referenceDate:'2026-12-03',dates:['11/30','12/1','12/2','12/3','12/4'],rows:[{label:'1교시',cells:['','','','수학','']},{label:'2교시',cells:['','','','국어','']}]};
                periods=[['09:00','09:40'],['09:50','10:30'],['10:40','11:20'],['11:30','12:10'],['13:00','13:40'],['13:50','14:30'],['14:40','15:20']];
                localStorage.setItem(periodKey,JSON.stringify(periods));weekAlertConfirmed=true;
                miniOpen=()=>{if(miniLessonBlocked())return;opens++;miniDialog.showModal()};
                localStorage.removeItem(key);miniOpen();check(!!q('miniLessonTeacherUnlock')&&!miniDialog.open,'lesson blocked');
                click();check(!q('podoPinDialog').open&&miniLessonFarewell.textContent.includes('먼저 설정'),'unset PIN cannot self-enroll');
                const bytes=new TextEncoder().encode('TT-PODO-V1/'+pin);
                const hash=crypto.subtle?Array.from(new Uint8Array(await crypto.subtle.digest('SHA-256',bytes)),x=>x.toString(16).padStart(2,'0')).join(''):Array.from(bytes).join('-');
                localStorage.setItem(key,JSON.stringify({version:1,configured:false,pinHash:hash}));
                click();await wait(()=>q('podoPinDialog').open,'shared PIN dialog');submit('0000');await wait(()=>q('podoPinError').textContent.includes('맞지 않습니다'),'wrong PIN rejected');check(!miniDialog.open&&opens===0,'wrong PIN stays blocked');
                q('podoPinCancel').click();await wait(()=>!q('miniLessonTeacherUnlock').disabled,'cancel resolved');
                click();await wait(()=>q('podoPinDialog').open,'reopen PIN');submit(pin);await wait(()=>miniDialog.open&&opens===1,'valid PIN opens one game');
                check(!miniLessonNow()&&!miniLessonBlocked(),'effective schedule disabled for authorized run');
                miniClose();check(miniLessonNow()?.locked&&miniLessonBlocked(),'close revokes authorization');
                click();await wait(()=>q('podoPinDialog').open,'second PIN required');submit(pin);await wait(()=>miniDialog.open&&opens===2,'second authorized run');
                now=Date.parse('2026-12-03T09:55:00+09:00');check(miniLessonNow()?.locked,'next lesson revokes authorization');
                miniClose();return 'ok';
              }finally{
                if(q('podoPinDialog')?.open)q('podoPinCancel').click();
                miniClose();if(miniLessonFarewell)miniLessonDismiss(miniLessonFarewell);
                miniOpen=oldOpen;seoulClock=oldClock;Date.now=oldNow;lastWeek=oldWeek;periods=oldTimes;weekAlertConfirmed=oldConfirmed;
                restore(key,originalPin);restore(periodKey,originalPeriods);
              }
            })().then(v=>window.__fieldMiniUnlockResult=v,e=>window.__fieldMiniUnlockResult=String(e?.stack||e))");
            await FieldBoardWait("window.__fieldMiniUnlockResult!==null","minigame teacher PIN lifecycle result",150);
            string miniUnlock=await core.ExecuteScriptAsync("window.__fieldMiniUnlockResult");
            Require(miniUnlock=="\"ok\"","minigame teacher PIN lifecycle: "+miniUnlock);
            File.WriteAllText(Path.Combine(root,"field-mini-teacher-unlock.result"),"PASS existing PIN, unset PIN denied, wrong PIN, cancel, correct PIN, close revocation, next lesson revocation");
            // Fresh isolated pilot data only, no clock override or fake game message.
            Require(await core.ExecuteScriptAsync("(()=>{document.getElementById('openMiniGames').click();return document.getElementById('miniGames').open})()")=="true","field game menu open");
            bool ready=false;
            for(int i=0;i<250;i++){
                if(await core.ExecuteScriptAsync("(()=>{const f=document.getElementById('miniFrame');return f.src.startsWith('"+FieldGameOrigin+"/hoja-minigames/')&&document.getElementById('miniGames').open&&document.getElementById('miniNotice').hidden})()")=="true"){ready=true;break;}
                await Task.Delay(100);
            }
            Require(ready,"field game actual protocol 4 ready");
            Require(await core.ExecuteScriptAsync("(()=>{document.getElementById('miniBack').click();return !document.getElementById('miniGames').open&&!document.getElementById('miniFrame').hasAttribute('src')})()")=="true","field game close");
            File.WriteAllText(Path.Combine(root,"field-game-smoke.result"),"PASS real "+(FieldGameOrigin.StartsWith("https:")?"online":"packaged")+" mini-game protocol 4 ready and close");
#if NATIVE_ONLINE_PILOT
            if(Environment.GetEnvironmentVariable("GITHUB_ACTIONS")=="true"){
                string report=await VerifyCanvaBench(core);
                await core.ExecuteScriptAsync(@"(()=>{if(window.__benchFocusStyle)window.__benchFocusStyle.sheet.disabled=false;if(window.__benchFocusOriginal)window.ttMediaFocusActive=window.__benchFocusOriginal;const d=document.getElementById('ttMediaDialog');if(d?.open)document.getElementById('ttMediaBottomClose').click();return !d?.open})()");
                File.AppendAllText(Path.Combine(root,"field-game-smoke.result"),Environment.NewLine+report);
                string localReport=await VerifyLocalMediaBench(core);
                await core.ExecuteScriptAsync(@"(()=>{const b=window.__localBench;if(b){b.running=false;for(const [name,fn] of b.methods)CanvasRenderingContext2D.prototype[name]=fn;b.style.sheet.disabled=false;window.ttMediaFocusActive=b.original;b.canvas?.remove();if(b.d.open)b.d.close();b.d.classList.remove('mm-playing');delete window.__localBench}return true})()");
                File.AppendAllText(Path.Combine(root,"field-game-smoke.result"),Environment.NewLine+localReport);
            }
#endif
        }
#endif
        PublishUpdateReady();
        File.WriteAllText(Path.Combine(root,"native-launch.ready"),mode+" "+Process.GetCurrentProcess().Id+" "+Handle.ToInt64());
    }
    async Task VerifyMigration(CoreWebView2 core){
#if NATIVE_FIELD_MIGRATION_TEST
        ServerLog("native-migration-trace.log","open transfer envelope");
#endif
        string input=Path.Combine(root,"migration-"+migrationSource+".json");
        Require(new FileInfo(input).Length<=192L*1024*1024,"transfer too large");
        string data=File.ReadAllText(input,Encoding.Unicode);
        Require(data.Length<=96*1024*1024,"transfer too large");
        var serializer=new System.Web.Script.Serialization.JavaScriptSerializer(){MaxJsonLength=4*1024*1024};
        var loaded=new TaskCompletionSource<bool>();
        EventHandler<CoreWebView2NavigationCompletedEventArgs> handler=(s,e)=>loaded.TrySetResult(e.IsSuccess);
        core.NavigationCompleted+=handler;core.Navigate(Origin+"/__lab_migration");
        Require(await Task.WhenAny(loaded.Task,Task.Delay(10000))==loaded.Task&&await loaded.Task,"migration neutral page");
        core.NavigationCompleted-=handler;
#if NATIVE_FIELD_MIGRATION_TEST
        ServerLog("native-migration-trace.log","neutral origin loaded; initialize transfer script");
#endif
        await core.ExecuteScriptAsync(File.ReadAllText(Path.Combine(AppDomain.CurrentDomain.BaseDirectory,"migration-transfer.js")));
        Require(await core.ExecuteScriptAsync("globalThis.__migrationParts=[];true")=="true","chunk initialization");
        int chunks=0;
        for(int offset=0;offset<data.Length;){
            int count=Math.Min(512*1024,data.Length-offset);
            if(offset+count<data.Length&&Char.IsHighSurrogate(data[offset+count-1]))count--;
            string part=serializer.Serialize(data.Substring(offset,count));
            chunks++;
            Require(await core.ExecuteScriptAsync("__migrationParts.push("+part+")")==chunks.ToString(),"chunk delivery");
            offset+=count;
        }
        File.WriteAllText(Path.Combine(root,"migration-"+migrationSource+".chunks"),chunks.ToString());
        bool first=migrationFirst;
        migrationServing=first;
        string unpack="let expected=JSON.parse(__migrationParts.join(''));delete globalThis.__migrationParts;";
        if(first){
            await core.ExecuteScriptAsync("(async()=>{try{"+unpack+"await ttMigration.restore(expected);document.title='migration-ok'}catch(e){document.title='migration-fail: '+e.message}})()");
        }else if(migrationVerifyPromoted){
            await core.ExecuteScriptAsync("(async()=>{try{"+unpack+"let actual=await ttMigration.snapshot();if(JSON.stringify(expected)!==JSON.stringify(actual))throw Error('promoted storage mismatch');document.title='migration-ok'}catch(e){document.title='migration-fail: '+e.message}})()");
        }else{
            await core.ExecuteScriptAsync("(async()=>{try{"+unpack+"let actual=await ttMigration.snapshot();let diff=ttMigration.comparePersisted(expected,actual);document.title=diff.length?'migration-fail: '+diff.join('; '):'migration-ok'}catch(e){document.title='migration-fail: '+e.message}})()");
        }
        string title="";
        for(int i=0;i<1200;i++){title=await core.ExecuteScriptAsync("document.title");if(title.Contains("migration-ok"))break;if(title.Contains("migration-fail"))throw new IOException(title);await Task.Delay(100);}
        migrationServing=false;
        Require(title.Contains("migration-ok"),"migration timeout");
#if NATIVE_FIELD_MIGRATION_TEST
        ServerLog("native-migration-trace.log","storage readback passed");
#endif
        File.WriteAllText(Path.Combine(root,"migration-"+migrationSource+".binary-count"),migrationBinaryRequests.ToString());
        File.WriteAllText(Path.Combine(root,"migration-"+migrationSource+".result"),first?"PASS exact import and readback":migrationVerifyPromoted?"PASS promoted profile exact storage readback":"PASS repeated launch preserves user edit and IndexedDB blobs");
    }
    string ModeJson(){return "{\"mode\":\""+mode+"\",\"window\":"+Handle.ToInt64()+",\"pid\":"+Process.GetCurrentProcess().Id+",\"release\":\""+Release+"\"}";}
    void Publish(){
        ownedWindow=Handle.ToInt64();
        string tmp=modeFile+".native-tmp";
        string json=ModeJson();
        // Only a heartbeat published by this research launcher has this exact ownership proof.
        string proof=Path.Combine(runtime,"native-mode-owner.json");
        if(!published){
            Require(!File.Exists(modeFile),"unexpected mode file before publish");
            File.WriteAllText(proof,json,new UTF8Encoding(false));
        }
        File.WriteAllText(tmp,json,new UTF8Encoding(false));
        if(File.Exists(modeFile))File.Replace(tmp,modeFile,null);else File.Move(tmp,modeFile);
        published=true;
    }
    #if NATIVE_FIELD_PILOT
    async void InjectRendererCrash(){
        // CI only: use the board's own DevTools target, never a global process kill.
        try{
            var core=browser.CoreWebView2;
            Require(published&&!closing&&core!=null,"renderer crash fixture readiness");
            Require(await core.ExecuteScriptAsync("(()=>{const el=document.getElementById('notes');el.value='LAB renderer recovery memo';el.dispatchEvent(new Event('input',{bubbles:true}));return localStorage.getItem('teacher-note')===el.value})()")=="true","renderer fixture memo write");
            ServerLog("native-renderer.log","CI Page.crash requested");
            var crash=core.CallDevToolsProtocolMethodAsync("Page.crash","{}");
            // Page.crash may destroy the target before the RPC acknowledges.
            if(await Task.WhenAny(crash,Task.Delay(3000))==crash)await crash;
        }catch(Exception ex){ServerLog("native-renderer.log","CI Page.crash response "+ex.GetType().Name);}
    }
    async Task RecoverRenderer(CoreWebView2 core,CoreWebView2ProcessFailedKind kind){
        if(closing||IsDisposed)return;
        ServerLog("native-renderer.log",DateTime.UtcNow.ToString("o")+" "+kind);
        // Keep startup strict, and let WebView2 recover its own auxiliary
        // processes. A crashed subframe must not kill the classroom board.
        if(!published){Finish(1,"FAIL renderer during startup "+kind);return;}
        switch(kind){
            case CoreWebView2ProcessFailedKind.BrowserProcessExited:
                // The parent may replace this board once while retaining its
                // already-owned server. Startup and other errors stay fatal.
                Finish(21,"FAIL browser process exited; restart eligible");return;
            case CoreWebView2ProcessFailedKind.FrameRenderProcessExited:
            case CoreWebView2ProcessFailedKind.GpuProcessExited:
            case CoreWebView2ProcessFailedKind.UtilityProcessExited:
            case CoreWebView2ProcessFailedKind.RenderProcessUnresponsive:
                return;
            case CoreWebView2ProcessFailedKind.RenderProcessExited:
                break;
            default:
                Finish(1,"FAIL renderer "+kind);return;
        }
        if(rendererRecoveryActive)return;
        if(DateTime.UtcNow-lastRendererRecoveryUtc<TimeSpan.FromSeconds(60)){
            Finish(1,"FAIL repeated board renderer crash");return;
        }
        rendererRecoveryActive=true;lastRendererRecoveryUtc=DateTime.UtcNow;
        var loaded=new TaskCompletionSource<bool>();
        EventHandler<CoreWebView2NavigationCompletedEventArgs> handler=(s,e)=>loaded.TrySetResult(e.IsSuccess);
        try{
            core.NavigationCompleted+=handler;
            core.Reload();
            Require(await Task.WhenAny(loaded.Task,Task.Delay(15000))==loaded.Task&&await loaded.Task,"renderer reload navigation");
            if(closing||IsDisposed)return;
            var identity=core.ExecuteScriptAsync("!!document.getElementById('openMiniGames')&&document.documentElement.outerHTML.includes('"+DisplayVersion+"')");
            Require(await Task.WhenAny(identity,Task.Delay(10000))==identity&&await identity=="true","renderer reload dashboard identity");
            if(FieldSmokeAllowed()&&File.Exists(Path.Combine(root,"field-renderer-crash.verify"))){
                var memo=core.ExecuteScriptAsync("document.getElementById('notes').value==='LAB renderer recovery memo'&&localStorage.getItem('teacher-note')==='LAB renderer recovery memo'");
                Require(await Task.WhenAny(memo,Task.Delay(10000))==memo&&await memo=="true","renderer recovery memo");
                File.WriteAllText(Path.Combine(root,"field-renderer-crash.result"),"PASS real renderer crash, dashboard reload and memo readback");
            }
            ServerLog("native-renderer.log","RECOVERED main renderer");
        }catch(Exception ex){
            if(!closing&&!IsDisposed){ServerLog("native-renderer.log","FAIL renderer recovery "+ex.GetType().Name);Finish(1,"FAIL renderer recovery");}
        }finally{
            try{core.NavigationCompleted-=handler;}catch{}
            rendererRecoveryActive=false;
        }
    }
    void RefreshDisplayBounds(){
        try{
            // TargetScreen falls back to the primary display without rewriting
            // the user's preference. Retry transient topology and file errors.
            Screen target=TargetScreen();
            if(target==null||target.Bounds.Width<=0||target.Bounds.Height<=0)throw new IOException("display temporarily unavailable");
            Rectangle next=target.Bounds;
            if(next!=lastBounds||Bounds!=next){
                if(!SetWindowPos(Handle,IntPtr.Zero,next.X,next.Y,next.Width,next.Height,0x0014))throw new System.ComponentModel.Win32Exception(Marshal.GetLastWin32Error(),"display resize");
                lastBounds=next;
            }
            if(displayRefreshFailures>0)ServerLog("native-display.log","RECOVERED display refresh after "+displayRefreshFailures+" failures");
            displayRefreshFailures=0;
        }catch(IOException ex){RecordDisplayFailure(ex);}
        catch(UnauthorizedAccessException ex){RecordDisplayFailure(ex);}
        catch(System.ComponentModel.Win32Exception ex){RecordDisplayFailure(ex);}
    }
    void RecordDisplayFailure(Exception ex){
        if(displayRefreshFailures<Int32.MaxValue)displayRefreshFailures++;
        if(displayRefreshFailures==1||displayRefreshFailures%60==0)ServerLog("native-display.log","RETRY display refresh "+ex.GetType().Name+" failures="+displayRefreshFailures);
    }
    DateTime lastModeHeartbeatUtc=DateTime.MinValue;
    void RefreshModeHeartbeat(){
        // Only refresh an already established ownership record. Initial publish
        // remains strict; a temporarily locked mode file must not close the board.
        Require(published,"heartbeat before initial mode publish");
        if(heartbeatPublishFailures==0&&(DateTime.UtcNow-lastModeHeartbeatUtc).TotalMilliseconds<1900)return;
        try{
            Publish();lastModeHeartbeatUtc=DateTime.UtcNow;
            if(heartbeatPublishFailures>0)ServerLog("native-heartbeat.log","RECOVERED mode publish after "+heartbeatPublishFailures+" failures");
            heartbeatPublishFailures=0;
        }catch(IOException ex){RecordModeHeartbeatFailure(ex);}
        catch(UnauthorizedAccessException ex){RecordModeHeartbeatFailure(ex);}
    }
    void RecordModeHeartbeatFailure(Exception ex){
        if(heartbeatPublishFailures<Int32.MaxValue)heartbeatPublishFailures++;
        if(heartbeatPublishFailures==1||heartbeatPublishFailures%60==0)ServerLog("native-heartbeat.log","RETRY mode publish "+ex.GetType().Name+" failures="+heartbeatPublishFailures);
    }
    #endif
    void RemoveOwnedMode(){
        if(!published)return;
        try{
            if(File.Exists(modeFile)){
                var json=new System.Web.Script.Serialization.JavaScriptSerializer().Deserialize<System.Collections.Generic.Dictionary<string,object>>(File.ReadAllText(modeFile));
                if(Convert.ToInt64(json["window"])==ownedWindow&&Convert.ToInt32(json["pid"])==Process.GetCurrentProcess().Id){
                    File.Delete(modeFile);
                    string proof=Path.Combine(runtime,"native-mode-owner.json");
                    if(File.Exists(proof)&&File.ReadAllText(proof)==ModeJson())File.Delete(proof);
                }
            }
        }catch{}
    }
    #if NATIVE_FIELD_PILOT
    void WaitForBrowserShutdown(){
        try{
            // The message loop has ended; explicitly release the WebView before
            // the parent is allowed to close its kill-on-close job handle.
            if(!browser.IsDisposed)browser.Dispose();
            bool exited=ownedBrowserProcess!=null&&ownedBrowserProcess.WaitForExit(10000);
            if(!exited&&exitCode==0)exitCode=1;
            File.WriteAllText(Path.Combine(root,"native-browser-shutdown.result"),exited?"PASS owned WebView2 browser exited":"FAIL owned WebView2 browser exit unconfirmed");
        }catch(Exception ex){
            if(exitCode==0)exitCode=1;
            try{File.WriteAllText(Path.Combine(root,"native-browser-shutdown.result"),"FAIL WebView2 shutdown "+ex.GetType().Name);}catch{}
        }finally{if(ownedBrowserProcess!=null){ownedBrowserProcess.Dispose();ownedBrowserProcess=null;}}
    }
    #endif
    void Finish(int code,string message){if(closing)return;closing=true;exitCode=code;heartbeat.Stop();NativeShareInput.Stop();RemoveOwnedMode();File.WriteAllText(resultFile,message);Close();}
    // Caller holds exclusive launcher lock. Never terminate processes on stale metadata.
    static bool RecoverStaleMode(string runtime){
        string mode=Path.Combine(runtime,"board-mode.json"),proof=Path.Combine(runtime,"native-mode-owner.json");
        if(!File.Exists(mode))return true;
        try{
            if(!File.Exists(proof))return false;
            string raw=File.ReadAllText(mode);
            if(raw!=File.ReadAllText(proof))return false;
            var d=new System.Web.Script.Serialization.JavaScriptSerializer().Deserialize<System.Collections.Generic.Dictionary<string,object>>(raw);
            int pid=Convert.ToInt32(d["pid"]);long hwnd=Convert.ToInt64(d["window"]);
            if(pid<=0||hwnd<=0||(string)d["release"]!=Release||((string)d["mode"]!="window"&&(string)d["mode"]!="wallpaper"))return false;
            // A reused PID or HWND is ambiguous: retain metadata and refuse.
            try{using(var proc=Process.GetProcessById(pid)){if(!proc.HasExited)return false;}}catch(ArgumentException){}
            uint owner;GetWindowThreadProcessId(new IntPtr(hwnd),out owner);
            if(owner!=0)return false;
            if(File.ReadAllText(mode)!=raw||File.ReadAllText(proof)!=raw)return false;
            File.Delete(mode);File.Delete(proof);
            return true;
        }catch{return false;}
    }
#if NATIVE_FIELD_MIGRATION_TEST
    static bool MigrationHelperAllowed(string root,string source){
#if NATIVE_FIELD_IMPORT_ONLY
        if(!String.IsNullOrEmpty(Environment.GetEnvironmentVariable("HOJA_MIGRATION_TRANSACTION")))
            return MigrationTransactionGuard.Valid(root,source,null,"HOJA-Migration.exe");
#endif
        return Environment.GetEnvironmentVariable("GITHUB_ACTIONS")=="true";
    }
#endif
    [STAThread] static int Main(string[] args){
        bool importOnly=false,verifyPromoted=false;
#if NATIVE_FIELD_MIGRATION_TEST
        importOnly=args.Length==3&&args[0]=="--lab-launch-import"&&(args[2]=="chrome"||args[2]=="edge")&&MigrationHelperAllowed(Environment.GetEnvironmentVariable("HOJA_LAB_ROOT"),args[2]);
        verifyPromoted=args.Length==3&&args[0]=="--lab-launch-verify-promoted"&&(args[2]=="chrome"||args[2]=="edge")&&MigrationHelperAllowed(Environment.GetEnvironmentVariable("HOJA_LAB_ROOT"),args[2]);
#endif
#if NATIVE_FIELD_IMPORT_ONLY
        // Package-contained helper accepts only neutral exact import/readback.
        // The fixture-specific dashboard mutation path is never reachable.
        if(!importOnly&&!verifyPromoted)return 2;
#endif
        bool migrate=importOnly||verifyPromoted||(args.Length==3&&args[0]=="--lab-launch-migrate"&&(args[2]=="chrome"||args[2]=="edge"));
        bool update=args.Length==3&&args[0]=="--lab-launch-update"&&System.Text.RegularExpressions.Regex.IsMatch(args[2],"^[a-f0-9]{32}$");
        if((!migrate&&!update&&(args.Length!=2||(args[0]!="--lab-launch"&&args[0]!="--lab-launch-owned")))||(args[1]!="window"&&args[1]!="wallpaper"))return 2;
        string root=Environment.GetEnvironmentVariable("HOJA_LAB_ROOT"),local=Environment.GetEnvironmentVariable("LOCALAPPDATA");
        if(String.IsNullOrEmpty(root)||String.IsNullOrEmpty(local))return 2;
        root=Path.GetFullPath(root).TrimEnd(Path.DirectorySeparatorChar);
        if(!String.Equals(Path.GetFullPath(local),Path.Combine(root,"local"),StringComparison.OrdinalIgnoreCase)||!Path.GetFileName(root).StartsWith("hoja-webview-lab-",StringComparison.Ordinal))return 2;
        string runtime=Path.Combine(local,"TeacherToolsLocal");
        if(!File.Exists(Path.Combine(runtime,"dashboard.html")))return 2;
#if NATIVE_FIELD_PILOT
#if NATIVE_FIELD_MIGRATION_TEST
        if(!File.Exists(Path.Combine(root,"field-pilot.flag"))||!migrate||update||!MigrationHelperAllowed(root,args[2]))return 2;
#else
        if(!File.Exists(Path.Combine(root,"field-pilot.flag"))||args[0]!="--lab-launch"||migrate||update)return 2;
#endif
#if NATIVE_ONLINE_PILOT
         if(!File.Exists(Path.Combine(root,"field-online.flag")))return 2;
         // The native installer verifies the program inventory before launching.
         // The board must identify the actual verified release and match its server.
         try{
             string releasePath=Path.Combine(runtime,"release.json");
             if((File.GetAttributes(releasePath)&FileAttributes.ReparsePoint)!=0||new FileInfo(releasePath).Length>65536)return 2;
             var meta=new System.Web.Script.Serialization.JavaScriptSerializer().Deserialize<System.Collections.Generic.Dictionary<string,object>>(File.ReadAllText(releasePath));
             DisplayVersion=(string)meta["version"];Release=(string)meta["release"];
             if(!System.Text.RegularExpressions.Regex.IsMatch(DisplayVersion,@"\A[0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,4}\z")||
                !System.Text.RegularExpressions.Regex.IsMatch(Release,@"\A[0-9]{4}-[0-9]{2}-[0-9]{2}-V"+System.Text.RegularExpressions.Regex.Escape(DisplayVersion)+@"-STABLE-PILOT\z"))return 2;
         }catch{return 2;}
#endif
#endif
        FileStream guard;
        try{guard=new FileStream(Path.Combine(runtime,"native-launch.lock"),FileMode.OpenOrCreate,FileAccess.ReadWrite,FileShare.None);}catch(IOException){return 3;}
        using(guard){
            if(!RecoverStaleMode(runtime))return 4;
            try{SetProcessDpiAwarenessContext(new IntPtr(-4));}catch(EntryPointNotFoundException){}
            Application.EnableVisualStyles();Application.SetCompatibleTextRenderingDefault(false);
            using(var form=new NativeBoardLaunch(root,runtime,args[1],args[0]=="--lab-launch-owned"||update,migrate?args[2]:null,update?args[2]:null,importOnly,verifyPromoted)){
                try{Application.Run(form);}
                finally{
                    try{
#if NATIVE_FIELD_PILOT
                        form.WaitForBrowserShutdown();
#endif
                    }finally{form.StopOwnedServer();}
                }
                return form.exitCode;
            }
        }
    }
}
