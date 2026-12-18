using System;
using System.Collections.Generic;
using System.Diagnostics;
using System.Drawing;
using System.IO;
using System.Net;
using System.Net.Sockets;
using System.Security.Cryptography;
using System.Text;
using System.Threading.Tasks;
using System.Web.Script.Serialization;
using System.Windows.Forms;

// P4 native dual pairing (R2), NOT RELEASE. Replaces the loose
// hoja-board-dual-provision.exe + provision_pair_local.py path: the teacher
// pairs from the board's own tray menu, the launcher runs ITS embedded,
// digest-verified broker with --dual-native-pair, and the broker redeems the
// one-time code over the approved ADB link. Nothing here runs adb.exe; the
// broker independently re-verifies the listener owner, path and approved
// inventory digest. Code, pin, token, JWT and key never reach WebView, the
// screen or a log; the only displayed value is the board ID for comparison.
internal sealed class HojaDualNativePairDialog : Form {
 const int PairTimeoutMs=180000;
 readonly string root,profile;readonly Func<string> broker;
 readonly TextBox endpoint=new TextBox(),pin=new TextBox(),board=new TextBox(),classId=new TextBox(),classLabel=new TextBox(),code=new TextBox(),adb=new TextBox(),relay=new TextBox();
 readonly Label status=new Label();
 readonly Button start=new Button(),imported=new Button(),close=new Button(),pickAdb=new Button(),pickRelay=new Button();
 bool busy;
 public HojaDualNativePairDialog(string trialRoot,Func<string> materializeBroker){
  root=Path.GetFullPath(trialRoot);profile=Path.Combine(root,"dual-native-profile");broker=materializeBroker;
  Text="호자보드 · 서버폰 USB 등록 (시험)";StartPosition=FormStartPosition.CenterParent;
  FormBorderStyle=FormBorderStyle.FixedDialog;MaximizeBox=false;MinimizeBox=false;
  ClientSize=new Size(620,470);Font=new Font("맑은 고딕",10);
  var l=new TableLayoutPanel{Dock=DockStyle.Fill,Padding=new Padding(16),ColumnCount=3,RowCount=11};
  l.ColumnStyles.Add(new ColumnStyle(SizeType.Absolute,130));l.ColumnStyles.Add(new ColumnStyle(SizeType.Percent,100));l.ColumnStyles.Add(new ColumnStyle(SizeType.Absolute,80));
  Controls.Add(l);
  Row(l,0,"서버 주소",endpoint,null);Row(l,1,"인증서 지문",pin,null);Row(l,2,"보드 ID",board,null);Row(l,3,"학급 ID",classId,null);Row(l,4,"학급 이름",classLabel,null);
  Row(l,5,"일회용 코드",code,null);Row(l,6,"ADB 위치",adb,pickAdb);Row(l,7,"예비 경로 자료",relay,pickRelay);
  endpoint.MaxLength=21;pin.MaxLength=64;board.MaxLength=48;classId.MaxLength=64;classLabel.MaxLength=80;code.MaxLength=8;code.UseSystemPasswordChar=true;
  adb.ReadOnly=true;relay.ReadOnly=true;pickAdb.Text="찾기";pickRelay.Text="찾기";
  board.Text=NewBoardId();
  status.AutoSize=false;status.Dock=DockStyle.Fill;status.Text="서버폰에서 확인한 주소·지문·학급과 일회용 코드를 입력하세요. 승인된 ADB와 USB 디버깅 승인(RSA)이 먼저 필요합니다.";
  l.Controls.Add(status,0,8);l.SetColumnSpan(status,3);
  start.Text="등록 시작";imported.Text="가져오기 완료";close.Text="닫기";imported.Enabled=File.Exists(Path.Combine(profile,"p5-session.json"));
  var buttons=new FlowLayoutPanel{Dock=DockStyle.Fill,AutoSize=true};buttons.Controls.AddRange(new Control[]{start,imported,close});l.Controls.Add(buttons,0,9);l.SetColumnSpan(buttons,3);
  for(int i=0;i<8;i++)l.RowStyles.Add(new RowStyle(SizeType.Absolute,34));
  l.RowStyles.Add(new RowStyle(SizeType.Percent,100));l.RowStyles.Add(new RowStyle(SizeType.Absolute,44));
  pickAdb.Click+=(s,e)=>Pick(adb,"adb.exe|adb.exe");pickRelay.Click+=(s,e)=>Pick(relay,"JSON|*.json");
  start.Click+=async(s,e)=>await Pair();imported.Click+=(s,e)=>RemoveHandoff();close.Click+=(s,e)=>Close();
  FormClosing+=(s,e)=>{if(busy)e.Cancel=true;};FormClosed+=(s,e)=>{pin.Clear();code.Clear();};
 }
 static void Row(TableLayoutPanel l,int row,string title,TextBox box,Button pick){
  l.Controls.Add(new Label{Text=title,AutoSize=true,Anchor=AnchorStyles.Left},0,row);box.Dock=DockStyle.Fill;l.Controls.Add(box,1,row);
  if(pick!=null){pick.Dock=DockStyle.Fill;l.Controls.Add(pick,2,row);}else l.SetColumnSpan(box,2);
 }
 void Pick(TextBox target,string filter){
  using(var d=new OpenFileDialog{Filter=filter,CheckFileExists=true,Multiselect=false,DereferenceLinks=false}){if(d.ShowDialog(this)==DialogResult.OK)target.Text=d.FileName;}
 }
 static string NewBoardId(){var b=new byte[24];using(var r=RandomNumberGenerator.Create())r.GetBytes(b);return Hex(b);}
 static string Hex(byte[] b){return BitConverter.ToString(b).Replace("-","").ToLowerInvariant();}
 static bool LowerHex(string v,int len){if(v==null||v.Length!=len)return false;foreach(char c in v)if(!((c>='0'&&c<='9')||(c>='a'&&c<='f')))return false;return true;}
 internal static bool ValidEndpoint(string ep){
  string[] p=ep.Split(':');IPAddress ip;
  if(p.Length!=2||p[1]!="28864"||!IPAddress.TryParse(p[0],out ip)||ip.AddressFamily!=AddressFamily.InterNetwork||ip.ToString()!=p[0])return false;
  byte[] a=ip.GetAddressBytes();return a[0]==10||a[0]==192&&a[1]==168||a[0]==172&&a[1]>=16&&a[1]<=31;
 }
 internal static bool ValidClassId(string v){if(v.Length<1||v.Length>64)return false;foreach(char c in v)if(!((c>='a'&&c<='z')||(c>='A'&&c<='Z')||(c>='0'&&c<='9')||c=='-'||c=='_'))return false;return true;}
 internal static bool ValidLabel(string v){
  if(v.Trim().Length==0||Encoding.UTF8.GetByteCount(v)>160)return false;
  for(int i=0;i<v.Length;i++){char c=v[i];if(c<0x20||c==0x7f||c=='\uFFFD')return false;if(char.IsSurrogate(c)){if(!char.IsHighSurrogate(c)||i+1>=v.Length||!char.IsLowSurrogate(v[i+1]))return false;i++;}}
  return true;
 }
 internal static bool ValidCode(string v){if(v.Length!=8)return false;foreach(char c in v)if(c<'0'||c>'9')return false;return true;}
 static void Plain(string path){if((File.GetAttributes(path)&FileAttributes.ReparsePoint)!=0)throw new IOException("linked path");}
 // Only the five relay fields are carried; outsider/wrong-session probe tokens are dropped.
 internal static Dictionary<string,object> RelayFrom(string raw){
  var d=new JavaScriptSerializer{MaxJsonLength=65536,RecursionLimit=4}.DeserializeObject(raw) as Dictionary<string,object>;
  var allowed=new HashSet<string>{"endpoint","publishable","session","boardJwt","p5Jwt","outsiderJwt","wrongSessionJwt"};
  if(d==null)throw new InvalidDataException();
  foreach(var k in d.Keys)if(!allowed.Contains(k))throw new InvalidDataException();
  var r=new Dictionary<string,object>();
  foreach(var k in new[]{"endpoint","publishable","session","boardJwt","p5Jwt"}){object v;if(!d.TryGetValue(k,out v)||!(v is string)||((string)v).Length==0||((string)v).Length>8192)throw new InvalidDataException();r[k]=v;}
  return r;
 }
 static string AdbDigest(string path){
  if(!Path.IsPathRooted(path)||!String.Equals(Path.GetFileName(path),"adb.exe",StringComparison.OrdinalIgnoreCase)||!File.Exists(path))throw new IOException("adb path");
  Plain(path);using(var f=File.OpenRead(path))using(var h=SHA256.Create())return Hex(h.ComputeHash(f));
 }
 void Busy(bool v){busy=v;start.Enabled=!v;close.Enabled=!v;pickAdb.Enabled=pickRelay.Enabled=!v;foreach(var t in new[]{endpoint,pin,board,classId,classLabel,code})t.Enabled=!v;}
 async Task Pair(){
  if(busy)return;
  string ep=endpoint.Text.Trim(),fp=pin.Text.Trim().ToLowerInvariant(),id=board.Text.Trim().ToLowerInvariant(),cls=classId.Text.Trim(),label=classLabel.Text.Trim(),c=code.Text.Trim();
  if(!ValidEndpoint(ep)||!LowerHex(fp,64)||!LowerHex(id,48)||!ValidClassId(cls)||!ValidLabel(label)||!ValidCode(c)){status.Text="주소(사설IP:28864), 64자리 지문, 48자리 보드 ID, 학급 ID·이름, 8자리 코드 형식을 확인하세요.";return;}
  foreach(var n in new[]{"board.dat","dual.dat","usb.dat","intent.dat","p5-session.json"})if(File.Exists(Path.Combine(profile,n))){status.Text="이미 등록된 프로필입니다. 새 시험 루트에서 등록하세요(기존 파일은 지우지 않습니다).";return;}
  Dictionary<string,object> relayFields;string adbPin,adbPath=adb.Text;
  try{
   var fi=new FileInfo(relay.Text);if(!fi.Exists||fi.Length>65536)throw new IOException();Plain(fi.FullName);
   relayFields=RelayFrom(File.ReadAllText(fi.FullName,new UTF8Encoding(false,true)));
   adbPin=AdbDigest(adbPath);
  }catch{status.Text="ADB 위치(adb.exe)와 예비 경로 자료 파일을 확인하세요.";return;}
  var input=new Dictionary<string,object>{{"endpoint",ep},{"pin",fp},{"boardId",id},{"classId",cls},{"classLabel",label},{"code",c},
   {"adb",new Dictionary<string,object>{{"adbPort",5037},{"adbPath",Path.GetFullPath(adbPath)},{"adbPin",adbPin},{"serial",""}}},{"relay",relayFields}};
  byte[] frame=new UTF8Encoding(false,true).GetBytes(new JavaScriptSerializer().Serialize(input));input=null;relayFields=null;code.Clear();
  Busy(true);status.Text="ADB 소유자와 USB 기기를 확인하는 중입니다. (ADB 지문 "+adbPin.Substring(0,8)+"…"+adbPin.Substring(56)+")";
  bool committed=false;string stage=null;
  IntPtr job=IntPtr.Zero;Process p=null;
  try{
   string exe=broker();
   Directory.CreateDirectory(profile);Plain(profile);
   var pi=new ProcessStartInfo{FileName=exe,Arguments="--dual-native-pair --profile \""+profile+"\"",UseShellExecute=false,CreateNoWindow=true,RedirectStandardInput=true,RedirectStandardOutput=true,RedirectStandardError=true,StandardOutputEncoding=new UTF8Encoding(false,true),StandardErrorEncoding=new UTF8Encoding(false,true)};
   p=Process.Start(pi);if(p==null)throw new InvalidOperationException();
   job=HojaNativePipe.ChildJob.Create();HojaNativePipe.ChildJob.Assign(job,p);
   await p.StandardInput.BaseStream.WriteAsync(frame,0,frame.Length);await p.StandardInput.BaseStream.FlushAsync();p.StandardInput.Close();
   var err=p.StandardError.ReadToEndAsync();
   var sw=Stopwatch.StartNew();
   while(true){
    var read=p.StandardOutput.ReadLineAsync();
    var left=PairTimeoutMs-(int)sw.ElapsedMilliseconds;if(left<=0)throw new TimeoutException();
    if(await Task.WhenAny(read,Task.Delay(left))!=read)throw new TimeoutException();
    string line=await read;if(line==null)break;
    if(line.StartsWith("DUAL_NATIVE_PAIR_REQUESTED boardId=",StringComparison.Ordinal)&&line.Length>=83&&LowerHex(line.Substring(35,48),48)&&line.Substring(35,48)==id)status.Text="서버폰 화면의 보드 ID가 아래와 같은지 확인하고 학급을 확인한 뒤 승인하세요(115초 이내).\r\n"+id;
    else if(line=="DUAL_NATIVE_PAIR_COMMITTED classId="+cls)committed=true;
   }
   if(!await Task.Run(()=>p.WaitForExit(10000)))throw new TimeoutException();
   string e=(await err).Trim();if(e=="NATIVE_BOARD_UNAVAILABLE PROFILE_OPEN"||e=="NATIVE_BOARD_UNAVAILABLE PROFILE_LOCK"||e=="NATIVE_BOARD_UNAVAILABLE PROFILE_ARGUMENT")stage=e.Substring(25);
   committed=committed&&p.ExitCode==0&&File.Exists(Path.Combine(profile,"board.dat"))&&File.Exists(Path.Combine(profile,"dual.dat"));
  }catch(Exception ex){stage=ex is TimeoutException?"TIMEOUT":"UNAVAILABLE";}
  finally{
   Array.Clear(frame,0,frame.Length);
   if(p!=null){try{if(!p.HasExited){p.Kill();p.WaitForExit(2000);}}catch{}p.Dispose();}
   HojaNativePipe.ChildJob.Close(job);Busy(false);
  }
  if(committed){
   imported.Enabled=true;start.Enabled=false;
   status.Text="등록되었습니다(DPAPI 보호). 프로필 폴더의 p5-session.json을 승인된 방법(ADB 아님)으로 서버폰 앱에 가져온 뒤 '가져오기 완료'를 누르고 호자보드를 다시 시작하세요.";
  }else status.Text="등록하지 못했습니다"+(stage==null?"":" ("+stage+")")+". 승인되지 않은 ADB, 휴대폰 승인 없음·만료, 학급 불일치일 수 있습니다. 새 코드로 다시 시도하세요.";
 }
 // Deletes ONLY the temporary phone handoff in this trial profile, after the teacher confirms import.
 void RemoveHandoff(){
  string h=Path.Combine(profile,"p5-session.json");
  if(!File.Exists(h)){imported.Enabled=false;return;}
  if(MessageBox.Show(this,"서버폰 앱에서 가져오기를 마쳤습니까? 임시 전달 파일(p5-session.json)만 삭제합니다.","호자보드",MessageBoxButtons.YesNo)!=DialogResult.Yes)return;
  try{Plain(h);File.Delete(h);imported.Enabled=false;status.Text="임시 전달 파일을 삭제했습니다. 호자보드를 다시 시작하세요.";}
  catch{status.Text="임시 전달 파일을 삭제하지 못했습니다. 파일을 확인하세요.";}
 }
}
