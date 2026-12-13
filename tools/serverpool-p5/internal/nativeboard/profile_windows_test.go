//go:build windows
package nativeboard
import "testing"
func TestSingleNativeProfileOwner(t *testing.T){
 p:=t.TempDir();release,e:=LockProfile(p);if e!=nil{t.Fatal(e)}
 if second,e:=LockProfile(p);e==nil{second();release();t.Fatal("parallel native owner")}
 release();again,e:=LockProfile(p);if e!=nil{t.Fatal(e)};again()
}
