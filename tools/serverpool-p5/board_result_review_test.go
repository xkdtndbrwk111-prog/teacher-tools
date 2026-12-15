package main
import("testing";"strings";"encoding/json";"crypto/sha256";"encoding/hex";"os";"bytes";"net/http/httptest";"crypto/tls")
func TestBoardResultReviewDurable(t *testing.T){
 m,_,path:=fixtureMain(t)
 id,board,session,prior,digest:=strings.Repeat("a",48),strings.Repeat("b",48),strings.Repeat("c",48),strings.Repeat("d",48),strings.Repeat("e",64)
 token:=strings.Repeat("f",64);other:=strings.Repeat("9",48);otherToken:=strings.Repeat("8",64)
 rid:=session+"-1"
 raw:=json.RawMessage(`{"round":1,"mode":"individual","reason":"time-limit","winner":null,"rows":[{"id":"p1","classId":"A","number":1,"status":"alive","score":3},{"id":"p2","classId":"A","number":2,"status":"alive","score":5}]}`)
 sum:=sha256.Sum256(raw);gd:=hex.EncodeToString(sum[:])
 record,_:=json.Marshal(map[string]any{"schema":1,"resultId":rid,"sessionId":session,"gameId":boundGame,"round":1,"rulesBuild":digest,"digest":gd,"result":raw})
 payload,_:=json.Marshal(map[string]any{"schema":1,"reservationId":id,"recordJson":string(record)})
 h:=sha256.Sum256(payload)
 r:=Room{ID:id,Server:"s1",ServerBoot:"boot",ServerEpoch:digest,Game:boundGame,Seats:2,Complete:true,ResultID:rid,ResultDigest:gd,Binding:&GameBinding{PriorSessionID:prior,SetupDigest:digest,GameSessionID:session},BoardRoom:&BoardRoom{HostBoardID:board,Scope:"private",Mode:"individual",DurationMS:30000,Classes:[]BoardRoomClass{{ClassID:"class-1",BoardID:board,ClassLabel:"시험 학급",Seats:2,Ready:true}},Roster:&boardRosterSnapshot{"class-1",[]boardRosterSeat{{1,"가상가"},{2,"가상나"}}}}}
 res:=Result{ID:rid,Room:id,GameDigest:gd,Digest:hex.EncodeToString(h[:]),Payload:payload,Acked:true}
 m.data.Rooms[id]=r;m.data.Results[rid]=res;m.data.Boards[board]=BoardBinding{board,"class-1","시험 학급",boardHash(token)};m.data.Boards[other]=BoardBinding{other,"class-2","다른 학급",boardHash(otherToken)}
 if e:=m.persist(m.data);e!=nil{t.Fatal(e)}
 before,_:=os.ReadFile(path)
 if _,e:=m.boardReviewResult(other,otherToken,id);e==nil{t.Fatal("cross class")}
 v,e:=m.boardReviewResult(board,token,id);if e!=nil{t.Fatal(e)}
 after,_:=os.ReadFile(path);if !bytes.Equal(before,after)||v["reviewed"]!=false{t.Fatal("read confirmed or mutated")}
 review:=v["reviewDigest"].(string)
 if m.retentionAudit().UnreviewedCompleted!=1{t.Fatal("missing review blocker")}
 if m.revokeBoard(board)==nil||!boardPairingSafe(m.data,other,"class-2","다른 학급")||boardPairingSafe(m.data,board,"class-1","시험 학급"){t.Fatal("unreviewed disconnect or rotation allowed")}
 r.Active=true;r.Complete=false;m.data.Rooms[id]=r
 if m.revokeBoard(board)==nil{t.Fatal("active disconnect allowed")}
 r.Active=false;r.Complete=true;m.data.Rooms[id]=r
 if _,e=m.authenticateBoard(board,token);e!=nil{t.Fatal("refusal revoked credential")}
 for _,q:=range [][5]string{{other,otherToken,m.boardBoot,rid,review},{board,token,"stale",rid,review},{board,token,m.boardBoot,"wrong",review},{board,token,m.boardBoot,rid,digest}}{if m.confirmBoardResultReview(q[0],q[1],q[2],id,q[3],q[4])==nil{t.Fatal("invalid confirm")}}
 res.Acked=false;m.data.Results[rid]=res;if m.confirmBoardResultReview(board,token,m.boardBoot,id,rid,review)==nil{t.Fatal("unacked confirm")}
 res.Acked=true;m.data.Results[rid]=res
 r.Quarantined=true;m.data.Rooms[id]=r;if m.confirmBoardResultReview(board,token,m.boardBoot,id,rid,review)==nil{t.Fatal("quarantine confirm")}
 r.Quarantined=false;m.data.Rooms[id]=r
 if e=m.confirmBoardResultReview(board,token,m.boardBoot,id,rid,review);e!=nil{t.Fatal(e)}
 saved,_:=os.ReadFile(path);if e=m.confirmBoardResultReview(board,token,m.boardBoot,id,rid,review);e!=nil{t.Fatal(e)};again,_:=os.ReadFile(path);if !bytes.Equal(saved,again){t.Fatal("duplicate changed state")}
 n,e:=openMain(path,m.cfg);if e!=nil{t.Fatal(e)}
 v,e=n.boardReviewResult(board,token,id);if e!=nil||v["reviewed"]!=true||n.retentionAudit().UnreviewedCompleted!=0||n.retentionAudit().DeletionAuthorized{t.Fatal("restart",e)}
 if !bytes.Equal(n.data.Results[rid].Payload,payload)||n.data.Rooms[id].BoardRoom.Roster==nil{t.Fatal("record changed")}
 s:=&boardService{m:n,cfg:boardConfig{Bind:"192.168.1.2:28864"},clients:make(chan struct{},16)}
 call:=func(path,body,b,tok string)int{q:=httptest.NewRequest("POST","https://192.168.1.2:28864"+path,strings.NewReader(body));q.TLS=&tls.ConnectionState{};q.Header.Set("Content-Type","application/json");q.Header.Set("Authorization","Bearer "+tok);q.Header.Set("X-Hoja-Board-ID",b);w:=httptest.NewRecorder();s.handler().ServeHTTP(w,q);return w.Code}
 body,_:=json.Marshal(map[string]string{"roomId":id})
 if call("/board/v1/result/review",string(body),board,token)!=200||call("/board/v1/result/review",string(body),other,otherToken)!=409{t.Fatal("HTTP scope")}
 if call("/board/v1/result/confirm",`{"roomId":"x","roomId":"y","resultId":"z","reviewDigest":"x","p5Boot":"x"}`,board,token)!=400{t.Fatal("duplicate accepted")}
 // The settled board can be revoked without affecting any saved evidence.
 oldData:=cloneState(n.data)
 if !boardPairingSafe(n.data,board,"class-1","시험 학급")||boardPairingSafe(n.data,board,"class-2","다른 학급"){t.Fatal("history fence")}
 if e=n.revokeBoard(board);e!=nil{t.Fatal(e)}
 if _,e=n.authenticateBoard(board,token);e==nil{t.Fatal("old token survived")}
 if e=n.revokeBoard(board);e!=nil{t.Fatal("duplicate revoke",e)}
 n,e=openMain(path,n.cfg);if e!=nil{t.Fatal("reopen revoked",e)}
 if _,e=n.authenticateBoard(board,token);e==nil{t.Fatal("revoked token reopened")}
 if _,e=n.authenticateBoard(other,otherToken);e!=nil{t.Fatal("unrelated binding removed")}
 if !bytes.Equal(n.data.Results[rid].Payload,oldData.Results[rid].Payload)||n.data.BoardResultReviews[id]!=oldData.BoardResultReviews[id]||n.data.Rooms[id].BoardRoom.Roster==nil{t.Fatal("revoke lost evidence")}
 if boardPairingSafe(n.data,board,"class-2","다른 학급"){t.Fatal("revoked history reused in other class")}
 d:=cloneState(n.data);x:=d.BoardResultReviews[id];x.ReviewDigest=digest;d.BoardResultReviews[id]=x
 if e=n.persist(d);e!=nil{t.Fatal(e)};if _,e=openMain(path,n.cfg);e==nil{t.Fatal("tampered review reopened")}
}

func TestBoardReviewCapabilityIndependentOfRoster(t *testing.T){
 for _,g:=range []string{boundGame,hockeyGameID}{if !boardReviewGame(g){t.Fatal("existing review lost",g)}}
 for _,g:=range []string{stairsGame,fishGame,danceGame,"unknown"}{if boardReviewGame(g){t.Fatal("unapproved review advertised",g)}}
}
