package nativeboard

import("crypto/sha256";"encoding/hex";"encoding/json";"errors";"os")

// A separate DPAPI record tracks transport CAS intent, never game commands.
// The existing command journal remains authoritative for command receipts.
type transitionRecord struct{
 Previous transportFence `json:"previous"`
 ActivationID string `json:"activationId"`
 ReturnExpected transportFence `json:"returnExpected"`
 ReturnID string `json:"returnId"`
}
func(t transitionRecord)valid(boot string)bool{
 p:=t.Previous
 if !hexN(boot,48)||p.Boot!=boot||p.Path!="usb"||p.Epoch==0||p.Epoch==^uint64(0)||!hexN(p.RequestID,48)||!hexN(t.ActivationID,48){return false}
 if t.ReturnID==""{return t.ReturnExpected==(transportFence{})}
 if !hexN(t.ReturnID,48)||t.ReturnExpected.Epoch==^uint64(0){return false}
 return t.ReturnExpected==p||t.ReturnExpected==(transportFence{p.Epoch+1,"supabase",boot,t.ActivationID})
}
type transitionStore interface{Load()(*transitionRecord,error);Save(*transitionRecord)error}
// v2 (F0): bound to the exact paired board and sealed session, not to a
// stored P5 boot. Each record is validated against its own recorded boot,
// and restoreHandoff requires the authenticated runtime boot to match it.
// legacyOwner (from the verified v1 backup) only lets a pre-migration v1
// record be read; any save rewrites it as v2.
type transitionJournal struct{path,owner,legacyOwner string}
type transitionDisk struct{Version int `json:"version"`;Owner string `json:"owner"`;Transition *transitionRecord `json:"transition"`}
func transitionOwner(c Credential,session,boot,key string)string{
 var b []byte
 if boot==""{b,_=json.Marshal(struct{Credential Credential;Session,Key string}{c,session,key})}else{b,_=json.Marshal(struct{Credential Credential;Session,Boot,Key string}{c,session,boot,key})}
 sum:=sha256.Sum256(b);clear(b);return hex.EncodeToString(sum[:])
}
func newTransitionJournal(path string,c Credential,d dualProfile,legacyBoot string)*transitionJournal{
 j:=&transitionJournal{path:path,owner:transitionOwner(c,d.Session,"",d.Key)}
 if hexN(legacyBoot,48){j.legacyOwner=transitionOwner(c,d.Session,legacyBoot,d.Key)}
 return j
}
func(j *transitionJournal)Load()(*transitionRecord,error){
 raw,e:=loadProtected(j.path);if errors.Is(e,os.ErrNotExist){return nil,nil};if e!=nil{return nil,e};defer clear(raw)
 var d transitionDisk
 if json.Unmarshal(raw,&d)!=nil{return nil,errMinimal}
 switch{
 case d.Version==2&&d.Owner==j.owner:
 case d.Version==1&&j.legacyOwner!=""&&d.Owner==j.legacyOwner:
 default:return nil,errMinimal
 }
 if d.Transition!=nil&&!d.Transition.valid(d.Transition.Previous.Boot){return nil,errMinimal}
 return d.Transition,nil
}
func(j *transitionJournal)Save(t *transitionRecord)error{
 if t!=nil&&!t.valid(t.Previous.Boot){return errMinimal}
 raw,e:=json.Marshal(transitionDisk{2,j.owner,t});if e!=nil{return e};defer clear(raw)
 return saveProtected(j.path,raw)
}
func(h *minimalHandoff)record()*transitionRecord{return &transitionRecord{h.previous,h.activationID,h.returnExpected,h.returnID}}
func(m *Manager)saveTransition(h *minimalHandoff)error{
 if m.transitions==nil{return nil} // legacy/injected candidate fixtures
 if h==nil{return m.transitions.Save(nil)}
 return m.transitions.Save(h.record())
}
// Reconstruct only the exact recorded transition, never invent a new cloud
// activation or infer ownership from the current server fence alone.
// A verified P5 restart (new boot, server fence still this transition's own)
// is accepted the same way (minimalHandoff.restartedReturn).
func restoreHandoff(c *minimalClient,t *transitionRecord,observed transportState)(*minimalHandoff,error){
 if c==nil||t==nil||!t.valid(c.boot){return nil,errMinimal}
 h:=&minimalHandoff{client:c,previous:t.Previous,activationID:t.ActivationID,returnExpected:t.ReturnExpected,returnID:t.ReturnID}
 if h.restartedReturn(observed){return h,nil}
 if observed.Boot!=c.boot||!h.knownFence(observed.Fence)&&!h.proposedReturn(observed.Fence){return nil,errMinimal}
 return h,nil
}
