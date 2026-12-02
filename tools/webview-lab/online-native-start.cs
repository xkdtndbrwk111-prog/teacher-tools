using System;
using System.Collections;
using System.Collections.Generic;
using System.Diagnostics;
using System.IO;
using System.Net;
using System.Net.NetworkInformation;
using System.Management;
using System.Runtime.InteropServices;
using System.Security.Cryptography;
using System.Text.RegularExpressions;
using System.Threading;
using System.Text;
using System.Web.Script.Serialization;
using System.Windows.Forms;

// Research-only native install/start. No main, stable updater, production data,
// shell scripts, registry changes or elevation. Legacy migration is explicit consent only.
internal static class OnlineNativeStart {
 const int Port=17439;
 // Separate native channel, never reads or writes the legacy runtime feed.
 const string FeedBase="https://xkdtndbrwk111-prog.github.io/teacher-tools/stable/native-v1/";
 // Pinned existing publisher key.
 const string PublisherKey="<RSAKeyValue><Modulus>uJWav5jiIgqwKanGoBnw1QWyhpxsyjkWu8l2RdlxipSygIpnJk2eWHUT5B88i+3fOAvo72NYaEtNZYLkmCVue0Ex2tzzPa9VAgbMyer0VxG2Mort6P2qGilNu3hX0wgtgUbJC5ee75MOO0bUTUwoZRiSnDoWif5c8JCvM6ALvYskFbVkHjqP9ydpcMGura726q1wLLD7Iw+DtQgWP9g083VN+fhFFd2+z/lfmHkR8ljwkBrFbMwpHnEYU8oblcS0gkq/Es/9pldZ7idrG8iYxiXim68594CZBzvoMo9G5/axig/9A/pxrG23fP7posJBvN7ZF4vKRQqkEp/E1swZ7Q==</Modulus><Exponent>AQAB</Exponent></RSAKeyValue>";
 const string Version="1.66.43-field-a1";
 const string ParentName="TeacherToolsWebView2OnlinePilotNative";
 // Stable native install identity, not a commit or a release number. Retain the
 // lab root shape required by the native children until field approval.
 const string InstallName="hoja-webview-lab-8e9c39e709d14f2c9bf1dfd77f6ad5e1";
 static readonly string[] Required={"bin/HOJA-Native-Launch-Lab.exe","bin/HOJA-Native-Server.exe","bin/Microsoft.Web.WebView2.Core.dll","bin/Microsoft.Web.WebView2.WinForms.dll","bin/WebView2Loader.dll","bin/HOJA-Migration.exe","bin/HOJA-Legacy-Export.exe","bin/migration-transfer.js","local/TeacherToolsLocal/dashboard.html","local/TeacherToolsLocal/asset-book-reader-host.zip"};
 static readonly string[] Forbidden={"bin/HOJA-Field-Static.exe","bin/field-manager.zip","bin/field-game.zip"};
 static void Require(bool ok,string msg){if(!ok)throw new IOException(msg);}
 static void Plain(string path){Require((File.GetAttributes(path)&FileAttributes.ReparsePoint)==0,"Linked path rejected: "+Path.GetFileName(path));}
 static void Dir(string path){Directory.CreateDirectory(path);Plain(path);}
 static string Text(Dictionary<string,object> d,string key){object value;return d.TryGetValue(key,out value)?value as string:null;}
 static string Hash(string file){using(var sha=SHA256.Create())using(var s=File.OpenRead(file))return BitConverter.ToString(sha.ComputeHash(s)).Replace("-","").ToLowerInvariant();}
 sealed class Entry {public string Path,Hash;public long Size;}
 sealed class Manifest {public string Source;public List<Entry> Files=new List<Entry>();}
 // Older installed native betas predate the three browser migration assets.
 // Only the inventory being replaced may omit those additions; every listed
 // old file still requires exact size/hash and the new payload stays strict.
 static bool LaterMigrationAsset(string path){return path=="bin/HOJA-Migration.exe"||path=="bin/HOJA-Legacy-Export.exe"||path=="bin/migration-transfer.js";}
 static Manifest Load(string filename,bool priorBeta=false){
  Plain(filename);Require(new FileInfo(filename).Length<=65536,"Manifest too large");
  var d=new JavaScriptSerializer().Deserialize<Dictionary<string,object>>(File.ReadAllText(filename));
  Require(d!=null&&Text(d,"schema")=="HOJA-FIELD-PILOT-1"&&Text(d,"version")==Version&&Text(d,"profile")=="online","Unexpected manifest");
  string source=Text(d,"source");Require(source!=null&&Regex.IsMatch(source,@"\A[a-f0-9]{40}\z"),"Invalid source");
  var m=new Manifest{Source=source};var seen=new HashSet<string>(StringComparer.OrdinalIgnoreCase);
  foreach(object raw in (IEnumerable)d["files"]){
   var e=raw as Dictionary<string,object>;Require(e!=null,"Manifest entry");
   string name=Text(e,"path"),hash=Text(e,"sha256");long size=Convert.ToInt64(e["bytes"]);
   Require(name!=null&&Regex.IsMatch(name,@"\A(bin|local/TeacherToolsLocal)/[A-Za-z0-9_.-]+\z")&&!name.Contains("..")&&hash!=null&&Regex.IsMatch(hash,@"\A[a-f0-9]{64}\z")&&size>=0&&size<=128*1024*1024&&seen.Add(name),"Invalid package entry");
   m.Files.Add(new Entry{Path=name,Hash=hash,Size=size});
  }
  Require(m.Files.Count>=Required.Length-(priorBeta?3:0)&&m.Files.Count<=128,"Manifest file count");
  foreach(string name in Required)Require(seen.Contains(name)||(priorBeta&&LaterMigrationAsset(name)),"Missing required package file: "+name);
  foreach(string name in Forbidden)Require(!seen.Contains(name),"Forbidden static package file");
  return m;
 }
 static string LocalPath(string root,string rel){return Path.Combine(root,rel.Replace('/',Path.DirectorySeparatorChar));}
 static void Verify(string root,Manifest m){
  Plain(root);Plain(Path.Combine(root,"bin"));Plain(Path.Combine(root,"local"));Plain(Path.Combine(root,"local","TeacherToolsLocal"));
  foreach(Entry e in m.Files){string f=LocalPath(root,e.Path);Plain(f);Require(new FileInfo(f).Length==e.Size&&Hash(f)==e.Hash,"Package mismatch: "+e.Path);}
  foreach(string name in Forbidden)Require(!File.Exists(LocalPath(root,name))&&!Directory.Exists(LocalPath(root,name)),"Static component present");
 }
 // 7D-2: actual new-host readiness test under a disposable runner only.
 // Ephemeral key, synthetic signed release content, no public feed or release key.
 static byte[] JsonBytes(object data){return new UTF8Encoding(false).GetBytes(new JavaScriptSerializer().Serialize(data));}
 static string HashBytes(byte[] bytes){using(var sha=SHA256.Create())return BitConverter.ToString(sha.ComputeHash(bytes)).Replace("-","").ToLowerInvariant();}
 static string ReadVersion(string root){
  string path=LocalPath(root,"local/TeacherToolsLocal/release.json");Plain(path);
  Require(new FileInfo(path).Length<=65536,"Release metadata size");
  var d=new JavaScriptSerializer().Deserialize<Dictionary<string,object>>(File.ReadAllText(path));
  string version=Text(d,"version");
  Require(version!=null&&Regex.IsMatch(version,@"\A[0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,4}\z"),"Installed version");
  return version;
 }
 static byte[] FeedGet(string relative,int limit){
  Require(relative=="latest.json"||Regex.IsMatch(relative,@"\Ablobs/[a-f0-9]{64}\.bin\z"),"Native feed path");
  Require(limit>0&&limit<=16*1024*1024,"Native feed byte limit");
  ServicePointManager.SecurityProtocol=SecurityProtocolType.Tls12;
  var request=(HttpWebRequest)WebRequest.Create(FeedBase+relative);
  request.AllowAutoRedirect=false;request.Timeout=5000;request.ReadWriteTimeout=5000;
  request.CachePolicy=new System.Net.Cache.RequestCachePolicy(System.Net.Cache.RequestCacheLevel.NoCacheNoStore);
  request.UserAgent="HOJA-Native-Update/1";
  using(var response=(HttpWebResponse)request.GetResponse()){
   Require(response.StatusCode==HttpStatusCode.OK&&response.ContentLength<=limit,"Native feed response");
   using(var stream=response.GetResponseStream())using(var output=new MemoryStream()){
    var buf=new byte[8192];int n;var timer=Stopwatch.StartNew();
    while((n=stream.Read(buf,0,buf.Length))>0){
     Require(output.Length+n<=limit&&timer.ElapsedMilliseconds<15000,"Native feed byte/time limit");
     output.Write(buf,0,n);
    }
    Require(output.Length>0,"Empty native feed");
    return output.ToArray();
   }
  }
 }
 static void UpdateStatus(string root,string status){
  string file=Path.Combine(root,"native-update-status.txt"),temp=file+"."+Guid.NewGuid().ToString("N")+".tmp";
  try{
   if(File.Exists(file))Plain(file);
   File.WriteAllText(temp,status,new UTF8Encoding(false));
   if(File.Exists(file))File.Replace(temp,file,null);else File.Move(temp,file);
  }catch(IOException){}catch(UnauthorizedAccessException){}finally{try{if(File.Exists(temp))File.Delete(temp);}catch{}}
 }
 static bool StartupUpdateEnabled(string root){
  string file=Path.Combine(root,"native-auto-update.txt");
  if(!File.Exists(file))return true;
  Plain(file);Require(new FileInfo(file).Length<=8,"Invalid update preference");
  string choice=File.ReadAllText(file).Trim();Require(choice=="on"||choice=="off","Invalid update preference");return choice=="on";
 }
 static bool ShouldCheckUpdate(string root,bool manual){return manual||StartupUpdateEnabled(root);}
 // Only consume the exact one-shot request under the existing installer lock,
 // after inventory verification and display selection. No arbitrary arguments.
 static bool ConsumeManualUpdate(string root){
  string file=Path.Combine(root,"native-manual-update.once");
  if(!File.Exists(file))return false;
  Plain(file);
  Require(new FileInfo(file).Length==4&&File.ReadAllText(file)=="once","Invalid manual update request");
  File.Delete(file);return true;
 }
 // Returns only after the owned board closes. Confirmation happens at actual
 // readiness; any failure before that point rolls back before the old board starts.
 static void StartWithUpdate(string root,Manifest baseline,NativeUpdateKernel kernel,string key,bool ci,string mode,
   Func<byte[]> getEnvelope,Func<string,int,byte[]> getBlob){
  string before=ReadVersion(root),target=null,token=null;
  bool accepted=false;
  try{
   UpdateStatus(root,"checking");
   byte[] envelope=getEnvelope();
   if(envelope!=null){
    target=kernel.TargetVersion(envelope,key,before);
    token=kernel.Prepare(envelope,key,before,getBlob);
    kernel.Apply(token);
   }else UpdateStatus(root,"no-update");
  }catch(Exception e){
   if(kernel.Recover())UpdateStatus(root,"rolled-back-before-launch");
   else{kernel.ClearCompleted();UpdateStatus(root,"update-skipped-"+e.GetType().Name);}
   if(kernel.HasInstalledSnapshot)kernel.VerifyInstalledSnapshot(key);else Verify(root,baseline);
   token=null;
  }
  if(token==null){Run(root,ci,mode);return;}
  try{
   Run(root,ci,mode,()=>{
    Require(ReadVersion(root)==target,"Updated release mismatch");
    kernel.Confirm(token,target);
    accepted=true;
    UpdateStatus(root,"updated-"+target);
   });
  }catch{
   if(accepted)throw;
   bool recovered=kernel.Recover();
   // Confirmation may have committed durably just before a cleanup error.
   if(!recovered&&kernel.HasInstalledSnapshot&&kernel.VerifyInstalledSnapshot(key)==target)throw;
   Require(recovered,"Update rollback missing");
   if(kernel.HasInstalledSnapshot)kernel.VerifyInstalledSnapshot(key);else Verify(root,baseline);
   UpdateStatus(root,"rolled-back-"+target);
   Run(root,ci,mode);
  }
 }
 static void CiUpdateCycle(string root,Manifest original){
  Require(Environment.GetEnvironmentVariable("GITHUB_ACTIONS")=="true","CI update cycle only");
  const string releaseRel="local/TeacherToolsLocal/release.json",dashRel="local/TeacherToolsLocal/dashboard.html";
  var paths=new List<string>();foreach(Entry e in original.Files)paths.Add(e.Path);
  var kernel=new NativeUpdateKernel(root,paths);
  string probe=Path.Combine(root,"update-profile-probe"),sentinel=Path.Combine(root,"local","TeacherToolsLocal","native-test-data.keep");
  string originalRelease=LocalPath(root,releaseRel),originalDash=LocalPath(root,dashRel);
  var meta=new JavaScriptSerializer().Deserialize<Dictionary<string,object>>(File.ReadAllText(originalRelease));
  string before=(string)meta["version"];Require(before=="1.66.43","Unexpected CI base");
  string after="1.66.44",oldReleaseHash=Hash(originalRelease);
  meta["version"]=after;meta["release"]=((string)meta["release"]).Replace("V"+before+"-","V"+after+"-");
  string dashboard=File.ReadAllText(originalDash);Require(dashboard.Contains(before),"Dashboard version anchor");
  File.WriteAllText(sentinel,"classroom-sentinel");
  File.WriteAllText(probe,"seed");
  Run(root,true,"window");File.WriteAllText(probe,"verify");
  using(var key=new RSACryptoServiceProvider(2048)){
   key.PersistKeyInCsp=false;
   File.WriteAllText(Path.Combine(root,"ci-update-public.xml"),key.ToXmlString(false));
   for(int pass=0;pass<2;pass++){
    bool broken=pass==0;
    var snapshot=new Manifest{Source=original.Source};var blobs=new Dictionary<string,byte[]>();
    var entries=new List<object>();
    foreach(Entry e in original.Files){
     byte[] bytes=e.Path==releaseRel?JsonBytes(meta):e.Path==dashRel?new UTF8Encoding(false).GetBytes(broken?"<!doctype html><title>broken CI update</title>":dashboard.Replace(before,after)):File.ReadAllBytes(LocalPath(root,e.Path));
     string hash=HashBytes(bytes);blobs[hash]=bytes;
     snapshot.Files.Add(new Entry{Path=e.Path,Hash=hash,Size=bytes.Length});
     entries.Add(new Dictionary<string,object>{{"path",e.Path},{"sha256",hash},{"bytes",bytes.Length}});
    }
    byte[] payload=JsonBytes(new Dictionary<string,object>{{"schema","TT-NATIVE-SNAPSHOT-1"},{"channel","online-pilot"},{"kernel",1},{"version",after},{"bases",new[]{oldReleaseHash}},{"files",entries}});
    byte[] envelope=JsonBytes(new Dictionary<string,object>{{"payload",Convert.ToBase64String(payload)},{"signature",Convert.ToBase64String(key.SignData(payload,"SHA256"))}});
    StartWithUpdate(root,original,kernel,key.ToXmlString(false),true,"window",()=>envelope,(sha,length)=>blobs[sha]);
    if(broken){
     Require(File.ReadAllText(Path.Combine(root,"native-update-status.txt"))=="rolled-back-"+after,"Broken signed update did not roll back");
     Verify(root,original);
     Require(File.ReadAllText(sentinel)=="classroom-sentinel","Rollback lost classroom data");
     File.AppendAllText(Path.Combine(root,"native-update-cycle.result"),"PASS actual broken board rollback and reopened original memo\r\n");
    }else{
     Require(File.ReadAllText(Path.Combine(root,"native-update-status.txt"))=="updated-"+after,"Updated readiness not confirmed");
     Require(!kernel.Recover(),"Confirmed update rolled back");
     Require(kernel.VerifyInstalledSnapshot(key.ToXmlString(false))==after,"Persisted signed snapshot");
     Verify(root,snapshot);Run(root,true,"wallpaper");
     foreach(Entry e in original.Files)if(!NativeUpdateKernel.MutablePath(e.Path))Require(Hash(LocalPath(root,e.Path))==e.Hash,"Ordinary update changed native baseline");
     File.AppendAllText(Path.Combine(root,"native-update-cycle.result"),"PASS fixed native binaries and book bundle retained exactly\r\n");
     Require(File.ReadAllText(sentinel)=="classroom-sentinel","Update lost classroom data");
     File.AppendAllText(Path.Combine(root,"native-update-cycle.result"),"PASS actual signed updated board readiness, window/wallpaper reopen, persistent WebView2 memo and classroom data\r\n");
    }
   }
  }
  // Manual intent overrides the automatic preference without persisting a
  // new preference. Exercise this exact routing rule with a disposable root.
  string preference=Path.Combine(root,"native-auto-update.txt");
  byte[] previousPreference=File.Exists(preference)?File.ReadAllBytes(preference):null;
  try{
   File.WriteAllText(preference,"off",new UTF8Encoding(false));
   Require(!ShouldCheckUpdate(root,false)&&ShouldCheckUpdate(root,true),"Manual update preference routing");
   string once=Path.Combine(root,"native-manual-update.once");
   Require(!File.Exists(once),"Unexpected previous manual request");
   File.WriteAllText(once,"once",new UTF8Encoding(false));
   Require(ConsumeManualUpdate(root)&&!ConsumeManualUpdate(root)&&!File.Exists(once),"Manual update not one-shot");
   Require(File.ReadAllText(preference)=="off","Manual update changed automatic preference");
   File.AppendAllText(Path.Combine(root,"native-update-cycle.result"),"PASS explicit manual update selection with automatic updates disabled\r\n");
  }finally{if(previousPreference==null)File.Delete(preference);else File.WriteAllBytes(preference,previousPreference);}
  // Offline, tampered or replayed feeds must not prevent the installed version launching.
  StartWithUpdate(root,original,kernel,File.ReadAllText(Path.Combine(root,"ci-update-public.xml")),true,"window",
   ()=>{throw new WebException("offline fixture");},(sha,length)=>{throw new IOException("Unexpected blob request");});
  Require(ReadVersion(root)==after&&File.ReadAllText(sentinel)=="classroom-sentinel","Offline launch lost update/data");
  File.AppendAllText(Path.Combine(root,"native-update-cycle.result"),"PASS automatic startup update path and offline fallback\r\n");
  File.Delete(probe);
 }
 // Display choice is a user preference in the isolated native profile, not a
 // manifest payload file. Verified legacy settings are copied before selection.
 static int DisplayNumber(Screen screen){
  var m=Regex.Match(screen.DeviceName,@"DISPLAY(\d+)$",RegexOptions.IgnoreCase);
  int n;return m.Success&&Int32.TryParse(m.Groups[1].Value,out n)&&n>0?n:Int32.MaxValue;
 }
 // Copy only the retired, verified local monitor preference; never import a photo access grant.
 static void RestoreLegacyDisplayPreference(string root,string source){
  Plain(source);
  string old=Path.Combine(source,"display.txt");
  if(!File.Exists(old))return;
  Plain(old);
  if(new FileInfo(old).Length>256)return;
  string saved=File.ReadAllText(old).Trim();
  if(!Regex.IsMatch(saved,@"\A\\\\\.\\DISPLAY[1-9][0-9]*\z",RegexOptions.IgnoreCase))return;
  string dest=LocalPath(root,"local/TeacherToolsLocal/display.txt");
  if(File.Exists(dest))return;
  Plain(Path.GetDirectoryName(dest));
  byte[] bytes=new UTF8Encoding(false).GetBytes(saved);
  using(var f=new FileStream(dest,FileMode.CreateNew,FileAccess.Write,FileShare.None)){f.Write(bytes,0,bytes.Length);f.Flush(true);}
  Require(Hash(dest)==HashBytes(bytes),"Legacy display preference readback");
 }
 static bool SelectDisplay(string root,bool ci,bool force){
  string file=LocalPath(root,"local/TeacherToolsLocal/display.txt");
  string saved="";
  if(File.Exists(file)){Plain(file);Require(new FileInfo(file).Length<=256,"Invalid monitor setting");saved=File.ReadAllText(file).Trim();}
  Screen[] screens=Screen.AllScreens;Require(screens.Length>0,"No display");
  if(!force){
   foreach(Screen s in screens)if(s.DeviceName==saved)return true;
   // Temporarily fall back without overwriting the stored display preference.
   if(!String.IsNullOrEmpty(saved))return true;
  }
  Screen selected=Screen.PrimaryScreen??screens[0];
  if(!ci&&screens.Length>1){
   Array.Sort(screens,(a,b)=>{int n=DisplayNumber(a).CompareTo(DisplayNumber(b));return n!=0?n:StringComparer.OrdinalIgnoreCase.Compare(a.DeviceName,b.DeviceName);});
   var numbers=new int[screens.Length];var used=new HashSet<int>();
   for(int i=0;i<screens.Length;i++){
    int n=DisplayNumber(screens[i]);if(n>0&&n<Int32.MaxValue&&used.Add(n))numbers[i]=n;
   }
   for(int i=0;i<screens.Length;i++)if(numbers[i]==0){int n=1;while(!used.Add(n))n++;numbers[i]=n;}
   var marks=new List<Form>();
   try{
    for(int i=0;i<screens.Length;i++){
     var b=screens[i].Bounds;int size=Math.Min(260,Math.Min(b.Width,b.Height)-40);
     var mark=new Form(){FormBorderStyle=FormBorderStyle.None,StartPosition=FormStartPosition.Manual,ShowInTaskbar=false,TopMost=true,BackColor=System.Drawing.Color.FromArgb(19,35,61),Bounds=new System.Drawing.Rectangle(b.X+20,b.Y+20,size,size)};
     marks.Add(mark);
     var big=new Label(){Dock=DockStyle.Fill,TextAlign=System.Drawing.ContentAlignment.MiddleCenter,ForeColor=System.Drawing.Color.White,Text=numbers[i].ToString()};
     big.Font=new System.Drawing.Font("Malgun Gothic",Math.Min(110,size*.40f),System.Drawing.FontStyle.Bold,System.Drawing.GraphicsUnit.Pixel);
     mark.Controls.Add(big);mark.Show();
    }
    using(var dlg=new Form()){
     dlg.Text="호자보드 표시 모니터 선택";dlg.StartPosition=FormStartPosition.CenterScreen;dlg.FormBorderStyle=FormBorderStyle.FixedDialog;
     dlg.MaximizeBox=false;dlg.MinimizeBox=false;dlg.TopMost=true;dlg.ShowInTaskbar=true;
     dlg.ClientSize=new System.Drawing.Size(460,Math.Min(140+58*screens.Length,Screen.PrimaryScreen.WorkingArea.Height-80));
     dlg.Font=new System.Drawing.Font("Malgun Gothic",11);
     var title=new Label(){Text="호자보드를 표시할 모니터를 선택하세요.",Left=16,Top=12,Width=428,Height=28};
     var hint=new Label(){Text="각 화면에 크게 표시된 번호를 보고 선택하세요.",Left=16,Top=44,Width=428,Height=26};
     var panel=new Panel(){Left=16,Top=76,Width=428,Height=dlg.ClientSize.Height-124,AutoScroll=true};
     for(int i=0;i<screens.Length;i++){
      Screen s=screens[i];var btn=new Button(){Left=0,Top=i*58,Width=400,Height=48,Tag=i,Text=numbers[i]+"번 모니터  ·  "+s.Bounds.Width+" × "+s.Bounds.Height+(s.Primary?" (주 모니터)":"")+(s.DeviceName==saved?" (현재 설정)":"")};
      btn.Click+=(sender,e)=>{dlg.Tag=((Button)sender).Tag;dlg.DialogResult=DialogResult.OK;};panel.Controls.Add(btn);
     }
     var cancel=new Button(){Text="취소",Left=354,Top=dlg.ClientSize.Height-40,Width=90,Height=28,DialogResult=DialogResult.Cancel};
     dlg.Controls.AddRange(new Control[]{title,hint,panel,cancel});dlg.CancelButton=cancel;
     if(dlg.ShowDialog()!=DialogResult.OK||!(dlg.Tag is int))return false;
     selected=screens[(int)dlg.Tag];
    }
   }finally{foreach(Form mark in marks){mark.Close();mark.Dispose();}}
  }
  string identity=Path.Combine(Path.GetDirectoryName(file),"display-identity.txt");
  if(File.Exists(identity)){Plain(identity);File.Delete(identity);}
  string temp=file+"."+Guid.NewGuid().ToString("N")+".tmp";
  try{File.WriteAllText(temp,selected.DeviceName,new UTF8Encoding(false));if(File.Exists(file))File.Replace(temp,file,null);else File.Move(temp,file);}
  finally{if(File.Exists(temp))File.Delete(temp);}
  return true;
 }
 // Explicit offline beta baseline replacement, not a signed online update.
 // The old tree remains untouched until the complete new tree is verified.
 // WebView2 cache paths can exceed MAX_PATH even on supported Windows.
 // Use extended-length Win32 paths only for copying the existing data tree.
 // No registry setting, symlink traversal, or deletion is necessary.
 [StructLayout(LayoutKind.Sequential,CharSet=CharSet.Unicode)]
 struct LongFindData{
  public uint Attributes;
  public System.Runtime.InteropServices.ComTypes.FILETIME Creation,Access,Write;
  public uint SizeHigh,SizeLow,Reserved0,Reserved1;
  [MarshalAs(UnmanagedType.ByValTStr,SizeConst=260)] public string Name;
  [MarshalAs(UnmanagedType.ByValTStr,SizeConst=14)] public string Alternate;
 }
 [DllImport("kernel32.dll",CharSet=CharSet.Unicode,SetLastError=true)] static extern IntPtr FindFirstFileW(string pattern,out LongFindData data);
 [DllImport("kernel32.dll",CharSet=CharSet.Unicode,SetLastError=true)] static extern bool FindNextFileW(IntPtr handle,out LongFindData data);
 [DllImport("kernel32.dll",SetLastError=true)] static extern bool FindClose(IntPtr handle);
 [DllImport("kernel32.dll",CharSet=CharSet.Unicode,SetLastError=true)] static extern uint GetFileAttributesW(string path);
 [DllImport("kernel32.dll",CharSet=CharSet.Unicode,SetLastError=true)] static extern bool CreateDirectoryW(string path,IntPtr security);
 [DllImport("kernel32.dll",CharSet=CharSet.Unicode,SetLastError=true)] static extern bool CopyFileW(string source,string destination,bool failIfExists);
 [DllImport("kernel32.dll",CharSet=CharSet.Unicode,SetLastError=true)] static extern Microsoft.Win32.SafeHandles.SafeFileHandle CreateFileW(string path,uint access,uint share,IntPtr security,uint disposition,uint flags,IntPtr template);
 static string ExtendedPath(string path){
  string full=Path.GetFullPath(path);
  Require(full.Length>=3&&full[1]==':'&&full[2]=='\\',"Local drive required for beta data");
  return @"\\?\"+full;
 }
 static void LongError(string operation,string relative,int error){throw new IOException(operation+" ("+error+"): "+relative,new System.ComponentModel.Win32Exception(error));}
 static uint LongPlain(string path,string relative){
  uint attrs=GetFileAttributesW(path);
  if(attrs==0xffffffff)LongError("Data attributes",relative,Marshal.GetLastWin32Error());
  Require((attrs&0x400)==0,"Linked data path rejected: "+relative);
  return attrs;
 }
 static string LongHash(string path,string relative){
  // OPEN_EXISTING, GENERIC_READ, FILE_SHARE_READ, no following reparse points.
  using(var handle=CreateFileW(path,0x80000000,1,IntPtr.Zero,3,0x00200000|0x08000000,IntPtr.Zero)){
   if(handle.IsInvalid)LongError("Data verification read",relative,Marshal.GetLastWin32Error());
   using(var stream=new FileStream(handle,FileAccess.Read))using(var sha=SHA256.Create())
    return Convert.ToBase64String(sha.ComputeHash(stream));
  }
 }
 static void CopyBetaDataLong(string source,string dest,string relative,HashSet<string> skip){
  Require((LongPlain(source,relative)&0x10)!=0,"Expected data directory");
  if(!CreateDirectoryW(dest,IntPtr.Zero)){
   int error=Marshal.GetLastWin32Error();if(error!=183)LongError("Data directory create",relative,error);
  }
  Require((LongPlain(dest,relative)&0x10)!=0,"Invalid staging directory");
  LongFindData data;IntPtr search=FindFirstFileW(source+@"\*",out data);
  if(search==new IntPtr(-1)){int error=Marshal.GetLastWin32Error();if(error==2)return;LongError("Data directory scan",relative,error);}
  try{
   do{
    string name=data.Name;if(name=="."||name=="..")continue;
    string rel=relative+name,s=source+@"\"+name,d=dest+@"\"+name;
    uint attrs=LongPlain(s,rel);
    if((attrs&0x10)!=0){CopyBetaDataLong(s,d,rel+"/",skip);continue;}
    if(skip.Contains(rel))continue;
    if(!CopyFileW(s,d,true))LongError("Data copy",rel,Marshal.GetLastWin32Error());
    Require(LongHash(s,rel)==LongHash(d,rel),"Beta data copy mismatch: "+rel);
   }while(FindNextFileW(search,out data));
   int last=Marshal.GetLastWin32Error();if(last!=18)LongError("Data directory scan",relative,last);
  }finally{FindClose(search);}
 }
 static void CopyBetaData(string source,string dest,string relative,HashSet<string> skip){
  CopyBetaDataLong(ExtendedPath(source),ExtendedPath(dest),relative,skip);
 }
 // Phase 8B scoped active-data reset. Explicitly NOT a complete handover:
 // migration/recovery backups, downloaded media and external files remain.
 // The pending marker contains no caller-supplied paths and is written only
 // after complete preflight and consent; interruption resumes idempotently.
 [DllImport("kernel32.dll",CharSet=CharSet.Unicode,SetLastError=true)] static extern bool DeleteFileW(string path);
 [DllImport("kernel32.dll",CharSet=CharSet.Unicode,SetLastError=true)] static extern bool RemoveDirectoryW(string path);
 sealed class ResetEntry{public string Path;public bool Directory;}
 static void PlanReset(string path,bool directory,List<ResetEntry> entries,int depth){
  uint attrs=GetFileAttributesW(path);
  if(attrs==0xffffffff){
   int error=Marshal.GetLastWin32Error();if(error==2||error==3)return;
   LongError("Reset attributes","reset target",error);
  }
  Require((attrs&0x400)==0&&((attrs&0x10)!=0)==directory,"Unsafe reset target");
  Require(depth<=128&&entries.Count<200000,"Reset traversal limit");
  if(directory){
   LongFindData data;IntPtr search=FindFirstFileW(path+@"\*",out data);
   if(search==new IntPtr(-1)){
    int error=Marshal.GetLastWin32Error();if(error!=2)LongError("Reset enumeration","reset directory",error);
   }else try{
    do{
     if(data.Name=="."||data.Name=="..")continue;
     PlanReset(path+@"\"+data.Name,(data.Attributes&0x10)!=0,entries,depth+1);
    }while(FindNextFileW(search,out data));
    int last=Marshal.GetLastWin32Error();if(last!=18)LongError("Reset enumeration","reset directory",last);
   }finally{FindClose(search);}
  }
  entries.Add(new ResetEntry{Path=path,Directory=directory});
 }
 const string ResetRequest="native-privacy-reset.request";
 static bool ConsumeResetRequest(string root){
  string path=Path.Combine(root,ResetRequest);
  Require(!Directory.Exists(path),"Invalid reset request");
  if(!File.Exists(path))return false;
  Plain(path);Require(new FileInfo(path).Length==7&&File.ReadAllText(path)=="confirm","Invalid reset request");
  File.Delete(path);return true;
 }
 const string ResetPending="native-privacy-reset.pending";
 const string ResetSchema="HOJA scoped active reset v1";
 static bool ResetPendingExists(string root){
  string pending=Path.Combine(root,ResetPending);
  Require(!Directory.Exists(pending),"Invalid reset pending marker");
  if(!File.Exists(pending))return false;
  Plain(pending);Require(new FileInfo(pending).Length==Encoding.ASCII.GetByteCount(ResetSchema)&&File.ReadAllText(pending)==ResetSchema,"Invalid reset pending marker");
  return true;
 }
 static void PrivacyReset(string root,Manifest inventory,NativeUpdateKernel kernel,string verificationKey,bool ci){
  if(ci){
   Require(Environment.GetEnvironmentVariable("GITHUB_ACTIONS")=="true","CI privacy reset only");
   string temp=Environment.GetEnvironmentVariable("RUNNER_TEMP"),local=Environment.GetEnvironmentVariable("LOCALAPPDATA");
   Require(!String.IsNullOrEmpty(temp)&&!String.IsNullOrEmpty(local)&&SamePath(Path.GetDirectoryName(local),temp)&&Regex.IsMatch(Path.GetFileName(local),@"\Anative-start-[a-f0-9]{32}\z"),"Disposable reset root required");
  }
  PortFree();Plain(root);Plain(LocalPath(root,"local"));Plain(LocalPath(root,"local/TeacherToolsLocal"));
  bool resume=ResetPendingExists(root);
  string pending=Path.Combine(root,ResetPending);
  Require(!File.Exists(LocalPath(root,"local/TeacherToolsLocal/backup-restore-journal.json")),"백업 복구 작업이 남아 있습니다. 먼저 기존 복구를 완료하세요.");
  var protectedPaths=new HashSet<string>(StringComparer.OrdinalIgnoreCase);
  foreach(Entry e in inventory.Files)protectedPaths.Add(e.Path);
  var entries=new List<ResetEntry>();
  string[] dirs={"native-profile","local/TeacherToolsLocal/book-reader-profile","local/TeacherToolsLocal/book-reader-sessions","migration-chrome-blobs","migration-edge-blobs"};
  string[] names={"school.json","weather-place.json","weather-cache.json","seating.json","coins.log","notice.log","photos.txt","photo-live-folder.txt","photo-picker-result.txt","display.txt","display-identity.txt","board-mode.json","board-window.json","native-mode-owner.json","native-open-existing.json","share-input.json","share-input-status.json","share-input-restart.json","share-input.log","share-input-error.log","audio-lab.json","neis-today.txt","weather-clock.txt","system-open.log"};
  var files=new List<string>{"native-auto-update.txt","native-manual-update.once",ResetRequest,"migration-chrome.json","migration-edge.json","migration-chrome.done","migration-edge.done","migration-chrome.attempt","migration-edge.attempt"};
  foreach(string name in names){
   string rel="local/TeacherToolsLocal/"+name;
   files.Add(rel);files.Add(rel+".tmp");files.Add(rel+".bak");files.Add(rel+".native-tmp");
  }
  // Preflight all paths before deleting any. No arbitrary target arguments,
  // no junctions/reparse points, and no manifest payload may be erased.
  foreach(string rel in dirs){
   foreach(string keep in protectedPaths)Require(!keep.StartsWith(rel+"/",StringComparison.OrdinalIgnoreCase)&&!keep.Equals(rel,StringComparison.OrdinalIgnoreCase),"Reset overlaps package inventory");
   PlanReset(ExtendedPath(LocalPath(root,rel)),true,entries,0);
  }
  foreach(string rel in files){
   Require(!protectedPaths.Contains(rel),"Reset overlaps package inventory");
   PlanReset(ExtendedPath(LocalPath(root,rel)),false,entries,0);
  }
  if(!resume){
   // Flush the fixed marker before any removal. A crash never causes a
   // partially reset board to start normally.
   using(var f=new FileStream(pending,FileMode.CreateNew,FileAccess.Write,FileShare.None)){
    byte[] raw=Encoding.ASCII.GetBytes(ResetSchema);f.Write(raw,0,raw.Length);f.Flush(true);
   }
  }
  int deleted=0;
  foreach(ResetEntry entry in entries){
   uint attrs=LongPlain(entry.Path,"reset target");
   Require(((attrs&0x10)!=0)==entry.Directory,"Reset target type changed");
   if(!(entry.Directory?RemoveDirectoryW(entry.Path):DeleteFileW(entry.Path)))LongError("Reset delete","reset target",Marshal.GetLastWin32Error());
   if(ci&&++deleted==1&&Environment.GetEnvironmentVariable("HOJA_CI_RESET_FAIL")=="kill-after-first-delete")Process.GetCurrentProcess().Kill();
  }
  foreach(string rel in dirs)Require(!Directory.Exists(LocalPath(root,rel))&&!File.Exists(LocalPath(root,rel)),"Reset directory remains");
  foreach(string rel in files)Require(!Directory.Exists(LocalPath(root,rel))&&!File.Exists(LocalPath(root,rel)),"Reset file remains");
  if(kernel.HasInstalledSnapshot)kernel.VerifyInstalledSnapshot(verificationKey);else Verify(root,inventory);
  File.WriteAllText(Path.Combine(root,"native-privacy-reset.result"),"PASS scoped active-profile reset; signed inventory preserved");
  Plain(pending);File.Delete(pending);
 }
 static void ReplaceBeta(string root,string package,string manifest,Manifest next,string backup){
  Plain(root);if(Directory.Exists(backup))Plain(backup);Require(!File.Exists(backup),"Invalid previous beta backup path.");
  Require(!File.Exists(Path.Combine(root,"native-current-signed.json"))&&!Directory.Exists(Path.Combine(root,"native-update-transaction")),"Signed or interrupted update requires separate recovery.");
  Require(!File.Exists(LocalPath(root,"local/TeacherToolsLocal/board-mode.json")),"Close the old beta normally before replacing.");
  var old=Load(Path.Combine(root,"manifest.json"),true);Verify(root,old);
  string payload=Path.Combine(package,"payload");Verify(payload,next);
  var skip=new HashSet<string>(StringComparer.OrdinalIgnoreCase){"Setup.exe","manifest.json"};
  foreach(Entry e in old.Files)skip.Add(e.Path);
  foreach(Entry e in next.Files)skip.Add(e.Path);
  string stage=Path.Combine(Path.GetDirectoryName(root),"r-"+Guid.NewGuid().ToString("N"));
  Dir(stage);
  try{
   CopyBetaData(root,stage,"",skip);
   foreach(Entry e in next.Files){
    string dest=LocalPath(stage,e.Path);Directory.CreateDirectory(Path.GetDirectoryName(dest));File.Copy(LocalPath(payload,e.Path),dest);
   }
   File.Copy(manifest,Path.Combine(stage,"manifest.json"));
   File.Copy(Application.ExecutablePath,Path.Combine(stage,"Setup.exe"));
   Verify(stage,next);
   PortFree();
   // Keep older recovery copies rather than blocking the second beta update.
   if(Directory.Exists(backup)){
    string archive=Path.Combine(Path.GetDirectoryName(root),"previous-beta-backup-"+DateTime.UtcNow.ToString("yyyyMMdd-HHmmss")+"-"+Guid.NewGuid().ToString("N"));
    Directory.Move(backup,archive);
   }
   Directory.Move(root,backup);
   try{Directory.Move(stage,root);}catch{Directory.Move(backup,root);throw;}
  }finally{
   // A failed stage is intentionally retained; never recursively delete a
   // copied profile that might contain user data. The original remains intact.
  }
 }
 // Legacy retirement is opt-in and reversible. Only the exact old install
 // and its dedicated processes/shortcuts are touched; media folders remain.
 sealed class LegacyRetirement{
  public string Original,Backup,ServerExport,Journal;
  public bool Committed;
  public void Persist(bool commit=false){
   var data=new Dictionary<string,object>{{"schema","legacy-retirement-v1"},{"original",Original},{"backup",Backup},{"links",Links},{"committed",commit||Committed}};
   byte[] bytes=JsonBytes(data);
   string temp=Journal+"."+Guid.NewGuid().ToString("N")+".tmp";
   using(var stream=new FileStream(temp,FileMode.CreateNew,FileAccess.Write,FileShare.None)){stream.Write(bytes,0,bytes.Length);stream.Flush(true);}
   if(File.Exists(Journal)){Plain(Journal);File.Replace(temp,Journal,null);}
   else File.Move(temp,Journal);
  }
  public void Complete(){Persist(true);Committed=true;try{File.Delete(Journal);}catch(IOException){}catch(UnauthorizedAccessException){}}
  public void ClearJournal(){if(File.Exists(Journal)){Plain(Journal);File.Delete(Journal);}}
  public List<string[]> Links=new List<string[]>();
  public void Restore(){
   if(Committed)return;
   if(Directory.Exists(Backup)&&!Directory.Exists(Original))Directory.Move(Backup,Original);
   foreach(var pair in Links)if(File.Exists(pair[1])&&!File.Exists(pair[0]))File.Move(pair[1],pair[0]);
  }
 }
 // The journal records intended moves before they occur. A process termination
 // may bypass finally; on the next setup invocation recover under pilot.lock.
 static bool RecoverLegacyJournal(string parent,string legacy,string root,bool ci){
  string journal=Path.Combine(parent,"legacy-retirement.pending.json");
  if(!File.Exists(journal))return false;
  Plain(journal);Require(new FileInfo(journal).Length<=65536,"Legacy recovery journal size");
  var data=new JavaScriptSerializer().Deserialize<Dictionary<string,object>>(File.ReadAllText(journal));
  Require(data!=null&&Text(data,"schema")=="legacy-retirement-v1"&&SamePath(Text(data,"original"),legacy),"Legacy recovery identity");
  string backup=Text(data,"backup");
  Require(!String.IsNullOrEmpty(backup)&&Path.IsPathRooted(backup),"Legacy backup identity");
  string backupBase=Path.GetDirectoryName(backup);
  Require(SamePath(Path.GetDirectoryName(backupBase),parent)&&Regex.IsMatch(Path.GetFileName(backupBase),@"\Alegacy-retired-[0-9]{8}-[0-9]{6}-[a-f0-9]{32}\z")&&Path.GetFileName(backup)=="TeacherToolsLocal","Legacy backup path");
  Plain(backupBase);
  var tx=new LegacyRetirement{Original=legacy,Backup=backup,Journal=journal,Committed=Convert.ToBoolean(data["committed"])};
  string[] folders=ci?new[]{Path.Combine(parent,"legacy-test-desktop"),Path.Combine(parent,"legacy-test-startup")}:
   new[]{Environment.GetFolderPath(Environment.SpecialFolder.DesktopDirectory),Environment.GetFolderPath(Environment.SpecialFolder.Startup)};
  foreach(object entry in (IEnumerable)data["links"]){
   var pair=new List<string>();foreach(object item in (IEnumerable)entry)pair.Add(item as string);
   Require(pair.Count==2&&!String.IsNullOrEmpty(pair[0])&&!String.IsNullOrEmpty(pair[1])&&Path.IsPathRooted(pair[0])&&Path.IsPathRooted(pair[1]),"Legacy shortcut journal entry");
   bool matched=false;
   for(int i=0;i<folders.Length;i++)if(!String.IsNullOrEmpty(folders[i])&&SamePath(Path.GetDirectoryName(pair[0]),folders[i])&&SamePath(Path.GetDirectoryName(pair[1]),Path.Combine(backupBase,"shortcuts-"+i))&&Path.GetFileName(pair[0])==Path.GetFileName(pair[1])&&Path.GetExtension(pair[0]).Equals(".lnk",StringComparison.OrdinalIgnoreCase))matched=true;
   Require(matched,"Legacy shortcut journal path");
   tx.Links.Add(pair.ToArray());
  }
  if(tx.Committed){Require(Directory.Exists(root)&&Directory.Exists(backup)&&!Directory.Exists(legacy),"Committed migration recovery identity");tx.ClearJournal();return false;}
  // Never overwrite either copy, and never move a live candidate.
  Require(Directory.Exists(legacy)!=Directory.Exists(backup),"Legacy recovery directory ambiguity");
  foreach(var pair in tx.Links){
   Require(File.Exists(pair[0])!=File.Exists(pair[1]),"Legacy recovery shortcut ambiguity");
   if(File.Exists(pair[0]))Plain(pair[0]);else Plain(pair[1]);
  }
  if(Directory.Exists(root)){
   PortFree();Plain(root);
   Require(Directory.Exists(backup),"Unexpected native installation during legacy recovery");
   string failed=Path.Combine(parent,"failed-migration-"+Guid.NewGuid().ToString("N"));
   Directory.Move(root,failed);
  }
  if(Directory.Exists(backup))Plain(backup);else Plain(legacy);
  tx.Restore();
  Require(LegacyPresent(legacy)&&!Directory.Exists(backup),"Legacy recovery readback");
  foreach(var pair in tx.Links)Require(File.Exists(pair[0])&&!File.Exists(pair[1]),"Legacy recovery shortcut readback");
  tx.ClearJournal();return true;
 }
 static bool LegacyPresent(string dir){
  if(!Directory.Exists(dir))return false;
  Plain(dir);
  return File.Exists(Path.Combine(dir,"server.ps1"))&&File.Exists(Path.Combine(dir,"runtime.ps1"))&&File.Exists(Path.Combine(dir,"dashboard.html"))&&File.Exists(Path.Combine(dir,"release.json"));
 }
 [DllImport("shell32.dll",SetLastError=true)] static extern IntPtr CommandLineToArgvW([MarshalAs(UnmanagedType.LPWStr)] string command,out int count);
 [DllImport("kernel32.dll")] static extern IntPtr LocalFree(IntPtr p);
 static string[] SplitCommand(string command){
  if(String.IsNullOrWhiteSpace(command))return new string[0];
  int count;IntPtr p=CommandLineToArgvW(command,out count);
  if(p==IntPtr.Zero)return new string[0];
  try{var a=new string[count];for(int i=0;i<count;i++)a[i]=Marshal.PtrToStringUni(Marshal.ReadIntPtr(p,i*IntPtr.Size));return a;}
  finally{LocalFree(p);}
 }
 static bool LegacyScript(string value,string dir,string extension){
  try{
   if(!Path.IsPathRooted(value))return false;
   string path=Path.GetFullPath(value);
   if(!String.Equals(Path.GetDirectoryName(path),dir,StringComparison.OrdinalIgnoreCase)||!String.Equals(Path.GetExtension(path),extension,StringComparison.OrdinalIgnoreCase)||!File.Exists(path))return false;
   Plain(path);return true;
  }catch(ArgumentException){return false;}catch(IOException){return false;}catch(UnauthorizedAccessException){return false;}
 }
 static int LegacyProcessKind(string name,string command,string dir){
  string[] a=SplitCommand(command);
  if(name.Equals("powershell.exe",StringComparison.OrdinalIgnoreCase)||name.Equals("pwsh.exe",StringComparison.OrdinalIgnoreCase)){
   for(int i=1;i+1<a.Length;i++)if(a[i].Equals("-File",StringComparison.OrdinalIgnoreCase)&&LegacyScript(a[i+1],dir,".ps1"))
    return SamePath(a[i+1],Path.Combine(dir,"server.ps1"))?3:1;
  }
  if(name.Equals("wscript.exe",StringComparison.OrdinalIgnoreCase)||name.Equals("cscript.exe",StringComparison.OrdinalIgnoreCase)){
   for(int i=1;i<a.Length;i++)if(LegacyScript(a[i],dir,".vbs"))return 1;
  }
  if(name.Equals("chrome.exe",StringComparison.OrdinalIgnoreCase)||name.Equals("msedge.exe",StringComparison.OrdinalIgnoreCase)){
   for(int i=1;i<a.Length;i++){
    string v=a[i],profile=null;
    if(v.StartsWith("--user-data-dir=",StringComparison.OrdinalIgnoreCase))profile=v.Substring(16);
    else if(v.Equals("--user-data-dir",StringComparison.OrdinalIgnoreCase)&&i+1<a.Length)profile=a[i+1];
    if(profile!=null&&(SamePath(profile,Path.Combine(dir,"ChromeProfile"))||SamePath(profile,Path.Combine(dir,"EdgeProfile"))))return 2;
   }
  }
  return 0;
 }
 static int LegacyKind(int pid,string dir){
  using(var query=new ManagementObjectSearcher("SELECT Name,CommandLine FROM Win32_Process WHERE ProcessId="+pid))
  using(var rows=query.Get())foreach(ManagementObject row in rows)using(row)
   return LegacyProcessKind(Convert.ToString(row["Name"]),Convert.ToString(row["CommandLine"]),dir);
  return 0;
 }
 static List<int[]> LegacyProcesses(string dir){
  var result=new List<int[]>();
  using(var query=new ManagementObjectSearcher("SELECT ProcessId,Name,CommandLine FROM Win32_Process WHERE Name='powershell.exe' OR Name='pwsh.exe' OR Name='wscript.exe' OR Name='cscript.exe' OR Name='chrome.exe' OR Name='msedge.exe'"))
  using(var rows=query.Get())foreach(ManagementObject row in rows)using(row){
   int kind=LegacyProcessKind(Convert.ToString(row["Name"]),Convert.ToString(row["CommandLine"]),dir);
   if(kind!=0)result.Add(new[]{kind,Convert.ToInt32(row["ProcessId"])});
  }
  result.Sort((a,b)=>a[0].CompareTo(b[0]));return result;
 }
 static bool LegacyLink(string file,string dir){
  Plain(file);var obj=new ShellLink();
  try{
   var link=(IShellLinkW)obj;
   ((System.Runtime.InteropServices.ComTypes.IPersistFile)obj).Load(file,0);
   var target=new StringBuilder(32768);var args=new StringBuilder(4096);var work=new StringBuilder(32768);
   link.GetPath(target,target.Capacity,IntPtr.Zero,4);link.GetArguments(args,args.Capacity);link.GetWorkingDirectory(work,work.Capacity);
   string exe=Path.GetFileName(target.ToString());
   return LegacyProcessKind(exe,"\""+target+"\" "+args,dir)!=0||LegacyScript(target.ToString(),dir,".cmd")||LegacyScript(target.ToString(),dir,".vbs");
  }finally{Marshal.FinalReleaseComObject(obj);}
 }
 // BUG-005 first gate: read only from the verified legacy server and compare
 // the export against the exact five legacy files. This is not a browser
 // profile migration. Do not retire the real installation at this stage.
 static readonly string[] LegacyServerFiles={"school.json","weather-place.json","seating.json","coins.log","notice.log"};
 static JavaScriptSerializer LegacyBackupSerializer(){return new JavaScriptSerializer(){MaxJsonLength=40*1024*1024,RecursionLimit=100};}
 static Dictionary<string,byte[]> ValidateLegacyExport(byte[] raw,string dir){
  Require(raw!=null&&raw.Length>0&&raw.Length<=40*1024*1024,"Legacy backup size");
  var serializer=LegacyBackupSerializer();
  var doc=serializer.Deserialize<Dictionary<string,object>>(new UTF8Encoding(false,true).GetString(raw).TrimStart('\uFEFF'));
  Require(doc!=null&&doc.Count==3&&Text(doc,"format")=="teacher-tools-server-files"&&doc.ContainsKey("version")&&doc["version"] is int&&(int)doc["version"]==1,"Legacy backup envelope");
  object value;Require(doc.TryGetValue("files",out value),"Legacy backup files missing");
  var files=value as Dictionary<string,object>;
  Require(files!=null&&files.Count<=LegacyServerFiles.Length,"Legacy backup files");
  var decoded=new Dictionary<string,byte[]>(StringComparer.Ordinal);long total=0;
  foreach(var pair in files){
   Require(Array.IndexOf(LegacyServerFiles,pair.Key)>=0&&pair.Value is string,"Legacy backup contains unknown file");
   byte[] bytes=Convert.FromBase64String((string)pair.Value);total+=bytes.LongLength;
   Require(bytes.Length<=16777216&&total<=25165824,"Legacy backup decoded size");
   string body=new UTF8Encoding(false,true).GetString(bytes).TrimStart('\uFEFF');
   if(pair.Key.EndsWith(".json",StringComparison.Ordinal))Require(serializer.DeserializeObject(body) is Dictionary<string,object>,"Legacy backup JSON object");
   else foreach(string line in body.Split('\n'))if(!String.IsNullOrWhiteSpace(line))Require(serializer.DeserializeObject(line.TrimStart('\uFEFF')) is Dictionary<string,object>,"Legacy backup log object");
   decoded.Add(pair.Key,bytes);
  }
  Plain(dir);
  foreach(string name in LegacyServerFiles){
   string path=Path.Combine(dir,name);byte[] bytes;
   bool exported=decoded.TryGetValue(name,out bytes);
   FileAttributes attr;
   try{attr=File.GetAttributes(path);}catch(FileNotFoundException){Require(!exported,"Legacy backup file disappeared: "+name);continue;}
   Require(exported&&(attr&(FileAttributes.Directory|FileAttributes.ReparsePoint))==0,"Legacy backup file mismatch: "+name);
   Require(new FileInfo(path).Length==bytes.LongLength&&Hash(path)==HashBytes(bytes),"Legacy data changed during backup: "+name);
  }
  return decoded;
 }
 static string PrepareLegacyServerBackup(string dir,string parent){
  int pid=ListenerPid();Require(LegacyKind(pid,dir)==3,"Legacy server ownership not verified");
  byte[] raw;
  using(var owner=Process.GetProcessById(pid)){
   IntPtr handle=owner.Handle;
   Require(!owner.HasExited&&LegacyKind(pid,dir)==3,"Legacy server exited");
   string origin="http://127.0.0.1:"+Port;
   var request=(HttpWebRequest)WebRequest.Create(origin+"/api/backup/export");
   request.Method="GET";request.Proxy=null;request.AllowAutoRedirect=false;request.Timeout=10000;request.ReadWriteTimeout=10000;
   request.Headers["Sec-Fetch-Site"]="same-origin";request.Headers["Origin"]=origin;
   using(var response=(HttpWebResponse)request.GetResponse()){
    Require(response.StatusCode==HttpStatusCode.OK&&response.ContentLength<=40*1024*1024,"Legacy backup response");
    using(var input=response.GetResponseStream())using(var output=new MemoryStream()){
     var buf=new byte[8192];int n;var timer=Stopwatch.StartNew();
     while((n=input.Read(buf,0,buf.Length))>0){Require(output.Length+n<=40*1024*1024&&timer.ElapsedMilliseconds<30000,"Legacy backup limit");output.Write(buf,0,n);}
     raw=output.ToArray();
    }
   }
   Require(!owner.HasExited&&ListenerPid()==pid&&LegacyKind(pid,dir)==3,"Legacy server changed during backup");
   ValidateLegacyExport(raw,dir);
  }
  string folder=Path.Combine(parent,"legacy-preflight-"+Guid.NewGuid().ToString("N"));Dir(folder);
  string path=Path.Combine(folder,"server-files.json");
  using(var stream=new FileStream(path,FileMode.CreateNew,FileAccess.Write,FileShare.None)){stream.Write(raw,0,raw.Length);stream.Flush(true);}
  Require(Hash(path)==HashBytes(raw),"Legacy backup readback mismatch");
  return path;
 }
 // Restore only through the exact owned native server, then independently
 // compare both the exported bytes and the actual destination files.
 static byte[] NativeBackupRequest(Process owner,string path,string method,byte[] body=null,string token=null){
  Require(path=="/api/backup/token"||path=="/api/backup/restore"||path=="/api/backup/export","Backup endpoint");
  Require(!owner.HasExited&&ListenerPid()==owner.Id,"Native backup server ownership");
  string origin="http://127.0.0.1:"+Port;
  var req=(HttpWebRequest)WebRequest.Create(origin+path);
  req.Method=method;req.Proxy=null;req.AllowAutoRedirect=false;req.Timeout=10000;req.ReadWriteTimeout=10000;
  req.Headers["Sec-Fetch-Site"]="same-origin";req.Headers["Origin"]=origin;
  if(token!=null)req.Headers["X-TT-Backup-Token"]=token;
  if(body!=null){req.ContentType="application/json";req.ContentLength=body.Length;using(var output=req.GetRequestStream())output.Write(body,0,body.Length);}
  byte[] raw;
  using(var res=(HttpWebResponse)req.GetResponse()){
   Require(res.StatusCode==HttpStatusCode.OK&&res.ContentLength<=40*1024*1024,"Native backup response");
   using(var input=res.GetResponseStream())using(var output=new MemoryStream()){
    var buf=new byte[8192];int n;var timer=Stopwatch.StartNew();
    while((n=input.Read(buf,0,buf.Length))>0){Require(output.Length+n<=40*1024*1024&&timer.ElapsedMilliseconds<30000,"Native backup limit");output.Write(buf,0,n);}
    raw=output.ToArray();
   }
  }
  Require(!owner.HasExited&&ListenerPid()==owner.Id,"Native backup server changed");
  return raw;
 }
 static void RestoreVerifiedLegacyServer(Process server,byte[] raw,string source,string destination){
  var expected=ValidateLegacyExport(raw,source);
  var serializer=LegacyBackupSerializer();
  var tokenDoc=serializer.Deserialize<Dictionary<string,object>>(Encoding.UTF8.GetString(NativeBackupRequest(server,"/api/backup/token","GET")));
  string token=Text(tokenDoc,"token");Require(token!=null&&Regex.IsMatch(token,@"\A[a-f0-9]{32}\z"),"Native backup token");
  var envelope=serializer.Deserialize<Dictionary<string,object>>(Encoding.UTF8.GetString(raw).TrimStart('\uFEFF'));
  envelope.Add("mode","with-students");
  byte[] body=Encoding.UTF8.GetBytes(serializer.Serialize(envelope));
  var response=serializer.Deserialize<Dictionary<string,object>>(Encoding.UTF8.GetString(NativeBackupRequest(server,"/api/backup/restore","POST",body,token)));
  Require(response!=null&&response.ContainsKey("ok")&&Object.Equals(response["ok"],true),"Native backup restore");
  var actual=ValidateLegacyExport(NativeBackupRequest(server,"/api/backup/export","GET"),destination);
  Require(expected.Count==actual.Count,"Native backup count mismatch");
  foreach(var item in expected){byte[] bytes;Require(actual.TryGetValue(item.Key,out bytes)&&HashBytes(item.Value)==HashBytes(bytes),"Native restore readback mismatch: "+item.Key);}
  ValidateLegacyExport(raw,source);
 }
 static void RestoreLegacyServer(Process server,string root,string source,string export,bool fixture){
  if(fixture)Require(Environment.GetEnvironmentVariable("GITHUB_ACTIONS")=="true","CI restore fixture");
  Plain(export);Require(new FileInfo(export).Length<=40*1024*1024,"Legacy export limit");
  byte[] raw=File.ReadAllBytes(export);
  if(fixture)Require(ValidateLegacyExport(raw,source).Count==LegacyServerFiles.Length,"Five-file migration fixture required");
  RestoreVerifiedLegacyServer(server,raw,source,LocalPath(root,"local/TeacherToolsLocal"));
  File.WriteAllText(Path.Combine(root,"native-legacy-server-restore.result"),fixture?"PASS five legacy server files exact restore and readback":"PASS available legacy server files exact restore and readback");
 }
 // Source selection and storage-only staging for the eventual native exporter.
 // Never start a browser against the original profile, or migrate login state.
 static string SelectLegacyBrowser(string dir){
  Plain(dir);
  var candidates=new List<string>();
  foreach(string name in new[]{"chrome","edge"}){
   string profile=Path.Combine(dir,name=="chrome"?"ChromeProfile":"EdgeProfile");
   if(!Directory.Exists(profile))continue;
   Plain(profile);
   string def=Path.Combine(profile,"Default");if(!Directory.Exists(def))continue;
   Plain(def);
   string local=Path.Combine(def,"Local Storage");
   if(Directory.Exists(local)){Plain(local);candidates.Add(name);}
  }
  string pin=Path.Combine(dir,"browser.txt");
  if(File.Exists(pin)){
   Plain(pin);Require(new FileInfo(pin).Length<=32,"Legacy browser preference size");
   string name=File.ReadAllText(pin).Trim();
   Require(candidates.Contains(name),"Pinned legacy browser storage missing or invalid");
   return name;
  }
  Require(candidates.Count==1,"Legacy browser storage missing or ambiguous");
  return candidates[0];
 }
 // Read-only staging feasibility: reject linked storage and over-budget
 // profiles before taking an old board offline. Recheck the closed copy later.
 static long EstimateMigrationStorage(string path,int depth,ref int count){
  Require(depth<=128&&++count<=200000,"Migration storage traversal limit");
  uint attrs=LongPlain(path,"migration storage");
  if((attrs&0x10)==0){
   LongFindData data;IntPtr file=FindFirstFileW(path,out data);
   if(file==new IntPtr(-1))LongError("Migration storage size","file",Marshal.GetLastWin32Error());
   try{return ((long)data.SizeHigh<<32)|data.SizeLow;}finally{FindClose(file);}
  }
  LongFindData entry;IntPtr search=FindFirstFileW(path+@"\*",out entry);
  if(search==new IntPtr(-1)){
   int error=Marshal.GetLastWin32Error();if(error==2)return 0;LongError("Migration storage scan","directory",error);
  }
  long size=0;
  try{
   do{
    if(entry.Name=="."||entry.Name=="..")continue;
    size=checked(size+EstimateMigrationStorage(path+@"\"+entry.Name,depth+1,ref count));
    Require(size<=4L*1024*1024*1024,"Migration storage exceeds staging safety limit");
   }while(FindNextFileW(search,out entry));
   int last=Marshal.GetLastWin32Error();if(last!=18)LongError("Migration storage scan","directory",last);
  }finally{FindClose(search);}
  return size;
 }
 static long PreflightMigrationStorage(string dir,string parent,string selected){
  string profile=Path.Combine(dir,selected=="chrome"?"ChromeProfile":"EdgeProfile","Default");Plain(profile);
  int count=0;long bytes=EstimateMigrationStorage(ExtendedPath(Path.Combine(profile,"Local Storage")),0,ref count);
  string idb=Path.Combine(profile,"IndexedDB");
  if(Directory.Exists(idb)){
   Plain(idb);
   foreach(string name in new[]{"http_127.0.0.1_17439.indexeddb.leveldb","http_127.0.0.1_17439.indexeddb.blob"}){
    string folder=Path.Combine(idb,name);
    if(Directory.Exists(folder))bytes=checked(bytes+EstimateMigrationStorage(ExtendedPath(folder),0,ref count));
    else Require(!File.Exists(folder),"Unexpected IndexedDB file");
   }
  }else Require(!File.Exists(idb),"Unexpected IndexedDB path");
  Require(bytes<=4L*1024*1024*1024,"Migration storage exceeds staging safety limit");
  // Raw staging + export + attached copy + imported profile, with free
  // reserve for program/temporary files. A conservative preflight, not a quota.
  long reserve=checked(bytes*5+512L*1024*1024);
  Require(new DriveInfo(Path.GetPathRoot(parent)).AvailableFreeSpace>=reserve,"기존 호자보드 자료 이전에 필요한 디스크 여유 공간이 부족합니다. 기존 자료는 변경하지 않았습니다.");
  return bytes;
 }
 static void RequireLegacyBrowserClosed(string dir){
  foreach(var proc in LegacyProcesses(dir))Require(proc[0]!=2,"Legacy browser must be closed before copying");
 }
 static string PrepareLegacyBrowserStage(string dir,string parent){
  RequireLegacyBrowserClosed(dir);
  string selected=SelectLegacyBrowser(dir);
  string profile=Path.Combine(dir,selected=="chrome"?"ChromeProfile":"EdgeProfile");
  string source=Path.Combine(profile,"Default");
  string stage=Path.Combine(parent,"m-"+Guid.NewGuid().ToString("N"));
  Require(!Directory.Exists(stage)&&!File.Exists(stage),"Browser staging already exists");
  Dir(stage);string target=Path.Combine(stage,"Default");Dir(target);
  var skip=new HashSet<string>(StringComparer.OrdinalIgnoreCase);
  CopyBetaData(Path.Combine(source,"Local Storage"),Path.Combine(target,"Local Storage"),"Local Storage/",skip);
  string idb=Path.Combine(source,"IndexedDB");
  if(Directory.Exists(idb)){
   Plain(idb);string dest=Path.Combine(target,"IndexedDB");Dir(dest);
   foreach(string name in new[]{"http_127.0.0.1_17439.indexeddb.leveldb","http_127.0.0.1_17439.indexeddb.blob"}){
    string folder=Path.Combine(idb,name);
    if(Directory.Exists(folder)){Plain(folder);CopyBetaData(folder,Path.Combine(dest,name),"IndexedDB/"+name+"/",skip);}
    else Require(!File.Exists(folder),"Unexpected IndexedDB file");
   }
  }
  RequireLegacyBrowserClosed(dir);
  File.WriteAllText(Path.Combine(stage,"source.txt"),selected,new UTF8Encoding(false));
  return stage;
 }
 static LegacyRetirement RetireLegacy(string dir,string parent,bool ci){
  Require(LegacyPresent(dir),"Legacy installation identity not verified");
  // Refuse an unrelated listener before moving links or terminating anything.
  bool busy=false;foreach(var ep in IPGlobalProperties.GetIPGlobalProperties().GetActiveTcpListeners())if(ep.Port==Port)busy=true;
  if(busy)Require(LegacyKind(ListenerPid(),dir)==3,"Port occupied by a different service; no changes made.");
  string baseBackup=Path.Combine(parent,"legacy-retired-"+DateTime.UtcNow.ToString("yyyyMMdd-HHmmss")+"-"+Guid.NewGuid().ToString("N"));
  Dir(baseBackup);
  var tx=new LegacyRetirement{Original=dir,Backup=Path.Combine(baseBackup,"TeacherToolsLocal"),Journal=Path.Combine(parent,"legacy-retirement.pending.json")};
  Require(!File.Exists(tx.Journal),"Unresolved legacy retirement journal");tx.Persist();
  try{
   string[] folders=ci?new[]{Path.Combine(parent,"legacy-test-desktop"),Path.Combine(parent,"legacy-test-startup")}:
    new[]{Environment.GetFolderPath(Environment.SpecialFolder.DesktopDirectory),Environment.GetFolderPath(Environment.SpecialFolder.Startup)};
   for(int i=0;i<folders.Length;i++){
    string folder=folders[i];if(String.IsNullOrEmpty(folder)||!Directory.Exists(folder))continue;
    Plain(folder);string saved=Path.Combine(baseBackup,"shortcuts-"+i);Dir(saved);
    foreach(string file in Directory.GetFiles(folder,"*.lnk")){
     if(!LegacyLink(file,dir))continue;
     string dest=Path.Combine(saved,Path.GetFileName(file));Require(!File.Exists(dest),"Legacy shortcut backup collision");tx.Links.Add(new[]{file,dest});tx.Persist();File.Move(file,dest);
    }
   }
   // Launchers first, then dedicated browser, then exact local server.
   for(int attempt=0;attempt<5;attempt++){
    var processes=LegacyProcesses(dir);if(processes.Count==0)break;
    foreach(var item in processes){
     try{using(var p=Process.GetProcessById(item[1])){
      IntPtr handle=p.Handle; // pin identity before rechecking the command line
      if(p.HasExited||LegacyKind(p.Id,dir)!=item[0])continue;
      if(item[0]==2&&p.CloseMainWindow()&&p.WaitForExit(1500))continue;
      if(!p.HasExited)p.Kill();
      Require(p.WaitForExit(10000),"Legacy process did not exit");
     }}catch(ArgumentException){}
    }
    Thread.Sleep(300);
   }
   Require(LegacyProcesses(dir).Count==0,"Legacy background process still active");
   PortFree();
   Directory.Move(dir,tx.Backup);
   if(ci&&Environment.GetEnvironmentVariable("GITHUB_ACTIONS")=="true"&&Environment.GetEnvironmentVariable("HOJA_CI_MIGRATION_FAIL")=="kill-after-retirement")Process.GetCurrentProcess().Kill();
   // The original directory is no longer executable from legacy shortcuts.
   // Never remove a teacher's original photos, videos or general browser data.
   File.WriteAllText(Path.Combine(baseBackup,"RESTORE.txt"),"Legacy HOJA was retired. After closing the native board, restore TeacherToolsLocal to "+dir+" and restore the saved shortcuts to their original folders if needed.",new UTF8Encoding(false));
   return tx;
  }catch{tx.Restore();tx.ClearJournal();throw;}
 }
 static void PortFree(){foreach(var ep in IPGlobalProperties.GetIPGlobalProperties().GetActiveTcpListeners())Require(ep.Port!=Port,"Port 17439 already in use. No existing process was stopped.");}
 static int ListenerPid(){
  using(var p=Process.Start(new ProcessStartInfo(Path.Combine(Environment.SystemDirectory,"netstat.exe"),"-ano -p TCP"){UseShellExecute=false,CreateNoWindow=true,RedirectStandardOutput=true})){
   string output=p.StandardOutput.ReadToEnd();p.WaitForExit();Require(p.ExitCode==0,"Listener lookup failed");
   var m=Regex.Matches(output,@"(?m)^\s*TCP\s+127\.0\.0\.1:17439\s+\S+\s+LISTENING\s+(\d+)\s*$");
   Require(m.Count==1,"Unexpected listener count");return Int32.Parse(m[0].Groups[1].Value);
  }
 }
 [StructLayout(LayoutKind.Sequential)] struct Basic {public long a,b;public uint Flags;public UIntPtr c,d;public uint e;public UIntPtr f;public uint g,h;}
 [StructLayout(LayoutKind.Sequential)] struct Io {public ulong a,b,c,d,e,f;}
 [StructLayout(LayoutKind.Sequential)] struct Extended {public Basic Basic;public Io Io;public UIntPtr a,b,c,d;}
 [DllImport("kernel32.dll",SetLastError=true)] static extern IntPtr CreateJobObject(IntPtr a,string n);
 [DllImport("kernel32.dll",SetLastError=true)] static extern bool SetInformationJobObject(IntPtr j,int c,ref Extended i,uint len);
 [DllImport("kernel32.dll",SetLastError=true)] static extern bool AssignProcessToJobObject(IntPtr j,IntPtr p);
 [DllImport("kernel32.dll")] static extern bool CloseHandle(IntPtr h);
 static Process Start(string root,string name,string args,IntPtr job,bool hidden){
  var i=new ProcessStartInfo(Path.Combine(root,"bin",name),args){UseShellExecute=false,CreateNoWindow=hidden,WorkingDirectory=root};
  i.EnvironmentVariables["LOCALAPPDATA"]=Path.Combine(root,"local");i.EnvironmentVariables["HOJA_LAB_ROOT"]=root;
  var p=Process.Start(i);
  if(p==null)throw new IOException("Child start failed");
  try{Require(AssignProcessToJobObject(job,p.Handle),"Child job assignment failed");return p;}
  catch{try{if(!p.HasExited)p.Kill();}finally{p.Dispose();}throw;}
 }
 static void Ready(Process p,string file,int timeout){
  var timer=Stopwatch.StartNew();
  while(!File.Exists(file)&&timer.ElapsedMilliseconds<timeout){Require(!p.HasExited,"Child exited: "+p.ProcessName);Thread.Sleep(100);}
  Require(!p.HasExited&&File.Exists(file),"Child readiness timeout");
 }
 static void Stop(Process p,string flag,int ms){
  if(p==null)return;
  try{if(!p.HasExited){File.WriteAllText(flag,"stop");if(!p.WaitForExit(ms)){p.Kill();p.WaitForExit(5000);}}}finally{p.Dispose();}
 }
 static void WriteFlag(string root,string name){File.WriteAllText(Path.Combine(root,name),"native-online-pilot");}
 static void ClearFlags(string root){
  foreach(string name in new[]{"native-launch.ready","native-launch.stop","native-launch.result","native-read-server.ready","native-read-server.stop","field-smoke.flag","field-manager-roster.pass","field-coin-smoke.trigger","field-presentation-smoke.trigger","field-book-live.flag","media-download-live.flag","field-provider-live.flag","field-audio-live.flag","field-system-live.flag","system-open-live.flag","field-transfer-live.flag","photo-picker-live.flag","neis-live.flag","field-manager-live.flag","book-state-fixture.flag","book-session-fixture.flag","book-bundle-fixture.flag","book-reader-process-fixture.flag","media-download-fixture.flag","neis-fixture.flag","audio-fixture.flag"}){
   string file=Path.Combine(root,name);if(File.Exists(file)){Plain(file);File.Delete(file);}
  }
 }
 static void Run(string root,bool ci,string mode,Action onReady=null,Action<Process> beforeBoard=null){
  PortFree();ClearFlags(root);
  bool crashTest=ci&&Environment.GetEnvironmentVariable("GITHUB_ACTIONS")=="true"&&Environment.GetEnvironmentVariable("HOJA_CI_BROWSER_CRASH")=="true";
  int firstBoardPid=0,serverPid=0;
  foreach(string name in new[]{"field-pilot.flag","field-online.flag","coin-write-fixture.flag","media-read-fixture.flag","media-write-fixture.flag"})WriteFlag(root,name);
  if(!ci)foreach(string name in new[]{"field-provider-live.flag","neis-live.flag","field-book-live.flag","field-audio-live.flag","field-system-live.flag","system-open-live.flag","photo-picker-live.flag","field-manager-live.flag","field-transfer-live.flag"})WriteFlag(root,name);
  // Normal installed candidate only: native worker still requires the
  // existing same-origin token and explicit user authorization.
  if(!ci)WriteFlag(root,"media-download-live.flag");
  IntPtr job=CreateJobObject(IntPtr.Zero,null);Require(job!=IntPtr.Zero,"Create owned job failed");
  Process server=null,board=null;
  try{
   var info=new Extended();info.Basic.Flags=0x2000;
   Require(SetInformationJobObject(job,9,ref info,(uint)Marshal.SizeOf(typeof(Extended))),"Job limits failed");
   server=Start(root,"HOJA-Native-Server.exe","--lab-coin-server",job,true);
   string sr=Path.Combine(root,"native-read-server.ready");Ready(server,sr,30000);
   Require(File.ReadAllText(sr).Trim()==server.Id.ToString()&&ListenerPid()==server.Id,"Server ownership mismatch");
   serverPid=server.Id;
   if(beforeBoard!=null)beforeBoard(server);
   string br=Path.Combine(root,"native-launch.ready"),stop=Path.Combine(root,"native-launch.stop");
   for(int attempt=0;attempt<2;attempt++){
    board=Start(root,"HOJA-Native-Launch-Lab.exe","--lab-launch "+mode,job,false);
    Ready(board,br,60000);
    string[] ready=File.ReadAllText(br).Trim().Split(' ');
    Require(ready.Length==3&&ready[0]==mode&&ready[1]==board.Id.ToString(),"Board ownership mismatch");
    if(attempt==0){firstBoardPid=board.Id;if(onReady!=null)onReady();}
    if(crashTest&&attempt==1){
     Require(board.Id!=firstBoardPid&&!server.HasExited&&ListenerPid()==serverPid,"Recovery did not retain owned server");
     File.WriteAllText(Path.Combine(root,"native-browser-recovery-test.result"),"PASS restarted board "+firstBoardPid+" -> "+board.Id+"; same server "+serverPid);
    }
    if(ci&&(!crashTest||attempt==1))File.WriteAllText(stop,"stop");
    var crashDeadline=Stopwatch.StartNew();
    while(!board.WaitForExit(200)){
     Require(!server.HasExited,"Owned server exited");
     if(crashTest)Require(crashDeadline.ElapsedMilliseconds<45000,"Browser crash test timeout");
    }
    if(board.ExitCode==0){Require(!crashTest||attempt==1,"Expected browser crash was not observed");break;}
    // Only the explicit browser-crash exit is eligible, never a startup,
    // integrity or user-requested shutdown failure. Reuse the same owned server.
    Require(board.ExitCode==21&&attempt==0&&!server.HasExited&&!File.Exists(stop),"Board failed");
    board.Dispose();board=null;
    foreach(string name in new[]{"native-launch.ready","native-launch.result","native-browser-shutdown.result"}){
     string file=Path.Combine(root,name);if(File.Exists(file)){Plain(file);File.Delete(file);}
    }
    try{File.AppendAllText(Path.Combine(root,"native-recovery.log"),DateTime.UtcNow.ToString("o")+" restarting board after browser crash"+Environment.NewLine);}catch(IOException){}catch(UnauthorizedAccessException){}
   }
  }finally{
   try{Stop(board,Path.Combine(root,"native-launch.stop"),15000);}
   finally{try{Stop(server,Path.Combine(root,"native-read-server.stop"),15000);}finally{CloseHandle(job);}}
  }
 }
 // Stable link name, isolated from existing legacy shortcuts until field approval.
 const string LinkName="호자보드 WebView2.lnk";
 // Use the Windows Shell Link interface directly, avoiding late-bound WScript
 // property setters. The file is loaded back before it becomes the live link.
 [ComImport,Guid("00021401-0000-0000-C000-000000000046")] class ShellLink {}
 [ComImport,Guid("000214F9-0000-0000-C000-000000000046"),InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
 interface IShellLinkW {
  void GetPath([Out,MarshalAs(UnmanagedType.LPWStr)] StringBuilder path,int count,IntPtr findData,uint flags);
  void GetIDList(out IntPtr pidl);
  void SetIDList(IntPtr pidl);
  void GetDescription([Out,MarshalAs(UnmanagedType.LPWStr)] StringBuilder name,int count);
  void SetDescription([MarshalAs(UnmanagedType.LPWStr)] string name);
  void GetWorkingDirectory([Out,MarshalAs(UnmanagedType.LPWStr)] StringBuilder dir,int count);
  void SetWorkingDirectory([MarshalAs(UnmanagedType.LPWStr)] string dir);
  void GetArguments([Out,MarshalAs(UnmanagedType.LPWStr)] StringBuilder args,int count);
  void SetArguments([MarshalAs(UnmanagedType.LPWStr)] string args);
  void GetHotkey(out short key);
  void SetHotkey(short key);
  void GetShowCmd(out int cmd);
  void SetShowCmd(int cmd);
  void GetIconLocation([Out,MarshalAs(UnmanagedType.LPWStr)] StringBuilder path,int count,out int index);
  void SetIconLocation([MarshalAs(UnmanagedType.LPWStr)] string path,int index);
  void SetRelativePath([MarshalAs(UnmanagedType.LPWStr)] string path,uint reserved);
  void Resolve(IntPtr hwnd,uint flags);
  void SetPath([MarshalAs(UnmanagedType.LPWStr)] string path);
 }
 static bool SamePath(string a,string b){
  return !String.IsNullOrWhiteSpace(a)&&Path.IsPathRooted(a)&&String.Equals(Path.GetFullPath(a).TrimEnd('\\','/'),Path.GetFullPath(b).TrimEnd('\\','/'),StringComparison.OrdinalIgnoreCase);
 }
 static void VerifyShortcut(string file,string exe,string root,bool verifyWork){
  Plain(file);var obj=new ShellLink();
  try{
   var link=(IShellLinkW)obj;
   ((System.Runtime.InteropServices.ComTypes.IPersistFile)obj).Load(Path.GetFullPath(file),0);
   var path=new StringBuilder(32768);var args=new StringBuilder(4096);var work=new StringBuilder(32768);
   link.GetPath(path,path.Capacity,IntPtr.Zero,4);
   link.GetArguments(args,args.Capacity);link.GetWorkingDirectory(work,work.Capacity);
   Require(SamePath(path.ToString(),exe)&&args.ToString()=="--start"&&(!verifyWork||SamePath(work.ToString(),root)),"Shortcut identity mismatch: "+path+" / "+args+" / "+work);
  }finally{Marshal.FinalReleaseComObject(obj);}
 }
 static void SetShortcut(string root,bool startup,bool enable,bool ci){
  string folder=ci?Path.Combine(root,"shortcut-test",startup?"startup":"desktop"):
   Environment.GetFolderPath(startup?Environment.SpecialFolder.Startup:Environment.SpecialFolder.DesktopDirectory);
  Require(!String.IsNullOrWhiteSpace(folder)&&Path.IsPathRooted(folder),"Shortcut folder missing");
  Dir(folder);
  string file=Path.Combine(folder,LinkName),exe=Path.Combine(root,"Setup.exe"),icon=LocalPath(root,"local/TeacherToolsLocal/hoja.ico");
  Plain(exe);Plain(icon);
  if(File.Exists(file)){
   VerifyShortcut(file,exe,root,false);
   if(!enable){File.Delete(file);return;}
  }else if(!enable)return;
  string temp=Path.Combine(folder,"hoja-"+Guid.NewGuid().ToString("N")+".lnk");
  try{
   var obj=new ShellLink();
   try{
    var link=(IShellLinkW)obj;
    link.SetPath(exe);link.SetArguments("--start");link.SetWorkingDirectory(root);link.SetIconLocation(icon,0);
    link.SetDescription("호자보드 WebView2");link.SetShowCmd(1);
    ((System.Runtime.InteropServices.ComTypes.IPersistFile)obj).Save(temp,true);
   }finally{Marshal.FinalReleaseComObject(obj);}
   VerifyShortcut(temp,exe,root,true);
   if(File.Exists(file))File.Replace(temp,file,null);else File.Move(temp,file);
   VerifyShortcut(file,exe,root,true);
  }finally{if(File.Exists(temp))File.Delete(temp);}
 }
 // Use the actual installer staging implementation with a real browser-created
 // fixture profile, rather than merely synthetic storage files.
 static int CiStageBrowser(){
  try{
   string lab=Path.GetFullPath(Environment.GetEnvironmentVariable("HOJA_LAB_ROOT"));
   string temp=Path.GetFullPath(Environment.GetEnvironmentVariable("RUNNER_TEMP")).TrimEnd(Path.DirectorySeparatorChar)+Path.DirectorySeparatorChar;
   Require(lab.StartsWith(temp,StringComparison.OrdinalIgnoreCase)&&Path.GetFileName(lab).StartsWith("hoja-webview-lab-",StringComparison.Ordinal),"Disposable staging lab");
   Require(SamePath(Environment.GetEnvironmentVariable("LOCALAPPDATA"),Path.Combine(lab,"local")),"Disposable local profile");
   Plain(lab);
   string source=Path.Combine(lab,"migration-legacy");
   Plain(source);
   string parent=Path.Combine(Path.GetDirectoryName(Path.GetDirectoryName(lab)),ParentName);Dir(parent);
   string stage=PrepareLegacyBrowserStage(source,parent);
   Console.WriteLine(stage);
   File.WriteAllText(Path.Combine(lab,"ci-real-browser-stage.result"),stage,new UTF8Encoding(false));
   return 0;
  }catch(Exception e){Console.Error.WriteLine("CI staging failed: "+e.GetType().Name+": "+e.Message);return 1;}
 }
 // Import controller for the disposable CI lab. The ordinary installer
 // remains on the read-only preflight path until this combined gate passes.
 static int CiImportBrowser(string source){
  try{
   Require(source=="chrome"||source=="edge","Browser source");
   string lab=Path.GetFullPath(Environment.GetEnvironmentVariable("HOJA_LAB_ROOT"));
   string temp=Path.GetFullPath(Environment.GetEnvironmentVariable("RUNNER_TEMP")).TrimEnd(Path.DirectorySeparatorChar)+Path.DirectorySeparatorChar;
   Require(lab.StartsWith(temp,StringComparison.OrdinalIgnoreCase)&&Path.GetFileName(lab).StartsWith("hoja-webview-lab-",StringComparison.Ordinal),"Disposable import lab");
   Require(SamePath(Environment.GetEnvironmentVariable("LOCALAPPDATA"),Path.Combine(lab,"local")),"Disposable local profile");
   Plain(lab);
   string package=Path.GetFullPath(AppDomain.CurrentDomain.BaseDirectory);Plain(package);
   var manifest=Load(Path.Combine(package,"manifest.json"));
   Verify(lab,manifest);
   ImportAndPromote(lab,source);
   return 0;
  }catch(Exception e){Console.Error.WriteLine("CI import failed: "+e.GetType().Name+": "+e.Message);return 1;}
 }
 static void ImportAndPromote(string lab,string source,string transaction=null){
   Require(source=="chrome"||source=="edge","Browser source");
   string host=Path.Combine(lab,"bin","HOJA-Migration.exe");Plain(host);
   string snapshot=Path.Combine(lab,"migration-"+source+".json"),marker=Path.Combine(lab,"migration-"+source+".done");
   string result=Path.Combine(lab,"native-launch.result"),shutdown=Path.Combine(lab,"native-browser-shutdown.result");
   Plain(snapshot);Require(new FileInfo(snapshot).Length<=32L*1024*1024,"Import envelope size");
   Require(!File.Exists(marker)&&!File.Exists(result)&&!File.Exists(shutdown)&&!File.Exists(Path.Combine(lab,"native-launch.ready")),"Stale import receipt");
   string before=Hash(snapshot);
   int server=ListenerPid();
   string serverReady=Path.Combine(lab,"native-read-server.ready");Plain(serverReady);
   Require(File.ReadAllText(serverReady).Trim()==server.ToString(),"Import server identity");
   IntPtr job=CreateJobObject(IntPtr.Zero,null);Require(job!=IntPtr.Zero,"Import job");
   Process child=null;
   try{
    var info=new Extended();info.Basic.Flags=0x2000;
    Require(SetInformationJobObject(job,9,ref info,(uint)Marshal.SizeOf(typeof(Extended))),"Import job limits");
    var start=new ProcessStartInfo(host,"--lab-launch-import window "+source){UseShellExecute=false,WorkingDirectory=lab};
    start.EnvironmentVariables["HOJA_LAB_ROOT"]=lab;start.EnvironmentVariables["LOCALAPPDATA"]=Path.Combine(lab,"local");
    start.EnvironmentVariables.Remove("HOJA_MIGRATION_TRANSACTION");if(transaction!=null){start.EnvironmentVariables["HOJA_MIGRATION_TRANSACTION"]=transaction;start.EnvironmentVariables.Remove("GITHUB_ACTIONS");}
    child=Process.Start(start);
    Require(child!=null&&AssignProcessToJobObject(job,child.Handle),"Import child ownership");
    Require(child.WaitForExit(180000)&&child.ExitCode==0,"Generic import child failed");
    Plain(marker);Plain(result);Plain(shutdown);
    Require(File.ReadAllText(result).Trim()=="PASS import-only exact storage readback"&&File.ReadAllText(shutdown).Trim()=="PASS owned WebView2 browser exited","Generic import evidence");
    string profile=File.ReadAllText(marker).Trim();
    Require(Regex.IsMatch(profile,@"\A"+(source=="chrome"?"mc-":"me-")+@"[a-f0-9]{32}\z"),"Imported profile identity");
    Plain(Path.Combine(lab,profile));
    Require(Hash(snapshot)==before&&ListenerPid()==server&&!File.Exists(Path.Combine(lab,"native-launch.ready")),"Import altered source or server");
    // Never replace a populated destination. The disposable test harness
    // preserves its prior smoke profile outside this path before invoking us.
    string staged=Path.Combine(lab,profile),normal=Path.Combine(lab,"native-profile");
    Require(!Directory.Exists(normal)&&!File.Exists(normal),"Ordinary profile already exists; refusing promotion");
    child.Dispose();child=null;
    Directory.Move(staged,normal);
    foreach(string receipt in new[]{result,shutdown}){Plain(receipt);File.Delete(receipt);}
    start=new ProcessStartInfo(host,"--lab-launch-verify-promoted window "+source){UseShellExecute=false,WorkingDirectory=lab};
    start.EnvironmentVariables["HOJA_LAB_ROOT"]=lab;start.EnvironmentVariables["LOCALAPPDATA"]=Path.Combine(lab,"local");
    start.EnvironmentVariables.Remove("HOJA_MIGRATION_TRANSACTION");if(transaction!=null){start.EnvironmentVariables["HOJA_MIGRATION_TRANSACTION"]=transaction;start.EnvironmentVariables.Remove("GITHUB_ACTIONS");}
    child=Process.Start(start);
    Require(child!=null&&AssignProcessToJobObject(job,child.Handle),"Promoted verification child ownership");
    Require(child.WaitForExit(180000)&&child.ExitCode==0,"Promoted profile verification failed");
    Plain(result);Plain(shutdown);
    Require(File.ReadAllText(result).Trim()=="PASS promoted profile exact storage readback"&&File.ReadAllText(shutdown).Trim()=="PASS owned WebView2 browser exited","Promoted profile evidence");
    Require(Directory.Exists(normal)&&!Directory.Exists(staged)&&File.ReadAllText(marker).Trim()==profile&&Hash(snapshot)==before&&ListenerPid()==server&&!File.Exists(Path.Combine(lab,"native-launch.ready")),"Promoted profile changed source or server");
    File.WriteAllText(Path.Combine(lab,"ci-installer-import-"+source+".result"),"PASS installer-controlled import and promotion "+source,new UTF8Encoding(false));
   }finally{
    if(child!=null){try{if(!child.HasExited){child.Kill();child.WaitForExit(5000);}}finally{child.Dispose();}}
    CloseHandle(job);
   }
 }
 // CI gate for the actual package-contained exporter, with no browser or
 // executable path supplied by the caller. Keep source and output isolated.
 static string FindLegacyBrowser(string source){
  Require(source=="chrome"||source=="edge","Legacy browser identity");
  string relative=source=="chrome"?Path.Combine("Google","Chrome","Application","chrome.exe"):Path.Combine("Microsoft","Edge","Application","msedge.exe");
  foreach(string basePath in new[]{Environment.GetFolderPath(Environment.SpecialFolder.ProgramFilesX86),Environment.GetFolderPath(Environment.SpecialFolder.ProgramFiles),Environment.GetFolderPath(Environment.SpecialFolder.LocalApplicationData)}){
   if(String.IsNullOrEmpty(basePath))continue;
   string exe=Path.Combine(basePath,relative);
   if(File.Exists(exe)){Plain(exe);return exe;}
  }
  throw new IOException("기존 호자보드에서 사용한 브라우저를 찾을 수 없습니다.");
 }
 static int CiExportBrowser(string source){
  try{
   Require(source=="chrome"||source=="edge","Browser source");
   string lab=Path.GetFullPath(Environment.GetEnvironmentVariable("HOJA_LAB_ROOT"));
   string temp=Path.GetFullPath(Environment.GetEnvironmentVariable("RUNNER_TEMP")).TrimEnd(Path.DirectorySeparatorChar)+Path.DirectorySeparatorChar;
   Require(lab.StartsWith(temp,StringComparison.OrdinalIgnoreCase)&&Path.GetFileName(lab).StartsWith("hoja-webview-lab-",StringComparison.Ordinal),"Disposable export lab");
   Require(SamePath(Environment.GetEnvironmentVariable("LOCALAPPDATA"),Path.Combine(lab,"local")),"Disposable local profile");
   Plain(lab);
   string package=Path.GetFullPath(AppDomain.CurrentDomain.BaseDirectory);Plain(package);
   var manifest=Load(Path.Combine(package,"manifest.json"));Verify(lab,manifest);
   string receipt=Path.Combine(lab,"ci-real-browser-stage.result");Plain(receipt);
   Require(new FileInfo(receipt).Length<=4096,"Staging receipt size");
   string stage=Path.GetFullPath(File.ReadAllText(receipt).Trim());
   string parent=Path.Combine(Path.GetDirectoryName(Path.GetDirectoryName(lab)),ParentName);
   Require(SamePath(Path.GetDirectoryName(stage),parent)&&Regex.IsMatch(Path.GetFileName(stage),@"\Am-[a-f0-9]{32}\z"),"Staged browser path");
   Plain(parent);Plain(stage);
   string pin=Path.Combine(stage,"source.txt");Plain(pin);Require(new FileInfo(pin).Length<=32&&File.ReadAllText(pin).Trim()==source,"Staged browser identity");
   ExportStagedBrowser(lab,stage,source);
   return 0;
  }catch(Exception e){Console.Error.WriteLine("CI export failed: "+e.GetType().Name+": "+e.Message);return 1;}
 }
 static string ExportStagedBrowser(string lab,string stage,string source,string transaction=null){
   Require(source=="chrome"||source=="edge","Browser source");
   string parent=Path.GetDirectoryName(stage);Plain(parent);Plain(stage);
   Require(Path.GetFileName(parent)==ParentName&&Regex.IsMatch(Path.GetFileName(stage),@"\Am-[a-f0-9]{32}\z"),"Staged export identity");
   string pin=Path.Combine(stage,"source.txt");Plain(pin);Require(new FileInfo(pin).Length<=32&&File.ReadAllText(pin).Trim()==source,"Staged export pin");
   string output=Path.Combine(parent,"e-"+Path.GetFileName(stage).Substring(2));
   Require(!Directory.Exists(output)&&!File.Exists(output),"Export output already exists");
   string exe=FindLegacyBrowser(source);
   string helper=Path.Combine(lab,"bin","HOJA-Legacy-Export.exe");Plain(helper);
   string args=source+" \""+exe+"\" \""+stage+"\" \""+output+"\"";
   IntPtr job=CreateJobObject(IntPtr.Zero,null);Require(job!=IntPtr.Zero,"Export job");
   Process child=null;
   try{
    var info=new Extended();info.Basic.Flags=0x2000;
    Require(SetInformationJobObject(job,9,ref info,(uint)Marshal.SizeOf(typeof(Extended))),"Export job limits");
    // Drain both pipes concurrently: a failed hidden exporter previously
    // lost the actual error and a noisy child must not deadlock its parent.
    var start=new ProcessStartInfo(helper,args){UseShellExecute=false,CreateNoWindow=true,WorkingDirectory=lab,RedirectStandardOutput=true,RedirectStandardError=true};
    start.EnvironmentVariables.Remove("HOJA_MIGRATION_TRANSACTION");if(transaction!=null){start.EnvironmentVariables["HOJA_MIGRATION_TRANSACTION"]=transaction;start.EnvironmentVariables.Remove("GITHUB_ACTIONS");}
    var diagnostic=new StringBuilder();var diagnosticLock=new object();
    Action<string> collect=line=>{
     if(String.IsNullOrEmpty(line))return;
     // The helper emits phase/error summaries only. Bound stored diagnostics.
     lock(diagnosticLock){int remaining=4096-diagnostic.Length;if(remaining>0)diagnostic.AppendLine(line.Substring(0,Math.Min(line.Length,Math.Max(0,remaining-2))));}
    };
    child=new Process(){StartInfo=start};
    child.OutputDataReceived+=(sender,e)=>collect(e.Data);
    child.ErrorDataReceived+=(sender,e)=>collect(e.Data);
    Require(child.Start(),"Export child start");
    Require(AssignProcessToJobObject(job,child.Handle),"Export child ownership");
    child.BeginOutputReadLine();child.BeginErrorReadLine();
    Require(child.WaitForExit(240000),"Native export child timeout");
    child.WaitForExit(); // drain asynchronous pipe events after confirmed exit
    string report;lock(diagnosticLock)report=diagnostic.ToString().Trim();
    if(Environment.GetEnvironmentVariable("GITHUB_ACTIONS")=="true"&&report.Length>0)Console.Error.WriteLine(report);
    Require(child.ExitCode==0,"Native export child failed (exit "+child.ExitCode+"): "+(Environment.GetEnvironmentVariable("GITHUB_ACTIONS")=="true"?report:"기존 브라우저 자료 내보내기를 완료하지 못했습니다."));
    Plain(output);
    string snapshot=Path.Combine(output,"snapshot.json"),chunks=Path.Combine(output,"blobs");Plain(snapshot);Plain(chunks);
    Require(new FileInfo(snapshot).Length>0&&new FileInfo(snapshot).Length<=32L*1024*1024,"Native export envelope size");
    long total=0;int count=0;
    foreach(string file in Directory.GetFiles(chunks)){
     Plain(file);Require(Regex.IsMatch(Path.GetFileName(file),@"\A[a-f0-9]{64}\.bin\z")&&Hash(file)==Path.GetFileNameWithoutExtension(file),"Export chunk identity");
     long size=new FileInfo(file).Length;Require(size>0&&size<=4*1024*1024&&++count<=4096&&(total+=size)<=1024L*1024*1024,"Export chunk limits");
    }
    Require(Directory.GetDirectories(chunks).Length==0,"Unexpected export subdirectory");
    File.WriteAllText(Path.Combine(lab,"ci-installer-export-"+source+".result"),"PASS installer-controlled export "+source,new UTF8Encoding(false));
   }finally{
    if(child!=null){try{if(!child.HasExited){child.Kill();child.WaitForExit(5000);}}finally{child.Dispose();}}
    CloseHandle(job);
   }
   return output;
 }
 static void AttachBrowserExport(string root,string source,string output){
  string snapshot=Path.Combine(output,"snapshot.json"),chunks=Path.Combine(output,"blobs");Plain(snapshot);Plain(chunks);
  string target=Path.Combine(root,"migration-"+source+".json"),targetChunks=Path.Combine(root,"migration-"+source+"-blobs");
  Require(!File.Exists(target)&&!Directory.Exists(target)&&!File.Exists(targetChunks)&&!Directory.Exists(targetChunks),"Existing migration export");
  File.Copy(snapshot,target);Require(Hash(snapshot)==Hash(target),"Snapshot copy mismatch");
  Dir(targetChunks);
  foreach(string file in Directory.GetFiles(chunks)){
   Plain(file);string name=Path.GetFileName(file);Require(Regex.IsMatch(name,@"\A[a-f0-9]{64}\.bin\z"),"Export chunk filename");
   string dest=Path.Combine(targetChunks,name);File.Copy(file,dest);Require(Hash(dest)==Path.GetFileNameWithoutExtension(name),"Export chunk copy mismatch");
  }
 }
 [DllImport("user32.dll")] static extern uint GetWindowThreadProcessId(IntPtr h,out uint pid);
 static bool SignalExistingBoard(string root){
  try{
   Plain(root);string runtime=LocalPath(root,"local/TeacherToolsLocal"),mode=Path.Combine(runtime,"board-mode.json"),proof=Path.Combine(runtime,"native-mode-owner.json");
   Plain(runtime);Plain(mode);Plain(proof);
   if(new FileInfo(mode).Length>8192||new FileInfo(proof).Length>8192)return false;
   double age=(DateTime.UtcNow-File.GetLastWriteTimeUtc(mode)).TotalSeconds;if(age< -2||age>5)return false;
   string raw=File.ReadAllText(mode);if(raw!=File.ReadAllText(proof))return false;
   var data=new JavaScriptSerializer().Deserialize<Dictionary<string,object>>(raw);
   int pid=Convert.ToInt32(data["pid"]);long window=Convert.ToInt64(data["window"]);
   string release=Text(data,"release");
   if((Text(data,"mode")!="window"&&Text(data,"mode")!="wallpaper")||pid<=0||window<=0||!Regex.IsMatch(release??"",@"\A[0-9-]+-V[0-9.]+-STABLE-PILOT\z"))return false;
   uint actual;if(GetWindowThreadProcessId(new IntPtr(window),out actual)==0||actual!=(uint)pid)return false;
   using(var proc=Process.GetProcessById(pid)){
    var handle=proc.Handle;
    if(proc.HasExited||!SamePath(proc.MainModule.FileName,Path.Combine(root,"bin","HOJA-Native-Launch-Lab.exe")))return false;
    var doc=new Dictionary<string,object>{{"pid",pid},{"window",window},{"release",release},{"startTicks",proc.StartTime.ToUniversalTime().Ticks.ToString()},{"issuedTicks",DateTime.UtcNow.Ticks.ToString()}};
    string file=Path.Combine(runtime,"native-open-existing.json"),temp=file+"."+Guid.NewGuid().ToString("N")+".tmp";
    try{File.WriteAllBytes(temp,JsonBytes(doc));if(File.Exists(file)){Plain(file);File.Replace(temp,file,null);}else File.Move(temp,file);}
    finally{if(File.Exists(temp))File.Delete(temp);}
    return true;
   }
  }catch(Exception){return false;}
 }
 [STAThread] static int Main(string[] args){
  if(args.Length==2&&args[0]=="--ci-export-browser"&&Environment.GetEnvironmentVariable("GITHUB_ACTIONS")=="true")return CiExportBrowser(args[1]);
  if(args.Length==2&&args[0]=="--ci-import-browser"&&Environment.GetEnvironmentVariable("GITHUB_ACTIONS")=="true")return CiImportBrowser(args[1]);
  if(args.Length==1&&args[0]=="--ci-stage-browser"&&Environment.GetEnvironmentVariable("GITHUB_ACTIONS")=="true")return CiStageBrowser();
  bool ci=args.Length==2&&args[0]=="--ci-smoke"&&(args[1]=="window"||args[1]=="wallpaper")&&Environment.GetEnvironmentVariable("GITHUB_ACTIONS")=="true";
  bool ciUpdate=args.Length==1&&args[0]=="--ci-update-cycle"&&Environment.GetEnvironmentVariable("GITHUB_ACTIONS")=="true";
  bool ciReset=args.Length==1&&args[0]=="--ci-privacy-reset"&&Environment.GetEnvironmentVariable("GITHUB_ACTIONS")=="true";
  bool userReset=args.Length==1&&args[0]=="--privacy-reset";
  bool ciInstalled=args.Length==2&&args[0]=="--ci-installed"&&(args[1]=="window"||args[1]=="wallpaper")&&Environment.GetEnvironmentVariable("GITHUB_ACTIONS")=="true";
  bool ciShortcut=args.Length==2&&args[0]=="--ci-shortcuts"&&(args[1]=="on"||args[1]=="off"||args[1]=="verify-desktop"||args[1]=="verify-startup")&&Environment.GetEnvironmentVariable("GITHUB_ACTIONS")=="true";
  bool shortcut=args.Length==1&&(args[0]=="--autostart-on"||args[0]=="--autostart-off");
  bool selectDisplay=args.Length==1&&args[0]=="--select-display";
  bool ciReplace=args.Length==1&&args[0]=="--ci-replace-beta"&&Environment.GetEnvironmentVariable("GITHUB_ACTIONS")=="true";
  bool replaceBeta=args.Length==1&&args[0]=="--replace-beta";
  bool ciDoubleClick=args.Length==0&&Environment.GetEnvironmentVariable("GITHUB_ACTIONS")=="true"&&Environment.GetEnvironmentVariable("HOJA_CI_SETUP_DOUBLECLICK")=="true";
  // Explicit installed-only manual update, using the same signed feed and
  // transaction as automatic startup. It never updates a running board.
  bool manualUpdate=args.Length==1&&args[0]=="--manual-update";
  bool installed=ciInstalled||ciShortcut||ciReset||userReset||shortcut||selectDisplay||manualUpdate||(args.Length==1&&args[0]=="--start");
  if(!ci&&!ciUpdate&&!installed&&!ciReplace&&!replaceBeta&&args.Length!=0)return 2;
  string root=null;LegacyRetirement legacyTx=null;
  try{
   string package=Path.GetFullPath(AppDomain.CurrentDomain.BaseDirectory).TrimEnd(Path.DirectorySeparatorChar);
   string manifest=Path.Combine(package,"manifest.json");Plain(package);var m=Load(manifest);
   string local=Environment.GetEnvironmentVariable("LOCALAPPDATA");Require(!String.IsNullOrEmpty(local)&&Path.IsPathRooted(local),"Missing local profile");
   local=Path.GetFullPath(local);Dir(local);string parent=Path.Combine(local,ParentName);Dir(parent);
   root=Path.Combine(parent,InstallName);
   if(args.Length==0&&String.Equals(package,root,StringComparison.OrdinalIgnoreCase))installed=true;
   Require(!installed||String.Equals(package,root,StringComparison.OrdinalIgnoreCase),"Wrong installed start location");
   FileStream guard;
   try{guard=new FileStream(Path.Combine(parent,"pilot.lock"),FileMode.OpenOrCreate,FileAccess.ReadWrite,FileShare.None);}
   catch(IOException e){
    int win32=Marshal.GetHRForException(e)&0xffff;
    if(win32!=32&&win32!=33)throw;
    if(installed&&!ciReset&&!userReset&&!manualUpdate&&!shortcut&&!selectDisplay&&!ciShortcut&&!ciInstalled&&SignalExistingBoard(root))return 0;
    throw new IOException("호자보드가 이미 실행 중이거나 설치·업데이트 중입니다. 실행 중인 작업을 완료한 후 다시 시도하세요.");
   }
   using(guard){
    bool fresh=false;
    string fullBrowserStage=null,fullBrowserSource=null;
    try{
    string legacy=Path.Combine(local,"TeacherToolsLocal");
    if(RecoverLegacyJournal(parent,legacy,root,ciDoubleClick||ci||ciInstalled||ciShortcut||ciReset||ciReplace)){
     if(!ciDoubleClick&&!ci&&!ciInstalled&&!ciShortcut&&!ciReset&&!ciReplace)MessageBox.Show("중단된 이전 작업을 복구했습니다. 기존 호자보드를 다시 실행한 뒤 설치를 재시도하세요.","호자보드 이전 복구",MessageBoxButtons.OK,MessageBoxIcon.Information);
     return 0;
    }
    bool migrateLegacy=!installed&&(args.Length==0||replaceBeta)&&LegacyPresent(legacy);
    if(migrateLegacy){
     // Two populated installations are not a fresh migration. Do not stop,
     // retire, export over or silently choose either version's classroom data.
     string priorNative=Path.Combine(parent,"previous-beta-backup");
     Require(!Directory.Exists(root)&&!File.Exists(root)&&!Directory.Exists(priorNative)&&!File.Exists(priorNative),"기존 WebView2 호자보드 또는 복구 백업이 있습니다. 두 버전의 자료를 보존하기 위해 자동 이전을 중단합니다.");
     Verify(Path.Combine(package,"payload"),m);
     // Resolve the exact browser before any server export, shortcut retirement
     // or process shutdown. Recheck after retirement, never silently switch.
     string selectedBrowser=SelectLegacyBrowser(legacy);
     PreflightMigrationStorage(legacy,parent,selectedBrowser);
     if(!ciDoubleClick){
      FindLegacyBrowser(selectedBrowser);
      if(MessageBox.Show("기존 호자보드 자료를 WebView2판으로 이전할까요?\n먼저 수업을 종료하고 저장을 마친 뒤 진행하세요. 기존 호자보드가 종료되며, 학생 정보·코인·메모와 지원되는 교실 설정을 이전합니다.\n원본은 복구용으로 보존됩니다. 브라우저 로그인 정보는 이전하지 않습니다. 실패하면 기존 설치와 바로가기를 복구합니다.","호자보드 자료 이전",MessageBoxButtons.YesNo,MessageBoxIcon.Question,MessageBoxDefaultButton.Button2)!=DialogResult.Yes)return 0;
     }
     string serverExport=PrepareLegacyServerBackup(legacy,parent);
     legacyTx=RetireLegacy(legacy,parent,ciDoubleClick);
     legacyTx.ServerExport=serverExport;
     Require(SelectLegacyBrowser(legacyTx.Backup)==selectedBrowser,"Legacy browser changed during migration; original preserved");
     PreflightMigrationStorage(legacyTx.Backup,parent,selectedBrowser);
     string browserStage=PrepareLegacyBrowserStage(legacyTx.Backup,parent);
     if(ciDoubleClick)File.WriteAllText(Path.Combine(parent,"ci-legacy-browser-stage.result"),Path.GetFileName(browserStage));
     if(!ciDoubleClick||Environment.GetEnvironmentVariable("HOJA_CI_FULL_MIGRATION")=="true"){
      fullBrowserStage=browserStage;fullBrowserSource=selectedBrowser;
     }
    }
    if(!shortcut&&!ciShortcut)PortFree();
    string betaBackup=Path.Combine(parent,"previous-beta-backup");
    if(!Directory.Exists(root)&&Directory.Exists(betaBackup)){Plain(betaBackup);Directory.Move(betaBackup,root);}
    if(!installed){
     string payload=Path.Combine(package,"payload");Verify(payload,m);
     if(Directory.Exists(root)&&Hash(Path.Combine(root,"manifest.json"))!=Hash(manifest)&&(args.Length==0||replaceBeta||ciReplace)){
      if(!ciReplace&&!ciDoubleClick&&MessageBox.Show("기존 WebView2 베타판이 설치되어 있습니다.\n기존 설정과 데이터를 보존하고 새 버전으로 업데이트할까요?\n이전 설치는 별도 백업하며 일반 호자보드는 변경하지 않습니다.","호자보드 업데이트",MessageBoxButtons.YesNo,MessageBoxIcon.Question)!=DialogResult.Yes)return 0;
      ReplaceBeta(root,package,manifest,m,betaBackup);
     }
     if(!Directory.Exists(root)){
      string stage=Path.Combine(parent,"stage-"+Guid.NewGuid().ToString("N"));Dir(stage);
      try{
       foreach(Entry e in m.Files){string dest=LocalPath(stage,e.Path);Directory.CreateDirectory(Path.GetDirectoryName(dest));File.Copy(LocalPath(payload,e.Path),dest);}
       Verify(stage,m);File.Copy(manifest,Path.Combine(stage,"manifest.json"));
       File.Copy(Application.ExecutablePath,Path.Combine(stage,"Setup.exe"));Directory.Move(stage,root);fresh=true;
      }finally{if(Directory.Exists(stage))Directory.Delete(stage,true);}
     }
    }
    // Re-running Setup with another package must never overwrite the stable
    // installation. Future signed updates use the installed inventory, not the
    // extracted Setup directory. Only explicit offline beta replacement may change it.
    string installedManifest=Path.Combine(root,"manifest.json");
    Require(Hash(installedManifest)==Hash(manifest),"Another version is already installed. Existing data preserved. Open the new Setup.exe and confirm the update.");
    var installedInventory=Load(installedManifest);
    // Even a valid signed web snapshot must not supersede the initial native baseline.
    foreach(Entry e in installedInventory.Files)if(!NativeUpdateKernel.MutablePath(e.Path)){
     string fixedFile=LocalPath(root,e.Path);Plain(fixedFile);
     Require(new FileInfo(fixedFile).Length==e.Size&&Hash(fixedFile)==e.Hash,"Fixed native baseline mismatch: "+e.Path);
    }
    var paths=new List<string>();foreach(Entry e in installedInventory.Files)paths.Add(e.Path);
    var kernel=new NativeUpdateKernel(root,paths);
    if(kernel.Recover())File.WriteAllText(Path.Combine(root,"native-recovery.result"),"PASS incomplete update rolled back before startup");
    else kernel.ClearCompleted();
    string verificationKey=PublisherKey;
    if(kernel.HasInstalledSnapshot){
     // Test keys are never accepted by normal installed --start.
     if((ciInstalled||ciShortcut||ciReset)&&Environment.GetEnvironmentVariable("GITHUB_ACTIONS")=="true"){
      string testKey=Path.Combine(root,"ci-update-public.xml");Plain(testKey);
      Require(new FileInfo(testKey).Length<=8192,"CI test key size");
      verificationKey=File.ReadAllText(testKey);
     }
     string verifiedVersion=kernel.VerifyInstalledSnapshot(verificationKey);
     File.WriteAllText(Path.Combine(root,"native-current-version.result"),verifiedVersion);
    }else Verify(root,installedInventory);
    bool resetResume=ResetPendingExists(root);
    // Web UI requests a future native confirmation only; it cannot authorize
    // deletion or create the durable pending marker.
    bool queuedReset=installed&&!ciInstalled&&!ciShortcut&&!ciReset&&!shortcut&&!selectDisplay&&!manualUpdate&&!userReset&&!resetResume&&ConsumeResetRequest(root);
    if(ciReset||userReset||resetResume||queuedReset){
     bool confirmed=ciReset||resetResume||MessageBox.Show("현재 호자보드의 학생·학교·좌석·코인·메모와 전용 브라우저 설정을 삭제하고 새 교실 상태로 초기화할까요?\n복구용 이전 설치·백업, 다운로드 영상 및 외부 파일은 삭제하지 않습니다. 완전한 개인정보 인계용 삭제가 아닙니다.\n삭제한 현재 자료는 되돌릴 수 없습니다.","호자보드 현재 교실 초기화",MessageBoxButtons.YesNo,MessageBoxIcon.Warning,MessageBoxDefaultButton.Button2)==DialogResult.Yes;
     if(confirmed){
     PrivacyReset(root,installedInventory,kernel,verificationKey,ciReset||ciInstalled);
     if(!ciReset&&!ciInstalled)MessageBox.Show("현재 교실 초기화 완료. 이전 백업과 외부 파일은 보존되었습니다. 호자보드를 다시 실행하면 새 교실 설정을 시작할 수 있습니다.","호자보드 초기화",MessageBoxButtons.OK,MessageBoxIcon.Information);
     if(ciReset||userReset||!ciInstalled)return 0;
     }else if(userReset)return 0; // cancelled queued request continues normal launch
    }
    if(ciShortcut||shortcut){
     if(ciShortcut&&(args[1]=="verify-desktop"||args[1]=="verify-startup")){
      string folder=Path.Combine(root,"shortcut-test",args[1]=="verify-desktop"?"desktop":"startup");
      Plain(folder);
      VerifyShortcut(Path.Combine(folder,LinkName),Path.Combine(root,"Setup.exe"),root,true);
     }else SetShortcut(root,true,ciShortcut?args[1]=="on":args[0]=="--autostart-on",ciShortcut);
     return 0;
    }
    if(selectDisplay){SelectDisplay(root,false,true);return 0;}
    if(fresh&&legacyTx==null){
     SetShortcut(root,false,true,ci||ciDoubleClick);
     if(!ci&&!ciDoubleClick){
      var choice=MessageBox.Show("Windows 로그인 시 호자보드를 자동으로 실행할까요?","호자보드 WebView2",MessageBoxButtons.YesNo,MessageBoxIcon.Question);
      SetShortcut(root,true,choice==DialogResult.Yes,false);
     }
    }
    if(legacyTx!=null)RestoreLegacyDisplayPreference(root,legacyTx.Backup);
    if(!SelectDisplay(root,ci||ciInstalled||ciUpdate||ciReplace||ciDoubleClick,false))return 0;
    if(ciReplace||ciDoubleClick||legacyTx!=null){
     bool fixture=ciReplace||ciDoubleClick;
     Action commitReady=fullBrowserStage==null?(Action)null:()=>{
      if(fixture){
       string receipt=Path.Combine(root,"field-promoted-profile.result");Plain(receipt);
       Require(File.ReadAllText(receipt).Trim()=="PASS ordinary board reads promoted "+fullBrowserSource+" profile","Migrated dashboard readback");
      }
      // Commit only after exact neutral import/reopen and ordinary board
      // readiness. Do not leave a rollback journal pending during a lesson.
      legacyTx.Complete();
      try{
       SetShortcut(root,false,true,fixture);
       if(!fixture){
        string startup=Environment.GetFolderPath(Environment.SpecialFolder.Startup);
        bool wasAuto=legacyTx.Links.Exists(pair=>SamePath(Path.GetDirectoryName(pair[0]),startup));
        if(wasAuto)SetShortcut(root,true,true,false);
       }
      }catch(Exception shortcutError){
       if(fixture)throw;
       MessageBox.Show("자료 이전은 완료됐지만 바로가기 설정을 완료하지 못했습니다. 설치된 Setup.exe를 직접 실행할 수 있습니다.\n"+shortcutError.Message,"호자보드 자료 이전",MessageBoxButtons.OK,MessageBoxIcon.Warning);
      }
     };
     Run(root,fixture,ciReplace?"window":"wallpaper",commitReady,legacyTx==null?(Action<Process>)null:(server)=>{
      RestoreLegacyServer(server,root,legacyTx.Backup,legacyTx.ServerExport,fixture);
      if(fullBrowserStage!=null){
       // Authorize only this installed transaction's two helper phases.
       // Exercise the same authorization in the full disposable migration,
       // not merely the standalone CI bypass used by earlier fixtures.
       string authorization=Guid.NewGuid().ToString("N");
       string authorizationFile=Path.Combine(root,"migration-transaction.json");
       Require(!File.Exists(authorizationFile)&&!Directory.Exists(authorizationFile),"Existing migration authorization");
       using(var owner=Process.GetCurrentProcess()){
        var proof=new Dictionary<string,object>{{"schema","hoja-migration-transaction-v1"},{"token",authorization},{"source",fullBrowserSource},{"stage",fullBrowserStage},{"pid",owner.Id},{"startTicks",owner.StartTime.ToUniversalTime().Ticks.ToString()}};
        using(var f=new FileStream(authorizationFile,FileMode.CreateNew,FileAccess.Write,FileShare.None)){byte[] raw=JsonBytes(proof);f.Write(raw,0,raw.Length);f.Flush(true);}
       }
       try{
        string output=ExportStagedBrowser(root,fullBrowserStage,fullBrowserSource,authorization);
        AttachBrowserExport(root,fullBrowserSource,output);
        ImportAndPromote(root,fullBrowserSource,authorization);
       }finally{if(File.Exists(authorizationFile)){Plain(authorizationFile);File.Delete(authorizationFile);}}
       if(fixture)File.WriteAllText(Path.Combine(root,"field-promoted-profile.verify"),fullBrowserSource+"-original",new UTF8Encoding(false));
      }
      if(ciDoubleClick&&Environment.GetEnvironmentVariable("GITHUB_ACTIONS")=="true"&&Environment.GetEnvironmentVariable("HOJA_CI_MIGRATION_FAIL")=="after-server-restore")throw new IOException("CI injected failure after verified server restore");
     });
     if(fixture&&fullBrowserStage!=null){
      string probe=Path.Combine(root,"field-promoted-profile.verify"),receipt=Path.Combine(root,"field-promoted-profile.result");
      Plain(receipt);Require(File.ReadAllText(receipt).Trim()=="PASS ordinary board reads promoted "+fullBrowserSource+" profile","Migrated dashboard readback");
      string shutdown=Path.Combine(root,"native-browser-shutdown.result");Plain(shutdown);Require(File.ReadAllText(shutdown).Trim()=="PASS owned WebView2 browser exited","Migrated board graceful exit");
      Plain(probe);File.Delete(probe);
     }
     if(fixture)File.WriteAllText(Path.Combine(root,"native-replace-smoke.result"),ciDoubleClick?"PASS double-click replacement startup":"PASS explicit replacement startup");
     if(legacyTx!=null&&!legacyTx.Committed){
      Require(fixture&&fullBrowserStage==null,"Full migration did not commit at readiness");
      // Legacy synthetic server-only fixture, never a real migration.
      legacyTx.Complete();
      SetShortcut(root,false,true,true);
     }
     return 0;
    }
    if(ciUpdate)CiUpdateCycle(root,installedInventory);
    else if(installed&&!ciInstalled&&ShouldCheckUpdate(root,ConsumeManualUpdate(root)||manualUpdate))StartWithUpdate(root,installedInventory,kernel,PublisherKey,false,"wallpaper",
     ()=>FeedGet("latest.json",524288),(sha,length)=>FeedGet("blobs/"+sha+".bin",length));
    else Run(root,ci||ciInstalled,(ci||ciInstalled)?args[1]:"wallpaper",()=>{if(legacyTx!=null)legacyTx.Committed=true;});
    if(ci||ciInstalled)File.WriteAllText(Path.Combine(root,"native-start-smoke.result"),"PASS native install/start/close "+args[1]);
    }finally{
     // Restore while holding the installer lock. Preserve, never delete, a
     // freshly created candidate if migration did not commit.
     if(legacyTx!=null&&!legacyTx.Committed){
      string failed=null;
      try{
       if(fresh&&Directory.Exists(root)){
        PortFree();Plain(root);
        failed=Path.Combine(parent,"failed-migration-"+Guid.NewGuid().ToString("N"));
        Directory.Move(root,failed);
       }
      }finally{legacyTx.Restore();}
      Require(Directory.Exists(legacyTx.Original)&&!Directory.Exists(legacyTx.Backup),"Legacy rollback directory verification");
      foreach(var pair in legacyTx.Links)Require(File.Exists(pair[0])&&!File.Exists(pair[1]),"Legacy rollback shortcut verification");
      if(ciDoubleClick&&failed!=null)File.WriteAllText(Path.Combine(parent,"ci-legacy-rollback.result"),Path.GetFileName(failed),new UTF8Encoding(false));
      legacyTx.ClearJournal();legacyTx=null;
     }
    }
   }
   return 0;
  }catch(Exception e){
   if(ci||ciUpdate||ciInstalled||ciShortcut||ciReset||ciReplace||ciDoubleClick){if(root!=null&&Directory.Exists(root))try{File.WriteAllText(Path.Combine(root,"native-start-smoke.result"),"FAIL "+e.GetType().Name+": "+e.Message);}catch{}}
   else MessageBox.Show(e.Message,"HOJA WebView2 online pilot",MessageBoxButtons.OK,MessageBoxIcon.Error);
   return 1;
  }finally{if(legacyTx!=null&&!legacyTx.Committed)try{legacyTx.Restore();}catch(Exception restore){if(!ciDoubleClick)MessageBox.Show("기존 호자보드 복구를 확인하세요: "+restore.Message,"호자보드",MessageBoxButtons.OK,MessageBoxIcon.Warning);}}
 }
}
