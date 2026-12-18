package nativeboard

import (
 "crypto/rand"
 "encoding/base64"
 "encoding/hex"
 "encoding/json"
 "io"
 "strings"
 "time"
)

// Isolated synthetic trial: same paired board, authenticated P5 boot and
// fresh independent Auth sessions. Local claims only reject bad input;
// the real hosted membership and JWT signature are verified by Supabase.
const pairTrialEndpoint="https://yrmxjqlnaqcjprmyfmio.supabase.co"
type pairADB struct{
 PID uint32 `json:"adbPid"`
 Port int `json:"adbPort"`
 Path string `json:"adbPath"`
 Pin string `json:"adbPin"`
 Serial string `json:"serial"`
}
type pairRelay struct{
 Endpoint string `json:"endpoint"`
 Publishable string `json:"publishable"`
 Session string `json:"session"`
 BoardJWT string `json:"boardJwt"`
 P5JWT string `json:"p5Jwt"`
}
type pairProvision struct{ Credential Credential; ADB pairADB; Relay pairRelay }
type p5PairCredentials struct{
 Endpoint string `json:"endpoint"`
 Publishable string `json:"publishable"`
 JWT string `json:"jwt"`
 Session string `json:"session"`
 Board string `json:"board"`
 Token string `json:"token"`
 Boot string `json:"boot"`
 Key string `json:"key"`
}
type pairClaims struct{
 Sub string `json:"sub"`
 Session string `json:"session_id"`
 Role string `json:"role"`
 Issuer string `json:"iss"`
 Exp int64 `json:"exp"`
}
func pairUUID(s string)bool{
 if len(s)!=36{return false}
 for i,c:=range s{if i==8||i==13||i==18||i==23{if c!='-'{return false}}else if !(c>='0'&&c<='9'||c>='a'&&c<='f'){return false}}
 return true
}
func trialPairClaims(jwt string,now time.Time)(pairClaims,bool){
 var c pairClaims
 p:=strings.Split(jwt,".");if len(p)!=3||len(jwt)>8192{return c,false}
 b,e:=base64.RawURLEncoding.DecodeString(p[1]);if e!=nil||json.Unmarshal(b,&c)!=nil{return c,false}
 return c,pairUUID(c.Sub)&&pairUUID(c.Session)&&c.Role=="authenticated"&&c.Issuer==pairTrialEndpoint+"/auth/v1"&&c.Exp>now.Add(120*time.Second).Unix()&&c.Exp<=now.Add(20*time.Minute).Unix()
}
func(q pairProvision)profile(key string)dualProfile{
 a,r:=q.ADB,q.Relay
 return dualProfile{Version:2,ADBPort:a.Port,ADBPath:a.Path,ADBPin:a.Pin,Serial:a.Serial,Endpoint:r.Endpoint,Publishable:r.Publishable,JWT:r.BoardJWT,Session:r.Session,Board:q.Credential.BoardID,Key:key}
}
func(q pairProvision)valid(now time.Time)bool{
 r:=q.Relay
 if !validCredential(q.Credential,false)||q.Credential.Token==""||r.Endpoint!=pairTrialEndpoint||len(r.Publishable)<23||len(r.Publishable)>255||!strings.HasPrefix(r.Publishable,"sb_publishable_"){return false}
 for _,c:=range strings.TrimPrefix(r.Publishable,"sb_publishable_"){if !(c>='a'&&c<='z'||c>='A'&&c<='Z'||c>='0'&&c<='9'||c=='_'||c=='-'){return false}}
 a,ok:=trialPairClaims(r.BoardJWT,now);b,ok2:=trialPairClaims(r.P5JWT,now)
 // Placeholder values only for validation; never emitted or used as keys.
 return ok&&ok2&&a.Sub!=b.Sub&&a.Session!=b.Session&&q.profile(strings.Repeat("0",64)).valid(q.Credential,now)&& (privateRelayConfig{r.Endpoint,r.Publishable,r.P5JWT,r.Session}).valid(now)
}
func parsePairProvision(in io.Reader,now time.Time)(pairProvision,error){
 var q pairProvision
 raw,e:=io.ReadAll(io.LimitReader(in,32769));if e!=nil||len(raw)>32768{return q,errDualProfile};defer clear(raw)
 var v struct{Credential,ADB,Relay json.RawMessage}
 if !strictObject(raw,[]string{"credential","adb","relay"},&v)||!strictObject(v.Credential,[]string{"endpoint","pin","boardId","token","classId","classLabel"},&q.Credential)||!strictObject(v.ADB,[]string{"adbPid","adbPort","adbPath","adbPin","serial"},&q.ADB)||!strictObject(v.Relay,[]string{"endpoint","publishable","session","boardJwt","p5Jwt"},&q.Relay)||!q.valid(now){return pairProvision{},errDualProfile}
 return q,nil
}
// Call only after live USB authentication. No caller-supplied P5 boot or
// encryption key. A fresh 256-bit key is shared by precisely these two peers.
func(q pairProvision)makePair(s transportState,now time.Time)(dualProfile,p5PairCredentials,error){
 if !q.valid(now)||!hexN(s.Boot,48)||s.Fence.Epoch!=0&&(s.Fence.Path!="usb"||s.Fence.Boot!=s.Boot){return dualProfile{},p5PairCredentials{},errDualProfile}
 var k [32]byte;defer clear(k[:]);if _,e:=rand.Read(k[:]);e!=nil{return dualProfile{},p5PairCredentials{},errDualProfile}
 d:=q.profile(hex.EncodeToString(k[:]))
 // The phone handoff carries the live authenticated boot; the board profile
 // stores none (F0) and re-reads boot from P5 at every activation.
 return d,p5PairCredentials{d.Endpoint,d.Publishable,q.Relay.P5JWT,d.Session,d.Board,q.Credential.Token,s.Boot,d.Key},nil
}
