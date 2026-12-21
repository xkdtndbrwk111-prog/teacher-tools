package nativeboard

import(
 "context"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "errors"
 "os"
 "sync"
)

// A journal must be durably replaced BEFORE sending the mutation. One native
// owner per board/profile; this manager serializes all its calls.
type Intent struct{
 Boot string `json:"boot"`
 Action string `json:"action"`
 Open *Open `json:"open,omitempty"`
 Command *Command `json:"command,omitempty"`
}
func(i Intent)id()string{if i.Open!=nil{return i.Open.CommandID};if i.Command!=nil{return i.Command.CommandID};return ""}
func(i Intent)valid()bool{
 if !hexN(i.Boot,48)||!hexN(i.id(),48){return false}
 if i.Action=="open"{q:=i.Open;return i.Command==nil&&q!=nil&&q.ExpectedRevision>0&&validOpenGame(q.Game,q.Seats,q.DurationMS)&&q.Mode=="individual"&&q.Scope=="private"&&(q.Roster==nil||(q.Game=="puzzle-bubble"||q.Game=="air-hockey")&&validRoomRoster(q.Roster,q.Seats))}
 switch i.Action{case "setup","ready","start","cancel":default:return false}
 return i.Open==nil&&i.Command!=nil&&i.Command.ExpectedRevision>0&&hexN(i.Command.RoomID,48)
}
type journalData struct{Version int `json:"version"`;Owner string `json:"owner"`;Intent *Intent `json:"intent"`}
// DPAPI journal binds to the full native credential without storing it.
type Journal struct{path,owner string}
func NewJournal(path string,c Credential)(*Journal,error){
 if path==""||!validCredential(c,false)||c.Token==""{return nil,errors.New("invalid journal owner")}
 b,_:=json.Marshal(c);sum:=sha256.Sum256(b);clear(b);return &Journal{path,hex.EncodeToString(sum[:])},nil
}
func(j *Journal)Load()(*Intent,error){
 raw,e:=loadProtected(j.path);if errors.Is(e,os.ErrNotExist){return nil,nil};if e!=nil{return nil,e};defer clear(raw)
 var d journalData;if json.Unmarshal(raw,&d)!=nil||d.Version!=1||d.Owner!=j.owner||d.Intent!=nil&&!d.Intent.valid(){return nil,errors.New("invalid journal or owner changed")}
 return d.Intent,nil
}
func(j *Journal)Save(i *Intent)error{
 if i!=nil&&!i.valid(){return errors.New("invalid intent")}
 raw,e:=json.Marshal(journalData{1,j.owner,i});if e!=nil{return e};defer clear(raw);return saveProtected(j.path,raw)
}
type intentStore interface{Load()(*Intent,error);Save(*Intent)error}
type transport interface{
 Current(context.Context)(Current,error)
 ReceiptState(context.Context,string)(ReceiptState,error)
 AbandonMissing(context.Context,string,string)error
 Open(context.Context,Open)(Receipt,error)
 Command(context.Context,string,Command)(Receipt,error)
}
type Manager struct{
 mu sync.Mutex
 net transport
 store intentStore
 transitions transitionStore
 intent *Intent
 lastBoot string
 lastRevision uint64
 retired map[string]bool
}
func NewManager(c *Client,j *Journal)(*Manager,error){
 if c==nil||j==nil{return nil,errors.New("native client and journal required")}
 expected,e:=NewJournal(j.path,c.credential);if e!=nil||expected.owner!=j.owner{return nil,errors.New("journal owner mismatch")}
 return newManager(c,j)
}
func newManager(c transport,j intentStore)(*Manager,error){
 i,e:=j.Load();if e!=nil{return nil,e};if i!=nil&&!i.valid(){return nil,errors.New("invalid stored intent")}
 return &Manager{net:c,store:j,intent:i,retired:map[string]bool{}},nil
}
func(m *Manager)read(ctx context.Context)(Current,error){
 s,e:=m.net.Current(ctx);if e!=nil{return Current{},e}
 if !hexN(s.P5Boot,48)||s.Revision==0||s.ExpectedRevision==0||m.retired[s.P5Boot]||s.P5Boot==m.lastBoot&&s.Revision<=m.lastRevision{return Current{},errors.New("stale full read")}
 if m.lastBoot!=""&&s.P5Boot!=m.lastBoot{m.retired[m.lastBoot]=true}
 m.lastBoot=s.P5Boot;m.lastRevision=s.Revision;return s,nil
}
type State struct{Current Current;Unresolved bool;Receipt string}
func(m *Manager)refresh(ctx context.Context)(State,error){
 s,e:=m.read(ctx);if e!=nil{return State{},e}
 out:=State{Current:s,Unresolved:m.intent!=nil}
 if m.intent==nil{return out,nil}
 out.Current.ControlReady=false
 i:=m.intent
 r,e:=m.net.ReceiptState(ctx,i.id());if e!=nil{return out,e}
 if r.P5Boot!=s.P5Boot||r.CommandID!=i.id(){return out,errors.New("receipt boot or ID changed")}
 if r.State!="missing"&&r.State!="abandoned"&&(r.Action!=i.Action||!hexN(r.RoomID,48)||i.Command!=nil&&r.RoomID!=i.Command.RoomID){return out,errors.New("receipt intent mismatch")}
 out.Receipt=r.State
 // Confirm a later complete read from the same boot, never apply a mutation
 // reply directly to the UI. Same-boot missing may still be in flight.
 newer,e:=m.read(ctx);if e!=nil{return out,e};if newer.P5Boot!=s.P5Boot{return out,errors.New("P5 restarted during reconciliation")}
 out.Current=newer;out.Current.ControlReady=false
 if r.State=="committed"||r.State=="abandoned"||r.State=="missing"&&s.P5Boot!=i.Boot{
  if e=m.store.Save(nil);e!=nil{return out,e};m.intent=nil;out.Unresolved=false;out.Current.ControlReady=newer.ControlReady
 }
 return out,nil
}
func(m *Manager)Refresh(ctx context.Context)(State,error){m.mu.Lock();defer m.mu.Unlock();return m.refresh(ctx)}
func(m *Manager)send(ctx context.Context)(State,error){
 i:=m.intent;ctx=context.WithValue(ctx,bootContextKey{},i.Boot);var e error
 if i.Open!=nil{_,e=m.net.Open(ctx,*i.Open)}else{_,e=m.net.Command(ctx,i.Action,*i.Command)}
 if e!=nil{return State{Unresolved:true},e}
 return m.refresh(ctx)
}
func(m *Manager)begin(ctx context.Context,i Intent)(State,error){
 if m.intent!=nil{return State{Unresolved:true},errors.New("previous command unresolved")}
 if !i.valid(){return State{},errors.New("invalid mutation")}
 if e:=m.store.Save(&i);e!=nil{return State{},e}
 m.intent=&i;return m.send(ctx)
}
// Every new action gets its revision and ID inside native, never from JS.
func(m *Manager)OpenRoom(ctx context.Context,seats,duration int)(State,error){
 return m.OpenGameRoom(ctx,"puzzle-bubble",seats,duration)
}
func(m *Manager)OpenGameRoom(ctx context.Context,game string,seats,duration int)(State,error){return m.openGameRoom(ctx,game,seats,duration,nil)}
func(m *Manager)OpenLinkedGameRoom(ctx context.Context,game string,seats,duration int,roster *RoomRoster)(State,error){if (game!="puzzle-bubble"&&game!="air-hockey")||roster==nil{return State{},errors.New("linked game not supported")};f,e:=freezeRoomRoster(roster,seats);if e!=nil{return State{},e};return m.openGameRoom(ctx,game,seats,duration,f)}
func(m *Manager)openGameRoom(ctx context.Context,game string,seats,duration int,roster *RoomRoster)(State,error){
 if !validOpenGame(game,seats,duration){return State{},errors.New("unsupported game")}
 m.mu.Lock();defer m.mu.Unlock()
 if m.intent!=nil{return State{Unresolved:true},errors.New("previous command unresolved")}
 s,e:=m.read(ctx);if e!=nil||!s.ControlReady||s.AdmissionOpen!=nil&&!*s.AdmissionOpen{if e==nil{e=errors.New("control unavailable or admission paused")};return State{},e}
 if resultReviewPending(s){return State{},errResultReviewRequired}
 id,e:=ID();if e!=nil{return State{},e}
 return m.begin(ctx,Intent{Boot:s.P5Boot,Action:"open",Open:&Open{id,s.ExpectedRevision,game,"individual","private",seats,duration,roster}})
}
func(m *Manager)RoomAction(ctx context.Context,action,room string)(State,error){
 m.mu.Lock();defer m.mu.Unlock()
 if m.intent!=nil{return State{Unresolved:true},errors.New("previous command unresolved")}
 s,e:=m.read(ctx);if e!=nil||!s.ControlReady||s.AdmissionOpen!=nil&&!*s.AdmissionOpen{if e==nil{e=errors.New("control unavailable or admission paused")};return State{},e}
 var current struct{RoomID string `json:"roomId"`};if json.Unmarshal(s.Room,&current)!=nil||current.RoomID!=room{return State{},errors.New("room not current")}
 id,e:=ID();if e!=nil{return State{},e}
 return m.begin(ctx,Intent{Boot:s.P5Boot,Action:action,Command:&Command{id,s.ExpectedRevision,room}})
}
// Room cancel (field 2026-12-21, 4-player test): the teacher closes a room
// that has not started. P5 decides (409 once started); the board only sends
// it for the current room while P5 offers canCancel and the phase is not a
// started one. ControlReady is not required: a room P5 reports as
// "unavailable" (host restarted before the start) must still be clearable.
// Same journal/receipt rules as setup/ready/start.
func(m *Manager)CancelRoom(ctx context.Context,room string)(State,error){
 m.mu.Lock();defer m.mu.Unlock()
 if m.intent!=nil{return State{Unresolved:true},errors.New("previous command unresolved")}
 s,e:=m.read(ctx);if e!=nil{return State{},e}
 var current struct{RoomID string `json:"roomId"`;Phase string `json:"phase"`;CanCancel bool `json:"canCancel"`}
 if json.Unmarshal(s.Room,&current)!=nil||current.RoomID!=room||!hexN(room,48){return State{},errors.New("room not current")}
 if !current.CanCancel||!cancelPhase(current.Phase){return State{},errors.New("room cannot be closed")}
 id,e:=ID();if e!=nil{return State{},e}
 return m.begin(ctx,Intent{Boot:s.P5Boot,Action:"cancel",Command:&Command{id,s.ExpectedRevision,room}})
}
func cancelPhase(p string)bool{return p=="reserved"||p=="waiting"||p=="unavailable"}
// Only an explicit teacher retry may re-send an unresolved identical intent.
// Refresh first; if it already committed or was missing after restart, stop.
func(m *Manager)Retry(ctx context.Context)(State,error){
 m.mu.Lock();defer m.mu.Unlock()
 s,e:=m.refresh(ctx);if e!=nil||m.intent==nil{return s,e}
 if s.Receipt!="pending"&&s.Receipt!="missing"{return s,errors.New("cannot reconcile")}
 if m.intent.Boot!=s.Current.P5Boot{next:=*m.intent;next.Boot=s.Current.P5Boot;if e=m.store.Save(&next);e!=nil{return s,e};m.intent=&next}
 return m.send(ctx)
}

// Teacher explicitly selects recovery. A missing command is durably retired,
// not replayed with a stale revision. Pending effects can only retry original ID.
func(m *Manager) Recover(ctx context.Context)(State,error){
 m.mu.Lock();defer m.mu.Unlock()
 s,e:=m.refresh(ctx);if e!=nil||m.intent==nil{return s,e}
 if s.Receipt=="missing"{
  if e=m.net.AbandonMissing(ctx,s.Current.P5Boot,m.intent.id());e!=nil{return s,e}
  return m.refresh(ctx)
 }
 if s.Receipt!="pending"{return s,errors.New("cannot reconcile")}
 if m.intent.Boot!=s.Current.P5Boot{next:=*m.intent;next.Boot=s.Current.P5Boot;if e=m.store.Save(&next);e!=nil{return s,e};m.intent=&next}
 return m.send(ctx)
}
