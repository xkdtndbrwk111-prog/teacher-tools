package nativeboard

import("context";"crypto/sha256";"crypto/tls";"encoding/hex";"encoding/json";"net/http";"net/http/httptest";"os";"path/filepath";"strings";"sync";"sync/atomic";"testing";"time")

func TestTeacherEnrollmentQRProofOffer(t *testing.T){
 s:=qrFixture(t);o,payload,e:=newTeacherQRProofOffer(s);if e!=nil||!validTeacherQRPayload(payload){t.Fatal(e)}
 if strings.Contains(payload,o.proof)||payload!=teacherQRCommitment(o.proof,s){t.Fatal("proof commitment")}
 var n atomic.Int32;var wg sync.WaitGroup
 run:=func(ctx context.Context,got teacherApprovedSetup,proof string)teacherEnrollmentState{
  n.Add(1);if got!=s||teacherQRCommitment(proof,got)!=payload{t.Error("binding")};return teacherRegistered
 }
 for i:=0;i<32;i++{wg.Add(1);go func(){defer wg.Done();o.enroll(context.Background(),s,run)}()};wg.Wait()
 if n.Load()!=1||o.proof!=""{t.Fatal("replayed offer")}
 for _,mode:=range []string{"expired","cancelled","wrong-setup"}{
  o,_,e:=newTeacherQRProofOffer(s);if e!=nil{t.Fatal(e)};v:=s
  switch mode{case "expired":o.deadline=time.Now().Add(-time.Second);case "cancelled":o.cancel();case "wrong-setup":v.Boot=strings.Repeat("f",48)}
  if o.enroll(context.Background(),v,run)!=teacherSetupRequired||n.Load()!=1{t.Fatal(mode)}
 }
}
func TestTeacherEnrollmentQRProofPair(t *testing.T){
 for _,mode:=range []string{"success","no-approval","wrong-boot","lost-claim","wrong-pin","active-fence"}{t.Run(mode,func(t *testing.T){
  cert:=privateBoardTLS(t,"192.168.72.3",false);hash:=sha256.Sum256(cert.Certificate[0])
  setup:=qrFixture(t);setup.Pin=hex.EncodeToString(hash[:])
  token:=strings.Repeat("e",64);proof:=strings.Repeat("f",64)
  var requests,claims,commits atomic.Int32;var approved atomic.Bool
  srv:=httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
   switch r.URL.Path{
   case "/board/v1/pair/qr/request":
    requests.Add(1);var q map[string]string
    if json.NewDecoder(r.Body).Decode(&q)!=nil||q["proof"]!=proof||q["boardId"]!=setup.BoardID||q["classId"]!=setup.ClassID||q["p5Boot"]!=setup.Boot{http.Error(w,"bad",400);return}
    _=json.NewEncoder(w).Encode(PairRequest{strings.Repeat("1",48),strings.Repeat("2",64)})
   case "/board/v1/pair/claim":
    claims.Add(1);if !approved.Load(){http.Error(w,"denied",403);return}
    if mode=="lost-claim"{conn,_,e:=w.(http.Hijacker).Hijack();if e==nil{conn.Close()};return}
    _=json.NewEncoder(w).Encode(map[string]string{"token":token,"boardId":setup.BoardID,"classId":setup.ClassID,"classLabel":"Synthetic"})
   case "/board/v1/me":
    if commits.Load()!=1||r.Header.Get("Authorization")!="Bearer "+token{http.Error(w,"denied",403);return}
    _=json.NewEncoder(w).Encode(Identity{setup.BoardID,setup.ClassID,"Synthetic"})
   case "/board/v1/transport/state":
    boot:=setup.Boot;if mode=="wrong-boot"{boot=strings.Repeat("3",48)}
    f:=transportFence{};if mode=="active-fence"{f=transportFence{Epoch:1,Path:"usb",Boot:boot,RequestID:strings.Repeat("4",48)}}
    _=json.NewEncoder(w).Encode(transportState{Boot:boot,Fence:f})
   default:http.NotFound(w,r)
   }
  }));srv.TLS=&tls.Config{Certificates:[]tls.Certificate{cert}};srv.StartTLS();defer srv.Close()
  if mode=="wrong-pin"{setup.Pin=strings.Repeat("0",64)}
  root,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)};profile:=filepath.Join(root,teacherProfileName);if e=os.Mkdir(profile,0700);e!=nil{t.Fatal(e)}
  link:=&testBoardLink{server:srv.Listener.Addr().String()}
  confirm:=func(context.Context,string,string)bool{if mode=="no-approval"{return false};approved.Store(true);return true}
  commit:=func(c Credential,p usbOnlyProfile)error{commits.Add(1);if c.Token!=token||!p.valid(c){t.Fatal("commit")};return nil}
  seal:=func(c Credential,p usbOnlyProfile,b string)error{return nil}
  got:=teacherPairProofOnce(context.Background(),profile,setup,proof,link,confirm,commit,seal)
  want:=teacherRecovery;if mode=="success"{want=teacherRegistered}
  if got!=want{t.Fatalf("got %s expected %s",got,want)}
  marker:=teacherMarker(profile);if mode=="success"{if marker!="reserved\nverified\n"{t.Fatal("verified marker")}}else if marker!="reserved\n"{t.Fatal("recovery marker")}
  before,claimed:=requests.Load(),claims.Load()
  if teacherPairProofOnce(context.Background(),profile,setup,proof,link,confirm,commit,seal)!=teacherRecovery||requests.Load()!=before||claims.Load()!=claimed{t.Fatal("retry accepted")}
  if mode=="wrong-pin"&&before!=0||mode=="no-approval"&&claimed!=0||mode=="lost-claim"&&claimed!=1{t.Fatal("mutation count")}
 })}
}
