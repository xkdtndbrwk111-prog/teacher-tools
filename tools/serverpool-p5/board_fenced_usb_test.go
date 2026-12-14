package main
import("encoding/json";"io";"net/http";"net/http/httptest";"strings";"testing")
func TestFencedUSBHTTPRejectsOldEpochAndLAN(t *testing.T){
 m,id,token:=transportFixture(t)
 s:=&boardService{m:m,cfg:boardConfig{Bind:"192.168.1.2:28864",USBLoopback:true,DualTransport:true},clients:make(chan struct{},16)}
 usb:=httptest.NewTLSServer(s.fencedUSBHandler());defer usb.Close()
 lan:=httptest.NewTLSServer(s.lanBoardHandler());defer lan.Close()
 call:=func(server *httptest.Server,method,path,body,epoch string,want int)[]byte{
  t.Helper();q,e:=http.NewRequest(method,server.URL+path,strings.NewReader(body));if e!=nil{t.Fatal(e)}
  q.Host=s.cfg.Bind;q.Header.Set("Authorization","Bearer "+token);q.Header.Set("X-Hoja-Board-ID",id)
  q.Header.Set("X-Hoja-P5-Boot",m.boardBoot)
  if epoch!=""{q.Header.Set("X-Hoja-Transport-Epoch",epoch)}
  if body!=""{q.Header.Set("Content-Type","application/json")}
  res,e:=server.Client().Do(q);if e!=nil{t.Fatal(e)};defer res.Body.Close();raw,_:=io.ReadAll(res.Body)
  if res.StatusCode!=want{t.Fatal(path,res.StatusCode,want)}
  return raw
 }
 activate:=func(req string,expected int)string{raw,_:=json.Marshal(map[string]any{"p5Boot":m.boardBoot,"requestId":strings.Repeat(req,48),"expectedEpoch":expected});return string(raw)}
 call(usb,"GET","/board/v1/me","","",200)
 call(usb,"GET","/board/v1/current","","",409)
 call(lan,"GET","/board/v1/current","","",403)
 call(usb,"POST","/board/v1/transport/activate",activate("1",0),"",200)
 call(usb,"GET","/board/v1/current","","1",200)
 if _,e:=m.activateBoardTransport(id,token,m.boardBoot,"supabase",strings.Repeat("2",48),1);e!=nil{t.Fatal(e)}
 call(usb,"GET","/board/v1/current","","1",409)
 call(usb,"GET","/board/v1/current","","2",409)
 call(lan,"POST","/board/v1/rooms/ready","{}","2",403)
 call(usb,"POST","/board/v1/transport/activate",activate("1",0),"",409)
 call(usb,"POST","/board/v1/transport/activate",activate("3",2),"",200)
 call(usb,"GET","/board/v1/current","","3",200)
 call(usb,"GET","/v1/snapshot","","3",404)
}
