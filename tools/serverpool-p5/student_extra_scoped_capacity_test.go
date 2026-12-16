//go:build extrascoped

package main
import("strings";"testing")
func TestStudentPreparationExtraScopedCapacityAndSession(t *testing.T){
 for _,x:=range []struct{game,id string;seats int}{{stairsGame,"stairs",22},{fishGame,"shop",4},{danceGame,"dance",2}}{
  if frozenGameID(x.game)!=x.id||!studentScopedCapacity(x.game,x.seats){t.Fatal(x)}
  a:=scopedAdmission{School:"school1",Class:"class1",Members:[]scopedStudent{{StudentID:"s1",AttemptID:"a1",RequestID:strings.Repeat("a",48),Name:"가상",Number:3},{StudentID:"s2",AttemptID:"a2",RequestID:strings.Repeat("b",48),Name:"가상",Number:25}}};a.RosterDigest=scopedDigest(a.Members)
  session:=strings.Repeat("c",48);r:=Room{Game:x.game,Seats:2,ServerBoot:"boot",ServerEpoch:"epoch",Binding:&GameBinding{GameSessionID:session,SetupDigest:strings.Repeat("d",64)},StudentGate:&studentResultGate{Admission:&a}}
  if !validScoped(r,a){t.Fatal("valid two-seat roster",x)}
  p:=studentPreparation{RoomRevision:1,PolicyRevision:"policy",RosterDigest:a.RosterDigest,HostBoot:r.ServerBoot,HostEpoch:r.ServerEpoch,GameSessionID:session,SetupDigest:r.Binding.SetupDigest,ExpiresAt:10000,Seats:[]preparationSeat{{AttemptID:"a1",AdmissionID:strings.Repeat("1",48),SessionID:session},{AttemptID:"a2",AdmissionID:strings.Repeat("2",48),SessionID:session}}}
  if !validStudentPreparation(r,p){t.Fatal("valid exact session",x)}
  p.Seats[0].SessionID=strings.Repeat("e",48);if validStudentPreparation(r,p){t.Fatal("foreign session accepted",x)}
  if scopedSessionMatches(r,scopedSeatReply{SessionID:session,ClassSessionID:"foreign"}){t.Fatal("foreign class session")}
 }
 if studentScopedCapacity(fishGame,3)||studentScopedCapacity(danceGame,4)||studentScopedCapacity(stairsGame,23){t.Fatal("capacity leak")}
}
