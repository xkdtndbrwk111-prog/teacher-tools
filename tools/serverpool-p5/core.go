package main

import (
	"bytes"
	"crypto/sha256"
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
	ExternalUsed *int           `json:"externalUsed"`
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
	ID          string   `json:"id"`
	Server      string   `json:"server"`
	ServerBoot  string   `json:"serverBoot"`
	ServerEpoch string   `json:"serverEpoch"`
	Game        string   `json:"game"`
	Seats       int      `json:"seats"`
	Active      bool     `json:"active"`
	Complete    bool     `json:"complete"`
	Roster      []string `json:"roster"`
	Score       *int     `json:"score"`
	Binding     *GameBinding `json:"binding,omitempty"`
}
type Result struct {
	ID      string          `json:"id"`
	Room    string          `json:"room"`
	Digest  string          `json:"digest"`
	Payload json.RawMessage `json:"payload"`
}
type Command struct {
	ID     string `json:"id"`
	Server string `json:"server"`
	Kind   string `json:"kind"`
}
type persisted struct {
	Version  int               `json:"version"`
	Revision uint64            `json:"revision"`
	Rooms    map[string]Room   `json:"rooms"`
	Results  map[string]Result `json:"results"`
}
type Main struct {
	mu               sync.RWMutex
	cfg              Config
	path             string
	data             persisted
	sessions         map[string]Session
	commands         map[string]Command
	scores           map[string]int
	sequences        map[string]uint64
	revision         uint64
	displayHz        float64
	storageFault     bool
	localGameRunning *atomic.Bool
	now              func() time.Time
}

func openMain(path string, c Config) (*Main, error) {
	if len(c.AdminToken) < 32 || len(c.Servers) == 0 {
		return nil, errors.New("invalid config")
	}
	m := &Main{cfg: c, path: path, sessions: map[string]Session{}, commands: map[string]Command{}, scores: map[string]int{}, sequences: map[string]uint64{}, displayHz: 2, now: time.Now, data: persisted{Version: 1, Rooms: map[string]Room{}, Results: map[string]Result{}}}
	b, e := os.ReadFile(path)
	if e == nil {
		if json.Unmarshal(b, &m.data) != nil || m.data.Version != 1 || m.data.Rooms == nil || m.data.Results == nil {
			return nil, errors.New("invalid state")
		}
		for id, r := range m.data.Rooms {
			if id != r.ID || !validID(id) || !validID(r.Server) || !validID(r.ServerBoot) || !validID(r.ServerEpoch) || !validID(r.Game) || r.Seats < 1 || len(r.Roster) > r.Seats {
				return nil, errors.New("invalid stored room")
			}
		}
		for _, r := range m.data.Rooms {
			if !validStoredBinding(r) { return nil, errors.New("invalid stored game binding") }
		}
		for id, r := range m.data.Results {
			sum := sha256.Sum256(r.Payload)
			room, ok := m.data.Rooms[r.Room]
			if id != r.ID || !validID(id) || !ok || !room.Complete || !json.Valid(r.Payload) || hex.EncodeToString(sum[:]) != r.Digest || (room.Game == boundGame && !validGameResult(room,id,r.Payload)) {
				return nil, errors.New("invalid stored result")
			}
		}
		m.revision = m.data.Revision
	} else if !errors.Is(e, os.ErrNotExist) {
		return nil, e
	}
	return m, nil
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
	b, _ := json.Marshal(d)
	var copy persisted
	_ = json.Unmarshal(b, &copy)
	return copy
}
func (m *Main) change(f func(*persisted) (bool, error)) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.storageFault {
		return errors.New("storage fault; restart required")
	}
	d := cloneState(m.data)
	changed, e := f(&d)
	if e != nil {
		return e
	}
	if !changed {
		return nil
	}
	d.Revision = m.revision + 1
	if e = m.persist(d); e != nil {
		m.storageFault = true
		return e
	}
	m.data = d
	m.revision = d.Revision
	for id := range m.scores {
		if _, ok := d.Rooms[id]; !ok {
			delete(m.scores, id)
			delete(m.sequences, id)
		}
	}
	return nil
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
	if m.storageFault || !m.liveLocked(id) {
		return false
	}
	epoch := m.sessions[id].Epoch
	for _, r := range m.data.Rooms {
		if r.Server == id && !r.Complete && r.ServerEpoch != epoch {
			return false
		}
	}
	return true
}
func (m *Main) reserve(r Room) error {
	return m.change(func(d *persisted) (bool, error) {
		if !validID(r.ID) || !validID(r.Server) || !validID(r.Game) || r.Seats < 1 || r.Active || r.Complete || len(r.Roster) > 0 || r.Binding != nil || (r.Game == boundGame && !hex48(r.ID)) {
			return false, errors.New("invalid room")
		}
		c, ok := m.cfg.Servers[r.Server]
		gameLimit, gameOK := c.Games[r.Game]
		if !ok || !c.Qualified || c.ExternalUsed == nil || *c.ExternalUsed < 0 || !gameOK || gameLimit < 1 || c.Capacity < 1 || !m.eligibleLocked(r.Server) {
			return false, errors.New("server unavailable or unqualified")
		}
		used := *c.ExternalUsed
		for _, x := range d.Rooms {
			if x.Server == r.Server && !x.Complete {
				used += x.Seats
				if r.Game == boundGame && x.ID != r.ID { return false, errors.New("single game host already reserved") }
				if x.Game != r.Game {
					return false, errors.New("mixed game workload unqualified")
				}
			}
		}
		if x, ok := d.Rooms[r.ID]; ok {
			if !x.Complete && x.Server == r.Server && x.Game == r.Game && x.Seats == r.Seats {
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
	})
}
func (m *Main) start(id string, proof ...bindingProof) error {
	return m.change(func(d *persisted) (bool, error) {
		r, ok := d.Rooms[id]
		if !ok || r.Complete || !m.eligibleLocked(r.Server) || m.sessions[r.Server].Epoch != r.ServerEpoch || !checkBinding(r,proof) {
			return false, errors.New("room unavailable")
		}
		c, found := m.cfg.Servers[r.Server]
		limit, allowed := c.Games[r.Game]
		if !found || !c.Qualified || c.ExternalUsed == nil || *c.ExternalUsed < 0 || !allowed || limit < 1 {
			return false, errors.New("unqualified game")
		}
		used := *c.ExternalUsed
		for _, x := range d.Rooms {
			if x.Server == r.Server && !x.Complete {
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
		if r.Active || r.Complete || r.Binding != nil {
			return false, errors.New("active reservation locked")
		}
		delete(d.Rooms, id)
		return true, nil
	})
}
func (m *Main) roster(server, id string, students []string, score int, seq uint64, proof ...bindingProof) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.storageFault {
		return errors.New("storage fault; restart required")
	}
	r, ok := m.data.Rooms[id]
	if !ok || r.Server != server || r.Complete || !m.eligibleLocked(server) || m.sessions[server].Epoch != r.ServerEpoch || len(students) > r.Seats || seq == 0 || !checkBinding(r,proof) {
		return errors.New("room unavailable")
	}
	seen := map[string]bool{}
	for _, s := range students {
		if !validID(s) || seen[s] {
			return errors.New("invalid roster")
		}
		seen[s] = true
	}
	sort.Strings(students)
	old, hasScore := m.scores[id]
	membershipChanged := !slices.Equal(r.Roster, students)
	prior := m.sequences[id]
	if seq < prior {
		return errors.New("stale sequence")
	}
	if seq == prior && prior != 0 {
		if !membershipChanged && hasScore && old == score {
			return nil
		}
		return errors.New("sequence conflict")
	}
	if !membershipChanged && hasScore && old == score {
		m.sequences[id] = seq
		return nil
	}
	if membershipChanged {
		d := cloneState(m.data)
		r.Roster = append([]string{}, students...)
		d.Rooms[id] = r
		d.Revision = m.revision + 1
		if e := m.persist(d); e != nil {
			m.storageFault = true
			return e
		}
		m.data = d
		m.revision = d.Revision
	} else {
		m.revision++
	}
	m.scores[id] = score
	m.sequences[id] = seq
	return nil
}
func (m *Main) result(server, id, rid string, p json.RawMessage, proof ...bindingProof) error {
	return m.change(func(d *persisted) (bool, error) {
		if !validID(rid) || len(p) == 0 || len(p) > 65536 || !json.Valid(p) {
			return false, errors.New("invalid result")
		}
		r, ok := d.Rooms[id]
		if !ok || r.Server != server || !checkBinding(r,proof) || (r.Game==boundGame && !validGameResult(r,rid,p)) {
			return false, errors.New("room or result binding unavailable")
		}
		var canonical any
		decoder := json.NewDecoder(bytes.NewReader(p))
		decoder.UseNumber()
		if decoder.Decode(&canonical) != nil {
			return false, errors.New("invalid result")
		}
		b, _ := json.Marshal(canonical)
		sum := sha256.Sum256(b)
		digest := hex.EncodeToString(sum[:])
		if old, ok := d.Results[rid]; ok {
			if old.Digest != digest || old.Room != id {
				return false, errors.New("result conflict")
			}
			return false, nil
		}
		if !r.Active || r.Complete || !m.eligibleLocked(server) || m.sessions[server].Epoch != r.ServerEpoch {
			return false, errors.New("room inactive or server offline")
		}
		d.Results[rid] = Result{ID: rid, Room: id, Digest: digest, Payload: b}
		r.Complete = true
		d.Rooms[id] = r
		return true, nil
	})
}
func (m *Main) snapshot() map[string]any {
	m.mu.RLock()
	defer m.mu.RUnlock()
	rooms := make([]Room, 0, len(m.data.Rooms))
	for _, r := range m.data.Rooms {
		r.Score = nil
		if score, ok := m.scores[r.ID]; ok && m.eligibleLocked(r.Server) {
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
			if r.Server == id && !r.Complete {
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
