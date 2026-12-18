package main
import("strings";"testing";"sync";"time")
func transportFixture(t *testing.T)(*Main,string,string){
 t.Helper();m,_,_:=fixtureMain(t);id,token:=strings.Repeat("a",48),strings.Repeat("b",64)
 m.mu.Lock();d:=cloneState(m.data);d.Boards[id]=BoardBinding{BoardID:id,ClassID:"class-1",ClassLabel:"Class 1",TokenHash:boardHash(token)};e:=m.persistAuxLocked(d);m.mu.Unlock();if e!=nil{t.Fatal(e)}
 return m,id,token
}
func TestBoardTransportFenceCAS(t *testing.T){
 m,id,token:=transportFixture(t);boot:=m.boardBoot;u,c,u2:=strings.Repeat("1",48),strings.Repeat("2",48),strings.Repeat("3",48)
 one,e:=m.activateBoardTransport(id,token,boot,"usb",u,0);if e!=nil||one.Epoch!=1{t.Fatal(one,e)}
 again,e:=m.activateBoardTransport(id,token,boot,"usb",u,0);if e!=nil||again!=one{t.Fatal(again,e)}
 called:=0;run:=func()error{called++;return nil}
 if e=m.withBoardTransport(id,token,boot,"usb",1,run);e!=nil||called!=1{t.Fatal(e,called)}
 two,e:=m.activateBoardTransport(id,token,boot,"supabase",c,1);if e!=nil||two.Epoch!=2{t.Fatal(two,e)}
 three,e:=m.activateBoardTransport(id,token,boot,"usb",u2,2);if e!=nil||three.Epoch!=3{t.Fatal(three,e)}
 if _,e=m.activateBoardTransport(id,token,boot,"supabase",c,1);e==nil{t.Fatal("delayed transition accepted")}
 for _,x:=range []struct{path,token,boot string;epoch uint64}{{"supabase",token,boot,2},{"usb",token,boot,1},{"usb",token,strings.Repeat("4",48),3},{"usb",strings.Repeat("c",64),boot,3},{"supabase",token,boot,3}}{if e=m.withBoardTransport(id,x.token,x.boot,x.path,x.epoch,run);e==nil{t.Fatal("stale or wrong path accepted")}}
 if called!=1{t.Fatal("denied mutation executed")}
 if e=m.withBoardTransport(id,token,boot,"usb",3,run);e!=nil||called!=2{t.Fatal(e,called)}
 saved,e:=loadMain(m.path,m.cfg,true);if e!=nil{t.Fatal(e)}
 restored,e:=saved.boardTransportState(id,token);if e!=nil||restored!=three{t.Fatal(restored,e)}
 if e=saved.withBoardTransport(id,token,boot,"usb",3,run);e==nil{t.Fatal("old boot accepted")}
 next,e:=saved.activateBoardTransport(id,token,saved.boardBoot,"usb",strings.Repeat("5",48),3);if e!=nil||next.Epoch!=4{t.Fatal(next,e)}
}
func TestBoardTransportFenceDrainsInFlight(t *testing.T){
 m,id,token:=transportFixture(t);boot:=m.boardBoot
 if _,e:=m.activateBoardTransport(id,token,boot,"usb",strings.Repeat("1",48),0);e!=nil{t.Fatal(e)}
 entered,release:=make(chan struct{}),make(chan struct{});done:=make(chan error,2);var once sync.Once;defer once.Do(func(){close(release)})
 go func(){done<-m.withBoardTransport(id,token,boot,"usb",1,func()error{close(entered);<-release;return nil})}()
 <-entered
 go func(){_,e:=m.activateBoardTransport(id,token,boot,"supabase",strings.Repeat("2",48),1);done<-e}()
 select{case e:=<-done:t.Fatal("transition bypassed in-flight command",e);case <-time.After(30*time.Millisecond):}
 once.Do(func(){close(release)})
 for i:=0;i<2;i++{if e:=<-done;e!=nil{t.Fatal(e)}}
 if e:=m.withBoardTransport(id,token,boot,"usb",1,func()error{t.Error("old path executed");return nil});e==nil{t.Fatal("old path accepted")}
}
