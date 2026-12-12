// Isolated migration proof injected into the pinned launcher. No production entry.
#if HOJA_NATIVE_MIGRATION_TEST
 static string MigFile(string parent,string name){return Path.Combine(parent,name);}
 static void MigWrite(string path,byte[] bytes){
  using(var f=new FileStream(path,FileMode.CreateNew,FileAccess.Write,FileShare.None,4096,FileOptions.WriteThrough)){f.Write(bytes,0,bytes.Length);f.Flush(true);}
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
 static void MigVerifyTarget(string package,Manifest target,string key,string sourceVersion,string sourceHash){
  string envelope=Path.Combine(package,"migration-signed.json");Plain(envelope);Require(new FileInfo(envelope).Length<=524288,"Migration envelope limit");
  var e=new JavaScriptSerializer().Deserialize<Dictionary<string,object>>(File.ReadAllText(envelope));
  Require(e!=null&&e.Count==2,"Migration envelope fields");
  byte[] raw=Convert.FromBase64String(Text(e,"payload")),sig=Convert.FromBase64String(Text(e,"signature"));
  Require(raw.Length<=262144&&sig.Length==256,"Migration signature size");
  using(var rsa=new RSACryptoServiceProvider()){rsa.PersistKeyInCsp=false;rsa.FromXmlString(key);Require(rsa.KeySize==2048&&rsa.VerifyData(raw,"SHA256",sig),"Migration signature rejected");}
  var d=new JavaScriptSerializer().Deserialize<Dictionary<string,object>>(Encoding.UTF8.GetString(raw));
  Require(d!=null&&d.Count==6&&Text(d,"schema")=="HOJA-NATIVE-MIGRATION-1"&&Text(d,"from")==sourceVersion&&Text(d,"fromReleaseSha256")==sourceHash,"Migration source mismatch");
  string version=Text(d,"to");Require(version=="1.66.75"&&new System.Version(version)>new System.Version(sourceVersion),"Migration target mismatch");
  string manifest=Path.Combine(package,"manifest.json"),setup=Path.Combine(package,"Setup.exe");
  Plain(manifest);Plain(setup);
  Require(Hash(manifest)==Text(d,"manifestSha256")&&Hash(setup)==Text(d,"setupSha256"),"Migration package hash");
  Verify(Path.Combine(package,"payload"),target);
  Require(ReadVersion(Path.Combine(package,"payload"))==version,"Migration payload version");
  var meta=new JavaScriptSerializer().Deserialize<Dictionary<string,object>>(File.ReadAllText(LocalPath(Path.Combine(package,"payload"),"local/TeacherToolsLocal/release.json")));
  Require(Regex.IsMatch(Text(meta,"release")??"",@"\A[0-9-]+-V1\.66\.75-STABLE-PILOT\z"),"Native server release identity");
 }
 static void MigRecover(string parent,string root){
  string pending=MigFile(parent,"native-migration-test.pending"),backup=MigFile(parent,"native-migration-test-backup");
  if(!File.Exists(pending))return;
  Plain(pending);Require(File.ReadAllText(pending)=="HOJA-NATIVE-MIGRATION-TEST-1","Unknown migration marker");
  if(Directory.Exists(backup)){
   Plain(backup);
   if(Directory.Exists(root)){Plain(root);Directory.Move(root,MigFile(parent,"migration-failed-"+Guid.NewGuid().ToString("N")));}
   Directory.Move(backup,root);
  }
  Require(Directory.Exists(root),"Original installation missing");File.Delete(pending);
 }
 static void MigApply(string parent,string root,string package,string oldKey,string targetKey,Action ready){
  string pending=MigFile(parent,"native-migration-test.pending"),backup=MigFile(parent,"native-migration-test-backup");
  Require(!File.Exists(pending)&&!Directory.Exists(backup),"Existing migration must be reviewed");
  var old=Load(Path.Combine(root,"manifest.json"),true);
  string before=MigCurrent(root,old,oldKey);
  var next=Load(Path.Combine(package,"manifest.json"));
  MigVerifyTarget(package,next,targetKey,before,Hash(LocalPath(root,"local/TeacherToolsLocal/release.json")));
  Require(!File.Exists(LocalPath(root,"local/TeacherToolsLocal/board-mode.json")),"Close board before migration");
  var oldPaths=new HashSet<string>(StringComparer.OrdinalIgnoreCase);foreach(Entry e in old.Files)oldPaths.Add(e.Path);
  var nextPaths=new HashSet<string>(StringComparer.OrdinalIgnoreCase);foreach(Entry e in next.Files)nextPaths.Add(e.Path);
  Require(oldPaths.SetEquals(nextPaths),"Migration inventory drift");
  var skip=new HashSet<string>(oldPaths,StringComparer.OrdinalIgnoreCase){"Setup.exe","manifest.json","native-current-signed.json","ci-update-public.xml","native-current-version.result","native-update-status.txt"};
  string stage=MigFile(parent,"migration-stage-"+Guid.NewGuid().ToString("N"));Dir(stage);
  CopyBetaData(root,stage,"",skip);
  foreach(Entry e in next.Files){string dest=LocalPath(stage,e.Path);Directory.CreateDirectory(Path.GetDirectoryName(dest));File.Copy(LocalPath(Path.Combine(package,"payload"),e.Path),dest);}
  File.Copy(Path.Combine(package,"manifest.json"),Path.Combine(stage,"manifest.json"));
  File.Copy(Path.Combine(package,"Setup.exe"),Path.Combine(stage,"Setup.exe"));
  Verify(stage,next);Require(Hash(Path.Combine(stage,"Setup.exe"))==Hash(Path.Combine(package,"Setup.exe")),"Staged setup mismatch");
  PortFree();
  MigWrite(pending,Encoding.ASCII.GetBytes("HOJA-NATIVE-MIGRATION-TEST-1"));
  try{
   Directory.Move(root,backup);Directory.Move(stage,root);
   Verify(root,next);ready();
   // Backup is deliberately retained. The marker is removed only after readiness.
   File.Delete(pending);
  }catch{MigRecover(parent,root);throw;}
 }
 static void MigMakeTarget(string package,string root,RSACryptoServiceProvider key,bool broken){
  Directory.CreateDirectory(package);string payload=Path.Combine(package,"payload");Directory.CreateDirectory(payload);
  var old=Load(Path.Combine(root,"manifest.json"));
  var entries=new List<object>();
  foreach(Entry e in old.Files){
   string dest=LocalPath(payload,e.Path);Directory.CreateDirectory(Path.GetDirectoryName(dest));
   byte[] bytes=File.ReadAllBytes(LocalPath(root,e.Path));
   if(e.Path=="local/TeacherToolsLocal/release.json"){
    var d=new JavaScriptSerializer().Deserialize<Dictionary<string,object>>(Encoding.UTF8.GetString(bytes).TrimStart('\uFEFF'));string release=Text(d,"release");Require(release!=null&&Regex.IsMatch(release,@"\A[0-9-]+-V1\.66\.74-STABLE-PILOT\z"),"Source release identity");d["version"]="1.66.75";d["release"]=release.Replace("-V1.66.74-","-V1.66.75-");bytes=JsonBytes(d);
   }else if(e.Path=="local/TeacherToolsLocal/dashboard.html"){
    bytes=Encoding.UTF8.GetBytes(broken?"<!doctype html><title>broken migration fixture</title>":Encoding.UTF8.GetString(bytes).Replace("1.66.74","1.66.75"));
   }else if(e.Path=="bin/HOJA-Native-Server.exe"){
    // Harmless PE overlay changes the fixed binary hash without new executable code.
    var b=new List<byte>(bytes);b.AddRange(Encoding.ASCII.GetBytes("HOJA MIGRATION TEST ONLY"));bytes=b.ToArray();
   }
   File.WriteAllBytes(dest,bytes);entries.Add(new Dictionary<string,object>{{"path",e.Path},{"sha256",HashBytes(bytes)},{"bytes",bytes.Length}});
  }
  File.WriteAllBytes(Path.Combine(package,"manifest.json"),JsonBytes(new Dictionary<string,object>{{"schema","HOJA-FIELD-PILOT-1"},{"version",Version},{"profile","online"},{"source",old.Source},{"files",entries}}));
  File.Copy(Application.ExecutablePath,Path.Combine(package,"Setup.exe"));
  byte[] raw=JsonBytes(new Dictionary<string,object>{{"schema","HOJA-NATIVE-MIGRATION-1"},{"from",ReadVersion(root)},{"fromReleaseSha256",Hash(LocalPath(root,"local/TeacherToolsLocal/release.json"))},{"to","1.66.75"},{"manifestSha256",Hash(Path.Combine(package,"manifest.json"))},{"setupSha256",Hash(Path.Combine(package,"Setup.exe"))}});
  File.WriteAllBytes(Path.Combine(package,"migration-signed.json"),JsonBytes(new Dictionary<string,object>{{"payload",Convert.ToBase64String(raw)},{"signature",Convert.ToBase64String(key.SignData(raw,"SHA256"))}}));
 }
 static int CiNativeMigration(string[] args){
  try{
   Require(args.Length==2&&Environment.GetEnvironmentVariable("GITHUB_ACTIONS")=="true","CI only");
   string work=Path.GetFullPath(args[1]),temp=Path.GetFullPath(Environment.GetEnvironmentVariable("RUNNER_TEMP")).TrimEnd(Path.DirectorySeparatorChar)+Path.DirectorySeparatorChar;
   Require(work.StartsWith(temp,StringComparison.OrdinalIgnoreCase)&&Path.GetFileName(work)=="native75-migration-fixture","Fixture root only");
   string root=Path.Combine(work,InstallName);
   Plain(work);Plain(root);
   using(var guard=new FileStream(Path.Combine(work,"pilot.lock"),FileMode.OpenOrCreate,FileAccess.ReadWrite,FileShare.None)){
    var old=Load(Path.Combine(root,"manifest.json"));
    Require(MigCurrent(root,old,PublisherKey)=="1.66.74","Exact signed 74 source");
    string sentinel=LocalPath(root,"local/TeacherToolsLocal/migration-test-data.keep");File.WriteAllText(sentinel,"synthetic classroom data");
    string probe=Path.Combine(root,"update-profile-probe");File.WriteAllText(probe,"seed");Run(root,true,"window");File.WriteAllText(probe,"verify");
    string originalHash=Hash(LocalPath(root,"bin/HOJA-Native-Server.exe"));
    using(var key=new RSACryptoServiceProvider(2048)){
     key.PersistKeyInCsp=false;string pub=key.ToXmlString(false);
     string good=Path.Combine(work,"good"),bad=Path.Combine(work,"broken");
     MigMakeTarget(good,root,key,false);MigMakeTarget(bad,root,key,true);
     byte[] signed=File.ReadAllBytes(Path.Combine(good,"migration-signed.json"));
     File.WriteAllText(Path.Combine(good,"migration-signed.json"),"{}");
     bool denied=false;try{MigApply(work,root,good,PublisherKey,pub,()=>{throw new Exception("unexpected ready");});}catch(IOException){denied=true;}
     Require(denied&&MigCurrent(root,old,PublisherKey)=="1.66.74","Tampered migration accepted");
     File.WriteAllBytes(Path.Combine(good,"migration-signed.json"),signed);
     Console.WriteLine("MIGRATION_TAMPER_REJECT_PASS");
     // Simulate interruption after the first rename: no new root yet.
     string backup=MigFile(work,"native-migration-test-backup"),pending=MigFile(work,"native-migration-test.pending");
     MigWrite(pending,Encoding.ASCII.GetBytes("HOJA-NATIVE-MIGRATION-TEST-1"));Directory.Move(root,backup);MigRecover(work,root);
     Require(MigCurrent(root,old,PublisherKey)=="1.66.74"&&File.ReadAllText(sentinel)=="synthetic classroom data","Interrupted migration recovery");
     Console.WriteLine("MIGRATION_INTERRUPTED_RENAME_RECOVERY_PASS");
     bool rolledBack=false,brokenServerReady=false,brokenBoardReady=false;try{MigApply(work,root,bad,PublisherKey,pub,()=>Run(root,true,"window",()=>{brokenBoardReady=true;},_=>{brokenServerReady=true;}));}catch(Exception e){rolledBack=true;Console.WriteLine("MIGRATION_EXPECTED_BOARD_FAILURE "+e.GetType().Name+": "+e.Message);}
     Require(rolledBack&&brokenServerReady&&!brokenBoardReady&&MigCurrent(root,old,PublisherKey)=="1.66.74"&&Hash(LocalPath(root,"bin/HOJA-Native-Server.exe"))==originalHash&&File.ReadAllText(sentinel)=="synthetic classroom data","Failed readiness rollback");
     Run(root,true,"window");Console.WriteLine("MIGRATION_BROKEN_READINESS_ROLLBACK_PASS");
     bool newServerReady=false,newBoardReady=false;
     MigApply(work,root,good,PublisherKey,pub,()=>Run(root,true,"window",()=>{newBoardReady=true;},_=>{newServerReady=true;}));
     Require(newServerReady&&newBoardReady,"New server and WebView2 readiness missing");
     Console.WriteLine("MIGRATION_NEW_SERVER_AND_BOARD_READY_PASS");
     Require(ReadVersion(root)=="1.66.75"&&Hash(LocalPath(root,"bin/HOJA-Native-Server.exe"))!=originalHash&&File.ReadAllText(sentinel)=="synthetic classroom data"&&Directory.Exists(backup)&&!File.Exists(pending),"Native migration verification");
     Run(root,true,"wallpaper");
     Require(MigCurrent(backup,old,PublisherKey)=="1.66.74","Original signed backup verification");
     Console.WriteLine("NATIVE75_SIGNED_MIGRATION_FIXTURE_PASS");
    }
   }
   return 0;
  }catch(Exception e){Console.Error.WriteLine("MIGRATION_FIXTURE_FAIL "+e.GetType().Name+": "+e.Message);return 1;}
 }
#endif
