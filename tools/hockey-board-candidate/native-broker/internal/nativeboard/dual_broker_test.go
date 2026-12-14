package nativeboard

import("context";"encoding/json";"strings";"testing";"time";"net/http")
func TestDualPipeCachedMinimalNoPoll(t *testing.T){
 c:=Credential{"192.168.1.2:28864",strings.Repeat("a",64),strings.Repeat("b",48),strings.Repeat("c",64),"class-a","Synthetic"}
 boot:=strings.Repeat("d",48)
 m,e:=newManager(&fencedUSBTransport{client:&Client{credential:c,transport:&http.Transport{}},fence:transportFence{1,"usb",boot,strings.Repeat("e",48)}},&memoryJournal{});if e!=nil{t.Fatal(e)}
 a,e:=newAutomaticCoordinator(m,func(context.Context)usbHealth{return usbHealth{}},func(context.Context)(*minimalClient,error){t.Fatal("unexpected network");return nil,errAutoHold});if e!=nil{t.Fatal(e)}
 a.mode="supabase";a.cachedMinimal=&minimalView{State:minimalState{Boot:boot,Room:strings.Repeat("f",48),Phase:"started",Pending:[]string{}},CanCommand:false}
 b:=&Broker{manager:m,credential:c,dual:a}
 for i:=0;i<20;i++{v,e:=b.run(context.Background(),pipeRequest{Op:"current",Args:json.RawMessage("{}")});if e!=nil||v.(safeMinimalState).Phase!="started"{t.Fatal(v,e)}}
 for _,op:=range []string{"open","retry","recover","invitation","identity","pair-claim","confirm-result-review","setup","ready","start","minimal-action"}{if _,e=b.run(context.Background(),pipeRequest{Op:op,Args:json.RawMessage("{}")});e==nil{t.Fatal("forbidden op",op)}}
 a.mode="returning";if _,e=b.run(context.Background(),pipeRequest{Op:"current",Args:json.RawMessage("{}")});e==nil{t.Fatal("transition leaked state")}
 if v,e:=b.run(context.Background(),pipeRequest{Op:"transport-status",Args:json.RawMessage("{}")});e!=nil||v.(map[string]string)["mode"]!="returning"{t.Fatal(v,e)}
}
func TestDualProfileRequiresBoardBootAndUserJWT(t *testing.T){
 c:=Credential{BoardID:strings.Repeat("b",48)};rt:=fakeRealtimeConfig()
 d:=dualProfile{Version:1,ADBPID:1,ADBPort:5037,ADBPath:"/approved/adb.exe",ADBPin:strings.Repeat("a",64),Serial:"TEST",Endpoint:rt.Endpoint,Publishable:rt.Publishable,JWT:rt.JWT,Session:rt.Session,Board:c.BoardID,Boot:strings.Repeat("c",48),Key:strings.Repeat("d",64)}
 d.Board=strings.Repeat("f",48);if d.valid(c,time.Now()){t.Fatal("foreign board")}
 d.Board=c.BoardID;d.Boot="";if d.valid(c,time.Now()){t.Fatal("missing boot")}
}
