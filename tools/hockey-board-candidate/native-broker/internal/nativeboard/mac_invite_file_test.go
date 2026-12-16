//go:build macstandin

package nativeboard

import (
 "os"
 "path/filepath"
 "strings"
 "testing"
)
func TestMacSaveInvite(t *testing.T){
 d:=t.TempDir();if e:=os.Chmod(d,0700);e!=nil{t.Fatal(e)}
 room:=strings.Repeat("a",42)+"123456"
 if e:=macSaveInvite(d,room,"http://synthetic.invalid/");e!=nil{t.Fatal(e)}
 p:=filepath.Join(d,"invite-123456.url");b,e:=os.ReadFile(p)
 if e!=nil||string(b)!="http://synthetic.invalid/\n"{t.Fatal("wrong invite")}
 st,e:=os.Stat(p);if e!=nil||st.Mode().Perm()!=0600{t.Fatal("wrong permissions")}
 if macSaveInvite(d,room,"replacement")==nil{t.Fatal("overwrote invitation")}
 b,_=os.ReadFile(p);if string(b)!="http://synthetic.invalid/\n"{t.Fatal("changed invitation")}
 if macSaveInvite(d,"bad","url")==nil{t.Fatal("accepted invalid room")}
 if macSaveInvite(filepath.Join(d,"missing"),room,"url")==nil{t.Fatal("accepted missing directory")}
}
