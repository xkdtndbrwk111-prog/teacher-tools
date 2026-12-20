using System;
using System.Collections.Generic;
using System.Diagnostics;
using System.Drawing;
using System.IO;
using System.Linq;
using System.Management;
using System.Net.NetworkInformation;
using System.Security.Cryptography;
using System.Text;
using System.Text.RegularExpressions;
using System.Threading;
using System.Threading.Tasks;
using System.Web.Script.Serialization;
using System.Windows.Forms;

// P4 native dual pairing (R2), teacher UX revision 2026-12-18. NOT RELEASE.
// The teacher types only the 8-digit code shown on the phone and approves on
// the phone. Everything technical is automatic or in the admin diagnostics
// window (separate tray item):
//  - ADB: the approved adb.exe placed with the kit is started only after the
//    embedded broker confirms its digest is in the approved inventory; the
//    broker then adopts the running server and re-verifies owner, path,
//    digest and loopback listener itself (no trust-on-first-use).
//  - Server address and certificate pin: read by the broker from P5's own
//    certificate over the approved USB link (no LAN address is typed).
//  - Class: the board's own class setting (TeacherToolsLocal seating.json);
//    the fixed field class is only the trial fallback.
//  - Wireless fallback (cloud relay): issued automatically by the broker
//    right after the phone approval (2026-12-19). Nothing is placed, typed
//    or moved by anyone; if the internet is down the registration still
//    succeeds and the broker finishes the cloud setup in the background.
// Code, token, JWT, key and pin never reach WebView, the screen or a log.
internal static class HojaBoardSetup {
 internal const string FieldClassId="win-field-20261216a";
 internal const string FieldClassLabel="시험 학급";
 internal const string LogName="board-pair.log";
 internal const int AdbPort=5037;
 static readonly object logLock=new object();
 internal static string Hex(byte[] b){return BitConverter.ToString(b).Replace("-","").ToLowerInvariant();}
 internal static bool LowerHex(string v,int len){if(v==null||v.Length!=len)return false;foreach(char c in v)if(!((c>='0'&&c<='9')||(c>='a'&&c<='f')))return false;return true;}
 internal static void Plain(string path){if((File.GetAttributes(path)&FileAttributes.ReparsePoint)!=0)throw new IOException("linked path");}
 internal static bool ValidClassId(string v){if(v==null||v.Length<1||v.Length>64)return false;foreach(char c in v)if(!((c>='a'&&c<='z')||(c>='A'&&c<='Z')||(c>='0'&&c<='9')||c=='-'||c=='_'))return false;return true;}
 internal static bool ValidLabel(string v){
  if(v==null||v.Trim().Length==0||Encoding.UTF8.GetByteCount(v)>160)return false;
  for(int i=0;i<v.Length;i++){char c=v[i];if(c<0x20||c==0x7f||c=='�')return false;if(char.IsSurrogate(c)){if(!char.IsHighSurrogate(c)||i+1>=v.Length||!char.IsLowSurrogate(v[i+1]))return false;i++;}}
  return true;
 }
 internal static bool ValidCode(string v){if(v==null||v.Length!=8)return false;foreach(char c in v)if(c<'0'||c>'9')return false;return true;}
 internal static string Profile(string root){return Path.Combine(root,"dual-native-profile");}
 // Non-secret page flag (PO 2026-12-20): true only on a PC with a committed
 // phone registration; the board page puts phoneRegistered:true (a boolean,
 // nothing else) into backups so a restore elsewhere can show the replace
 // guidance once. Registered as a document-created script by the launcher.
 internal const string PhoneRegisteredScript="if(window===top&&location.origin==='http://127.0.0.1:17439'&&location.pathname==='/'&&!('__hojaPhoneRegistered' in window))Object.defineProperty(window,'__hojaPhoneRegistered',{value:true,writable:false,configurable:false});";
 internal static bool Paired(string root){string p=Profile(root);return File.Exists(Path.Combine(p,"board.dat"))&&File.Exists(Path.Combine(p,"dual.dat"));}
 // Fixed-shape, non-secret lines only. Anything that looks like a key, pin,
 // token or JWT is dropped here as a second guard.
 static readonly Regex secretLike=new Regex("[0-9a-fA-F]{32,}|eyJ[A-Za-z0-9_-]{8,}|sb_[a-z]+_|Bearer",RegexOptions.CultureInvariant);
 internal static bool LooksSecret(string line){return line!=null&&secretLike.IsMatch(line);}
 internal static void Log(string root,string line){
  if(line==null||LooksSecret(line))line="(redacted line)";
  lock(logLock){try{File.AppendAllText(Path.Combine(root,LogName),DateTime.Now.ToString("yyyy-MM-dd HH:mm:ss")+" "+line.Replace("\r"," ").Replace("\n"," ")+Environment.NewLine,new UTF8Encoding(false));}catch{}}
 }
 // Class from the board's own class setting; the field class is the trial fallback.
 internal static void ReadClass(string root,out string id,out string label,out bool fromBoard){
  id=FieldClassId;label=FieldClassLabel;fromBoard=false;
  try{
   string f=Path.Combine(root,"local","TeacherToolsLocal","seating.json");
   if(!File.Exists(f))return;Plain(f);if(new FileInfo(f).Length>4*1024*1024)return;
   var d=new JavaScriptSerializer{MaxJsonLength=4*1024*1024,RecursionLimit=16}.DeserializeObject(File.ReadAllText(f,new UTF8Encoding(false,true))) as Dictionary<string,object>;
   if(d==null)return;object c,n;
   if(!d.TryGetValue("classId",out c)||!ValidClassId(c as string))return;
   string name=d.TryGetValue("className",out n)&&ValidLabel(n as string)&&(n as string).Trim().Length<=40?(n as string).Trim():(string)c;
   id=(string)c;label=name;fromBoard=true;
  }catch{id=FieldClassId;label=FieldClassLabel;fromBoard=false;}
 }
 // The approved adb.exe placed with the kit (fixed locations only).
 internal static IEnumerable<string> KitAdbCandidates(string root){
  var dirs=new List<string>();string kit=Environment.GetEnvironmentVariable("HOJA_KIT_DIR");
  if(!String.IsNullOrEmpty(kit)&&Path.IsPathRooted(kit)){dirs.Add(Path.Combine(kit,"platform-tools"));dirs.Add(kit);}
  dirs.Add(Path.Combine(root,"platform-tools"));
  foreach(var d in dirs){string f=Path.Combine(d,"adb.exe");if(File.Exists(f))yield return Path.GetFullPath(f);}
 }
 internal static string FileSha256(string path){Plain(path);using(var f=File.OpenRead(path))using(var h=SHA256.Create())return Hex(h.ComputeHash(f));}
 internal static bool AdbListening(){
  try{foreach(var ep in IPGlobalProperties.GetIPGlobalProperties().GetActiveTcpListeners())if(ep.Port==AdbPort)return true;}catch{}
  return false;
 }
 internal sealed class BrokerRun{public int Exit=-1;public List<string> Out=new List<string>();public string Err="";}
 // Runs the embedded, digest-verified broker in a kill-on-close job.
 internal static async Task<BrokerRun> RunBroker(string exe,string args,byte[] input,int timeoutMs,Action<string> onLine){
  var r=new BrokerRun();IntPtr job=IntPtr.Zero;Process p=null;
  try{
   var pi=new ProcessStartInfo{FileName=exe,Arguments=args,UseShellExecute=false,CreateNoWindow=true,RedirectStandardInput=true,RedirectStandardOutput=true,RedirectStandardError=true,StandardOutputEncoding=new UTF8Encoding(false,true),StandardErrorEncoding=new UTF8Encoding(false,true)};
   p=Process.Start(pi);if(p==null)throw new InvalidOperationException();
   job=HojaNativePipe.ChildJob.Create();HojaNativePipe.ChildJob.Assign(job,p);
   if(input!=null){await p.StandardInput.BaseStream.WriteAsync(input,0,input.Length);await p.StandardInput.BaseStream.FlushAsync();}
   p.StandardInput.Close();
   var err=p.StandardError.ReadToEndAsync();
   var sw=Stopwatch.StartNew();
   while(true){
    var read=p.StandardOutput.ReadLineAsync();
    var left=timeoutMs-(int)sw.ElapsedMilliseconds;if(left<=0)throw new TimeoutException();
    if(await Task.WhenAny(read,Task.Delay(left))!=read)throw new TimeoutException();
    string line=await read;if(line==null)break;
    r.Out.Add(line);if(onLine!=null)onLine(line);
   }
   if(!await Task.Run(()=>p.WaitForExit(10000)))throw new TimeoutException();
   r.Err=(await err).Trim();r.Exit=p.ExitCode;
  }finally{
   if(p!=null){try{if(!p.HasExited){p.Kill();p.WaitForExit(2000);}}catch{}p.Dispose();}
   HojaNativePipe.ChildJob.Close(job);
  }
  return r;
 }
 // "NATIVE_BOARD_UNAVAILABLE <STAGE>" with a fixed-shape stage name only.
 internal static string StageOf(string err){
  const string prefix="NATIVE_BOARD_UNAVAILABLE ";
  if(err==null||!err.StartsWith(prefix,StringComparison.Ordinal))return null;
  string s=err.Substring(prefix.Length).Trim();
  return Regex.IsMatch(s,"^[A-Z0-9_]{1,40}$")?s:null;
 }
 // Starts the kit's approved ADB server when none is running. Returns null
 // when a server is listening (the broker still verifies it), else a stage.
 internal static async Task<string> EnsureAdbServer(string root,Func<string> broker){
  if(AdbListening())return null;
  string adb=KitAdbCandidates(root).FirstOrDefault();
  if(adb==null){Log(root,"adb: no server listening and no kit adb.exe found");return "PAIR_ADB_STOPPED";}
  string digest;try{digest=FileSha256(adb);}catch{Log(root,"adb: kit adb.exe unreadable");return "PAIR_ADB_STOPPED";}
  var check=await RunBroker(broker(),"--adb-approved",Encoding.ASCII.GetBytes(digest+"\n"),15000,null);
  if(check.Exit!=0||!check.Out.Contains("ADB_APPROVED")){Log(root,"adb: kit adb.exe digest not in approved inventory");return "PAIR_ADB_NOT_APPROVED";}
  // Re-hash right before starting; the broker re-verifies the running owner.
  if(FileSha256(adb)!=digest)return "PAIR_ADB_NOT_APPROVED";
  Log(root,"adb: starting approved kit ADB server");
  using(var p=Process.Start(new ProcessStartInfo{FileName=adb,Arguments="start-server",UseShellExecute=false,CreateNoWindow=true,WorkingDirectory=Path.GetDirectoryName(adb)})){
   if(p==null)return "PAIR_ADB_STOPPED";
   if(!await Task.Run(()=>p.WaitForExit(30000))){Log(root,"adb: start-server did not finish");return "PAIR_ADB_STOPPED";}
  }
  for(int i=0;i<50&&!AdbListening();i++)await Task.Delay(200);
  if(!AdbListening()){Log(root,"adb: server not listening after start");return "PAIR_ADB_STOPPED";}
  return null;
 }
 // Board start (paired dual trial): bring up the approved kit ADB server in
 // the background so a restart needs only USB + the phone's classroom server.
 internal static void EnsureAdbServerInBackground(string root,string brokerExe){
  Task.Run(async()=>{try{string s=await EnsureAdbServer(root,()=>brokerExe);if(s!=null)Log(root,"board start: adb stage="+s);}catch(Exception ex){Log(root,"board start: adb "+ex.GetType().Name);}});
 }
 // Teacher messages: actions only. No address, certificate, ADB, JWT words.
 internal static string Message(string stage){
  switch(stage){
   case "PAIR_INPUT":return "코드는 숫자 8자리입니다. 휴대폰에 보이는 코드를 다시 입력해 주세요.";
   case "PAIR_CODE_REJECTED":return "코드가 틀렸거나 만료되었습니다. 휴대폰에서 새 코드를 받아 다시 입력해 주세요.";
   case "PAIR_APPROVAL_TIMEOUT":case "TIMEOUT":return "휴대폰에서 120초 안에 승인되지 않았습니다. 휴대폰에서 새 코드를 받아 다시 시도해 주세요. 이전 보드를 바꾸는 중이면 휴대폰에서 '기존 호자보드 교체'를 먼저 눌러 주세요.";
   case "PAIR_USB_DEVICE":return "휴대폰을 USB로 연결하고, 휴대폰에 뜬 'USB 디버깅 허용'을 눌러 주세요. 휴대폰은 한 대만 연결해 주세요.";
   case "PAIR_USB_LOST":return "등록 중에 휴대폰 연결이 끊겼습니다. USB 케이블을 확인하고 휴대폰에서 새 코드를 받아 다시 시도해 주세요.";
   case "PAIR_P5_UNREACHABLE":return "휴대폰에서 교실 서버가 켜져 있지 않습니다. 휴대폰 앱에서 '교실 서버 시작'을 누른 뒤 다시 시도해 주세요.";
   case "PAIR_ADB_STOPPED":return "휴대폰 연결 준비가 되지 않았습니다. 휴대폰을 USB로 연결한 뒤 다시 시도해 주세요. 계속되면 관리자에게 문의해 주세요.";
   case "PAIR_ADB_NOT_APPROVED":case "PAIR_ADB_FOREIGN":return "이 컴퓨터의 휴대폰 연결 프로그램이 승인된 것이 아니어서 멈췄습니다. 관리자에게 문의해 주세요.";
   case "PAIR_CLASS_MISMATCH":return "휴대폰에서 고른 학급이 이 보드의 학급과 다릅니다. 휴대폰에서 같은 학급으로 새 코드를 받아 주세요.";
   case "PAIR_ALREADY_PAIRED":return "이 보드는 이미 등록되어 있습니다. 호자보드를 다시 시작하면 휴대폰과 연결됩니다.";
   case "PAIR_SAVE":return "등록 정보를 이 컴퓨터에 저장하지 못했습니다. 다시 시도하고, 계속되면 관리자에게 문의해 주세요.";
   case "PROFILE_LOCK":return "호자보드가 등록 정보를 사용 중입니다. 잠시 뒤 다시 시도해 주세요.";
   case "PAIR_REJECTED":return "휴대폰에서 등록을 거절했습니다. 다시 등록하려면 '등록'을 눌러 주세요.";
   case "PAIR_EXPIRED":return "등록 요청 시간이 지났습니다. 휴대폰 앱이 켜져 있는지 확인하고 '등록'을 다시 눌러 주세요.";
   // Paired board start (field 2026-12-20): the phone connection is held by
   // a program the board cannot verify; never stopped by the board.
   case "ADB_FOREIGN":return "다른 프로그램이 휴대폰 연결을 쓰고 있습니다. 그 프로그램을 닫고 호자보드를 다시 시작해 주세요.";
   case "USB_HOLD":return "휴대폰 연결을 확인하지 못했습니다. 휴대폰을 USB로 다시 연결하고 호자보드를 다시 시작해 주세요.";
   case "ADB_NOT_APPROVED":return "휴대폰 연결 프로그램이 호자보드에서 확인되지 않은 버전입니다. 그 프로그램을 닫고 호자보드를 다시 시작해 주세요. 계속되면 관리자에게 문의해 주세요.";
   case "PAIR_PHONE_CHECK":return "휴대폰 앱을 확인해 주세요. 휴대폰 앱을 최신으로 설치하고 '교실 서버 시작'을 누른 채로 '등록'을 다시 눌러 주세요.";
   case "PAIR_PHONE_BUSY":return "휴대폰에서 다른 등록이 진행 중입니다. 휴대폰 앱의 등록 화면을 닫고 잠시 뒤 '등록'을 다시 눌러 주세요.";
   case "PAIR_PHONE_UPDATE":return "휴대폰 앱이 이 등록 방식을 아직 지원하지 않습니다. 휴대폰 앱을 최신 버전으로 업데이트해 주세요.";
   default:return "등록하지 못했습니다. 휴대폰에서 새 코드를 받아 다시 시도해 주세요. 계속되면 관리자에게 문의해 주세요.";
  }
 }
 // USB registration (PO 2026-12-20, no code typed): code-specific texts get
 // a USB wording; everything else is the shared message above.
 internal static string UsbMessage(string stage){
  switch(stage){
   case "PAIR_APPROVAL_TIMEOUT":case "TIMEOUT":return "휴대폰에서 2분 안에 승인되지 않았습니다. 휴대폰 앱 화면을 켠 채로 '등록'을 다시 눌러 주세요.";
   case "PAIR_USB_LOST":return "등록 중에 휴대폰 연결이 끊겼습니다. USB 케이블을 확인하고 '등록'을 다시 눌러 주세요.";
   case "PAIR_CLASS_MISMATCH":return "휴대폰에서 고른 학급이 이 보드의 학급과 다릅니다. 휴대폰 앱에서 같은 학급을 고른 뒤 '등록'을 다시 눌러 주세요.";
   case "PAIR_INPUT":case "PAIR_CODE_REJECTED":case "PAIR_FAILED":case null:return "등록하지 못했습니다. '등록'을 다시 눌러 주세요. 계속되면 관리자에게 문의해 주세요.";
  }
  string m=Message(stage);
  return m==Message("PAIR_FAILED")?UsbMessage("PAIR_FAILED"):m;
 }
 // The one board-page message the launcher accepts besides the pipe frames.
 internal const string BoardRegisterMessage="{\"kind\":\"hoja-board-register\"}";
 internal const string UsbGuideText="1. 휴대폰을 USB로 연결하고 휴대폰 앱에서 '교실 서버 시작'을 누르세요.\r\n2. 아래 '등록'을 누르고, 휴대폰에 요청이 뜨면 '승인'을 눌러 주세요.";
 internal const string UsbReadyText="'등록'을 누르면 휴대폰에 등록 요청이 갑니다.";
 internal const string UsbRequestedText="휴대폰에서 호자 앱을 열어 '승인'을 눌러 주세요(2분 이내).\r\n\r\n휴대폰에 보이는 확인 코드가 아래와 같은지 확인해 주세요.\r\n확인 코드:  ";
 internal const string ReplaceGuideUsbText="아래 '등록'을 누르면 휴대폰에 교체 확인이 뜹니다. 휴대폰에서 승인하면 이전 보드 대신 이 PC가 등록됩니다.";
 // Phone approval (P5 35ddccb1 / Android cc16b10): the teacher types the last
 // 8 hex characters of this board's ID on the phone. Shown as "abcd 1234";
 // the phone accepts case, space and hyphen variants.
 // Auto connection setting (PO 2026-12-18): one line after registration.
 internal static string AutoSetupLine(string result){return result=="ok"?"자동 연결 설정 완료":"자동 연결 설정 실패 · 관리자에게 문의해 주세요";}
 // Wireless fallback setup (2026-12-19): one plain line; "pending" needs no
 // action (the board retries by itself in the background).
 // Registration just committed in this dialog (field 2026-12-19): plain
 // success; the paired board is started at once (no restart wording). The
 // "already registered" text is only for a registration that existed before.
 internal const string PairDoneText="등록 완료 · 휴대폰과 연결되었습니다.";
 internal const string PairDoneWaitingText="등록 완료 · 휴대폰이 USB로 연결되면 바로 이어집니다.";
 internal const string PairDoneStartingText="등록 완료 · 휴대폰과 연결하는 중입니다…";
 internal static string CloudLine(string result){return result=="ok"?"무선 예비 연결 준비 완료":"무선 예비 연결은 인터넷이 연결되면 자동으로 준비됩니다";}
 // Board replacement (A11-P01/A11-P02 on the phone): plain confirmation on
 // this PC. The phone performs the replacement and issues the new code.
 internal const string ReplaceConfirmText="이 학급에 연결된 이전 호자보드를 이 PC로 바꿉니다. 진행 중인 경기가 없을 때만 가능합니다.";
 internal const string ReplaceGuideText="휴대폰 앱에서 '기존 호자보드 교체'를 누르고 새 코드를 받아 아래에 입력한 뒤 '등록 시작'을 누르세요.";
 internal static bool ConfirmReplace(IWin32Window owner){
  using(var f=new Form()){
   f.Text="호자보드 · 이전 보드 교체";f.StartPosition=FormStartPosition.CenterParent;f.FormBorderStyle=FormBorderStyle.FixedDialog;
   f.MaximizeBox=false;f.MinimizeBox=false;f.ClientSize=new Size(460,170);f.Font=new Font("맑은 고딕",11);
   var t=new Label{Text=ReplaceConfirmText,AutoSize=false,Dock=DockStyle.Fill,Padding=new Padding(16)};
   var bar=new FlowLayoutPanel{Dock=DockStyle.Bottom,AutoSize=true,FlowDirection=FlowDirection.RightToLeft,Padding=new Padding(8)};
   var no=new Button{Text="취소",AutoSize=true,DialogResult=DialogResult.Cancel};var yes=new Button{Text="계속",AutoSize=true,DialogResult=DialogResult.OK};
   bar.Controls.AddRange(new Control[]{no,yes});f.Controls.Add(t);f.Controls.Add(bar);f.AcceptButton=yes;f.CancelButton=no;
   return f.ShowDialog(owner)==DialogResult.OK;
  }
 }
 // "이 PC 등록 정보 삭제" (PO 2026-12-20): local only. No message to the phone
 // or P5 (no such protocol); the teacher registers again with a new code.
 // Never touches student/class data, the kit, or %USERPROFILE%\.android.
 internal const string UnregisterConfirmText="이 PC에 저장된 휴대폰 연결 등록 정보를 지웁니다.\r\n\r\n지운 뒤에는 휴대폰 앱에서 '기존 호자보드 교체'로 새 코드를 받아 이 PC를 다시 등록해야 휴대폰과 연결됩니다.\r\n\r\n학생 명단·학급 자료와 설정은 지우지 않습니다.";
 internal const string UnregisterDoneText="이 PC의 휴대폰 연결 등록 정보를 지웠습니다. 다시 연결하려면 화면 아래 '멀티게임' 버튼에서 '등록'을 눌러 주세요.";
 internal const string UnregisterNoneText="이 PC에는 지울 휴대폰 연결 등록 정보가 없습니다.";
 internal const string UnregisterFailText="등록 정보를 모두 지우지 못했습니다. 호자보드를 다시 시작한 뒤 다시 시도하고, 계속되면 관리자에게 문의해 주세요.";
 // Registration and credential records written by the broker in the profile.
 // transport-tuning.json (settings) and the lock file stay.
 internal static readonly string[] RegistrationFiles={"dual.dat","board.dat","relay.dat","usb.dat","intent.dat","transition.dat","forward.dat","p5-session.json"};
 static readonly Regex rebindArchive=new Regex("^intent-rebind-[0-9a-f]{1,64}\\.dat$",RegexOptions.CultureInvariant);
 internal static List<string> RegistrationPaths(string root){
  var list=new List<string>();string p=Profile(root);
  if(!Directory.Exists(p))return list;Plain(p);
  foreach(var n in RegistrationFiles){string f=Path.Combine(p,n);if(File.Exists(f))list.Add(f);}
  foreach(var f in Directory.GetFiles(p,"intent-rebind-*.dat",SearchOption.TopDirectoryOnly))if(rebindArchive.IsMatch(Path.GetFileName(f)))list.Add(f);
  return list;
 }
 // Deletes only the files above, while holding the broker's profile lock so
 // no broker can start meanwhile. null = done; "NONE", "PROFILE_LOCK" or
 // "UNREGISTER_FAILED" otherwise (an unchanged or partly cleared profile).
 internal static string DeleteRegistration(string root){
  string p=Profile(root);
  if(!Directory.Exists(p))return "NONE";
  try{Plain(p);}catch{return "UNREGISTER_FAILED";}
  FileStream lk;
  try{lk=new FileStream(Path.Combine(p,"native-owner.lock"),FileMode.OpenOrCreate,FileAccess.ReadWrite,FileShare.None);}
  catch(IOException){return "PROFILE_LOCK";}catch(UnauthorizedAccessException){return "UNREGISTER_FAILED";}
  using(lk){
   List<string> files;try{files=RegistrationPaths(root);}catch{return "UNREGISTER_FAILED";}
   if(files.Count==0)return "NONE";
   foreach(var f in files){
    try{
     if(!String.Equals(Path.GetDirectoryName(Path.GetFullPath(f)),Path.GetFullPath(p).TrimEnd('\\'),StringComparison.OrdinalIgnoreCase))return "UNREGISTER_FAILED";
     Plain(f);File.Delete(f);if(File.Exists(f))return "UNREGISTER_FAILED";
    }catch{return "UNREGISTER_FAILED";}
   }
  }
  return Paired(root)?"UNREGISTER_FAILED":null;
 }
 internal static bool ConfirmUnregister(IWin32Window owner){
  using(var f=new Form()){
   f.Text="호자보드 · 이 PC 등록 정보 삭제";f.StartPosition=FormStartPosition.CenterParent;f.FormBorderStyle=FormBorderStyle.FixedDialog;
   f.MaximizeBox=false;f.MinimizeBox=false;f.ClientSize=new Size(500,230);f.Font=new Font("맑은 고딕",11);
   var t=new Label{Text=UnregisterConfirmText,AutoSize=false,Dock=DockStyle.Fill,Padding=new Padding(16)};
   var bar=new FlowLayoutPanel{Dock=DockStyle.Bottom,AutoSize=true,FlowDirection=FlowDirection.RightToLeft,Padding=new Padding(8)};
   var no=new Button{Text="취소",AutoSize=true,DialogResult=DialogResult.Cancel};var yes=new Button{Text="삭제",AutoSize=true,DialogResult=DialogResult.OK};
   bar.Controls.AddRange(new Control[]{no,yes});f.Controls.Add(t);f.Controls.Add(bar);f.AcceptButton=no;f.CancelButton=no;
   return f.ShowDialog(owner)==DialogResult.OK;
  }
 }
 internal static string ConfirmCode(string id){string t=id.Substring(id.Length-8);return t.Substring(0,4)+" "+t.Substring(4);}
}

internal sealed class HojaDualNativePairDialog : Form {
 const int PairTimeoutMs=180000;
 readonly string root,profile;readonly Func<string> broker;
 readonly TextBox code=new TextBox();
 readonly Label guide=new Label(),status=new Label();
 readonly Button start=new Button(),replace=new Button(),close=new Button();
 bool busy;
 // USB registration is the teacher path (no code); code entry only from
 // admin diagnostics. AutoStart: opened from the board's '등록' button.
 readonly bool codeEntry;
 public bool AutoStart;
 // Set by the launcher: start the paired broker right after the commit
 // (true = the board answered with its identity). BoardStarted reports it ran.
 public Func<Task<bool>> AfterCommit;
 public bool BoardStarted{get;private set;}
 public HojaDualNativePairDialog(string trialRoot,Func<string> materializeBroker,bool codeEntryMode=false){
  root=Path.GetFullPath(trialRoot);profile=HojaBoardSetup.Profile(root);broker=materializeBroker;codeEntry=codeEntryMode;
  Text="호자보드 · 휴대폰 연결 등록";StartPosition=FormStartPosition.CenterParent;
  FormBorderStyle=FormBorderStyle.FixedDialog;MaximizeBox=false;MinimizeBox=false;
  ClientSize=new Size(560,360);Font=new Font("맑은 고딕",11);
  var l=new TableLayoutPanel{Dock=DockStyle.Fill,Padding=new Padding(18),ColumnCount=1,RowCount=4};
  Controls.Add(l);
  guide.AutoSize=false;guide.Dock=DockStyle.Fill;
  guide.Text="1. 휴대폰을 USB로 연결하고 휴대폰 앱에서 '교실 서버 시작'을 누르세요.\r\n2. 휴대폰 앱의 '보드 연결 코드'에 나온 숫자 8자리를 아래에 입력하세요.";
  code.MaxLength=8;code.Font=new Font("맑은 고딕",20);code.TextAlign=HorizontalAlignment.Center;code.Dock=DockStyle.Fill;
  code.KeyPress+=(s,e)=>{if(!char.IsControl(e.KeyChar)&&(e.KeyChar<'0'||e.KeyChar>'9'))e.Handled=true;};
  code.KeyDown+=async(s,e)=>{if(e.KeyCode==Keys.Enter&&start.Enabled){e.SuppressKeyPress=true;await Pair();}};
  status.AutoSize=false;status.Dock=DockStyle.Fill;status.Text="";
  start.Text="등록 시작";start.AutoSize=true;replace.Text="이전 보드 교체";replace.AutoSize=true;close.Text="닫기";close.AutoSize=true;
  var buttons=new FlowLayoutPanel{Dock=DockStyle.Fill,AutoSize=true};buttons.Controls.AddRange(new Control[]{start,replace,close});
  l.Controls.Add(guide,0,0);l.Controls.Add(code,0,1);l.Controls.Add(status,0,2);l.Controls.Add(buttons,0,3);
  l.RowStyles.Add(new RowStyle(SizeType.Absolute,64));l.RowStyles.Add(new RowStyle(SizeType.Absolute,52));l.RowStyles.Add(new RowStyle(SizeType.Percent,100));l.RowStyles.Add(new RowStyle(SizeType.Absolute,48));
  start.Click+=async(s,e)=>await Pair();replace.Click+=(s,e)=>Replace();close.Click+=(s,e)=>Close();
  FormClosing+=(s,e)=>{if(busy)e.Cancel=true;};FormClosed+=(s,e)=>code.Clear();
  if(!codeEntry){guide.Text=HojaBoardSetup.UsbGuideText;code.Visible=false;start.Text="등록";l.RowStyles[1].Height=8;}
  else Text="호자보드 · 코드로 등록 (관리자)";
  Shown+=async(s,e)=>{if(AutoStart&&start.Enabled&&!HojaBoardSetup.Paired(root))await Pair();};
  ShowState(null);
 }
 // One state at a time: fresh (code entry) or done. No phone import step:
 // the phone receives everything over the USB link during registration.
 void ShowState(string message){
  bool paired=HojaBoardSetup.Paired(root);
  replace.Visible=!paired;
  code.Enabled=start.Enabled=!busy&&!paired;
  // Field 2026-12-20: once registered, the step-by-step guide is gone; only
  // the result ("등록 완료 · …") remains.
  guide.Visible=!paired;
  if(message!=null){status.Text=message;return;}
  if(paired)status.Text=HojaBoardSetup.Message("PAIR_ALREADY_PAIRED");
  else status.Text=codeEntry?"코드를 입력하고 '등록 시작'을 누르세요. 휴대폰에 승인 요청이 뜨면 승인을 눌러 주세요.":HojaBoardSetup.UsbReadyText;
 }
 void Busy(bool v){busy=v;start.Enabled=code.Enabled=!v;close.Enabled=replace.Enabled=!v;}
 void Replace(){
  if(busy||!HojaBoardSetup.ConfirmReplace(this))return;
  HojaBoardSetup.Log(root,"pair: replace confirmed on PC");
  ShowState(codeEntry?HojaBoardSetup.ReplaceGuideText:HojaBoardSetup.ReplaceGuideUsbText);if(codeEntry)code.Focus();
 }
 void Fail(string stage){HojaBoardSetup.Log(root,"pair: stage="+(stage??"PAIR_FAILED"));ShowState(codeEntry?HojaBoardSetup.Message(stage):HojaBoardSetup.UsbMessage(stage));}
 async Task Pair(){
  if(busy)return;
  // Empty code = USB request: the broker asks the phone over the approved link.
  string c=codeEntry?code.Text.Trim():"";
  if(codeEntry&&!HojaBoardSetup.ValidCode(c)){ShowState(HojaBoardSetup.Message("PAIR_INPUT"));return;}
  foreach(var n in new[]{"board.dat","dual.dat","usb.dat","intent.dat","transition.dat","forward.dat","p5-session.json"})if(File.Exists(Path.Combine(profile,n))){Fail("PAIR_ALREADY_PAIRED");return;}
  string cls,label;bool fromBoard;HojaBoardSetup.ReadClass(root,out cls,out label,out fromBoard);
  var idBytes=new byte[24];using(var r=RandomNumberGenerator.Create())r.GetBytes(idBytes);string id=HojaBoardSetup.Hex(idBytes);
  Busy(true);status.Text="휴대폰 연결을 확인하는 중입니다…";
  HojaBoardSetup.Log(root,"pair: start mode="+(codeEntry?"code":"usb")+" class="+(fromBoard?"board-setting":"field-fallback"));
  byte[] frame=null;bool committed=false;string stage=null,autoSetup=null,cloud=null;
  try{
   string exe=broker();
   stage=await HojaBoardSetup.EnsureAdbServer(root,()=>exe);
   if(stage==null){
    // Endpoint, pin, ADB path/digest and USB serial are resolved and verified by the broker.
    var input=new Dictionary<string,object>{{"endpoint",""},{"pin",""},{"boardId",id},{"classId",cls},{"classLabel",label},{"code",c},
     {"adb",new Dictionary<string,object>{{"adbPort",HojaBoardSetup.AdbPort},{"adbPath",""},{"adbPin",""},{"serial",""}}}};
    frame=new UTF8Encoding(false,true).GetBytes(new JavaScriptSerializer().Serialize(input));input=null;code.Clear();
    Directory.CreateDirectory(profile);HojaBoardSetup.Plain(profile);
    var run=await HojaBoardSetup.RunBroker(exe,"--dual-native-pair --profile \""+profile+"\"",frame,PairTimeoutMs,line=>{
     if(line.StartsWith("DUAL_NATIVE_PAIR_REQUESTED boardId=",StringComparison.Ordinal)&&line.Length>=83&&line.Substring(35,48)==id){
      BeginInvoke((Action)(()=>status.Text=(codeEntry?"휴대폰에 연결 요청이 떴습니다. 휴대폰에 아래 확인 코드를 입력하고 '승인'을 눌러 주세요(2분 이내).\r\n\r\n확인 코드:  ":HojaBoardSetup.UsbRequestedText)+HojaBoardSetup.ConfirmCode(id)));
      HojaBoardSetup.Log(root,"pair: requested, waiting for phone approval");
     }else if(line=="DUAL_NATIVE_PAIR_COMMITTED classId="+cls)committed=true;
     else if(line=="DUAL_NATIVE_PAIR_AUTOSETUP ok")autoSetup="ok";
     else if(line=="DUAL_NATIVE_PAIR_AUTOSETUP failed")autoSetup="failed";
     else if(line=="DUAL_NATIVE_PAIR_CLOUD ok")cloud="ok";
     else if(line=="DUAL_NATIVE_PAIR_CLOUD pending")cloud="pending";
    });
    stage=HojaBoardSetup.StageOf(run.Err);
    committed=committed&&run.Exit==0&&HojaBoardSetup.Paired(root);
    if(!committed&&stage==null)stage="PAIR_FAILED";
   }
  }catch(Exception ex){stage=ex is TimeoutException?"TIMEOUT":"PAIR_FAILED";}
  finally{if(frame!=null)Array.Clear(frame,0,frame.Length);code.Clear();Busy(false);}
  if(committed){
   HojaBoardSetup.Log(root,"pair: committed autosetup="+(autoSetup??"none")+" cloud="+(cloud??"none"));
   string extra=(autoSetup!=null?"\r\n"+HojaBoardSetup.AutoSetupLine(autoSetup):"")+"\r\n"+HojaBoardSetup.CloudLine(cloud??"pending");
   ShowState(HojaBoardSetup.PairDoneStartingText+extra);
   bool ok=false;
   if(AfterCommit!=null){
    BoardStarted=true;
    try{ok=await AfterCommit();}catch(Exception ex){HojaBoardSetup.Log(root,"pair: activate error "+ex.GetType().Name);}
   }
   if(!IsDisposed)ShowState((ok?HojaBoardSetup.PairDoneText:HojaBoardSetup.PairDoneWaitingText)+extra);
  }
  else Fail(stage);
 }
}

// Admin diagnostics (separate tray item). Read-only technical fields and
// recent non-secret logs; no token, key, JWT, session or code is displayed.
internal sealed class HojaBoardDiagnosticsDialog : Form {
 readonly string root;readonly Func<string> broker;
 readonly TextBox text=new TextBox();
 // Set by the launcher: the code-entry registration (fallback, admin only).
 public Action OpenCodeEntry;
 public HojaBoardDiagnosticsDialog(string trialRoot,Func<string> materializeBroker){
  root=Path.GetFullPath(trialRoot);broker=materializeBroker;
  Text="호자보드 · 관리자 진단 (읽기 전용)";StartPosition=FormStartPosition.CenterParent;
  ClientSize=new Size(820,560);Font=new Font("Consolas",9.5f);
  text.Multiline=true;text.ReadOnly=true;text.ScrollBars=ScrollBars.Both;text.WordWrap=false;text.Dock=DockStyle.Fill;
  var bar=new FlowLayoutPanel{Dock=DockStyle.Bottom,AutoSize=true};
  var refresh=new Button{Text="새로 고침",AutoSize=true,Font=new Font("맑은 고딕",10)};var copy=new Button{Text="복사",AutoSize=true,Font=new Font("맑은 고딕",10)};var close=new Button{Text="닫기",AutoSize=true,Font=new Font("맑은 고딕",10)};
  var codeReg=new Button{Text="코드로 등록 (관리자)",AutoSize=true,Font=new Font("맑은 고딕",10)};
  codeReg.Click+=(s,e)=>{if(OpenCodeEntry!=null&&!HojaBoardSetup.Paired(root)){OpenCodeEntry();var _=Collect();}};
  bar.Controls.AddRange(new Control[]{refresh,copy,codeReg,close});
  Controls.Add(text);Controls.Add(bar);
  refresh.Click+=async(s,e)=>await Collect();copy.Click+=(s,e)=>{try{Clipboard.SetText(text.Text);}catch{}};close.Click+=(s,e)=>Close();
  Shown+=async(s,e)=>await Collect();
 }
 async Task Collect(){
  var sb=new StringBuilder();
  string profile=HojaBoardSetup.Profile(root);
  sb.AppendLine("[보드 / 프로필]");
  sb.AppendLine("trialRoot = "+root);
  sb.AppendLine("profile   = "+profile);
  foreach(var n in new[]{"board.dat","dual.dat","relay.dat"})sb.AppendLine(String.Format("{0,-16}= {1}",n,File.Exists(Path.Combine(profile,n))?"present":"absent (relay.dat: issued automatically in the background)"));
  string cls,label;bool fromBoard;HojaBoardSetup.ReadClass(root,out cls,out label,out fromBoard);
  sb.AppendLine("classForPairing = "+cls+(fromBoard?" (board setting)":" (field test fallback)"));
  if(HojaBoardSetup.Paired(root)){
   try{
    var r=await HojaBoardSetup.RunBroker(broker(),"--diagnose --profile \""+profile+"\"",null,15000,null);
    foreach(var line in r.Out)if(line.StartsWith("DIAG ",StringComparison.Ordinal))sb.AppendLine("  "+line.Substring(5));
    if(r.Exit!=0)sb.AppendLine("  diagnose: "+(HojaBoardSetup.StageOf(r.Err)??"unavailable"));
   }catch(Exception ex){sb.AppendLine("  diagnose: "+ex.GetType().Name);}
  }
  sb.AppendLine();sb.AppendLine("[ADB]");
  sb.AppendLine("serverListening(127.0.0.1:"+HojaBoardSetup.AdbPort+") = "+(HojaBoardSetup.AdbListening()?"yes":"no"));
  bool any=false;
  foreach(var adb in HojaBoardSetup.KitAdbCandidates(root)){
   any=true;string digest;try{digest=HojaBoardSetup.FileSha256(adb);}catch{digest="unreadable";}
   string verdict="unknown";
   if(HojaBoardSetup.LowerHex(digest,64)){try{var r=await HojaBoardSetup.RunBroker(broker(),"--adb-approved",Encoding.ASCII.GetBytes(digest+"\n"),15000,null);verdict=r.Exit==0&&r.Out.Contains("ADB_APPROVED")?"approved":"NOT approved";}catch{}}
   sb.AppendLine("kitAdb = "+adb);sb.AppendLine("  sha256 = "+digest+" ("+verdict+")");
  }
  if(!any)sb.AppendLine("kitAdb = (none in HOJA_KIT_DIR\\platform-tools, HOJA_KIT_DIR, trialRoot\\platform-tools)");
  sb.AppendLine();sb.AppendLine("[최근 기록 (비밀 제외)]");
  foreach(var n in new[]{HojaBoardSetup.LogName,"native-multigame.log","native-renderer.log","native-display.log"}){
   string f=Path.Combine(root,n);if(!File.Exists(f))continue;
   sb.AppendLine("-- "+n);
   try{
    string[] lines;using(var fs=new FileStream(f,FileMode.Open,FileAccess.Read,FileShare.ReadWrite|FileShare.Delete))using(var rd=new StreamReader(fs,new UTF8Encoding(false)))lines=rd.ReadToEnd().Split(new[]{"\r\n","\n"},StringSplitOptions.RemoveEmptyEntries);
    foreach(var line in lines.Skip(Math.Max(0,lines.Length-30)))sb.AppendLine("  "+(HojaBoardSetup.LooksSecret(line)?"(redacted line)":line));
   }catch(Exception ex){sb.AppendLine("  unreadable "+ex.GetType().Name);}
  }
  text.Text=sb.ToString();text.SelectionStart=0;
 }
}

// Board notice "휴대폰이 연결되었습니다 · 등록하기" (PO 2026-12-20), unregistered
// PCs only. Nothing runs for a PC that never sees a phone with USB debugging:
// Windows device arrival events are watched, and only when a USB ADB
// interface (the standard class FF/42/01 signature) appears is the approved
// kit ADB server started and the broker asked, read-only, whether exactly one
// authorized phone has the HOJA classroom app (--usb-phone-probe). One notice
// per attach; removal and a new attach count again. No phone, P5 or network
// request is made here.
internal sealed class HojaPhoneAttachWatcher : IDisposable {
 internal const string AdbInterfaceId="USB\\Class_FF&SubClass_42&Prot_01";
 readonly string root;readonly Func<string> broker;readonly Action onHojaPhone;
 ManagementEventWatcher watcher;HashSet<string> seen=new HashSet<string>(StringComparer.OrdinalIgnoreCase);
 int scanning;volatile bool disposed;
 internal HojaPhoneAttachWatcher(string trialRoot,Func<string> materializeBroker,Action hojaPhone){root=trialRoot;broker=materializeBroker;onHojaPhone=hojaPhone;}
 internal void Start(){
  try{
   watcher=new ManagementEventWatcher(new WqlEventQuery("SELECT * FROM Win32_DeviceChangeEvent WHERE EventType = 2 OR EventType = 3"));
   watcher.EventArrived+=(s,e)=>Kick();watcher.Start();
  }catch(Exception ex){HojaBoardSetup.Log(root,"phone watch: unavailable "+ex.GetType().Name);}
  Kick(); // a phone already attached at board start counts as one attach
 }
 internal static bool IsAdbInterface(string[] compatibleIds){
  if(compatibleIds==null)return false;
  foreach(var x in compatibleIds)if(String.Equals(x,AdbInterfaceId,StringComparison.OrdinalIgnoreCase))return true;
  return false;
 }
 static List<string> AdbInterfaces(){
  var list=new List<string>();
  using(var q=new ManagementObjectSearcher("SELECT DeviceID,CompatibleID FROM Win32_PnPEntity WHERE DeviceID LIKE 'USB\\\\%'"))
  foreach(ManagementObject o in q.Get()){using(o){if(IsAdbInterface(o["CompatibleID"] as string[])){var id=o["DeviceID"] as string;if(id!=null)list.Add(id);}}}
  return list;
 }
 void Kick(){
  if(disposed||Interlocked.Exchange(ref scanning,1)==1)return;
  Task.Run(async()=>{
   try{
    await Task.Delay(1500);
    var now=AdbInterfaces();bool fresh=now.Any(x=>!seen.Contains(x));seen=new HashSet<string>(now,StringComparer.OrdinalIgnoreCase);
    if(!fresh||disposed||HojaBoardSetup.Paired(root))return;
    HojaBoardSetup.Log(root,"phone watch: debugging phone attached");
    // The phone may still be asking "USB 디버깅 허용": retry for about 30 s.
    for(int i=0;i<10&&!disposed&&!HojaBoardSetup.Paired(root);i++){
     string stage=await HojaBoardSetup.EnsureAdbServer(root,broker);
     if(stage=="PAIR_ADB_NOT_APPROVED"){HojaBoardSetup.Log(root,"phone watch: adb not approved");return;}
     if(stage==null){
      var r=await HojaBoardSetup.RunBroker(broker(),"--usb-phone-probe",null,30000,null);
      string kind=r.Exit==0&&r.Out.Count==1&&r.Out[0].StartsWith("USB_PHONE ",StringComparison.Ordinal)?r.Out[0].Substring(10):"NONE";
      if(kind=="HOJA"){HojaBoardSetup.Log(root,"phone watch: classroom app found");if(!disposed)onHojaPhone();return;}
      if(kind=="OTHER"){HojaBoardSetup.Log(root,"phone watch: phone without classroom app");return;}
     }
     await Task.Delay(3000);
    }
    HojaBoardSetup.Log(root,"phone watch: no authorized phone");
   }catch(Exception ex){HojaBoardSetup.Log(root,"phone watch: error "+ex.GetType().Name);}
   finally{Interlocked.Exchange(ref scanning,0);}
  });
 }
 public void Dispose(){disposed=true;var w=watcher;watcher=null;if(w!=null){try{w.Stop();}catch{}w.Dispose();}}
}
