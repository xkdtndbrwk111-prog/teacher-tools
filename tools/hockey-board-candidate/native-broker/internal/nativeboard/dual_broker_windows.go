//go:build windows

package nativeboard

import("context";"errors";"path/filepath";"time")

// Legacy v1 boot, read only from the verified migration backup, to let a
// pre-migration transition record be recognised. Never used as trust input
// for P5 activation: boot is always re-read from authenticated runtime state.
func dualLegacyBoot(profile string)string{
 raw,e:=loadProtected(filepath.Join(profile,"dual.dat.v1.bak"));if e!=nil{return ""};defer clear(raw)
 o,ok:=parseDualProfileV1(raw);if !ok{return ""};return o.Boot
}
func loadDualProfileMigrating(profile string,c Credential)(dualProfile,error){
 raw,e:=dualMigration(filepath.Join(profile,"dual.dat"),c,windowsProtectedFiles).run()
 if errors.Is(e,errProfileHold){return dualProfile{},e}
 if e!=nil{return dualProfile{},errDualProfile};defer clear(raw)
 return parseDualProfile(raw,c)
}

// Caller must hold the profile lock. No provisioner is implied: board.dat and
// dual.dat must already have been approved and DPAPI-protected out of band.
func OpenDualBroker(profile string)(*Broker,error){
 c,e:=LoadCredential(filepath.Join(profile,"board.dat"));if e!=nil||c.Token==""{return nil,errDualProfile}
 d,e:=loadDualProfileMigrating(profile,c);if e!=nil{return nil,e}
 tuning,e:=profileTuning(profile);if e!=nil{return nil,e}
 stale,e:=loadOwnedForward(profile,d.Serial);if e!=nil{return nil,e}
 ctx,cancel:=context.WithTimeout(context.Background(),20*time.Second);defer cancel()
 owner,e:=openApprovedWindowsOwner(ctx,d.ADBPort,d.ADBPath,d.ADBPin);if e!=nil{return nil,e}
 runner,e:=newADBSocketRunner(d.ADBPort,owner.check);if e!=nil{owner.close();return nil,e}
 o:=&approvedUSBObserver{credential:c,serial:d.Serial,serverPort:d.ADBPort,run:runner.run,check:owner.check,reacquire:owner.reacquire,staleLocal:stale,recordForward:ownedForwardRecorder(profile,d.Serial),stage:usbStage}
 ok:=false
 release:=func(){cleanup,c:=context.WithTimeout(context.Background(),3*time.Second);defer c();o.close(cleanup);owner.close()}
 defer func(){if !ok{release()}}()
 journal,e:=NewJournal(filepath.Join(profile,"intent.dat"),c);if e!=nil{return nil,e}
 transitions:=newTransitionJournal(filepath.Join(profile,"transition.dat"),c,d,dualLegacyBoot(profile))
 record,e:=transitions.Load();if e!=nil{return nil,e}
 // Automatic relay credentials (relay.dat). An automatically issued profile
 // always gets a manager, even before the first grant (registered offline).
 relaySrc:=openRelayGrantSource(profile,c,d)
 b:=&Broker{path:filepath.Join(profile,"board.dat"),journalPath:filepath.Join(profile,"intent.dat"),credential:c}
 var stop context.CancelFunc;var done chan struct{}
 b.stopDual=func(){
  if stop!=nil{stop();<-done}
  if a:=b.dual;a!=nil{a.mu.Lock();a.m.mu.Lock();if h,ok:=a.m.net.(*minimalHandoff);ok{_ = h.client.link.Close()};a.m.mu.Unlock();a.mu.Unlock()}
  release()
 }
 // Activation runs only on an authenticated USB observation. The P5 boot,
 // fence and receipts all come from that runtime state (F0).
 activate:=func(ctx context.Context,health usbHealth)error{
  if health.kind!=usbAvailable||health.client==nil||health.client.credential!=c||!hexN(health.state.Boot,48){return errDualProfile}
  pending,e:=journal.Load();if e!=nil{return errDualProfile}
  _ = pending // reconciled by receipt in Manager.refresh; never re-sent
  var manager *Manager
  if record!=nil{
   cloud,e:=d.makeCloudFrom(c,record.Previous.Boot,relaySrc);if e!=nil&&!errors.Is(e,errRelayExpired){return e}
   if cloud==nil{
    // Expired backup credential: restoration needs no cloud request, so
    // use an inert relay shell bound to the recorded boot (never dialled).
    cloud,e=d.inertCloud(c,record.Previous.Boot);if e!=nil{return e}
   }
   h,e:=restoreHandoff(cloud,record,health.state);if e!=nil{usbStage("start-restore-refused");_ = cloud.link.Close();return e}
   manager,e=newManager(h,journal);if e!=nil{_ = cloud.link.Close();return e}
   manager.transitions=transitions
   // No cloud request at restart. The USB path must prove the exact recorded
   // old/proposed/returned fence. Reconcile the original command receipt.
   if _,e=manager.returnFromMinimal(ctx,health.client);e!=nil{usbStage("start-return-failed");_ = cloud.link.Close();return e}
   usbStage("start-returned-usb")
  }else{
   if health.state.Fence.Epoch!=0&&health.state.Fence.Path!="usb"{usbStage("start-fence-not-usb");return errDualProfile}
   id,e:=ID();if e!=nil{return e}
   usb,e:=health.client.activateUSB(ctx,health.state.Boot,id,health.state.Fence.Epoch);if e!=nil{usbStage("start-activate-failed");return e}
   usbStage("start-activated-usb")
   manager,e=newManager(usb,journal);if e!=nil{return e}
   manager.transitions=transitions
  }
  a,e:=newAutomaticCoordinator(manager,o.observe,func(ctx context.Context)(*minimalClient,error){
   if ctx.Err()!=nil{return nil,errDualProfile}
   // Boot of the exact USB fence being handed off (caller holds a.mu).
   manager.mu.Lock();u,ok:=manager.net.(*fencedUSBTransport);manager.mu.Unlock()
   if !ok{return nil,errDualProfile}
   return d.makeCloudFrom(c,u.fence.Boot,relaySrc)
  });if e!=nil{return e}
  a.filter=newHealthFilter(tuning)
  var life context.Context
  life,stop=context.WithCancel(context.Background());done=make(chan struct{})
  b.client=health.client;b.manager=manager;b.dual=a
  go func(){defer close(done);a.Run(life,nil)}()
  if s,ok:=relaySrc.(*relayTokenSource);ok{
   // Now, then hourly (sooner with bounded backoff after a failure), in
   // its own goroutine: keep the refresh chain and lease alive, issue or
   // re-issue after USB re-verification, and make sure P5 holds relay
   // access for this topic at its current boot (first delivery, phone
   // restart, phone replaced). Never on the USB game path; no teacher.
   go relayUpkeep(life,s,time.Hour,func(c context.Context)error{
    // The current authenticated USB client, if the board is on USB now.
    manager.mu.Lock();u,ok:=manager.net.(*fencedUSBTransport);manager.mu.Unlock()
    if !ok||u.client==nil{return errP5RelayNotReady}
    return ensureP5Relay(c,u.client,s,d,"",2*time.Second)
   })
  }
  return nil
 }
 health:=settleInitialUSB(ctx,o.observe,o.observe(ctx))
 switch{
 case health.kind==usbAvailable:
  if e=activate(ctx,health);e!=nil{return nil,e}
 case health.kind==usbUnavailable||health.kind==usbTransient:
  // F5: started without USB. Execution is unavailable (identity probe
  // only, no reads, commands or cloud) until an authenticated USB
  // observation activates the board. A cold cloud-only start is not
  // offered: it would need a stored P5 boot/fence, which v2 never trusts.
  usbStage("start-waiting-usb")
  b.usbStartup=&usbOnlyStartup{
   observe:o.observe,
   activate:activate,
   filter:newHealthFilter(tuning),
   stage:usbStage,
  }
 default:
  // Named (field 2026-12-20): a USB trust hold at start is not a profile
  // problem; the launcher shows plain text instead of PROFILE_OPEN.
  usbStage("start-held")
  return nil,errUSBHeldAtStart
 }
 ok=true;return b,nil
}
