package main
import("os";"encoding/json";"errors";"path/filepath";"io";"bytes";"math")
const offlineMaxState=64<<20
type offlineAuditReport struct {
 Kind string `json:"kind"`
 StateValid bool `json:"stateValid"`
 ReadOnly bool `json:"readOnly"`
 QuiescenceVerified bool `json:"quiescenceVerified"`
 RebindAuthorized bool `json:"rebindAuthorized"`
 Retention retentionAudit `json:"retention"`
}
// The caller must hold the exclusive owner lease before relying on a
// stopped-state snapshot. This command NEVER claims process quiescence,
// host record consistency, rebind authorization, or deletion authorization.
func offlineStateAudit(configPath,statePath string)(offlineAuditReport,error){
 fail:=errors.New("invalid offline audit input")
 out:=offlineAuditReport{Kind:"p5-offline-audit-v1",ReadOnly:true}
 for _,p:=range []string{configPath,statePath}{
  abs,e:=filepath.Abs(p);if e!=nil{return out,fail};real,e:=filepath.EvalSymlinks(abs);if e!=nil||real!=abs{return out,fail}
  st,e:=os.Lstat(abs);if e!=nil||!st.Mode().IsRegular()||st.Mode().Perm()&0077!=0||st.Size()<=0||st.Size()>offlineMaxState{return out,fail}
 }
 raw,e:=os.ReadFile(configPath);if e!=nil||len(raw)>65536{return out,fail}
 var cfg Config;dec:=json.NewDecoder(bytes.NewReader(raw));dec.DisallowUnknownFields();if dec.Decode(&cfg)!=nil||dec.Decode(new(any))!=io.EOF{return out,fail}
 m,e:=loadMain(statePath,cfg,true);if e!=nil||m.data.Revision>math.MaxUint64-revisionBlockSize-1{return out,fail}
 out.StateValid=true;out.Retention=m.retentionAudit()
 return out,nil
}
