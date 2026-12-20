package coordinator

// G6 isolated concurrent HTTPS candidate. Actual candidate auth, policy, phone
// handler, coordinator and pinned canonical TTCoins logic. Test-only roster,
// synthetic temp ledger, virtual clock and trusted Finalize evidence. No
// browser engine/real Android/board/room/bot or production authorization.
import (
 "bytes"
 "context"
 "encoding/json"
 "fmt"
 "io"
 "net/http"
 "net/http/httptest"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "sync"
 "sync/atomic"
 "testing"
 "time"

 auth "hoja.local/game-center-student-auth-candidate"
 api "hoja.local/game-center-student-auth-candidate/phoneapi"
 policy "hoja.local/game-center-student-auth-candidate/policy"
)

type g6Board struct {
 dir string
 humans int
 now int64 // fixed virtual authority clock; elapsed wall time reported separately
 newChargeCalls atomic.Int32
}
func(w *g6Board) call(in map[string]any,out any) error {
 in["dir"]=w.dir; in["humans"]=w.humans; in["now"]=w.now
 payload,e:=json.Marshal(in); if e!=nil{return e}
 ctx,cancel:=context.WithTimeout(context.Background(),15*time.Second); defer cancel()
 cmd:=exec.CommandContext(ctx,"node","../../game-center-ledger-candidate/worker-g6-fixture.cjs")
 cmd.Stdin=bytes.NewReader(payload)
 raw,e:=cmd.Output(); if e!=nil{return fmt.Errorf("test board operation: %w",e)}
 return json.Unmarshal(raw,out)
}
func(w *g6Board) Read(p auth.Principal)(BoardRead,error) {
 var v BoardRead;e:=w.call(map[string]any{"op":"read","principal":p},&v);return v,e
}
func(w *g6Board) Charge(i Intent,allow bool)(BoardResult,error) {
 if allow{w.newChargeCalls.Add(1)}
 var v BoardResult;e:=w.call(map[string]any{"op":"charge","intent":i,"allow":allow},&v);return v,e
}
func(w *g6Board) Settle(i Intent,outcome string)(BoardResult,error) {
 var v BoardResult;e:=w.call(map[string]any{"op":"settle","intent":i,"outcome":outcome},&v);return v,e
}
type g6Seat struct {
 student auth.Student
 principal auth.Principal
 token,game,attempt string
 fee int
 grant api.Grant
 receipt api.Receipt
}
func g6Burst(t *testing.T,label string,n int,fn func(int)error) {
 t.Helper()
 gate:=make(chan struct{}); var wg sync.WaitGroup
 errch:=make(chan error,n)
 for i:=0;i<n;i++ {wg.Add(1);go func(i int){defer wg.Done();<-gate;if e:=fn(i);e!=nil{errch<-fmt.Errorf("seat %d: %w",i+1,e)}}(i)}
 start:=time.Now();close(gate);wg.Wait();close(errch)
 var failed bool
 for e:=range errch { t.Errorf("%s: %v",label,e);failed=true }
 if failed{t.FailNow()}
 t.Logf("G6_BURST_PASS seats=%d phase=%s elapsed_ms=%d",n,label,time.Since(start).Milliseconds())
}
func g6Server(a *auth.Service,s *Service,now func()time.Time)*httptest.Server{
 handler:=api.New(func(r *http.Request)(auth.Principal,api.Self,error){
  if r.TLS==nil{return auth.Principal{},api.Self{},fmt.Errorf("TLS required")}
  cookie,e:=r.Cookie("g6Session");if e!=nil{return auth.Principal{},api.Self{},e}
  p,x,e:=a.Authenticate(cookie.Value)
  return p,api.Self{Number:x.Number,DisplayName:x.Name},e
 },s,now)
 return httptest.NewTLSServer(handler)
}
func g6Request(s *httptest.Server,token,op string,body map[string]any,wantStatus int,out any)error{
 body["version"]=1
 raw,e:=json.Marshal(body);if e!=nil{return e}
 ctx,cancel:=context.WithTimeout(context.Background(),90*time.Second);defer cancel()
 r,e:=http.NewRequestWithContext(ctx,"POST",s.URL+"/candidate/v1/"+op,bytes.NewReader(raw));if e!=nil{return e}
 r.Header.Set("Content-Type","application/json")
 r.AddCookie(&http.Cookie{Name:"g6Session",Value:token})
 resp,e:=s.Client().Do(r);if e!=nil{return fmt.Errorf("%s TLS request: %w",op,e)}
 defer resp.Body.Close()
 if resp.StatusCode!=wantStatus{return fmt.Errorf("%s status %d want %d",op,resp.StatusCode,wantStatus)}
 if resp.Header.Get("Cache-Control")!="no-store"{return fmt.Errorf("%s missing no-store",op)}
 rb,e:=io.ReadAll(io.LimitReader(resp.Body,65536));if e!=nil{return e}
 if out!=nil{return json.Unmarshal(rb,out)}
 return nil
}
func g6CheckLedger(t *testing.T,w *g6Board,seats []g6Seat){
 t.Helper()
 raw,e:=os.ReadFile(filepath.Join(w.dir,"synthetic-coins.jsonl"));if e!=nil{t.Fatal(e)}
 type row struct{Type string `json:"type"`; ID string `json:"id"`; Tx string `json:"gcTx"`; Match string `json:"matchId"`; Outcome string `json:"outcome"`; Fee int `json:"fee"`}
 charges:=map[string]row{};debits:=map[string]row{};terminal:=map[string]row{}
 for _,line:=range strings.Split(strings.TrimSpace(string(raw)),"\n"){
  var q row;if e=json.Unmarshal([]byte(line),&q);e!=nil{t.Fatal(e)}
  switch q.Type{
  case "gc-v1-charge":
   if q.Tx==""||charges[q.Tx].Tx!=""{t.Fatal("duplicate or empty charge")};charges[q.Tx]=q
  case "gc-v1-debit":
   if q.Tx==""||debits[q.Tx].Tx!=""{t.Fatal("duplicate or empty debit")};debits[q.Tx]=q
  case "gc-v1-terminal":
   if q.Tx==""||terminal[q.Tx].Tx!=""{t.Fatal("duplicate or empty terminal")};terminal[q.Tx]=q
  case "gc-v1-credit":t.Fatal("normal trusted outcome unexpectedly refunded")
  }
 }
 paid:=0; byMatch:=map[string]g6Seat{}
 for _,seat:=range seats {byMatch[seat.grant.MatchID]=seat;if seat.fee>0{paid++}}
 if len(charges)!=len(seats)||len(terminal)!=len(seats)||len(debits)!=paid{t.Fatalf("ledger rows charge=%d terminal=%d debit=%d paid=%d",len(charges),len(terminal),len(debits),paid)}
 for tx,q:=range charges{
  seat,ok:=byMatch[q.Match];if !ok||q.Fee!=seat.fee||terminal[tx].Match!=q.Match||terminal[tx].Outcome!="settled"{t.Fatal("charge/terminal mismatch")}
  delete(byMatch,q.Match)
  if seat.fee>0 {if d:=debits[tx];d.ID!=seat.student.ID||d.Match!=q.Match{t.Fatal("debit belongs to wrong seat/match")}} else if debits[tx].Tx!=""{t.Fatal("zero coin student debited")}
 }
 if len(byMatch)!=0{t.Fatal("missing match")}
 t.Logf("G6_LEDGER_ROWS_PASS humans=%d charge=%d debit=%d zero=%d terminal=%d refund=0",len(seats),len(charges),len(debits),len(seats)-paid,len(terminal))
}
func TestG6RegisteredSoloHTTPSConcurrentCohorts(t *testing.T){
 for _,n:=range []int{21,22}{t.Run(fmt.Sprintf("humans-%d",n),func(t *testing.T){
  root:=t.TempDir()
  board:=&g6Board{dir:root,humans:n,now:1000}
  var init any;if e:=board.call(map[string]any{"op":"init"},&init);e!=nil{t.Fatal(e)}
  now:=func()time.Time{return time.UnixMilli(board.now)}
  clock:=func()int64{return board.now}
  teacher:=auth.Teacher{Scope:scope,Verified:true}
  roster:=make([]auth.Student,n);seats:=make([]g6Seat,n)
  for i:=range roster{
   roster[i]=auth.Student{ID:fmt.Sprintf("s%d",i+1),Name:fmt.Sprintf("가상학생%d",i+1),Number:i+1}
   game,fee:="bubble",3;if i%2==1{game,fee="hockey",0}
   seats[i]=g6Seat{student:roster[i],principal:auth.Principal{Scope:scope,StudentID:roster[i].ID},game:game,fee:fee,attempt:fmt.Sprintf("attempt-%d",i+1)}
  }
  authPath:=filepath.Join(root,"auth.json")
  registration,e:=auth.Open(authPath,true,now);if e!=nil{t.Fatal(e)}
  if e=registration.SetRoster(teacher,rev,roster);e!=nil{t.Fatal(e)}
  qr,e:=registration.OpenRegistration(teacher,time.Minute);if e!=nil{t.Fatal(e)}
  g6Burst(t,"register",n,func(i int)error{
   token,r,choices,e:=registration.Begin(qr);if e!=nil{return e}
   if r!=rev{return fmt.Errorf("wrong roster revision")}
   for _,c:=range choices{if c.Number==seats[i].student.Number{
    x,e:=registration.Confirm(token,c.SelectionID,r,true);if e!=nil{return e}
    if x.Number!=c.Number{return fmt.Errorf("wrong identity")}
    seats[i].token=token;return nil
   }}
   return fmt.Errorf("own choice missing")
  })
  tokens:=map[string]bool{};for _,seat:=range seats{if seat.token==""||tokens[seat.token]{t.Fatal("duplicate session")};tokens[seat.token]=true}
  pol:=policy.New(clock)
  fence:=policy.Fence{Scope:scope,BoardID:"board1",PhoneBoot:"boot1",Epoch:1}
  if e=pol.Bind(fence,true);e!=nil{t.Fatal(e)}
  snapshot:=policy.Snapshot{Fence:fence,Sequence:1,IssuedAt:1000,ValidUntil:20000,RosterRevision:rev,Available:true,Quotes:[]api.Quote{{GameID:"bubble",Mode:"solo",Coins:3},{GameID:"hockey",Mode:"solo",Coins:0}},WarningAt:60000,StopAt:90000}
  if e=pol.Publish(snapshot,true);e!=nil{t.Fatal(e)}
  ledgerPath:=filepath.Join(root,"attempts.json")
  coordinator,e:=Open(ledgerPath,true,clock,pol,board);if e!=nil{t.Fatal(e)}
  server:=g6Server(registration,coordinator,now);defer server.Close()
  g6Burst(t,"authenticated-context",n,func(i int)error{
   seat:=&seats[i];var c api.Context
   if e:=g6Request(server,seat.token,"getContext",map[string]any{},200,&c);e!=nil{return e}
   if !c.Available||c.Self.Number!=seat.student.Number||c.CoinBalance==nil||*c.CoinBalance!=40{return fmt.Errorf("context identity/balance")}
   return nil
  })
  g6Burst(t,"start-with-duplicate",n,func(i int)error{
   seat:=&seats[i]; var first,again api.Attempt
   body:=func()map[string]any{return map[string]any{"requestId":"same-request-per-student","attemptId":seat.attempt,"gameId":seat.game,"mode":"solo"}}
   if e:=g6Request(server,seat.token,"requestStart",body(),200,&first);e!=nil{return e}
   if first.State!="granted"||first.Grant==nil||first.Grant.AttemptID!=seat.attempt||first.Grant.GameID!=seat.game||first.Grant.Payment!="committed"{return fmt.Errorf("first start not granted")}
   if e:=g6Request(server,seat.token,"requestStart",body(),200,&again);e!=nil{return e}
   if again.State!="granted"||again.Grant==nil||*again.Grant!=*first.Grant{return fmt.Errorf("duplicate start changed grant")}
   seat.grant=*first.Grant;return nil
  })
  grants,matches:=map[string]bool{},map[string]bool{}
  for _,seat:=range seats{g:=seat.grant;if g.GrantID==""||g.MatchID==""||grants[g.GrantID]||matches[g.MatchID]{t.Fatal("non-unique grant/match")};grants[g.GrantID]=true;matches[g.MatchID]=true}
  if int(board.newChargeCalls.Load())!=n{t.Fatalf("new charge count=%d want %d",board.newChargeCalls.Load(),n)}
  g6Burst(t,"cross-seat-isolation-and-start",n,func(i int)error{
   seat,other:=&seats[i],&seats[(i+1)%n]
   var a api.Attempt
   if e:=g6Request(server,seat.token,"getAttempt",map[string]any{"attemptId":other.attempt},200,&a);e!=nil{return e}
   if a.State!="pending"||a.Grant!=nil||a.Receipt!=nil{return fmt.Errorf("cross-seat attempt leaked")}
   if e:=g6Request(server,seat.token,"started",map[string]any{"attemptId":other.attempt,"grantId":other.grant.GrantID},503,nil);e!=nil{return e}
   return g6Request(server,seat.token,"started",map[string]any{"attemptId":seat.attempt,"grantId":seat.grant.GrantID},200,nil)
  })
  g6Burst(t,"end-hints-not-authority",n,func(i int)error{
   seat:=&seats[i];var r api.Attempt
   if e:=g6Request(server,seat.token,"reportEnd",map[string]any{"attemptId":seat.attempt,"matchId":seat.grant.MatchID,"reason":"normal"},200,&r);e!=nil{return e}
   if r.State!="pending"||r.Receipt!=nil{return fmt.Errorf("hint unexpectedly settled")}
   return nil
  })
  g6Burst(t,"trusted-finalize-and-receipt",n,func(i int)error{
   seat:=&seats[i]
   r,e:=coordinator.Finalize(seat.principal,seat.attempt,seat.grant.MatchID,"normal",true);if e!=nil{return e}
   if r.State!="terminal"||r.Receipt==nil||r.Receipt.Status!="settled"||r.Receipt.AttemptID!=seat.attempt||r.Receipt.MatchID!=seat.grant.MatchID{return fmt.Errorf("bad settlement")}
   same,e:=coordinator.Finalize(seat.principal,seat.attempt,seat.grant.MatchID,"normal",true);if e!=nil||same.Receipt==nil||*same.Receipt!=*r.Receipt{return fmt.Errorf("terminal receipt changed")}
   seat.receipt=*r.Receipt;return nil
  })
  receipts:=map[string]bool{}; for _,seat:=range seats {if seat.receipt.ReceiptID==""||receipts[seat.receipt.ReceiptID]{t.Fatal("non-unique receipt")};receipts[seat.receipt.ReceiptID]=true}
  g6CheckLedger(t,board,seats)
  // Reopen persisted auth and attempts; roster/policy are trusted fixture projections.
  server.Close()
  registration,e=auth.Open(authPath,false,now);if e!=nil{t.Fatal(e)}
  if e=registration.SetRoster(teacher,rev,roster);e!=nil{t.Fatal(e)}
  coordinator,e=Open(ledgerPath,false,clock,pol,board);if e!=nil{t.Fatal(e)}
  resumed:=g6Server(registration,coordinator,now);defer resumed.Close()
  g6Burst(t,"reopen-receipt-and-balance",n,func(i int)error{
   seat,other:=&seats[i],&seats[(i+1)%n];var a,foreign api.Attempt;var c api.Context
   if e:=g6Request(resumed,seat.token,"getSettlement",map[string]any{"attemptId":seat.attempt},200,&a);e!=nil{return e}
   if a.Receipt==nil||*a.Receipt!=seat.receipt{return fmt.Errorf("lost/changed persisted receipt")}
   if e:=g6Request(resumed,seat.token,"getSettlement",map[string]any{"attemptId":other.attempt},200,&foreign);e!=nil{return e}
   if foreign.State!="pending"||foreign.Receipt!=nil{return fmt.Errorf("cross-seat receipt leaked")}
   if e:=g6Request(resumed,seat.token,"getContext",map[string]any{},200,&c);e!=nil{return e}
   if c.Self.Number!=seat.student.Number||c.CoinBalance==nil||*c.CoinBalance!=40-seat.fee{return fmt.Errorf("balance/identity after reopen")}
   return nil
  })
  if e=registration.RevokeAll(teacher);e!=nil{t.Fatal(e)}
  g6Burst(t,"revoked-no-admission",n,func(i int)error{
   seat:=&seats[i]
   return g6Request(resumed,seat.token,"requestStart",map[string]any{"requestId":"new-after-revocation","attemptId":fmt.Sprintf("revoked-%d",i+1),"gameId":seat.game,"mode":"solo"},401,nil)
  })
  if int(board.newChargeCalls.Load())!=n{t.Fatal("additional charge after duplicate/revoke")}
  g6CheckLedger(t,board,seats)
  t.Logf("G6_SYNTHETIC_SOLO_HTTPS_PASS humans=%d distinct_sessions=%d grants=%d receipts=%d (no physical devices or bots)",n,len(tokens),len(grants),len(receipts))
 })}
}
