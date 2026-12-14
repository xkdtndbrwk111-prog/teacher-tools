package nativeboard
import("encoding/base64";"encoding/json";"strings";"testing";"time";"path/filepath")
func TestDualProvisionStrictInput(t *testing.T){
 path,e:=filepath.Abs("adb.exe");if e!=nil{t.Fatal(e)}
 now:=time.Now();claims,_:=json.Marshal(map[string]any{"role":"authenticated","sub":"synthetic","exp":now.Add(time.Minute).Unix()})
 jwt:="e30."+base64.RawURLEncoding.EncodeToString(claims)+".synthetic"
 c:=Credential{"192.168.1.2:28864",strings.Repeat("a",64),strings.Repeat("b",48),strings.Repeat("c",64),"class-a","Synthetic"}
 d:=dualProfile{Version:1,ADBPID:123,ADBPort:5037,ADBPath:path,ADBPin:strings.Repeat("d",64),Serial:"TEST",Endpoint:"https://abcdefghijklmnopqrst.supabase.co",Publishable:"sb_publishable_synthetic",JWT:jwt,Session:strings.Repeat("e",48),Board:c.BoardID,Boot:strings.Repeat("f",48),Key:strings.Repeat("1",64)}
 encode:=func(d dualProfile)string{b,_:=json.Marshal(map[string]any{"credential":c,"dual":d});return string(b)}
 raw:=encode(d);got,profile,e:=parseDualProvision(strings.NewReader(raw),now);if e!=nil||got!=c||profile!=d{t.Fatal("valid trial input denied")}
 for _,bad:=range []string{strings.Repeat("x",32769),raw+"{}",strings.Replace(raw,"\"version\":1","\"version\":1,\"version\":1",1),strings.Replace(raw,"\"version\":1","\"version\":1,\"extra\":true",1)}{
  if _,_,e:=parseDualProvision(strings.NewReader(bad),now);e==nil{t.Fatal("invalid input accepted")}
 }
 d.Board=strings.Repeat("2",48);if _,_,e:=parseDualProvision(strings.NewReader(encode(d)),now);e==nil{t.Fatal("wrong board accepted")}
}
