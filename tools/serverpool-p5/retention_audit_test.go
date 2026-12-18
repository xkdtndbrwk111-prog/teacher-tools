package main
import("testing";"time";"encoding/json";"net/http/httptest";"strings";"bytes")
func TestRetentionAuditFailClosed(t *testing.T){
 m:=&Main{now:time.Now,cfg:Config{AdminToken:strings.Repeat("a",48)},data:persisted{Rooms:map[string]Room{},Results:map[string]Result{},BoardReceipts:map[string]BoardReceipt{}}}
 if v:=m.retentionAudit();!v.LocalReviewReady||v.DeletionAuthorized{t.Fatal("empty local review not deletion")}
 m.data.Rooms["r"]=Room{ID:"r",Active:true,BoardRoom:&BoardRoom{Roster:&boardRosterSnapshot{ClassID:"private-class",Students:[]boardRosterSeat{{3,"SYNTHETIC-PRIVATE-NAME"}}}}}
 m.data.Results["x"]=Result{ID:"x",Room:"r",Payload:json.RawMessage(`{"secret":"PRIVATE-RESULT"}`)}
 m.data.BoardReceipts["x"]=BoardReceipt{Pending:true}
 m.pairing=&pairingWindow{Code:"12345678",Expires:time.Now().Add(time.Minute)}
 before,_:=json.Marshal(m.data)
 v:=m.retentionAudit()
 if v.LocalReviewReady||v.DeletionAuthorized||v.Incomplete!=1||v.Active!=1||v.Unacknowledged!=1||v.FrozenSeats!=1||v.PendingBoardCommands!=1||!v.PairingOpen{t.Fatal("missing blockers")}
 req:=httptest.NewRequest("GET","/v1/retention/audit",nil);res:=httptest.NewRecorder();m.handler().ServeHTTP(res,req)
 if res.Code!=403{t.Fatal("unauthenticated audit")}
 req=httptest.NewRequest("GET","/v1/retention/audit",nil);req.Header.Set("Authorization","Bearer "+m.cfg.AdminToken);req.Header.Set("Origin","http://example.test");res=httptest.NewRecorder();m.handler().ServeHTTP(res,req)
 if res.Code!=403{t.Fatal("browser-origin audit")}
 req=httptest.NewRequest("GET","/v1/retention/audit",nil);req.Header.Set("Authorization","Bearer "+m.cfg.AdminToken);res=httptest.NewRecorder();m.handler().ServeHTTP(res,req)
 if res.Code!=200{t.Fatal("audit HTTP",res.Code)}
 for _,x:=range []string{"SYNTHETIC-PRIVATE-NAME","PRIVATE-RESULT","private-class","12345678",m.cfg.AdminToken}{if strings.Contains(res.Body.String(),x){t.Fatal("privacy exposure")}}
 after,_:=json.Marshal(m.data);if !bytes.Equal(before,after){t.Fatal("audit mutated state")}
 m.data.Rooms["r"]=Room{ID:"r",Complete:true,Quarantined:true,ResultID:"missing"}
 v=m.retentionAudit();if v.UnverifiedCompleted!=1||v.Quarantined!=1||v.LocalReviewReady{t.Fatal("missing result or quarantine accepted")}
 m.data.Rooms=map[string]Room{};m.data.Results=map[string]Result{};m.data.BoardReceipts=map[string]BoardReceipt{};m.pairing=nil;m.storageFault=true
 if m.retentionAudit().LocalReviewReady{t.Fatal("storage fault ignored")}
}
