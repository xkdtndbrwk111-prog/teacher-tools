from pathlib import Path
import sys
src,out=map(Path,sys.argv[1:3])
s=src.read_text(encoding="utf-8-sig")
a='        if(Environment.GetEnvironmentVariable("GITHUB_ACTIONS")=="true"&&File.Exists(Path.Combine(root,"multigame-ci-paired.flag")))'
b='        if(Environment.GetEnvironmentVariable("GITHUB_ACTIONS")=="true"&&File.Exists(Path.Combine(root,"multigame-release-off.flag")))'
assert s.count(a)==1 and s.count(b)==1
i=s.index(a);j=s.index(b,i);assert j>i
s=s[:i]+(Path(__file__).parent/"dual-ci-steps.cs.txt").read_text(encoding="utf-8")+s[j:]
out.write_text(s,encoding="utf-8")
