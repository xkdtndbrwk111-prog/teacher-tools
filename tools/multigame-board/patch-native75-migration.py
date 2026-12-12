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
core=(base/"native75-migration-core.cs").read_text(encoding="utf-8")
fixture=("\n".join((base/n).read_text(encoding="utf-8") for n in ("native75-migration-test.cs","native75-v2-transaction-test.cs"))) if mode=="test" else ""
anchor=" [STAThread] static int Main(string[] args){"
src=replace(src,anchor,core+"\n"+fixture+"\n"+anchor)
if mode=="test":
    src=replace(src,anchor,anchor+'\n#if HOJA_NATIVE_MIGRATION_TEST\n  if(args.Length>0&&args[0]=="--ci-native-migration")return CiNativeMigration(args);\n#endif\n')
# Fixed old native snapshot feed remains v1; native v2 has an independent baseline.
src=replace(src,'/stable/native-v1/";','/stable/native-v2/";')
src=replace(src,'    string betaBackup=Path.Combine(parent,"previous-beta-backup");','    if(installed)Require(!File.Exists(Path.Combine(parent,MigPending))&&!Directory.Exists(Path.Combine(parent,MigPending)),"설치 전환이 중단되었습니다. 압축을 푼 새 Setup.exe를 다시 실행하세요.");\n    if(!installed){if(MigExternalInstall(parent,root,package))return 0;}\n    if(installed)MigVerifyOrigin(root,PublisherKey);\n    string betaBackup=Path.Combine(parent,"previous-beta-backup");')
# Do not let the legacy unsigned beta replacement path take over a signed native migration.
src=replace(src,'      ReplaceBeta(root,package,manifest,m,betaBackup);','      throw new IOException("Native migration required; existing installation preserved.");')
# Fresh install also needs the same authenticated origin; no unsigned Setup fallback.
src=replace(src,'       File.Copy(Application.ExecutablePath,Path.Combine(stage,"Setup.exe"));Directory.Move(stage,root);fresh=true;','       File.Copy(Application.ExecutablePath,Path.Combine(stage,"Setup.exe"));File.Copy(Path.Combine(package,"migration-signed.json"),Path.Combine(stage,MigOrigin));MigVerifyOrigin(stage,PublisherKey);Verify(stage,Load(Path.Combine(stage,"manifest.json")));Directory.Move(stage,root);fresh=true;')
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

out=Path(out);out.mkdir(parents=True,exist_ok=True)
(out/"online-native-start.cs").write_text(src,encoding="utf-8")
(out/"native-update-kernel.cs").write_text(k,encoding="utf-8")
