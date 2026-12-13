from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text(encoding="utf-8-sig")
anchor=" [STAThread] static int Main(string[] args){"
assert s.count(anchor)==1
s=s.replace(anchor,Path("tools/multigame76/exact-worker-test.cs").read_text(encoding="utf-8")+"\n"+anchor+'\n  if(args.Length>0&&args[0]=="--ci-exact76-process")return CiExact76Process(args);\n  if(args.Length==1&&args[0]=="--ci-native-v2-host")return CiExact76Worker();')
p.write_text(s,encoding="utf-8")
