package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
)

func (m *Main) gameMutation(server,room,action string,payload json.RawMessage)(json.RawMessage,error){
	m.controlMu.Lock();defer m.controlMu.Unlock()
	if !hex48(room)||len(payload)==0||payload[0]!='{'||len(payload)>65536||!json.Valid(payload){return nil,errors.New("invalid game mutation")}
	digest:=controlDigest(payload)
	m.mu.Lock()
	if m.storageFault{m.mu.Unlock();return nil,errors.New("storage fault; restart required")}
	if r,ok:=m.data.Rooms[room];ok&&(studentAborted(r)||prebindCancelled(r)){m.mu.Unlock();return nil,errors.New("student outcome fenced")}
	if !studentMutationAllowed(m.data,server,room,action,payload){m.mu.Unlock();return nil,errors.New("student settlement required before result ACK")}
	if (action=="setup"||action=="prepare")&&!m.deviceGroupAvailableLocked(m.data,server){m.mu.Unlock();return nil,errors.New("shared device unavailable before game mutation")}
	sess,ok:=m.sessions[server];if !ok||!m.liveLocked(server){m.mu.Unlock();return nil,errors.New("game host offline")}
	var receipt ControlReceipt;found:=false
	for _,old:=range m.data.ControlReceipts{
		if old.Server==server&&old.Room==room&&old.Action==action&&old.HostBoot==sess.Boot&&old.PayloadSHA256==digest{receipt=old;found=true;break}
	}
	if action=="prepare" {if sr,exists:=m.data.Rooms[room];exists&&sr.StudentGate!=nil{
		if found&&receipt.Status=="pending"{m.mu.Unlock();return nil,errors.New("student prepare outcome unknown; reconcile host status first")}
		if !found {for _,old:=range m.data.ControlReceipts{if old.Room==room&&old.Action=="prepare"{m.mu.Unlock();return nil,errors.New("student prepare already attempted")}};if !studentPreparePayload(sr,server,payload,m.now().UnixMilli())||sess.Epoch!=sr.ServerEpoch||sess.Boot!=sr.ServerBoot{m.mu.Unlock();return nil,errors.New("student payment or start window unavailable")}}
	}}
	if found {
		if receipt.Status=="ok"{out:=append(json.RawMessage(nil),receipt.Payload...);m.mu.Unlock();return out,nil}
		if receipt.Status=="rejected"{m.mu.Unlock();return nil,errors.New("previous game mutation was rejected")}
	} else {
		if (action=="setup"||action=="prepare")&&!m.admissionAllowedLocked(){m.mu.Unlock();return nil,errors.New("admission paused")}
		if len(m.data.ControlReceipts)>=10000{m.mu.Unlock();return nil,errors.New("control receipt capacity reached")}
		id,e:=randomControlID();if e!=nil{m.mu.Unlock();return nil,e}
		receipt=ControlReceipt{CommandID:id,Server:server,Room:room,Action:action,HostBoot:sess.Boot,PayloadSHA256:digest,Status:"pending"}
		d:=cloneState(m.data);d.ControlReceipts[id]=receipt
		if e=m.persistAuxLocked(d);e!=nil{m.mu.Unlock();return nil,e}
	}
	if (action=="setup"||action=="prepare")&&!m.admissionAllowedLocked(){m.mu.Unlock();return nil,errors.New("admission paused")}
	if action=="prepare"{if sr,exists:=m.data.Rooms[room];exists&&sr.StudentGate!=nil&&!studentPreparePayload(sr,server,payload,m.now().UnixMilli()){m.mu.Unlock();return nil,errors.New("student start window expired before dispatch")}}
	m.mu.Unlock()
	response,e:=m.callGameControl(server,room,action,payload,receipt.CommandID,sess)
	if e!=nil{return nil,e} // leave the durable intent pending; retry same command ID
	if response.Status!="ok"&&response.Status!="rejected"{return nil,controlError(response.Status)}
	m.mu.Lock()
	d:=cloneState(m.data);current,ok:=d.ControlReceipts[receipt.CommandID]
	if !ok||current.Server!=server||current.Room!=room||current.Action!=action||current.PayloadSHA256!=digest||current.HostBoot!=receipt.HostBoot||m.sessions[server].Boot!=sess.Boot||m.sessions[server].Epoch!=sess.Epoch{m.mu.Unlock();return nil,errors.New("control receipt changed during request")}
	current.Status=response.Status;current.Payload=append(json.RawMessage(nil),response.Payload...);d.ControlReceipts[receipt.CommandID]=current
	e=m.persistAuxLocked(d);m.mu.Unlock()
	if e!=nil{return nil,e}
	if response.Status!="ok"{return nil,controlError(response.Status)}
	return append(json.RawMessage(nil),response.Payload...),nil
}

func (m *Main) controlStatus(roomID string)(json.RawMessage,error){
	m.mu.RLock();r,ok:=m.data.Rooms[roomID];sess:=m.sessions[r.Server];live:=m.liveLocked(r.Server);m.mu.RUnlock()
	if !ok||!isBoundGame(r.Game)||prebindCancelled(r)||r.Quarantined||!live||sess.Epoch!=r.ServerEpoch{return nil,errors.New("game binding unavailable")}
	resp,e:=m.callGameControl(r.Server,roomID,"status",json.RawMessage(`{}`),"",sess);if e!=nil{return nil,e}
	if resp.Status!="ok"{return nil,controlError(resp.Status)}
	var status struct{HostBoot string `json:"hostBoot"`;SessionID string `json:"sessionId"`;Reservation *struct{ReservationID string `json:"reservationId"`;PriorSessionID string `json:"priorSessionId"`;SetupDigest string `json:"setupDigest"`} `json:"reservation"`;Phase string `json:"phase"`;StartAt *float64 `json:"startAt"`;AdmissionOpen bool `json:"admissionOpen"`;Roster []json.RawMessage `json:"roster"`;Joined int `json:"joined"`;Connected int `json:"connected"`}
	if json.Unmarshal(resp.Payload,&status)!=nil||status.HostBoot!=sess.Boot||!hex48(status.SessionID){return nil,errors.New("invalid authenticated host status")}
	if status.Reservation!=nil&&status.Reservation.ReservationID!=roomID{return nil,errors.New("host reserved by another room")}
	return resp.Payload,nil
}
func (m *Main) controlSetup(roomID string,raw json.RawMessage)(json.RawMessage,error){
	var fields map[string]json.RawMessage
	if uniqueControlJSON(raw)!=nil||json.Unmarshal(raw,&fields)!=nil||fields==nil{return nil,errors.New("invalid setup body")}
	for k:=range fields{switch k{case "mode","classes","durationMs","expected":default:return nil,errors.New("unsupported setup field")}}
	var v struct{Mode string `json:"mode"`;Classes []struct{Capacity int `json:"capacity"`} `json:"classes"`;DurationMS int `json:"durationMs"`;Expected *int `json:"expected"`}
	if json.Unmarshal(raw,&v)!=nil||v.DurationMS<5000||v.DurationMS>300000{return nil,errors.New("invalid setup values")}
	if (v.Mode=="individual"&&len(v.Classes)!=1)||(v.Mode=="class"&&len(v.Classes)!=2)||(v.Mode!="individual"&&v.Mode!="class"){return nil,errors.New("unsupported setup mode")}
	total:=0;for _,c:=range v.Classes{if c.Capacity<1||c.Capacity>150{return nil,errors.New("invalid class capacity")};total+=c.Capacity}
	if v.Expected!=nil&&(*v.Expected<1||*v.Expected>total){return nil,errors.New("invalid expected player count")}
	m.mu.RLock();r,ok:=m.data.Rooms[roomID];sess:=m.sessions[r.Server];live:=m.liveLocked(r.Server);m.mu.RUnlock()
	if !ok||!isBoundGame(r.Game)||prebindCancelled(r)||r.Quarantined||!live||!m.liveAt(sess,m.now())||total!=r.Seats{return nil,errors.New("game reservation unavailable")}
 if r.StudentGate!=nil&&r.StudentGate.Admission!=nil{if !scopedSetupMatches(r,raw){return nil,errors.New("scoped setup differs from frozen roster")};fields["scoped"]=json.RawMessage(`true`)}
 if r.BoardRoom!=nil&&r.BoardRoom.Roster!=nil{expected:=boardRoomSetup(r);var want,got any;if json.Unmarshal(expected,&want)!=nil||json.Unmarshal(raw,&got)!=nil{return nil,errors.New("linked setup invalid")};a,_:=json.Marshal(want);b,_:=json.Marshal(got);if !bytes.Equal(a,b){return nil,errors.New("setup differs from frozen board roster")}}
 if r.Game!=boundGame{if !validPrivateGameConfig(r.Game,v.Mode,total,v.DurationMS)||len(v.Classes)!=1||(isCoopGame(r.Game)||r.Game==hockeyGameID)&&v.Expected!=nil&&*v.Expected!=total{return nil,errors.New("invalid extra game configuration")};fields["gameId"],_=json.Marshal(r.Game)}
	statusRaw,e:=m.controlStatus(roomID);if e!=nil{return nil,e}
	var status struct{SessionID string `json:"sessionId"`;Phase string `json:"phase"`;StartAt *float64 `json:"startAt"`;AdmissionOpen bool `json:"admissionOpen"`;Roster []json.RawMessage `json:"roster"`;Joined int `json:"joined"`;Connected int `json:"connected"`;Reservation *struct{ReservationID string `json:"reservationId"`;PriorSessionID string `json:"priorSessionId"`;SetupDigest string `json:"setupDigest"`} `json:"reservation"`}
	if json.Unmarshal(statusRaw,&status)!=nil||!hex48(status.SessionID){return nil,errors.New("invalid host setup status")}
	prior:=status.SessionID
	if status.Reservation!=nil{
		if status.Reservation.ReservationID!=roomID||!hex48(status.Reservation.PriorSessionID)||!hex64(status.Reservation.SetupDigest){return nil,errors.New("host reservation binding invalid")}
		prior=status.Reservation.PriorSessionID
	}else if status.Phase!="waiting"||status.StartAt!=nil||!status.AdmissionOpen||len(status.Roster)!=0||status.Joined!=0||status.Connected!=0{return nil,errors.New("host setup locked")}
	fields["sessionId"],_=json.Marshal(prior);fields["reservationId"],_=json.Marshal(roomID)
	body,e:=json.Marshal(fields);if e!=nil{return nil,e};digest:=controlDigest(body)
	if status.Reservation!=nil&&status.Reservation.SetupDigest!=digest{return nil,errors.New("existing host setup digest conflicts")}
	if e=m.bindIntent(roomID,r.Server,sess.Boot,prior,digest);e!=nil{return nil,e}
	receipt,e:=m.gameMutation(r.Server,roomID,"setup",body);if e!=nil{return nil,e}
	var got struct{ReservationID string `json:"reservationId"`;PriorSessionID string `json:"priorSessionId"`;SetupDigest string `json:"setupDigest"`;SessionID string `json:"sessionId"`;HostBoot string `json:"hostBoot"`}
	if json.Unmarshal(receipt,&got)!=nil||got.ReservationID!=roomID||got.PriorSessionID!=prior||got.SetupDigest!=digest||got.HostBoot!=sess.Boot||!hex48(got.SessionID)||got.SessionID==prior||got.SessionID==roomID{return nil,errors.New("game setup receipt binding mismatch")}
	if e=m.bindGame(roomID,r.Server,sess.Boot,got.SessionID,digest);e!=nil{return nil,e}
	return receipt,nil
}
func (m *Main) controlPrepare(roomID string,raw json.RawMessage)(json.RawMessage,error){
	var fields map[string]json.RawMessage
	if uniqueControlJSON(raw)!=nil||json.Unmarshal(raw,&fields)!=nil||fields==nil{return nil,errors.New("invalid prepare body")}
	for k:=range fields{if k!="sessionId"&&k!="delayMs"{return nil,errors.New("unsupported prepare field")}}
	var v struct{SessionID string `json:"sessionId"`;DelayMS int `json:"delayMs"`}
	if json.Unmarshal(raw,&v)!=nil||v.DelayMS<0||v.DelayMS>10000{return nil,errors.New("invalid prepare values")}
	m.mu.RLock();r,ok:=m.data.Rooms[roomID];sess:=m.sessions[r.Server];live:=m.liveLocked(r.Server);m.mu.RUnlock()
	if !ok||!isBoundGame(r.Game)||r.Binding==nil||r.Quarantined||!live||sess.Epoch!=r.ServerEpoch{return nil,errors.New("game binding unavailable")}
	if v.SessionID!=""&&v.SessionID!=r.Binding.GameSessionID{return nil,errors.New("game session mismatch")}
	v.SessionID=r.Binding.GameSessionID
 // Prepared student matches require fresh signed all-seat status even when
 // called via the old controlPrepare entry point. Cached/unknown prepare
 // receipts continue through gameMutation's existing no-resend fence.
 if r.StudentGate!=nil&&r.StudentGate.Preparation!=nil{
  m.mu.RLock();prior:=false
  for _,x:=range m.data.ControlReceipts{if x.Room==roomID&&x.Action=="prepare"{prior=true;break}}
  m.mu.RUnlock()
  if !prior&&((r.StudentGate.Payment==nil&&r.StudentGate.TeacherStart==nil)||!m.studentHostReady(r)){return nil,errors.New("student host readiness unavailable")}
 }
	body,e:=json.Marshal(v);if e!=nil{return nil,e}
	out,e:=m.gameMutation(r.Server,roomID,"prepare",body);if e!=nil{return nil,e}
	if r.StudentGate!=nil&&!studentPrepareAccepted(r,out){return nil,errors.New("student host prepare not accepted")}
	if e=m.start(roomID,bindingProof{Server:r.Server,Boot:sess.Boot,Session:v.SessionID});e!=nil{return nil,e}
	return out,nil
}
func (m *Main) controlInvitations(roomID string)(json.RawMessage,error){
	m.mu.RLock();r,ok:=m.data.Rooms[roomID];sess:=m.sessions[r.Server];live:=m.liveLocked(r.Server);m.mu.RUnlock()
	if !ok||!isBoundGame(r.Game)||r.Binding==nil||r.Quarantined||!live||sess.Epoch!=r.ServerEpoch{return nil,errors.New("game binding unavailable")}
	if r.StudentGate!=nil{return nil,errors.New("student admission credentials not implemented")}
	body:=json.RawMessage(`{}`)
	resp,e:=m.callGameControl(r.Server,roomID,"invitations",body,"",sess);if e!=nil{return nil,e}
	if resp.Status!="ok"{return nil,controlError(resp.Status)}
	return resp.Payload,nil
}

func (m *Main) storeRecoveredResult(server,roomID,resultID,recordJSON,gameDigest string,expected Session)error{
	envelope,e:=json.Marshal(map[string]any{"schema":1,"reservationId":roomID,"recordJson":recordJSON});if e!=nil{return e}
	var canonical any;dec:=json.NewDecoder(bytesReader(envelope));dec.UseNumber();if dec.Decode(&canonical)!=nil{return errors.New("invalid recovered result")}
	payload,_:=json.Marshal(canonical)
	return m.change(func(d *persisted)(bool,error){
		r,ok:=d.Rooms[roomID]
		if !ok||r.Server!=server||!isBoundGame(r.Game)||r.Binding==nil||!r.Active&&!r.Complete||!m.liveLocked(server)||m.sessions[server].Boot!=expected.Boot||m.sessions[server].Epoch!=expected.Epoch||m.sessions[server].Endpoint!=expected.Endpoint{return false,errors.New("recovery room unavailable or host identity changed")}
		if studentAborted(r)||teacherAborted(r)||r.StudentGate!=nil&&r.StudentGate.Payment==nil&&(r.StudentGate.TeacherStart==nil||!studentStartAllowed(*d,r)){return false,errors.New("student result unavailable")}
		if !r.Quarantined&&r.ServerEpoch!=m.sessions[server].Epoch{return false,errors.New("recovery requires quarantined host epoch")}
		if !validGameResult(r,resultID,payload){return false,errors.New("invalid original game result")}
		got,ok:=storedGameDigest(r,resultID,payload);if !ok||got!=gameDigest{return false,errors.New("original game digest mismatch")}
		sum:=sha256.Sum256(payload);envelopeDigest:=hex.EncodeToString(sum[:])
		if old,exists:=d.Results[resultID];exists{
			if old.Room!=roomID||old.Digest!=envelopeDigest||old.GameDigest!=gameDigest{return false,errors.New("recovered result conflict")}
			return false,nil
		}
		if r.ResultID!=""&&r.ResultID!=resultID{return false,errors.New("room already references another result")}
		d.Results[resultID]=Result{ID:resultID,Room:roomID,Digest:envelopeDigest,GameDigest:gameDigest,Payload:payload}
		r.Complete=true;r.ResultID=resultID;r.ResultDigest=gameDigest;r.Quarantined=true;r.QuarantineReason="result-awaiting-ack"
		d.Rooms[roomID]=r;return true,nil
	})
}
func bytesReader(b []byte)*bytes.Reader{return bytes.NewReader(b)}

func (m *Main) releaseQuarantine(roomID string)error{
	return m.change(func(d *persisted)(bool,error){
		r,ok:=d.Rooms[roomID];if !ok{return false,errors.New("room not found")}
		if !r.Quarantined{return false,nil}
		res,ok:=d.Results[r.ResultID]
		if !r.Complete||!ok||res.Room!=roomID||!res.Acked||res.GameDigest==""||res.GameDigest!=r.ResultDigest||!studentACKAllowed(*d,r,res.ID,res.GameDigest){return false,errors.New("quarantine requires durable acknowledged result and settlement")}
		r.Quarantined=false;r.QuarantineReason="";r.Active=false;d.Rooms[roomID]=r;reconcileSettledBoardReceipts(d,r);return true,nil
	})
}
func (m *Main) ackRecoveredResult(server,roomID,resultID string)error{
	m.mu.RLock();res,ok:=m.data.Results[resultID];room,roomOK:=m.data.Rooms[roomID];allowed:=studentACKAllowed(m.data,room,resultID,res.GameDigest);m.mu.RUnlock()
	if !allowed{return errors.New("student settlement required before result ACK")}
	if !ok||!roomOK||res.Room!=roomID||room.Server!=server||res.GameDigest==""{return errors.New("stored result unavailable")}
	if res.Acked{return m.releaseQuarantine(roomID)}
	body,e:=json.Marshal(map[string]string{"resultId":resultID,"digest":res.GameDigest});if e!=nil{return e}
	out,e:=m.gameMutation(server,roomID,"resultAck",body);if e!=nil{return e}
	if !parseControlAccepted(out){return errors.New("game host did not confirm result ACK")}
	if e=m.change(func(d *persisted)(bool,error){
		r,ok:=d.Rooms[roomID];if !ok||r.Server!=server||r.ResultID!=resultID{return false,errors.New("result room changed")}
		x,ok:=d.Results[resultID];if !ok||x.Room!=roomID||x.GameDigest!=res.GameDigest||!studentACKAllowed(*d,r,resultID,x.GameDigest){return false,errors.New("stored result or settlement changed")}
		if x.Acked&&!r.Quarantined{return false,nil}
		x.Acked=true;d.Results[resultID]=x;r.Complete=true;r.Active=false;r.Quarantined=true;r.QuarantineReason="result-acknowledged-awaiting-release";d.Rooms[roomID]=r;return true,nil
	});e!=nil{return e}
	return m.releaseQuarantine(roomID)
}

func (m *Main) recoverServerResults(server string){
	m.mu.Lock();if m.recoveryInFlight[server]{m.mu.Unlock();return};m.recoveryInFlight[server]=true;m.mu.Unlock()
	defer func(){m.mu.Lock();delete(m.recoveryInFlight,server);m.mu.Unlock()}()
	m.mu.RLock();rooms:=make([]Room,0)
	for _,r:=range m.data.Rooms{if r.Server==server&&!studentAborted(r)&&!teacherAborted(r)&&isBoundGame(r.Game)&&r.Binding!=nil&&(r.Active||r.Quarantined||r.Complete){rooms=append(rooms,r)}}
	m.mu.RUnlock()
	for _,r:=range rooms{
		rid:=r.ResultID
		if rid==""{rid=controlResultID(r.Binding.GameSessionID)}
		m.mu.RLock();stored,has:=m.data.Results[rid];m.mu.RUnlock()
		if has{
   if r.StudentGate!=nil&&r.StudentGate.Teacher!=nil{if e:=m.confirmTeacherFreeResult(r.ID);e!=nil{continue}}
			if !stored.Acked{_ = m.ackRecoveredResult(server,r.ID,rid)}else if r.Quarantined{_ = m.releaseQuarantine(r.ID)}
			continue
		}
		payload,_:=json.Marshal(map[string]string{"resultId":rid})
		m.mu.RLock();expected,live:=m.sessions[server],m.liveLocked(server);m.mu.RUnlock()
		if !live{continue}
		resp,e:=m.callGameControl(server,r.ID,"results",payload,"",expected)
		if e!=nil||resp.Status!="ok"{continue}
		var got struct{RecordJSON string `json:"recordJson"`;ResultID string `json:"resultId"`;SessionID string `json:"sessionId"`;Digest string `json:"digest"`}
		if json.Unmarshal(resp.Payload,&got)!=nil||got.ResultID!=rid||got.SessionID!=r.Binding.GameSessionID||!hex64(got.Digest)||len(got.RecordJSON)==0||len(got.RecordJSON)>100000{continue}
		if e=m.storeRecoveredResult(server,r.ID,rid,got.RecordJSON,got.Digest,expected);e!=nil{continue}
  if r.StudentGate!=nil&&r.StudentGate.Teacher!=nil{if e=m.confirmTeacherFreeResult(r.ID);e!=nil{continue}}
		_ = m.ackRecoveredResult(server,r.ID,rid)
	}
}
