"""CI-only P5 portability for same-machine Windows full-chain fixture. Not Android source."""
from pathlib import Path
import sys
root=Path(sys.argv[1])
p=root/"http.go"
s=p.read_text(encoding="utf-8")
old='\t\t\tvar u syscall.Rusage\n\t\t\t_ = syscall.Getrusage(syscall.RUSAGE_SELF, &u)\n'
metric='float64(u.Utime.Sec+u.Stime.Sec)*1000 + float64(u.Utime.Usec+u.Stime.Usec)/1000'
assert s.count(old)==1 and s.count(metric)==1
p.write_text(s.replace(old,'').replace(metric,'-1').replace('\t"syscall"\n',''),encoding="utf-8")
p=root/"core.go"
s=p.read_text(encoding="utf-8")
a=s.index('\tdirectory, e := os.Open(dir)\n')
b=s.index('\n}',a)
assert s[a:b].endswith('return closeErr')
p.write_text(s[:a]+'\treturn nil // CI ONLY: omit unsupported Windows directory fsync; file sync and rename remain.'+s[b:],encoding="utf-8")
print("CI ONLY P5 Windows CPU metric disabled; directory sync omitted, file sync/rename retained")
