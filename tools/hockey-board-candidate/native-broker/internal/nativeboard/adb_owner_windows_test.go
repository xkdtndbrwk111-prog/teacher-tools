//go:build windows

package nativeboard
import("context";"crypto/sha256";"encoding/binary";"encoding/hex";"net";"os";"path/filepath";"strings";"testing")
func TestWindowsADBListenerOwner(t *testing.T){
 ln,e:=net.Listen("tcp4","127.0.0.1:0");if e!=nil{t.Fatal(e)};defer ln.Close()
 port:=ln.Addr().(*net.TCPAddr).Port
 path,e:=os.Executable();if e!=nil{t.Fatal(e)};path,e=filepath.EvalSymlinks(path);if e!=nil{t.Fatal(e)}
 raw,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)};sum:=sha256.Sum256(raw)
 pin:=hex.EncodeToString(sum[:])
 ctx:=context.Background()
 if o,e:=newPinnedWindowsOwner(ctx,uint32(os.Getpid()),port,path,strings.Repeat("0",64));e==nil{o.close();t.Fatal("wrong digest accepted")}
 o,e:=newPinnedWindowsOwner(ctx,uint32(os.Getpid()),port,path,pin);if e!=nil{t.Fatal(e)};defer o.close()
 if e=o.check(ctx,port);e!=nil{t.Fatal(e)}
 pub,e:=net.Listen("tcp4","0.0.0.0:0");if e!=nil{t.Fatal(e)};defer pub.Close()
 if e=o.check(ctx,pub.Addr().(*net.TCPAddr).Port);e==nil{t.Fatal("wildcard listener accepted")}
 o.close();if e=o.check(ctx,port);e==nil{t.Fatal("closed owner accepted")}
}
func TestWindowsADBTableRejectsIPv6WildcardAndForeignPID(t *testing.T){
 b:=make([]byte,60);binary.LittleEndian.PutUint32(b,1);binary.BigEndian.PutUint16(b[24:26],5037);binary.LittleEndian.PutUint32(b[56:60],42)
 if _,e:=adbCheckTCPRows(b,true,5037,42);e==nil{t.Fatal("IPv6 wildcard accepted")}
 b[19]=1;if _,e:=adbCheckTCPRows(b,true,5037,42);e!=nil{t.Fatal(e)}
 if _,e:=adbCheckTCPRows(b,true,5037,43);e==nil{t.Fatal("foreign PID accepted")}
}
