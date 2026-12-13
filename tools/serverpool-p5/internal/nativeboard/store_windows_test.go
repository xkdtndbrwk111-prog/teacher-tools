//go:build windows

package nativeboard
import("testing";"strings";"os";"path/filepath";"bytes")
func TestCurrentUserDPAPIRoundTripAndReplacement(t *testing.T){
 path:=filepath.Join(t.TempDir(),"board.dat")
 c:=Credential{"192.168.1.2:28864",strings.Repeat("a",64),strings.Repeat("b",48),strings.Repeat("c",64),"class-1","1반"}
 if e:=SaveCredential(path,c);e!=nil{t.Fatal(e)}
 raw,e:=os.ReadFile(path);if e!=nil||bytes.Contains(raw,[]byte(c.Token)){t.Fatal("plaintext token")}
 got,e:=LoadCredential(path);if e!=nil||got!=c{t.Fatal("round trip",e)}
 c.Token=strings.Repeat("d",64);if e=SaveCredential(path,c);e!=nil{t.Fatal(e)}
 got,e=LoadCredential(path);if e!=nil||got!=c{t.Fatal("replacement",e)}
 raw,e=os.ReadFile(path);if e!=nil{t.Fatal(e)};raw[len(raw)/2]^=1;if e=os.WriteFile(path,raw,0600);e!=nil{t.Fatal(e)}
 if _,e=LoadCredential(path);e==nil{t.Fatal("tampered blob accepted")}
}
