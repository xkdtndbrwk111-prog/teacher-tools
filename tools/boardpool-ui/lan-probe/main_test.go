package main
import("testing";"time";"net";"bytes")
func TestAuthentication(t *testing.T){
 now:=time.Now();key:=bytes.Repeat([]byte{1},32);nonce:="00112233445566778899aabbccddeeff"
 p:=makePacket("discover",nonce,"",key,now)
 if !valid(p,"discover",key,now){t.Fatal("valid")}
 if valid(p,"discover",bytes.Repeat([]byte{2},32),now){t.Fatal("wrong key")}
 if valid(p,"discover",key,now.Add(time.Minute)){t.Fatal("expired")}
 p.Label="tamper";if valid(p,"discover",key,now){t.Fatal("tampered")}
}
func TestLoopback(t *testing.T){
 key:=bytes.Repeat([]byte{1},32);_,n,_:=net.ParseCIDR("127.0.0.0/8")
 s,e:=net.ListenUDP("udp4",&net.UDPAddr{IP:net.IPv4(127,0,0,1)});if e!=nil{t.Fatal(e)};defer s.Close()
 stop:=make(chan struct{});defer close(stop);go answer(s,key,"test board",n,stop)
 c,e:=net.ListenUDP("udp4",&net.UDPAddr{IP:net.IPv4(127,0,0,1)});if e!=nil{t.Fatal(e)};defer c.Close()
 rows,e:=scan(c,key,s.LocalAddr().(*net.UDPAddr),n,200*time.Millisecond);if e!=nil||len(rows)!=1{t.Fatalf("%v %v",rows,e)}
 rows,e=scan(c,bytes.Repeat([]byte{2},32),s.LocalAddr().(*net.UDPAddr),n,150*time.Millisecond);if e!=nil||len(rows)!=0{t.Fatalf("wrong key: %v %v",rows,e)}
}
