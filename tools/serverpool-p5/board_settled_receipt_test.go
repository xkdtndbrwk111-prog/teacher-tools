package main
import("crypto/sha256";"encoding/hex";"encoding/json";"strings";"testing")
func TestSettledReceiptRequiresExactAcknowledgedResult(t *testing.T){
 id,board,session,prior,digest:=strings.Repeat("a",48),strings.Repeat("b",48),strings.Repeat("c",48),strings.Repeat("d",48),strings.Repeat("e",64)
 rid:=session+"-1"
 result:=json.RawMessage(`{"round":1,"mode":"individual","reason":"time-limit","winner":null,"rows":[{"id":"p1","classId":"A","number":1,"status":"alive","score":3},{"id":"p2","classId":"A","number":2,"status":"alive","score":5}]}`)
 sum:=sha256.Sum256(result);gd:=hex.EncodeToString(sum[:])
 record,_:=json.Marshal(map[string]any{"schema":1,"resultId":rid,"sessionId":session,"gameId":boundGame,"round":1,"rulesBuild":digest,"digest":gd,"result":result})
 payload,_:=json.Marshal(map[string]any{"schema":1,"reservationId":id,"recordJson":string(record)})
 h:=sha256.Sum256(payload)
 r:=Room{ID:id,Game:boundGame,Seats:2,Complete:true,ResultID:rid,ResultDigest:gd,Binding:&GameBinding{PriorSessionID:prior,SetupDigest:digest,GameSessionID:session},BoardRoom:&BoardRoom{HostBoardID:board,Scope:"private",Mode:"individual",DurationMS:30000,Classes:[]BoardRoomClass{{ClassID:"class-1",BoardID:board,ClassLabel:"1반",Seats:2,Ready:true}}}}
 res:=Result{ID:rid,Room:id,GameDigest:gd,Digest:hex.EncodeToString(h[:]),Payload:payload,Acked:true}
 d:=persisted{Results:map[string]Result{rid:res},BoardReceipts:map[string]BoardReceipt{
 "start":{BoardID:board,RoomID:id,Action:"start",Pending:true},
 "setup":{BoardID:board,RoomID:id,Action:"setup",Pending:true},
 "other":{BoardID:board,RoomID:prior,Action:"start",Pending:true},
 "foreign":{BoardID:prior,RoomID:id,Action:"start",Pending:true},
 }}
 res.Acked=false;d.Results[rid]=res
 if reconcileSettledBoardReceipts(&d,r){t.Fatal("unacknowledged result reconciled")}
 res.Acked=true;d.Results[rid]=res;r.Quarantined=true
 if reconcileSettledBoardReceipts(&d,r){t.Fatal("quarantine reconciled")}
 r.Quarantined=false;r.Active=true
 if reconcileSettledBoardReceipts(&d,r){t.Fatal("active room reconciled")}
 r.Active=false
 res.GameDigest=digest;d.Results[rid]=res
 if reconcileSettledBoardReceipts(&d,r){t.Fatal("wrong digest reconciled")}
 res.GameDigest=gd;d.Results[rid]=res
 if !reconcileSettledBoardReceipts(&d,r)||d.BoardReceipts["start"].Pending||d.BoardReceipts["setup"].Pending||!d.BoardReceipts["other"].Pending||!d.BoardReceipts["foreign"].Pending{t.Fatal("wrong reconciliation scope")}
 if reconcileSettledBoardReceipts(&d,r){t.Fatal("duplicate change")}
}
