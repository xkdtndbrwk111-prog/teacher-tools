// Isolated connectivity probe, not the game or P5 server.
package main

import (
 "context"
 "crypto/rand"
 "encoding/hex"
 "flag"
 "fmt"
 "net"
 "net/http"
 "net/netip"
 "os"
 "os/signal"
 "regexp"
 "strconv"
 "strings"
 "syscall"
 "time"
)

var tokenRE=regexp.MustCompile("^[a-f0-9]{32}$")
var nameRE=regexp.MustCompile("^[a-zA-Z0-9-]{1,20}$")
func privateIPv4(s string)bool{a,e:=netip.ParseAddr(s);return e==nil&&a.Is4()&&a.IsPrivate()}
func handler(host,token,name string)http.Handler{
 prefix:="/p/"+token
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  w.Header().Set("Cache-Control","no-store");w.Header().Set("X-Content-Type-Options","nosniff");w.Header().Set("Referrer-Policy","no-referrer")
  w.Header().Set("Content-Security-Policy","default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
  if r.Host!=host||r.Method!="GET"||r.Header.Get("Origin")!=""||r.Header.Get("Sec-Fetch-Site")=="cross-site" {http.Error(w,"forbidden",403);return}
  if r.URL.Path==prefix+"/ping" {w.Header().Set("Content-Type","text/plain");fmt.Fprint(w,"P6_OK");return}
  if r.URL.Path!=prefix {http.NotFound(w,r);return}
  w.Header().Set("Content-Type","text/html; charset=utf-8")
  fmt.Fprint(w,strings.ReplaceAll(page,"__NAME__",name))
 })
}
const page= `<!doctype html><html lang="ko"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1,viewport-fit=cover"><title>HOJA P6 연결 시험</title><style>body{font:18px system-ui,sans-serif;margin:24px;background:#f7f8fa;color:#18202a}main{max-width:640px;margin:auto}button{font:inherit;padding:12px;margin:8px 0}pre{white-space:pre-wrap;background:white;padding:12px;border:1px solid #bbb}#pad{height:110px;border:2px dashed #777;touch-action:none;display:grid;place-items:center}</style></head><body><main><h2>HOJA P6 — __NAME__</h2><p>이 화면이 열리면 브라우저에서 해당 기기로 HTTP 연결 성공. 실제 게임 시험은 아닙니다.</p><button id="run">20회 왕복 시험</button><pre id="result">아직 측정하지 않음</pre><div id="pad">여기를 터치하거나 드래그하세요.</div><p id="touch">터치 입력 대기</p><p id="viewport"></p><p>화면을 가로·세로로 회전해 확인하세요. 시험 결과를 캡처해 저장하세요.</p></main><script>
(function(){var btn=document.getElementById('run'),result=document.getElementById('result'),touch=document.getElementById('touch'),pad=document.getElementById('pad'),v=document.getElementById('viewport');function size(){v.textContent='뷰포트 '+innerWidth+' × '+innerHeight+' / DPR '+devicePixelRatio+' / '+(innerWidth>=innerHeight?'가로':'세로')}size();addEventListener('resize',size);var n=0;function record(e){n++;touch.textContent='입력 '+n+'회 · '+e.type;}if(window.PointerEvent){pad.addEventListener('pointerdown',record);pad.addEventListener('pointermove',function(e){if(e.buttons)record(e)});}else{pad.addEventListener('touchstart',record);pad.addEventListener('touchmove',record);}
btn.onclick=function(){btn.disabled=true;var times=[],fail=0,i=0;function next(){if(i===20){times.sort(function(a,b){return a-b});result.textContent='성공 '+times.length+'/20 · 실패 '+fail+'\np50 '+(times.length?times[Math.ceil(times.length*.5)-1].toFixed(1):'-')+'ms · p95 '+(times.length?times[Math.ceil(times.length*.95)-1].toFixed(1):'-')+'ms\nHTTP 왕복; 게임 입력 지연 아님';btn.disabled=false;return;}i++;var t=performance.now(),xhr=new XMLHttpRequest();xhr.open('GET',location.pathname+'/ping?n='+i,true);xhr.timeout=2500;var done=false;function finish(ok){if(done)return;done=true;if(ok)times.push(performance.now()-t);else fail++;result.textContent='측정 '+i+'/20';setTimeout(next,250)}xhr.onload=function(){finish(xhr.status===200&&xhr.responseText==='P6_OK')};xhr.onerror=xhr.ontimeout=function(){finish(false)};xhr.send();}next();};})();
</script></body></html>`
func run()error{
 bind:=flag.String("bind","","explicit RFC1918 IPv4 of this interface")
 port:=flag.Int("port",28861,"test port")
 token:=flag.String("token","","optional ephemeral 32hex path token")
 ttl:=flag.Int("ttl",300,"test lifetime seconds (60-900)")
 name:=flag.String("name","pc","test label")
 flag.Parse()
 if !privateIPv4(*bind)||*port<1024||*port>65535||*ttl<60||*ttl>900||!nameRE.MatchString(*name){return fmt.Errorf("invalid private bind, port, TTL or name")}
 if *token==""{var b [16]byte;if _,e:=rand.Read(b[:]);e!=nil{return e};*token=hex.EncodeToString(b[:])}
 if !tokenRE.MatchString(*token){return fmt.Errorf("invalid token")}
 host:=net.JoinHostPort(*bind,strconv.Itoa(*port));ln,e:=net.Listen("tcp4",host);if e!=nil{return e}
 srv:=&http.Server{Handler:handler(host,*token,*name),ReadHeaderTimeout:3*time.Second,ReadTimeout:4*time.Second,WriteTimeout:4*time.Second,IdleTimeout:5*time.Second,MaxHeaderBytes:4096}
 ctx,stop:=signal.NotifyContext(context.Background(),os.Interrupt,syscall.SIGTERM);defer stop()
 ctx,cancel:=context.WithTimeout(ctx,time.Duration(*ttl)*time.Second);defer cancel()
 go func(){<-ctx.Done();_ = srv.Close()}()
 fmt.Println("PROBE_READY http://"+host+"/p/"+*token)
 e=srv.Serve(ln);if e==http.ErrServerClosed{return nil};return e
}
func main(){if e:=run();e!=nil{fmt.Fprintln(os.Stderr,"probe:",e);os.Exit(1)}}
