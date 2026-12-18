package main
import("os";"encoding/json";"errors";"path/filepath";"io";"bytes")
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
func loadOfflineMain(configPath,statePath string)(*Main,error){
 fail:=errors.New("invalid offline audit input")
 for _,p:=range []string{configPath,statePath}{
  abs,e:=filepath.Abs(p);if e!=nil{return nil,fail};real,e:=filepath.EvalSymlinks(abs);if e!=nil||real!=abs{return nil,fail}
  st,e:=os.Lstat(abs);if e!=nil||!st.Mode().IsRegular()||st.Mode().Perm()&0077!=0||st.Size()<=0||st.Size()>offlineMaxState{return nil,fail}
 }
 raw,e:=os.ReadFile(configPath);if e!=nil||len(raw)>65536{return nil,fail}
 var cfg Config;dec:=json.NewDecoder(bytes.NewReader(raw));dec.DisallowUnknownFields();if dec.Decode(&cfg)!=nil||dec.Decode(new(any))!=io.EOF{return nil,fail}
 m,e:=loadMain(statePath,cfg,true);if e!=nil||m.data.Revision>^uint64(0)-revisionBlockSize-1{return nil,fail}
 return m,nil
}

func offlineStateAudit(configPath,statePath string)(offlineAuditReport,error){
 out:=offlineAuditReport{Kind:"p5-offline-audit-v1",ReadOnly:true}
 m,e:=loadOfflineMain(configPath,statePath);if e!=nil{return out,e}
 out.StateValid=true;out.Retention=m.retentionAudit();return out,nil
}
