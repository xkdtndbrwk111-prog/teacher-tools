package nativeboard

import("context";"os";"path/filepath";"strings";"testing";"time")

// Real opt-in P5 process + existing logical pinned TLS link. The setup
// is synthetic: obtain the boot through an independently authenticated
// legacy test-only binding, then revoke it. No product setup provider,
// physical USB/ADB or phone UI is exercised.
func TestPinnedP5TeacherQRProcess(t *testing.T){
 bin:=os.Getenv("HOJA_SYNTHETIC_P5_QR_BIN")
 if bin==""{t.Skip("opt-in QR process integration")}
 if !filepath.IsAbs(bin){t.Fatal("absolute P5 binary required")}
 p:=startUSBOnlyP5WithQR(t,bin,true);defer p.stop()
 ctx,cancel:=context.WithTimeout(context.Background(),60*time.Second);defer cancel()
 link:=&testBoardLink{server:"127.0.0.1:28866"}
 legacyID:=strings.Repeat("a",48);board:=strings.Repeat("b",48)
 var code struct{Code string `json:"code"`}
 if e:=p.local(ctx,"/v1/board/pair/open",map[string]string{"classId":"fixture-setup","classLabel":"Synthetic"},&code);e!=nil{t.Fatal(e)}
 prior,_:=newBoardLinkClient(Credential{Endpoint:p.logical,Pin:p.pin,BoardID:legacyID},link)
 req,e:=prior.RequestPair(ctx,code.Code);if e!=nil{t.Fatal(e)}
 if e=p.local(ctx,"/v1/board/pair/approve",map[string]string{"requestId":req.RequestID,"boardId":legacyID,"classId":"fixture-setup"},nil);e!=nil{t.Fatal(e)}
 initial,e:=prior.ClaimPair(ctx,req);prior.Close();if e!=nil{t.Fatal(e)}
 verifier,_:=newBoardLinkClient(initial,link);state,e:=verifier.readTransportState(ctx);verifier.Close();if e!=nil{t.Fatal(e)}
 if e=p.local(ctx,"/v1/board/revoke",map[string]string{"boardId":legacyID},nil);e!=nil{t.Fatal(e)}
 setup:=qrFixture(t);setup.Endpoint=p.logical;setup.Pin=p.pin;setup.BoardID=board;setup.Boot=state.Boot
 offer,payload,e:=newTeacherQRProofOffer(setup);if e!=nil{t.Fatal(e)}
 if e=p.local(ctx,"/v1/board/pair/qr/open",map[string]string{"classId":setup.ClassID,"classLabel":"Synthetic","payload":payload},nil);e!=nil{t.Fatal(e)}
 // Photographed QR alone cannot satisfy commitment. Do not claim anything.
 impostor,_:=newBoardLinkClient(Credential{Endpoint:p.logical,Pin:p.pin,BoardID:board},link)
 if _,e=impostor.requestTeacherQR(ctx,setup,strings.TrimPrefix(payload,teacherQRPrefix));e==nil{t.Fatal("public QR accepted as private proof")};impostor.Close()
 root,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
 profile:=filepath.Join(root,teacherProfileName);if e=os.Mkdir(profile,0700);e!=nil{t.Fatal(e)}
 var saved memoryCommit
 confirm:=func(c context.Context,b,cls string)bool{
  var pending struct{RequestID string `json:"requestId"`;BoardID string `json:"boardId"`;ClassID string `json:"classId"`;Approved bool `json:"approved"`}
  if e:=p.local(c,"/v1/board/pair/pending",map[string]string{},&pending);e!=nil||pending.BoardID!=b||pending.ClassID!=cls||pending.Approved{return false}
  return p.local(c,"/v1/board/pair/approve",map[string]string{"requestId":pending.RequestID,"boardId":b,"classId":cls},nil)==nil
 }
 seal:=func(Credential,usbOnlyProfile,string)error{return nil}
 got:=offer.enroll(ctx,setup,func(c context.Context,s teacherApprovedSetup,proof string)teacherEnrollmentState{
  return teacherPairProofOnce(c,profile,s,proof,link,confirm,saved.commit,seal)
 })
 if got!=teacherRegistered||saved.n!=1||teacherMarker(profile)!="reserved\nverified\n"{t.Fatalf("registration %s",got)}
 for i:=0;i<2;i++{
  if offer.enroll(ctx,setup,func(context.Context,teacherApprovedSetup,string)teacherEnrollmentState{t.Fatal("offer reused");return teacherRecovery})!=teacherSetupRequired{t.Fatal("offer accepted twice")}
 }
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
 t.Log("PASS actual P5 QR commitment, explicit approval, one durable claim, boot verification, activation, loss/reconnect")
}
