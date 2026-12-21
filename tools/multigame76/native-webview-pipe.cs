using System;
using System.Collections.Generic;
using System.Diagnostics;
using System.Globalization;
using System.IO;
using System.Runtime.InteropServices;
using System.Text;
using System.Threading.Tasks;
using System.Web.Script.Serialization;
using Microsoft.Web.WebView2.Core;

// Candidate-only host adapter. Pairing must be invoked by native teacher UI,
// never by an arbitrary WebView message. No socket or credential in the DOM.
internal sealed class HojaNativePipe : IDisposable {
 readonly CoreWebView2 core; readonly Func<string,bool> boardDocument;
 readonly JavaScriptSerializer json=new JavaScriptSerializer{MaxJsonLength=131072,RecursionLimit=16};
 readonly string exe,profile; readonly Action<string> trace; readonly bool dualTrial; readonly Action<string> verifyTrial; Process child; bool busy,disposed; long seq,epoch;
 // Result review: the page can only request; a native Windows dialog (default No)
 // must approve within ReviewDialogMs. Test seam only: null means the native dialog.
 internal Func<bool> ReviewConfirmation; IntPtr job;
 internal const int ReviewDialogMs=30000,ChildReplyMs=42000,StopGraceMs=6000;
 public HojaNativePipe(CoreWebView2 c,Func<string,bool> allowed,string executable,string nativeProfile,Action<string> diagnostic=null,bool dualTrial=false,Action<string> verifyTrial=null) {
  this.dualTrial=dualTrial;this.verifyTrial=verifyTrial;if(dualTrial&&verifyTrial==null)throw new InvalidOperationException("dual trial verifier required");
  core=c;boardDocument=allowed;trace=diagnostic??(x=>{});exe=Path.GetFullPath(executable);profile=Path.GetFullPath(nativeProfile).TrimEnd(Path.DirectorySeparatorChar);
  if(profile.Contains("\"")||!File.Exists(exe))throw new InvalidOperationException("native candidate missing");
  core.NavigationStarting+=OnNavigation;core.WebMessageReceived+=OnMessage;
 }
 void OnNavigation(object sender,CoreWebView2NavigationStartingEventArgs e){epoch++;}
 bool Own(string source){return !disposed&&boardDocument(source)&&boardDocument(core.Source);}
 static bool Keys(Dictionary<string,object> d,params string[] keys){if(d==null||d.Count!=keys.Length)return false;foreach(string key in keys)if(!d.ContainsKey(key))return false;return true;}
 static bool Hex(object o,int n){string s=o as string;if(s==null||s.Length!=n)return false;foreach(char c in s)if(!((c>='0'&&c<='9')||(c>='a'&&c<='f')))return false;return true;}
 static bool Int(object o,int min,int max){return o is int&&(int)o>=min&&(int)o<=max;}
 // Same as Go validReviewResultID: 48 lowercase hex + "-1" (50 ASCII chars).
 internal static bool ReviewResultId(object o){string s=o as string;return s!=null&&s.Length==50&&s.EndsWith("-1",StringComparison.Ordinal)&&Hex(s.Substring(0,48),48);}
 // Go freezeRoomRoster: non-empty, trimmed, <=64 UTF-16 units, no Unicode C (Cc/Cf/Co/Cs).
 // Unassigned code points are refused too (the page already refuses \p{C}). Never weaker than Go.
 internal static bool LinkedName(object o){
  string n=o as string;if(String.IsNullOrWhiteSpace(n)||n.Length>64||n!=n.Trim())return false;
  for(int i=0;i<n.Length;i+=Char.IsSurrogatePair(n,i)?2:1){
   // Lone surrogates, and U+FFFD that a JSON decoder may substitute for one,
   // are refused explicitly (stricter than Go, which keeps U+FFFD).
   if(n[i]=='\uFFFD'||Char.IsSurrogate(n[i])&&!Char.IsSurrogatePair(n,i))return false;
   switch(CharUnicodeInfo.GetUnicodeCategory(n,i)){case UnicodeCategory.Control:case UnicodeCategory.Format:case UnicodeCategory.PrivateUse:case UnicodeCategory.Surrogate:case UnicodeCategory.OtherNotAssigned:return false;}}
  return true;
 }
 // Mirrors Go runLegacy open-linked + decodeRoomRoster: exact keys at every level,
 // classId [A-Za-z0-9_-]{1,64}, unique numbers 1..150, roster size == seats.
 // 22 = largest room the broker can still project as reviewable (safeState seats<=22).
 static bool LinkedRoster(Dictionary<string,object> a,string game,int maxSeats){
  if(!Keys(a,"game","seats","durationMs","roster")||!Object.Equals(a["game"],game)||!Int(a["seats"],2,maxSeats)||!Int(a["durationMs"],10000,300000))return false;
  if(game=="air-hockey"&&((int)a["seats"]%2!=0||(int)a["durationMs"]!=90000))return false;
  var r=a["roster"] as Dictionary<string,object>;if(!Keys(r,"classId","students"))return false;
  var cls=r["classId"] as string;if(String.IsNullOrEmpty(cls)||cls.Length>64)return false;foreach(char c in cls)if(!((c>='0'&&c<='9')||(c>='a'&&c<='z')||(c>='A'&&c<='Z')||c=='-'||c=='_'))return false;
  var rows=r["students"] as System.Collections.IList;if(rows==null||rows.Count!=(int)a["seats"])return false;
  var seen=new HashSet<int>();foreach(object row in rows){var v=row as Dictionary<string,object>;if(!Keys(v,"number","name")||!Int(v["number"],1,150)||!seen.Add((int)v["number"]))return false;if(!LinkedName(v["name"]))return false;}
  return true;
 }
 bool Allowed(string op,Dictionary<string,object> a){
  switch(op){
   case "identity":case "current":case "retry":case "recover":return Keys(a);
   case "minimal-refresh":return dualTrial&&Keys(a);
   case "minimal-action":return dualTrial&&Keys(a,"roomId","action")&&Hex(a["roomId"],48)&&(Object.Equals(a["action"],"setup")||Object.Equals(a["action"],"ready")||Object.Equals(a["action"],"start"));
   case "open-linked":return LinkedRoster(a,"puzzle-bubble",22)||(dualTrial&&LinkedRoster(a,"air-hockey",22));
#if NATIVE_EMBEDDED_BROKER
   case "open":return (((Keys(a,"seats","durationMs"))||(dualTrial&&Keys(a,"game","seats","durationMs")&&Object.Equals(a["game"],"puzzle-bubble")))&&Int(a["seats"],2,22)&&Int(a["durationMs"],10000,300000))||(dualTrial&&Keys(a,"game","seats","durationMs")&&Object.Equals(a["game"],"air-hockey")&&Int(a["seats"],2,22)&&(int)a["seats"]%2==0&&Int(a["durationMs"],90000,90000));
#else
   case "open":return (Keys(a,"seats","durationMs")&&Int(a["seats"],2,150)&&Int(a["durationMs"],10000,300000))||(Keys(a,"game","seats","durationMs")&&((Object.Equals(a["game"],"infinite-stairs")&&Int(a["seats"],2,30)&&Int(a["durationMs"],40000,40000))||(Object.Equals(a["game"],"fish-bread")&&(Int(a["seats"],2,2)||Int(a["seats"],4,4))&&Int(a["durationMs"],120000,120000))||(Object.Equals(a["game"],"dance")&&Int(a["seats"],2,2)&&Int(a["durationMs"],63000,63000))));
#endif
   case "setup":case "ready":case "start":case "cancel":return Keys(a,"roomId")&&Hex(a["roomId"],48);
   // Exactly the Go broker contract. The broker re-reads current and refuses unless the
   // same boot/room/result is reviewAvailable; Supabase (minimal) mode refuses in the broker.
   case "confirm-result-review":return Keys(a,"roomId","resultId","p5Boot")&&Hex(a["roomId"],48)&&ReviewResultId(a["resultId"])&&Hex(a["p5Boot"],48);
   case "invitation":return Keys(a,"roomId","p5Boot")&&Hex(a["roomId"],48)&&Hex(a["p5Boot"],48);
   default:return false;
  }
 }
 // Native teacher confirmation. Called only after Allowed(); never replays.
 // Approval counts only if given within ReviewDialogMs, on the same navigation
 // fence, for the same still-owned board document.
 internal bool ReviewApproved(long fence,Func<bool> owned){
  var clock=Stopwatch.StartNew();bool yes;
  Func<bool> ask=ReviewConfirmation;if(ask==null)ask=NativeReviewDialog;
  try{yes=ask();}catch(Exception){return false;}
  return yes&&clock.ElapsedMilliseconds<=ReviewDialogMs&&fence==epoch&&!disposed&&owned();
 }
 static bool NativeReviewDialog(){
  using(var f=new System.Windows.Forms.Form())
  using(var timer=new System.Windows.Forms.Timer()){
   f.Text="경기 결과 확인";f.FormBorderStyle=System.Windows.Forms.FormBorderStyle.FixedDialog;f.MinimizeBox=false;f.MaximizeBox=false;f.ShowInTaskbar=false;f.TopMost=true;f.StartPosition=System.Windows.Forms.FormStartPosition.CenterScreen;f.ClientSize=new System.Drawing.Size(480,200);
   var text=new System.Windows.Forms.Label();text.Text="화면에 표시된 최종 결과를 확인했습니까?\n확인 기록만 서버에 저장합니다. 학생 기록은 삭제하지 않습니다.\n결과를 확인한 뒤에 다음 경기를 개설할 수 있습니다.\n30초 안에 선택하지 않으면 취소됩니다.";text.SetBounds(16,14,448,120);
   var no=new System.Windows.Forms.Button();no.Text="아니요";no.DialogResult=System.Windows.Forms.DialogResult.No;no.SetBounds(330,148,134,36);no.TabIndex=0;
   var yes=new System.Windows.Forms.Button();yes.Text="예, 확인했습니다";yes.DialogResult=System.Windows.Forms.DialogResult.Yes;yes.SetBounds(170,148,150,36);yes.TabIndex=1;
   f.Controls.Add(text);f.Controls.Add(no);f.Controls.Add(yes);f.AcceptButton=no;f.CancelButton=no;f.ActiveControl=no;
   timer.Interval=ReviewDialogMs;timer.Tick+=(s,e)=>{timer.Stop();f.DialogResult=System.Windows.Forms.DialogResult.No;};
   timer.Start();
   return f.ShowDialog()==System.Windows.Forms.DialogResult.Yes;
  }
 }
 // The broker child is bound to a kill-on-close job object: if the launcher dies,
 // Windows terminates the broker instead of leaving it holding the profile lock.
 internal static class ChildJob {
  [StructLayout(LayoutKind.Sequential)] struct BasicLimit{public long PerProcessUserTimeLimit,PerJobUserTimeLimit;public uint LimitFlags;public UIntPtr MinimumWorkingSetSize,MaximumWorkingSetSize;public uint ActiveProcessLimit;public UIntPtr Affinity;public uint PriorityClass,SchedulingClass;}
  [StructLayout(LayoutKind.Sequential)] struct IoCounters{public ulong ReadOperationCount,WriteOperationCount,OtherOperationCount,ReadTransferCount,WriteTransferCount,OtherTransferCount;}
  [StructLayout(LayoutKind.Sequential)] struct ExtendedLimit{public BasicLimit Basic;public IoCounters Io;public UIntPtr ProcessMemoryLimit,JobMemoryLimit,PeakProcessMemoryUsed,PeakJobMemoryUsed;}
  const int JobObjectExtendedLimitInformation=9;const uint JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE=0x2000;
  [DllImport("kernel32.dll",CharSet=CharSet.Unicode,SetLastError=true)] static extern IntPtr CreateJobObject(IntPtr attributes,string name);
  [DllImport("kernel32.dll",SetLastError=true)] static extern bool SetInformationJobObject(IntPtr job,int infoClass,ref ExtendedLimit info,uint length);
  [DllImport("kernel32.dll",SetLastError=true)] static extern bool AssignProcessToJobObject(IntPtr job,IntPtr process);
  [DllImport("kernel32.dll",SetLastError=true)] static extern bool CloseHandle(IntPtr handle);
  internal static IntPtr Create(){
   IntPtr h=CreateJobObject(IntPtr.Zero,null);if(h==IntPtr.Zero)throw new InvalidOperationException("job unavailable");
   var info=new ExtendedLimit();info.Basic.LimitFlags=JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE;
   if(!SetInformationJobObject(h,JobObjectExtendedLimitInformation,ref info,(uint)Marshal.SizeOf(typeof(ExtendedLimit)))){CloseHandle(h);throw new InvalidOperationException("job limit unavailable");}
   return h;
  }
  internal static void Assign(IntPtr h,Process p){if(h==IntPtr.Zero||!AssignProcessToJobObject(h,p.Handle))throw new InvalidOperationException("job assignment unavailable");}
  internal static void Close(IntPtr h){if(h!=IntPtr.Zero)CloseHandle(h);}
 }
 void Start(){
  if(child!=null&&!child.HasExited)return;
  Stop();
#if NATIVE_EMBEDDED_BROKER
  if(dualTrial)verifyTrial(exe);else HojaEmbeddedBroker.Verify(exe);
#endif
  var pi=new ProcessStartInfo{FileName=exe,Arguments="--profile \""+profile+"\""+(dualTrial?" --dual-trial":""),UseShellExecute=false,CreateNoWindow=true,RedirectStandardInput=true,RedirectStandardOutput=true,RedirectStandardError=true,StandardOutputEncoding=new UTF8Encoding(false,true),StandardErrorEncoding=new UTF8Encoding(false,true)};
  child=Process.Start(pi);if(child==null)throw new InvalidOperationException("native unavailable");
  // Fail closed: a broker that cannot be bound to the job is not used.
  try{if(job==IntPtr.Zero)job=ChildJob.Create();ChildJob.Assign(job,child);}
  catch(Exception ex){trace("child job unavailable "+ex.GetType().Name);var p=child;child=null;try{if(!p.HasExited){p.Kill();p.WaitForExit(2000);}}catch{}finally{p.Dispose();}throw new InvalidOperationException("native unavailable");}
  child.ErrorDataReceived+=(s,e)=>{if(e.Data!=null){switch(e.Data){case "NATIVE_BOARD_UNAVAILABLE PROFILE_ARGUMENT":case "NATIVE_BOARD_UNAVAILABLE PROFILE_LOCK":case "NATIVE_BOARD_UNAVAILABLE PROFILE_OPEN":case "NATIVE_BOARD_UNAVAILABLE ADB_FOREIGN":case "NATIVE_BOARD_UNAVAILABLE ADB_NOT_APPROVED":case "NATIVE_BOARD_UNAVAILABLE USB_HOLD":case "NATIVE_BOARD_UNAVAILABLE PIPE_FRAME":trace(e.Data);break;default:if(UsbStageLine(e.Data))trace(e.Data);else trace("child stderr received");break;}}};child.BeginErrorReadLine();seq=0;trace("child started");
 }
 // Graceful stop: EOF on stdin lets the broker run its own cleanup (up to 3 s),
 // then wait StopGraceMs before the last-resort Kill.
 void Stop(){var p=child;child=null;if(p==null)return;try{try{p.StandardInput.Close();}catch{}if(!p.WaitForExit(StopGraceMs)){p.Kill();p.WaitForExit(2000);}}catch{}finally{p.Dispose();}}
 void CloseJob(){var h=job;job=IntPtr.Zero;ChildJob.Close(h);}
 async Task<Dictionary<string,object>> Send(string op,Dictionary<string,object> args){
  Start();long id=++seq;var p=child;
  try{
   // Explicit UTF-8 without BOM; console code page is not a pipe protocol.
   byte[] frame=new UTF8Encoding(false,true).GetBytes(json.Serialize(new{ id=id,op=op,args=args })+"\n");
   await p.StandardInput.BaseStream.WriteAsync(frame,0,frame.Length);await p.StandardInput.BaseStream.FlushAsync();trace("frame sent");
   var read=p.StandardOutput.ReadLineAsync();if(await Task.WhenAny(read,Task.Delay(ChildReplyMs))!=read)throw new TimeoutException();
   var raw=await read;trace(raw==null?"child EOF":"child reply received");if(raw==null||raw.Length>131072)throw new InvalidOperationException("invalid response");
   var d=json.DeserializeObject(raw) as Dictionary<string,object>;if(d==null||!d.ContainsKey("id")||Convert.ToInt64(d["id"])!=id||!d.ContainsKey("ok")||!(d["ok"] is bool))throw new InvalidOperationException("invalid response");return d;
  }catch(Exception e){trace("pipe error "+e.GetType().Name);Stop();throw;}
 }
 void Reply(long id,bool ok,object data){if(disposed)return;core.PostWebMessageAsJson(json.Serialize(new{kind="hoja-native-reply",id=id,ok=ok,data=data}));}
 async void OnMessage(object sender,CoreWebView2WebMessageReceivedEventArgs e){
  trace("web message received");if(!Own(e.Source)){trace("document denied");return;}long id=0;Dictionary<string,object> a;string op;
  try{
   string raw=e.TryGetWebMessageAsString();if(raw.Length>49152)return;
   var d=json.DeserializeObject(raw) as Dictionary<string,object>;
   if(!Keys(d,"kind","id","op","args")||!Object.Equals(d["kind"],"hoja-native-request")||!(d["id"] is int||d["id"] is long)){trace("invalid envelope");return;}
   id=Convert.ToInt64(d["id"]);if(id<1||id>9007199254740991L)return;
   op=d["op"] as string;a=d["args"] as Dictionary<string,object>;if(raw.Length>8192&&op!="open-linked")return;
  }catch(Exception ex){trace("web parse error "+ex.GetType().Name);return;}
  if(busy||held||!Allowed(op,a)){trace("operation denied");Reply(id,false,null);return;}
  busy=true;long fence=epoch;string source=e.Source;bool ok=false;object data=null;
  try{
   // The page alone can never confirm a result: native approval first, then exactly one frame.
   if(op=="confirm-result-review"&&!ReviewApproved(fence,()=>Own(source)))throw new InvalidOperationException("review cancelled or expired");
   var d=await Send(op,a);ok=(bool)d["ok"];if(ok)d.TryGetValue("data",out data);
  }
  catch(Exception ex){trace("operation error "+ex.GetType().Name);}
  finally{busy=false;}
  if(fence==epoch&&Own(source)){try{Reply(id,ok,data);trace(ok?"web reply success":"web reply rejected");}catch(Exception ex){trace("web reply error "+ex.GetType().Name);}}else trace("navigation fence denied reply");
 }
 // These methods are callable only by the native teacher UI, not the page.
 public async Task<object> PairRequest(string endpoint,string pin,string code){
  if(disposed||busy||dualTrial)throw new InvalidOperationException("native busy or pairing disabled");busy=true;
  try{var d=await Send("pair-request",new Dictionary<string,object>{{"endpoint",endpoint},{"pin",pin},{"code",code}});if(!(bool)d["ok"])throw new InvalidOperationException("pairing unavailable");return d["data"];}finally{busy=false;}
 }
 public async Task PairClaim(){
  if(disposed||busy||dualTrial)throw new InvalidOperationException("native busy or pairing disabled");busy=true;
  try{var d=await Send("pair-claim",new Dictionary<string,object>());if(!(bool)d["ok"])throw new InvalidOperationException("pairing unavailable");}finally{busy=false;}
  if(Own(core.Source))await core.ExecuteScriptAsync("window.dispatchEvent(new Event('hoja-native-paired'))");
 }
 // Dual trial only, native teacher UI only: right after the pairing dialog
 // committed a registration, start the paired broker at once (one identity
 // frame) and let the board page re-initialize over it, so the teacher does
 // not restart the board. Nothing is re-sent; page requests stay as before.
 // Fixed broker USB stage names only ("NATIVE_BOARD_USB usb-auth-ok"): lower-case
 // letters, digits and '-'; anything else is reduced to a generic line.
 static bool UsbStageLine(string s){
  const string p="NATIVE_BOARD_USB ";
  if(s==null||!s.StartsWith(p,StringComparison.Ordinal)||s.Length<=p.Length||s.Length>p.Length+40)return false;
  for(int i=p.Length;i<s.Length;i++){char c=s[i];if(!(c>='a'&&c<='z'||c>='0'&&c<='9'||c=='-'))return false;}
  return true;
 }
 public async Task<bool> ActivatePaired(){
  if(disposed||!dualTrial)throw new InvalidOperationException("dual trial only");
  bool ok=false;
  if(!busy){busy=true;try{var d=await Send("identity",new Dictionary<string,object>());ok=(bool)d["ok"];}catch(Exception ex){trace("activate error "+ex.GetType().Name);}finally{busy=false;}}
  if(!disposed&&Own(core.Source))await core.ExecuteScriptAsync("window.dispatchEvent(new Event(\"hoja-native-paired\"))");
  return ok;
 }
 // Dual trial, native teacher UI only ("이 PC 등록 정보 삭제"): stop the paired
 // broker (stdin EOF, it releases the profile lock) and refuse page requests
 // until Resume, so nothing restarts it while the registration files are
 // removed. Resume reloads the board page, which then starts unpaired.
 bool held;
 public bool HoldForUnregister(){
  if(disposed||!dualTrial)throw new InvalidOperationException("dual trial only");
  if(busy)return false;
  held=true;epoch++;Stop();trace("held for unregister");return true;
 }
 public async Task ResumeAfterUnregister(bool reload){
  held=false;if(disposed)return;trace("unregister hold released");
  if(reload&&Own(core.Source))await core.ExecuteScriptAsync("location.reload()");
 }
 public void Dispose(){if(disposed)return;disposed=true;epoch++;core.NavigationStarting-=OnNavigation;core.WebMessageReceived-=OnMessage;Stop();CloseJob();}
}
