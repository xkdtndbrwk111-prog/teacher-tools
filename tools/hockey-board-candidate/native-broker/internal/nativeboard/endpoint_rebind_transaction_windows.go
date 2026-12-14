//go:build windows

package nativeboard
import("errors";"os";"path/filepath";"runtime";"syscall";"unsafe")

// Transaction rehearsal only: NOT a broker operation or UI callback.
// Caller must exclusively own the profile, have no active manager, and have
// authenticated the proposed endpoint after explicit teacher fingerprint
// confirmation. The caller must separately establish global quiescence.
// Keep the existing V1 journal format so older binaries can still load
// the profile. An empty journal is archived, never a pending command.
// Crash after archive/before credential replacement: old credential and
// absent journal remain readable. Crash after replacement: new credential
// and absent journal remain readable. No multi-file atomicity is asserted.
func rehearseRebindCommit(profile string,old,next Credential,afterArchive func()error)error{
 unlock,e:=LockProfile(profile);if e!=nil{return e};defer unlock()
 return rebindCommitLocked(profile,old,next,afterArchive)
}
func rebindCommitLocked(profile string,old,next Credential,afterArchive func()error)error{
 fail:=errors.New("rebind transaction unavailable")
 want,e:=rebindCredential(old,next.Endpoint,next.Pin);if e!=nil||want!=next{return fail}
 boardPath,journalPath:=filepath.Join(profile,"board.dat"),filepath.Join(profile,"intent.dat")
 saved,e:=LoadCredential(boardPath);if e!=nil||saved!=old{return fail}
 j,e:=NewJournal(journalPath,old);if e!=nil{return fail}
 intent,e:=j.Load();if e!=nil||intent!=nil{return fail}
 if st,e:=os.Lstat(journalPath);e==nil{
  if !st.Mode().IsRegular(){return fail}
  id,e:=ID();if e!=nil{return e}
  archive:=filepath.Join(profile,"intent-rebind-"+id+".dat")
  src,e:=syscall.UTF16PtrFromString(journalPath);if e!=nil{return e}
  dst,e:=syscall.UTF16PtrFromString(archive);if e!=nil{return e}
  // MOVEFILE_WRITE_THROUGH, no replace. Archive contains only a verified
  // empty DPAPI journal, not a student record or a pending intent.
  ok,_,_:=moveFile.Call(uintptr(unsafe.Pointer(src)),uintptr(unsafe.Pointer(dst)),8)
  runtime.KeepAlive(src);runtime.KeepAlive(dst);if ok==0{return fail}
 }else if !errors.Is(e,os.ErrNotExist){return fail}
 if afterArchive!=nil{if e=afterArchive();e!=nil{return e}}
 if _,e=os.Lstat(journalPath);!errors.Is(e,os.ErrNotExist){return fail}
 if e=SaveCredential(boardPath,next);e!=nil{return e}
 got,e:=LoadCredential(boardPath);if e!=nil||got!=next{return fail}
 return nil
}
