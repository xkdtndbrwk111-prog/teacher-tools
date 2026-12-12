// Native-v2 startup coordinator. Fixed signed recovery launcher plus replaceable Setup.exe.
 const string V2BootstrapName="HOJA-Start.exe",V2WorkerRoot="native-v2-workers",V2HostSwitch="--native-v2-host";
 const int V2Staged=42;
 static NativeUpdateKernel V2Kernel(string root,Manifest baseline){
  var paths=new List<string>();foreach(Entry e in baseline.Files)paths.Add(e.Path);paths.Add("Setup.exe");return new NativeUpdateKernel(root,paths,true);
 }
 static Dictionary<string,object> V2TrustRoot(string root,string key){
  Plain(root);Plain(Path.Combine(root,"bin"));Plain(Path.Combine(root,"local"));Plain(Path.Combine(root,"local","TeacherToolsLocal"));
  var d=MigDocument(Path.Combine(root,MigOrigin),key);MigRequireHash(Path.Combine(root,"manifest.json"),Text(d,"manifestSha256"));MigRequireHash(Path.Combine(root,V2BootstrapName),Text(d,"setupSha256"));return d;
 }
 static string V2VerifyCurrent(string root,string key){
  var d=V2TrustRoot(root,key);var m=Load(Path.Combine(root,"manifest.json"));var k=V2Kernel(root,m);
  Require(!k.HasPending,"Native update recovery required");
  if(k.HasInstalledSnapshot)return k.VerifyInstalledSnapshot(key);
  MigRequireHash(Path.Combine(root,"Setup.exe"),Text(d,"setupSha256"));Verify(root,m);Require(ReadVersion(root)=="1.66.75","Initial native-v2 version");return "1.66.75";
 }
 static string V2Root(){
  string local=Environment.GetEnvironmentVariable("LOCALAPPDATA");Require(!String.IsNullOrEmpty(local)&&Path.IsPathRooted(local),"Missing local profile");
  return Path.Combine(Path.GetFullPath(local),ParentName,InstallName);
 }
 static bool V2IsInstalledExe(string root,string exe){return SamePath(exe,Path.Combine(root,"Setup.exe"))||SamePath(exe,Path.Combine(root,V2BootstrapName));}
 static void V2LaunchBootstrap(string root,bool manual){
  // Old shortcuts may still name Setup.exe; it must exit before being replaced.
  var d=V2TrustRoot(root,PublisherKey);string exe=Path.Combine(root,V2BootstrapName);
  var start=new ProcessStartInfo(exe,manual?"--manual-update":"--start"){UseShellExecute=false,WorkingDirectory=root};
  using(var child=Process.Start(start)){Require(child!=null,"Could not open recovery launcher");}
 }
 static bool V2LockHeld(string parent){
  try{using(var f=new FileStream(Path.Combine(parent,"pilot.lock"),FileMode.Open,FileAccess.ReadWrite,FileShare.None))return false;}
  catch(IOException e){int code=Marshal.GetHRForException(e)&0xffff;return code==32||code==33;}
 }
 static int V2StartWorker(string root,string mode,string key,bool ci=false){
  string parent=Path.GetDirectoryName(root),workers=Path.Combine(parent,V2WorkerRoot);Dir(workers);
  string id=Guid.NewGuid().ToString("N"),dir=Path.Combine(workers,id);Dir(dir);
  string current=Path.Combine(root,"Setup.exe"),copy=Path.Combine(dir,"Setup.exe"),ticket=Path.Combine(dir,"ticket.json");
  // Source executable is accepted only after full snapshot validation by the caller.
  Plain(current);string expected=Hash(current);File.Copy(current,copy);MigRequireHash(copy,expected);
  byte[] ticketBytes;using(var own=Process.GetCurrentProcess()){
   ticketBytes=JsonBytes(new Dictionary<string,object>{{"schema",1},{"parentPid",own.Id},{"parentTicks",own.StartTime.ToUniversalTime().Ticks.ToString()},{"mode",mode},{"sha256",expected}});
  }
  IntPtr job=CreateJobObject(IntPtr.Zero,null);Require(job!=IntPtr.Zero,"Update host job failed");
  try{
   var limits=new Extended();limits.Basic.Flags=0x2000;
   Require(SetInformationJobObject(job,9,ref limits,(uint)Marshal.SizeOf(typeof(Extended))),"Update host job limits");
   var info=new ProcessStartInfo(copy,ci?"--ci-native-v2-host":V2HostSwitch){UseShellExecute=false,WorkingDirectory=root};
   using(var child=Process.Start(info)){
    Require(child!=null,"Update host start failed");
    try{
     Require(AssignProcessToJobObject(job,child.Handle),"Update host job assignment");
     // Child cannot begin mutating files until the owner has assigned its kill-on-close job.
     string stagedTicket=ticket+".tmp";MigWrite(stagedTicket,ticketBytes);File.Move(stagedTicket,ticket);
     child.WaitForExit();return child.ExitCode;
    }finally{if(!child.HasExited){child.Kill();child.WaitForExit(5000);}}
   }
  }finally{
   CloseHandle(job);
   // No recursive cleanup and no data deletion.
   if(File.Exists(ticket)){Plain(ticket);File.Delete(ticket);}
   if(File.Exists(copy)){Plain(copy);File.Delete(copy);}
   if(Directory.Exists(dir)&&Directory.GetFileSystemEntries(dir).Length==0)Directory.Delete(dir);
  }
 }
 static string V2TakeTicket(string root,string key,string bootstrapOverride=null){
  string exe=Path.GetFullPath(Application.ExecutablePath),dir=Path.GetDirectoryName(exe),parent=Path.GetDirectoryName(root);
  Require(Path.GetFileName(exe)=="Setup.exe"&&Regex.IsMatch(Path.GetFileName(dir),@"\A[a-f0-9]{32}\z")&&SamePath(Path.GetDirectoryName(dir),Path.Combine(parent,V2WorkerRoot)),"Unexpected update host path");
  Plain(dir);Plain(Path.GetDirectoryName(dir));Plain(exe);
  string ticket=Path.Combine(dir,"ticket.json");var deadline=Stopwatch.StartNew();
  while(!File.Exists(ticket)&&deadline.ElapsedMilliseconds<5000)Thread.Sleep(20);
  var t=new JavaScriptSerializer().Deserialize<Dictionary<string,object>>(Encoding.UTF8.GetString(MigRead(ticket,8192)));
  Require(t!=null&&t.Count==5&&Convert.ToInt32(t["schema"])==1,"Update host ticket");
  string mode=Text(t,"mode");Require(mode=="normal"||mode=="manual"||mode=="accept"||mode=="skip","Unknown update host action");
  var trust=V2TrustRoot(root,key);string boot=bootstrapOverride??Path.Combine(root,V2BootstrapName);
  using(var proc=Process.GetProcessById(Convert.ToInt32(t["parentPid"]))){
   Require(!proc.HasExited&&proc.StartTime.ToUniversalTime().Ticks.ToString()==Text(t,"parentTicks")&&SamePath(proc.MainModule.FileName,boot),"Unowned update host");
   if(bootstrapOverride==null)MigRequireHash(boot,Text(trust,"setupSha256"));
   Require(V2LockHeld(parent),"Update host lock not held");
  }
  MigRequireHash(exe,Text(t,"sha256"));MigRequireHash(Path.Combine(root,"Setup.exe"),Text(t,"sha256"));
  File.Delete(Path.Combine(dir,"ticket.json"));return mode;
 }
 static bool V2TryStage(string root,NativeUpdateKernel kernel,string key,Func<byte[]> envelope,Func<string,int,byte[]> blob){
  try{
   UpdateStatus(root,"checking");byte[] raw=envelope();
   if(raw==null){UpdateStatus(root,"no-update");return false;}
   string before=ReadVersion(root);
   // Equal-version signed feed is a normal no-update result, never a reinstall.
   try{if(kernel.VerifySnapshotEnvelope(raw,key)==before){UpdateStatus(root,"no-update");return false;}}catch(IOException){}
   kernel.TargetVersion(raw,key,before);
   string token=kernel.Prepare(raw,key,before,blob);kernel.Apply(token);
   kernel.VerifyPendingSnapshot(key);
   return true;
  }catch(Exception e){
   if(kernel.Recover())UpdateStatus(root,"rolled-back-before-launch");else{kernel.ClearCompleted();UpdateStatus(root,"update-skipped-"+e.GetType().Name);}
   V2VerifyCurrent(root,key);return false;
  }
 }
 static int V2Host(string root,string key,string mode,bool ci,Func<byte[]> envelope,Func<string,int,byte[]> blob){
  var m=Load(Path.Combine(root,"manifest.json"));var k=V2Kernel(root,m);PortFree();
  if(mode=="accept"){
   string target=k.VerifyPendingSnapshot(key),token=k.PendingToken;bool ready=false;
   Run(root,ci,ci?"window":"wallpaper",()=>{Require(ReadVersion(root)==target,"Updated version mismatch");k.Confirm(token,target);ready=true;UpdateStatus(root,"updated-"+target);});
   Require(ready,"New updater readiness missing");return 0;
  }
  V2VerifyCurrent(root,key);
  if(!ci){
   bool resume=ResetPendingExists(root);
   if(resume||ConsumeResetRequest(root)){
    bool confirmed=resume||MessageBox.Show("현재 교실 자료와 설정을 초기화할까요? 이전 백업과 외부 파일은 보존됩니다.","호자보드 현재 교실 초기화",MessageBoxButtons.YesNo,MessageBoxIcon.Warning,MessageBoxDefaultButton.Button2)==DialogResult.Yes;
    if(confirmed){PrivacyReset(root,m,k,key,false);MessageBox.Show("현재 교실 초기화 완료.","호자보드");return 0;}
   }
  }
  if(!SelectDisplay(root,ci,false))return 0;
  bool manual=ConsumeManualUpdate(root)||mode=="manual";
  if(mode!="skip"&&ShouldCheckUpdate(root,manual)&&V2TryStage(root,k,key,envelope,blob))return V2Staged;
  Run(root,ci,ci?"window":"wallpaper");return 0;
 }
 static int V2Bootstrap(string root,string key,bool manual,Func<string,int> launch){
  string parent=Path.GetDirectoryName(root);Require(!File.Exists(Path.Combine(parent,MigPending))&&!Directory.Exists(Path.Combine(parent,MigPending)),"설치 전환이 중단되었습니다. 압축을 푼 새 Setup.exe를 다시 실행하세요.");V2TrustRoot(root,key);
  FileStream guard;
  try{guard=new FileStream(Path.Combine(parent,"pilot.lock"),FileMode.OpenOrCreate,FileAccess.ReadWrite,FileShare.None);}
  catch(IOException e){int code=Marshal.GetHRForException(e)&0xffff;if((code==32||code==33)&&!manual&&SignalExistingBoard(root))return 0;throw;}
  using(guard){
   PortFree();var m=Load(Path.Combine(root,"manifest.json"));var k=V2Kernel(root,m);
   if(k.Recover())UpdateStatus(root,"rolled-back-before-launch");else k.ClearCompleted();
   V2VerifyCurrent(root,key);
   int result=launch(manual?"manual":"normal");
   if(!k.HasPending){V2VerifyCurrent(root,key);Require(result!=V2Staged,"Update host reported a nonexistent transaction");return result;}
   if(result==V2Staged){
    try{
     k.VerifyPendingSnapshot(key);
     result=launch("accept");
     // A failed updater or board before commit must not strand the installation.
     if(!k.HasPending){V2VerifyCurrent(root,key);return result;}
    }catch(Exception){if(!k.HasPending)throw;}
   }
   Require(k.Recover(),"Native update rollback missing");V2VerifyCurrent(root,key);UpdateStatus(root,"rolled-back-before-launch");
   return launch("skip");
  }
 }
