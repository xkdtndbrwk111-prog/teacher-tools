package main

import (
	"bufio"
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func fixtureServer(t *testing.T, key []byte) (*httptest.Server, *identity) {
	t.Helper()
	id := &identity{ID: "s1", Boot: "boot1", Build: "b1", Network: "n1"}
	mux := http.NewServeMux()
	mux.HandleFunc("/pool/v1/hello", func(w http.ResponseWriter, r *http.Request) { _ = json.NewEncoder(w).Encode(id) })
	mux.HandleFunc("/pool/v1/prove", func(w http.ResponseWriter, r *http.Request) {
		var c challenge
		_ = json.NewDecoder(r.Body).Decode(&c)
		raw, _ := json.Marshal([]any{"hoja-pool-discovery-v1", c.ID, c.Nonce, c.ExpiresAt, c.Endpoint.IP, c.Endpoint.Port, c.Boot, c.Build, c.Network})
		m := hmac.New(sha256.New, key)
		m.Write(raw)
		_ = json.NewEncoder(w).Encode(map[string]string{"id": c.ID, "proof": hex.EncodeToString(m.Sum(nil))})
	})
	srv := httptest.NewServer(mux)
	h, p, _ := net.SplitHostPort(strings.TrimPrefix(srv.URL, "http://"))
	port, _ := strconv.Atoi(p)
	id.Endpoint = endpoint{IP: h, Port: port}
	return srv, id
}
func fixtureMain(t *testing.T) (*Main, *httptest.Server, string) {
	t.Helper()
	key := bytes.Repeat([]byte{42}, 32)
	srv, _ := fixtureServer(t, key)
	zero := 0
	cfg := Config{AdminToken: strings.Repeat("a", 32), AllowLoopback: true, Servers: map[string]Enrollment{"s1": {Secret: base64.StdEncoding.EncodeToString(key), Network: "n1", Capacity: 30, Qualified: true, Games: map[string]int{"g": 30, "other": 30}, ExternalUsed: &zero}}}
	path := filepath.Join(t.TempDir(), "state.json")
	m, e := openMain(path, cfg)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(srv.Close)
	return m, srv, path
}
func TestActualP2AdapterProofVector(t *testing.T) {
	b, e := os.ReadFile("testdata/p2-hmac-vector.json")
	if e != nil {
		t.Fatal(e)
	}
	var v struct {
		Secret    string    `json:"secret"`
		Challenge challenge `json:"challenge"`
		Proof     string    `json:"proof"`
	}
	if e = json.Unmarshal(b, &v); e != nil {
		t.Fatal(e)
	}
	key, e := base64.StdEncoding.DecodeString(v.Secret)
	if e != nil {
		t.Fatal(e)
	}
	if hex.EncodeToString(expectedProof(v.Challenge, key)) != v.Proof {
		t.Fatal("P2 adapter HMAC proof differs")
	}
}
func TestProofCapacityAndRecovery(t *testing.T) {
	m, srv, path := fixtureMain(t)
	addr := strings.TrimPrefix(srv.URL, "http://")
	if e := m.discover("s1", addr); e != nil {
		t.Fatal(e)
	}
	r := Room{ID: "r1", Server: "s1", Game: "g", Seats: 20}
	if e := m.reserve(r); e != nil {
		t.Fatal(e)
	}
	if e := m.reserve(Room{ID: "r2", Server: "s1", Game: "g", Seats: 11}); e == nil {
		t.Fatal("overcapacity accepted")
	}
	if e := m.reserve(Room{ID: "r3", Server: "s1", Game: "other", Seats: 1}); e == nil {
		t.Fatal("unqualified mixed game accepted")
	}
	if e := m.start("r1"); e != nil {
		t.Fatal(e)
	}
	if e := m.roster("s1", "r1", []string{"p2", "p1"}, 7, 1); e != nil {
		t.Fatal(e)
	}
	beforeScore, _ := os.ReadFile(path)
	if e := m.roster("s1", "r1", []string{"p1", "p2"}, 8, 2); e != nil {
		t.Fatal(e)
	}
	afterScore, _ := os.ReadFile(path)
	if bytes.Equal(beforeScore,afterScore) { t.Fatal("score sequence fence was not persisted") }
	if bytes.Contains(afterScore,[]byte(`"score":8`)) { t.Fatal("transient score value was persisted") }
	if e := m.roster("s1", "r1", []string{"p1", "p2"}, 99, 1); e == nil {
		t.Fatal("stale state accepted")
	}
	if e := m.roster("s1", "r1", []string{"p1", "p2"}, 99, 2); e == nil {
		t.Fatal("sequence conflict accepted")
	}
	rev := m.revision
	if e := m.roster("s1", "r1", []string{"p1", "p2"}, 8, 3); e != nil || m.revision != rev {
		t.Fatal("unchanged state was published")
	}
	if e := m.releasePending("r1"); e == nil {
		t.Fatal("active lease released")
	}
	// Reopening loses all live sessions but retains active reservation and roster.
	restarted, e := openMain(path, m.cfg)
	if e != nil {
		t.Fatal(e)
	}
	if restarted.liveLocked("s1") {
		t.Fatal("offline server restored as live")
	}
	if e := restarted.reserve(Room{ID: "r4", Server: "s1", Game: "g", Seats: 1}); e == nil {
		t.Fatal("offline allocation accepted")
	}
	if !restarted.data.Rooms["r1"].Active || len(restarted.data.Rooms["r1"].Roster) != 2 {
		t.Fatal("reservation lost")
	}
	if restarted.snapshot()["rooms"].([]Room)[0].Score != nil {
		t.Fatal("stale score appeared after restart")
	}
	if e := restarted.discover("s1", addr); e != nil {
		t.Fatal(e)
	}
	payload := json.RawMessage(`{"score":7}`)
	if e := restarted.result("s1", "r1", "result1", payload); e != nil {
		t.Fatal(e)
	}
	if e := restarted.result("s1", "r1", "result1", payload); e != nil {
		t.Fatal(e)
	}
	if e := restarted.result("s1", "r1", "result1", json.RawMessage(`{"score":8}`)); e == nil {
		t.Fatal("conflict accepted")
	}
	again, e := openMain(path, m.cfg)
	if e != nil || len(again.data.Results) != 1 || !again.data.Rooms["r1"].Complete {
		t.Fatal("durable result missing", e)
	}
	b, _ := os.ReadFile(path)
	b = bytes.Replace(b, []byte(`"payload":{"score":7}`), []byte(`"payload":{"score":8}`), 1)
	if e = os.WriteFile(path, b, 0600); e != nil {
		t.Fatal(e)
	}
	if _, e = openMain(path, m.cfg); e == nil {
		t.Fatal("corrupt stored result accepted")
	}
}
func TestRejectedProofAndPendingRelease(t *testing.T) {
	m, srv, _ := fixtureMain(t)
	bad := m.cfg.Servers["s1"]
	bad.Secret = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{3}, 32))
	m.cfg.Servers["s1"] = bad
	if e := m.discover("s1", strings.TrimPrefix(srv.URL, "http://")); e == nil {
		t.Fatal("forged proof accepted")
	}
	bad.Secret = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{42}, 32))
	m.cfg.Servers["s1"] = bad
	if e := m.discover("s1", strings.TrimPrefix(srv.URL, "http://")); e != nil {
		t.Fatal(e)
	}
	if e := m.reserve(Room{ID: "unverified", Server: "s1", Game: "newgame", Seats: 1}); e == nil {
		t.Fatal("unqualified game accepted")
	}
	if e := m.reserve(Room{ID: "p", Server: "s1", Game: "g", Seats: 30}); e != nil {
		t.Fatal(e)
	}
	if e := m.releasePending("p"); e != nil {
		t.Fatal(e)
	}
	if len(m.data.Rooms) != 0 {
		t.Fatal("pending lease not released")
	}
}

func TestNewGameBootQuarantinesOutstandingLease(t *testing.T) {
	key := bytes.Repeat([]byte{42}, 32)
	srv, id := fixtureServer(t, key)
	defer srv.Close()
	zero := 0
	cfg := Config{AdminToken: strings.Repeat("a", 32), AllowLoopback: true, Servers: map[string]Enrollment{"s1": {Secret: base64.StdEncoding.EncodeToString(key), Network: "n1", Capacity: 30, Qualified: true, Games: map[string]int{"g": 30, "other": 30}, ExternalUsed: &zero}}}
	m, e := openMain(filepath.Join(t.TempDir(), "s.json"), cfg)
	if e != nil {
		t.Fatal(e)
	}
	addr := strings.TrimPrefix(srv.URL, "http://")
	if e = m.discover("s1", addr); e != nil {
		t.Fatal(e)
	}
	if e = m.reserve(Room{ID: "active", Server: "s1", Game: "g", Seats: 2}); e != nil {
		t.Fatal(e)
	}
	if e = m.start("active"); e != nil {
		t.Fatal(e)
	}
	id.Boot = "boot2"
	if e = m.discover("s1", addr); e != nil {
		t.Fatal(e)
	}
	if !m.liveLocked("s1") || m.eligibleLocked("s1") {
		t.Fatal("new boot not quarantined")
	}
	if e = m.reserve(Room{ID: "new", Server: "s1", Game: "g", Seats: 2}); e == nil {
		t.Fatal("new allocation allowed")
	}
	if e = m.roster("s1", "active", []string{"p1"}, 1, 1); e == nil {
		t.Fatal("new process changed old round")
	}
	if e = m.result("s1", "active", "result", json.RawMessage(`{"score":1}`)); e == nil {
		t.Fatal("new process finalized old round")
	}
	if !m.data.Rooms["active"].Active {
		t.Fatal("active reservation lost")
	}
}
func TestEventsSuppressUnchangedAndRejectBadRate(t *testing.T) {
	m, _, _ := fixtureMain(t)
	srv := httptest.NewServer(m.handler())
	defer srv.Close()
	req, _ := http.NewRequest("GET", srv.URL+"/v1/events?hz=2", nil)
	req.Header.Set("Authorization", "Bearer "+m.cfg.AdminToken)
	client := &http.Client{Timeout: 2200 * time.Millisecond}
	res, e := client.Do(req)
	if e != nil {
		t.Fatal(e)
	}
	defer res.Body.Close()
	reader := bufio.NewReader(res.Body)
	first, e := reader.ReadString('\n')
	if e != nil || !strings.HasPrefix(first, "data: ") {
		t.Fatal("missing event", e)
	}
	_, _ = reader.ReadString('\n')
	ch := make(chan error, 1)
	go func() { _, err := reader.ReadString('\n'); ch <- err }()
	select {
	case <-ch:
		t.Fatal("unchanged event transmitted")
	case <-time.After(700 * time.Millisecond):
	}
	res.Body.Close()
	<-ch
	bad, _ := http.NewRequest("GET", srv.URL+"/v1/events?hz=3", nil)
	bad.Header.Set("Authorization", "Bearer "+m.cfg.AdminToken)
	x, e := http.DefaultClient.Do(bad)
	if e != nil {
		t.Fatal(e)
	}
	io.Copy(io.Discard, x.Body)
	x.Body.Close()
	if x.StatusCode != 400 {
		t.Fatal("invalid rate accepted")
	}
}

func TestRatesCommandsAndPersistenceFailure(t *testing.T) {
	m, game, _ := fixtureMain(t)
	addr := strings.TrimPrefix(game.URL, "http://")
	if e := m.discover("s1", addr); e != nil {
		t.Fatal(e)
	}
	cmd := Command{ID: "c1", Server: "s1", Kind: "start"}
	revBefore := m.revision
	if e := m.enqueue(cmd); e != nil {
		t.Fatal(e)
	}
	if e := m.enqueue(cmd); e != nil || len(m.commands) != 1 {
		t.Fatal("command duplicate", e)
	}
	if e := m.ackCommand("c1", "other"); e == nil {
		t.Fatal("wrong server acknowledgement")
	}
	if e := m.ackCommand("c1", "s1"); e != nil || len(m.commands) != 0 {
		t.Fatal("command acknowledgement failed")
	}
	if m.revision != revBefore {
		t.Fatal("invisible command changed scoreboard revision")
	}
	m.path = t.TempDir()
	if e := m.reserve(Room{ID: "x", Server: "s1", Game: "g", Seats: 1}); e == nil || len(m.data.Rooms) != 0 {
		t.Fatal("failed persistence changed memory")
	}
	if !m.storageFault || m.eligibleLocked("s1") {
		t.Fatal("storage failure did not fail closed")
	}
	server := httptest.NewServer(m.handler())
	defer server.Close()
	for _, rate := range []string{"2", "1", "0.5", "0.2"} {
		q, _ := http.NewRequest("GET", server.URL+"/v1/events?hz="+rate, nil)
		q.Header.Set("Authorization", "Bearer "+m.cfg.AdminToken)
		res, e := http.DefaultClient.Do(q)
		if e != nil || res.StatusCode != 200 {
			t.Fatal("valid rate rejected", rate, e)
		}
		res.Body.Close()
	}
	for _, rate := range []string{"3", "abc", "0"} {
		q, _ := http.NewRequest("GET", server.URL+"/v1/events?hz="+rate, nil)
		q.Header.Set("Authorization", "Bearer "+m.cfg.AdminToken)
		res, e := http.DefaultClient.Do(q)
		if e != nil || res.StatusCode != 400 {
			t.Fatal("invalid rate accepted", rate, e)
		}
		res.Body.Close()
	}
}

func TestLiveRateCanBeChangedWithoutReconnect(t *testing.T) {
	m, _, _ := fixtureMain(t)
	m.displayHz = .2
	srv := httptest.NewServer(m.handler())
	defer srv.Close()
	req, _ := http.NewRequest("GET", srv.URL+"/v1/events", nil)
	req.Header.Set("Authorization", "Bearer "+m.cfg.AdminToken)
	res, e := http.DefaultClient.Do(req)
	if e != nil {
		t.Fatal(e)
	}
	defer res.Body.Close()
	reader := bufio.NewReader(res.Body)
	if _, e = reader.ReadString('\n'); e != nil {
		t.Fatal(e)
	}
	_, _ = reader.ReadString('\n')
	m.mu.Lock()
	m.revision++
	m.mu.Unlock()
	next := make(chan error, 1)
	go func() { _, e := reader.ReadString('\n'); next <- e }()
	select {
	case <-next:
		t.Fatal("0.2Hz rate not enforced")
	case <-time.After(1200 * time.Millisecond):
	}
	m.mu.Lock()
	m.displayHz = 2
	m.mu.Unlock()
	select {
	case e := <-next:
		if e != nil {
			t.Fatal(e)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("rate increase did not apply")
	}
}
func TestRevisionNeverRegressesAcrossP5Restarts(t *testing.T) {
	m,srv,path:=fixtureMain(t);addr:=strings.TrimPrefix(srv.URL,"http://")
	if e:=m.discover("s1",addr);e!=nil{t.Fatal(e)}
	if e:=m.reserve(Room{ID:"rev-room",Server:"s1",Game:"g",Seats:4});e!=nil{t.Fatal(e)}
	if e:=m.start("rev-room");e!=nil{t.Fatal(e)}
	for seq:=uint64(1);seq<=12;seq++{if e:=m.roster("s1","rev-room",[]string{"p1","p2"},int(seq),seq);e!=nil{t.Fatal(e)}}
	before:=m.revision
	restarted,e:=openMain(path,m.cfg);if e!=nil{t.Fatal(e)}
	if restarted.revision<=before{t.Fatalf("revision regressed: before=%d after=%d high=%d",before,restarted.revision,restarted.data.Revision)}
	second,e:=openMain(path,m.cfg);if e!=nil{t.Fatal(e)}
	if second.revision<=restarted.revision{t.Fatalf("second restart did not advance revision: %d <= %d",second.revision,restarted.revision)}
}
func TestRosterSequenceFenceSurvivesP5Restart(t *testing.T) {
	m,srv,path:=fixtureMain(t);addr:=strings.TrimPrefix(srv.URL,"http://")
	if e:=m.discover("s1",addr);e!=nil{t.Fatal(e)}
	if e:=m.reserve(Room{ID:"seq-room",Server:"s1",Game:"g",Seats:4});e!=nil{t.Fatal(e)}
	if e:=m.start("seq-room");e!=nil{t.Fatal(e)}
	if e:=m.roster("s1","seq-room",[]string{"p1","p2"},7,10);e!=nil{t.Fatal(e)}
	restarted,e:=openMain(path,m.cfg);if e!=nil{t.Fatal(e)}
	if restarted.liveLocked("s1"){t.Fatal("restart restored live session")}
	if e:=restarted.discover("s1",addr);e!=nil{t.Fatal(e)}
	if e:=restarted.roster("s1","seq-room",[]string{"p1","p2"},7,9);e==nil{t.Fatal("stale sequence accepted after restart")}
	if e:=restarted.roster("s1","seq-room",[]string{"p1","p2"},7,10);e!=nil{t.Fatal("idempotent resync rejected",e)}
	if got:=restarted.snapshot()["rooms"].([]Room)[0].Score;got==nil||*got!=7{t.Fatal("same-sequence resync did not restore score")}
	if e:=restarted.roster("s1","seq-room",[]string{"p1","p2"},8,10);e==nil{t.Fatal("same sequence with changed score accepted")}
	if e:=restarted.roster("s1","seq-room",[]string{"p1","p2"},8,11);e!=nil{t.Fatal(e)}
}
func TestHeartbeatRestoresPersistedEndpointOnlyAfterP2Proof(t *testing.T) {
	m,srv,path:=fixtureMain(t);addr:=strings.TrimPrefix(srv.URL,"http://")
	if e:=m.discover("s1",addr);e!=nil{t.Fatal(e)}
	restarted,e:=openMain(path,m.cfg);if e!=nil{t.Fatal(e)}
	if restarted.liveLocked("s1"){t.Fatal("persisted endpoint incorrectly restored as live")}
	restarted.heartbeatOnce()
	if !restarted.liveLocked("s1"){t.Fatal("heartbeat did not reauthenticate persisted endpoint")}
	if restarted.sessions["s1"].Endpoint!=addr{t.Fatal("heartbeat changed endpoint")}
}
func TestBootChangeQuarantinePersistsAcrossP5Restart(t *testing.T) {
	key:=bytes.Repeat([]byte{42},32);srv,ident:=fixtureServer(t,key);defer srv.Close()
	zero:=0;cfg:=Config{AdminToken:strings.Repeat("a",32),AllowLoopback:true,Servers:map[string]Enrollment{"s1":{Secret:base64.StdEncoding.EncodeToString(key),Network:"n1",Capacity:30,Qualified:true,Games:map[string]int{"g":30},ExternalUsed:&zero}}}
	path:=filepath.Join(t.TempDir(),"state.json");m,e:=openMain(path,cfg);if e!=nil{t.Fatal(e)}
	addr:=strings.TrimPrefix(srv.URL,"http://")
	if e=m.discover("s1",addr);e!=nil{t.Fatal(e)}
	if e=m.reserve(Room{ID:"q-room",Server:"s1",Game:"g",Seats:4});e!=nil{t.Fatal(e)}
	if e=m.start("q-room");e!=nil{t.Fatal(e)}
	ident.Boot="boot2"
	if e=m.discover("s1",addr);e!=nil{t.Fatal(e)}
	if !m.data.Rooms["q-room"].Quarantined||m.eligibleLocked("s1"){t.Fatal("boot change did not quarantine room")}
	restarted,e:=openMain(path,cfg);if e!=nil{t.Fatal(e)}
	if !restarted.data.Rooms["q-room"].Quarantined{t.Fatal("quarantine was not durable")}
	restarted.heartbeatOnce()
	if restarted.eligibleLocked("s1"){t.Fatal("heartbeat alone released active quarantine")}
}
