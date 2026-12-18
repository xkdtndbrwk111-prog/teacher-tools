//go:build windows

package nativeboard

import(
 "context"
 "encoding/json"
 "errors"
 "io"
 "os"
 "path/filepath"
 "strings"
 "time"
)

func usbOnlyProfileDir(profile string)error{
 if !filepath.IsAbs(profile)||!strings.EqualFold(filepath.Base(profile),"usb-only-native-profile"){return errUSBOnlyProfile}
 canonical,e:=filepath.EvalSymlinks(profile);if e!=nil||!strings.EqualFold(filepath.Clean(canonical),filepath.Clean(profile)){return errUSBOnlyProfile}
 return nil
}
// DPAPI CurrentUser files, atomic replace. board.dat is written first so a
// claimed token is durable even if the second write fails (Run then refuses
// to start without a complete pair; the token is still recoverable locally).
func commitUSBOnly(profile string)usbOnlyCommit{
 return func(c Credential,p usbOnlyProfile)error{
  if !p.valid(c){return errUSBOnlyProfile}
  raw,e:=json.Marshal(p);if e!=nil{return errUSBOnlyProfile};defer clear(raw)
  if SaveCredential(filepath.Join(profile,"board.dat"),c)!=nil{return errUSBOnlyProfile}
  return saveProtected(filepath.Join(profile,"usb.dat"),raw)
 }
}
// v1 profiles are migrated to v2 automatically with a verified backup; a
// migration that cannot prove trust stops with errProfileHold (no re-pair).
func loadUSBOnly(profile string)(Credential,usbOnlyProfile,error){
 c,e:=LoadCredential(filepath.Join(profile,"board.dat"));if e!=nil||c.Token==""{return Credential{},usbOnlyProfile{},errUSBOnlyProfile}
 raw,e:=usbOnlyMigration(filepath.Join(profile,"usb.dat"),c,windowsProtectedFiles).run()
 if errors.Is(e,errProfileHold){return Credential{},usbOnlyProfile{},e}
 if e!=nil{return Credential{},usbOnlyProfile{},errUSBOnlyProfile};defer clear(raw)
 var p usbOnlyProfile
 if !strictObject(raw,usbOnlyProfileKeys,&p)||!p.valid(c){return Credential{},usbOnlyProfile{},errUSBOnlyProfile}
 return c,p,nil
}

// Caller holds the profile lock. Fresh profile only; the approved teacher
// confirms the displayed board ID on the phone. Stdin is consumed up front.
func ProvisionUSBOnlyPair(profile string,in io.Reader,out io.Writer)error{
 if usbOnlyProfileDir(profile)!=nil{return errUSBOnlyProfile}
 for _,name:=range []string{"board.dat","usb.dat","intent.dat"}{if _,e:=os.Lstat(filepath.Join(profile,name));!os.IsNotExist(e){return errUSBOnlyProfile}}
 q,e:=parseUSBOnlyPair(in);if e!=nil{return e}
 ctx,cancel:=context.WithTimeout(context.Background(),usbOnlyClaimWindow+30*time.Second);defer cancel()
 a:=q.ADB
 owner,link,e:=newApprovedWindowsADBLink(ctx,a.PID,a.Port,a.Path,a.Pin,a.Serial)
 if owner!=nil{defer owner.close()}
 if link!=nil{defer func(){cleanup,stop:=context.WithTimeout(context.Background(),3*time.Second);defer stop();_ = link.Close(cleanup)}()}
 if e!=nil||link==nil{return errUSBOnlyProfile}
 _,e=pairUSBOnly(ctx,q,link,commitUSBOnly(profile),out,nil)
 return e
}

// Caller holds the profile lock. No cloud factory, relay or minimal client.
func OpenUSBOnlyBroker(profile string)(*Broker,error){
 if usbOnlyProfileDir(profile)!=nil{return nil,errUSBOnlyProfile}
 c,p,e:=loadUSBOnly(profile);if e!=nil{return nil,e}
 ctx,cancel:=context.WithTimeout(context.Background(),20*time.Second);defer cancel()
 tuning,e:=profileTuning(profile);if e!=nil{return nil,e}
 stale,e:=loadOwnedForward(profile,p.Serial);if e!=nil{return nil,e}
 owner,e:=openApprovedWindowsOwner(ctx,p.ADBPort,p.ADBPath,p.ADBPin);if e!=nil{return nil,e}
 runner,e:=newADBSocketRunner(p.ADBPort,owner.check);if e!=nil{owner.close();return nil,errUSBOnlyProfile}
 o:=&approvedUSBObserver{credential:c,serial:p.Serial,serverPort:p.ADBPort,run:runner.run,check:owner.check,reacquire:owner.reacquire,staleLocal:stale,recordForward:ownedForwardRecorder(profile,p.Serial)}
 // Keep the approved owner alive even when the phone is absent initially.
 // The first identity request (and only that request) may activate the
 // existing manager. Hold is terminal until explicit board restart.
 b:=&Broker{path:filepath.Join(profile,"board.dat"),journalPath:filepath.Join(profile,"intent.dat"),credential:c}
 var stop context.CancelFunc
 var done chan struct{}
 b.stopDual=func(){
  if stop!=nil{stop();<-done}
  cleanup,cc:=context.WithTimeout(context.Background(),3*time.Second);defer cc();o.close(cleanup);owner.close()
 }
 b.usbStartup=&usbOnlyStartup{
  observe:func(ctx context.Context)usbHealth{
   // An exited ADB server is re-verified (inventory digest, path, port
   // owner) by the observer; transient device states keep waiting.
   h:=o.observe(ctx);if h.kind==usbTransient&&h.fallback==usbUnavailable{h.kind=usbUnavailable}
   return h
  },
  activate:func(ctx context.Context,health usbHealth)error{
   if health.client==nil||health.client.credential!=c{return errUSBOnlyProfile}
   j,e:=NewJournal(filepath.Join(profile,"intent.dat"),c);if e!=nil{return errUSBOnlyProfile}
   m,e:=openUSBOnlyManager(ctx,health,j);if e!=nil{return e}
   a,e:=newUSBOnlyCoordinator(m,o.observe);if e!=nil{return e}
   a.filter=newHealthFilter(tuning)
   var life context.Context
   life,stop=context.WithCancel(context.Background());done=make(chan struct{})
   b.client=health.client;b.manager=m;b.usbOnly=a
   go func(){defer close(done);a.Run(life)}()
   return nil
  },
 }
 return b,nil
}
