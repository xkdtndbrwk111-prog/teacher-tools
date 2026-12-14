package nativeboard

import "errors"

// Pure transition rehearsal. The actual authenticated P5 identity proof,
// server-owned epoch fence, transport draining, persistent journal and
// read-only projections must be wired before this may authorize production.
type switchIdentity struct{Server,Board,Class,Boot string}
type switchPath string
const (
 switchUSB switchPath="usb"
 switchCloud switchPath="supabase"
)
type switchState struct{
 Identity switchIdentity
 Active,Target switchPath
 Epoch uint64
 PendingID string
}
type switchObservation struct{
 USBReady,CloudReady,CloudApproved bool
 // Security errors are not ordinary unplug/reachability failures.
 SecurityFault bool
}
func(s switchState)begin(o switchObservation)(switchState,error){
 if o.SecurityFault{s.Active="";s.Target="";return s,errors.New("transport trust failure")}
 var target switchPath
 if o.USBReady{target=switchUSB}else if o.CloudApproved&&o.CloudReady{target=switchCloud}
 if target==s.Target&&s.Target!=""{return s,nil}
 if target==s.Active&&target!=""&&s.Target==""{return s,nil}
 if s.Epoch==^uint64(0){s.Active="";s.Target="";return s,errors.New("transport epoch exhausted")}
 s.Epoch++
 s.Active=""
 s.Target=target
 if target==""{return s,errors.New("no verified transport ready")}
 return s,nil
}
type switchProof struct{
 Target switchPath
 Epoch uint64
 Identity switchIdentity
 // Must be authoritative P5 proof, not inferred from a relay delivery ACK.
 FenceConfirmed,ProjectionVerified,OldSenderStopped,ReceiptPersisted bool
 ReceiptID,ReceiptState string
}
func(s switchState)finish(p switchProof)(switchState,error){
 fail:=errors.New("transition not verified")
 if s.Target==""||p.Target!=s.Target||p.Epoch!=s.Epoch||!p.FenceConfirmed||!p.ProjectionVerified||!p.OldSenderStopped||p.Identity!=s.Identity{return s,fail}
 if s.Identity.Server==""||s.Identity.Board==""||s.Identity.Class==""||s.Identity.Boot==""{return s,fail}
 if s.PendingID!=""{
  if p.ReceiptID!=s.PendingID{return s,fail}
  switch p.ReceiptState{
  case "committed","abandoned":
   if !p.ReceiptPersisted{return s,fail}
   s.PendingID=""
  case "pending","missing":
   // Switch transport for reads, but keep command gate closed.
  default:return s,fail
  }
 }else if p.ReceiptID!=""||p.ReceiptState!=""{return s,fail}
 s.Active=s.Target;s.Target=""
 return s,nil
}
func(s switchState)canMutate()bool{return s.Active!=""&&s.Target==""&&s.PendingID==""}
func(s switchState)detailAllowed()bool{return s.Active==switchUSB&&s.Target==""}
func(s switchState)minimalRelayAllowed()bool{return s.Active==switchCloud&&s.Target==""}
