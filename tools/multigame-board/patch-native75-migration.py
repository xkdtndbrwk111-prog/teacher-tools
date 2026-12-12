"""Build the native migration candidate and isolated fixture from the exact pinned source."""
from pathlib import Path
import sys
source,kernel,out,mode=map(str,sys.argv[1:])
assert mode in ("candidate","test")
base=Path(__file__).parent
src=Path(source).read_text(encoding="utf-8-sig")
k=Path(kernel).read_text(encoding="utf-8-sig")
def replace(s,a,b):
    assert s.count(a)==1,a
    return s.replace(a,b,1)
core="\n".join((base/n).read_text(encoding="utf-8") for n in ("native75-migration-core.cs","native75-v2-host.cs"))
fixture=("\n".join((base/n).read_text(encoding="utf-8") for n in ("native75-migration-test.cs","native75-v2-transaction-test.cs"))) if mode=="test" else ""
anchor=" [STAThread] static int Main(string[] args){"
src=replace(src,anchor,core+"\n"+fixture+"\n"+anchor)
if mode=="test":
    src=replace(src,anchor,anchor+'\n#if HOJA_NATIVE_MIGRATION_TEST\n  if(args.Length>0&&args[0]=="--ci-native-migration")return CiNativeMigration(args);\n  if(args.Length==1&&args[0]=="--ci-native-v2-host")return CiV2Host();\n#endif\n')
# Fixed old native snapshot feed remains v1; native v2 has an independent baseline.
src=replace(src,'/stable/native-v1/";','/stable/native-v2/";')
src=replace(src,'    string betaBackup=Path.Combine(parent,"previous-beta-backup");','    if(installed)Require(!File.Exists(Path.Combine(parent,MigPending))&&!Directory.Exists(Path.Combine(parent,MigPending)),"설치 전환이 중단되었습니다. 압축을 푼 새 Setup.exe를 다시 실행하세요.");\n    if(!installed){if(MigExternalInstall(parent,root,package,ci))return 0;}\n    if(installed)MigVerifyOrigin(root,PublisherKey);\n    string betaBackup=Path.Combine(parent,"previous-beta-backup");')
# Do not let the legacy unsigned beta replacement path take over a signed native migration.
src=replace(src,'      ReplaceBeta(root,package,manifest,m,betaBackup);','      throw new IOException("Native migration required; existing installation preserved.");')
# Fresh install also needs the same authenticated origin; no unsigned Setup fallback.
src=replace(src,'       File.Copy(Application.ExecutablePath,Path.Combine(stage,"Setup.exe"));Directory.Move(stage,root);fresh=true;','       File.Copy(Application.ExecutablePath,Path.Combine(stage,"Setup.exe"));File.Copy(Path.Combine(package,"migration-signed.json"),Path.Combine(stage,MigOrigin));File.Copy(Path.Combine(stage,"Setup.exe"),Path.Combine(stage,V2BootstrapName));MigVerifyOrigin(stage,PublisherKey);Verify(stage,Load(Path.Combine(stage,"manifest.json")));Directory.Move(stage,root);fresh=true;')
# Add external snapshot verification without weakening existing fixed file rules.
k=replace(k,' public string VerifyInstalledSnapshot(string publicKey){',' public string VerifySnapshotEnvelope(byte[] envelope,string publicKey){\n  var release=Decode(Read(Local(root,ReleasePath,false),MaxFile),MaxEnvelope);string version=Text(release,"version");ReadManifest(envelope,publicKey,version,true);return version;\n }\n public string VerifyInstalledSnapshot(string publicKey){')

# Keep the old v1 rules for verifying 74; opt into the new format explicitly.
k=replace(k,' readonly string root,tx;',' readonly string root,tx;\n readonly bool nativeV2;\n bool AllowedProgram(string p){return ProgramPath(p)||(nativeV2&&p=="Setup.exe");}\n bool CanReplace(string p){return nativeV2?AllowedProgram(p):MutablePath(p);}')
k=replace(k,'Require(allowed.Contains(name)&&ProgramPath(name),"Program allowlist");','Require(allowed.Contains(name)&&AllowedProgram(name),"Program allowlist");')
k=replace(k,'public NativeUpdateKernel(string installation,IEnumerable<string> trustedProgramPaths){','public NativeUpdateKernel(string installation,IEnumerable<string> trustedProgramPaths,bool nativeV2=false){\n  this.nativeV2=nativeV2;')
k=replace(k,'Require(ProgramPath(p)&&insensitive.Add(p)&&allowed.Add(p),"Invalid trusted program inventory");','Require(AllowedProgram(p)&&insensitive.Add(p)&&allowed.Add(p),"Invalid trusted program inventory");')
k=replace(k,'Require(Text(m,"schema")=="TT-NATIVE-SNAPSHOT-1"&&Text(m,"channel")=="online-pilot"&&Convert.ToInt32(Val(m,"kernel"))==1&&VersionValid(version),"Manifest contract");','Require(Text(m,"schema")== (nativeV2?"TT-NATIVE-SNAPSHOT-2":"TT-NATIVE-SNAPSHOT-1")&&Text(m,"channel")== (nativeV2?"native-v2":"online-pilot")&&Convert.ToInt32(Val(m,"kernel"))==(nativeV2?2:1)&&VersionValid(version),"Manifest contract");')
k=replace(k,'allowed.Contains(path)&&ProgramPath(path)&&seen.Add(path)','allowed.Contains(path)&&AllowedProgram(path)&&seen.Add(path)')
k=replace(k,'Require(MutablePath(path),"Fixed native file requires a new manual installer: "+path);','Require(CanReplace(path),"Fixed native file requires a new manual installer: "+path);')
k=replace(k,'allowed.Contains(name)&&MutablePath(name)&&seen.Add(name)','allowed.Contains(name)&&CanReplace(name)&&seen.Add(name)')
# Setup changes must be applied last, by a process executing outside the installed path.
k=replace(k,'  foreach(Item f in j.Files)Atomic(Local(root,f.Path,true),Read(Local(NewRoot,f.Path,false),MaxFile));','  if(nativeV2){\n   string own=System.Reflection.Assembly.GetExecutingAssembly().Location;\n   Require(!Path.GetFullPath(own).StartsWith(root.TrimEnd(Path.DirectorySeparatorChar)+Path.DirectorySeparatorChar,StringComparison.OrdinalIgnoreCase),"Native update requires an external worker");\n   foreach(Item f in j.Files)if(f.Path!="Setup.exe")Atomic(Local(root,f.Path,true),Read(Local(NewRoot,f.Path,false),MaxFile));\n   foreach(Item f in j.Files)if(f.Path=="Setup.exe")Atomic(Local(root,f.Path,true),Read(Local(NewRoot,f.Path,false),MaxFile));\n  }else foreach(Item f in j.Files)Atomic(Local(root,f.Path,true),Read(Local(NewRoot,f.Path,false),MaxFile));')


# Stable recovery launcher routes normal and manual startup through an authenticated, external replaceable host.
src=replace(src,anchor,anchor+'''
  try{
   string r=V2Root(),exe=Application.ExecutablePath;
   if(args.Length==1&&args[0]==V2HostSwitch){
    string mode=V2TakeTicket(r,PublisherKey);
    return V2Host(r,PublisherKey,mode,false,()=>FeedGet("latest.json",524288),(sha,length)=>FeedGet("blobs/"+sha+".bin",length));
   }
   if((args.Length==0||(args.Length==1&&(args[0]=="--start"||args[0]=="--manual-update")))&&V2IsInstalledExe(r,exe)){
    bool manual=args.Length==1&&args[0]=="--manual-update";
    if(SamePath(exe,Path.Combine(r,V2BootstrapName)))return V2Bootstrap(r,PublisherKey,manual,mode=>V2StartWorker(r,mode,PublisherKey));
    V2LaunchBootstrap(r,manual);return 0;
   }
  }catch(Exception e){MessageBox.Show(e.Message,"호자보드 자동 업데이트",MessageBoxButtons.OK,MessageBoxIcon.Error);return 1;}
''')
# Other installed operations retain current dialogs/settings, but use v2 full inventory verification.
first=src.index('    // Even a valid signed web snapshot must not supersede the initial native baseline.')
last=src.index('    bool resetResume=ResetPendingExists(root);',first)
src=src[:first]+'''    V2VerifyCurrent(root,PublisherKey);
    var kernel=V2Kernel(root,installedInventory);
    string verificationKey=PublisherKey;
'''+src[last:]
# The normal update route above is the only v2 update path. Never write native files from the installed host.
src=replace(src,'    if(ciUpdate)CiUpdateCycle(root,installedInventory);\n    else if(installed&&!ciInstalled&&ShouldCheckUpdate(root,ConsumeManualUpdate(root)||manualUpdate))StartWithUpdate(root,installedInventory,kernel,PublisherKey,false,"wallpaper",\n     ()=>FeedGet("latest.json",524288),(sha,length)=>FeedGet("blobs/"+sha+".bin",length));\n    else Run(root,ci||ciInstalled,(ci||ciInstalled)?args[1]:"wallpaper");','    Require(!ciUpdate,"Use isolated native-v2 fixture");\n    Run(root,ci||ciInstalled,(ci||ciInstalled)?args[1]:"wallpaper");')
# Existing user-owned shortcut must be an exact old/new HOJA target, and its startup choice is preserved.
src=replace(src,'Require(SamePath(path.ToString(),exe)&&args.ToString()=="--start"','Require((SamePath(path.ToString(),exe)||(!verifyWork&&SamePath(exe,Path.Combine(root,V2BootstrapName))&&SamePath(path.ToString(),Path.Combine(root,"Setup.exe"))))&&args.ToString()=="--start"')
src=replace(src,'string file=Path.Combine(folder,LinkName),exe=Path.Combine(root,"Setup.exe"),icon=','string file=Path.Combine(folder,LinkName),exe=Path.Combine(root,V2BootstrapName),icon=')
src=replace(src,'VerifyShortcut(Path.Combine(folder,LinkName),Path.Combine(root,"Setup.exe"),root,true);','VerifyShortcut(Path.Combine(folder,LinkName),Path.Combine(root,V2BootstrapName),root,true);')
src=replace(src,' [DllImport("user32.dll")] static extern uint GetWindowThreadProcessId',' static void V2RefreshShortcuts(string root){\n  try{SetShortcut(root,false,true,false);string startup=Environment.GetFolderPath(Environment.SpecialFolder.Startup);if(File.Exists(Path.Combine(startup,LinkName)))SetShortcut(root,true,true,false);}\n  catch(Exception e){MessageBox.Show("설치 전환 완료. 바로가기 갱신 확인 필요: "+e.Message,"호자보드");}\n }\n [DllImport("user32.dll")] static extern uint GetWindowThreadProcessId')
# Add signed pending snapshot verification; immutable 74 parser retained.
k=replace(k,' public string TargetVersion(byte[] envelope,string publicKey,string currentVersion){',' public bool HasPending{get{Plain(tx);return File.Exists(Pending);}}\n public string PendingToken{get{return ReadJournal().Token;}}\n public string VerifyPendingSnapshot(string key){Require(nativeV2,"Native-v2 only");var j=ReadJournal();var release=Decode(Read(Local(root,ReleasePath,false),MaxFile),MaxEnvelope);Require(Text(release,"version")==j.Version,"Pending version");ReadManifest(Read(TargetEnvelope,MaxEnvelope),key,j.Version,true);return j.Version;}\n public string TargetVersion(byte[] envelope,string publicKey,string currentVersion){')

out=Path(out);out.mkdir(parents=True,exist_ok=True)
(out/"online-native-start.cs").write_text(src,encoding="utf-8")
(out/"native-update-kernel.cs").write_text(k,encoding="utf-8")
