// Native-v2 full executable update proof; compiled into 75 candidate, CI entry only
// until production handoff and publisher-signed feed acceptance are implemented.
#if HOJA_NATIVE_MIGRATION_TEST
 static byte[] V2Envelope(string root,Manifest baseline,RSACryptoServiceProvider key,string version,bool broken,byte[] replacementSetup,out Dictionary<string,byte[]> blobs){
  blobs=new Dictionary<string,byte[]>();var files=new List<object>();
  var paths=new List<string>();foreach(Entry e in baseline.Files)paths.Add(e.Path);paths.Add("Setup.exe");
  foreach(string path in paths){
   byte[] bytes=File.ReadAllBytes(LocalPath(root,path));
   if(path=="local/TeacherToolsLocal/release.json"){
    var d=new JavaScriptSerializer().Deserialize<Dictionary<string,object>>(Encoding.UTF8.GetString(bytes).TrimStart('\uFEFF'));
    string previous=Text(d,"version");d["version"]=version;d["release"]=Text(d,"release").Replace("-V"+previous+"-","-V"+version+"-");bytes=JsonBytes(d);
   }else if(path=="local/TeacherToolsLocal/dashboard.html"){
    bytes=broken?Encoding.UTF8.GetBytes("<!doctype html><title>broken v2 fixture</title>"):Encoding.UTF8.GetBytes(Encoding.UTF8.GetString(bytes).Replace("1.66.75",version));
   }else if(path=="Setup.exe")bytes=replacementSetup;
   else if(path=="bin/HOJA-Native-Server.exe"||path=="bin/HOJA-Native-Launch-Lab.exe"||path=="bin/WebView2Loader.dll"){
    // Keep the known executable code; change the file bytes to exercise native replacement.
    var b=new List<byte>(bytes);b.AddRange(Encoding.ASCII.GetBytes("HOJA SIGNED NATIVE V2 "+version));bytes=b.ToArray();
   }
   string hash=HashBytes(bytes);blobs[hash]=bytes;files.Add(new Dictionary<string,object>{{"path",path},{"sha256",hash},{"bytes",bytes.Length}});
  }
  byte[] raw=JsonBytes(new Dictionary<string,object>{{"schema","TT-NATIVE-SNAPSHOT-2"},{"channel","native-v2"},{"kernel",2},{"version",version},{"bases",new[]{Hash(LocalPath(root,"local/TeacherToolsLocal/release.json"))}},{"files",files}});
  return JsonBytes(new Dictionary<string,object>{{"payload",Convert.ToBase64String(raw)},{"signature",Convert.ToBase64String(key.SignData(raw,"SHA256"))}});
 }
 static void V2Fixture(string work,string root,string newSetup,RSACryptoServiceProvider key){
  string pub=key.ToXmlString(false);
  var baseline=Load(Path.Combine(root,"manifest.json"));var paths=new List<string>();foreach(Entry e in baseline.Files)paths.Add(e.Path);paths.Add("Setup.exe");
  var kernel=new NativeUpdateKernel(root,paths,true);
  string setup=Path.Combine(root,"Setup.exe"),server=LocalPath(root,"bin/HOJA-Native-Server.exe"),dll=LocalPath(root,"bin/WebView2Loader.dll");
  string oldSetup=Hash(setup),oldServer=Hash(server),oldDll=Hash(dll);
  string sentinel=LocalPath(root,"local/TeacherToolsLocal/migration-test-data.keep");
  string replacement=Path.Combine(work,"HOJA-NATIVE-UPDATE-REPLACEMENT.exe");File.Copy(newSetup,replacement);
  // The new launcher is separately compiled with different assembly metadata, not patched executable bytes.
  byte[] replacementBytes=File.ReadAllBytes(replacement);Require(HashBytes(replacementBytes)!=oldSetup,"Replacement launcher must differ");
  Dictionary<string,byte[]> blobs;byte[] bad=V2Envelope(root,baseline,key,"1.66.76",true,replacementBytes,out blobs);
  string token=kernel.Prepare(bad,pub,"1.66.75",(sha,length)=>blobs[sha]);kernel.Apply(token);
  Require(Hash(setup)!=oldSetup&&Hash(server)!=oldServer&&Hash(dll)!=oldDll,"V2 native replacements not applied");
  // Simulate process/power loss before readiness: no launch is needed to recover.
  Require(kernel.Recover()&&Hash(setup)==oldSetup&&Hash(server)==oldServer&&Hash(dll)==oldDll&&ReadVersion(root)=="1.66.75","V2 interrupted transaction recovery");
  Console.WriteLine("V2_NATIVE_INTERRUPTION_ROLLBACK_PASS");
  bool ready=false,serverReady=false,failed=false;token=kernel.Prepare(bad,pub,"1.66.75",(sha,length)=>blobs[sha]);kernel.Apply(token);
  try{Run(root,true,"window",()=>{ready=true;},_=>{serverReady=true;});}catch(IOException){failed=true;}
  Require(failed&&serverReady&&!ready&&kernel.Recover()&&Hash(setup)==oldSetup&&ReadVersion(root)=="1.66.75","V2 broken board rollback");
  Console.WriteLine("V2_NATIVE_BROKEN_BOARD_ROLLBACK_PASS");
  byte[] good=V2Envelope(root,baseline,key,"1.66.76",false,replacementBytes,out blobs);
  // Exact same allowlist and RSA signature remain mandatory for native files.
  bool rejected=false;try{kernel.Prepare(Encoding.UTF8.GetBytes("{}"),pub,"1.66.75",(sha,length)=>blobs[sha]);}catch(IOException){rejected=true;}
  Require(rejected&&Hash(setup)==oldSetup,"Unsigned native update accepted");
  Console.WriteLine("V2_UNSIGNED_NATIVE_UPDATE_REJECT_PASS");
  token=kernel.Prepare(good,pub,"1.66.75",(sha,length)=>blobs[sha]);kernel.Apply(token);
  bool accepted=false;
  Run(root,true,"window",()=>{kernel.Confirm(token,"1.66.76");accepted=true;});
  Require(accepted&&kernel.VerifyInstalledSnapshot(pub)=="1.66.76"&&!kernel.Recover()&&Hash(setup)==HashBytes(replacementBytes)&&Hash(server)!=oldServer&&Hash(dll)!=oldDll&&File.ReadAllText(sentinel)=="synthetic classroom data","V2 signed native update commit");
  Run(root,true,"wallpaper");
  Console.WriteLine("V2_75_TO_76_NATIVE_SETUP_DLL_AUTO_TRANSACTION_PASS");
 }
#endif
