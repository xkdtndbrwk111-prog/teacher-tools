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
fixture=(base/"native75-migration-test.cs").read_text(encoding="utf-8") if mode=="test" else ""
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
out=Path(out);out.mkdir(parents=True,exist_ok=True)
(out/"online-native-start.cs").write_text(src,encoding="utf-8")
(out/"native-update-kernel.cs").write_text(k,encoding="utf-8")
