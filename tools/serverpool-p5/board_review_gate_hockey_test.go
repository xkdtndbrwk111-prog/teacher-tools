//go:build hockeyclass

package main

import (
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "errors"
 "fmt"
 "strings"
 "testing"
)

// (f) An unreviewed hockey class result gates the next open exactly like a
// bubble result and is settled through the same broker flow. Synthetic only.
func TestBoardReviewGateHockeyRoom(t *testing.T){
 m,_,_,_,_,_,_,_:=newControlFixture(t,reviewGateCaps)
 board,class,label:=strings.Repeat("a",48),"class-a","가상학급";token:=reviewGatePair(t,m,board,class,label)
 id:=func(n int)string{return fmt.Sprintf("%048x",n)};rules:=fmt.Sprintf("%064x",123)
 makeRec:=func(session string,v any)hockeyResultRecord{raw,_:=json.Marshal(v);return hockeyResultRecord{1,session+"-1",session,"air-hockey",1,rules,controlDigest(raw),raw}}
 rows:=[]json.RawMessage{};matches:=[]hockeyResultRecord{}
 for i:=0;i<2;i++{
  participants:=[]json.RawMessage{}
  for j:=0;j<2;j++{outcome:="loss";score:=0;if j==0{outcome="win";score=5};p:=hockeyResultSeat{id(10+i*2+j),"A",i*2+j+1,j,"HOJA",score,outcome,0,0};raw,_:=json.Marshal(p);participants=append(participants,raw);rows=append(rows,raw)}
  v:=map[string]any{"schema":2,"gameId":"air-hockey","round":1,"mode":"duel","reason":"score-5","decision":"final","stage":"basic","profile":map[string]int{"w":1440,"h":760},"winnerId":id(10+i*2),"durationTicks":200,"bestRally":1,"pauses":0,"rewards":map[string]bool{"hallOfFame":false,"coins":false},"rows":participants}
  matches=append(matches,makeRec(id(0x7002+i),v))
 }
 session:=id(0x7001);roomID:=id(0x7100)
 rec:=makeRec(session,map[string]any{"schema":3,"gameId":"air-hockey","round":1,"mode":"class-duels","reason":"class-complete","rows":rows,"matches":matches})
 recRaw,_:=json.Marshal(rec)
 payload,_:=json.Marshal(map[string]any{"schema":1,"reservationId":roomID,"recordJson":string(recRaw)})
 h:=sha256.Sum256(payload)
 room:=Room{ID:roomID,Server:"s1",ServerBoot:"boot",ServerEpoch:rules,Game:hockeyGameID,Seats:4,Complete:true,ResultID:rec.ResultID,ResultDigest:rec.Digest,Binding:&GameBinding{PriorSessionID:id(0x7200),SetupDigest:rules,GameSessionID:session},BoardRoom:&BoardRoom{HostBoardID:board,Scope:"private",Mode:"individual",DurationMS:90000,Classes:[]BoardRoomClass{{ClassID:class,BoardID:board,ClassLabel:label,Seats:4,Ready:true}}}}
 res:=Result{ID:rec.ResultID,Room:roomID,GameDigest:rec.Digest,Digest:hex.EncodeToString(h[:]),Payload:payload,Acked:true}
 reviewGateInject(t,m,room,res)
 if _,_,ok:=resultReviewEvidence(m.data,room);!ok{t.Fatal("synthetic hockey evidence invalid")}
 call:=reviewGateClient(t,m,board,token)
 q:=boardOpen{strings.Repeat("c",48),m.revision,boundGame,"individual","private",2,30000,nil}
 rooms,receipts:=len(m.data.Rooms),len(m.data.BoardReceipts)
 if code,raw:=call("POST","/board/v1/rooms/open",q);code!=409||strings.TrimSpace(string(raw))!="result review required"{t.Fatal("hockey gate",code,string(raw))}
 reviewGateNoSideEffect(t,m,board,token,q,rooms,receipts)
 if e:=m.revokeBoard(board);e==nil{t.Fatal("revoked with unreviewed hockey result")}
 reviewGateBrokerConfirm(t,call,m.boardBoot,roomID)
 out,e:=m.openPrivateBoardRoom(board,token,q);if e!=nil||errors.Is(e,errBoardResultReviewRequired)||out["roomId"]==nil{t.Fatal("open after hockey review",e)}
 if string(m.data.Results[res.ID].Payload)!=string(payload)||!m.data.Rooms[roomID].Complete{t.Fatal("hockey evidence changed")}
}
