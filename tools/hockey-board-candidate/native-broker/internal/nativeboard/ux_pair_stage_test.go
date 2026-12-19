package nativeboard

// Teacher UX (2026-12-18): the teacher types only the one-time code. These
// tests pin (a) the fixed stage names that replace the single PROFILE_OPEN,
// (b) reading P5's endpoint/pin over the USB board link instead of typed
// values, and (c) that every security gate of the field-tested pairing
// (approved ADB, single USB device, one-time code, phone approval, class,
// live USB boot, commit order) still holds with automatic identity.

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
 "os"
 "path/filepath"
 "strings"
 "testing"
 "time"
)

func TestUXPairStageMapping(t *testing.T){
 cases:=[]struct{e error;want string}{
  {errADBNotApproved,PairStageADBNotApproved},
  {errADBForeignOwner,PairStageADBForeign},
  {errApprovedADBStopped,PairStageADBStopped},
  {errP5Reachability,PairStageP5},
  {errors.New("approved single USB device unavailable"),PairStageUSBDevice},
  {pairStage(PairStageSave),PairStageSave},
 }
 for _,c:=range cases{if got:=PairStage(pairStageOf(c.e,PairStageUSBDevice));got!=c.want{p2Result(t,"UX-PAIR-STAGE-MAP","FAIL",c.want);t.Fatal(c.e,got)}}
 if PairStage(pairRequestStage(HTTPError{403}))!=PairStageCode||PairStage(pairRequestStage(errP5Reachability))!=PairStageP5||PairStage(pairRequestStage(errors.New("P5 connection failed")))!=PairStageP5{p2Result(t,"UX-PAIR-STAGE-MAP","FAIL","request");t.Fatal("request stage")}
 if PairStage(errors.New("x"))!=PairStageFailed||PairStage(errDualNativePair)!=PairStageFailed{t.Fatal("generic stage")}
 all:=[]string{PairStageInput,PairStageAlready,PairStageADBStopped,PairStageADBNotApproved,PairStageADBForeign,PairStageUSBDevice,PairStageP5,PairStageCode,PairStageApproval,PairStageClass,PairStageUSBLost,PairStageSave,PairStageFailed}
 seen:=map[string]bool{}
 for _,s:=range all{
  if seen[s]||!strings.HasPrefix(s,"PAIR_")||strings.Trim(s,"ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_")!=""{t.Fatal("stage name",s)}
  seen[s]=true
  if strings.Contains(pairStage(s).Error(),"PROFILE_OPEN"){t.Fatal("generic name")}
 }
 p2Result(t,"UX-PAIR-STAGE-MAP","PASS","typed_errors_to_fixed_stage_names")
}

func uxAutoFixture(t *testing.T,now time.Time)map[string]any{
 v:=nativePairFixture(t,now);v["endpoint"]="";v["pin"]=""
 a:=v["adb"].(map[string]any);a["adbPath"]="";a["adbPin"]="";a["serial"]=""
 return v
}

func TestUXPairAutoInput(t *testing.T){
 now:=time.Now()
 enc:=func(v map[string]any)*bytes.Reader{b,_:=json.Marshal(v);return bytes.NewReader(b)}
 q,e:=parseDualNativePair(enc(uxAutoFixture(t,now)),now)
 if e!=nil||!q.autoIdentity()||!q.autoADB(){p2Result(t,"UX-PAIR-AUTO-INPUT","FAIL","code-only input denied");t.Fatal(e)}
 half:=uxAutoFixture(t,now);half["pin"]=strings.Repeat("a",64)
 if _,e:=parseDualNativePair(enc(half),now);PairStage(e)!=PairStageInput{t.Fatal("endpoint without pin accepted",e)}
 halfADB:=uxAutoFixture(t,now);halfADB["adb"].(map[string]any)["adbPin"]=strings.Repeat("d",64)
 if _,e:=parseDualNativePair(enc(halfADB),now);PairStage(e)!=PairStageInput{t.Fatal("adb digest without path accepted",e)}
 bad:=uxAutoFixture(t,now);bad["code"]="1234"
 if _,e:=parseDualNativePair(enc(bad),now);PairStage(e)!=PairStageInput{t.Fatal("short code stage",e)}
 // No relay input (2026-12-19): the launcher sends none, and any is refused.
 withRelay:=uxAutoFixture(t,now);withRelay["relay"]=map[string]any{}
 if _,e:=parseDualNativePair(enc(withRelay),now);PairStage(e)!=PairStageInput{p2Result(t,"UX-PAIR-AUTO-INPUT","FAIL","relay input accepted");t.Fatal("relay input",e)}
 // The platform core never resolves ADB itself: automatic ADB is the
 // Windows entry point's job, and the core refuses before any stream.
 link:=&testBoardLink{server:"127.0.0.1:1"}
 if _,e:=pairDualNative(context.Background(),q,link,nil,nil,&bytes.Buffer{},nil,time.Now);PairStage(e)!=PairStageInput||link.opens.Load()!=0{t.Fatal("core accepted unresolved ADB")}
 p2Result(t,"UX-PAIR-AUTO-INPUT","PASS","code_only_input_strict_both_or_neither")
}

// P5's certificate is read over the board link; only a valid leaf naming
// exactly one private IPv4 is accepted, and the pin is that exact leaf.
func TestUXDiscoverUSBIdentity(t *testing.T){
 serve:=func(cert tls.Certificate)(*httptest.Server,*testBoardLink){
  s:=httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){http.Error(w,"no",403)}))
  s.TLS=&tls.Config{Certificates:[]tls.Certificate{cert}};s.StartTLS()
  return s,&testBoardLink{server:s.Listener.Addr().String()}
 }
 ctx:=context.Background()
 good:=privateBoardTLS(t,"192.168.1.2",false);sum:=sha256.Sum256(good.Certificate[0])
 s,l:=serve(good)
 ep,pin,e:=discoverUSBIdentity(ctx,l);s.Close()
 if e!=nil||ep!="192.168.1.2:28864"||pin!=hex.EncodeToString(sum[:])||l.opens.Load()!=1{p2Result(t,"UX-USB-IDENTITY","FAIL","valid leaf");t.Fatal(ep,pin,e)}
 for name,cert:=range map[string]tls.Certificate{"expired":privateBoardTLS(t,"192.168.1.2",true),"public":privateBoardTLS(t,"8.8.8.8",false),"loopback":privateBoardTLS(t,"127.0.0.1",false)}{
  s,l:=serve(cert)
  if _,_,e:=discoverUSBIdentity(ctx,l);PairStage(e)!=PairStageP5{s.Close();p2Result(t,"UX-USB-IDENTITY","FAIL",name);t.Fatal("accepted",name)}
  s.Close()
 }
 off:=&testBoardLink{server:"127.0.0.1:1"};off.offline.Store(true)
 if _,_,e:=discoverUSBIdentity(ctx,off);PairStage(e)!=PairStageP5{t.Fatal("offline link")}
 p2Result(t,"UX-USB-IDENTITY","PASS","pin_and_endpoint_from_usb_leaf_private_ipv4_only")
}

// Actual pinned P5 process: the teacher's code-only pairing (endpoint and pin
// read over USB) with each failure reported by its own stage.
func TestPinnedP5ProcessUXCodeOnlyPair(t *testing.T){
 bin:=os.Getenv("HOJA_SYNTHETIC_P5_BIN")
 if bin==""{t.Skip("opt-in P5 process integration")}
 if !filepath.IsAbs(bin){t.Fatal("absolute pinned P5 binary required")}
 p:=startUSBOnlyP5(t,bin);defer p.stop()
 ctx,cancel:=context.WithTimeout(context.Background(),150*time.Second);defer cancel()
 link:=&testBoardLink{server:"127.0.0.1:28866"}
 board:=strings.Repeat("c",48);class:="ux-class";label:="Synthetic"
 open:=func()string{t.Helper();var v struct{Code string `json:"code"`};if e:=p.local(ctx,"/v1/board/pair/open",map[string]string{"classId":class,"classLabel":label},&v);e!=nil{t.Fatal("pair open",e)};return v.Code}
 approveLater:=func(req string){go func(){
  time.Sleep(2500*time.Millisecond)
  if e:=p.local(ctx,"/v1/board/pair/approve",map[string]string{"requestId":req,"boardId":board,"classId":class},nil);e!=nil{t.Error("approval",e)}
 }()}
 now:=time.Now()
 base:=nativePairFixture(t,now)
 input:=func(code string)dualNativePairInput{
  b,_:=json.Marshal(base);q,e:=parseDualNativePair(bytes.NewReader(b),now);if e!=nil{t.Fatal(e)}
  q.Endpoint,q.Pin,q.BoardID,q.ClassID,q.ClassLabel,q.Code="","",board,class,label,code
  return q
 }
 var clients []*Client
 defer func(){for _,c:=range clients{c.Close()}}()
 observe:=func(ctx context.Context,c Credential)usbHealth{
  cl,e:=newBoardLinkClient(c,link);if e!=nil{return usbHealth{kind:usbUnverified}}
  clients=append(clients,cl)
  s,e:=cl.readTransportState(ctx);if e!=nil{return usbHealth{kind:usbUnverified}}
  return usbHealth{kind:usbAvailable,client:cl,state:s}
 }

 // Identity read over USB equals the P5 process's own logical endpoint and pin.
 ep,pin,e:=discoverUSBIdentity(ctx,link)
 if e!=nil||ep!=p.logical||pin!=p.pin{p2Result(t,"UX-P5-USB-IDENTITY","FAIL","mismatch");t.Fatal(ep,pin,e)}
 p2Result(t,"UX-P5-USB-IDENTITY","PASS","logical_endpoint_and_pin_match_p5")

 // Wrong code: refused by P5 with its own stage, nothing committed.
 issued:=open();wrong:="00000000";if issued==wrong{wrong="11111111"}
 mc:=&nativePairCommit{}
 if _,e:=pairDualNative(ctx,input(wrong),link,observe,mc.commit,&bytes.Buffer{},nil,time.Now);PairStage(e)!=PairStageCode||mc.n!=0{p2Result(t,"UX-PAIR-STAGE-CODE","FAIL",PairStage(e));t.Fatal("wrong code",e)}
 p2Result(t,"UX-PAIR-STAGE-CODE","PASS","wrong_code_PAIR_CODE_REJECTED_no_commit")

 // Code-only pairing: approved on the phone, committed with the USB-read identity.
 var out bytes.Buffer
 cred,e:=pairDualNative(ctx,input(open()),link,observe,mc.commit,&out,approveLater,time.Now)
 if e!=nil||mc.n!=1||cred.Endpoint!=p.logical||cred.Pin!=p.pin||cred.ClassID!=class||!hexN(cred.Token,64)||mc.p.Token!=cred.Token||!hexN(mc.p.Boot,48){p2Result(t,"UX-PAIR-CODE-ONLY","FAIL","pairing");t.Fatal("pairing",e,mc.n)}
 lines:=strings.Split(strings.TrimSpace(out.String()),"\n")
 if len(lines)!=2||!strings.HasPrefix(lines[0],"DUAL_NATIVE_PAIR_REQUESTED boardId="+board)||lines[1]!="DUAL_NATIVE_PAIR_COMMITTED classId="+class{t.Fatal(out.String())}
 for _,secret:=range []string{cred.Token,cred.Pin,mc.d.Key}{if strings.Contains(out.String(),secret){p2Result(t,"UX-PAIR-CODE-ONLY","FAIL","secret in output");t.Fatal("secret")}}
 p2Result(t,"UX-PAIR-CODE-ONLY","PASS","usb_read_identity_phone_approval_commit")

 // Class differs from this board's class: own stage, never committed.
 cls:=input(open());cls.ClassID="other-class";mc2:=&nativePairCommit{}
 short,c2:=context.WithTimeout(ctx,20*time.Second)
 if _,e=pairDualNative(short,cls,link,observe,mc2.commit,&bytes.Buffer{},approveLater,time.Now);PairStage(e)!=PairStageClass||mc2.n!=0{c2();p2Result(t,"UX-PAIR-STAGE-CLASS","FAIL",PairStage(e));t.Fatal("class",e)}
 c2();p2Result(t,"UX-PAIR-STAGE-CLASS","PASS","class_mismatch_own_stage_no_commit")

 // Phone lost after the claim: own stage, never committed.
 mc3:=&nativePairCommit{}
 down:=func(context.Context,Credential)usbHealth{return usbHealth{kind:usbUnavailable}}
 if _,e=pairDualNative(ctx,input(open()),link,down,mc3.commit,&bytes.Buffer{},approveLater,time.Now);PairStage(e)!=PairStageUSBLost||mc3.n!=0{p2Result(t,"UX-PAIR-STAGE-USB-LOST","FAIL",PairStage(e));t.Fatal("usb lost",e)}
 p2Result(t,"UX-PAIR-STAGE-USB-LOST","PASS","no_commit_without_live_boot")

 // Save failure: own stage.
 failing:=func(Credential,dualProfile,p5PairCredentials)error{return errors.New("disk")}
 if _,e=pairDualNative(ctx,input(open()),link,observe,failing,&bytes.Buffer{},approveLater,time.Now);PairStage(e)!=PairStageSave{p2Result(t,"UX-PAIR-STAGE-SAVE","FAIL",PairStage(e));t.Fatal("save",e)}
 p2Result(t,"UX-PAIR-STAGE-SAVE","PASS","commit_failure_own_stage")

 // No approval on the phone (last: leaves a pending request): own stage.
 mc4:=&nativePairCommit{}
 short,c4:=context.WithTimeout(ctx,6*time.Second)
 _,e=pairDualNative(short,input(open()),link,observe,mc4.commit,&bytes.Buffer{},nil,time.Now);c4()
 if PairStage(e)!=PairStageApproval||mc4.n!=0{p2Result(t,"UX-PAIR-STAGE-APPROVAL","FAIL",PairStage(e));t.Fatal("approval",e)}
 p2Result(t,"UX-PAIR-STAGE-APPROVAL","PASS","no_phone_approval_own_stage_no_commit")

 // Server stopped: unreachable stage before any request.
 p.stop();off:=&testBoardLink{server:"127.0.0.1:28866"}
 if _,e=pairDualNative(ctx,input("12345678"),off,observe,mc4.commit,&bytes.Buffer{},nil,time.Now);PairStage(e)!=PairStageP5{p2Result(t,"UX-PAIR-STAGE-P5","FAIL",PairStage(e));t.Fatal("p5 down",e)}
 p2Result(t,"UX-PAIR-STAGE-P5","PASS","classroom_server_down_own_stage")
}

// One-time auto USB setting: only on the same single verified device, with
// the fixed request; any device text or identity change is a failure.
func TestUXGrantAutoUSBSetting(t *testing.T){
 ctx:=context.Background()
 fake:=func(serial,reply string,fail bool,seen *[]string)adbRun{
  return func(_ context.Context,args ...string)(string,error){
   *seen=append(*seen,strings.Join(args," "))
   if _,e:=fixedADBRequest(args);e!=nil{return "",e}
   switch strings.Join(args," "){
   case "-d get-serialno":return serial+"\n",nil
   case "devices -l":return serial+" device usb:1 transport_id:9\n",nil
   }
   if fail{return "",errors.New("adb")}
   return reply,nil
  }
 }
 var seen []string
 if !grantAutoUSBSetting(ctx,fake("PHONE1","",false,&seen),"PHONE1")||seen[len(seen)-1]!="-t 9 grant-auto-usb-setting"{p2Result(t,"UX-AUTO-USB-GRANT","FAIL","ok path");t.Fatal(seen)}
 for name,run:=range map[string]adbRun{
  "other-device":fake("PHONE2","",false,&seen),
  "pm-error":fake("PHONE1","Exception occurred while executing 'grant'",false,&seen),
  "adb-error":fake("PHONE1","",true,&seen),
 }{if grantAutoUSBSetting(ctx,run,"PHONE1"){p2Result(t,"UX-AUTO-USB-GRANT","FAIL",name);t.Fatal(name)}}
 if grantAutoUSBSetting(ctx,nil,"PHONE1")||grantAutoUSBSetting(ctx,fake("PHONE1","",false,&seen),"bad serial"){t.Fatal("guard")}
 p2Result(t,"UX-AUTO-USB-GRANT","PASS","fixed_grant_same_device_only_failure_reported")
}
