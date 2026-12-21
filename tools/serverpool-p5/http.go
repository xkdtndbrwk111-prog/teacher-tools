package main

import (
	"bytes"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type apiRequest struct {
	ID       string          `json:"id"`
	Server   string          `json:"server"`
	Endpoint string          `json:"endpoint"`
	Game     string          `json:"game"`
	Seats    int             `json:"seats"`
	Students []string        `json:"students"`
	Score    int             `json:"score"`
	Seq      uint64          `json:"seq"`
	ResultID string          `json:"resultId"`
	Payload  json.RawMessage `json:"payload"`
	Kind     string          `json:"kind"`
	Rate     float64         `json:"rate"`
	PriorSessionID string `json:"priorSessionId"`
	GameSessionID string `json:"gameSessionId"`
	ServerBoot string `json:"serverBoot"`
	SetupDigest string `json:"setupDigest"`
	BoardID string `json:"boardId"`
	ClassID string `json:"classId"`
	ClassLabel string `json:"classLabel"`
	RequestID string `json:"requestId"`
	Replace bool `json:"replace"`
}

func (m *Main) handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		// The first candidate is bound to loopback and uses a trusted test controller.
		// No browser-origin access, real student identity or production permissions.
		if r.Header.Get("Origin") != "" || subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+m.cfg.AdminToken)) != 1 {
			http.Error(w, "forbidden", 403)
			return
		}
        if m.serveUSBEvidenceAdmin(w,r){return}
        if m.usbStandby.serveAdmin(w,r){return}
        if r.Method=="POST"&&(r.URL.Path=="/v1/admission/renew"||r.URL.Path=="/v1/admission/close"){
            var q struct{}
            if !boardDecode(w,r,[]string{},&q){http.Error(w,"invalid request",400);return}
            if e:=m.setAdmission(r.URL.Path=="/v1/admission/renew");e!=nil{http.Error(w,"admission unavailable",409);return}
            boardJSON(w,map[string]bool{"ok":true});return
        }
		if r.Method == "GET" && r.URL.Path == "/v1/retention/audit" {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(m.retentionAudit())
			return
		}
		if r.Method == "GET" && r.URL.Path == "/v1/snapshot" {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(m.snapshot())
			return
		}
		if r.Method == "GET" && r.URL.Path == "/v1/metrics" {
			var u syscall.Rusage
			_ = syscall.Getrusage(syscall.RUSAGE_SELF, &u)
			var mem runtime.MemStats
			runtime.ReadMemStats(&mem)
			rss := int64(-1)
			if b, e := os.ReadFile("/proc/self/status"); e == nil {
				for _, line := range strings.Split(string(b), "\n") {
					if strings.HasPrefix(line, "VmRSS:") {
						f := strings.Fields(line)
						if len(f) >= 2 {
							if n, e := strconv.ParseInt(f[1], 10, 64); e == nil {
								rss = n * 1024
							}
						}
					}
				}
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"cpuMs": float64(u.Utime.Sec+u.Stime.Sec)*1000 + float64(u.Utime.Usec+u.Stime.Usec)/1000, "heapBytes": mem.HeapAlloc, "rssBytes": rss, "goroutines": runtime.NumGoroutine()})
			return
		}
		if r.Method == "GET" && r.URL.Path == "/v1/events" {
			m.events(w, r)
			return
		}
		if r.Method == "GET" && r.URL.Path == "/v1/results" {
			m.mu.RLock()
			if m.storageFault {
				m.mu.RUnlock()
				http.Error(w, "storage fault", 503)
				return
			}
			v := make([]Result, 0, len(m.data.Results))
			for _, x := range m.data.Results {
				v = append(v, x)
			}
			m.mu.RUnlock()
			sort.Slice(v, func(i, j int) bool { return v[i].ID < v[j].ID })
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(v)
			return
		}
		if r.Method == "GET" && r.URL.Path == "/v1/commands" {
			server := r.URL.Query().Get("server")
			m.mu.RLock()
			v := []Command{}
			for _, c := range m.commands {
				if c.Server == server {
					v = append(v, c)
				}
			}
			m.mu.RUnlock()
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(v)
			return
		}
		if r.Method != "POST" {
			http.Error(w, "not found", 404)
			return
		}
		var q apiRequest
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 131072))
		d.DisallowUnknownFields()
		if d.Decode(&q) != nil || d.Decode(new(any)) != io.EOF {
			http.Error(w, "invalid request", 400)
			return
		}
		var e error
		var output json.RawMessage
		proof:=bindingProof{Server:q.Server,Boot:q.ServerBoot,Session:q.GameSessionID}
		switch r.URL.Path {
		case "/v1/board/pair/open":
			code,err:=m.openBoardPairing(q.ClassID,q.ClassLabel,q.Replace);e=err;if e==nil{output,_=json.Marshal(map[string]any{"code":code,"expiresIn":120})}
		case "/v1/board/pair/pending":
			output,e=m.pendingBoardPairing()
		case "/v1/board/pair/approve":
			e=m.approveBoardPairing(q.RequestID,q.BoardID,q.ClassID)
		case "/v1/board/pair/usb-approve":
			e=m.approveUSBBoardPairing(q.RequestID,q.ClassID,q.ClassLabel,q.Replace)
		case "/v1/board/pair/usb-attest":
			e=m.attestUSBBoardPairing(q.RequestID)
		case "/v1/board/pair/usb-reject":
			e=m.rejectUSBBoardPairing(q.RequestID)
		case "/v1/board/revoke":
			e=m.revokeBoard(q.BoardID)
		case "/v1/discover":
			e = m.discover(q.ID, q.Endpoint)
		case "/v1/reserve":
			e = m.reserve(Room{ID: q.ID, Server: q.Server, Game: q.Game, Seats: q.Seats})
		case "/v1/bind-intent":
			e = m.bindIntent(q.ID,q.Server,q.ServerBoot,q.PriorSessionID,q.SetupDigest)
		case "/v1/bind-game":
			e = m.bindGame(q.ID,q.Server,q.ServerBoot,q.GameSessionID,q.SetupDigest)
		case "/v1/start":
			if !m.admissionAllowed(){e=fmt.Errorf("admission paused")}else{e = m.start(q.ID,proof)}
		case "/v1/host-reset/pending":
			output,_=json.Marshal(map[string]any{"servers":m.hostResetPending()})
		case "/v1/release":
			e = m.releasePending(q.ID)
		case "/v1/roster":
			e = m.roster(q.Server, q.ID, q.Students, q.Score, q.Seq,proof)
		case "/v1/result":
			e = m.result(q.Server, q.ID, q.ResultID, q.Payload,proof)
		case "/v1/game/status":
			output,e=m.controlStatus(q.ID)
		case "/v1/game/setup":
			output,e=m.controlSetup(q.ID,q.Payload)
		case "/v1/game/prepare":
			output,e=m.controlPrepare(q.ID,q.Payload)
		case "/v1/game/invitations":
			output,e=m.controlInvitations(q.ID)
		case "/v1/game/recover":
			m.recoverServerResults(q.Server)
		case "/v1/quarantine/release":
			e=m.releaseQuarantine(q.ID)
		case "/v1/command":
			e = m.enqueue(Command{ID: q.ID, Server: q.Server, Kind: q.Kind})
		case "/v1/command/ack":
			e = m.ackCommand(q.ID, q.Server)
		case "/v1/display/rate":
			if q.Rate != 2 && q.Rate != 1 && q.Rate != .5 && q.Rate != .2 {
				e = fmt.Errorf("invalid update rate")
			} else {
				m.mu.Lock()
				m.displayHz = q.Rate
				m.mu.Unlock()
			}
		default:
			http.Error(w, "not found", 404)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if e != nil {
			w.WriteHeader(409)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": e.Error()})
			return
		}
		if len(output)>0 { _,_=w.Write(output);return }
		_ = json.NewEncoder(w).Encode(map[string]bool{"ok": true})
	})
}
func (m *Main) events(w http.ResponseWriter, r *http.Request) {
	raw := r.URL.Query().Get("hz")
	hz := 2.0
	if raw != "" {
		var e error
		hz, e = strconv.ParseFloat(raw, 64)
		if e != nil {
			http.Error(w, "invalid update rate", 400)
			return
		}
	}
	if hz != 2 && hz != 1 && hz != .5 && hz != .2 {
		http.Error(w, "invalid update rate", 400)
		return
	}
	f, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "stream unavailable", 500)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(200)
	f.Flush()
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	var previous []byte
	var lastSent time.Time
	for {
		select {
		case <-r.Context().Done():
			return
		case now := <-ticker.C:
			m.mu.RLock()
			globalHz := m.displayHz
			m.mu.RUnlock()
			effective := min(hz, globalHz)
			if !lastSent.IsZero() && now.Sub(lastSent)+time.Millisecond < time.Duration(float64(time.Second)/effective) {
				continue
			}
			b, e := json.Marshal(m.snapshot())
			if e != nil {
				return
			}
			if bytes.Equal(previous, b) {
				continue
			}
			controller := http.NewResponseController(w)
			_ = controller.SetWriteDeadline(time.Now().Add(2 * time.Second))
			if _, e = fmt.Fprintf(w, "data: %s\n\n", b); e != nil {
				return
			}
			if e = controller.Flush(); e != nil {
				return
			}
			previous = b
			lastSent = now
		}
	}
}
