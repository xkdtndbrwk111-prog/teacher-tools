package main
import("testing";"strings")
func TestBoardRotationClaimRechecksUnsettledState(t *testing.T){
 m,_,_:=fixtureMain(t);id:=strings.Repeat("a",48);tok:=strings.Repeat("b",64)
 m.data.Boards[id]=BoardBinding{id,"class-1","1반",boardHash(tok)}
 code,e:=m.startBoardPairing("class-1","1반");if e!=nil{t.Fatal(e)}
 rid,claim,e:=m.requestBoardPairing(code,id);if e!=nil{t.Fatal(e)}
 if e=m.approveBoardPairing(rid,id,"class-1");e!=nil{t.Fatal(e)}
 room:=strings.Repeat("c",48)
 m.data.Rooms[room]=Room{ID:room,Active:true,BoardRoom:&BoardRoom{HostBoardID:id}}
 if _,_,e=m.claimBoardPairing(rid,claim);e==nil{t.Fatal("rotated after new active room")}
 if _,e=m.authenticateBoard(id,tok);e!=nil{t.Fatal("old credential lost")}
 if e=m.revokeBoard(id);e==nil{t.Fatal("active room revoked")}
 delete(m.data.Rooms,room)
 if e=m.revokeBoard(id);e!=nil{t.Fatal(e)}
 if _,_,e=m.claimBoardPairing(rid,claim);e==nil{t.Fatal("stale pairing survived")}
}
