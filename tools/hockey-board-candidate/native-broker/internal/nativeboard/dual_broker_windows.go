//go:build windows

package nativeboard

import("context";"path/filepath";"time")

// Caller must hold the profile lock. No provisioner is implied: board.dat and
// dual.dat must already have been approved and DPAPI-protected out of band.
func OpenDualBroker(profile string)(*Broker,error){
 if teacherProfileReserved(profile){return nil,errDualProfile}
 c,e:=LoadCredential(filepath.Join(profile,"board.dat"));if e!=nil||c.Token==""{return nil,errDualProfile}
 d,e:=loadDualProfile(filepath.Join(profile,"dual.dat"),c);if e!=nil{return nil,e}
 ctx,cancel:=context.WithTimeout(context.Background(),20*time.Second);defer cancel()
 owner,e:=newPinnedWindowsOwner(ctx,d.ADBPID,d.ADBPort,d.ADBPath,d.ADBPin);if e!=nil{return nil,e}
 runner,e:=newADBSocketRunner(d.ADBPort,owner.check);if e!=nil{owner.close();return nil,e}
 o:=&approvedUSBObserver{credential:c,serial:d.Serial,serverPort:d.ADBPort,run:runner.run,check:owner.check}
 ok:=false
 defer func(){if !ok{cleanup,c:=context.WithTimeout(context.Background(),3*time.Second);defer c();o.close(cleanup);owner.close()}}()
 health:=o.observe(ctx)
 if health.kind!=usbAvailable||health.state.Boot!=d.Boot{return nil,errDualProfile}
 journal,e:=NewJournal(filepath.Join(profile,"intent.dat"),c);if e!=nil{return nil,e}
 pending,e:=journal.Load();if e!=nil||pending!=nil&&pending.Boot!=d.Boot{return nil,errDualProfile}
 transitions:=newTransitionJournal(filepath.Join(profile,"transition.dat"),c,d)
 record,e:=transitions.Load();if e!=nil{return nil,e}
 var manager *Manager
 if record!=nil{
  cloud,e:=d.makeCloud(c);if e!=nil{return nil,e}
  h,e:=restoreHandoff(cloud,record,health.state);if e!=nil{_ = cloud.link.Close();return nil,e}
  manager,e=newManager(h,journal);if e!=nil{_ = cloud.link.Close();return nil,e}
  manager.transitions=transitions
  // No cloud request at restart. The USB path must prove the exact recorded
  // old/proposed/returned fence. Reconcile the original command receipt.
  if _,e=manager.returnFromMinimal(ctx,health.client);e!=nil{_ = cloud.link.Close();return nil,e}
 }else{
  if health.state.Fence.Epoch!=0&&health.state.Fence.Path!="usb"{return nil,errDualProfile}
  id,e:=ID();if e!=nil{return nil,e}
  usb,e:=health.client.activateUSB(ctx,d.Boot,id,health.state.Fence.Epoch);if e!=nil{return nil,e}
  manager,e=newManager(usb,journal);if e!=nil{return nil,e}
  manager.transitions=transitions
 }
 a,e:=newAutomaticCoordinator(manager,o.observe,func(ctx context.Context)(*minimalClient,error){
  if ctx.Err()!=nil{return nil,errDualProfile};return d.makeCloud(c)
 });if e!=nil{return nil,e}
 life,stop:=context.WithCancel(context.Background());done:=make(chan struct{})
 go func(){defer close(done);a.Run(life,nil)}()
 b:=&Broker{path:filepath.Join(profile,"board.dat"),journalPath:filepath.Join(profile,"intent.dat"),client:health.client,credential:c,manager:manager,dual:a}
 b.stopDual=func(){
  stop();<-done
  a.mu.Lock();a.m.mu.Lock();if h,ok:=a.m.net.(*minimalHandoff);ok{_ = h.client.link.Close()};a.m.mu.Unlock();a.mu.Unlock()
  cleanup,c:=context.WithTimeout(context.Background(),3*time.Second);defer c();o.close(cleanup);owner.close()
 }
 ok=true;return b,nil
}
