"""Test-only Windows portability shim; never modifies the Android/Linux source or release."""
from pathlib import Path
import sys
root=Path(sys.argv[1])
p=root/"host.go";s=p.read_text(encoding="utf-8")
old='var u syscall.Rusage;syscall.Getrusage(syscall.RUSAGE_SELF,&u);cpu:=float64(u.Utime.Sec+u.Stime.Sec)*1000+float64(u.Utime.Usec+u.Stime.Usec)/1000;'
assert s.count(old)==1 and s.count(' "syscall"\n')==1
s=s.replace(old,'cpu:=-1.0;').replace(' "syscall"\n','')
p.write_text(s,encoding="utf-8")
p=root/"result-store.go";s=p.read_text(encoding="utf-8")
old='func syncDir(dir string)error{d,e:=os.Open(dir);if e!=nil{return e};defer d.Close();return d.Sync()}'
assert s.count(old)==1
# Windows directory FlushFileBuffers is not supported by os.File.Sync.
# This test checks ordinary file persistence only, not power-loss durability.
p.write_text(s.replace(old,'func syncDir(dir string)error{return nil} // TEST ONLY: Windows directory sync omitted; file sync and rename unchanged.'),encoding="utf-8")
print("TEST ONLY: Windows Go host CPU metric unavailable, directory fsync omitted; canonical gameplay unchanged")
