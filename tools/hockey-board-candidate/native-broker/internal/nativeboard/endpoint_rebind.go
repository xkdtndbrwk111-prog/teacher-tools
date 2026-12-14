package nativeboard

// Rebind preparation only. Not a pipe operation and not called by the UI.
// A future trusted native teacher dialog must explicitly confirm the new
// endpoint and full fingerprint. Never discover or accept a new pin silently.
import("context";"encoding/json";"errors";"net";"strings")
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
// Journal migration helper: if and only if the old journal is empty, write a
// stable V2 empty journal. Both old and new endpoint credentials can load it.
// Future atomic DPAPI credential replacement may occur only after this step.
// It is not an activation or rebind authorization.
func prepareEmptyRebindJournal(j *Journal,old,next Credential)error{
 if j==nil||old.BoardID!=next.BoardID||old.Token!=next.Token||old.ClassID!=next.ClassID||old.ClassLabel!=next.ClassLabel||strings.TrimSpace(next.Token)==""{return errors.New("rebind identity mismatch")}
 a,e:=NewJournal(j.path,old);if e!=nil||a.owner!=j.owner||a.stableOwner!=j.stableOwner{return errors.New("old journal mismatch")}
 b,e:=NewJournal(j.path,next);if e!=nil||b.stableOwner!=a.stableOwner{return errors.New("new journal mismatch")}
 i,e:=j.Load();if e!=nil||i!=nil{return errors.New("journal not settled")}
 raw,e:=json.Marshal(journalData{2,j.stableOwner,nil});if e!=nil{return e};defer clear(raw);return saveProtected(j.path,raw)
}
