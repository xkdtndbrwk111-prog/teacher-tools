package nativeboard

import("encoding/json";"io";"time")

// Trusted local operator input only; never from the WebView, command-line
// flags, cloud response or logs. Limit input and reject unknown/duplicate
// properties including nested objects.
func parseDualProvision(in io.Reader,now time.Time)(Credential,dualProfile,error){
 var z Credential;var d dualProfile
 raw,e:=io.ReadAll(io.LimitReader(in,32769));if e!=nil||len(raw)>32768{return z,d,errDualProfile};defer clear(raw)
 var q struct{Credential json.RawMessage `json:"credential"`;Dual json.RawMessage `json:"dual"`}
 if !strictObject(raw,[]string{"credential","dual"},&q){return z,d,errDualProfile}
 if !strictObject(q.Credential,[]string{"endpoint","pin","boardId","token","classId","classLabel"},&z)||!validCredential(z,false)||z.Token==""{return Credential{},dualProfile{},errDualProfile}
 if !strictObject(q.Dual,[]string{"version","adbPid","adbPort","adbPath","adbPin","serial","endpoint","publishable","jwt","session","board","boot","key"},&d)||!d.valid(z,now){return Credential{},dualProfile{},errDualProfile}
 return z,d,nil
}
