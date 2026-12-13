package main

import (
    "strings"
    "testing"
    "time"
    "sync"
)

func groupFixture(t *testing.T) (*Main, string) {
    t.Helper()
    m, _, path := fixtureMain(t)
    e := m.cfg.Servers["s1"]; e.DeviceGroup = "flip5"
    m.cfg.Servers["s1"] = e
    m.cfg.Servers["s2"] = e
    e.DeviceGroup = "another-phone"
    m.cfg.Servers["s3"] = e
    for _, id := range []string{"s1","s2","s3"} {
        m.sessions[id] = Session{ID:id, Boot:"boot1", Endpoint:"127.0.0.1:12345", Epoch:strings.Repeat("a",64), Seen:time.Now().UnixMilli()}
    }
    return m, path
}

func TestDeviceGroupExclusiveLease(t *testing.T) {
    m, _ := groupFixture(t)
    a := Room{ID:"r1",Server:"s1",Game:"g",Seats:2}
    b := Room{ID:"r2",Server:"s2",Game:"other",Seats:2}
    if err:=m.reserve(a);err!=nil {t.Fatal(err)}
    if err:=m.reserve(a);err!=nil {t.Fatal("same reservation not idempotent",err)}
    if err:=m.reserve(b);err==nil {t.Fatal("sibling reservation allowed")}
    if err:=m.reserve(Room{ID:"r3",Server:"s3",Game:"g",Seats:2});err!=nil {t.Fatal("independent phone blocked",err)}
    if err:=m.releasePending(a.ID);err!=nil {t.Fatal(err)}
    if err:=m.reserve(b);err!=nil {t.Fatal("sibling not released",err)}
}

func TestDeviceGroupConcurrentReserve(t *testing.T) {
    m,_:=groupFixture(t)
    var wg sync.WaitGroup
    results:=make(chan error,2)
    for _,r:=range []Room{{ID:"r1",Server:"s1",Game:"g",Seats:2},{ID:"r2",Server:"s2",Game:"other",Seats:2}} {
        wg.Add(1);go func(r Room){defer wg.Done();results<-m.reserve(r)}(r)
    }
    wg.Wait();close(results)
    success:=0;for e:=range results{if e==nil{success++}}
    if success!=1{t.Fatalf("expected one reservation, got %d",success)}
}

func TestDeviceGroupPersistsAcrossRestart(t *testing.T) {
    m,path:=groupFixture(t)
    if err:=m.reserve(Room{ID:"r1",Server:"s1",Game:"g",Seats:2});err!=nil{t.Fatal(err)}
    restarted,e:=openMain(path,m.cfg);if e!=nil{t.Fatal(e)}
    restarted.sessions["s2"]=m.sessions["s2"]
    if e:=restarted.reserve(Room{ID:"r2",Server:"s2",Game:"other",Seats:2});e==nil{t.Fatal("offline sibling lease lost after restart")}
}

func TestDeviceGroupUnsettledAndExternalWork(t *testing.T) {
    m,_:=groupFixture(t)
    d:=cloneState(m.data)
    r:=Room{ID:"r1",Server:"s1",Game:boundGame,Seats:2,Complete:true}
    d.Rooms[r.ID]=r
    if m.deviceGroupAvailableLocked(d,"s2"){t.Fatal("unacked result released")}
    d.Results["result"]=Result{ID:"result",Room:r.ID,Acked:true}
    if !m.deviceGroupAvailableLocked(d,"s2"){t.Fatal("acked result blocked")}
    r.Quarantined=true;d.Rooms[r.ID]=r
    if m.deviceGroupAvailableLocked(d,"s2"){t.Fatal("quarantine released")}
    delete(d.Rooms,r.ID)
    e:=m.cfg.Servers["s1"];used:=1;e.ExternalUsed=&used;m.cfg.Servers["s1"]=e
    if m.deviceGroupAvailableLocked(d,"s2"){t.Fatal("external workload ignored")}
    e.ExternalUsed=nil;m.cfg.Servers["s1"]=e
    if m.deviceGroupAvailableLocked(d,"s2"){t.Fatal("unknown external workload allowed")}
}

func TestDeviceGroupStartRechecksSibling(t *testing.T) {
    m,_:=groupFixture(t)
    if e:=m.reserve(Room{ID:"r1",Server:"s1",Game:"g",Seats:2});e!=nil{t.Fatal(e)}
    en:=m.cfg.Servers["s2"];used:=1;en.ExternalUsed=&used;m.cfg.Servers["s2"]=en
    if e:=m.start("r1");e==nil{t.Fatal("start ignored sibling workload")}
}

func TestDeviceGroupValidation(t *testing.T) {
    m,_:=groupFixture(t)
    e:=m.cfg.Servers["s2"];e.Network="different";m.cfg.Servers["s2"]=e
    if validateDeviceGroups(m.cfg)==nil{t.Fatal("cross-network group accepted")}
}
