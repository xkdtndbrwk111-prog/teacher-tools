package main
import("testing";"net/http";"net/http/httptest";"encoding/json";"strings";"io")

// Teacher "replace board": second board for the same class (2026-12-18 field failure).
func TestBoardReplaceRevokesThenIssuesCode(t *testing.T){
 m,_,_:=fixtureMain(t);old,next:=strings.Repeat("a",48),strings.Repeat("c",48);tok:=strings.Repeat("b",64)
 m.data.Boards[old]=BoardBinding{old,"class-1","1반",boardHash(tok)}
 // Without replace: unchanged one-board-per-class refusal at approve (phone A11-P01).
 code,e:=m.openBoardPairing("class-1","1반",false);if e!=nil{t.Fatal(e)}
 rid,_,e:=m.requestBoardPairing(code,next);if e!=nil{t.Fatal(e)}
 if e=m.approveBoardPairing(rid,next,"class-1");e==nil||e.Error()!="revoke existing binding before changing class"{t.Fatal("second board approved without replace",e)}
 if _,e=m.authenticateBoard(old,tok);e!=nil{t.Fatal("old board lost without replace")}
 // Unsettled room: replace refused with the existing A11-P02 text; old board and pending request kept.
 room:=strings.Repeat("d",48);m.data.Rooms[room]=Room{ID:room,Active:true,BoardRoom:&BoardRoom{HostBoardID:old}}
 if _,e=m.openBoardPairing("class-1","1반",true);e==nil||e.Error()!="existing board history or unsettled room"{t.Fatal("unsettled replace",e)}
 if _,e=m.authenticateBoard(old,tok);e!=nil{t.Fatal("old credential revoked despite unsettled room")}
 if m.pairing==nil||m.pairing.RequestID!=rid{t.Fatal("refused replace changed pairing state")}
 delete(m.data.Rooms,room)
 // Invalid scope never revokes.
 if _,e=m.openBoardPairing("bad id!","1반",true);e==nil||e.Error()!="invalid pairing scope"{t.Fatal("invalid scope",e)}
 if _,e=m.authenticateBoard(old,tok);e!=nil{t.Fatal("revoked on invalid scope")}
 // Replace: old token dead, stale request cancelled, new board pairs through the unchanged approve/claim.
 code,e=m.openBoardPairing("class-1","1반",true);if e!=nil||len(code)!=8{t.Fatal("replace open",e)}
 if _,e=m.authenticateBoard(old,tok);e==nil{t.Fatal("old board still authenticates after replace")}
 if e=m.approveBoardPairing(rid,next,"class-1");e==nil{t.Fatal("stale request survived replace")}
 rid,claim,e:=m.requestBoardPairing(code,next);if e!=nil{t.Fatal(e)}
 if e=m.approveBoardPairing(rid,next,"class-1");e!=nil{t.Fatal(e)}
 token,b,e:=m.claimBoardPairing(rid,claim);if e!=nil||b.BoardID!=next{t.Fatal("claim",e)}
 if _,e=m.authenticateBoard(next,token);e!=nil{t.Fatal(e)}
 // Replace with no bound board for another class is a plain code issue; other classes untouched.
 if _,e=m.openBoardPairing("class-2","2반",true);e!=nil{t.Fatal(e)}
 if _,e=m.authenticateBoard(next,token);e!=nil{t.Fatal("replace touched another class")}
}

// Exact 409 bodies the phone maps to A11-P01..P04 (PoolAdminHttp.pairingCode).
func TestBoardPairingErrorBodiesForPhoneCodes(t *testing.T){
 m,_,_:=fixtureMain(t);admin:=httptest.NewServer(m.handler());defer admin.Close()
 local:=func(path,body string)(int,string){
  q,_:=http.NewRequest("POST",admin.URL+path,strings.NewReader(body));q.Header.Set("Authorization","Bearer "+m.cfg.AdminToken);q.Header.Set("Content-Type","application/json")
  r,e:=admin.Client().Do(q);if e!=nil{t.Fatal(e)};defer r.Body.Close();raw,_:=io.ReadAll(r.Body);return r.StatusCode,strings.TrimSpace(string(raw))
 }
 old,next:=strings.Repeat("a",48),strings.Repeat("c",48);m.data.Boards[old]=BoardBinding{old,"class-1","1반",boardHash(strings.Repeat("b",64))}
 if st,b:=local("/v1/board/pair/pending",`{}`);st!=409||b!=`{"error":"no pending pairing"}`{t.Fatal("P03 pending",st,b)}
 if st,b:=local("/v1/board/pair/open",`{"classId":"bad id!","classLabel":"1반","replace":true}`);st!=409||b!=`{"error":"invalid pairing scope"}`{t.Fatal("P04",st,b)}
 st,b:=local("/v1/board/pair/open",`{"classId":"class-1","classLabel":"1반"}`);if st!=200{t.Fatal(st,b)}
 var v map[string]any;_ = json.Unmarshal([]byte(b),&v);rid,_,e:=m.requestBoardPairing(v["code"].(string),next);if e!=nil{t.Fatal(e)}
 ap,_:=json.Marshal(map[string]string{"requestId":rid,"boardId":next,"classId":"class-1"})
 if st,b:=local("/v1/board/pair/approve",string(ap));st!=409||b!=`{"error":"revoke existing binding before changing class"}`{t.Fatal("P01",st,b)}
 if st,b:=local("/v1/board/pair/approve",`{"requestId":"`+strings.Repeat("e",48)+`","boardId":"`+next+`","classId":"class-1"}`);st!=409||b!=`{"error":"pairing unavailable"}`{t.Fatal("P03 approve",st,b)}
 room:=strings.Repeat("d",48);m.data.Rooms[room]=Room{ID:room,Active:true,BoardRoom:&BoardRoom{HostBoardID:old}}
 if st,b:=local("/v1/board/pair/open",`{"classId":"class-1","classLabel":"1반","replace":true}`);st!=409||b!=`{"error":"existing board history or unsettled room"}`{t.Fatal("P02",st,b)}
 delete(m.data.Rooms,room)
 if st,b:=local("/v1/board/pair/open",`{"classId":"class-1","classLabel":"1반","replace":true}`);st!=200||!strings.Contains(b,`"code"`){t.Fatal("replace route",st,b)}
 if _,e:=m.authenticateBoard(old,strings.Repeat("b",64));e==nil{t.Fatal("replace route kept old board")}
 if st,_:=local("/v1/board/pair/open",`{"classId":"class-1","classLabel":"1반","replace":"yes"}`);st!=400{t.Fatal("non-bool replace accepted",st)}
}
