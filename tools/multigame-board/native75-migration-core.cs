// Native 75 migration candidate. No test keys or environment overrides in this core.
// This is compiled into the new installer only, never the installed 74 updater.
 const string MigPending="native-migration-75.pending",MigBackup="native-migration-74-backup",MigOrigin="native-migration-origin.json";
 const string MigSchema="HOJA-NATIVE-MIGRATION-2";
 static string MigFile(string parent,string name){return Path.Combine(parent,name);}
 static void MigWrite(string path,byte[] bytes){
  using(var f=new FileStream(path,FileMode.CreateNew,FileAccess.Write,FileShare.None,4096,FileOptions.WriteThrough)){f.Write(bytes,0,bytes.Length);f.Flush(true);}
 }
 static byte[] MigRead(string path,int max){Plain(path);var f=new FileInfo(path);Require(f.Length>0&&f.Length<=max,"Migration file size");return File.ReadAllBytes(path);}
 static Dictionary<string,object> MigDocument(string envelope,string key){
  var j=new JavaScriptSerializer{MaxJsonLength=524288,RecursionLimit=16};
  var e=j.Deserialize<Dictionary<string,object>>(Encoding.UTF8.GetString(MigRead(envelope,524288)));
  Require(e!=null&&e.Count==2&&Text(e,"payload")!=null&&Text(e,"signature")!=null,"Migration envelope fields");
  byte[] raw=Convert.FromBase64String(Text(e,"payload")),sig=Convert.FromBase64String(Text(e,"signature"));
  Require(raw.Length<=262144&&sig.Length==256,"Migration signature size");
  using(var rsa=new RSACryptoServiceProvider()){rsa.PersistKeyInCsp=false;rsa.FromXmlString(key);Require(rsa.KeySize==2048&&rsa.VerifyData(raw,"SHA256",sig),"Migration signature rejected");}
  var d=j.Deserialize<Dictionary<string,object>>(Encoding.UTF8.GetString(raw));
  Require(d!=null&&d.Count==8&&Text(d,"schema")==MigSchema&&Text(d,"from")=="1.66.74"&&Text(d,"to")=="1.66.75","Migration version contract");
  foreach(string name in new[]{"fromReleaseSha256","fromSnapshotSha256","fromSetupSha256","manifestSha256","setupSha256"})Require(Regex.IsMatch(Text(d,name)??"",@"\A[a-f0-9]{64}\z"),"Migration digest contract");
  return d;
 }
 static void MigRequireHash(string path,string hash){Plain(path);Require(Hash(path)==hash,"Migration digest mismatch: "+Path.GetFileName(path));}
 static void MigVerifyOrigin(string root,string key){
  V2VerifyCurrent(root,key);
 }
 static string MigCurrent(string root,Manifest baseline,string key){
  var paths=new List<string>();foreach(Entry e in baseline.Files){
   paths.Add(e.Path);if(!NativeUpdateKernel.MutablePath(e.Path)){string f=LocalPath(root,e.Path);Plain(f);Require(new FileInfo(f).Length==e.Size&&Hash(f)==e.Hash,"Fixed baseline mismatch");}
  }
  Require(!Directory.Exists(Path.Combine(root,"native-update-transaction")),"Recover existing update using old launcher first");
  var kernel=new NativeUpdateKernel(root,paths);
  if(kernel.HasInstalledSnapshot)return kernel.VerifyInstalledSnapshot(key);
  Verify(root,baseline);return ReadVersion(root);
 }
 static Manifest MigVerifySource(string root,string package,Dictionary<string,object> d,string key){
  Plain(root);Plain(Path.Combine(root,"bin"));Plain(Path.Combine(root,"local"));Plain(Path.Combine(root,"local","TeacherToolsLocal"));
  var old=Load(Path.Combine(root,"manifest.json"),true);
  // The historical 74 launcher already allowed signed native payload replacement.
  // Authenticate the exact current 74 snapshot, not the old installation manifest hashes.
  Require(!Directory.Exists(Path.Combine(root,"native-update-transaction"))&&ReadVersion(root)=="1.66.74","Migration source version/recovery");
  MigRequireHash(LocalPath(root,"local/TeacherToolsLocal/release.json"),Text(d,"fromReleaseSha256"));
  MigRequireHash(Path.Combine(root,"Setup.exe"),Text(d,"fromSetupSha256"));
  string signed=Path.Combine(package,"migration-source-signed.json");
  byte[] envelope=MigRead(signed,524288);Require(HashBytes(envelope)==Text(d,"fromSnapshotSha256"),"Source snapshot digest");
  var paths=new List<string>();foreach(Entry e in old.Files)paths.Add(e.Path);
  var kernel=new NativeUpdateKernel(root,paths);
  Require(kernel.VerifySnapshotEnvelope(envelope,key)=="1.66.74","Source signed snapshot");
  return old;
 }
 static Manifest MigVerifyTarget(string package,Dictionary<string,object> d){
  string manifest=Path.Combine(package,"manifest.json"),setup=Path.Combine(package,"Setup.exe");
  MigRequireHash(manifest,Text(d,"manifestSha256"));MigRequireHash(setup,Text(d,"setupSha256"));
  var target=Load(manifest);string payload=Path.Combine(package,"payload");Verify(payload,target);
  Require(ReadVersion(payload)=="1.66.75","Migration payload version");
  var meta=new JavaScriptSerializer().Deserialize<Dictionary<string,object>>(File.ReadAllText(LocalPath(payload,"local/TeacherToolsLocal/release.json")));
  Require(Regex.IsMatch(Text(meta,"release")??"",@"\A[0-9-]+-V1\.66\.75-STABLE-PILOT\z"),"Native server release identity");
  return target;
 }
 // Recovery is only invoked by the external authenticated installer, under pilot.lock.
 // Never rename the active installation from its own running Setup.exe.
 static void MigRecover(string parent,string root,string package,string oldKey,string targetKey){
  string pending=MigFile(parent,MigPending),backup=MigFile(parent,MigBackup);
  if(!File.Exists(pending))return;
  Plain(pending);Require(File.ReadAllText(pending)==MigSchema,"Unknown migration marker");
  var d=MigDocument(Path.Combine(package,"migration-signed.json"),targetKey);
  PortFree();
  if(Directory.Exists(backup)){
   MigVerifySource(backup,package,d,oldKey);
   if(Directory.Exists(root)){Plain(root);Directory.Move(root,MigFile(parent,"migration-failed-"+Guid.NewGuid().ToString("N")));}
   Directory.Move(backup,root);
  }else MigVerifySource(root,package,d,oldKey);
  File.Delete(pending);
 }
 static void MigApply(string parent,string root,string package,string oldKey,string targetKey,Action<Action> start){
  string pending=MigFile(parent,MigPending),backup=MigFile(parent,MigBackup);
  Require(!File.Exists(pending)&&!Directory.Exists(pending)&&!Directory.Exists(backup)&&!File.Exists(backup),"Existing migration must be reviewed");
  var d=MigDocument(Path.Combine(package,"migration-signed.json"),targetKey);
  var old=MigVerifySource(root,package,d,oldKey);var next=MigVerifyTarget(package,d);
  Require(!File.Exists(LocalPath(root,"local/TeacherToolsLocal/board-mode.json")),"Close board before migration");
  var oldPaths=new HashSet<string>(StringComparer.OrdinalIgnoreCase);foreach(Entry e in old.Files)oldPaths.Add(e.Path);
  var nextPaths=new HashSet<string>(StringComparer.OrdinalIgnoreCase);foreach(Entry e in next.Files)nextPaths.Add(e.Path);
  Require(oldPaths.SetEquals(nextPaths),"Migration inventory drift");
  var skip=new HashSet<string>(oldPaths,StringComparer.OrdinalIgnoreCase){"Setup.exe","manifest.json","native-current-signed.json","native-current-version.result","native-update-status.txt","native-manual-update.once","native-migration-origin.json","ci-update-public.xml"};
  string stage=MigFile(parent,"migration-stage-"+Guid.NewGuid().ToString("N"));Dir(stage);
  CopyBetaData(root,stage,"",skip);
  foreach(Entry e in next.Files){string dest=LocalPath(stage,e.Path);Directory.CreateDirectory(Path.GetDirectoryName(dest));File.Copy(LocalPath(Path.Combine(package,"payload"),e.Path),dest);}
  File.Copy(Path.Combine(package,"manifest.json"),Path.Combine(stage,"manifest.json"));
  File.Copy(Path.Combine(package,"Setup.exe"),Path.Combine(stage,"Setup.exe"));
  File.Copy(Path.Combine(package,"migration-signed.json"),Path.Combine(stage,MigOrigin));
  File.Copy(Path.Combine(stage,"Setup.exe"),Path.Combine(stage,V2BootstrapName));
  // Revalidate the copied signed envelope, manifest and executable bytes, not the source path.
  MigVerifyOrigin(stage,targetKey);
  MigRequireHash(Path.Combine(stage,"manifest.json"),Text(d,"manifestSha256"));MigRequireHash(Path.Combine(stage,"Setup.exe"),Text(d,"setupSha256"));
  Verify(stage,Load(Path.Combine(stage,"manifest.json")));MigVerifySource(root,package,d,oldKey);
  PortFree();
  MigWrite(pending,Encoding.ASCII.GetBytes(MigSchema));
  bool committed=false;
  try{
   Directory.Move(root,backup);Directory.Move(stage,root);
   Verify(root,next);MigVerifyOrigin(root,targetKey);
   start(()=>{
    Require(!committed,"Duplicate migration readiness");
    // Readiness is the commit point, not ordinary application exit. Do not undo later user work.
    File.Delete(pending);committed=true;
   });
   Require(committed,"Migration readiness missing");
  }catch{if(!committed)MigRecover(parent,root,package,oldKey,targetKey);throw;}
 }
 // This wrapper is called only with the built-in publisher key by the actual entry point.
 static bool MigExternalInstall(string parent,string root,string package,bool ci=false){
  string pending=MigFile(parent,MigPending);
  bool external=!String.Equals(package,root,StringComparison.OrdinalIgnoreCase);
  if(File.Exists(pending)||Directory.Exists(pending)){
   Require(external,"설치 전환이 중단되었습니다. 압축을 푼 새 Setup.exe를 다시 실행하세요.");
   var doc=MigDocument(Path.Combine(package,"migration-signed.json"),PublisherKey);
   MigVerifyTarget(package,doc);
   MigRequireHash(Application.ExecutablePath,Text(doc,"setupSha256"));
   MigRecover(parent,root,package,PublisherKey,PublisherKey);
  }
  if(!external)return false;
  var d=MigDocument(Path.Combine(package,"migration-signed.json"),PublisherKey);
  MigVerifyTarget(package,d);MigRequireHash(Application.ExecutablePath,Text(d,"setupSha256"));
  if(!Directory.Exists(root))return false;
  if(Hash(Path.Combine(root,"manifest.json"))==Text(d,"manifestSha256")){MigVerifyOrigin(root,PublisherKey);return false;}
  MigVerifySource(root,package,d,PublisherKey);
  if(ci){string temp=Path.GetFullPath(Environment.GetEnvironmentVariable("RUNNER_TEMP")).TrimEnd(Path.DirectorySeparatorChar)+Path.DirectorySeparatorChar;Require(Environment.GetEnvironmentVariable("GITHUB_ACTIONS")=="true"&&parent.StartsWith(temp,StringComparison.OrdinalIgnoreCase)&&Path.GetFileName(Path.GetDirectoryName(parent)).StartsWith("native75-signed-ci-",StringComparison.Ordinal),"CI migration scope");}
  if(!ci&&MessageBox.Show("호자보드를 새 실행 방식으로 한 번 전환합니다.\n교실 자료와 설정을 보존하고 이전 설치를 백업합니다.\n전환할까요?","호자보드 1.66.75 설치 전환",MessageBoxButtons.YesNo,MessageBoxIcon.Question,MessageBoxDefaultButton.Button2)!=DialogResult.Yes)return true;
  MigApply(parent,root,package,PublisherKey,PublisherKey,commit=>Run(root,ci,ci?"window":"wallpaper",()=>{commit();if(!ci)V2RefreshShortcuts(root);}));
  return true;
 }
