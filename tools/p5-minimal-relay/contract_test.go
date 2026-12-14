package relay
import("strings";"testing";"encoding/json")
func base(kind string)map[string]any{return map[string]any{"v":1,"kind":kind,"sessionId":strings.Repeat("a",48),"commandId":strings.Repeat("b",48)}}
func decode(t *testing.T,m map[string]any,ok bool){t.Helper();b,e:=json.Marshal(m);if e!=nil{t.Fatal(e)};_,e=Decode(b);if (e==nil)!=ok{t.Fatal("unexpected validation",m["kind"],e)}}
func TestAllowed(t *testing.T){
 for _,k:=range []string{"ping","pong","receipt-query"}{decode(t,base(k),true)}
 m:=base("command");m["action"]="open";m["boot"]=strings.Repeat("c",48);m["revision"]=1;m["game"]="air-hockey";m["seats"]=22;m["durationMs"]=90000;decode(t,m,true)
 for _,n:=range []int{0,21,24}{m["seats"]=n;decode(t,m,false)}
 m=base("command");m["action"]="start";m["boot"]=strings.Repeat("c",48);m["revision"]=1;m["roomId"]=strings.Repeat("d",48);decode(t,m,true)
 m=base("receipt");m["boot"]=strings.Repeat("c",48);m["status"]="committed";m["action"]="start";m["roomId"]=strings.Repeat("d",48);decode(t,m,true)
}
func TestDeniedFields(t *testing.T){
 for _,k:=range []string{"roster","players","studentURL","entryToken","studentId","name","score","position","result","snapshot","token","adminToken","url","payload","headers","classLabel"}{
  m:=base("ping");m[k]="synthetic";decode(t,m,false)
 }
 for _,k:=range []string{"presence","current","student-state","final-result","poll","broadcast","proxy"}{decode(t,base(k),false)}
 m:=base("ping");m["sessionId"]=nil;decode(t,m,false)
 b,_:=json.Marshal(base("ping"));dup:=strings.TrimSuffix(string(b),"}")+`,"v":1}`;if _,e:=Decode([]byte(dup));e==nil{t.Fatal("duplicate accepted")}
 if _,e:=Decode(append(b,[]byte("{}")...));e==nil{t.Fatal("trailing accepted")}
 if _,e:=Decode([]byte(strings.Repeat(" ",MaxFrame+1)));e==nil{t.Fatal("oversize accepted")}
}
