package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type testControlReply struct{status string;payload json.RawMessage;drop bool}
type testControlHandler func(controlRequest) testControlReply

func testControlRequestValid(q controlRequest,key []byte,now time.Time)bool{
	if q.Schema!=1||!hex48(q.HostBoot)||!hex48(q.CommandID)||!hex48(q.Nonce)||!hex48(q.ReservationID)||!validID(q.ServerID)||q.ExpiresAt<=q.IssuedAt||q.ExpiresAt-q.IssuedAt>5000{return false}
	issued:=time.UnixMilli(q.IssuedAt)
	if issued.Before(now.Add(-3*time.Second))||issued.After(now.Add(3*time.Second))||q.ExpiresAt<now.Add(-3*time.Second).UnixMilli(){return false}
	copy:=q;if signControlRequest(&copy,key)!=nil||copy.MAC!=q.MAC||copy.PayloadSHA256!=q.PayloadSHA256{return false}
	return true
}
func testBoundResponse(key []byte,q controlRequest,status string,payload json.RawMessage)[]byte{
	var v any;d:=json.NewDecoder(bytes.NewReader(payload));d.UseNumber();_ = d.Decode(&v);canonicalPayload,_:=json.Marshal(v)
	r:=controlResponse{Schema:1,ServerID:q.ServerID,HostBoot:q.HostBoot,CommandID:q.CommandID,Status:status,Payload:canonicalPayload,PayloadSHA256:controlDigest(canonicalPayload),RequestMAC:q.MAC}
	canonical,_:=json.Marshal([]any{"hoja-pool-control-response-v1",r.Schema,r.ServerID,r.HostBoot,r.CommandID,r.Status,r.PayloadSHA256,r.RequestMAC})
	m:=hmac.New(sha256.New,key);_,_=m.Write(canonical);r.MAC=hex.EncodeToString(m.Sum(nil))
	b,_:=json.Marshal(r);return b
}
func newControlFixture(t *testing.T,reply testControlHandler)(*Main,*httptest.Server,*httptest.Server,string,Config,string,*identity,[]byte){
	t.Helper()
	p2Key:=bytes.Repeat([]byte{42},32);p2,ident:=fixtureServer(t,p2Key);ident.Boot=strings.Repeat("a",48)
	controlKey:=bytes.Repeat([]byte{7},32)
	control:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		if r.Method!="POST"||r.URL.Path!=gameControlPath{http.Error(w,"bad route",404);return}
		raw,e:=io.ReadAll(io.LimitReader(r.Body,65537));if e!=nil||len(raw)>65536{http.Error(w,"bad body",400);return}
		var q controlRequest;if json.Unmarshal(raw,&q)!=nil||!testControlRequestValid(q,controlKey,time.Now()){http.Error(w,"invalid control request",403);return}
		result:=reply(q)
		if result.drop {h,ok:=w.(http.Hijacker);if !ok{http.Error(w,"hijack unavailable",500);return};conn,_,e:=h.Hijack();if e==nil{_ = conn.Close()};return}
		w.Header().Set("Content-Type","application/json")
		_,_=w.Write(testBoundResponse(controlKey,q,result.status,result.payload))
	}))
	cert:=control.TLS.Certificates[0].Certificate[0];pin:=sha256.Sum256(cert);zero:=0
	cfg:=Config{AdminToken:strings.Repeat("A",32),AllowLoopback:true,Servers:map[string]Enrollment{"s1":{Secret:base64.StdEncoding.EncodeToString(p2Key),Network:"n1",Capacity:30,Qualified:true,Games:map[string]int{"g":30,boundGame:30},ExternalUsed:&zero,ControlEndpoint:strings.TrimPrefix(control.URL,"https://"),ControlSecret:base64.StdEncoding.EncodeToString(controlKey),ControlPin:hex.EncodeToString(pin[:])}}}
	path:=t.TempDir()+"/p5-state.json";m,e:=openMain(path,cfg);if e!=nil{t.Fatal(e)}
	addr:=strings.TrimPrefix(p2.URL,"http://");if e=m.discover("s1",addr);e!=nil{t.Fatal(e)}
	t.Cleanup(p2.Close);t.Cleanup(control.Close)
	return m,p2,control,path,cfg,addr,ident,controlKey
}

func TestControlRequestMACMatchesGameHostVector(t *testing.T){
	key:=[]byte(strings.Repeat("k",32))
	q:=controlRequest{Schema:1,ServerID:"game-1",HostBoot:strings.Repeat("a",48),CommandID:strings.Repeat("b",48),Nonce:strings.Repeat("c",48),IssuedAt:1800000000000,ExpiresAt:1800000004000,Action:"status",ReservationID:strings.Repeat("d",48),Payload:json.RawMessage(`{"x":1}`)}
	if e:=signControlRequest(&q,key);e!=nil{t.Fatal(e)}
	const expected="ed8f3441bf441142bdf430835c54bb821bcd0ab7e338f6bfbb570f3a387512a1"
	if q.MAC!=expected{t.Fatalf("P5 request MAC differs from game-host protocol: %s",q.MAC)}
}
func TestBoundControlResponseRejectsTamperingAndWrongRequest(t *testing.T){
	key:=[]byte(strings.Repeat("k",32));q:=controlRequest{Schema:1,ServerID:"game-1",HostBoot:strings.Repeat("a",48),CommandID:strings.Repeat("b",48),Nonce:strings.Repeat("c",48),IssuedAt:1800000000000,ExpiresAt:1800000004000,Action:"status",ReservationID:strings.Repeat("d",48),Payload:json.RawMessage(`{"x":1}`)}
	if e:=signControlRequest(&q,key);e!=nil{t.Fatal(e)}
	raw:=testBoundResponse(key,q,"ok",json.RawMessage(`{"accepted":true}`))
	if _,e:=verifyBoundControlResponse(raw,key,q);e!=nil{t.Fatal("valid bound response rejected",e)}
	tampered:=bytes.Replace(raw,[]byte(`"accepted":true`),[]byte(`"accepted":false`),1)
	if _,e:=verifyBoundControlResponse(tampered,key,q);e==nil{t.Fatal("mutated payload accepted")}
	duplicate:=bytes.Replace(raw,[]byte(`"schema":1`),[]byte(`"schema":1,"schema":1`),1)
	if _,e:=verifyBoundControlResponse(duplicate,key,q);e==nil{t.Fatal("duplicate key accepted")}
	wrong:=q;wrong.HostBoot=strings.Repeat("e",48)
	if _,e:=verifyBoundControlResponse(raw,key,wrong);e==nil{t.Fatal("wrong boot accepted")}
	wrong=q;wrong.MAC=strings.Repeat("0",64)
	if _,e:=verifyBoundControlResponse(raw,key,wrong);e==nil{t.Fatal("wrong request binding accepted")}
}

func TestControlClientClockSkewAndTLSPin(t *testing.T){
	m,_,_,_,_,_,_,_:=newControlFixture(t,func(q controlRequest)testControlReply{return testControlReply{"ok",json.RawMessage(`{"ready":true}`),false}})
	room:=strings.Repeat("c",48)
	for _,offset:=range []int64{-2500,2500,-4000,4000}{
		fake:=time.Now().Add(time.Duration(offset)*time.Millisecond)
		m.mu.Lock();m.now=func()time.Time{return fake};s:=m.sessions["s1"];s.Seen=fake.UnixMilli();m.sessions["s1"]=s;m.mu.Unlock()
		_,e:=m.callGameControl("s1",room,"status",json.RawMessage(`{}`),"")
		want:=offset>=-3000&&offset<=3000
		if (e==nil)!=want{t.Fatalf("clock offset %d accepted=%v err=%v",offset,e==nil,e)}
	}
	m.mu.Lock();m.now=time.Now;s:=m.sessions["s1"];s.Seen=time.Now().UnixMilli();m.sessions["s1"]=s
	en:=m.cfg.Servers["s1"];en.ControlPin=strings.Repeat("0",64);m.cfg.Servers["s1"]=en;m.mu.Unlock()
	if _,e:=m.callGameControl("s1",room,"status",json.RawMessage(`{}`),"");e==nil{t.Fatal("wrong TLS certificate pin accepted")}
}

func TestGameMutationRetryReusesDurableCommandID(t *testing.T){
	seen:=map[string]json.RawMessage{};var ids []string;executions:=0;dropFirst:=true
	reply:=func(q controlRequest)testControlReply{
		ids=append(ids,q.CommandID);payload,ok:=seen[q.CommandID]
		if !ok{executions++;payload=json.RawMessage(`{"accepted":true}`);seen[q.CommandID]=payload}
		drop:=dropFirst;dropFirst=false
		return testControlReply{"ok",payload,drop}
	}
	m,_,_,path,cfg,addr,_,_:=newControlFixture(t,reply)
	room:=strings.Repeat("d",48);rid:=strings.Repeat("e",48);digest:=strings.Repeat("f",64)
	payload,_:=json.Marshal(map[string]string{"resultId":rid,"digest":digest})
	if _,e:=m.gameMutation("s1",room,"resultAck",payload);e==nil{t.Fatal("lost response was treated as success")}
	restarted,e:=openMain(path,cfg);if e!=nil{t.Fatal(e)}
	if e=restarted.discover("s1",addr);e!=nil{t.Fatal(e)}
	out,e:=restarted.gameMutation("s1",room,"resultAck",payload);if e!=nil||!parseControlAccepted(out){t.Fatal("same command was not reconciled",e)}
	if executions!=1||len(ids)!=2||ids[0]!=ids[1]{t.Fatalf("mutation duplicated or command changed: executions=%d ids=%v",executions,ids)}
	if _,e=restarted.gameMutation("s1",room,"resultAck",payload);e!=nil||len(ids)!=2{t.Fatal("completed receipt was not served from durable cache",e)}
}

func TestP5OwnsGameSetupPrepareAndInvitationFlow(t *testing.T){
	prior,gameSession:=strings.Repeat("1",48),strings.Repeat("2",48)
	var setupDigest string
	reply:=func(q controlRequest)testControlReply{
		switch q.Action{
		case "status":
			p,_:=json.Marshal(map[string]any{"hostBoot":q.HostBoot,"sessionId":prior,"reservation":nil,"phase":"waiting","round":1,"startAt":nil,"admissionOpen":true,"roster":[]any{},"connected":0})
			return testControlReply{"ok",p,false}
		case "setup":
			var v struct{SessionID string `json:"sessionId"`;ReservationID string `json:"reservationId"`}
			_ = json.Unmarshal(q.Payload,&v);setupDigest=controlDigest(q.Payload)
			p,_:=json.Marshal(map[string]string{"reservationId":v.ReservationID,"priorSessionId":v.SessionID,"setupDigest":setupDigest,"sessionId":gameSession,"hostBoot":q.HostBoot})
			return testControlReply{"ok",p,false}
		case "prepare":return testControlReply{"ok",json.RawMessage(`{"accepted":true}`),false}
		case "invitations":return testControlReply{"ok",json.RawMessage(`{"classes":[{"slot":1,"token":"entry-a"}]}`),false}
		default:return testControlReply{"rejected",json.RawMessage(`{}`),false}
		}
	}
	m,_,_,_,_,_,_,_:=newControlFixture(t,reply)
	room:=strings.Repeat("3",48)
	if e:=m.reserve(Room{ID:room,Server:"s1",Game:boundGame,Seats:2});e!=nil{t.Fatal(e)}
	body:=json.RawMessage(`{"mode":"individual","classes":[{"label":"1반","capacity":2}],"durationMs":30000,"expected":2}`)
	if _,e:=m.controlSetup(room,body);e!=nil{t.Fatal("P5 setup failed",e)}
	r:=m.data.Rooms[room];if r.Binding==nil||r.Binding.GameSessionID!=gameSession||r.Binding.SetupDigest!=setupDigest{t.Fatal("durable setup binding missing")}
	if _,e:=m.controlPrepare(room,json.RawMessage(`{"delayMs":0}`));e!=nil{t.Fatal("P5 prepare failed",e)}
	if !m.data.Rooms[room].Active{t.Fatal("prepared room not active")}
	inv,e:=m.controlInvitations(room);if e!=nil||!bytes.Contains(inv,[]byte("entry-a")){t.Fatal("invitation response missing",e)}
	if len(m.data.ControlReceipts)!=2{t.Fatalf("expected durable setup and prepare receipts, got %d",len(m.data.ControlReceipts))}
}

func TestP5RecoversOriginalResultAfterGameHostAndP5Restart(t *testing.T){
	roomID:=strings.Repeat("3",48);prior:=strings.Repeat("4",48);gameSession:=strings.Repeat("5",48);rules:=strings.Repeat("6",64)
	result:=json.RawMessage(`{"round":1,"reason":"time-limit","rows":[{"id":"p1"},{"id":"p2"}]}`)
	resultSum:=sha256.Sum256(result);gameDigest:=hex.EncodeToString(resultSum[:]);resultID:=controlResultID(gameSession)
	record,_:=json.Marshal(map[string]any{"schema":1,"resultId":resultID,"sessionId":gameSession,"gameId":boundGame,"round":1,"rulesBuild":rules,"digest":gameDigest,"result":result})
	recordJSON:=string(record);resultsCalls,ackCalls:=0,0
	reply:=func(q controlRequest)testControlReply{
		switch q.Action{
		case "results":
			resultsCalls++;var v struct{ResultID string `json:"resultId"`};_ = json.Unmarshal(q.Payload,&v)
			if v.ResultID!=resultID||q.ReservationID!=roomID{return testControlReply{"rejected",json.RawMessage(`{}`),false}}
			p,_:=json.Marshal(map[string]string{"recordJson":recordJSON,"resultId":resultID,"sessionId":gameSession,"digest":gameDigest})
			return testControlReply{"ok",p,false}
		case "resultAck":
			ackCalls++;var v struct{ResultID string `json:"resultId"`;Digest string `json:"digest"`};_ = json.Unmarshal(q.Payload,&v)
			if v.ResultID!=resultID||v.Digest!=gameDigest||q.ReservationID!=roomID{return testControlReply{"rejected",json.RawMessage(`{}`),false}}
			return testControlReply{"ok",json.RawMessage(`{"accepted":true}`),false}
		default:return testControlReply{"rejected",json.RawMessage(`{}`),false}
		}
	}
	m,_,_,path,cfg,addr,ident,_:=newControlFixture(t,reply)
	oldBoot:=ident.Boot
	if e:=m.reserve(Room{ID:roomID,Server:"s1",Game:boundGame,Seats:2});e!=nil{t.Fatal(e)}
	if e:=m.bindIntent(roomID,"s1",oldBoot,prior,rules);e!=nil{t.Fatal(e)}
	if e:=m.bindGame(roomID,"s1",oldBoot,gameSession,rules);e!=nil{t.Fatal(e)}
	if e:=m.start(roomID,bindingProof{Server:"s1",Boot:oldBoot,Session:gameSession});e!=nil{t.Fatal(e)}
	ident.Boot=strings.Repeat("b",48)
	if e:=m.discover("s1",addr);e!=nil{t.Fatal(e)}
	if !m.data.Rooms[roomID].Quarantined||m.eligibleLocked("s1"){t.Fatal("host restart did not quarantine old reservation")}
	before:=m.revision
	restarted,e:=openMain(path,cfg);if e!=nil{t.Fatal(e)}
	if restarted.revision<=before{t.Fatal("P5 restart revision regressed")}
	restarted.heartbeatOnce()
	got:=restarted.data.Rooms[roomID];stored:=restarted.data.Results[resultID]
	if !got.Complete||got.Active||got.Quarantined||!stored.Acked||got.ResultDigest!=gameDigest{t.Fatal("recovered result did not safely release quarantine")}
	var envelope struct{RecordJSON string `json:"recordJson"`};if json.Unmarshal(stored.Payload,&envelope)!=nil||envelope.RecordJSON!=recordJSON{t.Fatal("original result record text not preserved")}
	if !restarted.eligibleLocked("s1"){t.Fatal("server remained quarantined after verified ACK")}
	if len(restarted.data.Results)!=1||resultsCalls!=1||ackCalls!=1{t.Fatalf("recovery duplicated: results=%d ACKs=%d stored=%d",resultsCalls,ackCalls,len(restarted.data.Results))}
	restarted.recoverServerResults("s1")
	if resultsCalls!=1||ackCalls!=1||len(restarted.data.Results)!=1{t.Fatal("second recovery was not idempotent")}
}
