package nativeboard

import("context";"encoding/json";"errors";"net/http";"strings";"testing")

func TestMinimalHandoffSingleJournal(t *testing.T){
 ctx:=context.Background()
 cred:=Credential{"192.168.1.2:28864",strings.Repeat("a",64),strings.Repeat("b",48),strings.Repeat("c",64),"class-a","Synthetic"}
 boot,session,room,original:=strings.Repeat("d",48),strings.Repeat("e",48),strings.Repeat("f",48),strings.Repeat("1",48)
 usb:=&fencedUSBTransport{client:&Client{credential:cred,transport:&http.Transport{}},fence:transportFence{1,"usb",boot,strings.Repeat("2",48)}}
 j:=&memoryJournal{i:&Intent{Boot:boot,Action:"open",Open:&Open{CommandID:original,ExpectedRevision:7,Game:"puzzle-bubble",Mode:"individual",Scope:"private",Seats:2,DurationMS:30000}}}
 m,e:=newManager(usb,j);if e!=nil{t.Fatal(e)}
 link:=&fixtureExchange{};c,e:=newMinimalClient(cred,boot,session,[]byte(strings.Repeat("k",32)),link);if e!=nil{t.Fatal(e)}
 status:="missing";mutations:=0;var sent string
 link.fn=func(w []byte)([]byte,error){
  raw,e:=minimalOpen(c.send,c.aad(),w);if e!=nil{return nil,e}
  var q minimalRequest;if e=json.Unmarshal(raw,&q);e!=nil{return nil,e}
  out:=minimalReply{ID:q.ID,Status:"ok"}
  switch q.Kind{
  case "ready":out.Fence=&transportFence{1,"usb",boot,strings.Repeat("2",48)}
  case "activate":out.Fence=&transportFence{2,"supabase",boot,q.ID}
  case "state":out.State=&minimalState{Boot:boot,Epoch:2,Revision:8,Room:room,Phase:"prepared",Pending:[]string{},NextAction:"start"}
  case "receipt":
   out.Receipt=&ReceiptState{P5Boot:boot,CommandID:q.Command,State:status}
   if status=="committed"{out.Receipt.RoomID=room;out.Receipt.Action="open";if q.Command!=original{out.Receipt.Action="start"}}
  case "command":
   mutations++;sent=q.Command
   if j.i==nil||j.i.id()!=q.Command||j.i.Action!=q.Action{t.Fatal("mutation before journal")}
   return nil,errors.New("lost reply")
  default:t.Fatal("unexpected action")
  }
  plain,_:=json.Marshal(out);return minimalSeal(c.recv,c.aad(),plain)
 }
 v,e:=m.enterMinimal(ctx,c);if e!=nil||!v.Unresolved||v.CanCommand||j.i==nil||j.i.id()!=original{t.Fatal(v,e)}
 if _,e=m.Refresh(ctx);e==nil{t.Fatal("full state not blocked")}
 if _,e=m.Retry(ctx);e==nil||mutations!=0{t.Fatal("legacy retry not blocked")}
 if _,e=m.minimalAction(ctx,"start",room);e==nil||mutations!=0{t.Fatal("unresolved mutation allowed")}
 status="committed";j.fail=true
 if _,e=m.readMinimal(ctx);e==nil||j.i==nil{t.Fatal("journal cleared despite storage failure")}
 j.fail=false
 v,e=m.readMinimal(ctx);if e!=nil||v.Unresolved||!v.CanCommand||j.i!=nil{t.Fatal(v,e)}
 j.fail=true
 if _,e=m.minimalAction(ctx,"start",room);e==nil||mutations!=0{t.Fatal("mutation before durable journal")}
 j.fail=false;status="missing"
 if _,e=m.minimalAction(ctx,"start",room);e==nil||mutations!=1||j.i==nil||j.i.id()!=sent{t.Fatal("lost command not retained")}
 if _,e=m.minimalAction(ctx,"start",room);e==nil||mutations!=1{t.Fatal("new command before reconciliation")}
 status="committed"
 v,e=m.readMinimal(ctx);if e!=nil||v.Unresolved||j.i!=nil||mutations!=1{t.Fatal(v,e)}
}
