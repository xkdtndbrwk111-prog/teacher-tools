// Isolated migration fixtures. Compile only with HOJA_NATIVE_MIGRATION_TEST.
#if HOJA_NATIVE_MIGRATION_TEST
 static void MigMakeTarget(string package,string root,RSACryptoServiceProvider key,bool broken,string newSetup){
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
  File.Copy(newSetup,Path.Combine(package,"Setup.exe"));
  File.Copy(Path.Combine(root,"native-current-signed.json"),Path.Combine(package,"migration-source-signed.json"));
  byte[] raw=JsonBytes(new Dictionary<string,object>{{"schema",MigSchema},{"from",ReadVersion(root)},{"fromReleaseSha256",Hash(LocalPath(root,"local/TeacherToolsLocal/release.json"))},{"fromSnapshotSha256",Hash(Path.Combine(package,"migration-source-signed.json"))},{"fromSetupSha256",Hash(Path.Combine(root,"Setup.exe"))},{"to","1.66.75"},{"manifestSha256",Hash(Path.Combine(package,"manifest.json"))},{"setupSha256",Hash(Path.Combine(package,"Setup.exe"))}});
  File.WriteAllBytes(Path.Combine(package,"migration-signed.json"),JsonBytes(new Dictionary<string,object>{{"payload",Convert.ToBase64String(raw)},{"signature",Convert.ToBase64String(key.SignData(raw,"SHA256"))}}));
 }
 static int CiNativeMigration(string[] args){
  try{
   Require(args.Length==5&&Environment.GetEnvironmentVariable("GITHUB_ACTIONS")=="true","CI only");
   string work=Path.GetFullPath(args[1]),temp=Path.GetFullPath(Environment.GetEnvironmentVariable("RUNNER_TEMP")).TrimEnd(Path.DirectorySeparatorChar)+Path.DirectorySeparatorChar;
   Require(work.StartsWith(temp,StringComparison.OrdinalIgnoreCase)&&Path.GetFileName(work)=="native75-migration-fixture","Fixture root only");
   string root=Path.Combine(work,InstallName);
   string newSetup=Path.GetFullPath(args[2]);Require(newSetup.StartsWith(temp,StringComparison.OrdinalIgnoreCase)&&Path.GetFileName(newSetup)=="HOJA-NATIVE-MIGRATION-CANDIDATE.exe","Production candidate fixture");Plain(newSetup);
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
     MigMakeTarget(good,root,key,false,newSetup);MigMakeTarget(bad,root,key,true,newSetup);
     byte[] signed=File.ReadAllBytes(Path.Combine(good,"migration-signed.json"));
     File.WriteAllText(Path.Combine(good,"migration-signed.json"),"{}");
     bool denied=false;try{MigApply(work,root,good,PublisherKey,pub,_=>{throw new Exception("unexpected ready");});}catch(IOException){denied=true;}
     Require(denied&&MigCurrent(root,old,PublisherKey)=="1.66.74","Tampered migration accepted");
     File.WriteAllBytes(Path.Combine(good,"migration-signed.json"),signed);
     Console.WriteLine("MIGRATION_TAMPER_REJECT_PASS");
     // Simulate interruption after the first rename: no new root yet.
     string backup=MigFile(work,MigBackup),pending=MigFile(work,MigPending);
     MigWrite(pending,Encoding.ASCII.GetBytes(MigSchema));Directory.Move(root,backup);MigRecover(work,root,good,PublisherKey,pub);
     Require(MigCurrent(root,old,PublisherKey)=="1.66.74"&&File.ReadAllText(sentinel)=="synthetic classroom data","Interrupted migration recovery");
     Console.WriteLine("MIGRATION_INTERRUPTED_RENAME_RECOVERY_PASS");
     bool rolledBack=false,brokenServerReady=false,brokenBoardReady=false;try{MigApply(work,root,bad,PublisherKey,pub,commit=>Run(root,true,"window",()=>{brokenBoardReady=true;commit();},_=>{brokenServerReady=true;}));}catch(Exception e){rolledBack=true;Console.WriteLine("MIGRATION_EXPECTED_BOARD_FAILURE "+e.GetType().Name+": "+e.Message);}
     Require(rolledBack&&brokenServerReady&&!brokenBoardReady&&MigCurrent(root,old,PublisherKey)=="1.66.74"&&Hash(LocalPath(root,"bin/HOJA-Native-Server.exe"))==originalHash&&File.ReadAllText(sentinel)=="synthetic classroom data","Failed readiness rollback");
     Run(root,true,"window");Console.WriteLine("MIGRATION_BROKEN_READINESS_ROLLBACK_PASS");
     bool newServerReady=false,newBoardReady=false;
     MigApply(work,root,good,PublisherKey,pub,commit=>Run(root,true,"window",()=>{newBoardReady=true;commit();},_=>{newServerReady=true;}));
     Require(newServerReady&&newBoardReady,"New server and WebView2 readiness missing");
     Console.WriteLine("MIGRATION_NEW_SERVER_AND_BOARD_READY_PASS");
     Require(ReadVersion(root)=="1.66.75"&&Hash(LocalPath(root,"bin/HOJA-Native-Server.exe"))!=originalHash&&File.ReadAllText(sentinel)=="synthetic classroom data"&&Directory.Exists(backup)&&!File.Exists(pending),"Native migration verification");
     MigVerifyOrigin(root,pub);
     Require(Hash(Path.Combine(root,"Setup.exe"))==Hash(newSetup),"Installed production candidate launcher mismatch");
     Run(root,true,"wallpaper");
     Require(MigCurrent(backup,old,PublisherKey)=="1.66.74","Original signed backup verification");
     Console.WriteLine("NATIVE75_SIGNED_MIGRATION_FIXTURE_PASS");
     string replacement=Path.GetFullPath(args[3]);Require(replacement.StartsWith(temp,StringComparison.OrdinalIgnoreCase)&&Path.GetFileName(replacement)=="HOJA-NATIVE-UPDATE-NEXT.exe","Next launcher fixture");Plain(replacement);
     V2Fixture(work,root,replacement,key);
     string nextTest=Path.GetFullPath(args[4]);Require(nextTest.StartsWith(temp,StringComparison.OrdinalIgnoreCase)&&Path.GetFileName(nextTest)=="HOJA-NATIVE-UPDATE-TEST-NEXT.exe","Next test host");Plain(nextTest);
     V2ProcessFixture(work,backup,nextTest,key);
    }
   }
   return 0;
  }catch(Exception e){Console.Error.WriteLine("MIGRATION_FIXTURE_FAIL "+e.GetType().Name+": "+e.Message);return 1;}
 }
#endif
