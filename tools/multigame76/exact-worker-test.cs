// CI-only exact-overlay test. The real 75 origin is verified with PublisherKey.
// Only the isolated update envelope uses an ephemeral test key.
 static byte[] Exact76Envelope(string root,string overlay,Manifest baseline,RSACryptoServiceProvider key,bool broken,bool extra,out Dictionary<string,byte[]> blobs){
  blobs=new Dictionary<string,byte[]>();var entries=new List<object>();
  var paths=new List<string>();foreach(Entry e in baseline.Files)paths.Add(e.Path);paths.Add("Setup.exe");
  foreach(string path in paths){
   string source=LocalPath(overlay,path);byte[] bytes=File.ReadAllBytes(File.Exists(source)?source:LocalPath(root,path));
   if(broken&&path=="local/TeacherToolsLocal/dashboard.html")bytes=Encoding.UTF8.GetBytes("<!doctype html><title>intentional CI readiness failure</title>");
   string sha=HashBytes(bytes);blobs[sha]=bytes;entries.Add(new Dictionary<string,object>{{"path",path},{"sha256",sha},{"bytes",bytes.Length}});
  }
  if(extra){byte[] b=Encoding.UTF8.GetBytes("unexpected");string sha=HashBytes(b);blobs[sha]=b;entries.Add(new Dictionary<string,object>{{"path","bin/unapproved.exe"},{"sha256",sha},{"bytes",b.Length}});}
  byte[] raw=JsonBytes(new Dictionary<string,object>{{"schema","TT-NATIVE-SNAPSHOT-2"},{"channel","native-v2"},{"kernel",2},{"version","1.66.76"},{"bases",new[]{Hash(LocalPath(root,"local/TeacherToolsLocal/release.json"))}},{"files",entries}});
  return JsonBytes(new Dictionary<string,object>{{"payload",Convert.ToBase64String(raw)},{"signature",Convert.ToBase64String(key.SignData(raw,"SHA256"))}});
 }
 static int CiExact76(string[] args){
  try{
   Require(args.Length==2&&Environment.GetEnvironmentVariable("GITHUB_ACTIONS")=="true","CI only");
   string work=Path.GetFullPath(args[1]),temp=Path.GetFullPath(Environment.GetEnvironmentVariable("RUNNER_TEMP")).TrimEnd(Path.DirectorySeparatorChar)+Path.DirectorySeparatorChar;
   Require(work.StartsWith(temp,StringComparison.OrdinalIgnoreCase)&&Path.GetFileName(work)=="native76-exact-fixture","Exact test root");
   string root=Path.Combine(work,InstallName),overlay=Path.Combine(work,"overlay");
   Require(V2VerifyCurrent(root,PublisherKey)=="1.66.75","Exact signed base");
   var baseline=Load(Path.Combine(root,"manifest.json"));var k=V2Kernel(root,baseline);
   string sentinel=LocalPath(root,"local/TeacherToolsLocal/classroom-preservation-test.keep"),pref=Path.Combine(root,"native-auto-update.txt"),probe=Path.Combine(root,"update-profile-probe");
   File.WriteAllText(sentinel,"synthetic classroom data");File.WriteAllText(pref,"off");File.WriteAllText(probe,"seed");Run(root,true,"window");File.WriteAllText(probe,"verify");
   string original=Hash(LocalPath(root,"bin/HOJA-Native-Launch-Lab.exe")),trust=Hash(Path.Combine(root,"native-migration-origin.json")),bootstrap=Hash(Path.Combine(root,"HOJA-Start.exe"));
   Action preserved=()=>Require(File.ReadAllText(sentinel)=="synthetic classroom data"&&File.ReadAllText(pref)=="off"&&Hash(Path.Combine(root,"native-migration-origin.json"))==trust&&Hash(Path.Combine(root,"HOJA-Start.exe"))==bootstrap,"Classroom data/preferences/trust changed");
   using(var key=new RSACryptoServiceProvider(2048)){
    key.PersistKeyInCsp=false;string pub=key.ToXmlString(false);Dictionary<string,byte[]> blobs;
    byte[] unexpected=Exact76Envelope(root,overlay,baseline,key,false,true,out blobs);
    bool denied=false;try{k.Prepare(unexpected,pub,"1.66.75",(sha,len)=>blobs[sha]);}catch(IOException){denied=true;}Require(denied&&!k.HasPending,"Unapproved inventory accepted");
    byte[] good=Exact76Envelope(root,overlay,baseline,key,false,false,out blobs);
    denied=false;try{k.Prepare(good,PublisherKey,"1.66.75",(sha,len)=>blobs[sha]);}catch(IOException){denied=true;}Require(denied&&!k.HasPending,"Test signature accepted as publisher");
    Console.WriteLine("EXACT76_INVENTORY_AND_SIGNATURE_REJECTION_PASS");
    string token=k.Prepare(good,pub,"1.66.75",(sha,len)=>blobs[sha]);k.Apply(token);Require(k.VerifyPendingSnapshot(pub)=="1.66.76","Pending identity");
    Require(k.Recover()&&Hash(LocalPath(root,"bin/HOJA-Native-Launch-Lab.exe"))==original&&V2VerifyCurrent(root,PublisherKey)=="1.66.75","Interrupted exact update rollback");preserved();Run(root,true,"window");
    Console.WriteLine("EXACT76_INTERRUPTION_ROLLBACK_AND_MEMO_PASS");
    byte[] bad=Exact76Envelope(root,overlay,baseline,key,true,false,out blobs);
    token=k.Prepare(bad,pub,"1.66.75",(sha,len)=>blobs[sha]);k.Apply(token);bool ready=false,serverReady=false,failed=false;
    try{Run(root,true,"window",()=>ready=true,_=>serverReady=true);}catch(IOException){failed=true;}
    Require(failed&&serverReady&&!ready&&k.Recover()&&V2VerifyCurrent(root,PublisherKey)=="1.66.75","Failed readiness rollback");preserved();Run(root,true,"window");
    Console.WriteLine("EXACT76_READINESS_ROLLBACK_AND_MEMO_PASS");
    good=Exact76Envelope(root,overlay,baseline,key,false,false,out blobs);
    token=k.Prepare(good,pub,"1.66.75",(sha,len)=>blobs[sha]);k.Apply(token);bool accepted=false;
    Run(root,true,"window",()=>{Require(k.VerifyPendingSnapshot(pub)=="1.66.76","Exact signed target");k.Confirm(token,"1.66.76");accepted=true;});
    Require(accepted&&k.VerifyInstalledSnapshot(pub)=="1.66.76"&&!k.Recover(),"Target commit");preserved();
    Require(Hash(LocalPath(root,"bin/HOJA-Native-Launch-Lab.exe"))==Hash(LocalPath(overlay,"bin/HOJA-Native-Launch-Lab.exe")),"Exact tested launcher mismatch");
    Require(!File.Exists(Path.Combine(root,"multigame-candidate.flag"))&&!Directory.Exists(Path.Combine(root,"multigame-native-broker")),"Default-off unexpectedly activated");
    Run(root,true,"wallpaper");preserved();
    Console.WriteLine("EXACT76_SIGNED_OVERLAY_UPDATE_AND_REAL_WEBVIEW_MEMO_PASS");
   }return 0;
  }catch(Exception e){Console.Error.WriteLine("EXACT76_FAIL "+e);return 1;}
 }

// Additional test-only worker exercise. Authenticate the original 75 first,
// then clone its program inventory with a separately signed CI-only bootstrap.
// The 76 dashboard/native launcher overlay is unchanged from its passing CI.
 static string ExactWorkerScope(string parent){
  Require(Environment.GetEnvironmentVariable("GITHUB_ACTIONS")=="true","CI worker only");
  string temp=Path.GetFullPath(Environment.GetEnvironmentVariable("RUNNER_TEMP")).TrimEnd(Path.DirectorySeparatorChar)+Path.DirectorySeparatorChar;
  parent=Path.GetFullPath(parent);Require(parent.StartsWith(temp,StringComparison.OrdinalIgnoreCase)&&Path.GetFileName(Path.GetDirectoryName(parent))=="native76-exact-fixture"&&(Path.GetFileName(parent)=="worker-auto"||Path.GetFileName(parent)=="worker-manual"),"CI worker fixture scope");return parent;
 }
 static int CiExact76Worker(){
  try{
   string exe=Path.GetFullPath(Application.ExecutablePath),parent=ExactWorkerScope(Path.GetDirectoryName(Path.GetDirectoryName(Path.GetDirectoryName(exe))));
   string root=Path.Combine(parent,InstallName),feed=Path.Combine(parent,"fixture-feed");Plain(feed);
   string key=Encoding.UTF8.GetString(MigRead(Path.Combine(feed,"key.xml"),8192)),boot=Encoding.UTF8.GetString(MigRead(Path.Combine(feed,"bootstrap.txt"),8192));
   string temp=Path.GetFullPath(Environment.GetEnvironmentVariable("RUNNER_TEMP")).TrimEnd(Path.DirectorySeparatorChar)+Path.DirectorySeparatorChar;
   Require(boot.StartsWith(temp,StringComparison.OrdinalIgnoreCase)&&Path.GetFileName(boot)=="exact76-worker-ci.exe","CI bootstrap path");
   string mode=V2TakeTicket(root,key,boot);
   return V2Host(root,key,mode,true,()=>MigRead(Path.Combine(feed,"latest.json"),524288),(sha,length)=>{
    Require(Regex.IsMatch(sha,@"\A[a-f0-9]{64}\z")&&length>0&&length<=16*1024*1024,"Fixture blob request");return MigRead(Path.Combine(feed,sha+".bin"),16*1024*1024);
   });
  }catch(Exception e){Console.Error.WriteLine("EXACT76_WORKER_CHILD_FAIL "+e);return 1;}
 }
 static void ExactWorkerFeed(string feed,byte[] envelope,Dictionary<string,byte[]> blobs){
  File.WriteAllBytes(Path.Combine(feed,"latest.json"),envelope);
  foreach(var pair in blobs)File.WriteAllBytes(Path.Combine(feed,pair.Key+".bin"),pair.Value);
 }
 static void ExactWorkerCase(string work,bool manual,RSACryptoServiceProvider key){
  string source=Path.Combine(work,InstallName),overlay=Path.Combine(work,"overlay");
  Require(V2VerifyCurrent(source,PublisherKey)=="1.66.75","Publisher baseline");
  var doc=MigDocument(Path.Combine(source,MigOrigin),PublisherKey);
  string parent=ExactWorkerScope(Path.Combine(work,manual?"worker-manual":"worker-auto"));Dir(parent);
  string root=Path.Combine(parent,InstallName);Dir(root);CopyBetaData(source,root,"",new HashSet<string>(StringComparer.OrdinalIgnoreCase));
  string setup=Path.Combine(root,"Setup.exe"),bootstrap=Path.Combine(root,V2BootstrapName);
  File.Copy(Application.ExecutablePath,setup,true);File.Copy(Application.ExecutablePath,bootstrap,true);
  doc["setupSha256"]=Hash(setup);byte[] raw=JsonBytes(doc);string pub=key.ToXmlString(false);
  File.WriteAllBytes(Path.Combine(root,MigOrigin),JsonBytes(new Dictionary<string,object>{{"payload",Convert.ToBase64String(raw)},{"signature",Convert.ToBase64String(key.SignData(raw,"SHA256"))}}));
  Require(V2VerifyCurrent(root,pub)=="1.66.75","CI-only authenticated clone");
  string feed=Path.Combine(parent,"fixture-feed");Dir(feed);
  File.WriteAllText(Path.Combine(feed,"key.xml"),pub,new UTF8Encoding(false));File.WriteAllText(Path.Combine(feed,"bootstrap.txt"),Application.ExecutablePath,new UTF8Encoding(false));
  string sentinel=LocalPath(root,"local/TeacherToolsLocal/classroom-preservation-test.keep"),pref=Path.Combine(root,"native-auto-update.txt"),probe=Path.Combine(root,"update-profile-probe");
  File.WriteAllText(sentinel,"synthetic classroom data");File.WriteAllText(pref,manual?"off":"on");File.WriteAllText(probe,"seed");Run(root,true,"window");File.WriteAllText(probe,"verify");
  string initial=Hash(LocalPath(root,"bin/HOJA-Native-Launch-Lab.exe")),origin=Hash(Path.Combine(root,MigOrigin)),bootstrapHash=Hash(bootstrap),setupHash=Hash(setup);
  var baseline=Load(Path.Combine(root,"manifest.json"));var modes=new List<string>();Dictionary<string,byte[]> blobs;
  Func<bool,int> run=(requestManual)=>{modes.Clear();return V2Bootstrap(root,pub,requestManual,mode=>{modes.Add(mode);return V2StartWorker(root,mode,pub,true);});};
  Action preserved=()=>Require(File.ReadAllText(sentinel)=="synthetic classroom data"&&File.ReadAllText(pref)==(manual?"off":"on")&&Hash(Path.Combine(root,MigOrigin))==origin&&Hash(bootstrap)==bootstrapHash&&Hash(setup)==setupHash,"Classroom settings or bootstrap changed");
  if(!manual){
   byte[] bad=Exact76Envelope(root,overlay,baseline,key,true,false,out blobs);ExactWorkerFeed(feed,bad,blobs);
   Require(run(false)==0&&String.Join(",",modes)=="normal,accept,skip"&&V2VerifyCurrent(root,pub)=="1.66.75"&&Hash(LocalPath(root,"bin/HOJA-Native-Launch-Lab.exe"))==initial,"External worker failed-readiness rollback");
   preserved();Console.WriteLine("EXACT76_REAL_WORKER_ROLLBACK_PASS");
  }
  byte[] good=Exact76Envelope(root,overlay,baseline,key,false,false,out blobs);ExactWorkerFeed(feed,good,blobs);
  if(manual){
   Require(run(false)==0&&String.Join(",",modes)=="normal"&&V2VerifyCurrent(root,pub)=="1.66.75","Auto off ignored");preserved();
   Console.WriteLine("EXACT76_REAL_WORKER_AUTO_OFF_PASS");
  }
  Require(run(manual)==0&&String.Join(",",modes)==(manual?"manual,accept":"normal,accept")&&V2VerifyCurrent(root,pub)=="1.66.76","External worker update");
  Require(Hash(LocalPath(root,"bin/HOJA-Native-Launch-Lab.exe"))==Hash(LocalPath(overlay,"bin/HOJA-Native-Launch-Lab.exe"))&&!V2Kernel(root,baseline).HasPending,"Exact 76 launcher / transaction");
  Require(!File.Exists(Path.Combine(root,"multigame-candidate.flag"))&&!Directory.Exists(Path.Combine(root,"multigame-native-broker")),"Default off violated");preserved();
  Require(run(false)==0&&String.Join(",",modes)=="normal"&&V2VerifyCurrent(root,pub)=="1.66.76","Second startup / equal-version no reinstall");preserved();
  Console.WriteLine(manual?"EXACT76_REAL_WORKER_MANUAL_UPDATE_PASS":"EXACT76_REAL_WORKER_AUTOMATIC_UPDATE_PASS");
 }
 static int CiExact76Process(string[] args){
  try{
   Require(args.Length==2&&Environment.GetEnvironmentVariable("GITHUB_ACTIONS")=="true","CI only");
   string work=Path.GetFullPath(args[1]);ExactWorkerScope(Path.Combine(work,"worker-auto"));
   using(var key=new RSACryptoServiceProvider(2048)){key.PersistKeyInCsp=false;ExactWorkerCase(work,false,key);ExactWorkerCase(work,true,key);}
   return 0;
  }catch(Exception e){Console.Error.WriteLine("EXACT76_PROCESS_FAIL "+e);return 1;}
 }
