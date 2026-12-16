package main

import(
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "os/exec"
 "strings"
 "sync/atomic"
 "testing"
 "time"
)
type ledgerProof struct{
 State string `json:"state"`
 ReceiptID string `json:"receiptId"`
 TxID string `json:"txId"`
 MatchID string `json:"matchId"`
 RosterDigest string `json:"rosterDigest"`
 PolicyRevision string `json:"policyRevision"`
 Participants int `json:"participants"`
 Fee int `json:"fee"`
}
type ledgerFixture struct{dir string}
func(l ledgerFixture)call(t *testing.T,op string,extra map[string]any,out any){
 t.Helper();q:=map[string]any{"op":op,"dir":l.dir,"now":time.Now().UnixMilli()}
 for k,v:=range extra{q[k]=v};b,_:=json.Marshal(q)
 c:=exec.Command("node","../game-center-ledger-candidate/p5-worker-fixture.cjs");c.Stdin=bytes.NewReader(b)
 raw,e:=c.CombinedOutput();if e!=nil{t.Fatalf("worker %s: %v %s",op,e,raw)}
 if e=json.Unmarshal(raw,out);e!=nil{t.Fatal(e,string(raw))}
}
func(l ledgerFixture)proof(t *testing.T,op string,extra map[string]any)ledgerProof{
 t.Helper();var p ledgerProof;l.call(t,op,extra,&p);return p
}
func(l ledgerFixture)balance(t *testing.T,n,first,last,debits,credits int){
 t.Helper();var v struct{Balances []int;Debits,Credits int};l.call(t,"balance",nil,&v)
 if len(v.Balances)!=n||v.Balances[0]!=first||v.Balances[n-1]!=last||v.Debits!=debits||v.Credits!=credits{t.Fatal(v)}
 for _,b:=range v.Balances[:n-1]{if b!=first{t.Fatal("partial balance",v)}}
}
func setupLedgerP5(t *testing.T,n,fee int,poor bool)(*Main,string,Config,string,string,ledgerFixture,*atomic.Int32,*atomic.Int32){
 t.Helper();prepare,ack:=new(atomic.Int32),new(atomic.Int32)
 m,_,_,p,cfg,addr,ident,_:=newControlFixture(t,func(q controlRequest)testControlReply{
  switch q.Action{case "prepare":prepare.Add(1);case "resultAck":ack.Add(1);default:return testControlReply{"rejected",json.RawMessage(`{}`),false}}
  if q.Action=="prepare"{return testControlReply{"ok",json.RawMessage(`{"round":1,"phase":"playing","startAt":null}`),false}}
  return testControlReply{"ok",json.RawMessage(`{"accepted":true}`),false}
 })
 room:=strings.Repeat("3",48)
 if e:=m.reserveStudent(Room{ID:room,Server:"s1",Game:boundGame,Seats:n},"match1",true);e!=nil{t.Fatal(e)}
 prior,session,digest:=strings.Repeat("4",48),strings.Repeat("5",48),strings.Repeat("6",64)
 if e:=m.bindIntent(room,"s1",ident.Boot,prior,digest);e!=nil{t.Fatal(e)}
 if e:=m.bindGame(room,"s1",ident.Boot,session,digest);e!=nil{t.Fatal(e)}
 l:=ledgerFixture{t.TempDir()};var ok map[string]any;l.call(t,"init",map[string]any{"n":n,"fee":fee,"poor":poor,"matchId":"match1"},&ok)
 return m,p,cfg,addr,room,l,prepare,ack
}
// Fixture converts the actual adapter receipt; it is not a production verifier.
func importLedgerPayment(t *testing.T,m *Main,room string,v ledgerProof){
 t.Helper();if v.State!="committed"{t.Fatal("not a committed ledger receipt",v)}
 p:=fixtureStudentPayment(m,room,v.MatchID)
 p.ReceiptID=v.ReceiptID;p.TxID=v.TxID;p.RosterDigest=v.RosterDigest;p.PolicyRevision=v.PolicyRevision;p.Participants=v.Participants;p.Fee=v.Fee
 if e:=m.confirmStudentPayment(room,p,true);e!=nil{t.Fatal(e)}
}
func putLedgerResult(t *testing.T,m *Main,room string)(string,string){
 t.Helper();r:=m.data.Rooms[room];session:=r.Binding.GameSessionID;rid:=controlResultID(session)
 rows:=[]map[string]string{};for i:=1;i<=r.Seats;i++{rows=append(rows,map[string]string{"id":fmt.Sprintf("p%d",i)})}
 result,_:=json.Marshal(map[string]any{"round":1,"reason":"time-limit","rows":rows})
 sum:=sha256.Sum256(result);digest:=hex.EncodeToString(sum[:])
 record,_:=json.Marshal(map[string]any{"schema":1,"resultId":rid,"sessionId":session,"gameId":boundGame,"round":1,"rulesBuild":strings.Repeat("6",64),"digest":digest,"result":json.RawMessage(result)})
 envelope,_:=json.Marshal(map[string]any{"schema":1,"reservationId":room,"recordJson":string(record)})
 if e:=m.result(r.Server,room,rid,envelope,bindingProof{Server:r.Server,Boot:r.ServerBoot,Session:session});e!=nil{t.Fatal(e)}
 return rid,digest
}
func TestP5TTCoins22PaymentResultAndRestart(t *testing.T){
 m,path,cfg,addr,room,l,prepare,ack:=setupLedgerP5(t,22,3,false)
 body:=json.RawMessage(`{"delayMs":0}`)
 if _,e:=m.controlPrepare(room,body);e==nil||prepare.Load()!=0{t.Fatal("unpaid start")}
 // Simulate lost board reply: commit once, discard response, reopen P5 and query only.
 v:=l.proof(t,"charge",nil);if v.State!="committed"{t.Fatal(v)}
 l.balance(t,22,37,37,22,0)
 var e error;m,e=openMain(path,cfg);if e!=nil{t.Fatal(e)}
 if e=m.discover("s1",addr);e!=nil{t.Fatal(e)}
 again:=l.proof(t,"charge",nil);if again!=v{t.Fatal("receipt changed",v,again)}
 importLedgerPayment(t,m,room,again)
 if _,e=m.controlPrepare(room,body);e!=nil||prepare.Load()!=1{t.Fatal(e,prepare.Load())}
 rid,digest:=putLedgerResult(t,m,room)
 if e=m.ackRecoveredResult("s1",room,rid);e==nil||ack.Load()!=0{t.Fatal("unsettled ACK")}
 end:=l.proof(t,"settle",map[string]any{"outcome":"normal"});if end.State!="settled"||end.TxID!=v.TxID||end.MatchID!=v.MatchID{t.Fatal(end)}
 // Simulate loss of settlement reply, then read same durable settlement again.
 m,e=openMain(path,cfg);if e!=nil{t.Fatal(e)}
 if e=m.discover("s1",addr);e!=nil{t.Fatal(e)}
 retry:=l.proof(t,"settle",map[string]any{"outcome":"normal"});if retry!=end{t.Fatal("settlement changed")}
 if e=m.confirmStudentSettlement(room,studentSettlement{MatchID:retry.MatchID,ResultID:rid,ResultDigest:digest,ReceiptID:retry.ReceiptID,Status:retry.State},true);e!=nil{t.Fatal(e)}
 if e=m.ackRecoveredResult("s1",room,rid);e!=nil||ack.Load()!=1{t.Fatal(e,ack.Load())}
 if e=m.ackRecoveredResult("s1",room,rid);e!=nil||ack.Load()!=1{t.Fatal("duplicate ACK",e)}
 if !m.eligibleLocked("s1"){t.Fatal("host not released")}
 l.balance(t,22,37,37,22,0)
}
func TestP5TTCoinsInsufficientBlocksEntireRoom(t *testing.T){
 m,_,_,_,room,l,prepare,_:=setupLedgerP5(t,22,3,true)
 if v:=l.proof(t,"charge",nil);v.State=="committed"{t.Fatal(v)}
 l.balance(t,22,40,-6,0,0)
 if _,e:=m.controlPrepare(room,json.RawMessage(`{"delayMs":0}`));e==nil||prepare.Load()!=0{t.Fatal("insufficient room launched")}
}
func TestP5TTCoinsUndeliveredChargeNeverReplayed(t *testing.T){
 m,path,cfg,addr,room,l,prepare,_:=setupLedgerP5(t,2,0,false)
 if v:=l.proof(t,"charge",map[string]any{"drop":true});v.State!="pending"{t.Fatal(v)}
 var e error;m,e=openMain(path,cfg);if e!=nil{t.Fatal(e)};if e=m.discover("s1",addr);e!=nil{t.Fatal(e)}
 if v:=l.proof(t,"charge",nil);v.State=="committed"{t.Fatal("unknown zero fee replayed")}
 if _,e=m.controlPrepare(room,json.RawMessage(`{"delayMs":0}`));e==nil||prepare.Load()!=0{t.Fatal("unconfirmed zero fee launched")}
 if v:=l.proof(t,"settle",map[string]any{"outcome":"confirmed-not-started"});v.State!="not-charged"{t.Fatal(v)}
 l.balance(t,2,40,40,0,0)
}
func TestP5TTCoinsZeroFeeCommittedMarker(t *testing.T){
 m,_,_,_,room,l,prepare,_:=setupLedgerP5(t,2,0,false)
 v:=l.proof(t,"charge",nil);importLedgerPayment(t,m,room,v)
 if _,e:=m.controlPrepare(room,json.RawMessage(`{"delayMs":0}`));e!=nil||prepare.Load()!=1{t.Fatal(e)}
 l.balance(t,2,40,40,0,0)
}

func TestP5TTCoinsCanonicalRosterReceipt22(t *testing.T){
 for _,fee:=range []int{0,3}{t.Run(fmt.Sprint(fee),func(t *testing.T){
  l:=ledgerFixture{t.TempDir()};var init map[string]any
  l.call(t,"init",map[string]any{"n":22,"fee":fee,"matchId":"match1"},&init)
  members:=make([]scopedStudent,22);for i:=range members{members[i].StudentID=fmt.Sprintf("s%d",i+1)}
  expected:=scopedDigest(members)
  v:=l.proof(t,"charge",nil);if v.State!="committed"||v.Participants!=22||v.RosterDigest!=expected{t.Fatal("canonical charge digest mismatch")}
  read:=l.proof(t,"charge",map[string]any{"readOnly":true});if read!=v{t.Fatal("read-only proof changed")}
  end:=l.proof(t,"settle",map[string]any{"outcome":"normal"});if end.State!="settled"||end.RosterDigest!=expected||end.Participants!=22{t.Fatal("canonical terminal digest mismatch")}
  debits:=22;if fee==0{debits=0};l.balance(t,22,40-fee,40-fee,debits,0)
 })}
}
