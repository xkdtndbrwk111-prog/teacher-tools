package main

import (
 "crypto/rand"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "io"
 "net"
 "net/http"
 "os/exec"
 "runtime"
 "strings"
 "sync"
 "time"
 _ "embed"
)

//go:embed ui.html
var html string

type adapter struct { Name string; IP string }
type request struct { Action,IP,Key,Label,Target string }
type reply struct { OK bool; Message string; Rows []string; Adapters []adapter; Listening bool }
type app struct {
 mu sync.Mutex
 conn *net.UDPConn
 stop chan struct{}
 listening bool
 scanBusy bool
 token,host string
 exit chan struct{}
 once sync.Once
}
func randomHex(n int)(string,error){b:=make([]byte,n);_,e:=rand.Read(b);return hex.EncodeToString(b),e}
func adapters() []adapter {
 rows:=[]adapter{};is,_:=net.Interfaces()
 for _,i:=range is{
  if i.Flags&net.FlagUp==0||i.Flags&net.FlagLoopback!=0{continue}
  as,_:=i.Addrs()
  for _,a:=range as{if n,ok:=a.(*net.IPNet);ok&&n.IP.To4()!=nil&&n.IP.IsPrivate(){rows=append(rows,adapter{i.Name,n.IP.String()})}}
 }
 return rows
}
func (a *app) stopListener(){
 a.mu.Lock();defer a.mu.Unlock()
 if a.conn!=nil{close(a.stop);a.conn.Close();a.conn=nil;a.listening=false}
}
func (a *app) status() bool {a.mu.Lock();defer a.mu.Unlock();return a.listening}
func (a *app) action(q request) reply {
 fail:=func(m string)reply{return reply{Message:m,Listening:a.status()}}
 switch q.Action {
 case "adapters":return reply{OK:true,Adapters:adapters(),Listening:a.status()}
 case "key":
  k,e:=randomHex(32);if e!=nil{return fail("시험 키 생성 실패")};return reply{OK:true,Message:k,Listening:a.status()}
 case "stop":a.stopListener();return reply{OK:true,Message:"응답 대기를 중지했어요.",Listening:false}
 case "exit":a.stopListener();a.once.Do(func(){close(a.exit)});return reply{OK:true,Message:"시험을 종료했어요."}
 case "listen","scan":
 default:return fail("지원하지 않는 요청")
 }
 key,e:=hex.DecodeString(strings.TrimSpace(q.Key));if e!=nil||len(key)!=32{return fail("두 컴퓨터에 같은 64자리 시험 키를 입력해 주세요.")}
 ip:=net.ParseIP(q.IP);n,e:=subnet(ip);if e!=nil{return fail("이 컴퓨터의 유선 IPv4 주소를 선택해 주세요.")}
 if q.Action=="listen"{
  if len(q.Label)==0||len(q.Label)>80||strings.ContainsAny(q.Label,"\r\n"){return fail("시험 이름을 입력해 주세요.")}
  a.mu.Lock()
  if a.conn!=nil{a.mu.Unlock();return fail("이미 응답 대기 중입니다. 먼저 중지해 주세요.")}
  c,e:=net.ListenUDP("udp4",&net.UDPAddr{IP:net.IPv4zero,Port:port})
  if e!=nil{a.mu.Unlock();return fail("UDP 17491 열기 실패: 다른 시험 프로그램 또는 방화벽 정책을 확인해 주세요.")}
  stop:=make(chan struct{});a.conn=c;a.stop=stop;a.listening=true;a.mu.Unlock()
  go func(){_ = answer(c,key,q.Label,n,stop);a.mu.Lock();if a.conn==c{c.Close();a.conn=nil;a.listening=false};a.mu.Unlock()}()
  return reply{OK:true,Message:"응답 대기 중: 다른 컴퓨터에서 탐색해 주세요.",Listening:true}
 }
 a.mu.Lock()
 if a.scanBusy{a.mu.Unlock();return fail("이미 탐색 중입니다.")}
 a.scanBusy=true;a.mu.Unlock()
 defer func(){a.mu.Lock();a.scanBusy=false;a.mu.Unlock()}()
 dst:=net.ParseIP(q.Target)
 if q.Target==""{dst=make(net.IP,4);v:=n.IP.To4();for i:=0;i<4;i++{dst[i]=v[i]|^n.Mask[i]}}
 if dst.To4()==nil||!n.Contains(dst)||dst.Equal(ip){return fail("대상은 같은 서브넷의 다른 컴퓨터여야 합니다.")}
 c,e:=net.ListenUDP("udp4",&net.UDPAddr{IP:ip,Port:0});if e!=nil{return fail("탐색 소켓 열기 실패")};defer c.Close()
 rows,e:=scan(c,key,&net.UDPAddr{IP:dst,Port:port},n,3*time.Second);if e!=nil{return fail("탐색 실패: 유선망과 방화벽을 확인해 주세요.")}
 filtered:=[]string{};for _,r:=range rows{if !strings.HasPrefix(r,ip.String()+" | "){filtered=append(filtered,r)}}
 return reply{OK:true,Rows:filtered,Message:fmt.Sprintf("다른 컴퓨터 %d대 응답. 0대이면 직접 IP 탐색도 시험하세요.",len(filtered)),Listening:a.status()}
}
func (a *app) ServeHTTP(w http.ResponseWriter,r *http.Request){
 w.Header().Set("Cache-Control","no-store");w.Header().Set("X-Content-Type-Options","nosniff");w.Header().Set("Referrer-Policy","no-referrer");w.Header().Set("X-Frame-Options","DENY")
 if r.Host!=a.host{http.Error(w,"invalid host",403);return}
 path:="/"+a.token
 if r.URL.Path==path&&r.Method=="GET"{
  w.Header().Set("Content-Type","text/html; charset=utf-8")
  w.Header().Set("Content-Security-Policy","default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; connect-src 'self'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'")
  io.WriteString(w,html);return
 }
 if r.URL.Path!=path+"/action"||r.Method!="POST"{http.NotFound(w,r);return}
 if r.Header.Get("Origin")!="http://"+a.host||!strings.HasPrefix(r.Header.Get("Content-Type"),"application/json"){http.Error(w,"invalid origin",403);return}
 r.Body=http.MaxBytesReader(w,r.Body,4096)
 var q request;d:=json.NewDecoder(r.Body);d.DisallowUnknownFields();if d.Decode(&q)!=nil{http.Error(w,"invalid request",400);return}
 w.Header().Set("Content-Type","application/json")
 json.NewEncoder(w).Encode(a.action(q))
}
func gui()error{
 token,e:=randomHex(24);if e!=nil{return e}
 l,e:=net.Listen("tcp4","127.0.0.1:0");if e!=nil{return e}
 a:=&app{token:token,host:l.Addr().String(),exit:make(chan struct{})}
 server:=&http.Server{Handler:a,ReadHeaderTimeout:3*time.Second,ReadTimeout:5*time.Second,WriteTimeout:10*time.Second,IdleTimeout:20*time.Second,MaxHeaderBytes:8192}
 defer server.Close();defer a.stopListener()
 url:="http://"+a.host+"/"+token
 fmt.Println("HOJA LAN diagnostic — local browser only. Ctrl+C stops.")
 fmt.Println(url)
 var cmd *exec.Cmd
 switch runtime.GOOS{case "windows":cmd=exec.Command("rundll32.exe","url.dll,FileProtocolHandler",url);case "darwin":cmd=exec.Command("open",url);default:cmd=exec.Command("xdg-open",url)}
 if e:=cmd.Start();e==nil{go cmd.Wait()}
 done:=make(chan error,1);go func(){done<-server.Serve(l)}()
 select{case e:=<-done:return e;case <-a.exit:time.Sleep(200*time.Millisecond);return nil}
}
