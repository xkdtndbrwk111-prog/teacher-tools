//go:build windows

package nativeboard

import("os";"path/filepath";"testing")
func TestPairHandoffCreateNew(t *testing.T){
 path:=filepath.Join(t.TempDir(),"p5-session.json")
 if e:=writePairHandoff(path,[]byte("synthetic-not-a-token"));e!=nil{t.Fatal("private handoff create failed")}
 b,e:=os.ReadFile(path);if e!=nil||string(b)!="synthetic-not-a-token"{t.Fatal("handoff unreadable")}
 if e:=writePairHandoff(path,[]byte("must-not-overwrite"));e==nil{t.Fatal("existing handoff overwritten")}
 b,e=os.ReadFile(path);if e!=nil||string(b)!="synthetic-not-a-token"{t.Fatal("handoff changed")}
}
