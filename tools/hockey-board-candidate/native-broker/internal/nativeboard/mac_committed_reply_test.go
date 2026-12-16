//go:build macstandin

package nativeboard

import (
 "encoding/json"
 "strings"
 "testing"
)
func TestMacCommittedReplySelector(t *testing.T){
 cred:=Credential{"192.168.1.2:28864",strings.Repeat("a",64),strings.Repeat("b",48),strings.Repeat("c",64),"class-a","Synthetic"}
 boot,session:=strings.Repeat("d",48),strings.Repeat("e",48)
 c,e:=newMinimalClient(cred,boot,session,[]byte(strings.Repeat("k",32)),&fixtureExchange{});if e!=nil{t.Fatal(e)}
 epoch:=uint64(2)
 q:=minimalRequest{Kind:"command",ID:strings.Repeat("1",48),Epoch:&epoch,Revision:1,Room:strings.Repeat("2",48),Command:strings.Repeat("3",48),Action:"setup"}
 receipt:=ReceiptState{P5Boot:boot,CommandID:q.Command,RoomID:q.Room,Action:"setup",State:"committed"}
 v:=minimalReply{ID:q.ID,Status:"ok",Receipt:&receipt}
 seal:=func(q minimalRequest,v minimalReply)([]byte,[]byte){t.Helper();a,_:=json.Marshal(q);b,_:=json.Marshal(v);w,e:=minimalSeal(c.send,c.aad(),a);if e!=nil{t.Fatal(e)};r,e:=minimalSeal(c.recv,c.aad(),b);if e!=nil{t.Fatal(e)};return w,r}
 w,r:=seal(q,v)
 if !macCommittedReply(c,w,r,"setup"){t.Fatal("valid committed reply not selected")}
 if macCommittedReply(c,w,r,"start"){t.Fatal("wrong action selected")}
 r[len(r)-1]^=1;if macCommittedReply(c,w,r,"setup"){t.Fatal("tampered reply selected")}
 state:=q;state.Kind="state";w,r=seal(state,v);if macCommittedReply(c,w,r,"setup"){t.Fatal("read selected")}
 for _,value:=range []string{"pending","missing","abandoned"}{receipt.State=value;w,r=seal(q,v);if macCommittedReply(c,w,r,"setup"){t.Fatal("noncommitted selected")}}
 receipt.State="committed";receipt.P5Boot=strings.Repeat("f",48);w,r=seal(q,v);if macCommittedReply(c,w,r,"setup"){t.Fatal("wrong boot selected")}
 receipt.P5Boot=boot;receipt.CommandID=strings.Repeat("9",48);w,r=seal(q,v);if macCommittedReply(c,w,r,"setup"){t.Fatal("wrong command selected")}
}
