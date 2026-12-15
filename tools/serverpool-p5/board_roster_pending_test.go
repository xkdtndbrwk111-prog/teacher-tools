package main
import("encoding/json";"testing")
func TestBoardRosterProjectionPendingFence(t *testing.T){
 roster:=&boardRosterSnapshot{"class-a",[]boardRosterSeat{{3,"가상"},{25,"가상"}}}
 r:=Room{BoardRoom:&BoardRoom{Roster:roster},Binding:&GameBinding{GameSessionID:"session",SetupDigest:"digest"}}
 var status boardHostStatus
 if json.Unmarshal([]byte(`{"sessionId":"session","reservation":{"setupDigest":"digest"}}`),&status)!=nil||status.Reservation==nil{t.Fatal("fixture")}
 for _,phase:=range []string{"reserved","result-pending","unavailable","waiting","countdown","playing","results"}{
  v:=&boardCurrentRoom{Phase:phase,Available:true}
  want:=phase=="waiting"||phase=="countdown"||phase=="playing"
  if (verifiedBoardRoster(v,r,true,status)!=nil)!=want{t.Fatal("phase fence",phase)}
  if verifiedBoardRoster(v,r,false,status)!=nil{t.Fatal("stale binding",phase)}
  v.Available=false;if verifiedBoardRoster(v,r,true,status)!=nil{t.Fatal("unavailable",phase)}
 }
 v:=&boardCurrentRoom{Phase:"results",Available:true,Final:&boardFinal{}}
 if verifiedBoardRoster(v,r,false,status)!=roster{t.Fatal("verified final lost roster")}
 v.Phase="result-pending";if verifiedBoardRoster(v,r,true,status)!=nil{t.Fatal("pending leaked roster even with final")}
}
