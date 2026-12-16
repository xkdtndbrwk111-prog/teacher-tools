package main

import (
	"bytes"
	"net"
	"strconv"
	"crypto/sha256"
	"crypto/hmac"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

// Candidate state: all roster IDs in tests are invented. Real use requires
// a separate privacy, authentication and storage review.
type Enrollment struct {
	Secret       string         `json:"secret"`
	Network      string         `json:"network"`
	Capacity     int            `json:"capacity"`
	Qualified    bool           `json:"qualified"`
	Games        map[string]int `json:"games"`
	ExternalUsed *int `json:"externalUsed"`
	DeviceGroup string `json:"deviceGroup,omitempty"`
	ControlEndpoint string `json:"controlEndpoint,omitempty"`
	ControlSecret string `json:"controlSecret,omitempty"`
	ControlPin string `json:"controlPin,omitempty"`
}
type Config struct {
	AdminToken    string                `json:"adminToken"`
	Servers       map[string]Enrollment `json:"servers"`
	AllowLoopback bool                  `json:"allowLoopback"`
}
type Session struct {
	ID       string `json:"id"`
	Boot     string `json:"boot"`
	Endpoint string `json:"endpoint"`
	Epoch    string `json:"epoch"`
	Seen     int64  `json:"seen"`
}
type Room struct {
	ID string `json:"id"`
	Server string `json:"server"`
	ServerBoot string `json:"serverBoot"`
	ServerEpoch string `json:"serverEpoch"`
	Game string `json:"game"`
	Seats int `json:"seats"`
	Active bool `json:"active"`
	Complete bool `json:"complete"`
	Roster []string `json:"roster"`
	Score *int `json:"score"`
	ScoreSeq uint64 `json:"scoreSeq,omitempty"`
	ScoreDigest string `json:"scoreDigest,omitempty"`
	Quarantined bool `json:"quarantined,omitempty"`
	QuarantineReason string `json:"quarantineReason,omitempty"`
	ResultID string `json:"resultId,omitempty"`
	ResultDigest string `json:"resultDigest,omitempty"`
	Binding *GameBinding `json:"binding,omitempty"`
	BoardRoom *BoardRoom `json:"boardRoom,omitempty"`
	StudentGate *studentResultGate `json:"studentResultGate,omitempty"`
}
type ServerState struct {
	ID string `json:"id"`
	Boot string `json:"boot"`
	Endpoint string `json:"endpoint"`
	Epoch string `json:"epoch"`
}
type Result struct {
	ID string `json:"id"`
	Room string `json:"room"`
	Digest string `json:"digest"`
	GameDigest string `json:"gameDigest,omitempty"`
	Payload json.RawMessage `json:"payload"`
	Acked bool `json:"acked,omitempty"`
	AckCommandID string `json:"ackCommandId,omitempty"`
	AckBoot string `json:"ackBoot,omitempty"`
}
type Command struct {
	ID     string `json:"id"`
	Server string `json:"server"`
	Kind   string `json:"kind"`
}
type persisted struct {
	Version int `json:"version"`
	Revision uint64 `json:"revision"` // durable upper bound of the current revision lease
	Rooms map[string]Room `json:"rooms"`
	Results map[string]Result `json:"results"`
	ServerStates map[string]ServerState `json:"serverStates,omitempty"`
	ControlReceipts map[string]ControlReceipt `json:"controlReceipts,omitempty"`
	Boards map[string]BoardBinding `json:"boards,omitempty"`
	BoardReceipts map[string]BoardReceipt `json:"boardReceipts,omitempty"`
 BoardAbandoned map[string]bool `json:"boardAbandoned,omitempty"`
 BoardResultReviews map[string]boardResultReviewReceipt `json:"boardResultReviews,omitempty"`
 BoardTransportFences map[string]boardTransportFence `json:"boardTransportFences,omitempty"`
}
type Main struct {
	mu sync.RWMutex
	controlMu sync.Mutex
	boardMu sync.Mutex
 transportMu sync.Mutex
	boardBoot string
	boardReadRevision uint64
	pairing *pairingWindow
	cfg Config
	path string
	data persisted
	sessions map[string]Session
	commands map[string]Command
	scores map[string]int
	sequences map[string]uint64
	requiresFreshSeq map[string]bool
	recoveryInFlight map[string]bool
	revision uint64
	revisionLimit uint64
	displayHz float64
	storageFault bool
	admissionRequired bool
	admissionUntil time.Time
	localGameRunning *atomic.Bool
	usbStandby *relayStandby
	usbEvidenceEnabled bool
	usbEvidence usbSessionEvidence
	now func() time.Time
}
const revisionBlockSize uint64 = 1024

func openMain(path string, c Config) (*Main, error) {
 m,e:=loadMain(path,c,false);if e!=nil{return nil,e}
 // Reserve a durable revision range before serving. Crashes may skip unused
 // values, but a restarted process can never publish a lower revision.
 high:=m.data.Revision
 if high>^uint64(0)-revisionBlockSize-1{return nil,errors.New("revision space exhausted")}
 m.revision=high+1;m.revisionLimit=high+revisionBlockSize
 m.data.Version=studentStateVersion(m.data);m.data.Revision=m.revisionLimit
 if e=m.persist(m.data);e!=nil{return nil,e}
 return m,nil
}

// Only openMain reserves a revision range. Offline inspection uses the same
// validation without writing, creating or migrating the original state file.
func loadMain(path string, c Config, requireExisting bool) (*Main, error) {
	if len(c.AdminToken)<32 || len(c.Servers)==0 { return nil,errors.New("invalid config") }
	if err:=validateDeviceGroups(c);err!=nil{return nil,err}
	for _,en:=range c.Servers {
		has:=en.ControlEndpoint!=""||en.ControlSecret!=""||en.ControlPin!=""
		if !has {continue}
		p2,e1:=base64.StdEncoding.DecodeString(en.Secret);control,e2:=base64.StdEncoding.DecodeString(en.ControlSecret);pin,e3:=hex.DecodeString(en.ControlPin)
		if !validControlEndpoint(en.ControlEndpoint,c.AllowLoopback)||e1!=nil||len(p2)!=32||e2!=nil||len(control)!=32||hmac.Equal(p2,control)||e3!=nil||len(pin)!=32{return nil,errors.New("invalid game control enrollment")}
	}
	boot,err:=randomControlID();if err!=nil{return nil,err}
	m:=&Main{boardBoot:boot,cfg:c,path:path,sessions:map[string]Session{},commands:map[string]Command{},scores:map[string]int{},sequences:map[string]uint64{},requiresFreshSeq:map[string]bool{},recoveryInFlight:map[string]bool{},displayHz:2,now:time.Now,data:persisted{Version:2,Rooms:map[string]Room{},Results:map[string]Result{},ServerStates:map[string]ServerState{},ControlReceipts:map[string]ControlReceipt{},Boards:map[string]BoardBinding{},BoardReceipts:map[string]BoardReceipt{}}}
	b,e:=os.ReadFile(path)
	if e==nil {
		if json.Unmarshal(b,&m.data)!=nil || (m.data.Version!=1&&m.data.Version!=2&&m.data.Version!=3) || m.data.Rooms==nil || m.data.Results==nil { return nil,errors.New("invalid state") }
		if m.data.ServerStates==nil { m.data.ServerStates=map[string]ServerState{} }
		if m.data.ControlReceipts==nil {m.data.ControlReceipts=map[string]ControlReceipt{}}
		if m.data.Boards==nil{m.data.Boards=map[string]BoardBinding{}}
		if !validBoardBindings(m.data.Boards){return nil,errors.New("invalid stored board bindings")}
 if !validBoardTransportFences(m.data){return nil,errors.New("invalid stored transport fences")}
		if m.data.BoardReceipts==nil{m.data.BoardReceipts=map[string]BoardReceipt{}}
		if !validBoardAbandoned(m.data){return nil,errors.New("invalid abandoned board commands")}
		if !validBoardRooms(m.data){return nil,errors.New("invalid stored board rooms")}
		if len(m.data.ControlReceipts)>10000{return nil,errors.New("too many stored control receipts")}
		for id,r:=range m.data.ControlReceipts{if id!=r.CommandID||!validControlReceipt(r){return nil,errors.New("invalid stored control receipt")}}
		for id,r:=range m.data.Rooms {
			if id!=r.ID||!validID(id)||!validID(r.Server)||!validID(r.ServerBoot)||!validID(r.ServerEpoch)||!validID(r.Game)||r.Seats<1||len(r.Roster)>r.Seats||(r.ScoreSeq==0&&r.ScoreDigest!="")||(r.ScoreSeq>0&&!hex64(r.ScoreDigest)){return nil,errors.New("invalid stored room")}
		}
		for _,r:=range m.data.Rooms { if !validStoredBinding(r){return nil,errors.New("invalid stored game binding")} }
		for id,r:=range m.data.Results {
			sum:=sha256.Sum256(r.Payload);room,ok:=m.data.Rooms[r.Room]
			if id!=r.ID||!validID(id)||!ok||!room.Complete||!json.Valid(r.Payload)||hex.EncodeToString(sum[:])!=r.Digest||(isBoundGame(room.Game)&&!validGameResult(room,id,r.Payload)){return nil,errors.New("invalid stored result")}
			if isBoundGame(room.Game) {
				gd,ok:=storedGameDigest(room,id,r.Payload);if !ok||(r.GameDigest!=""&&r.GameDigest!=gd){return nil,errors.New("invalid stored game digest")}
				if r.GameDigest==""{r.GameDigest=gd;m.data.Results[id]=r}
			}
			if room.ResultID!=""&&room.ResultID!=id{return nil,errors.New("stored result reference mismatch")}
		}
		if m.data.Version!=3&&studentStateVersion(m.data)==3{return nil,errors.New("student state requires version 3")}
		if !validStudentGates(m.data){return nil,errors.New("invalid student result gate")}
		if !validBoardResultReviews(m.data){return nil,errors.New("invalid stored board result reviews")}
		for id,s:=range m.data.ServerStates {
			if id!=s.ID||!validID(id)||!validID(s.Boot)||!hex64(s.Epoch)||!validServerEndpoint(s.Endpoint){return nil,errors.New("invalid stored server state")}
			m.sessions[id]=Session{ID:s.ID,Boot:s.Boot,Endpoint:s.Endpoint,Epoch:s.Epoch,Seen:0}
		}
		for id,r:=range m.data.Rooms{if r.ScoreSeq>0{m.sequences[id]=r.ScoreSeq;m.requiresFreshSeq[id]=true}}
		m.data.Version=studentStateVersion(m.data)
	} else if requireExisting||!errors.Is(e,os.ErrNotExist){return nil,e}
 return m,nil
}
func (m *Main) persist(d persisted) error {
	b, e := json.Marshal(d)
	if e != nil {
		return e
	}
	dir := filepath.Dir(m.path)
	if e = os.MkdirAll(dir, 0700); e != nil {
		return e
	}
	f, e := os.CreateTemp(dir, ".p5-state-")
	if e != nil {
		return e
	}
	name := f.Name()
	defer os.Remove(name)
	if e = f.Chmod(0600); e == nil {
		_, e = f.Write(b)
	}
	if e == nil {
		e = f.Sync()
	}
	if x := f.Close(); e == nil {
		e = x
	}
	if e != nil {
		return e
	}
	if e = os.Rename(name, m.path); e != nil {
		return e
	}
	directory, e := os.Open(dir)
	if e != nil {
		return e
	}
	e = directory.Sync()
	closeErr := directory.Close()
	if e != nil {
		return e
	}
	return closeErr
}
func cloneState(d persisted) persisted {
	b,_:=json.Marshal(d);var copy persisted;_ = json.Unmarshal(b,&copy)
	if copy.Rooms==nil{copy.Rooms=map[string]Room{}}
	if copy.Results==nil{copy.Results=map[string]Result{}}
	if copy.ServerStates==nil{copy.ServerStates=map[string]ServerState{}}
	if copy.ControlReceipts==nil{copy.ControlReceipts=map[string]ControlReceipt{}}
	if copy.Boards==nil{copy.Boards=map[string]BoardBinding{}}
	if copy.BoardReceipts==nil{copy.BoardReceipts=map[string]BoardReceipt{}}
 if copy.BoardAbandoned==nil{copy.BoardAbandoned=map[string]bool{}}
 if copy.BoardResultReviews==nil{copy.BoardResultReviews=map[string]boardResultReviewReceipt{}}
 if copy.BoardTransportFences==nil{copy.BoardTransportFences=map[string]boardTransportFence{}}
	return copy
}
func (m *Main) change(f func(*persisted) (bool,error)) error {
	m.mu.Lock();defer m.mu.Unlock()
	if m.storageFault{return errors.New("storage fault; restart required")}
	d:=cloneState(m.data);changed,e:=f(&d);if e!=nil{return e};if !changed{return nil}
	return m.commitLocked(d)
}
func (m *Main) commitLocked(d persisted) error {
	if m.storageFault{return errors.New("storage fault; restart required")}
	next:=m.revision+1;limit:=m.revisionLimit
	if next>limit {if limit>^uint64(0)-revisionBlockSize{m.storageFault=true;return errors.New("revision space exhausted")};limit+=revisionBlockSize}
	d.Version=studentStateVersion(d);d.Revision=limit
	if e:=m.persist(d);e!=nil{m.storageFault=true;return e}
	m.data=d;m.revision=next;m.revisionLimit=limit
	for id:=range m.scores{if _,ok:=d.Rooms[id];!ok{delete(m.scores,id);delete(m.sequences,id);delete(m.requiresFreshSeq,id)}}
	return nil
}
func (m *Main) persistAuxLocked(d persisted) error {
	if m.storageFault{return errors.New("storage fault; restart required")}
	d.Version=studentStateVersion(d);d.Revision=m.revisionLimit
	if e:=m.persist(d);e!=nil{m.storageFault=true;return e}
	m.data=d;return nil
}
func (m *Main) advanceRevisionLocked() error {
	if m.storageFault{return errors.New("storage fault; restart required")}
	next:=m.revision+1
	if next>m.revisionLimit {
		if m.revisionLimit>^uint64(0)-revisionBlockSize{m.storageFault=true;return errors.New("revision space exhausted")}
		d:=cloneState(m.data);d.Revision=m.revisionLimit+revisionBlockSize
		if e:=m.persist(d);e!=nil{m.storageFault=true;return e}
		m.data=d;m.revisionLimit=d.Revision
	}
	m.revision=next;return nil
}
func validServerEndpoint(addr string) bool {
	host,portText,e:=net.SplitHostPort(addr);if e!=nil{return false}
	ip:=net.ParseIP(host);port,e:=strconv.Atoi(portText)
	return ip!=nil&&ip.To4()!=nil&&port>0&&port<=65535&&(ip.IsPrivate()||ip.IsLoopback())&&e==nil
}
func validID(s string) bool {
	if len(s) < 1 || len(s) > 80 {
		return false
	}
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_') {
			return false
		}
	}
	return true
}
func (m *Main) liveLocked(id string) bool {
	s, ok := m.sessions[id]
	return ok && m.now().UnixMilli() >= s.Seen && m.now().UnixMilli()-s.Seen <= 15000
}
func (m *Main) eligibleLocked(id string) bool {
	if m.storageFault||!m.liveLocked(id){return false}
	epoch:=m.sessions[id].Epoch
	for _,r:=range m.data.Rooms{
		if r.Server!=id{continue}
		if rearmedStudentRoom(m.data,r,m.sessions[id]){continue}
		if r.Quarantined||(!r.Complete&&r.ServerEpoch!=epoch){return false}
		if isBoundGame(r.Game)&&r.Complete{
			acked:=false
			for _,x:=range m.data.Results{if x.Room==r.ID&&x.Acked{acked=true;break}}
			if !acked{return false}
		}
	}
	return true
}
func (m *Main) reserve(r Room) error {
	return m.change(func(d *persisted)(bool,error){return m.reserveLocked(d,r)})
}
func (m *Main) reserveLocked(d *persisted,r Room)(bool,error){
        if !m.admissionAllowedLocked(){return false,errors.New("admission paused")}
		if !validID(r.ID) || !validID(r.Server) || !validID(r.Game) || r.Seats < 1 || r.Active || r.Complete || len(r.Roster) > 0 || r.Binding != nil || r.StudentGate != nil || (isBoundGame(r.Game) && !hex48(r.ID)) {
			return false, errors.New("invalid room")
		}
		c, ok := m.cfg.Servers[r.Server]
		if r.Game==hockeyGameID&&(!hockeyClassEnabled||!hockeySeats(r.Seats)){return false,errors.New("hockey class candidate not enabled or invalid seats")}
		gameLimit, gameOK := c.Games[r.Game]
		if !ok || !c.Qualified || c.ExternalUsed == nil || *c.ExternalUsed < 0 || !gameOK || gameLimit < 1 || c.Capacity < 1 || !m.eligibleLocked(r.Server) {
			return false, errors.New("server unavailable or unqualified")
		}
		if !m.deviceGroupAvailableLocked(*d,r.Server){return false,errors.New("shared device unavailable")}
		used := *c.ExternalUsed
		for _, x := range d.Rooms {
			if x.Server == r.Server && !x.Complete && !rearmedStudentRoom(*d,x,m.sessions[r.Server]) {
				used += x.Seats
				if isBoundGame(r.Game) && x.ID != r.ID { return false, errors.New("single game host already reserved") }
				if x.Game != r.Game {
					return false, errors.New("mixed game workload unqualified")
				}
			}
		}
		if x, ok := d.Rooms[r.ID]; ok {
			if x.StudentGate==nil && !x.Complete && x.Server == r.Server && x.Game == r.Game && x.Seats == r.Seats {
				if used <= c.Capacity && used <= gameLimit && m.sessions[x.Server].Epoch == x.ServerEpoch {
					return false, nil
				}
				return false, errors.New("existing reservation offline")
			}
			return false, errors.New("room conflict")
		}
		if used+r.Seats > c.Capacity || used+r.Seats > gameLimit {
			return false, errors.New("capacity exceeded")
		}
		r.Roster = []string{}
		r.ServerBoot = m.sessions[r.Server].Boot
		r.ServerEpoch = m.sessions[r.Server].Epoch
		d.Rooms[r.ID] = r
		return true, nil
}
func (m *Main) start(id string, proof ...bindingProof) error {
	return m.change(func(d *persisted) (bool, error) {
		r, ok := d.Rooms[id]
		if !ok || r.Complete || r.Quarantined || studentAborted(r) || !m.eligibleLocked(r.Server) || m.sessions[r.Server].Epoch != r.ServerEpoch || !checkBinding(r,proof) || !studentStartAllowed(*d,r) {
			return false, errors.New("room unavailable")
		}
		c, found := m.cfg.Servers[r.Server]
		limit, allowed := c.Games[r.Game]
		if !found || !c.Qualified || c.ExternalUsed == nil || *c.ExternalUsed < 0 || !allowed || limit < 1 {
			return false, errors.New("unqualified game")
		}
		if !m.deviceGroupAvailableLocked(*d,r.Server){return false,errors.New("shared device unavailable")}
		used := *c.ExternalUsed
		for _, x := range d.Rooms {
			if x.Server == r.Server && !x.Complete && !rearmedStudentRoom(*d,x,m.sessions[r.Server]) {
				if x.Game != r.Game {
					return false, errors.New("mixed game workload unqualified")
				}
				used += x.Seats
			}
		}
		if used > c.Capacity || used > limit {
			return false, errors.New("capacity exceeded")
		}
		if r.Active {
			return false, nil
		}
		r.Active = true
		d.Rooms[id] = r
		return true, nil
	})
}
func (m *Main) releasePending(id string) error {
	return m.change(func(d *persisted) (bool, error) {
		r, ok := d.Rooms[id]
		if !ok {
			return false, nil
		}
		if r.Active || r.Complete || r.Binding != nil || r.BoardRoom != nil || r.StudentGate != nil {
			return false, errors.New("active reservation locked")
		}
		delete(d.Rooms, id)
		return true, nil
	})
}
func rosterDigest(students []string,score int) string {
	b,_:=json.Marshal(struct{Students []string `json:"students"`;Score int `json:"score"`}{append([]string{},students...),score})
	h:=sha256.Sum256(b);return hex.EncodeToString(h[:])
}
func (m *Main) roster(server,id string,students []string,score int,seq uint64,proof ...bindingProof) error {
	m.mu.Lock();defer m.mu.Unlock()
	if m.storageFault{return errors.New("storage fault; restart required")}
	r,ok:=m.data.Rooms[id]
	if !ok||r.Server!=server||r.Complete||prebindCancelled(r)||r.Quarantined||!m.eligibleLocked(server)||m.sessions[server].Epoch!=r.ServerEpoch||len(students)>r.Seats||seq==0||!checkBinding(r,proof){return errors.New("room unavailable")}
	seen:=map[string]bool{};for _,s:=range students{if !validID(s)||seen[s]{return errors.New("invalid roster")};seen[s]=true}
	sort.Strings(students);digest:=rosterDigest(students,score);prior:=r.ScoreSeq
	if seq<prior||(m.requiresFreshSeq[id]&&seq<=prior){return errors.New("stale sequence; fresh sync required")}
	if seq==prior&&prior!=0{
		if digest!=r.ScoreDigest{return errors.New("sequence conflict")}
		old,has:=m.scores[id]
		if !has||old!=score{if e:=m.advanceRevisionLocked();e!=nil{return e};m.scores[id]=score}
		m.sequences[id]=seq;return nil
	}
	membershipChanged:=!slices.Equal(r.Roster,students);old,has:=m.scores[id];visibleChanged:=membershipChanged||!has||old!=score
	d:=cloneState(m.data);r=d.Rooms[id];if membershipChanged{r.Roster=append([]string{},students...)}
	r.ScoreSeq=seq;r.ScoreDigest=digest;d.Rooms[id]=r
	var e error
	if membershipChanged {e=m.commitLocked(d)} else {e=m.persistAuxLocked(d);if e==nil&&visibleChanged{e=m.advanceRevisionLocked()}}
	if e!=nil{return e};m.scores[id]=score;m.sequences[id]=seq;delete(m.requiresFreshSeq,id);return nil
}
func (m *Main) result(server,id,rid string,p json.RawMessage,proof ...bindingProof) error {
	return m.change(func(d *persisted)(bool,error){
		if !validID(rid)||len(p)==0||len(p)>131072||!json.Valid(p){return false,errors.New("invalid result")}
		r,ok:=d.Rooms[id]
		if !ok||studentAborted(r)||r.StudentGate!=nil&&r.StudentGate.Teacher!=nil||r.Server!=server||!checkBinding(r,proof)||(isBoundGame(r.Game)&&!validGameResult(r,rid,p)){return false,errors.New("room or result binding unavailable")}
		var canonical any;decoder:=json.NewDecoder(bytes.NewReader(p));decoder.UseNumber()
		if decoder.Decode(&canonical)!=nil{return false,errors.New("invalid result")}
		b,_:=json.Marshal(canonical);sum:=sha256.Sum256(b);digest:=hex.EncodeToString(sum[:])
		gameDigest:="";if isBoundGame(r.Game){var ok bool;gameDigest,ok=storedGameDigest(r,rid,b);if !ok{return false,errors.New("invalid game result digest")}}
		if old,ok:=d.Results[rid];ok{if old.Digest!=digest||old.Room!=id||old.GameDigest!=gameDigest{return false,errors.New("result conflict")};return false,nil}
		if !r.Active||r.Complete||!m.eligibleLocked(server)||m.sessions[server].Epoch!=r.ServerEpoch{return false,errors.New("room inactive or server offline")}
		d.Results[rid]=Result{ID:rid,Room:id,Digest:digest,GameDigest:gameDigest,Payload:b,Acked:!isBoundGame(r.Game)}
		r.Complete=true;r.ResultID=rid;r.ResultDigest=gameDigest
		if isBoundGame(r.Game){r.Quarantined=true;r.QuarantineReason="result-awaiting-ack"}
		d.Rooms[id]=r;return true,nil
	})
}
func (m *Main) snapshot() map[string]any {
	m.mu.RLock()
	defer m.mu.RUnlock()
	rooms := make([]Room, 0, len(m.data.Rooms))
	for _, r := range m.data.Rooms {
		// Administrative inventory must not serialize room-local student names.
		if r.BoardRoom!=nil{b:=*r.BoardRoom;b.Roster=nil;r.BoardRoom=&b}
		r.Score = nil
		if score, ok := m.scores[r.ID]; ok && !r.Quarantined && m.eligibleLocked(r.Server) {
			v := score
			r.Score = &v
		}
		rooms = append(rooms, r)
	}
	sort.Slice(rooms, func(i, j int) bool { return rooms[i].ID < rooms[j].ID })
	servers := make([]map[string]any, 0, len(m.cfg.Servers))
	for id, c := range m.cfg.Servers {
		used := 0
		for _, r := range rooms {
			if r.Server == id && !r.Complete && !rearmedStudentRoom(m.data,r,m.sessions[id]) {
				used += r.Seats
			}
		}
		servers = append(servers, map[string]any{"id": id, "online": m.liveLocked(id), "eligible": m.eligibleLocked(id), "configuredCapacity": c.Capacity, "reserved": used, "qualified": c.Qualified, "boot": m.sessions[id].Boot, "epoch": m.sessions[id].Epoch})
	}
	sort.Slice(servers, func(i, j int) bool { return servers[i]["id"].(string) < servers[j]["id"].(string) })
	var localGame any
	if m.localGameRunning != nil {
		localGame = m.localGameRunning.Load()
	}
	return map[string]any{"revision": m.revision, "rooms": rooms, "servers": servers, "results": len(m.data.Results), "localGameProcessRunning": localGame, "storageFault": m.storageFault}
}
