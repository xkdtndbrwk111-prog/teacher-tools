// Isolated, opt-in UDP LAN discovery diagnostic. No board API, no relay.
package main

import (
 "crypto/hmac"
 "crypto/rand"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "errors"
 "flag"
 "fmt"
 "net"
 "os"
 "strings"
 "time"
)

const protocol = "hoja-boardpool-probe-v1"
const port = 17491
type packet struct {
 Version string
 Kind string
 Nonce string
 Label string
 At int64
 MAC string
}
func sign(p packet, key []byte) string {
 h:=hmac.New(sha256.New,key)
 fmt.Fprintf(h,"%s\n%s\n%s\n%s\n%d",p.Version,p.Kind,p.Nonce,p.Label,p.At)
 return hex.EncodeToString(h.Sum(nil))
}
func makePacket(kind,nonce,label string,key []byte,now time.Time) packet {
 p:=packet{Version:protocol,Kind:kind,Nonce:nonce,Label:label,At:now.Unix()}
 p.MAC=sign(p,key);return p
}
func valid(p packet,kind string,key []byte,now time.Time) bool {
 nonce,err:=hex.DecodeString(p.Nonce)
 if err!=nil||len(nonce)!=16||p.Version!=protocol||p.Kind!=kind||len(p.Label)>80||strings.ContainsAny(p.Label,"\r\n")||p.At<now.Unix()-15||p.At>now.Unix()+15{return false}
 if kind=="discover"&&p.Label!=""{return false}
 if kind=="reply"&&p.Label==""{return false}
 mac,err:=hex.DecodeString(p.MAC);if err!=nil{return false}
 expected,_:=hex.DecodeString(sign(p,key));return hmac.Equal(mac,expected)
}
func readKey() ([]byte,error) {
 b,err:=hex.DecodeString(strings.TrimSpace(os.Getenv("HOJA_BOARDPOOL_TEST_KEY")))
 if err!=nil||len(b)!=32{return nil,errors.New("set HOJA_BOARDPOOL_TEST_KEY to a shared random 64-hex-character test key")}
 return b,nil
}
func subnet(ip net.IP) (*net.IPNet,error) {
 if ip.To4()==nil||!ip.IsPrivate(){return nil,errors.New("select an assigned private IPv4 address")}
 list,err:=net.Interfaces();if err!=nil{return nil,err}
 for _,i:=range list{
  if i.Flags&net.FlagUp==0||i.Flags&net.FlagLoopback!=0{continue}
  addresses,_:=i.Addrs()
  for _,a:=range addresses{if n,ok:=a.(*net.IPNet);ok&&n.IP.Equal(ip){return &net.IPNet{IP:ip.Mask(n.Mask),Mask:n.Mask},nil}}
 }
 return nil,errors.New("address not assigned to this computer")
}
func answer(c *net.UDPConn,key []byte,label string,allowed *net.IPNet,stop <-chan struct{}) error{
 buf:=make([]byte,1024);seen:=map[string]time.Time{}
 for{
  select{case <-stop:return nil;default:}
  c.SetReadDeadline(time.Now().Add(time.Second))
  n,a,err:=c.ReadFromUDP(buf);if err!=nil{if e,ok:=err.(net.Error);ok&&e.Timeout(){continue};return err}
  if n==len(buf)||!allowed.Contains(a.IP){continue}
  var p packet;now:=time.Now()
  if json.Unmarshal(buf[:n],&p)!=nil||!valid(p,"discover",key,now){continue}
  for k,t:=range seen{if now.Sub(t)>30*time.Second{delete(seen,k)}}
  if len(seen)>=256{continue}
  token:=a.IP.String()+":"+p.Nonce;if _,ok:=seen[token];ok{continue};seen[token]=now
  b,_:=json.Marshal(makePacket("reply",p.Nonce,label,key,now))
  c.WriteToUDP(b,a)
 }
}
func scan(c *net.UDPConn,key []byte,dst *net.UDPAddr,allowed *net.IPNet,duration time.Duration) ([]string,error){
 nonce:=make([]byte,16);if _,err:=rand.Read(nonce);err!=nil{return nil,err}
 start:=time.Now();p:=makePacket("discover",hex.EncodeToString(nonce),"",key,start);b,_:=json.Marshal(p)
 if _,err:=c.WriteToUDP(b,dst);err!=nil{return nil,err}
 c.SetReadDeadline(start.Add(duration));buf:=make([]byte,1024);seen:=map[string]bool{};out:=[]string{}
 for{n,a,err:=c.ReadFromUDP(buf);if err!=nil{if e,ok:=err.(net.Error);ok&&e.Timeout(){return out,nil};return nil,err}
  if n==len(buf)||!allowed.Contains(a.IP){continue}
  var q packet;if json.Unmarshal(buf[:n],&q)!=nil||q.Nonce!=p.Nonce||!valid(q,"reply",key,time.Now()){continue}
  id:=a.IP.String();if seen[id]{continue};seen[id]=true
  out=append(out,fmt.Sprintf("%s | %s | first reply %d ms",id,q.Label,time.Since(start).Milliseconds()))
 }
}
func run()error{
 mode:=flag.String("mode","gui","gui, listen or scan")
 bind:=flag.String("bind","","assigned private IPv4 address (wired adapter)")
 target:=flag.String("target","","optional peer IPv4; default subnet directed broadcast")
 label:=flag.String("label","HOJA test board","non-personal test label")
 flag.Parse()
 if *mode=="gui"{return gui()}
 key,err:=readKey();if err!=nil{return err}
 ip:=net.ParseIP(*bind);n,err:=subnet(ip);if err!=nil{return err}
 if *mode=="listen"{
  if len(*label)==0||len(*label)>80||strings.ContainsAny(*label,"\r\n"){return errors.New("invalid label")}
  // Wildcard UDP socket receives directed broadcast; only selected subnet is accepted.
  c,err:=net.ListenUDP("udp4",&net.UDPAddr{IP:net.IPv4zero,Port:port});if err!=nil{return err};defer c.Close()
  fmt.Printf("Listening on UDP %d; selected subnet %s; Ctrl+C stops. No firewall changes.\n",port,n)
  return answer(c,key,*label,n,make(chan struct{}))
 }
 if *mode!="scan"{return errors.New("mode must be scan or listen")}
 dst:=net.ParseIP(*target)
 if *target==""{dst=make(net.IP,4);v:=n.IP.To4();for i:=0;i<4;i++{dst[i]=v[i]|^n.Mask[i]}}
 if dst.To4()==nil||!n.Contains(dst){return errors.New("target must be in selected subnet")}
 c,err:=net.ListenUDP("udp4",&net.UDPAddr{IP:ip,Port:0});if err!=nil{return err};defer c.Close()
 rows,err:=scan(c,key,&net.UDPAddr{IP:dst,Port:port},n,3*time.Second);if err!=nil{return err}
 for _,r:=range rows{fmt.Println(r)};fmt.Printf("%d authenticated replies (absence does not prove no peer exists)\n",len(rows));return nil
}
func main(){if err:=run();err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}}
