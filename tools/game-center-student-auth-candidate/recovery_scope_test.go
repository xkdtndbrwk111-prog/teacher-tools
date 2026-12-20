package studentauth

import (
 "os"
 "strings"
 "testing"
 "time"
)

func TestRecoveryScopePersistedBindingAndIsolation(t *testing.T){
 f:=newFixture(t)
 x:=bind(t,f.s,qr(t,f.s,a),7)
 y:=bind(t,f.s,qr(t,f.s,b),7)
 z:=bind(t,f.s,qr(t,f.s,a),12)
 sx,e:=f.s.RecoveryScope(x);if e!=nil||!validHash.MatchString(sx){t.Fatal("first scope",e)}
 sy,e:=f.s.RecoveryScope(y);if e!=nil||sx==sy{t.Fatal("cross class",e)}
 sz,e:=f.s.RecoveryScope(z);if e!=nil||sx==sz||sy==sz{t.Fatal("cross student",e)}
 p,_,e:=f.s.Authenticate(x);if e!=nil{t.Fatal(e)}
 evidence,e:=f.s.RegistrationEvidence(p);if e!=nil{t.Fatal(e)}
 if sx==x||sx==hash(x)||sx==evidence.Generation{t.Fatal("credential/internal evidence projected")}
 if _,_,e=f.s.Authenticate(sx);e!=ErrDenied{t.Fatal("scope accepted as credential",e)}
 if _,e=f.s.RecoveryScope(sx);e!=ErrDenied{t.Fatal("scope accepted as session",e)}
 raw,e:=os.ReadFile(f.path);if e!=nil||strings.Contains(string(raw),sx){t.Fatal("scope needlessly stored",e)}
 f.s,e=Open(f.path,false,func()time.Time{return f.now});if e!=nil{t.Fatal(e)}
 if _,e=f.s.RecoveryScope(x);e!=ErrStale{t.Fatal("missing fresh roster accepted",e)}
 if e=f.s.SetRoster(a,rev,rosterA);e!=nil{t.Fatal(e)}
 if v,e:=f.s.RecoveryScope(x);e!=nil||v!=sx{t.Fatal("restart changed scope",e)}
 changed:=append([]Student{},rosterA...);changed[0].Number=30;changed[0].Name="변경"
 if e=f.s.SetRoster(a,strings.Repeat("b",64),changed);e!=nil{t.Fatal(e)}
 if v,e:=f.s.RecoveryScope(x);e!=nil||v!=sx{t.Fatal("name/number changed scope",e)}
 changed[0].Excluded=true
 if e=f.s.SetRoster(a,strings.Repeat("c",64),changed);e!=nil{t.Fatal(e)}
 if _,e=f.s.RecoveryScope(x);e!=ErrDenied{t.Fatal("excluded session accepted",e)}
}
func TestRecoveryScopeRevocationAndReregistration(t *testing.T){
 f:=newFixture(t)
 q:=qr(t,f.s,a);claim,_:=begin(t,f.s,q)
 for _,v:=range []string{"",q,claim,strings.Repeat("0",64)}{if _,e:=f.s.RecoveryScope(v);e!=ErrDenied{t.Fatal("unauthenticated scope issued",e)}}
 x:=bind(t,f.s,q,7);sx,e:=f.s.RecoveryScope(x);if e!=nil{t.Fatal(e)}
 if e=f.s.Revoke(a,"s1");e!=nil{t.Fatal(e)}
 if _,e=f.s.RecoveryScope(x);e!=ErrDenied{t.Fatal("revoked scope renewed",e)}
 y:=bind(t,f.s,qr(t,f.s,a),7)
 sy,e:=f.s.RecoveryScope(y);if e!=nil||sy==sx{t.Fatal("reregister did not rotate namespace",e)}
 if e=f.s.RevokeAll(a);e!=nil{t.Fatal(e)}
 f.s,e=Open(f.path,false,func()time.Time{return f.now});if e!=nil{t.Fatal(e)}
 if e=f.s.SetRoster(a,rev,rosterA);e!=nil{t.Fatal(e)}
 for _,v:=range []string{x,y}{if _,e=f.s.RecoveryScope(v);e!=ErrDenied{t.Fatal("revoked session recovered",e)}}
}
