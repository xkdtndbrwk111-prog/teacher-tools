package nativeboard

import("context";"crypto/sha256";"crypto/tls";"encoding/hex";"net/http";"net/http/httptest";"os";"path/filepath";"strings";"sync/atomic";"testing";"time")

func TestTeacherEnrollmentQRNativeSetup(t *testing.T){
 fixture:=qrFixture(t);phone:=teacherPhoneSetup{fixture.Endpoint,fixture.Pin,fixture.ClassID,fixture.Boot}
 x,e:=approveTeacherPhoneSetup(phone,fixture.ADB,true);if e!=nil||x.Endpoint!=phone.Endpoint||x.Pin!=phone.Pin||x.ClassID!=phone.ClassID||x.Boot!=phone.Boot||x.ADB!=fixture.ADB||!hexN(x.BoardID,48){t.Fatal("approved setup",e)}
 y,e:=approveTeacherPhoneSetup(phone,fixture.ADB,true);if e!=nil||y.BoardID==x.BoardID{t.Fatal("board identifier reuse")}
 for _,mode:=range []string{"unapproved","wrong-pin","wrong-port","public-endpoint","bad-boot","bad-class","invalid-owner"}{
  p,a,approved:=phone,fixture.ADB,true
  switch mode{case "unapproved":approved=false;case "wrong-pin":p.Pin="123";case "wrong-port":p.Endpoint="192.168.72.3:28866";case "public-endpoint":p.Endpoint="198.51.100.4:28864";case "bad-boot":p.Boot="";case "bad-class":p.ClassID="bad class";case "invalid-owner":a.PID=0}
  if v,e:=approveTeacherPhoneSetup(p,a,approved);e==nil||v!=(teacherApprovedSetup{}){t.Fatal(mode)}
 }
}
func TestTeacherEnrollmentQRNativePreflight(t *testing.T){
 cert:=privateBoardTLS(t,"192.168.72.3",false);hash:=sha256.Sum256(cert.Certificate[0])
 var httpCalls atomic.Int32
 srv:=httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){httpCalls.Add(1);http.Error(w,"unexpected",500)}))
 srv.TLS=&tls.Config{Certificates:[]tls.Certificate{cert}};srv.StartTLS();defer srv.Close()
 for _,mode:=range []string{"user-cancel","wrong-pin","wrong-host","offline","pre-cancel","existing-profile"}{t.Run(mode,func(t *testing.T){
  s:=qrFixture(t);s.Pin=hex.EncodeToString(hash[:])
  root,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)};profile:=filepath.Join(root,teacherProfileName);if e=os.Mkdir(profile,0700);e!=nil{t.Fatal(e)}
  link:=&testBoardLink{server:srv.Listener.Addr().String()}
  ctx,cancel:=context.WithCancel(context.Background());defer cancel()
  want:=teacherSetupRequired;displays:=0
  switch mode{case "user-cancel":want=teacherCancelled;displays=1;case "wrong-pin":s.Pin=strings.Repeat("0",64);case "wrong-host":s.Endpoint="192.168.72.4:28864";case "offline":link.offline.Store(true);case "pre-cancel":cancel();want=teacherCancelled;case "existing-profile":if !reserveTeacherEnrollment(profile){t.Fatal("reserve")};want=teacherRecovery}
  seen:=0;display:=func(c context.Context,raw string,deadline time.Time)bool{seen++;if !validTeacherQRPayload(raw)||deadline.Before(time.Now())||c.Err()!=nil{t.Fatal("offer")};return false}
  got:=runTeacherQRNative(ctx,profile,s,link,display,func(context.Context,string,string)bool{t.Fatal("approval called");return false},func(Credential,usbOnlyProfile)error{t.Fatal("commit called");return nil},func(Credential,usbOnlyProfile,string)error{t.Fatal("seal called");return nil})
  if got!=want||seen!=displays||httpCalls.Load()!=0{t.Fatalf("%s got %s, displays %d, HTTP %d",mode,got,seen,httpCalls.Load())}
  if mode!="existing-profile"&&teacherMarker(profile)!=""{t.Fatal("preflight/cancel reserved profile")}
 })}
}
