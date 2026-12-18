package main

import (
 "bytes"
 "crypto/sha256"
 "crypto/tls"
 "encoding/hex"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "net/http/httptest"
 "strings"
 "testing"
)

// Synthetic only: no real students, results, keys, devices or cloud.
func reviewGateCaps(q controlRequest)testControlReply{
 if q.Action=="capabilities"{return testControlReply{"ok",json.RawMessage(`{"schema":1,"games":["puzzle-bubble"],"modes":{"individual":true},"maxSeats":30,"maxClasses":2,"maxRounds":1,"formats":["single"],"linkedRoster":true}`),false}}
 return testControlReply{"rejected",json.RawMessage(`{}`),false}
}
func reviewGatePair(t *testing.T,m *Main,id,class,label string)string{
 t.Helper()
 code,e:=m.startBoardPairing(class,label);if e!=nil{t.Fatal(e)}
 rid,claim,e:=m.requestBoardPairing(code,id);if e!=nil{t.Fatal(e)}
 if e=m.approveBoardPairing(rid,id,class);e!=nil{t.Fatal(e)}
 token,_,e:=m.claimBoardPairing(rid,claim);if e!=nil{t.Fatal(e)}
 return token
}
// Completed bubble room with an acknowledged, verifiable result and a frozen roster.
func reviewGateBubbleRoom(board,class,label string,seed int,opened uint64)(Room,Result){
 id,session,prior,rules:=fmt.Sprintf("%048x",0xa000+seed),fmt.Sprintf("%048x",0xb000+seed),fmt.Sprintf("%048x",0xc000+seed),fmt.Sprintf("%064x",0xd000+seed)
 rid:=session+"-1"
 raw:=json.RawMessage(`{"round":1,"mode":"individual","reason":"time-limit","winner":null,"rows":[{"id":"p1","classId":"A","number":1,"status":"alive","score":3},{"id":"p2","classId":"A","number":2,"status":"alive","score":5}]}`)
 sum:=sha256.Sum256(raw);gd:=hex.EncodeToString(sum[:])
 record,_:=json.Marshal(map[string]any{"schema":1,"resultId":rid,"sessionId":session,"gameId":boundGame,"round":1,"rulesBuild":rules,"digest":gd,"result":raw})
 payload,_:=json.Marshal(map[string]any{"schema":1,"reservationId":id,"recordJson":string(record)})
 h:=sha256.Sum256(payload)
 r:=Room{ID:id,Server:"s1",ServerBoot:"boot",ServerEpoch:rules,Game:boundGame,Seats:2,Complete:true,ResultID:rid,ResultDigest:gd,Binding:&GameBinding{PriorSessionID:prior,SetupDigest:rules,GameSessionID:session},BoardRoom:&BoardRoom{HostBoardID:board,Scope:"private",Mode:"individual",DurationMS:30000,OpenedRevision:opened,Classes:[]BoardRoomClass{{ClassID:class,BoardID:board,ClassLabel:label,Seats:2,Ready:true}},Roster:&boardRosterSnapshot{class,[]boardRosterSeat{{1,"가상가"},{2,"가상나"}}}}}
 return r,Result{ID:rid,Room:id,GameDigest:gd,Digest:hex.EncodeToString(h[:]),Payload:payload,Acked:true}
}
func reviewGateInject(t *testing.T,m *Main,rows ...any){
 t.Helper()
 for _,x:=range rows{switch v:=x.(type){case Room:m.data.Rooms[v.ID]=v;case Result:m.data.Results[v.ID]=v;default:t.Fatal("bad fixture row")}}
 if e:=m.persist(m.data);e!=nil{t.Fatal(e)}
}
func reviewGateClient(t *testing.T,m *Main,board,token string)func(method,path string,body any)(int,[]byte){
 s:=&boardService{m:m,cfg:boardConfig{Bind:"192.168.1.2:28864"},clients:make(chan struct{},16)}
 return func(method,path string,body any)(int,[]byte){
  t.Helper()
  var rd io.Reader
  if body!=nil{raw,e:=json.Marshal(body);if e!=nil{t.Fatal(e)};rd=bytes.NewReader(raw)}
  q:=httptest.NewRequest(method,"https://192.168.1.2:28864"+path,rd);q.TLS=&tls.ConnectionState{}
  if body!=nil{q.Header.Set("Content-Type","application/json")}
  q.Header.Set("Authorization","Bearer "+token);q.Header.Set("X-Hoja-Board-ID",board);q.Header.Set("X-Hoja-P5-Boot",m.boardBoot)
  w:=httptest.NewRecorder();s.handler().ServeHTTP(w,q);return w.Code,w.Body.Bytes()
 }
}
func reviewGateCurrentRoom(t *testing.T,call func(string,string,any)(int,[]byte))map[string]any{
 t.Helper()
 code,raw:=call("GET","/board/v1/current",nil);if code!=200{t.Fatal("current",code,string(raw))}
 var v map[string]any;if e:=json.Unmarshal(raw,&v);e!=nil{t.Fatal(e)}
 room,_:=v["room"].(map[string]any);return room
}
// Exactly the existing broker flow: current -> result/review -> result/confirm.
func reviewGateBrokerConfirm(t *testing.T,call func(string,string,any)(int,[]byte),boot,wantRoom string){
 t.Helper()
 room:=reviewGateCurrentRoom(t,call)
 if room==nil||room["roomId"]!=wantRoom||room["phase"]!="results"||room["reviewAvailable"]!=true||room["resultReviewed"]==true{t.Fatal("projection",room)}
 code,raw:=call("POST","/board/v1/result/review",map[string]string{"roomId":wantRoom});if code!=200{t.Fatal("review",code,string(raw))}
 var review map[string]any;if e:=json.Unmarshal(raw,&review);e!=nil||review["reviewed"]!=false||review["deletionAuthorized"]!=false{t.Fatal("review body",string(raw))}
 code,raw=call("POST","/board/v1/result/confirm",map[string]string{"roomId":wantRoom,"resultId":room["resultId"].(string),"reviewDigest":review["reviewDigest"].(string),"p5Boot":boot})
 if code!=200{t.Fatal("confirm",code,string(raw))}
 var done map[string]any;if e:=json.Unmarshal(raw,&done);e!=nil||done["reviewed"]!=true||done["deletionAuthorized"]!=false{t.Fatal("confirm body",string(raw))}
}
func reviewGateNoSideEffect(t *testing.T,m *Main,board,token string,q boardOpen,rooms,receipts int){
 t.Helper()
 if len(m.data.Rooms)!=rooms||len(m.data.BoardReceipts)!=receipts||m.data.BoardAbandoned[board+":"+q.CommandID]{t.Fatal("refused open had a side effect")}
 v,e:=m.boardReceiptState(board,token,q.CommandID);if e!=nil||v["state"]!="missing"{t.Fatal("refused command not recoverable",v,e)}
}

// (a)(b)(g) Direct API bypass is refused with the stable error before any side
// effect, for plain and linked-roster opens; after confirmation the very same
// command succeeds, and a refused command can instead be retired via abandon.
func TestBoardOpenRequiresResultReview(t *testing.T){
 m,_,_,_,_,_,_,_:=newControlFixture(t,reviewGateCaps)
 board:=strings.Repeat("a",48);token:=reviewGatePair(t,m,board,"class-a","가상학급")
 old,res:=reviewGateBubbleRoom(board,"class-a","가상학급",1,0);reviewGateInject(t,m,old,res)
 call:=reviewGateClient(t,m,board,token)
 q:=boardOpen{strings.Repeat("c",48),m.revision,boundGame,"individual","private",2,30000,nil}
 linked:=boardOpen{strings.Repeat("d",48),m.revision,boundGame,"individual","private",2,30000,&boardRosterSnapshot{"class-a",[]boardRosterSeat{{1,"가상가"},{2,"가상나"}}}}
 rooms,receipts:=len(m.data.Rooms),len(m.data.BoardReceipts)
 for _,x:=range []boardOpen{q,linked}{
  code,raw:=call("POST","/board/v1/rooms/open",x)
  if code!=409||strings.TrimSpace(string(raw))!="result review required"{t.Fatal("UI bypass open",code,string(raw))}
  if _,e:=m.openPrivateBoardRoom(board,token,x);!errors.Is(e,errBoardResultReviewRequired){t.Fatal("method open",e)}
  reviewGateNoSideEffect(t,m,board,token,x,rooms,receipts)
 }
 // Other failures keep the generic text; the new text is distinct.
 if code,raw:=call("POST","/board/v1/rooms/open",boardOpen{strings.Repeat("c",48),m.revision,boundGame,"individual","private",2,30000,&boardRosterSnapshot{"other",[]boardRosterSeat{{1,"가"},{2,"나"}}}});code!=409||strings.TrimSpace(string(raw))!="room unavailable or conflict"{t.Fatal("roster mismatch text",code,string(raw))}
 // (g) Recovery path 1: retire a refused command explicitly.
 if e:=m.abandonMissingBoardCommand(board,token,m.boardBoot,linked.CommandID);e!=nil{t.Fatal(e)}
 if v,e:=m.boardReceiptState(board,token,linked.CommandID);e!=nil||v["state"]!="abandoned"{t.Fatal("abandon",v,e)}
 if e:=m.revokeBoard(board);e==nil{t.Fatal("revoked with unreviewed result")}
 reviewGateBrokerConfirm(t,call,m.boardBoot,old.ID)
 // (b)(g) Recovery path 2: the same refused command now commits once.
 out,e:=m.openPrivateBoardRoom(board,token,q);if e!=nil{t.Fatal(e)}
 again,e:=m.openPrivateBoardRoom(board,token,q);if e!=nil||again["roomId"]!=out["roomId"]{t.Fatal("receipt replay",e)}
 if len(m.data.Rooms)!=rooms+1||len(m.data.BoardReceipts)!=receipts+1{t.Fatal("room count")}
 if v,e:=m.boardReceiptState(board,token,q.CommandID);e!=nil||v["state"]!="committed"||v["roomId"]!=out["roomId"]{t.Fatal("committed",v,e)}
 linked.ExpectedRevision=m.revision;if _,e=m.openPrivateBoardRoom(board,token,linked);e==nil||errors.Is(e,errBoardResultReviewRequired){t.Fatal("retired command reopened",e)}
 // The reviewed result, its room and roster are untouched.
 if !bytes.Equal(m.data.Results[res.ID].Payload,res.Payload)||m.data.Rooms[old.ID].BoardRoom.Roster==nil||!m.data.Rooms[old.ID].Complete{t.Fatal("evidence changed")}
}

// (c) A board stuck behind newer rooms by an earlier version: current projects
// the oldest unreviewed result first; the unchanged broker flow settles them;
// then revoke and same-ID re-pair are allowed. Nothing is deleted.
func TestBoardCurrentProjectsOldestUnreviewedResult(t *testing.T){
 m,_,_,_,_,_,_,_:=newControlFixture(t,reviewGateCaps)
 board,class,label:=strings.Repeat("a",48),"class-a","가상학급";token:=reviewGatePair(t,m,board,class,label)
 legacy,lres:=reviewGateBubbleRoom(board,class,label,3,0)
 older,ores:=reviewGateBubbleRoom(board,class,label,1,1)
 newer,nres:=reviewGateBubbleRoom(board,class,label,2,2)
 reviewGateInject(t,m,legacy,lres,older,ores,newer,nres)
 v,e:=m.boardReviewResult(board,token,newer.ID);if e!=nil{t.Fatal(e)}
 if e=m.confirmBoardResultReview(board,token,m.boardBoot,newer.ID,newer.ResultID,v["reviewDigest"].(string));e!=nil{t.Fatal(e)}
 if got:=unreviewedBoardRooms(m.data,m.data.Boards[board]);len(got)!=2||got[0].ID!=legacy.ID||got[1].ID!=older.ID{t.Fatal("order",got)}
 call:=reviewGateClient(t,m,board,token)
 if e=m.revokeBoard(board);e==nil||boardPairingSafe(m.data,board,class,label){t.Fatal("stuck board settled early")}
 if code,raw:=call("POST","/board/v1/rooms/open",boardOpen{strings.Repeat("c",48),m.revision,boundGame,"individual","private",2,30000,nil});code!=409||strings.TrimSpace(string(raw))!="result review required"{t.Fatal("stuck open",code,string(raw))}
 code,_:=m.startBoardPairing(class,label);rid,_,e:=m.requestBoardPairing(code,board);if e!=nil{t.Fatal(e)}
 if e=m.approveBoardPairing(rid,board,class);e==nil{t.Fatal("re-pair approved while unreviewed")}
 reviewGateBrokerConfirm(t,call,m.boardBoot,legacy.ID)
 reviewGateBrokerConfirm(t,call,m.boardBoot,older.ID)
 room:=reviewGateCurrentRoom(t,call)
 if room==nil||room["roomId"]!=newer.ID||room["resultReviewed"]!=true{t.Fatal("normal projection",room)}
 if !boardSettledForDisconnect(m.data,board)||!boardPairingSafe(m.data,board,class,label)||m.retentionAudit().UnreviewedCompleted!=0||m.retentionAudit().DeletionAuthorized{t.Fatal("not settled")}
 fresh:=reviewGatePair(t,m,board,class,label)
 if _,e=m.authenticateBoard(board,token);e==nil{t.Fatal("old credential survived re-pair")}
 if _,e=m.authenticateBoard(board,fresh);e!=nil{t.Fatal(e)}
 if e=m.revokeBoard(board);e!=nil{t.Fatal(e)}
 for _,x:=range []Result{lres,ores,nres}{if !bytes.Equal(m.data.Results[x.ID].Payload,x.Payload)||!m.data.Rooms[x.Room].Complete{t.Fatal("evidence changed")}}
 if len(m.data.BoardResultReviews)!=3{t.Fatal("receipts lost")}
}

// (d) Another board/class's unreviewed result never blocks this board.
func TestBoardReviewGateIsolatedPerBoard(t *testing.T){
 m,_,_,_,_,_,_,_:=newControlFixture(t,reviewGateCaps)
 a,b:=strings.Repeat("a",48),strings.Repeat("b",48)
 ta,tb:=reviewGatePair(t,m,a,"class-a","가상A"),reviewGatePair(t,m,b,"class-b","가상B")
 other,ores:=reviewGateBubbleRoom(b,"class-b","가상B",5,0);reviewGateInject(t,m,other,ores)
 if room:=reviewGateCurrentRoom(t,reviewGateClient(t,m,a,ta));room!=nil{t.Fatal("foreign result projected",room)}
 if _,e:=m.openPrivateBoardRoom(b,tb,boardOpen{strings.Repeat("e",48),m.revision,boundGame,"individual","private",2,30000,nil});!errors.Is(e,errBoardResultReviewRequired){t.Fatal("owner not gated",e)}
 out,e:=m.openPrivateBoardRoom(a,ta,boardOpen{strings.Repeat("c",48),m.revision,boundGame,"individual","private",2,30000,nil});if e!=nil{t.Fatal("blocked by other board",e)}
 if room:=reviewGateCurrentRoom(t,reviewGateClient(t,m,a,ta));room==nil||room["roomId"]!=out["roomId"]{t.Fatal("own room",room)}
 if _,e=m.boardReviewResult(a,ta,other.ID);e==nil{t.Fatal("cross-class review")}
}

// (e) Missing receipts keep blocking and saved receipts keep allowing across
// P5 restarts (new board boot); a confirm with the previous boot is refused.
func TestBoardReviewGateSurvivesRestart(t *testing.T){
 m,_,_,path,cfg,addr,_,_:=newControlFixture(t,reviewGateCaps)
 board:=strings.Repeat("a",48);token:=reviewGatePair(t,m,board,"class-a","가상학급")
 old,res:=reviewGateBubbleRoom(board,"class-a","가상학급",1,0);reviewGateInject(t,m,old,res)
 q:=boardOpen{strings.Repeat("c",48),m.revision,boundGame,"individual","private",2,30000,nil}
 if _,e:=m.openPrivateBoardRoom(board,token,q);!errors.Is(e,errBoardResultReviewRequired){t.Fatal(e)}
 staleBoot:=m.boardBoot
 n,e:=openMain(path,cfg);if e!=nil{t.Fatal(e)};if e=n.discover("s1",addr);e!=nil{t.Fatal(e)}
 if n.boardBoot==staleBoot{t.Fatal("boot unchanged")}
 q.ExpectedRevision=n.revision;if _,e=n.openPrivateBoardRoom(board,token,q);!errors.Is(e,errBoardResultReviewRequired){t.Fatal("restart lost gate",e)}
 v,e:=n.boardReviewResult(board,token,old.ID);if e!=nil{t.Fatal(e)}
 if e=n.confirmBoardResultReview(board,token,staleBoot,old.ID,old.ResultID,v["reviewDigest"].(string));e==nil{t.Fatal("stale boot confirm")}
 reviewGateBrokerConfirm(t,reviewGateClient(t,n,board,token),n.boardBoot,old.ID)
 x,e:=openMain(path,cfg);if e!=nil{t.Fatal(e)};if e=x.discover("s1",addr);e!=nil{t.Fatal(e)}
 if v,e=x.boardReviewResult(board,token,old.ID);e!=nil||v["reviewed"]!=true{t.Fatal("receipt not durable",e)}
 q.ExpectedRevision=x.revision;if _,e=x.openPrivateBoardRoom(board,token,q);e!=nil{t.Fatal("reviewed board blocked after restart",e)}
 if !bytes.Equal(x.data.Results[res.ID].Payload,res.Payload)||x.retentionAudit().DeletionAuthorized{t.Fatal("evidence changed")}
}

// (h) Legacy rooms whose acknowledged result can never produce review
// evidence must not block the board forever. They are not gated, not
// deleted, not marked reviewed and not settled; they are reported read-only.
// Confirmable rooms stay gated alongside them.
func TestBoardReviewGateLegacyUnreviewableDoesNotBlockForever(t *testing.T){
 m,_,_,_,_,_,_,_:=newControlFixture(t,reviewGateCaps)
 board:=strings.Repeat("a",48);token:=reviewGatePair(t,m,board,"class-a","가상학급")
 bad,badRes:=reviewGateBubbleRoom(board,"class-a","가상학급",7,0)
 badRes.GameDigest=strings.Repeat("0",64) // evidence can never match
 good,goodRes:=reviewGateBubbleRoom(board,"class-a","가상학급",8,1)
 reviewGateInject(t,m,bad,badRes,good,goodRes)
 b,_:=m.boardAuthLocked(board,token)
 if u:=boardUnreviewableRooms(m.data,b);len(u)!=1||u[0]!=bad.ID{t.Fatal("unreviewable report",u)}
 call:=reviewGateClient(t,m,board,token)
 q:=boardOpen{strings.Repeat("c",48),m.revision,boundGame,"individual","private",2,30000,nil}
 if code,raw:=call("POST","/board/v1/rooms/open",q);code!=409||strings.TrimSpace(string(raw))!="result review required"{t.Fatal("confirmable room must still gate",code,string(raw))}
 reviewGateBrokerConfirm(t,call,m.boardBoot,good.ID)
 q.ExpectedRevision=m.revision
 if _,e:=m.openPrivateBoardRoom(board,token,q);e!=nil{t.Fatal("legacy unreviewable room blocked the board",e)}
 if _,ok:=m.data.BoardResultReviews[bad.ID];ok{t.Fatal("unreviewable room marked reviewed")}
 if !bytes.Equal(m.data.Results[badRes.ID].Payload,badRes.Payload)||!m.data.Rooms[bad.ID].Complete||m.data.Rooms[bad.ID].BoardRoom.Roster==nil{t.Fatal("legacy evidence changed")}
}
