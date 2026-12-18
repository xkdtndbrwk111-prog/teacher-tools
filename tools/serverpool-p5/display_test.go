package main
import("strings";"testing";"time";"net/http/httptest";"crypto/tls")
func TestDisplayScopeAndStale(t *testing.T){
 m,_,_:=fixtureMain(t);r:=Room{ID:strings.Repeat("a",48),Server:"s1",ServerBoot:strings.Repeat("b",48),ServerEpoch:strings.Repeat("c",64),Game:boundGame,Seats:2,Binding:&GameBinding{PriorSessionID:strings.Repeat("d",48),SetupDigest:strings.Repeat("e",64),GameSessionID:strings.Repeat("f",48)}}
 m.data.Rooms[r.ID]=r;m.sessions["s1"]=Session{ID:"s1",Boot:r.ServerBoot,Epoch:r.ServerEpoch,Endpoint:"192.168.1.2:28862",Seen:m.now().UnixMilli()}
 d,e:=newDisplay(m,displayConfig{Bind:"192.168.1.1:28863",ReadToken:strings.Repeat("9",48),Cert:"cert",Key:"key",Sources:map[string]string{"s1":"192.168.1.2:28862"}});if e!=nil{t.Fatal(e)}
 ms:=20000;g:=gameDisplay{Schema:1,ReservationID:r.ID,SessionID:r.Binding.GameSessionID,HostBoot:r.ServerBoot,Phase:"playing",Round:1,RemainingMS:&ms,Classes:[]displayClass{{Slot:1,Capacity:2,Joined:2,Connected:2,Alive:2,Score:3,Students:[]displayStudent{{Number:3,Status:"alive",Score:1,Connected:true},{Number:7,Status:"alive",Score:2,Connected:true}}}}}
 if !validGameDisplay(g,r){t.Fatal("fixture invalid")};g.Classes[0].Students[1].Number=3;if validGameDisplay(g,r){t.Fatal("duplicate number accepted")};g.Classes[0].Students[1].Number=7;g.Classes[0].Students[1].Score=4;if validGameDisplay(g,r){t.Fatal("incorrect score accepted")};g.Classes[0].Students[1].Score=2;d.cache["s1"]=displayCache{g,r.ServerEpoch,time.Now()}
 if p:=d.projection()[0];p.Status!="live"||p.Classes[0].Score!=3{t.Fatal("not live")}
 d.cache["s1"]=displayCache{g,r.ServerEpoch,time.Now().Add(-5*time.Second)}
 if p:=d.projection()[0];p.Status!="unavailable"||len(p.Classes)!=0||p.RemainingMS!=nil{t.Fatal("stale score")}
 d.cache["s1"]=displayCache{g,r.ServerEpoch,time.Now()};s:=m.sessions["s1"];s.Epoch=strings.Repeat("8",64);m.sessions["s1"]=s;if d.projection()[0].Status!="unavailable"{t.Fatal("wrong epoch")}
 req:=func(method,path,token string,secure bool)int{r:=httptest.NewRequest(method,"http://"+d.cfg.Bind+path,nil);if secure{r.TLS=&tls.ConnectionState{}};r.Header.Set("Authorization","Bearer "+token);w:=httptest.NewRecorder();d.handler().ServeHTTP(w,r);return w.Code}
 if req("GET","/display/v1/events",m.cfg.AdminToken,true)!=403||req("GET","/display/v1/events",d.cfg.ReadToken,false)!=403||req("POST","/v1/reserve",d.cfg.ReadToken,true)!=404||req("GET","/v1/snapshot",d.cfg.ReadToken,true)!=404||req("GET","/display/v1/events?hz=10",d.cfg.ReadToken,true)!=400{t.Fatal("route or credential isolation")}
}
