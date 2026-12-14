package main
import("testing";"os";"path/filepath";"strings";"encoding/json";"bytes")
func TestCrossRecordAuditExactAndFailClosed(t *testing.T){
 b,h:=t.TempDir(),t.TempDir();for _,p:=range []string{b,h}{if e:=os.Chmod(p,0700);e!=nil{t.Fatal(e)}}
 data:=persisted{Rooms:map[string]Room{},Results:map[string]Result{}}
 mk:=func(id,game,dir,record,ack string){raw:=[]byte("{\"synthetic\":\"PRIVATE-NAME\"}");digest:=strings.Repeat("c",64);payload,_:=json.Marshal(map[string]string{"recordJson":string(raw)});data.Rooms[id]=Room{ID:id,Game:game};data.Results[id]=Result{ID:id,Room:id,Acked:true,GameDigest:digest,Payload:payload};for n,v:=range map[string][]byte{record:raw,ack:[]byte(digest)}{if e:=os.WriteFile(filepath.Join(dir,n),v,0600);e!=nil{t.Fatal(e)}}}
 bid,hid:=strings.Repeat("a",48)+"-1",strings.Repeat("b",48)
 mk(bid,"puzzle-bubble",b,bid+".json",bid+".ack");mk(hid+"-1","air-hockey",h,hid+".class-result.json",hid+".class-ack.json")
 v,e:=compareLocalRecords(data,b,h,true);if e!=nil||!v.RecordsMatch||v.RebindAuthorized||v.DeletionAuthorized||v.Bubble.Matched!=1||v.Hockey.Matched!=1{t.Fatal(v,e)}
 raw,_:=json.Marshal(v);if bytes.Contains(raw,[]byte("PRIVATE-NAME"))||bytes.Contains(raw,[]byte(bid)){t.Fatal("privacy leak")}
 if v,e=compareLocalRecords(data,b,h,false);e!=nil||v.RecordsMatch{t.Fatal("unsettled P5 accepted")}
 path:=filepath.Join(b,bid+".json");old,_:=os.ReadFile(path);if e=os.WriteFile(path,[]byte("{}"),0600);e!=nil{t.Fatal(e)}
 if v,e=compareLocalRecords(data,b,h,true);e!=nil||v.RecordsMatch||v.Bubble.Mismatched!=1{t.Fatal("changed result accepted",v,e)}
 now,_:=os.ReadFile(path);if string(now)!="{}"{t.Fatal("audit rewrote record")}
 if e=os.WriteFile(path,old,0600);e!=nil{t.Fatal(e)}
 if e=os.Remove(filepath.Join(h,hid+".class-ack.json"));e!=nil{t.Fatal(e)}
 if v,e=compareLocalRecords(data,b,h,true);e!=nil||v.RecordsMatch||v.Hockey.Missing!=1{t.Fatal("missing ACK accepted",v,e)}
 if e=os.WriteFile(filepath.Join(b,strings.Repeat("d",48)+"-1.ack"),[]byte("extra"),0600);e!=nil{t.Fatal(e)}
 if v,e=compareLocalRecords(data,b,h,true);e!=nil||v.RecordsMatch||v.Bubble.Unexpected!=1{t.Fatal("unexpected record ignored",v,e)}
}
