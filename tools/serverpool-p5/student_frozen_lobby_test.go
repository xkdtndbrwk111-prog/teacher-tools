package main

import (
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
 "time"
 auth "hoja.local/game-center-student-auth-candidate"
 api "hoja.local/game-center-student-auth-candidate/phoneapi"
)
type frozenConsentFixture struct{*unifiedFixtureAuthority; bridge frozenStudentLobby; room string}
func(a *frozenConsentFixture) Start(p auth.Principal,q api.Start)(api.Attempt,error){
 if e:=a.bridge.consent(a.room,p,q,func(auth.Principal,Room)bool{return true});e!=nil{return api.Attempt{State:"denied",AttemptID:q.AttemptID,Reason:"ROOM_NOT_READY"},nil}
 return api.Attempt{State:"pending",AttemptID:q.AttemptID},nil
}
func TestStudentChargeIntentFrozenHTTPRoom(t *testing.T){
 m,_,_,_,room:=setupPreparation(t);now:=m.now().UnixMilli()
 s,_,tokens:=registeredAdmissionFixture(t,m,room,boundGame,3,25)
 a:=&frozenConsentFixture{unifiedFixtureAuthority:&unifiedFixtureAuthority{},room:room}
 lobby:=api.New(func(r *http.Request)(auth.Principal,api.Self,error){
  p,x,e:=s.Authenticate(r.Header.Get("X-Fixture-Session"));return p,api.Self{Number:x.Number,DisplayName:x.Name},e
 },a,time.Now)
 a.bridge=frozenStudentLobby{m,lobby}
 call:=func(token,op string,q map[string]any)(int,map[string]any){
  q["version"]=1;raw,_:=json.Marshal(q)
  r:=httptest.NewRequest("POST","/candidate/v1/"+op,strings.NewReader(string(raw)));r.Header.Set("Content-Type","application/json");r.Header.Set("X-Fixture-Session",token)
  w:=httptest.NewRecorder();lobby.ServeHTTP(w,r);var v map[string]any;_ = json.Unmarshal(w.Body.Bytes(),&v);return w.Code,v
 }
 code,v:=call(tokens[0],"createRoom",map[string]any{"requestId":"create","gameId":"bubble","capacity":2});if code!=200{t.Fatal("create",code,v)}
 id:=v["room"].(map[string]any)["roomId"].(string)
 mutation:=func(token,op,req string,rev int,ready bool)int{
  q:=map[string]any{"requestId":req,"roomId":id,"expectedRevision":rev};if op=="ready"{q["ready"]=ready};code,_:=call(token,op,q);return code
 }
 if mutation(tokens[1],"joinRoom","join",1,false)!=200||mutation(tokens[0],"ready","ready1",2,true)!=200||mutation(tokens[1],"ready","ready2",3,true)!=200{t.Fatal("room setup")}
 if e:=m.prepareStudentAdmission(room,4,"policy1",now+60000,true);e!=nil{t.Fatal(e)}
 if e:=a.bridge.bind(room,id);e!=nil{t.Fatal("freeze",e)}
 if mutation(tokens[1],"leaveRoom","leave",4,false)!=409||mutation(tokens[0],"ready","unready",4,false)!=409{t.Fatal("frozen room mutated")}
 begin:=func()(studentChargeIntent,bool,error){return a.bridge.begin(room,3,now+20000,now+50000,now+10000,func(Room)bool{return true})}
 start:=func(token,attempt,req string)string{
  c,v:=call(token,"requestStart",map[string]any{"requestId":req,"attemptId":attempt,"gameId":"bubble","mode":"friends","roomId":id});if c!=200{t.Fatal("requestStart",c)};return v["state"].(string)
 }
 if start(tokens[1],"a1","wrong")!="denied"{t.Fatal("foreign consent")}
 if start(tokens[0],"a1","consent1")!="pending"{t.Fatal("first consent")}
 if _,ok,e:=begin();e==nil||ok{t.Fatal("partial consent")}
 if start(tokens[1],"a2","consent2")!="pending"{t.Fatal("second consent")}
 tx,ok,e:=begin();if e!=nil||!ok||tx.TxID==""{t.Fatal("all consent",e)}
 again,ok,e:=begin();if e!=nil||ok||again!=tx{t.Fatal("duplicate dispatch",e)}
 if m.data.Rooms[room].StudentGate.Payment!=nil{t.Fatal("intent granted payment")}
 if e:=a.bridge.close(m.data.Rooms[room]);e==nil{t.Fatal("premature lobby close")}
 if e:=lobby.CloseFrozenFriends(id,"other-match");e==nil{t.Fatal("foreign match close")}
 // Test-only trusted port invocation; real bridge close requires durable ACK.
 if e:=lobby.CloseFrozenFriends(id,"match1");e!=nil{t.Fatal(e)}
 if e:=lobby.CloseFrozenFriends(id,"match1");e!=nil{t.Fatal(e)}
 if mutation(tokens[1],"ready","old",4,true)!=409{t.Fatal("closed room mutated")}
 code,v=call(tokens[0],"listRooms",map[string]any{"gameId":"bubble","scope":"class"});if code!=200||len(v["rooms"].([]any))!=0{t.Fatal("closed room still visible",v)}
 code,v=call(tokens[0],"createRoom",map[string]any{"requestId":"new-room","gameId":"bubble","capacity":2});if code!=200||v["room"].(map[string]any)["roomId"]==id{t.Fatal("new room blocked",v)}
}
