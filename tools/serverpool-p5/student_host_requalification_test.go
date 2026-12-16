package main
import(
 "bytes"
 "strings"
 "testing"
)
func TestStudentAbortHostRequalification(t *testing.T){
 m,path,cfg,addr,room:=setupPreparation(t);now:=m.now().UnixMilli()
 if e:=m.prepareStudentAdmission(room,4,"policy1",now+60000,true);e!=nil{t.Fatal(e)}
 for _,x:=range []string{"1","2"}{if e:=m.recordStudentConsent(room,prepPrincipal("s"+x),"a"+x,"r"+x,4,true);e!=nil{t.Fatal(e)}}
 tx,dispatch,e:=m.beginStudentCharge(room,4,"policy1",3,now+20000,now+50000,now+10000,true);if e!=nil||!dispatch{t.Fatal(e)}
 r:=m.data.Rooms[room];proof:=studentAbortProof{EvidenceID:"abort-proof",EvidenceDigest:strings.Repeat("a",64),MatchID:"match1",TxID:tx.TxID,HostBoot:r.ServerBoot,HostEpoch:r.ServerEpoch,GameSessionID:r.Binding.GameSessionID,SetupDigest:r.Binding.SetupDigest,Outcome:"confirmed-not-started"}
 if e=m.beginStudentAbort(room,proof,true);e!=nil{t.Fatal(e)}
 replacement,ident:=fixtureServer(t,bytes.Repeat([]byte{42},32));defer replacement.Close();ident.Boot=strings.Repeat("b",48)
 nextAddr:=strings.TrimPrefix(replacement.URL,"http://")
 if e=m.discover("s1",nextAddr);e!=nil{t.Fatal(e)}
 s:=m.sessions["s1"]
 p:=studentHostRequalification{EvidenceID:"rearm-proof",EvidenceDigest:strings.Repeat("c",64),AbortEvidenceDigest:proof.EvidenceDigest,ReceiptID:"receipt1",RoomID:room,Server:"s1",MatchID:proof.MatchID,TxID:tx.TxID,OldBoot:proof.HostBoot,OldEpoch:proof.HostEpoch,NewBoot:s.Boot,NewEpoch:s.Epoch}
 verifies:=0;verify:=func(r Room,s Session,x studentHostRequalification)bool{verifies++;return x==p&&s.Boot==p.NewBoot&&s.Epoch==p.NewEpoch}
 if e=m.recordStudentHostRequalification(room,p,verify);e==nil||verifies!=0{t.Fatal("before refund accepted",e)}
 r=m.data.Rooms[room]
 v:=studentBoardCharge{State:"not-charged",MatchID:proof.MatchID,TxID:tx.TxID,ReceiptID:p.ReceiptID,RosterDigest:r.StudentGate.Admission.RosterDigest,PolicyRevision:"policy1",Participants:2,Fee:3}
 if e=m.confirmStudentAbort(room,proof,v);e!=nil{t.Fatal(e)}
 if e=m.recordStudentHostRequalification(room,p,nil);e==nil{t.Fatal("missing verifier")}
 bad:=p;bad.NewBoot=bad.OldBoot;if e=m.recordStudentHostRequalification(room,bad,verify);e==nil||verifies!=0{t.Fatal("old boot accepted")}
 bad=p;bad.TxID="wrong";if e=m.recordStudentHostRequalification(room,bad,verify);e==nil||verifies!=0{t.Fatal("wrong transaction")}
 bad=p;bad.NewEpoch=strings.Repeat("d",64);if e=m.recordStudentHostRequalification(room,bad,verify);e==nil||verifies!=0{t.Fatal("wrong epoch")}
 if e=m.recordStudentHostRequalification(room,p,func(Room,Session,studentHostRequalification)bool{return false});e==nil{t.Fatal("unverified proof")}
 if e=m.recordStudentHostRequalification(room,p,verify);e!=nil||verifies!=1{t.Fatal("verified record",e)}
 if e=m.recordStudentHostRequalification(room,p,verify);e!=nil||verifies!=2{t.Fatal("repeat",e)}
 m,e=openMain(path,cfg);if e!=nil{t.Fatal(e)}
 if e=m.discover("s1",nextAddr);e!=nil{t.Fatal(e)}
 r=m.data.Rooms[room]
 if r.StudentGate.Abort.Requalification==nil||*r.StudentGate.Abort.Requalification!=p||!r.Quarantined||m.eligibleLocked("s1"){t.Fatal("lost record or unsafe release")}
 if e=m.reserveStudent(Room{ID:strings.Repeat("7",48),Server:"s1",Game:boundGame,Seats:2},"match2",true);e==nil{t.Fatal("proof alone released host")}
 activation:=studentHostActivation{EvidenceID:"activate-proof",EvidenceDigest:strings.Repeat("e",64),RequalificationDigest:p.EvidenceDigest}
 approve:=func(r Room,s Session,a studentHostActivation)bool{return a==activation&&s.Boot==p.NewBoot&&s.Epoch==p.NewEpoch}
 if e=m.activateStudentHost(room,activation,nil);e==nil{t.Fatal("missing activation verifier")}
 badActivation:=activation;badActivation.RequalificationDigest=strings.Repeat("f",64)
 if e=m.activateStudentHost(room,badActivation,approve);e==nil{t.Fatal("wrong requalification")}
 if e=m.activateStudentHost(room,activation,func(Room,Session,studentHostActivation)bool{return false});e==nil{t.Fatal("unverified activation")}
 if e=m.activateStudentHost(room,activation,approve);e!=nil{t.Fatal("activate",e)}
 if e=m.activateStudentHost(room,activation,approve);e!=nil{t.Fatal("repeat activation",e)}
 m,e=openMain(path,cfg);if e!=nil{t.Fatal(e)}
 if m.eligibleLocked("s1"){t.Fatal("offline replacement eligible")}
 if e=m.discover("s1",nextAddr);e!=nil{t.Fatal(e)}
 if !m.eligibleLocked("s1"){t.Fatal("replacement blocked")}
 old:=m.data.Rooms[room];if !old.Quarantined||old.Complete||old.StudentGate.Abort.ReceiptID!=p.ReceiptID{t.Fatal("historical record changed")}
 if e=m.reserveStudent(Room{ID:room,Server:"s1",Game:boundGame,Seats:2},"match1",true);e==nil{t.Fatal("old room reused")}
 nextRoom:=strings.Repeat("7",48)
 if e=m.reserveStudent(Room{ID:nextRoom,Server:"s1",Game:boundGame,Seats:2},"match2",true);e!=nil{t.Fatal("new reserve",e)}
 if m.data.Rooms[nextRoom].ServerBoot!=p.NewBoot{t.Fatal("wrong successor")}
 if e=m.reserveStudent(Room{ID:strings.Repeat("8",48),Server:"s1",Game:boundGame,Seats:2},"match3",true);e==nil{t.Fatal("second reservation accepted")}
 if e=m.discover("s1",addr);e!=nil{t.Fatal(e)}
 if e=m.recordStudentHostRequalification(room,p,verify);e==nil||m.eligibleLocked("s1"){t.Fatal("old host replay accepted")}
 if e=m.activateStudentHost(room,activation,approve);e==nil{t.Fatal("old host activation accepted")}
}
