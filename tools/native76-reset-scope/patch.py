"""Apply minimal 76 active-profile reset scope to reviewed native-v2 host.
Do not change trust root, update kernel, reset consent, or deletion engine."""
import sys
from pathlib import Path
src,out,mode=map(str,sys.argv[1:])
assert mode in ("candidate","test")
s=Path(src).read_text(encoding="utf-8")
a='string[] dirs={"native-profile","local/TeacherToolsLocal/book-reader-profile","local/TeacherToolsLocal/book-reader-sessions","migration-chrome-blobs","migration-edge-blobs"};'
b='string[] dirs={"native-profile","local/TeacherToolsLocal/book-reader-profile","local/TeacherToolsLocal/book-reader-sessions","migration-chrome-blobs","migration-edge-blobs","multigame-native-profile"};'
assert s.count(a)==1;s=s.replace(a,b)
a='var files=new List<string>{"native-auto-update.txt","native-manual-update.once",ResetRequest,'
b='var files=new List<string>{"native-auto-update.txt","native-manual-update.once","native-multigame.log","multigame-candidate.flag",ResetRequest,'
assert s.count(a)==1;s=s.replace(a,b)
# All reset calls remain protected by existing lock, preflight, pending marker and consent.
# Scope is local PC; no server-side deletion or remote credential revocation claimed.
if mode=="test":
    anchor=' [STAThread] static int Main(string[] args){'
    assert s.count(anchor)==1
    test=(Path(__file__).parent/"reset-fixture.cs.txt").read_text(encoding="utf-8")
    s=s.replace(anchor,test+"\n"+anchor+'\n  if(args.Length==1&&args[0]=="--ci-scope76-reset")return CiScope76Reset();')
else:
    assert "--ci-scope76-reset" not in s
Path(out).write_text(s,encoding="utf-8")
