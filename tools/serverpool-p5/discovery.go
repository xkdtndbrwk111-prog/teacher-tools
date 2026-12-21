package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// Wire compatible with the P2 Android serverpool adapter: the controller
// observes the endpoint and sends an expiring one-use HMAC challenge.
type endpoint struct {
	IP   string `json:"ip"`
	Port int    `json:"port"`
}
type identity struct {
	ID       string   `json:"id"`
	Boot     string   `json:"boot"`
	Build    string   `json:"build"`
	Network  string   `json:"network"`
	Endpoint endpoint `json:"endpoint"`
}
type challenge struct {
	identity
	Nonce     string `json:"nonce"`
	ExpiresAt int64  `json:"expiresAt"`
}

func expectedProof(ch challenge, secret []byte) []byte {
	ident := ch.identity
	raw, _ := json.Marshal([]any{"hoja-pool-discovery-v1", ident.ID, ch.Nonce, ch.ExpiresAt, ident.Endpoint.IP, ident.Endpoint.Port, ident.Boot, ident.Build, ident.Network})
	mac := hmac.New(sha256.New, secret)
	_, _ = mac.Write(raw)
	return mac.Sum(nil)
}

func (m *Main) discover(id, addr string) error {
	c, ok := m.cfg.Servers[id]
	if !ok || !validID(id) || !validID(c.Network) {
		return errors.New("unknown enrollment")
	}
	secret, e := base64.StdEncoding.DecodeString(c.Secret)
	if e != nil || len(secret) < 32 {
		return errors.New("invalid enrollment secret")
	}
	host, portS, e := net.SplitHostPort(addr)
	if e != nil {
		return errors.New("invalid endpoint")
	}
	ip := net.ParseIP(host)
	port, e := strconv.Atoi(portS)
	if e != nil || ip == nil || ip.To4() == nil || port < 1 || port > 65535 || (!ip.IsPrivate() && !(m.cfg.AllowLoopback && ip.IsLoopback())) { return errors.New("endpoint not allowed") }
	if c.ControlEndpoint!="" {
		ch,cp,ce:=net.SplitHostPort(c.ControlEndpoint);cn,cne:=strconv.Atoi(cp)
		if ce!=nil||ch!=host||cne!=nil||cn<1024||cn>65535||cn==port||(!ip.IsPrivate()&&!(m.cfg.AllowLoopback&&ip.IsLoopback())){return errors.New("control endpoint mismatch")}
	}
	client := &http.Client{Timeout: 3 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return errors.New("redirect denied") }, Transport: &http.Transport{Proxy: nil, DialContext: (&net.Dialer{Timeout: 2 * time.Second}).DialContext, DisableKeepAlives: true}}
	base := (&url.URL{Scheme: "http", Host: addr}).String()
	res, e := client.Get(base + "/pool/v1/hello")
	if e != nil {
		return e
	}
	var ident identity
	e = json.NewDecoder(io.LimitReader(res.Body, 4096)).Decode(&ident)
	_ = res.Body.Close()
	if e != nil || res.StatusCode != 200 || ident.ID != id || ident.Network != c.Network || !validID(ident.Boot) || !validID(ident.Build) || ident.Endpoint.IP != host || ident.Endpoint.Port != port {
		return errors.New("identity mismatch")
	}
	var nonce [24]byte
	if _, e = rand.Read(nonce[:]); e != nil {
		return e
	}
	ch := challenge{identity: ident, Nonce: hex.EncodeToString(nonce[:]), ExpiresAt: m.now().UnixMilli() + 5000}
	body, _ := json.Marshal(ch)
	res, e = client.Post(base+"/pool/v1/prove", "application/json", bytes.NewReader(body))
	if e != nil {
		return e
	}
	var proof struct {
		ID    string `json:"id"`
		Proof string `json:"proof"`
	}
	e = json.NewDecoder(io.LimitReader(res.Body, 4096)).Decode(&proof)
	_ = res.Body.Close()
	if e != nil || res.StatusCode != 200 || proof.ID != id || m.now().UnixMilli() >= ch.ExpiresAt {
		return errors.New("proof rejected")
	}
	got, e := hex.DecodeString(proof.Proof)
	if e != nil || !hmac.Equal(got, expectedProof(ch, secret)) {
		return errors.New("proof rejected")
	}
	identityBytes,_:=json.Marshal(ident);fingerprint:=sha256.Sum256(identityBytes);epoch:=hex.EncodeToString(fingerprint[:])
	m.mu.Lock();defer m.mu.Unlock()
	if m.storageFault{return errors.New("storage fault; restart required")}
	old,exists:=m.sessions[id];wasLive:=m.liveLocked(id)
	changed:=!exists||old.Boot!=ident.Boot||old.Endpoint!=addr||old.Epoch!=epoch
	if changed {
		d:=cloneState(m.data);d.ServerStates[id]=ServerState{ID:id,Boot:ident.Boot,Endpoint:addr,Epoch:epoch}
		for rid,r:=range d.Rooms {
			if r.Server==id&&!r.Complete&&r.ServerEpoch!=epoch {
				// A board room that provably never started is dropped, not quarantined:
				// it can never start on the new epoch and would block the class forever.
				if notStartedBoardRoom(d,r){if r.ServerBoot==ident.Boot&&hostMayHoldReservation(d,r){m.markHostResetLocked(id,ident.Boot)};if e:=dropBoardRoom(&d,r,"");e!=nil{return e};fmt.Println("HOJA_DIAG room-dropped room="+diagID(rid)+" reason=server-epoch-changed");continue}
				r.Quarantined=true;r.QuarantineReason="server-boot-changed";d.Rooms[rid]=r
			}
			if r.Server==id&&isBoundGame(r.Game)&&r.Complete {
				acked:=false;for _,res:=range d.Results{if res.Room==rid&&res.Acked{acked=true;break}}
				if !acked {r.Quarantined=true;r.QuarantineReason="result-awaiting-ack";d.Rooms[rid]=r}
			}
		}
		if e:=m.commitLocked(d);e!=nil{return e}
	} else if !wasLive {if e:=m.advanceRevisionLocked();e!=nil{return e}}
	if b,ok:=m.hostReset[id];ok&&b!=ident.Boot{delete(m.hostReset,id);fmt.Println("HOJA_DIAG host-reset-done server="+diagID(id))}
	m.sessions[id]=Session{ID:id,Boot:ident.Boot,Endpoint:addr,Epoch:epoch,Seen:m.now().UnixMilli()}
	if !exists||!wasLive||old.Epoch!=epoch {
		for rid:=range m.scores {if r,ok:=m.data.Rooms[rid];ok&&r.Server==id{delete(m.scores,rid)}}
		for rid,r:=range m.data.Rooms {if r.Server==id&&r.ScoreSeq>0{m.requiresFreshSeq[rid]=true}}
	}
	return nil
}
func (m *Main) enqueue(c Command) error {
	if !validID(c.ID) || !validID(c.Server) || !validID(c.Kind) {
		return errors.New("invalid command")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.liveLocked(c.Server) {
		return errors.New("server offline")
	}
	if old, ok := m.commands[c.ID]; ok {
		if old != c {
			return errors.New("command conflict")
		}
		return nil
	}
	if len(m.commands) >= 4096 {
		return errors.New("command queue full")
	}
	m.commands[c.ID] = c
	return nil
}
func (m *Main) ackCommand(id, server string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.commands[id]
	if !ok {
		return nil
	}
	if c.Server != server {
		return fmt.Errorf("wrong server")
	}
	delete(m.commands, id)
	return nil
}
