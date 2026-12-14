package nativeboard
import("context";"encoding/json";"strings";"testing")
type rebindFake struct{id Identity;current Current}
func(f rebindFake)Me(context.Context)(Identity,error){return f.id,nil}
func(f rebindFake)Current(context.Context)(Current,error){return f.current,nil}
func rebindOld()Credential{return Credential{"192.168.1.2:28864",strings.Repeat("a",64),strings.Repeat("b",48),strings.Repeat("c",64),"class-1","1반"}}
func TestRebindProjectionFailClosed(t *testing.T){
 c:=rebindOld();next,e:=rebindCredential(c,"10.0.1.4:28864",strings.Repeat("d",64));if e!=nil||next.Token!=c.Token||next.BoardID!=c.BoardID||next.ClassID!=c.ClassID||next.ClassLabel!=c.ClassLabel{t.Fatal("identity changed",e)}
 paused,open:=false,true
 f:=rebindFake{Identity{c.BoardID,c.ClassID,c.ClassLabel},Current{Kind:"board-current-v1",P5Boot:strings.Repeat("e",48),Revision:1,ExpectedRevision:1,ControlReady:true,AdmissionOpen:&paused,Room:json.RawMessage("null"),Rooms:[]json.RawMessage{}}};f.current.Pending=make([]struct{CommandID string `json:"commandId"`;Action string `json:"action"`},0)
 if e=checkRebindProjection(context.Background(),f,next);e!=nil{t.Fatal(e)}
 for _,mut:=range []func(*rebindFake){func(f *rebindFake){f.id.ClassID="wrong"},func(f *rebindFake){f.current.AdmissionOpen=&open},func(f *rebindFake){f.current.AdmissionOpen=nil},func(f *rebindFake){f.current.Pending=nil},func(f *rebindFake){f.current.ControlReady=false},func(f *rebindFake){f.current.Room=json.RawMessage("{}")},func(f *rebindFake){f.current.Rooms=[]json.RawMessage{json.RawMessage("{}")}}}{g:=f;mut(&g);if checkRebindProjection(context.Background(),g,next)==nil{t.Fatal("unsafe target accepted")}}
 for _,ep:=range []string{"8.8.8.8:28864","10.0.1.4:1234","127.0.0.1:28864","10.0.1.4:028864"}{if _,e=rebindCredential(c,ep,next.Pin);e==nil{t.Fatal("unsafe address",ep)}}
 if _,e=prepareEndpointRebind(context.Background(),c,next.Endpoint,next.Pin,true);e==nil{t.Fatal("unresolved intent accepted")}
}
