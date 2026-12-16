//go:build windows

package nativeboard

import("context";"encoding/json";"errors";"fmt";"io";"os";"path/filepath";"strings";"time")

// Local test-only pairing. No cloud, shell, install, room or epoch mutation.
// Operator wrapper checks private ACLs before starting this command.
func FieldPair(profile,output string,in io.Reader,out io.Writer)error{
 fail:=errors.New("field pairing unavailable")
 if !filepath.IsAbs(profile)||filepath.Base(profile)!="dual-native-profile"||filepath.Base(output)!="field-inputs"||filepath.Dir(output)!=filepath.Dir(profile){return fail}
 for _,dir:=range []string{profile,output}{
  real,e:=filepath.EvalSymlinks(dir);if e!=nil||!strings.EqualFold(filepath.Clean(real),filepath.Clean(dir)){return fail}
  st,e:=os.Stat(dir);if e!=nil||!st.IsDir(){return fail}
 }
 for _,name:=range []string{"board.dat","dual.dat","intent.dat","transition.dat","p5-session.json"}{if _,e:=os.Lstat(filepath.Join(profile,name));!os.IsNotExist(e){return fail}}
 for _,name:=range []string{"pairing.json","adb.json","pairing-recovery.dat","pairing-ready.flag"}{if _,e:=os.Lstat(filepath.Join(output,name));!os.IsNotExist(e){return fail}}
 q,e:=parseUSBOnlyPair(in);if e!=nil||q.ClassID!="win-field-20261216a"{return fail}
 ctx,cancel:=context.WithTimeout(context.Background(),145*time.Second);defer cancel()
 a:=q.ADB
 owner,e:=newPinnedWindowsOwner(ctx,a.PID,a.Port,a.Path,a.Pin);if e!=nil{return fail};defer owner.close()
 runner,e:=newADBSocketRunner(a.Port,owner.check);if e!=nil{return fail}
 raw,e:=runner.run(ctx,"devices","-l");if e!=nil{return fail}
 n:=0;for _,line:=range strings.Split(raw,"\n"){f:=strings.Fields(line);if len(f)==0||strings.TrimSpace(line)=="List of devices attached"{continue};if len(f)<2||f[0]!=a.Serial||f[1]!="device"{return fail};n++};if n!=1{return fail}
 raw,e=runner.run(ctx,"forward","--list");if e!=nil{return fail}
 for _,line:=range strings.Split(raw,"\n"){f:=strings.Fields(line);if len(f)==0{continue};if len(f)!=3||f[0]==a.Serial&&f[2]==adbBoardRemote{return fail}}
 link,e:=newADBBoardLink(ctx,a.Serial,runner.run,owner.check)
 closed:=false
 if link!=nil{defer func(){if !closed{c,stop:=context.WithTimeout(context.Background(),3*time.Second);defer stop();_ = link.Close(c)}}()}
 if e!=nil||link==nil{return fail}
 c:=Credential{Endpoint:q.Endpoint,Pin:q.Pin,BoardID:q.BoardID}
 client,e:=newBoardLinkClient(c,link);if e!=nil{return fail};defer client.Close()
 req,e:=client.RequestPair(ctx,q.Code);if e!=nil{return fail}
 fmt.Fprintln(out,"FIELD_PAIR_REQUESTED boardId="+c.BoardID+" classId="+q.ClassID+" compare on phone then approve")
 window,stop:=context.WithTimeout(ctx,usbOnlyClaimWindow);defer stop()
 var claimed Credential
 for {
  claimed,e=client.ClaimPair(window,req)
  if e==nil{break}
  // Never retry an uncertain transport/parse outcome.
  var httpErr HTTPError
  if !errors.As(e,&httpErr)||httpErr.Status!=403{return fail}
  select{case <-window.Done():return fail;case <-time.After(usbOnlyClaimPoll):}
 }
 // Claim already changed server state. Preserve the valid returned identity
 // in protected recovery BEFORE checking the expected class. Never provision
 // a mismatched scope or retry a claim after any uncertain response.
 if claimed.BoardID!=q.BoardID||claimed.Token==""{return fail}
 if SaveCredential(filepath.Join(output,"pairing-recovery.dat"),claimed)!=nil{return fail}
 if claimed.ClassID!=q.ClassID||claimed.ClassLabel!="Windows 시험 학급"{
  fmt.Fprintln(out,"FIELD_PAIR_SCOPE_MISMATCH protected recovery retained; do not retry or revoke")
  return fail
 }
 v,e:=newBoardLinkClient(claimed,link);if e!=nil{return fail}
 state,e:=v.readTransportState(ctx);v.Close()
 if e!=nil||state.Fence.Epoch!=0{return fail}
 client.Close()
 clean,cc:=context.WithTimeout(context.Background(),3*time.Second);e=link.Close(clean);cc();if e!=nil{return fail};closed=true
 data,e:=json.Marshal(map[string]any{"forward":0,"host":claimed.Endpoint,"pin":claimed.Pin,"boardId":claimed.BoardID,"token":claimed.Token});if e!=nil{return fail};defer clear(data)
 meta,e:=json.Marshal(a);if e!=nil{return fail}
 if writePairHandoff(filepath.Join(output,"pairing.json"),data)!=nil||writePairHandoff(filepath.Join(output,"adb.json"),meta)!=nil{return fail}
 scope,e:=json.Marshal(map[string]string{"classId":claimed.ClassID,"classLabel":claimed.ClassLabel,"p5Boot":state.Boot});if e!=nil{return fail}
 if writePairHandoff(filepath.Join(output,"pairing-ready.flag"),scope)!=nil{return fail}
 fmt.Fprintln(out,"FIELD_PAIR_VERIFIED forward removed; private inputs ready")
 return nil
}
