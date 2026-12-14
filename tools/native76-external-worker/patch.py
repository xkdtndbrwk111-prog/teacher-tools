from pathlib import Path
import sys
src,out=map(Path,sys.argv[1:3])
s=src.read_text(encoding="utf-8")
anchor=" [STAThread] static int Main(string[] args){"
assert s.count(anchor)==1
extra=(Path(__file__).parent/"external76.cs.txt").read_text(encoding="utf-8")
s=s.replace(anchor,extra+"\n"+anchor+'''
#if HOJA_EXTERNAL76_TEST
  if(args.Length==1&&args[0]=="--ci-native-v2-host")return E76Worker();
  if(args.Length==1&&args[0]=="--ci-external76-bootstrap")return E76Boot();
  if(args.Length>0&&args[0]=="--ci-external76-fixture")return E76Fixture(args);
#endif
''')
out.write_text(s,encoding="utf-8")
