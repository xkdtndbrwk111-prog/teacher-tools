//go:build macstandin

package nativeboard

import (
 "errors"
 "os"
 "path/filepath"
)

// Save only in a private owner directory. Never overwrite a preexisting
// invitation (including symlinks). No secret URL or raw OS error in logs.
func macSaveInvite(dir,room,url string) error {
 if !hexN(room,48)||url==""{return errors.New("invalid invitation")}
 st,e:=os.Stat(dir)
 if e!=nil||!st.IsDir()||st.Mode().Perm()&0077!=0{return errors.New("private invite directory required")}
 path:=filepath.Join(dir,"invite-"+room[len(room)-6:]+".url")
 f,e:=os.OpenFile(path,os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600)
 if e!=nil{return errors.New("invite file unavailable; remove old copy explicitly")}
 _,e=f.WriteString(url+"\n")
 closeErr:=f.Close()
 if e!=nil||closeErr!=nil{_ = os.Remove(path);return errors.New("invite file write failed")}
 return nil
}
