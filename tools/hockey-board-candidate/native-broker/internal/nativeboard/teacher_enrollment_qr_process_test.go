package nativeboard

import("context";"encoding/json";"net/http";"os";"path/filepath";"strings";"testing";"time")

// Real opt-in P5 process + existing logical pinned TLS link. The setup
// is obtained through the phone-local read-only authenticated setup projection
// before any binding. Direct test admin calls model the phone UI; pinned TLS
// and native orchestration are real, but USB/ADB and DPAPI are synthetic.
func TestPinnedP5TeacherQRProcess(t *testing.T){
 bin:=os.Getenv("HOJA_SYNTHETIC_P5_QR_BIN")
 if bin==""{t.Skip("opt-in QR process integration")}
 if !filepath.IsAbs(bin){t.Fatal("absolute P5 binary required")}
 p:=startUSBOnlyP5WithQR(t,bin,true);defer p.stop()
 ctx,cancel:=context.WithTimeout(context.Background(),60*time.Second);defer cancel()
 link:=&testBoardLink{server:"127.0.0.1:28866"}
 // Same authenticated local operation as the new phone UI; no temporary
 // legacy registration, revocation, or board credential.
 q,e:=http.NewRequestWithContext(ctx,"GET","http://"+p.endpoint+"/v1/board/pair/qr/setup",nil);if e!=nil{t.Fatal(e)}
 q.Header.Set("Authorization","Bearer "+p.admin)
 res,e:=(&http.Client{Timeout:3*time.Second,Transport:&http.Transport{Proxy:nil}}).Do(q);if e!=nil{t.Fatal(e)}
 var info map[string]string
 e=json.NewDecoder(res.Body).Decode(&info);res.Body.Close()
 if e!=nil||res.StatusCode!=200||len(info)!=1||!hexN(info["p5Boot"],48){t.Fatal("phone setup identity",e)}
 setup,e:=approveTeacherPhoneSetup(teacherPhoneSetup{p.logical,p.pin,"win-field-20261216a",info["p5Boot"]},qrFixture(t).ADB,true);if e!=nil{t.Fatal(e)}
 var payload string;displays:=0
 display:=func(c context.Context,raw string,deadline time.Time)bool{
  displays++;payload=raw
  if !validTeacherQRPayload(raw)||deadline.Before(time.Now())||c.Err()!=nil{t.Fatal("offer")}
  if e:=p.local(c,"/v1/board/pair/qr/open",map[string]string{"classId":setup.ClassID,"classLabel":"Windows 시험 학급","payload":raw},nil);e!=nil{t.Fatal(e)}
  // A photographed public commitment must still be rejected as proof.
  impostor,e:=newBoardLinkClient(Credential{Endpoint:p.logical,Pin:p.pin,BoardID:setup.BoardID},link);if e!=nil{t.Fatal(e)}
  defer impostor.Close()
  if _,e=impostor.requestTeacherQR(c,setup,strings.TrimPrefix(raw,teacherQRPrefix));e==nil{t.Fatal("public QR accepted as private proof")}
  return true
 }
 root,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
 profile:=filepath.Join(root,teacherProfileName);if e=os.Mkdir(profile,0700);e!=nil{t.Fatal(e)}
 var saved memoryCommit
 confirm:=func(c context.Context,b,cls string)bool{
  var pending struct{RequestID string `json:"requestId"`;BoardID string `json:"boardId"`;ClassID string `json:"classId"`;Approved bool `json:"approved"`}
  if e:=p.local(c,"/v1/board/pair/pending",map[string]string{},&pending);e!=nil||pending.BoardID!=b||pending.ClassID!=cls||pending.Approved{return false}
  return p.local(c,"/v1/board/pair/approve",map[string]string{"requestId":pending.RequestID,"boardId":b,"classId":cls},nil)==nil
 }
 seal:=func(Credential,usbOnlyProfile,string)error{return nil}
 got:=runTeacherQRNative(ctx,profile,setup,link,display,confirm,saved.commit,seal)
 if got!=teacherRegistered||displays!=1||saved.n!=1||teacherMarker(profile)!="reserved\nverified\n"{t.Fatalf("registration %s",got)}
 if runTeacherQRNative(ctx,profile,setup,link,display,confirm,saved.commit,seal)!=teacherRecovery||displays!=1||saved.n!=1{t.Fatal("reused registered profile")}
 if e=p.local(ctx,"/v1/board/pair/qr/open",map[string]string{"classId":setup.ClassID,"classLabel":"Windows 시험 학급","payload":payload},nil);e==nil{t.Fatal("offer replay")}
 // Registration must not already have activated a transport.
 restored,e:=newBoardLinkClient(saved.c,link);if e!=nil{t.Fatal(e)};defer restored.Close()
 st,e:=restored.readTransportState(ctx);if e!=nil||st.Boot!=setup.Boot||st.Fence!=(transportFence{}){t.Fatal("registration fence",e)}
 id,e:=ID();if e!=nil{t.Fatal(e)}
 active,e:=restored.activateUSB(ctx,setup.Boot,id,0);if e!=nil{t.Fatal(e)}
 if _,e=active.Current(ctx);e!=nil{t.Fatal("current after activation",e)}
 link.offline.Store(true)
 if _,e=active.Current(ctx);e==nil{t.Fatal("offline route survived")}
 link.offline.Store(false)
 if current,e:=active.Current(ctx);e!=nil||current.P5Boot!=setup.Boot{t.Fatal("same fence reconnect",e)}
 t.Log("PASS actual P5 initial read-only setup, pinned TLS preflight, QR commitment, explicit approval, one durable claim, boot verification, activation, loss/reconnect")
}
