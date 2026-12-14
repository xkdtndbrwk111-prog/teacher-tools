from pathlib import Path
import sys
src,out,mode=map(str,sys.argv[1:])
assert mode in ("candidate","test")
s=Path(src).read_text(encoding="utf-8")
anchor=" [STAThread] static int Main(string[] args){"
assert s.count(anchor)==1
s=s.replace(anchor," static int LegacyMain(string[] args){")
i=s.index(" static int LegacyMain(string[] args){")
root=Path(__file__).parent
extra=(root/"manual76.cs.txt").read_text(encoding="utf-8")
if mode=="test":extra+="\n"+(root/"manual76-test.cs.txt").read_text(encoding="utf-8")
s=s[:i]+extra+"\n"+s[i:]
Path(out).write_text(s,encoding="utf-8")
