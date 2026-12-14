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
type transitionJournal struct{path,owner,boot string}
type transitionDisk struct{Version int `json:"version"`;Owner string `json:"owner"`;Transition *transitionRecord `json:"transition"`}
func newTransitionJournal(path string,c Credential,d dualProfile)*transitionJournal{
 // Bind profile to the exact paired board and sealed session, not just class.
 b,_:=json.Marshal(struct{Credential Credential;Session,Boot,Key string}{c,d.Session,d.Boot,d.Key})
 sum:=sha256.Sum256(b);clear(b)
 return &transitionJournal{path,hex.EncodeToString(sum[:]),d.Boot}
}
func(j *transitionJournal)Load()(*transitionRecord,error){
 raw,e:=loadProtected(j.path);if errors.Is(e,os.ErrNotExist){return nil,nil};if e!=nil{return nil,e};defer clear(raw)
 var d transitionDisk
 if json.Unmarshal(raw,&d)!=nil||d.Version!=1||d.Owner!=j.owner||d.Transition!=nil&&!d.Transition.valid(j.boot){return nil,errMinimal}
 return d.Transition,nil
}
func(j *transitionJournal)Save(t *transitionRecord)error{
 if t!=nil&&!t.valid(j.boot){return errMinimal}
 raw,e:=json.Marshal(transitionDisk{1,j.owner,t});if e!=nil{return e};defer clear(raw)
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
func restoreHandoff(c *minimalClient,t *transitionRecord,observed transportState)(*minimalHandoff,error){
 if c==nil||t==nil||!t.valid(c.boot)||observed.Boot!=c.boot{return nil,errMinimal}
 h:=&minimalHandoff{client:c,previous:t.Previous,activationID:t.ActivationID,returnExpected:t.ReturnExpected,returnID:t.ReturnID}
 if !h.knownFence(observed.Fence)&&!h.proposedReturn(observed.Fence){return nil,errMinimal}
 return h,nil
}
