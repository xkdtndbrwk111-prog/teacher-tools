package main
import("encoding/json";"io";"net/http";"net/http/httptest";"strings";"testing";"time")

// USB auto-pairing (PC "등록" -> phone "승인"), core rules.
func TestUSBPairingApproveRejectExpiryBusy(t *testing.T){
 m,_,_:=fixtureMain(t);a,b:=strings.Repeat("a",48),strings.Repeat("c",48)
 rid,claim,e:=m.requestUSBBoardPairing(a);if e!=nil||!hex48(rid)||!hex64(claim){t.Fatal("request",e)}
 if s:=m.usbBoardPairingState(rid);s!="waiting-phone"{t.Fatal(s)}
 if e=m.attestUSBBoardPairing(rid);e!=nil{t.Fatal(e)}
 // One window at a time: a second board (or the same board again) is refused while pending.
 if _,_,e=m.requestUSBBoardPairing(b);e==nil||e.Error()!="pairing busy"{t.Fatal("second request accepted",e)}
 if _,_,e=m.requestUSBBoardPairing(a);e==nil{t.Fatal("repeat request accepted")}
 if _,_,e=m.requestUSBBoardPairing("not-hex");e==nil{t.Fatal("bad identity")}
 // Nothing is auto-approved: claim before the phone approves fails.
 if _,_,e=m.claimBoardPairing(rid,claim);e==nil{t.Fatal("claim without phone approval")}
 // Pending is visible to the phone with its origin.
 raw,e:=m.pendingBoardPairing();if e!=nil||!strings.Contains(string(raw),`"origin":"usb-loopback"`){t.Fatal("pending",string(raw),e)}
 // Reject: board sees rejected, cannot claim, the phone sees nothing pending, a new request may follow.
 if e=m.rejectUSBBoardPairing(strings.Repeat("9",48));e==nil{t.Fatal("reject unknown id")}
 if e=m.rejectUSBBoardPairing(rid);e!=nil{t.Fatal(e)}
 if s:=m.usbBoardPairingState(rid);s!="rejected"{t.Fatal(s)}
 if _,_,e=m.claimBoardPairing(rid,claim);e==nil{t.Fatal("claim after reject")}
 if e=m.approveUSBBoardPairing(rid,"class-1","1반",false);e==nil||e.Error()!="pairing unavailable"{t.Fatal("approve after reject",e)}
 if _,e=m.pendingBoardPairing();e==nil{t.Fatal("rejected still pending")}
 rid,claim,e=m.requestUSBBoardPairing(a);if e!=nil{t.Fatal("request after reject",e)};m.attestUSBBoardPairing(rid)
 // Expiry (2 min): board sees expired, approve and claim fail, a new request may follow.
 base:=m.now;m.now=func()time.Time{return base().Add(usbPairTTL+time.Second)}
 if s:=m.usbBoardPairingState(rid);s!="expired"{t.Fatal(s)}
 if e=m.approveUSBBoardPairing(rid,"class-1","1반",false);e==nil{t.Fatal("approve after expiry")}
 rid,claim,e=m.requestUSBBoardPairing(a);if e!=nil{t.Fatal("request after expiry",e)}
 if e=m.approveUSBBoardPairing(rid,"class-1","1반",false);e==nil{t.Fatal("unattested approved")}
 if e=m.attestUSBBoardPairing(rid);e!=nil{t.Fatal(e)}
 // Approve -> claim through the unchanged claim path.
 if e=m.approveUSBBoardPairing(rid,"bad id!","1반",false);e==nil||e.Error()!="invalid pairing scope"{t.Fatal(e)}
 if e=m.approveUSBBoardPairing(rid,"class-1","1반",false);e!=nil{t.Fatal(e)}
 if s:=m.usbBoardPairingState(rid);s!="approved"{t.Fatal(s)}
 if e=m.rejectUSBBoardPairing(rid);e==nil{t.Fatal("reject after approve")}
 if _,_,e=m.claimBoardPairing(rid,strings.Repeat("0",64));e==nil{t.Fatal("claim with a wrong secret")}
 token,bb,e:=m.claimBoardPairing(rid,claim);if e!=nil||bb.BoardID!=a||bb.ClassID!="class-1"{t.Fatal("claim",e)}
 if _,e=m.authenticateBoard(a,token);e!=nil{t.Fatal(e)}
 if s:=m.usbBoardPairingState(rid);s!="expired"{t.Fatal("claimed window still answers",s)}
}

// The 8-digit code flow (admin fallback) and the USB flow never answer each other.
func TestUSBPairingAndCodeFlowAreSeparate(t *testing.T){
 m,_,_:=fixtureMain(t);a:=strings.Repeat("a",48)
 code,e:=m.openBoardPairing("class-1","1반",false);if e!=nil{t.Fatal(e)}
 if _,_,e=m.requestUSBBoardPairing(a);e==nil||e.Error()!="pairing busy"{t.Fatal("USB request during a live code window",e)}
 m.pairing=nil
 rid,_,e:=m.requestUSBBoardPairing(a);if e!=nil{t.Fatal(e)}
 if _,_,e=m.requestBoardPairing("",a);e==nil{t.Fatal("empty code matched the USB window")}
 if _,_,e=m.requestBoardPairing(code,a);e==nil{t.Fatal("old code matched the USB window")}
 if e=m.approveBoardPairing(rid,a,"");e==nil{t.Fatal("code-path approve answered the USB window")}
 if e=m.approveBoardPairing(rid,a,"class-1");e==nil{t.Fatal("code-path approve answered the USB window")}
 // A code window cannot be approved through the USB approve route.
 m.pairing=nil;code,_=m.openBoardPairing("class-1","1반",false)
 crid,_,e:=m.requestBoardPairing(code,a);if e!=nil{t.Fatal(e)}
 if e=m.approveUSBBoardPairing(crid,"class-1","1반",false);e==nil{t.Fatal("USB approve answered a code window")}
 if e=m.rejectUSBBoardPairing(crid);e==nil{t.Fatal("USB reject answered a code window")}
}

// Class already has a board: replace reuses revokeBoard and its unsettled guard (field A11-P01).
func TestUSBPairingReplaceAndUnsettled(t *testing.T){
 m,_,_:=fixtureMain(t);old,next:=strings.Repeat("a",48),strings.Repeat("c",48);tok:=strings.Repeat("b",64)
 m.data.Boards[old]=BoardBinding{old,"class-1","1반",boardHash(tok)}
 rid,claim,e:=m.requestUSBBoardPairing(next);if e!=nil{t.Fatal(e)};m.attestUSBBoardPairing(rid)
 if e=m.approveUSBBoardPairing(rid,"class-1","1반",false);e==nil||e.Error()!="revoke existing binding before changing class"{t.Fatal("second board approved without replace",e)}
 if _,e=m.authenticateBoard(old,tok);e!=nil{t.Fatal("old board lost without replace")}
 room:=strings.Repeat("d",48);m.data.Rooms[room]=Room{ID:room,Active:true,BoardRoom:&BoardRoom{HostBoardID:old}}
 if e=m.approveUSBBoardPairing(rid,"class-1","1반",true);e==nil||e.Error()!="existing board history or unsettled room"{t.Fatal("unsettled replace",e)}
 if _,e=m.authenticateBoard(old,tok);e!=nil{t.Fatal("old credential revoked despite unsettled room")}
 if s:=m.usbBoardPairingState(rid);s!="waiting-phone"{t.Fatal("refused replace changed the request",s)}
 delete(m.data.Rooms,room)
 if e=m.approveUSBBoardPairing(rid,"class-1","1반",true);e!=nil{t.Fatal(e)}
 if _,e=m.authenticateBoard(old,tok);e==nil{t.Fatal("old board still authenticates after replace")}
 token,b,e:=m.claimBoardPairing(rid,claim);if e!=nil||b.BoardID!=next{t.Fatal("claim",e)}
 if _,e=m.authenticateBoard(next,token);e!=nil{t.Fatal(e)}
 // Re-pairing the same board for the same class (token lost) needs no replace.
 rid,claim,e=m.requestUSBBoardPairing(next);if e!=nil{t.Fatal(e)};m.attestUSBBoardPairing(rid)
 if e=m.approveUSBBoardPairing(rid,"class-1","1반",false);e!=nil{t.Fatal("same board re-pair",e)}
 if _,_,e=m.claimBoardPairing(rid,claim);e!=nil{t.Fatal(e)}
 if _,e=m.authenticateBoard(next,token);e==nil{t.Fatal("old token survived re-pair")}
}

// HTTP: only the fenced USB loopback listener routes it; LAN (dual) and legacy handlers refuse.
// Admin bodies are the exact strings the phone maps to A11 codes.
func TestUSBPairingHTTPRoutes(t *testing.T){
 m,_,_:=fixtureMain(t)
 s:=&boardService{m:m,cfg:boardConfig{Bind:"192.168.1.2:28864",USBLoopback:true,DualTransport:true},clients:make(chan struct{},16)}
 usb:=httptest.NewTLSServer(s.fencedUSBHandler());defer usb.Close()
 lan:=httptest.NewTLSServer(s.lanBoardHandler());defer lan.Close()
 legacy:=httptest.NewTLSServer((&boardService{m:m,cfg:boardConfig{Bind:"192.168.1.2:28864"},clients:make(chan struct{},16)}).handler());defer legacy.Close()
 admin:=httptest.NewServer(m.handler());defer admin.Close()
 call:=func(server *httptest.Server,method,path,body string)(int,string){
  t.Helper();q,_:=http.NewRequest(method,server.URL+path,strings.NewReader(body));q.Host="192.168.1.2:28864"
  if body!=""{q.Header.Set("Content-Type","application/json")}
  r,e:=server.Client().Do(q);if e!=nil{t.Fatal(e)};defer r.Body.Close();raw,_:=io.ReadAll(r.Body);return r.StatusCode,strings.TrimSpace(string(raw))
 }
 local:=func(path,body string)(int,string){
  q,_:=http.NewRequest("POST",admin.URL+path,strings.NewReader(body));q.Header.Set("Authorization","Bearer "+m.cfg.AdminToken);q.Header.Set("Content-Type","application/json")
  r,e:=admin.Client().Do(q);if e!=nil{t.Fatal(e)};defer r.Body.Close();raw,_:=io.ReadAll(r.Body);return r.StatusCode,strings.TrimSpace(string(raw))
 }
 req:=`{"boardId":"`+strings.Repeat("a",48)+`"}`
 if st,_:=call(lan,"POST","/board/v1/pair/usb-request",req);st!=403{t.Fatal("LAN listener routed usb-request",st)}
 if st,_:=call(legacy,"POST","/board/v1/pair/usb-request",req);st!=404{t.Fatal("non-dual handler routed usb-request",st)}
 if st,_:=call(usb,"POST","/board/v1/pair/usb-request",`{"boardId":"x"}`);st!=403{t.Fatal("bad identity",st)}
 if st,_:=call(usb,"POST","/board/v1/pair/usb-request",`{"boardId":"`+strings.Repeat("a",48)+`","extra":1}`);st!=400{t.Fatal("extra field",st)}
 st,body:=call(usb,"POST","/board/v1/pair/usb-request",req);if st!=200{t.Fatal(st,body)}
 var got struct{RequestID,Claim,State string;ExpiresIn int `json:"expiresIn"`}
 if json.Unmarshal([]byte(body),&got)!=nil||!hex48(got.RequestID)||!hex64(got.Claim)||got.State!="waiting-phone"||got.ExpiresIn!=120{t.Fatal(body)}
 if st,body=local("/v1/board/pair/usb-attest",`{"requestId":"`+strings.Repeat("9",48)+`"}`);st!=409||body!=`{"error":"pairing unavailable"}`{t.Fatal("attest unknown",st,body)}
 if st,body=local("/v1/board/pair/usb-attest",`{"requestId":"`+got.RequestID+`"}`);st!=200{t.Fatal("attest",st,body)}
 if st,body=call(usb,"POST","/board/v1/pair/usb-request",`{"boardId":"`+strings.Repeat("c",48)+`"}`);st!=409||body!="pairing busy"{t.Fatal("second request",st,body)}
 if st,body=call(usb,"GET","/board/v1/pair/usb-request/"+got.RequestID,"");st!=200||body!=`{"state":"waiting-phone"}`{t.Fatal(st,body)}
 if st,_=call(lan,"GET","/board/v1/pair/usb-request/"+got.RequestID,"");st!=403{t.Fatal("LAN status",st)}
 if st,_=call(usb,"GET","/board/v1/pair/usb-request/zz","");st!=400{t.Fatal("bad id",st)}
 if st,body=call(usb,"GET","/board/v1/pair/usb-request/"+strings.Repeat("9",48),"");st!=200||body!=`{"state":"expired"}`{t.Fatal("unknown id",st,body)}
 // Phone approve (admin API): exact A11 bodies.
 if st,body=local("/v1/board/pair/usb-approve",`{"requestId":"`+strings.Repeat("9",48)+`","classId":"class-1","classLabel":"1반","replace":false}`);st!=409||body!=`{"error":"pairing unavailable"}`{t.Fatal(st,body)}
 if st,body=local("/v1/board/pair/usb-approve",`{"requestId":"`+got.RequestID+`","classId":"class-1","classLabel":"1반","replace":false}`);st!=200{t.Fatal(st,body)}
 if st,body=call(usb,"GET","/board/v1/pair/usb-request/"+got.RequestID,"");body!=`{"state":"approved"}`{t.Fatal(st,body)}
 if st,body=call(usb,"POST","/board/v1/pair/claim",`{"requestId":"`+got.RequestID+`","claim":"`+got.Claim+`"}`);st!=200||!strings.Contains(body,`"token":"`){t.Fatal("claim",st,body)}
 // Second class board without replace -> A11-P01 body; reject route.
 st,body=call(usb,"POST","/board/v1/pair/usb-request",`{"boardId":"`+strings.Repeat("c",48)+`"}`);if st!=200{t.Fatal(st,body)};json.Unmarshal([]byte(body),&got)
 if st,body=local("/v1/board/pair/usb-attest",`{"requestId":"`+got.RequestID+`"}`);st!=200{t.Fatal("attest",st,body)}
 if st,body=local("/v1/board/pair/usb-approve",`{"requestId":"`+got.RequestID+`","classId":"class-1","classLabel":"1반","replace":false}`);st!=409||body!=`{"error":"revoke existing binding before changing class"}`{t.Fatal(st,body)}
 if st,body=local("/v1/board/pair/usb-reject",`{"requestId":"`+got.RequestID+`"}`);st!=200{t.Fatal(st,body)}
 if st,body=call(usb,"GET","/board/v1/pair/usb-request/"+got.RequestID,"");body!=`{"state":"rejected"}`{t.Fatal(st,body)}
 if st,_=call(usb,"POST","/board/v1/pair/claim",`{"requestId":"`+got.RequestID+`","claim":"`+got.Claim+`"}`);st!=403{t.Fatal("claim after reject",st)}
}

// Shell-origin attestation (PO 2026-12-20): only attested requests can be approved
// or shown; an unattested one never blocks the real PC and expires after the grace.
func TestUSBPairingAttestation(t *testing.T){
 m,_,_:=fixtureMain(t);a,c:=strings.Repeat("a",48),strings.Repeat("c",48)
 hostile,_,e:=m.requestUSBBoardPairing(c);if e!=nil{t.Fatal(e)}
 raw,e:=m.pendingBoardPairing();if e!=nil||!strings.Contains(string(raw),`"attested":false`){t.Fatal("pending",string(raw),e)}
 if e=m.approveUSBBoardPairing(hostile,"class-1","1반",false);e==nil||e.Error()!="pairing unavailable"{t.Fatal("unattested approved",e)}
 // The real PC is not blocked: its request replaces the unattested one.
 real,claim,e:=m.requestUSBBoardPairing(a);if e!=nil{t.Fatal("unattested request blocked the real PC",e)}
 if s:=m.usbBoardPairingState(hostile);s!="expired"{t.Fatal(s)}
 if e=m.attestUSBBoardPairing(hostile);e==nil{t.Fatal("attest of a replaced id")}
 if e=m.attestUSBBoardPairing("zz");e==nil{t.Fatal("attest of a bad id")}
 if e=m.attestUSBBoardPairing(real);e!=nil{t.Fatal(e)}
 if e=m.attestUSBBoardPairing(real);e!=nil{t.Fatal("attest not idempotent",e)}
 raw,_=m.pendingBoardPairing();if !strings.Contains(string(raw),`"attested":true`)||!strings.Contains(string(raw),real){t.Fatal(string(raw))}
 // Once attested, a hostile request is refused and cannot displace it.
 if _,_,e=m.requestUSBBoardPairing(c);e==nil||e.Error()!="pairing busy"{t.Fatal("attested request displaced",e)}
 // Unattested expiry after the grace; attested lives the full 2 min.
 base:=m.now
 m.now=func()time.Time{return base().Add(usbAttestGrace+time.Second)}
 if s:=m.usbBoardPairingState(real);s!="waiting-phone"{t.Fatal("attested expired at grace",s)}
 m.now=base;m.pairing=nil
 late,_,_:=m.requestUSBBoardPairing(c)
 m.now=func()time.Time{return base().Add(usbAttestGrace+time.Second)}
 if s:=m.usbBoardPairingState(late);s!="expired"{t.Fatal("unattested outlived grace",s)}
 if e=m.attestUSBBoardPairing(late);e==nil{t.Fatal("late attest accepted")}
 if _,e=m.pendingBoardPairing();e==nil{t.Fatal("expired unattested still pending")}
 // Attest never answers a code window.
 m.now=base;m.pairing=nil;code,_:=m.openBoardPairing("class-1","1반",false)
 crid,_,e:=m.requestBoardPairing(code,a);if e!=nil{t.Fatal(e)}
 if e=m.attestUSBBoardPairing(crid);e==nil{t.Fatal("attest answered a code window")}
 _=claim
}
