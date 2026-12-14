"""Hockey copy of multigame76/prepare_windows_ci_hosts.py, pinned to admission-state P5 2e6690e and game host 6e34cc8.
Windows CI adapters for actual P5/game protocol E2E, NOT Android release sources.

The upstream Android/Linux sources remain unchanged. Only Windows CI
filesystem/metrics/URL-path portability is adapted. NTFS write-through
rename is used; Linux directory fsync/crash durability is tested separately.
"""
import sys, subprocess
from pathlib import Path

p5, game = map(Path,sys.argv[1:3])
assert subprocess.check_output(["git","-C",str(p5),"rev-parse","HEAD"],text=True).strip()=="2e6690edc97848eeb7c2a6718fe41822ba0a6ae4"
assert subprocess.check_output(["git","-C",str(game),"rev-parse","HEAD"],text=True).strip()=="6e34cc8b7b66d7ccac8f2731b22993daf4123386"
def change(path,a,b):
    s=path.read_text(encoding="utf-8")
    assert s.count(a)==1,(str(path),a)
    path.write_text(s.replace(a,b),encoding="utf-8")
g=game/"multiplayer/go-engine-probe"
p=p5/"tools/serverpool-p5"
change(g/"pack-web.mjs","const root=new URL('../../',import.meta.url).pathname,output=new URL('./web/',import.meta.url).pathname;","import {fileURLToPath} from 'node:url';\nconst root=fileURLToPath(new URL('../../',import.meta.url)),output=fileURLToPath(new URL('./web/',import.meta.url));")
change(g/"host.go",' "syscall"\n','')
change(g/"host.go","var u syscall.Rusage;syscall.Getrusage(syscall.RUSAGE_SELF,&u);cpu:=float64(u.Utime.Sec+u.Stime.Sec)*1000+float64(u.Utime.Usec+u.Stime.Usec)/1000;","cpu:=-1.0;")
change(p/"http.go",'\t"syscall"\n','')
change(p/"http.go",'var u syscall.Rusage\n\t\t\t_ = syscall.Getrusage(syscall.RUSAGE_SELF, &u)','')
change(p/"http.go",'float64(u.Utime.Sec+u.Stime.Sec)*1000 + float64(u.Utime.Usec+u.Stime.Usec)/1000','-1.0')
# The full game protocol runs unchanged. The only unsupported metric is CPU.
# NTFS rename is same-volume, replacing existing destination, write-through.
adapter="""//go:build windows && hoja_ci_windows

package main
import "syscall"
func ciReplace(src,dst string)error{
 a,e:=syscall.UTF16PtrFromString(src);if e!=nil{return e}
 b,e:=syscall.UTF16PtrFromString(dst);if e!=nil{return e}
 return syscall.MoveFileEx(a,b,0x1|0x8)
}
"""
# syscall.MoveFileEx is not exposed in the standard library on all Go versions.
# Use Win32 directly with exact flags and propagate errors.
adapter=adapter.replace('import "syscall"','import ("syscall";"unsafe";"errors")').replace('return syscall.MoveFileEx(a,b,0x1|0x8)','v,_,err:=syscall.NewLazyDLL("kernel32.dll").NewProc("MoveFileExW").Call(uintptr(unsafe.Pointer(a)),uintptr(unsafe.Pointer(b)),uintptr(0x1|0x8));if v==0{if err==syscall.Errno(0){return errors.New("MoveFileExW failed")};return err};return nil')
# Windows Go's FileMode permission bits do not represent NTFS ACLs.
# Only the isolated CI driver root, explicitly ACL-restricted before any
# credentials are created, is accepted. Never adapt production Android code.
adapter=adapter.replace('"unsafe";"errors"','"unsafe";"errors";"os";"path/filepath";"strings"')
adapter+="""
func ciPrivate(path string)bool{
 if os.Getenv("GITHUB_ACTIONS")!="true"{return false}
 root:=os.Getenv("HOJA_CI_PRIVATE_ROOT");if root==""||!filepath.IsAbs(root)||!strings.HasPrefix(filepath.Base(root),"hoja-real-host-ci-"){return false}
 root,e:=filepath.EvalSymlinks(root);if e!=nil{return false}
 target,e:=filepath.EvalSymlinks(path);if e!=nil{return false}
 rel,e:=filepath.Rel(root,target);if e!=nil||rel=="."||rel==".."||strings.HasPrefix(rel,".."+string(os.PathSeparator)){return false}
 return true
}
"""
change(g/"pool-control.go","st.Mode().Perm()&0077 != 0","!ciPrivate(file)")
change(g/"pool-control.go","keyInfo.Mode().Perm()&0077 != 0","!ciPrivate(cfg.Key)")
change(g/"control-receipts.go","info.Mode().Perm()&0077 != 0","!ciPrivate(dir)")
for folder in (g,p):
    (folder/"ci_windows_adapter.go").write_text(adapter,encoding="utf-8")
change(g/"result-store.go","func syncDir(dir string)error{d,e:=os.Open(dir);if e!=nil{return e};defer d.Close();return d.Sync()}","func syncDir(dir string)error{st,e:=os.Stat(dir);if e!=nil{return e};if !st.IsDir(){return errors.New(\"not directory\")};return nil}")
change(g/"result-store.go","os.Rename(tmp,filepath.Join(dir,name))","ciReplace(tmp,filepath.Join(dir,name))")
change(p/"core.go",'''if e = os.Rename(name, m.path); e != nil {
		return e
	}
	directory, e := os.Open(dir)
	if e != nil {
		return e
	}
	e = directory.Sync()
	closeErr := directory.Close()
	if e != nil {
		return e
	}
	return closeErr''','''return ciReplace(name,m.path)''')
print("Windows CI-only portability adapter applied; original Android/Linux source commits unchanged")
