package main

import("strings";"testing";"sync/atomic";"time";"net/http";"net/http/httptest")

func TestUnifiedStandbyUSBLease(t *testing.T){
 m,id,token:=transportFixture(t)
 var opened,closed atomic.Int64
 s,e:=newRelayStandby(m,true,&relayStandbyConfig{Mode:"probe",USBSilenceMs:3000});if e!=nil{t.Fatal(e)}
 // Set deterministic clock before starting the controller.
 start:=time.Now();var elapsed atomic.Int64
 s.now=func()time.Time{return start.Add(time.Duration(elapsed.Load()))}
 s.factory=func(*Main,relayStandbyConfig)(relayReceiver,error){return countingReceiver{&opened,&closed,false},nil}
 m.usbStandby=s;s.start();defer s.close()
 if e=s.report(usbLinkPresent,1);e!=nil{t.Fatal(e)}
 if _,e=m.activateBoardTransport(id,token,m.boardBoot,"usb",strings.Repeat("1",48),0);e!=nil{t.Fatal(e)}
 svc:=&boardService{m:m,cfg:boardConfig{Bind:"192.168.1.2:28864",USBLoopback:true,DualTransport:true}}
 h:=svc.fencedUSBHandler()
 touch:=func(tok string)int{
  q:=httptest.NewRequest("GET","https://192.168.1.2:28864/board/v1/transport/state",nil)
  q.Header.Set("Authorization","Bearer "+tok);q.Header.Set("X-Hoja-Board-ID",id)
  w:=httptest.NewRecorder();h.ServeHTTP(w,q);return w.Code
 }
 if touch(token)!=200{t.Fatal("valid USB check denied")}
 elapsed.Store(int64(2*time.Second));s.poke()
 steady(t,"relay started during healthy lease",func()bool{return opened.Load()==0})
 elapsed.Store(int64(4*time.Second))
 if touch(strings.Repeat("c",64))==200{t.Fatal("bad token accepted")}
 s.poke();eventually(t,"relay after authenticated USB silence",func()bool{return opened.Load()==1&&s.status().USBSilent})
 if touch(token)!=200{t.Fatal("valid recovery check denied")}
 eventually(t,"relay stops after USB health resumes",func()bool{return closed.Load()==1&&!s.status().Receiving})
 if f,e:=m.boardTransportState(id,token);e!=nil||f.Path!="usb"||f.Epoch!=1{t.Fatal("lease modified fence",f,e)}
}
