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
