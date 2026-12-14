package nativeboard

import("encoding/base64";"encoding/json";"path/filepath";"strings";"testing";"time")
func trialPairFixture(t *testing.T,now time.Time)pairProvision{
 t.Helper();p,e:=filepath.Abs("adb.exe");if e!=nil{t.Fatal(e)}
 token:=func(n string)string{v,_:=json.Marshal(map[string]any{"role":"authenticated","iss":pairTrialEndpoint+"/auth/v1","sub":"00000000-0000-0000-0000-00000000000"+n,"session_id":"10000000-0000-0000-0000-00000000000"+n,"exp":now.Add(10*time.Minute).Unix()});return "e30."+base64.RawURLEncoding.EncodeToString(v)+".synthetic"}
 return pairProvision{Credential:Credential{"192.168.1.2:28864",strings.Repeat("a",64),strings.Repeat("b",48),strings.Repeat("c",64),"class-a","Synthetic"},ADB:pairADB{123,5037,p,strings.Repeat("d",64),"TEST"},Relay:pairRelay{pairTrialEndpoint,"sb_publishable_synthetic",strings.Repeat("e",48),token("1"),token("2")}}
}
func TestPairedProvisionSameBootAndSeparateTokens(t *testing.T){
 now:=time.Now();q:=trialPairFixture(t,now)
 encode:=func(q pairProvision)string{b,_:=json.Marshal(map[string]any{"credential":q.Credential,"adb":q.ADB,"relay":q.Relay});return string(b)}
 got,e:=parsePairProvision(strings.NewReader(encode(q)),now);if e!=nil||got!=q{t.Fatal("valid input denied")}
 s:=transportState{Boot:strings.Repeat("f",48)}
 d,p,e:=q.makePair(s,now);if e!=nil||d.Boot!=s.Boot||p.Boot!=s.Boot||d.Board!=p.Board||d.Key!=p.Key||!hexN(d.Key,64)||d.Session!=p.Session||p.Token!=q.Credential.Token||d.JWT!=q.Relay.BoardJWT||p.JWT!=q.Relay.P5JWT||d.JWT==p.JWT{t.Fatal("peer contract mismatch")}
 d2,_,e:=q.makePair(s,now);if e!=nil||d.Key==d2.Key{t.Fatal("fresh key required")}
 b,_:=json.Marshal(p);var m map[string]any;_ = json.Unmarshal(b,&m);if len(m)!=8||strings.Contains(string(b),q.Relay.BoardJWT){t.Fatal("unexpected phone fields")}
 for _,raw:=range []string{encode(q)+"{}",strings.Replace(encode(q),"\"adbPid\":123","\"adbPid\":123,\"adbPid\":123",1),strings.Replace(encode(q),"\"adbPid\":123","\"adbPid\":123,\"boot\":\"manual\"",1)}{if _,e:=parsePairProvision(strings.NewReader(raw),now);e==nil{t.Fatal("invalid input accepted")}}
 q2:=q;q2.Relay.P5JWT=q.Relay.BoardJWT;if _,e:=parsePairProvision(strings.NewReader(encode(q2)),now);e==nil{t.Fatal("same Auth session accepted")}
 q2=q;q2.Relay.Endpoint="https://abcdefghijklmnopqrst.supabase.co";if _,e:=parsePairProvision(strings.NewReader(encode(q2)),now);e==nil{t.Fatal("foreign project accepted")}
 if _,_,e:=q.makePair(transportState{},now);e==nil{t.Fatal("missing boot accepted")}
 s.Fence=transportFence{Epoch:1,Path:"supabase",Boot:s.Boot};if _,_,e:=q.makePair(s,now);e==nil{t.Fatal("active cloud fence accepted")}
 if _,_,e:=q.makePair(transportState{Boot:s.Boot},now.Add(9*time.Minute));e==nil{t.Fatal("near expiry accepted")}
}
