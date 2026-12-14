package main
import("encoding/json";"errors")
type boardRoomCommand struct{CommandID string `json:"commandId"`;ExpectedRevision uint64 `json:"expectedRevision"`;RoomID string `json:"roomId"`}
type boardHostStatus struct{
 HostBoot string `json:"hostBoot"`
 SessionID string `json:"sessionId"`
 Phase string `json:"phase"`
 StartAt *float64 `json:"startAt"`
 AdmissionOpen bool `json:"admissionOpen"`
 Joined int `json:"joined"`
 Connected int `json:"connected"`
 Reservation *struct{ReservationID string `json:"reservationId"`;SetupDigest string `json:"setupDigest"`} `json:"reservation"`
}
func(m *Main) boundBoardStatus(r Room)(boardHostStatus,error){
 var v boardHostStatus
 raw,e:=m.controlStatus(r.ID);if e!=nil{return v,e}
 if json.Unmarshal(raw,&v)!=nil||r.Binding==nil||v.HostBoot!=r.ServerBoot||v.SessionID!=r.Binding.GameSessionID||v.Reservation==nil||v.Reservation.ReservationID!=r.ID||v.Reservation.SetupDigest!=r.Binding.SetupDigest||v.Joined<0||v.Joined>r.Seats||v.Connected<0||v.Connected>v.Joined{return v,errors.New("host status mismatch")}
 return v,nil
}
// Receipt precedes external side effects. A retry is explicit and first reads
// authoritative host status. No new command can supersede an uncertain intent.
func(m *Main) boardRoomCommand(id,token,action string,q boardRoomCommand)(map[string]any,error){
 m.boardMu.Lock();defer m.boardMu.Unlock()
 if !hex48(q.CommandID)||!hex48(q.RoomID)||q.ExpectedRevision==0{return nil,errors.New("invalid command")}
 switch action{case "setup","ready","start":default:return nil,errors.New("unsupported command")}
 raw,_:=json.Marshal(q);digest:=controlDigest(append([]byte(action+":"),raw...));key:=id+":"+q.CommandID
 receiptOut:=func()map[string]any{return map[string]any{"roomId":q.RoomID,"commandId":q.CommandID,"action":action}}
 m.mu.Lock()
 b,ok:=m.boardAuthLocked(id,token);r,found:=m.data.Rooms[q.RoomID]
 if !ok||!found||!ownBoardRoom(r,b){m.mu.Unlock();return nil,errors.New("unauthorized")}
 if m.data.BoardAbandoned[key]{m.mu.Unlock();return nil,errors.New("command retired")}
 existing,has:=m.data.BoardReceipts[key]
 if has{if existing.Action!=action||existing.Digest!=digest||existing.RoomID!=q.RoomID{m.mu.Unlock();return nil,errors.New("command conflict")};if !existing.Pending{m.mu.Unlock();return receiptOut(),nil};if r.Complete&&!r.Quarantined{d:=cloneState(m.data);if reconcileSettledBoardReceipts(&d,r){e:=m.persistAuxLocked(d);m.mu.Unlock();if e!=nil{return nil,e};return receiptOut(),nil}}}
 if !m.admissionAllowedLocked(){m.mu.Unlock();return nil,errors.New("admission paused")}
 if r.Complete||r.Quarantined||!m.liveLocked(r.Server)||m.sessions[r.Server].Epoch!=r.ServerEpoch{m.mu.Unlock();return nil,errors.New("room unavailable")}
 if !has&&m.revision!=q.ExpectedRevision{m.mu.Unlock();return nil,errors.New("stale revision")}
 for k,x:=range m.data.BoardReceipts{if k!=key&&x.RoomID==r.ID&&x.Pending{m.mu.Unlock();return nil,errors.New("reconcile pending command first")}}
 if action=="setup"&&r.Active||action!="setup"&&(r.Binding==nil||!hex48(r.Binding.GameSessionID))||action=="start"&&!r.BoardRoom.Classes[0].Ready{m.mu.Unlock();return nil,errors.New("invalid room phase")}
 if !has&&len(m.data.BoardReceipts)>=10000{m.mu.Unlock();return nil,errors.New("receipt capacity")}
 // Ready is a local atomic mutation. It does not imply students are ready.
 if action=="ready"{
  if r.Active{m.mu.Unlock();return nil,errors.New("already started")}
  d:=cloneState(m.data);x:=d.Rooms[r.ID];x.BoardRoom.Classes[0].Ready=true;d.Rooms[r.ID]=x
  d.BoardReceipts[key]=BoardReceipt{BoardID:id,CommandID:q.CommandID,Digest:digest,RoomID:r.ID,Action:action}
  e:=m.commitLocked(d);m.mu.Unlock();if e!=nil{return nil,e};return receiptOut(),nil
 }
 m.mu.Unlock()
 // Validate the current host state before persisting an external intent, so
 // ordinary precondition failures do not leave a pending command.
 if action=="start"{
  v,e:=m.boundBoardStatus(r);if e!=nil{return nil,e}
  if v.Phase!="playing"&&v.StartAt==nil&&(v.Phase!="waiting"||!v.AdmissionOpen||!requiredStudents(r,v.Joined,v.Connected)){return nil,errors.New("waiting for two connected students")}
  if !has&&(v.Phase=="playing"||v.StartAt!=nil){return nil,errors.New("already started")}
 }else if r.Binding!=nil&&hex48(r.Binding.GameSessionID){
  if _,e:=m.boundBoardStatus(r);e!=nil{return nil,e}
 }
 m.mu.Lock()
 current:=m.data.Rooms[r.ID]
 if !m.admissionAllowedLocked(){m.mu.Unlock();return nil,errors.New("admission paused")}
 if !has&&m.revision!=q.ExpectedRevision||current.Complete||current.Quarantined||current.ServerEpoch!=r.ServerEpoch||m.sessions[r.Server].Epoch!=r.ServerEpoch{m.mu.Unlock();return nil,errors.New("room changed")}
 if !has{d:=cloneState(m.data);d.BoardReceipts[key]=BoardReceipt{BoardID:id,CommandID:q.CommandID,Digest:digest,RoomID:r.ID,Action:action,Pending:true};if e:=m.persistAuxLocked(d);e!=nil{m.mu.Unlock();return nil,e}}
 m.mu.Unlock()
 if action=="setup"{
  if r.Binding==nil||!hex48(r.Binding.GameSessionID){
   setup:=boardRoomSetup(r)
   if _,e:=m.controlSetup(r.ID,setup);e!=nil{return nil,e}
  }
 }else{
  v,e:=m.boundBoardStatus(r);if e!=nil{return nil,e}
  if v.Phase=="playing"||v.StartAt!=nil{
   if e=m.start(r.ID,bindingProof{Server:r.Server,Boot:r.ServerBoot,Session:r.Binding.GameSessionID});e!=nil{return nil,e}
  }else{
   if v.Phase!="waiting"||!v.AdmissionOpen||!requiredStudents(r,v.Joined,v.Connected){return nil,errors.New("not ready")}
   if _,e=m.controlPrepare(r.ID,json.RawMessage(`{"delayMs":3000}`));e!=nil{return nil,e}
  }
 }
 m.mu.Lock();defer m.mu.Unlock();d:=cloneState(m.data);x:=d.BoardReceipts[key]
 if x.Digest!=digest||x.Action!=action{return nil,errors.New("receipt changed")};if !x.Pending{return receiptOut(),nil}
 x.Pending=false;d.BoardReceipts[key]=x;if e:=m.persistAuxLocked(d);e!=nil{return nil,e};return receiptOut(),nil
}
func(m *Main) boardInvitation(id,token,roomID string)(map[string]any,error){
 m.boardMu.Lock();defer m.boardMu.Unlock()
 m.mu.RLock();b,ok:=m.boardAuthLocked(id,token);r,found:=m.data.Rooms[roomID];sess:=m.sessions[r.Server];m.mu.RUnlock()
 if !ok||!found||!ownBoardRoom(r,b)||r.Complete||r.Binding==nil||!hex48(r.Binding.GameSessionID){return nil,errors.New("invitation unavailable")}
 status,e:=m.boundBoardStatus(r);if e!=nil||(status.Phase!="waiting"&&status.Phase!="playing"){return nil,errors.New("admission unavailable")}
 // After admission closes the same class link is usable only with a previously saved student credential. The host still rejects all fresh joins.
 rejoinOnly:=!status.AdmissionOpen||status.StartAt!=nil||status.Phase=="playing"
 raw,e:=m.controlInvitations(roomID);if e!=nil{return nil,e}
 var v struct{SessionID string `json:"sessionId"`;Classes []struct{ClassID string `json:"classId"`;EntryToken string `json:"entryToken"`} `json:"classes"`}
 if json.Unmarshal(raw,&v)!=nil||v.SessionID!=r.Binding.GameSessionID||len(v.Classes)!=1||v.Classes[0].ClassID!="A"||!hex48(v.Classes[0].EntryToken){return nil,errors.New("invitation binding mismatch")}
 m.mu.RLock();defer m.mu.RUnlock();current:=m.data.Rooms[roomID];now:=m.sessions[r.Server]
 if current.Complete||current.Quarantined||now.Boot!=sess.Boot||now.Epoch!=sess.Epoch||now.Endpoint!=sess.Endpoint||!m.liveLocked(r.Server){return nil,errors.New("invitation stale")}
 return map[string]any{"roomId":roomID,"classId":b.ClassID,"p5Boot":m.boardBoot,"sessionId":v.SessionID,"studentEndpoint":"http://"+sess.Endpoint,"entryToken":v.Classes[0].EntryToken,"url":"http://"+sess.Endpoint+"/#entry="+v.Classes[0].EntryToken,"rejoinOnly":rejoinOnly},nil
}
