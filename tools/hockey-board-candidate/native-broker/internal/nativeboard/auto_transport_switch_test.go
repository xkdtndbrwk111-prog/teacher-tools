package nativeboard
import "testing"
func TestAutomaticSwitchBothDirections(t *testing.T){
 id:=switchIdentity{"server","board","class","boot"}
 s:=switchState{Identity:id,Active:switchUSB,Epoch:1,PendingID:"cmd"}
 n,e:=s.begin(switchObservation{CloudApproved:true,CloudReady:true});if e!=nil||n.Active!=""||n.Target!=switchCloud||n.canMutate()||n.detailAllowed(){t.Fatal(n,e)}
 p:=switchProof{Target:switchCloud,Epoch:n.Epoch,Identity:id,FenceConfirmed:true,ProjectionVerified:true,OldSenderStopped:true,ReceiptID:"cmd",ReceiptState:"pending"}
 for _,mut:=range []func(*switchProof){func(p *switchProof){p.Epoch--},func(p *switchProof){p.Identity.Server="other"},func(p *switchProof){p.Identity.Boot="new"},func(p *switchProof){p.FenceConfirmed=false},func(p *switchProof){p.OldSenderStopped=false},func(p *switchProof){p.ProjectionVerified=false},func(p *switchProof){p.ReceiptID="other"}}{q:=p;mut(&q);if _,e=n.finish(q);e==nil{t.Fatal("unsafe proof accepted")}}
 n,e=n.finish(p);if e!=nil||n.Active!=switchCloud||n.canMutate()||n.detailAllowed()||!n.minimalRelayAllowed()||n.PendingID!="cmd"{t.Fatal(n,e)}
 n,e=n.begin(switchObservation{USBReady:true,CloudApproved:true,CloudReady:true});if e!=nil||n.Target!=switchUSB||n.canMutate()||n.minimalRelayAllowed(){t.Fatal(n,e)}
 p.Target=switchUSB;p.Epoch=n.Epoch;p.ReceiptState="committed";p.ReceiptPersisted=true
 n,e=n.finish(p);if e!=nil||!n.canMutate()||!n.detailAllowed()||n.minimalRelayAllowed()||n.PendingID!=""{t.Fatal(n,e)}
}
func TestSwitchSecurityAndNoReady(t *testing.T){
 s:=switchState{Identity:switchIdentity{"server","board","class","boot"},Active:switchUSB,Epoch:1}
 if n,e:=s.begin(switchObservation{SecurityFault:true,CloudApproved:true,CloudReady:true});e==nil||n.canMutate(){t.Fatal("trust error treated as unplug")}
 n,e:=s.begin(switchObservation{CloudReady:true});if e==nil||n.canMutate()||n.Active!=""{t.Fatal("unapproved fallback")}
}
