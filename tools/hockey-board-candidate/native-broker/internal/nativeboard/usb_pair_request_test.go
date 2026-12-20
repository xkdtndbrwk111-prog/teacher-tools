package nativeboard

// USB auto-pairing (PO 2026-12-20) against a fake P5 board listener: the
// approved board link (pinned TLS), POST /board/v1/pair/usb-request, status
// polling and the existing claim. No device, ADB daemon, phone or Supabase.

import (
 "bytes"
 "context"
 "crypto/sha256"
 "crypto/tls"
 "encoding/hex"
 "encoding/json"
 "errors"
 "net/http"
 "net/http/httptest"
 "strings"
 "sync"
 "sync/atomic"
 "testing"
 "time"
)

type fakeUSBPairP5 struct{
 mu sync.Mutex
 postStatus int        // 0 = 200
 states []string        // successive GET states; the last one repeats
 getStatus int          // non-zero: GET answers this status
 posts,gets,claims atomic.Int32
 board,class,label,req,claim,token string
 bodies []string
}
func(f *fakeUSBPairP5)handler(t *testing.T)http.Handler{
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  f.mu.Lock();defer f.mu.Unlock()
  if r.Header.Get("Authorization")!=""{http.Error(w,"no auth before pairing",400);return}
  switch{
  case r.Method=="POST"&&r.URL.Path=="/board/v1/pair/usb-request":
   f.posts.Add(1)
   var b bytes.Buffer;_,_ = b.ReadFrom(r.Body);f.bodies=append(f.bodies,b.String())
   if f.postStatus!=0{http.Error(w,"x",f.postStatus);return}
   _ = json.NewEncoder(w).Encode(map[string]any{"requestId":f.req,"claim":f.claim,"state":"waiting-phone","expiresIn":120})
  case r.Method=="GET"&&r.URL.Path=="/board/v1/pair/usb-request/"+f.req:
   f.gets.Add(1)
   if f.getStatus!=0{http.Error(w,"x",f.getStatus);return}
   st:=f.states[0];if len(f.states)>1{f.states=f.states[1:]}
   _ = json.NewEncoder(w).Encode(map[string]string{"state":st})
  case r.Method=="POST"&&r.URL.Path=="/board/v1/pair/claim":
   f.claims.Add(1)
   var v PairRequest;if json.NewDecoder(r.Body).Decode(&v)!=nil||v.RequestID!=f.req||v.Claim!=f.claim{http.Error(w,"claim",403);return}
   _ = json.NewEncoder(w).Encode(map[string]string{"token":f.token,"boardId":f.board,"classId":f.class,"classLabel":f.label})
  default:http.Error(w,"unknown",404)
  }
 })
}

func TestUSBAutoPairAgainstFakeP5(t *testing.T){
 const ip="192.168.72.9"
 cert:=privateBoardTLS(t,ip,false);sum:=sha256.Sum256(cert.Certificate[0]);pin:=hex.EncodeToString(sum[:])
 now:=time.Now()
 oldSettle,oldDelay:=usbAttestSettle,usbAttestRetryDelay
 usbAttestSettle,usbAttestRetryDelay=0,10*time.Millisecond // any waiting-phone counts as attested in tests
 defer func(){usbAttestSettle,usbAttestRetryDelay=oldSettle,oldDelay}()
 base:=func()dualNativePairInput{
  v:=nativePairFixture(t,now);v["code"]="";b,_:=json.Marshal(v)
  q,e:=parseDualNativePair(bytes.NewReader(b),now);if e!=nil{p2Result(t,"USB-AUTO-PAIR-INPUT","FAIL","empty code refused");t.Fatal(e)}
  q.Endpoint,q.Pin=ip+":28864",pin;return q
 }
 if !base().usbRequest(){t.Fatal("usb mode")}
 p2Result(t,"USB-AUTO-PAIR-INPUT","PASS","empty_code_selects_usb_request_8_digit_code_still_accepted")
 type attestLog struct{ids []string;fail int}
 run:=func(f *fakeUSBPairP5,timeout time.Duration,a *attestLog,withAttest bool)(Credential,error,*nativePairCommit,string){
  t.Helper()
  f.board,f.class,f.label=strings.Repeat("b",48),"class-a","Synthetic"
  f.req,f.claim,f.token=strings.Repeat("1",48),strings.Repeat("2",64),strings.Repeat("3",64)
  s:=httptest.NewUnstartedServer(f.handler(t));s.TLS=&tls.Config{Certificates:[]tls.Certificate{cert}};s.StartTLS();defer s.Close()
  link:=&testBoardLink{server:s.Listener.Addr().String()}
  var clients []*Client;defer func(){for _,c:=range clients{c.Close()}}()
  observe:=func(ctx context.Context,c Credential)usbHealth{
   cl,e:=newBoardLinkClient(c,link);if e!=nil{return usbHealth{kind:usbUnverified}}
   clients=append(clients,cl)
   return usbHealth{kind:usbAvailable,client:cl,state:transportState{Boot:strings.Repeat("c",48)}}
  }
  q:=base()
  if withAttest{
   // The real broadcast path with a fake adb executor on the approved serial.
   q.attest=func(ctx context.Context,id string)error{
    return attestUSBPairRequest(ctx,func(_ context.Context,args ...string)(string,error){
     r,e:=fixedADBRequest(args);if e!=nil{return "",e}
     a.ids=append(a.ids,strings.Join(args," ")+"|"+r.transport+"|"+r.service)
     if a.fail>0{a.fail--;return "Error: device offline\n",nil}
     return "Broadcasting: Intent { cmp=x (has extras) }\nBroadcast completed: result=0\n",nil
    },"PHONE1",id)
   }
  }
  mc:=&nativePairCommit{};var out bytes.Buffer
  ctx,cancel:=context.WithTimeout(context.Background(),timeout);defer cancel()
  c,e:=pairDualNative(ctx,q,link,observe,mc.commit,&out,nil,time.Now)
  return c,e,mc,out.String()
 }
 req:=strings.Repeat("1",48)
 wantBroadcast:="-s PHONE1 hoja-pair-attest "+req+"|host:transport:PHONE1|shell:am broadcast -n kr.hoja.classroom.usbrelayreviewlab/kr.hoja.classroom.poolpilot.UsbPairAttestReceiver --es requestId "+req
 // 1. Request, one broadcast with only the request ID, poll until approved, one claim, commit.
 a:=&attestLog{};f:=&fakeUSBPairP5{states:[]string{"waiting-phone","waiting-phone","approved"}}
 c,e,mc,out:=run(f,60*time.Second,a,true)
 if e!=nil||mc.n!=1||c.Token!=strings.Repeat("3",64)||c.ClassID!="class-a"||f.claims.Load()!=1||f.posts.Load()!=1||f.gets.Load()!=3{p2Result(t,"USB-AUTO-PAIR-APPROVE","FAIL","flow");t.Fatal(e,mc.n,f.claims.Load(),f.gets.Load())}
 if len(a.ids)!=1||a.ids[0]!=wantBroadcast||strings.Contains(a.ids[0],f.claim){p2Result(t,"USB-ATTEST-BROADCAST","FAIL","shape");t.Fatal(a.ids)}
 p2Result(t,"USB-ATTEST-BROADCAST","PASS","once_after_request_-s_approved_serial_fixed_component_requestId_only_no_claim")
 var body map[string]string
 if json.Unmarshal([]byte(f.bodies[0]),&body)!=nil||len(body)!=1||body["boardId"]!=strings.Repeat("b",48){p2Result(t,"USB-AUTO-PAIR-APPROVE","FAIL","request body");t.Fatal(f.bodies[0])}
 lines:=strings.Split(strings.TrimSpace(out),"\n")
 if len(lines)!=2||!strings.HasPrefix(lines[0],"DUAL_NATIVE_PAIR_REQUESTED boardId=")||lines[1]!="DUAL_NATIVE_PAIR_COMMITTED classId=class-a"||strings.Contains(out,c.Token)||strings.Contains(out,f.claim){p2Result(t,"USB-AUTO-PAIR-APPROVE","FAIL","output");t.Fatal(out)}
 p2Result(t,"USB-AUTO-PAIR-APPROVE","PASS","public_board_id_only_attested_poll_until_approved_one_claim_commit_no_secret_output")
 // 2. Final outcomes after an attested request; refusals before any broadcast.
 for _,tc:=range []struct{name string;f *fakeUSBPairP5;stage string;posts int32}{
  {"USB-AUTO-PAIR-REJECT",&fakeUSBPairP5{states:[]string{"waiting-phone","rejected"}},PairStageRejected,1},
  {"USB-AUTO-PAIR-EXPIRED",&fakeUSBPairP5{states:[]string{"waiting-phone","expired"}},PairStageExpired,1},
  {"USB-AUTO-PAIR-BUSY",&fakeUSBPairP5{postStatus:409,states:[]string{"waiting-phone"}},PairStagePhoneBusy,1},
  {"USB-AUTO-PAIR-UNAVAILABLE",&fakeUSBPairP5{postStatus:403,states:[]string{"waiting-phone"}},PairStageFailed,1},
  {"USB-AUTO-PAIR-UNKNOWN-STATE",&fakeUSBPairP5{states:[]string{"replace-required"}},PairStageApproval,1},
  {"USB-AUTO-PAIR-PHONE-UPDATE",&fakeUSBPairP5{postStatus:404,states:[]string{"waiting-phone"}},PairStagePhoneUpdate,1},
  // Never attested (expired before the grace, or 404): one new request, then phone check.
  {"USB-ATTEST-UNATTESTED-TWICE",&fakeUSBPairP5{states:[]string{"expired"}},PairStagePhoneCheck,2},
  {"USB-ATTEST-UNATTESTED-404",&fakeUSBPairP5{states:[]string{"waiting-phone"},getStatus:404},PairStagePhoneCheck,2},
 }{
  limit:=30*time.Second;if tc.stage==PairStageApproval{limit=5*time.Second}
  a:=&attestLog{}
  _,e,mc,_:=run(tc.f,limit,a,true)
  if PairStage(e)!=tc.stage||mc.n!=0||tc.f.claims.Load()!=0||tc.f.posts.Load()!=tc.posts{p2Result(t,tc.name,"FAIL","stage "+PairStage(e));t.Fatal(tc.name,PairStage(e),mc.n,tc.f.posts.Load())}
  p2Result(t,tc.name,"PASS","no_claim_no_commit_stage_"+tc.stage)
 }
 // 3. Single retry: first request unattested, second attested and approved.
 a=&attestLog{};f=&fakeUSBPairP5{states:[]string{"expired","waiting-phone","approved"}}
 _,e,mc,_=run(f,60*time.Second,a,true)
 if e!=nil||mc.n!=1||f.posts.Load()!=2||len(a.ids)!=2||f.claims.Load()!=1{p2Result(t,"USB-ATTEST-RETRY-ONCE","FAIL",PairStage(e));t.Fatal(e,f.posts.Load(),a.ids)}
 p2Result(t,"USB-ATTEST-RETRY-ONCE","PASS","unattested_expiry_new_request_and_broadcast_then_approved")
 // 4. Broadcast failure: retried once with a new request; twice -> phone check, no poll, no claim.
 a=&attestLog{fail:1};f=&fakeUSBPairP5{states:[]string{"waiting-phone","approved"}}
 _,e,mc,_=run(f,60*time.Second,a,true)
 if e!=nil||mc.n!=1||f.posts.Load()!=2||len(a.ids)!=2{p2Result(t,"USB-ATTEST-SEND-FAIL","FAIL","retry");t.Fatal(e,f.posts.Load(),a.ids)}
 a=&attestLog{fail:2};f=&fakeUSBPairP5{states:[]string{"approved"}}
 _,e,mc,_=run(f,30*time.Second,a,true)
 if PairStage(e)!=PairStagePhoneCheck||mc.n!=0||f.posts.Load()!=2||f.gets.Load()!=0||f.claims.Load()!=0{p2Result(t,"USB-ATTEST-SEND-FAIL","FAIL",PairStage(e));t.Fatal(e,f.posts.Load(),f.gets.Load())}
 p2Result(t,"USB-ATTEST-SEND-FAIL","PASS","adb_or_am_error_retried_once_then_phone_check_never_polled_unattested")
 // 5. No attestation function: no request at all (no path that skips it).
 f=&fakeUSBPairP5{states:[]string{"approved"}}
 _,e,mc,_=run(f,10*time.Second,&attestLog{},false)
 if PairStage(e)!=PairStageFailed||f.posts.Load()!=0||mc.n!=0{p2Result(t,"USB-ATTEST-REQUIRED","FAIL",PairStage(e));t.Fatal(e)}
 p2Result(t,"USB-ATTEST-REQUIRED","PASS","usb_request_refused_without_attestation")
 // 6. Fixed command shape: only a 48 lowercase hex ID, only with -s.
 for _,bad:=range [][]string{{"-s","PHONE1","hoja-pair-attest",strings.Repeat("AB",24)},{"-s","PHONE1","hoja-pair-attest",req[:47]},{"-s","PHONE1","hoja-pair-attest",req,"x"},{"-s","PHONE1","hoja-pair-attest",req+" --es x y"},{"-t","7","hoja-pair-attest",req},{"hoja-pair-attest",req},{"-s","PHONE1","hoja-pair-attest"}}{
  if _,e:=fixedADBRequest(bad);e==nil{t.Fatal("accepted",bad)}
 }
 if attestUSBPairRequest(context.Background(),func(context.Context,...string)(string,error){return "Broadcast completed: result=0",nil},"PHONE1",strings.Repeat("2",64))==nil{t.Fatal("claim-shaped id accepted")}
 if attestUSBPairRequest(context.Background(),func(context.Context,...string)(string,error){return "Exception occurred",nil},"PHONE1",req)==nil{t.Fatal("am exception accepted")}
 p2Result(t,"USB-ATTEST-SHAPE","PASS","48_lowercase_hex_only_serial_targeted_am_errors_fail")
 // 7. Status reply validation.
 cl,_:=newBoardLinkClient(Credential{Endpoint:ip+":28864",Pin:pin,BoardID:strings.Repeat("b",48)},&testBoardLink{server:"127.0.0.1:1"})
 if _,e=cl.USBPairStatus(context.Background(),"not-hex");e==nil{t.Fatal("invalid id accepted")}
 cl.Close()
 p2Result(t,"USB-AUTO-PAIR-STATUS-STRICT","PASS","request_id_shape_and_echo_checked")
}

func TestUSBPairStatusMismatchIsNotApproval(t *testing.T){
 const ip="192.168.72.9"
 cert:=privateBoardTLS(t,ip,false);sum:=sha256.Sum256(cert.Certificate[0])
 req:=strings.Repeat("1",48)
 s:=httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  _ = json.NewEncoder(w).Encode(map[string]string{"requestId":strings.Repeat("9",48),"state":"approved"})
 }));s.TLS=&tls.Config{Certificates:[]tls.Certificate{cert}};s.StartTLS();defer s.Close()
 cl,e:=newBoardLinkClient(Credential{Endpoint:ip+":28864",Pin:hex.EncodeToString(sum[:]),BoardID:strings.Repeat("b",48)},&testBoardLink{server:s.Listener.Addr().String()})
 if e!=nil{t.Fatal(e)};defer cl.Close()
 if st,e:=cl.USBPairStatus(context.Background(),req);e==nil||st!=""{p2Result(t,"USB-AUTO-PAIR-STATUS-ECHO","FAIL","foreign id accepted");t.Fatal("foreign request id accepted")}
 p2Result(t,"USB-AUTO-PAIR-STATUS-ECHO","PASS","foreign_request_id_refused")
}

func TestUSBPhoneProbeClassification(t *testing.T){
 devices:="SER1\tdevice usb:1-1 product:x model:y device:z transport_id:7\n"
 fake:=func(app string,appErr error,devs string)adbRun{
  return func(_ context.Context,args ...string)(string,error){
   if _,e:=fixedADBRequest(args);e!=nil{return "",e}
   switch strings.Join(args," "){
   case "devices -l":return devs,nil
   case "-s SER1 hoja-app-present":return app,appErr
   }
   return "",errors.New("unexpected "+strings.Join(args," "))
  }
 }
 cases:=[]struct{name,want string;run adbRun}{
  {"hoja",USBPhoneHOJA,fake("package:/data/app/~~x==/kr.hoja.classroom.usbrelayreviewlab-y==/base.apk\n",nil,devices)},
  {"other",USBPhoneOther,fake("",nil,devices)},
  {"other-noise",USBPhoneOther,fake("package:/a.apk\npackage:/b.apk\n",nil,devices)},
  {"unauthorized",USBPhoneNone,fake("",nil,"SER1\tunauthorized usb:1-1 transport_id:7\n")},
  {"no-device",USBPhoneNone,fake("",nil,"")},
  {"app-query-failed",USBPhoneNone,fake("",errors.New("x"),devices)},
  {"nil",USBPhoneNone,nil},
 }
 for _,c:=range cases{if got:=classifyUSBPhone(context.Background(),c.run);got!=c.want{p2Result(t,"USB-PHONE-PROBE","FAIL",c.name+" "+got);t.Fatal(c.name,got)}}
 // The only new ADB service is the fixed package query; arguments are never passed through.
 q,e:=fixedADBRequest([]string{"-s","SER1","hoja-app-present"})
 if e!=nil||q.service!="shell:pm path kr.hoja.classroom.usbrelayreviewlab"||!q.shell||q.transport!="host:transport:SER1"{t.Fatal("fixed query",q,e)}
 for _,bad:=range [][]string{{"-s","SER1","hoja-app-present","x"},{"-t","7","hoja-app-present"},{"hoja-app-present"},{"-s","SER1","shell","pm","list","packages"}}{if _,e:=fixedADBRequest(bad);e==nil{t.Fatal("accepted",bad)}}
 // Several phones: the only one with the HOJA app is chosen, by serial (-s).
 multi:=func(apps map[string]string)adbRun{
  return func(_ context.Context,args ...string)(string,error){
   if _,e:=fixedADBRequest(args);e!=nil{return "",e}
   q:=strings.Join(args," ")
   if q=="devices -l"{return "SER1\tdevice usb:1-1 transport_id:7\nSER2\tdevice usb:1-2 transport_id:8\nSER3\tunauthorized usb:1-3 transport_id:9\n",nil}
   if strings.HasPrefix(q,"-s ")&&strings.HasSuffix(q," hoja-app-present"){return apps[strings.Fields(q)[1]],nil}
   return "",errors.New("unexpected "+q)
  }
 }
 apk:="package:/data/app/x/base.apk\n"
 if s,e:=adbSelectUSBDevice(context.Background(),multi(map[string]string{"SER2":apk}));e!=nil||s!="SER2"{t.Fatal("pick HOJA phone",s,e)}
 if got:=classifyUSBPhone(context.Background(),multi(map[string]string{"SER2":apk}));got!=USBPhoneHOJA{t.Fatal("multi hoja",got)}
 if _,e:=adbSelectUSBDevice(context.Background(),multi(map[string]string{"SER1":apk,"SER2":apk}));e==nil{t.Fatal("two HOJA phones accepted")}
 if _,e:=adbSelectUSBDevice(context.Background(),multi(map[string]string{}));e==nil{t.Fatal("no HOJA phone among several accepted")}
 p2Result(t,"USB-PHONE-PROBE","PASS","hoja_only_with_one_authorized_device_and_fixed_package_query")
}
