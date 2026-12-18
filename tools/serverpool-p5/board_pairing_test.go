package main
import("testing";"strings";"os";"bytes";"time";"sync")
func TestBoardPairingApprovalClaimRestartAndRevoke(t *testing.T){
 m,_,path:=fixtureMain(t);id:=strings.Repeat("a",48)
 code,e:=m.startBoardPairing("class-1","5학년 1반");if e!=nil||len(code)!=8{t.Fatal("open",e)}
 rid,claim,e:=m.requestBoardPairing(code,id);if e!=nil{t.Fatal(e)}
 if _,_,e=m.requestBoardPairing(code,id);e==nil{t.Fatal("code replay")}
 if _,_,e=m.claimBoardPairing(rid,claim);e==nil{t.Fatal("claim before approval")}
 if e=m.approveBoardPairing(rid,id,"class-2");e==nil{t.Fatal("wrong class approved")}
 if e=m.approveBoardPairing(rid,id,"class-1");e!=nil{t.Fatal(e)}
 if _,_,e=m.claimBoardPairing(rid,strings.Repeat("b",64));e==nil{t.Fatal("wrong claim accepted")}
 token,b,e:=m.claimBoardPairing(rid,claim);if e!=nil||b.ClassID!="class-1"||b.TokenHash!=""{t.Fatal("claim",e)}
 if _,_,e=m.claimBoardPairing(rid,claim);e==nil{t.Fatal("claim replay")}
 raw,_:=os.ReadFile(path);if bytes.Contains(raw,[]byte(token))||bytes.Contains(raw,[]byte(claim)){t.Fatal("plaintext secret persisted")}
 n,e:=openMain(path,m.cfg);if e!=nil{t.Fatal(e)}
 if _,e=n.authenticateBoard(id,token);e!=nil{t.Fatal("restart lost binding",e)}
 if _,e=n.authenticateBoard(strings.Repeat("c",48),token);e==nil{t.Fatal("cross board token accepted")}
 code,e=n.startBoardPairing("class-1","5학년 1반");if e!=nil{t.Fatal(e)}
 rid,claim,e=n.requestBoardPairing(code,strings.Repeat("c",48));if e!=nil{t.Fatal(e)}
 if e=n.approveBoardPairing(rid,strings.Repeat("c",48),"class-1");e==nil{t.Fatal("class takeover accepted")}
 if e=n.revokeBoard(id);e!=nil{t.Fatal(e)}
 if _,e=n.authenticateBoard(id,token);e==nil{t.Fatal("revoked token accepted")}
}
func TestBoardPairingExpiryAttemptsAndConcurrentClaim(t *testing.T){
 m,_,_:=fixtureMain(t);id:=strings.Repeat("a",48);now:=m.now();m.now=func()time.Time{return now}
 code,_:=m.startBoardPairing("class-1","1반");now=now.Add(121*time.Second)
 if _,_,e:=m.requestBoardPairing(code,id);e==nil{t.Fatal("expired code accepted")}
 code,_=m.startBoardPairing("class-1","1반")
 for i:=0;i<5;i++{if _,_,e:=m.requestBoardPairing("wrong",id);e==nil{t.Fatal("bad code accepted")}}
 if _,_,e:=m.requestBoardPairing(code,id);e==nil{t.Fatal("attempt limit bypass")}
 code,_=m.startBoardPairing("class-1","1반");rid,claim,e:=m.requestBoardPairing(code,id);if e!=nil{t.Fatal(e)}
 if e=m.approveBoardPairing(rid,id,"class-1");e!=nil{t.Fatal(e)}
 var wg sync.WaitGroup;success:=make(chan bool,8)
 for i:=0;i<8;i++{wg.Add(1);go func(){defer wg.Done();_,_,e:=m.claimBoardPairing(rid,claim);success<-e==nil}()};wg.Wait();close(success)
 n:=0;for ok:=range success{if ok{n++}};if n!=1{t.Fatalf("claims=%d",n)}
}
