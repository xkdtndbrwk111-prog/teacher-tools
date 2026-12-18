package nativeboard

import("context";"crypto/sha256";"crypto/tls";"encoding/hex";"encoding/json";"errors";"net/http";"net/http/httptest";"strings";"testing")

func TestAutomaticCoordinatorNoIdleRelayAndSingleLoss(t *testing.T){
 ctx:=context.Background();cred:=Credential{"192.168.1.2:28864",strings.Repeat("a",64),strings.Repeat("b",48),strings.Repeat("c",64),"class-a","Synthetic"}
 boot,session,room:=strings.Repeat("d",48),strings.Repeat("e",48),strings.Repeat("f",48)
 usb:=&Client{credential:cred,transport:&http.Transport{}}
 fence:=transportFence{1,"usb",boot,strings.Repeat("1",48)}
 j:=&memoryJournal{};m,e:=newManager(&fencedUSBTransport{client:usb,fence:fence},j);if e!=nil{t.Fatal(e)}
 health:=usbHealth{kind:usbAvailable,client:usb,state:transportState{Boot:boot,Fence:fence}}
 factoryCalls,requests,activations:=0,0,0
 link:=&fixtureExchange{};c,e:=newMinimalClient(cred,boot,session,[]byte(strings.Repeat("k",32)),link);if e!=nil{t.Fatal(e)}
 link.fn=func(w []byte)([]byte,error){
  requests++;raw,e:=minimalOpen(c.send,c.aad(),w);if e!=nil{return nil,e};var q minimalRequest;if e=json.Unmarshal(raw,&q);e!=nil{return nil,e}
  v:=minimalReply{ID:q.ID,Status:"ok"}
  switch q.Kind{
  case "ready":v.Fence=&fence
  case "activate":activations++;v.Fence=&transportFence{2,"supabase",boot,q.ID}
  case "state":v.State=&minimalState{Boot:boot,Epoch:2,Revision:8,Room:room,Phase:"started",Pending:[]string{}}
  default:return nil,errors.New("unexpected mutation")
  }
  b,_:=json.Marshal(v);return minimalSeal(c.recv,c.aad(),b)
 }
 a,e:=newAutomaticCoordinator(m,func(context.Context)usbHealth{return health},func(context.Context)(*minimalClient,error){factoryCalls++;return c,nil});if e!=nil{t.Fatal(e)}
 for i:=0;i<5;i++{v,e:=a.step(ctx);if e!=nil||v.Mode!="usb"{t.Fatal(v,e)}}
 if requests!=0||factoryCalls!=0{t.Fatal("idle relay traffic")}
 health=usbHealth{kind:usbUnavailable}
 // F2: first loss observation blocks without any relay traffic.
 if v,e:=a.step(ctx);e!=nil||v.Mode!="checking"||requests!=0||factoryCalls!=0{t.Fatal("unconfirmed loss",v,e)}
 if _,e=m.Refresh(ctx);e==nil{t.Fatal("unconfirmed loss allowed reads")}
 v,e:=a.step(ctx);if e!=nil||v.Mode!="supabase"||v.Minimal==nil||v.Minimal.State.Room!=room{t.Fatal(v,e)}
 if factoryCalls!=1||activations!=1||requests!=3{t.Fatal("unexpected exchanges",factoryCalls,activations,requests)}
 for i:=0;i<5;i++{if _,e=a.step(ctx);e!=nil{t.Fatal(e)}}
 if requests!=3||factoryCalls!=1{t.Fatal("cloud polling or replay")}
 if _,e=m.Refresh(ctx);e==nil{t.Fatal("legacy path not locked")}
 health=usbHealth{kind:usbUnverified}
 if v,e=a.step(ctx);e==nil||v.Mode!="hold"{t.Fatal(v,e)}
 if _,e=m.Refresh(ctx);e==nil{t.Fatal("trust error allowed controls")}
}
func TestAutomaticCoordinatorUnverifiedNeverFallsBack(t *testing.T){
 cred:=Credential{"192.168.1.2:28864",strings.Repeat("a",64),strings.Repeat("b",48),strings.Repeat("c",64),"class-a","Synthetic"}
 boot:=strings.Repeat("d",48)
 m,e:=newManager(&fencedUSBTransport{client:&Client{credential:cred,transport:&http.Transport{}},fence:transportFence{1,"usb",boot,strings.Repeat("1",48)}},&memoryJournal{});if e!=nil{t.Fatal(e)}
 a,e:=newAutomaticCoordinator(m,func(context.Context)usbHealth{return usbHealth{}},func(context.Context)(*minimalClient,error){t.Fatal("trust failure opened cloud");return nil,errAutoHold});if e!=nil{t.Fatal(e)}
 if v,e:=a.step(context.Background());e==nil||v.Mode!="hold"{t.Fatal(v,e)}
}

func TestAutomaticCoordinatorDebouncesAuthenticatedReturn(t *testing.T){
 ctx:=context.Background();ip:="192.168.72.3";cert:=privateBoardTLS(t,ip,false);sum:=sha256.Sum256(cert.Certificate[0])
 cred:=Credential{ip+":28864",hex.EncodeToString(sum[:]),strings.Repeat("a",48),strings.Repeat("b",64),"class-a","Synthetic"}
 boot,session:=strings.Repeat("c",48),strings.Repeat("d",48)
 fence:=transportFence{1,"usb",boot,strings.Repeat("1",48)};activations:=0
 srv:=httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.Header.Get("Authorization")!="Bearer "+cred.Token||r.Header.Get("X-Hoja-Board-ID")!=cred.BoardID{http.Error(w,"denied",403);return}
  write:=func(v any){_ = json.NewEncoder(w).Encode(v)}
  switch r.URL.Path{
  case "/board/v1/me":write(Identity{cred.BoardID,cred.ClassID,cred.ClassLabel})
  case "/board/v1/transport/state":write(transportState{Boot:boot,Fence:fence})
  case "/board/v1/transport/activate":
   var q struct{Boot string `json:"p5Boot"`;RequestID string `json:"requestId"`;Expected uint64 `json:"expectedEpoch"`}
   if json.NewDecoder(r.Body).Decode(&q)!=nil||q.Boot!=boot||q.Expected!=fence.Epoch{http.Error(w,"stale",409);return}
   activations++;fence=transportFence{q.Expected+1,"usb",boot,q.RequestID};write(fence)
  case "/board/v1/current":write(map[string]any{"kind":"board-current-v1","p5Boot":boot,"revision":1,"expectedRevision":8,"controlReady":true,"room":nil,"rooms":[]any{},"pending":[]any{}})
  default:http.Error(w,"unexpected mutation",400)
  }
 }));srv.TLS=&tls.Config{Certificates:[]tls.Certificate{cert}};srv.StartTLS();defer srv.Close()
 usb,e:=newBoardLinkClient(cred,&testBoardLink{server:srv.Listener.Addr().String()});if e!=nil{t.Fatal(e)};defer usb.Close()
 m,e:=newManager(&fencedUSBTransport{client:usb,fence:fence},&memoryJournal{});if e!=nil{t.Fatal(e)}
 link:=&fixtureExchange{};cloud,e:=newMinimalClient(cred,boot,session,[]byte(strings.Repeat("k",32)),link);if e!=nil{t.Fatal(e)}
 requests:=0
 link.fn=func(w []byte)([]byte,error){
  requests++;raw,e:=minimalOpen(cloud.send,cloud.aad(),w);if e!=nil{return nil,e};var q minimalRequest;if e=json.Unmarshal(raw,&q);e!=nil{return nil,e}
  v:=minimalReply{ID:q.ID,Status:"ok"}
  switch q.Kind{
  case "ready":f:=fence;v.Fence=&f
  case "activate":fence=transportFence{2,"supabase",boot,q.ID};f:=fence;v.Fence=&f
  case "state":v.State=&minimalState{Boot:boot,Epoch:2,Revision:8,Phase:"idle",Pending:[]string{}}
  default:return nil,errors.New("unexpected mutation")
  };b,_:=json.Marshal(v);return minimalSeal(cloud.recv,cloud.aad(),b)
 }
 health:=usbHealth{kind:usbUnavailable};a,e:=newAutomaticCoordinator(m,func(context.Context)usbHealth{return health},func(context.Context)(*minimalClient,error){return cloud,nil});if e!=nil{t.Fatal(e)}
 if v,e:=a.step(ctx);e!=nil||v.Mode!="checking"{t.Fatal(v,e)}
 if v,e:=a.step(ctx);e!=nil||v.Mode!="supabase"{t.Fatal(v,e)}
 health=usbHealth{kind:usbAvailable,client:usb,state:transportState{Boot:boot,Fence:fence}}
 if v,e:=a.step(ctx);e!=nil||v.Mode!="supabase"||activations!=0{t.Fatal("first observation switched",v,e)}
 health=usbHealth{kind:usbUnavailable}
 if v,e:=a.step(ctx);e!=nil||v.Mode!="supabase"{t.Fatal(v,e)}
 health=usbHealth{kind:usbAvailable,client:usb,state:transportState{Boot:boot,Fence:fence}}
 if v,e:=a.step(ctx);e!=nil||v.Mode!="supabase"||activations!=0{t.Fatal("flap counted as stable",v,e)}
 if v,e:=a.step(ctx);e!=nil||v.Mode!="usb"||activations!=1{t.Fatal("stable return failed",v,e)}
 if requests!=3||fence.Epoch!=3{t.Fatal("unexpected relay traffic or epoch",requests,fence)}
}
