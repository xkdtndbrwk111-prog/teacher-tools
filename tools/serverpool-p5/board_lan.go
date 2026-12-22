package main
import("bytes";"crypto/tls";"crypto/x509";"encoding/json";"errors";"fmt";"io";"net";"net/http";"os";"strings";"time")
type boardConfig struct {Bind string `json:"bind"`;Cert string `json:"cert"`;Key string `json:"key"`;USBLoopback bool `json:"usbLoopback,omitempty"`;DualTransport bool `json:"dualTransport,omitempty"`;USBSessionEvidence bool `json:"usbSessionEvidence,omitempty"`;USBOnly bool `json:"usbOnly,omitempty"`;Relay *relayStandbyConfig `json:"relay,omitempty"`}
type boardService struct {m *Main;cfg boardConfig;ln net.Listener;srv *http.Server;usbLn net.Listener;usbSrv *http.Server;clients chan struct{};standby *relayStandby}
func openBoard(m *Main,file string)(*boardService,error){
 raw,e:=os.ReadFile(file);if e!=nil||len(raw)>16384{return nil,errors.New("board config unavailable")}
 c,e:=decodeBoardConfig(raw);if e!=nil{return nil,e}
 m.mu.RLock();hasFence:=len(m.data.BoardTransportFences)>0;m.mu.RUnlock()
 if hasFence&&!c.DualTransport{return nil,errors.New("persisted transport fence requires dual mode")}
 pair,e:=tls.LoadX509KeyPair(c.Cert,c.Key);if e!=nil||len(pair.Certificate)==0{return nil,errors.New("board certificate unavailable")}
 cert,e:=x509.ParseCertificate(pair.Certificate[0]);host,_,_:=net.SplitHostPort(c.Bind);now:=m.now()
 if e!=nil||cert.VerifyHostname(host)!=nil||now.Before(cert.NotBefore)||!now.Before(cert.NotAfter){return nil,errors.New("board certificate IP SAN or validity mismatch")}
 // usbOnly: the phone left the provisioned Wi-Fi address (DHCP). The board keeps the
 // logical identity (Bind host = cert IP SAN, pinned); only the USB loopback serves it.
 var ln net.Listener
 if !c.USBOnly{ln,e=net.Listen("tcp4",c.Bind);if e!=nil{return nil,errors.New("board listener unavailable")}}
 s:=&boardService{m:m,cfg:c,ln:ln,clients:make(chan struct{},16)}
 s.srv=&http.Server{Handler:s.lanBoardHandler(),TLSConfig:&tls.Config{Certificates:[]tls.Certificate{pair},MinVersion:tls.VersionTLS12},ReadHeaderTimeout:3*time.Second,ReadTimeout:5*time.Second,WriteTimeout:5*time.Second,IdleTimeout:10*time.Second,MaxHeaderBytes:8192}
 if c.USBLoopback{
  if _,port,_:=net.SplitHostPort(c.Bind);port!="28864"{s.close();return nil,errors.New("USB board requires fixed logical endpoint")}
  if e=s.openUSBBoard();e!=nil{s.close();return nil,e}
 }
 if c.Relay!=nil{
  st,e:=newRelayStandby(m,c.DualTransport,c.Relay);if e!=nil{s.close();return nil,e}
  s.standby=st;m.usbStandby=st
  resumeP5RelayRevoke(c.Relay.CredentialsFile) // a cloud revoke left pending by a restart
 }
 m.usbEvidenceEnabled=c.USBSessionEvidence
 return s,nil
}
func decodeBoardConfig(raw []byte)(boardConfig,error){
 var c boardConfig;d:=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields();if d.Decode(&c)!=nil||d.Decode(new(any))!=io.EOF||!exactPrivate(c.Bind)||c.Cert==""||c.Key==""{return boardConfig{},errors.New("invalid board TLS config")}
 if c.USBSessionEvidence&&!c.DualTransport{return boardConfig{},errors.New("USB session evidence requires dual transport")}
 if c.USBOnly&&!c.USBLoopback{return boardConfig{},errors.New("USB-only board requires USB loopback")}
 if c.DualTransport&&!c.USBLoopback{return boardConfig{},errors.New("dual transport requires USB loopback")}
 if c.Relay!=nil&&!c.DualTransport{return boardConfig{},errors.New("relay standby requires dual transport")}
 return c,nil
}
const usbBoardBind="127.0.0.1:28866"
func(s *boardService)openUSBBoard()error{
 if s.usbLn!=nil||s.srv==nil||s.srv.TLSConfig==nil||!s.cfg.USBLoopback{return errors.New("USB board not enabled")}
 ln,e:=net.Listen("tcp4",usbBoardBind);if e!=nil{return errors.New("USB board loopback unavailable")}
 // Both transports use identical board handler and logical Wi-Fi Host/SAN,
 // P5 authority, client limit, command and receipt state. No admin API.
 h:=s.handler();if s.cfg.DualTransport{h=s.fencedUSBHandler()}
 s.usbLn=ln;s.usbSrv=&http.Server{Handler:http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  host,_,e:=net.SplitHostPort(r.RemoteAddr);if e!=nil||host!="127.0.0.1"{http.Error(w,"forbidden",403);return};h.ServeHTTP(w,r)
 }),TLSConfig:s.srv.TLSConfig.Clone(),ReadHeaderTimeout:3*time.Second,ReadTimeout:5*time.Second,WriteTimeout:5*time.Second,IdleTimeout:10*time.Second,MaxHeaderBytes:8192}
 return nil
}
func(s *boardService)close(){s.standby.close();if s.usbSrv!=nil{_ = s.usbSrv.Close()};if s.usbLn!=nil{_ = s.usbLn.Close()};if s.srv!=nil{_ = s.srv.Close()};if s.ln!=nil{_ = s.ln.Close()}}
func(s *boardService)start(){if s.ln!=nil{go func(){if e:=s.srv.ServeTLS(s.ln,"","");e!=nil&&e!=http.ErrServerClosed{fmt.Fprintln(os.Stderr,"BOARD_LISTENER_FAILED")}}();fmt.Println("BOARD_READY",s.ln.Addr().String())}else{fmt.Println("BOARD_READY usb-only")};if s.usbLn!=nil{go func(){if e:=s.usbSrv.ServeTLS(s.usbLn,"","");e!=nil&&e!=http.ErrServerClosed{fmt.Fprintln(os.Stderr,"USB_BOARD_LISTENER_FAILED")}}();fmt.Println("USB_BOARD_LOOPBACK_READY")};if s.standby!=nil{s.standby.start();fmt.Println("USB_RELAY_STANDBY_READY",s.standby.mode)}}
func boardJSON(w http.ResponseWriter,v any){w.Header().Set("Content-Type","application/json");_ = json.NewEncoder(w).Encode(v)}
func boardDecode(w http.ResponseWriter,r *http.Request,allowed []string,out any)bool{
 if r.Header.Get("Content-Type")!="application/json"{return false}
 raw,e:=io.ReadAll(http.MaxBytesReader(w,r.Body,4096));if e!=nil||uniqueControlJSON(raw)!=nil{return false}
 var fields map[string]json.RawMessage;if json.Unmarshal(raw,&fields)!=nil||len(fields)!=len(allowed){return false}
 for _,k:=range allowed{if _,ok:=fields[k];!ok{return false}}
 return json.Unmarshal(raw,out)==nil
}
func(s *boardService)handler()http.Handler{return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
 w.Header().Set("Cache-Control","no-store");w.Header().Set("X-Content-Type-Options","nosniff")
 if r.TLS==nil||r.Host!=s.cfg.Bind||r.URL.RawQuery!=""||r.Header.Get("Origin")!=""{http.Error(w,"forbidden",403);return}
 for k:=range r.Header{l:=strings.ToLower(k);if l=="forwarded"||strings.HasPrefix(l,"x-forwarded-"){http.Error(w,"forbidden",403);return}}
 select{case s.clients<-struct{}{}:defer func(){<-s.clients}();default:http.Error(w,"busy",503);return}
 if r.Method=="POST"&&(r.URL.Path=="/board/v1/rooms/open"||r.URL.Path=="/board/v1/rooms/setup"||r.URL.Path=="/board/v1/rooms/ready"||r.URL.Path=="/board/v1/rooms/start"||r.URL.Path=="/board/v1/rooms/cancel"){
  boot:=r.Header.Values("X-Hoja-P5-Boot");if len(boot)!=1||boot[0]!=s.m.boardBoot{http.Error(w,"P5 boot changed",409);return}
 }
 switch{
 case r.Method=="POST"&&r.URL.Path=="/board/v1/pair/request":
  var q struct{Code string `json:"code"`;BoardID string `json:"boardId"`}
  if !boardDecode(w,r,[]string{"code","boardId"},&q){http.Error(w,"invalid request",400);return}
  id,claim,e:=s.m.requestBoardPairing(q.Code,q.BoardID);if e!=nil{http.Error(w,"pairing unavailable",403);return};boardJSON(w,map[string]string{"requestId":id,"claim":claim})
 case r.Method=="POST"&&r.URL.Path=="/board/v1/pair/claim":
  var q struct{RequestID string `json:"requestId"`;Claim string `json:"claim"`}
  if !boardDecode(w,r,[]string{"requestId","claim"},&q){http.Error(w,"invalid request",400);return}
  token,b,e:=s.m.claimBoardPairing(q.RequestID,q.Claim);if e!=nil{http.Error(w,"pairing unavailable",403);return};boardJSON(w,map[string]any{"token":token,"boardId":b.BoardID,"classId":b.ClassID,"classLabel":b.ClassLabel})
 case r.Method=="GET"&&r.URL.Path=="/board/v1/current":
  id,token,ok:=boardCredentials(r);if !ok{http.Error(w,"forbidden",403);return};out,e:=s.m.boardCurrent(id,token);if e!=nil{http.Error(w,"state unavailable",409);return};if s.m.usbStandby!=nil{out["phoneUsbAuto"]=s.m.usbStandby.autoState()};boardJSON(w,out)
 case r.Method=="POST"&&r.URL.Path=="/board/v1/result/review":
  id,token,ok:=boardCredentials(r);if !ok{http.Error(w,"forbidden",403);return};var q struct{RoomID string `json:"roomId"`}
  if !boardDecode(w,r,[]string{"roomId"},&q){http.Error(w,"invalid request",400);return}
  out,e:=s.m.boardReviewResult(id,token,q.RoomID);if e!=nil{http.Error(w,"review unavailable",409);return};boardJSON(w,out)
 case r.Method=="POST"&&r.URL.Path=="/board/v1/result/confirm":
  id,token,ok:=boardCredentials(r);if !ok{http.Error(w,"forbidden",403);return}
  var q struct{RoomID string `json:"roomId"`;ResultID string `json:"resultId"`;ReviewDigest string `json:"reviewDigest"`;P5Boot string `json:"p5Boot"`}
  if !boardDecode(w,r,[]string{"roomId","resultId","reviewDigest","p5Boot"},&q){http.Error(w,"invalid request",400);return}
  if e:=s.m.confirmBoardResultReview(id,token,q.P5Boot,q.RoomID,q.ResultID,q.ReviewDigest);e!=nil{http.Error(w,"review unavailable",409);return};boardJSON(w,map[string]any{"reviewed":true,"deletionAuthorized":false})
 case r.Method=="GET"&&r.URL.Path=="/board/v1/rooms":
  id,token,ok:=boardCredentials(r);if !ok{http.Error(w,"forbidden",403);return};out,e:=s.m.boardRooms(id,token);if e!=nil{http.Error(w,"forbidden",403);return};boardJSON(w,out)
 case r.Method=="POST"&&r.URL.Path=="/board/v1/receipt":
  id,token,ok:=boardCredentials(r);if !ok{http.Error(w,"forbidden",403);return};var q struct{CommandID string `json:"commandId"`}
  if !boardDecode(w,r,[]string{"commandId"},&q){http.Error(w,"invalid request",400);return}
  out,e:=s.m.boardReceiptState(id,token,q.CommandID);if e!=nil{http.Error(w,"receipt unavailable",403);return};boardJSON(w,out)
 case r.Method=="POST"&&r.URL.Path=="/board/v1/receipt/abandon":
  id,token,ok:=boardCredentials(r);if !ok{http.Error(w,"forbidden",403);return};var q struct{CommandID string `json:"commandId"`;P5Boot string `json:"p5Boot"`}
  if !boardDecode(w,r,[]string{"commandId","p5Boot"},&q){http.Error(w,"invalid request",400);return}
  if e:=s.m.abandonMissingBoardCommand(id,token,q.P5Boot,q.CommandID);e!=nil{http.Error(w,"command already recorded or unavailable",409);return};boardJSON(w,map[string]any{"ok":true})
 case r.Method=="POST"&&r.URL.Path=="/board/v1/rooms/open":
  id,token,ok:=boardCredentials(r);if !ok{http.Error(w,"forbidden",403);return};var q boardOpen
  if !decodeBoardOpen(w,r,&q){http.Error(w,"invalid request",400);return}
  out,e:=s.m.openPrivateBoardRoom(id,token,q);if errors.Is(e,errBoardResultReviewRequired){http.Error(w,"result review required",409);return};if e!=nil{http.Error(w,"room unavailable or conflict",409);return};boardJSON(w,out)
 case r.Method=="POST"&&(r.URL.Path=="/board/v1/rooms/setup"||r.URL.Path=="/board/v1/rooms/ready"||r.URL.Path=="/board/v1/rooms/start"):
  id,token,ok:=boardCredentials(r);if !ok{http.Error(w,"forbidden",403);return};var q boardRoomCommand
  if !boardDecode(w,r,[]string{"commandId","expectedRevision","roomId"},&q){http.Error(w,"invalid request",400);return}
  action:=strings.TrimPrefix(r.URL.Path,"/board/v1/rooms/")
  out,e:=s.m.boardRoomCommand(id,token,action,q);if e!=nil{http.Error(w,"room unavailable or conflict",409);return};boardJSON(w,out)
 case r.Method=="POST"&&r.URL.Path=="/board/v1/rooms/cancel":
  id,token,ok:=boardCredentials(r);if !ok{http.Error(w,"forbidden",403);return};var q boardRoomCommand
  if !boardDecode(w,r,[]string{"commandId","expectedRevision","roomId"},&q){http.Error(w,"invalid request",400);return}
  out,e:=s.m.boardRoomCancel(id,token,q);if e!=nil{http.Error(w,"room unavailable or already started",409);return};boardJSON(w,out)
 case r.Method=="POST"&&r.URL.Path=="/board/v1/rooms/invitation":
  id,token,ok:=boardCredentials(r);if !ok{http.Error(w,"forbidden",403);return};var q struct{RoomID string `json:"roomId"`}
  if !boardDecode(w,r,[]string{"roomId"},&q){http.Error(w,"invalid request",400);return}
  out,e:=s.m.boardInvitation(id,token,q.RoomID);if e!=nil{http.Error(w,"invitation unavailable",409);return};boardJSON(w,out)
 case r.Method=="GET"&&r.URL.Path=="/board/v1/me":
  auth:=r.Header.Values("Authorization");ids:=r.Header.Values("X-Hoja-Board-ID")
  if len(auth)!=1||len(ids)!=1||!strings.HasPrefix(auth[0],"Bearer "){http.Error(w,"forbidden",403);return}
  b,e:=s.m.authenticateBoard(ids[0],strings.TrimPrefix(auth[0],"Bearer "));if e!=nil{http.Error(w,"forbidden",403);return};boardJSON(w,map[string]string{"boardId":b.BoardID,"classId":b.ClassID,"classLabel":b.ClassLabel})
 default:http.NotFound(w,r)
 }
})}

func boardCredentials(r *http.Request)(string,string,bool){auth:=r.Header.Values("Authorization");ids:=r.Header.Values("X-Hoja-Board-ID");if len(auth)!=1||len(ids)!=1||!strings.HasPrefix(auth[0],"Bearer "){return "","",false};return ids[0],strings.TrimPrefix(auth[0],"Bearer "),true}
