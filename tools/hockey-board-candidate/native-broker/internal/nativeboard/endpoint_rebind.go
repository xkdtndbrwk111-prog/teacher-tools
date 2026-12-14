package nativeboard

// Rebind preparation only. Not a pipe operation and not called by the UI.
// A future trusted native teacher dialog must explicitly confirm the new
// endpoint and full fingerprint. Never discover or accept a new pin silently.
import("context";"errors";"net")
type rebindProbe interface{Me(context.Context)(Identity,error);Current(context.Context)(Current,error)}
func rebindCredential(old Credential,endpoint,pin string)(Credential,error){
 fail:=errors.New("invalid native rebind identity")
 if !validCredential(old,false)||old.Token==""||!validEndpoint(endpoint,false)||!hexN(pin,64){return Credential{},fail}
 _,port,e:=net.SplitHostPort(endpoint);if e!=nil||port!="28864"{return Credential{},fail}
 if old.Endpoint==endpoint&&old.Pin==pin{return Credential{},fail}
 next:=old;next.Endpoint=endpoint;next.Pin=pin;return next,nil
}
func checkRebindProjection(ctx context.Context,p rebindProbe,next Credential)error{
 fail:=errors.New("rebind target not verified or settled")
 id,e:=p.Me(ctx);if e!=nil||id.BoardID!=next.BoardID||id.ClassID!=next.ClassID||id.ClassLabel!=next.ClassLabel{return fail}
 current,e:=p.Current(ctx);if e!=nil||current.Kind!="board-current-v1"||current.ExpectedRevision==0||current.Pending==nil||len(current.Pending)!=0||current.Rooms==nil||len(current.Rooms)!=0||current.AdmissionOpen==nil||*current.AdmissionOpen{return fail}
 v,e:=safeState(State{Current:current},next);if e!=nil||!v.ControlReady{return fail}
 if v.Room!=nil&&(v.Room.Phase!="results"||!v.Room.Available||v.Room.Final==nil||!v.Room.ReviewAvailable||!v.Room.ResultReviewed){return fail}
 return nil
}
// The only preparation done here is authenticated read-only remote
// verification. No credential is written and no command is sent. The
// server must already have been explicitly paused by an authorized owner.
func prepareEndpointRebind(ctx context.Context,old Credential,endpoint,pin string,unresolved bool)(Credential,error){
 if unresolved{return Credential{},errors.New("previous command unresolved")}
 next,e:=rebindCredential(old,endpoint,pin);if e!=nil{return Credential{},e}
 c,e:=New(next);if e!=nil{return Credential{},e};defer c.Close()
 if e=checkRebindProjection(ctx,c,next);e!=nil{return Credential{},e}
 return next,nil
}
