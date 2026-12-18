package main

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"time"
)

// Cold-standby relay receiver controller (candidate, default off).
//
// The phone app watches the physical USB data link and reports it over the
// existing loopback admin API (bearer admin token, never the board API).
// The relay receiver runs only while it is needed:
//
//	desired = dualTransport && relay configured &&
//	          (USB link reported lost || some board fence is on "supabase")
//
// So a stable USB link means zero relay connections. A USB loss starts the
// receiver at once so the board's activation request through the relay can be
// received. A returning USB link does NOT stop the receiver by itself: it stops
// only after the board has re-activated the USB path (server fence back on
// "usb"), so a board still on the relay is never cut off. Delayed relay packets
// after that are rejected by the existing epoch fence regardless.
//
// The link report is a hint about physical availability, never authentication:
// it cannot move a fence, open a room or change any board state.

type relayStandbyConfig struct {
	// "probe": no network; marks the receiver running so the phone-side
	// detection and the start/stop timing can be tested on a device.
	// Real relay transports register a factory in relayReceiverFactories.
	Mode string `json:"mode"`
	// "private-realtime-v2": absolute path of the locally provisioned session
	// file (0600, never in Git/APK). Re-read on each receiver start.
	CredentialsFile string `json:"credentialsFile,omitempty"`
	// Opt-in, 0 = off. Cable attached but the board stopped talking over USB
	// (ADB server gone, forward removed, P5 USB listener unreachable): if an
	// authenticated USB board request was seen before and none arrived for
	// this long while the fence is on USB, start the receiver. Only sound if
	// the board sends a bounded USB keepalive (e.g. transport/state) more often
	// than this; otherwise an idle board would open the relay needlessly.
	USBSilenceMs int `json:"usbSilenceMs,omitempty"`
}

// A receiver owns one relay connection. Run blocks until ctx ends or the
// connection fails. handle is the sealed P5 adapter entry point.
type relayReceiver interface {
	Run(ctx context.Context) error
}

var relayReceiverFactories = map[string]func(m *Main, c relayStandbyConfig) (relayReceiver, error){
	"probe":            func(*Main, relayStandbyConfig) (relayReceiver, error) { return probeReceiver{}, nil },

}

type probeReceiver struct{}

func (probeReceiver) Run(ctx context.Context) error { <-ctx.Done(); return nil }

const (
	usbLinkUnknown = "unknown"
	usbLinkPresent = "present"
	usbLinkLost    = "lost"
)

type relayStandbyStatus struct {
	Enabled        bool   `json:"enabled"`
	Mode           string `json:"mode"`
	USBLink        string `json:"usbLink"`
	USBSilent      bool   `json:"usbSilent"`
	Seq            uint64 `json:"seq"`
	CloudFence     bool   `json:"cloudFence"`
	Receiving      bool   `json:"receiving"`
	Starts         uint64 `json:"starts"`
	Stops          uint64 `json:"stops"`
	Failures       uint64 `json:"failures"`
	LastFailureStage string `json:"lastFailureStage"`
	LastStartMs    int64  `json:"lastStartLatencyMs"`
	PhoneUSBAuto   string `json:"phoneUsbAuto"`
	ReceivingSince int64  `json:"receivingSinceUnixMs"`
}

type relayStandby struct {
	m       *Main
	mode    string
	factory func(*Main, relayStandbyConfig) (relayReceiver, error)
	cfg     relayStandbyConfig
	now     func() time.Time
	minGap  time.Duration // restart backoff floor after a failure
	maxGap  time.Duration

	mu        sync.Mutex
	link      string
	seq       uint64
	lostAt    time.Time
	auto      string    // phone-side USB debugging auto-management state (display only)
	autoAt    time.Time
	usbSeen   time.Time // last authenticated board request on the USB listener
	silence   time.Duration
	startedAt time.Time
	cancel    context.CancelFunc
	done      chan struct{}
	st        relayStandbyStatus
	kick      chan struct{}
	stopAll   chan struct{}
	closeOnce sync.Once
	wg        sync.WaitGroup
}

var errStandbyDenied = errors.New("usb link report denied")

func newRelayStandby(m *Main, dual bool, c *relayStandbyConfig) (*relayStandby, error) {
	if c == nil {
		return nil, nil
	}
	f, ok := relayReceiverFactories[c.Mode]
	if !ok || !dual || c.USBSilenceMs < 0 || c.USBSilenceMs > 0 && c.USBSilenceMs < 3000 || c.USBSilenceMs > 600000 {
		return nil, errors.New("relay standby requires dual transport and a known mode")
	}
	if (c.Mode == "private-realtime-v2") != (c.CredentialsFile != "") {
		return nil, errors.New("session file only and always for private-realtime")
	}
	s := &relayStandby{m: m, mode: c.Mode, factory: f, cfg: *c, now: m.now, minGap: time.Second, maxGap: 30 * time.Second,
		link: usbLinkUnknown, kick: make(chan struct{}, 1), stopAll: make(chan struct{})}
	s.silence = time.Duration(c.USBSilenceMs) * time.Millisecond
	s.st = relayStandbyStatus{Enabled: true, Mode: c.Mode, USBLink: usbLinkUnknown, LastStartMs: -1}
	return s, nil
}

// report applies one phone-side link observation. seq must strictly increase
// within this P5 process so a delayed or replayed report cannot flip state.
func (s *relayStandby) report(state string, seq uint64) error {
	if s == nil || (state != usbLinkPresent && state != usbLinkLost) || seq == 0 {
		return errStandbyDenied
	}
	s.mu.Lock()
	if seq <= s.seq {
		s.mu.Unlock()
		return errStandbyDenied
	}
	s.seq = seq
	if state == usbLinkLost && s.link != usbLinkLost {
		s.lostAt = s.now()
	} else if state == usbLinkPresent {
		s.lostAt = time.Time{}
	}
	s.link = state
	s.mu.Unlock()
	s.poke()
	return nil
}

// Phone USB debugging auto-management state, shown to the board for the
// teacher. Display only: never moves a fence, starts a receiver or authorizes.
var phoneUSBAutoStates = map[string]bool{"ready": true, "on": true, "adopted": true, "not-ready": true, "paused": true, "manual-off": true}

func (s *relayStandby) reportAuto(state string) error {
	if s == nil || !phoneUSBAutoStates[state] {
		return errStandbyDenied
	}
	s.mu.Lock()
	s.auto, s.autoAt = state, s.now()
	s.mu.Unlock()
	return nil
}

// autoState is "unknown" when the phone has not reported for 15 s.
func (s *relayStandby) autoState() string {
	if s == nil {
		return "unknown"
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.auto == "" || s.now().Sub(s.autoAt) > 15*time.Second {
		return "unknown"
	}
	return s.auto
}

func (s *relayStandby) poke() {
	if s == nil {
		return
	}
	select {
	case s.kick <- struct{}{}:
	default:
	}
}

func (s *relayStandby) cloudFence() bool {
	s.m.mu.RLock()
	defer s.m.mu.RUnlock()
	for _, f := range s.m.data.BoardTransportFences {
		// A previous process boot is not an authorized live cloud path.
		if f.Path == "supabase" && f.Boot == s.m.boardBoot {
			return true
		}
	}
	return false
}

// touchUSB records an authenticated board request that arrived over USB.
func (s *relayStandby) touchUSB() {
	if s == nil {
		return
	}
	s.mu.Lock()
	wasSilent := s.silentLocked()
	s.usbSeen = s.now()
	s.mu.Unlock()
	if wasSilent {
		s.poke()
	}
}

func (s *relayStandby) silentLocked() bool {
	return s.silence > 0 && s.link == usbLinkPresent && !s.usbSeen.IsZero() && s.now().Sub(s.usbSeen) > s.silence
}

func (s *relayStandby) desired() bool {
	cloud := s.cloudFence()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.st.CloudFence = cloud
	return s.link == usbLinkLost || cloud || s.silentLocked()
}

func (s *relayStandby) status() relayStandbyStatus {
	cloud := s.cloudFence()
	s.mu.Lock()
	defer s.mu.Unlock()
	v := s.st
	v.USBLink, v.Seq, v.CloudFence, v.Receiving, v.USBSilent = s.link, s.seq, cloud, s.cancel != nil, s.silentLocked()
	v.PhoneUSBAuto = "unknown"
	if s.auto != "" && s.now().Sub(s.autoAt) <= 15*time.Second {
		v.PhoneUSBAuto = s.auto
	}
	return v
}

// start runs the controller loop until close.
func (s *relayStandby) start() {
	if s == nil {
		return
	}
	s.wg.Add(1)
	go s.loop()
	s.poke()
}

func (s *relayStandby) close() {
	if s == nil {
		return
	}
	s.closeOnce.Do(func() { close(s.stopAll) })
	s.wg.Wait()
}

func (s *relayStandby) loop() {
	defer s.wg.Done()
	gap := s.minGap
	var retry <-chan time.Time
	var check <-chan time.Time // local-only silence check, no network
	if s.silence > 0 {
		t := time.NewTicker(time.Second)
		defer t.Stop()
		check = t.C
	}
	for {
		select {
		case <-check:
		case <-s.stopAll:
			s.stopReceiver()
			return
		case <-s.kick:
		case <-retry:
			retry = nil
		case <-s.receiverDone():
			// The receiver ended by itself (connection failure). Count it and
			// retry with backoff only if it is still needed: repeated cable
			// flapping or a broken relay must not hammer the relay service.
			s.mu.Lock()
			s.cancel, s.done = nil, nil
			s.st.Failures++
			ranFor := s.now().Sub(s.startedAt)
			s.mu.Unlock()
			if ranFor >= s.maxGap {
				gap = s.minGap // it was healthy for a while; not a flapping relay
			}
			retry = time.After(gap)
			if gap *= 2; gap > s.maxGap {
				gap = s.maxGap
			}
			continue
		}
		want := s.desired()
		s.mu.Lock()
		running := s.cancel != nil
		s.mu.Unlock()
		switch {
		case want && !running && retry == nil:
			if !s.startReceiver() {
				retry = time.After(gap)
				if gap *= 2; gap > s.maxGap {
					gap = s.maxGap
				}
			}
		case !want && running:
			s.stopReceiver()
			retry = nil
			gap = s.minGap
		}
	}
}

func (s *relayStandby) receiverDone() <-chan struct{} {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.done
}

func (s *relayStandby) startReceiver() bool {
	r, e := s.factory(s.m, s.cfg)
	if e != nil || r == nil {
		s.mu.Lock()
		s.st.Failures++
		s.st.LastFailureStage = "session_config"
		s.mu.Unlock()
		return false
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	s.mu.Lock()
	s.cancel, s.done = cancel, done
	now := s.now()
	s.startedAt = now
	s.st.Starts++
	s.st.ReceivingSince = now.UnixMilli()
	s.st.LastStartMs = -1
	if !s.lostAt.IsZero() {
		s.st.LastStartMs = now.Sub(s.lostAt).Milliseconds()
	}
	s.mu.Unlock()
	go func() {
        err := r.Run(ctx)
        if ctx.Err() == nil {
            s.mu.Lock()
            s.st.LastFailureStage = relayFailureStage(err)
            s.mu.Unlock()
        }
        close(done)
    }()
	return true
}

func (s *relayStandby) stopReceiver() {
	s.mu.Lock()
	cancel, done := s.cancel, s.done
	s.cancel, s.done = nil, nil
	if cancel != nil {
		s.st.Stops++
		s.st.ReceivingSince = 0
	}
	s.mu.Unlock()
	if cancel != nil {
		cancel()
		<-done
	}
}

// Loopback admin routes. Bearer admin token is checked by Main.handler first.
//
//	POST /v1/usb-link {"state":"present"|"lost","seq":N}
//	GET  /v1/usb-link  -> relayStandbyStatus (no secrets, no student data)
//	POST /v1/usb-auto {"state":"ready"|"on"|"adopted"|"not-ready"|"paused"|"manual-off"}
func (s *relayStandby) serveAdmin(w http.ResponseWriter, r *http.Request) bool {
	if r.URL.Path != "/v1/usb-link" && r.URL.Path != "/v1/usb-auto" {
		return false
	}
	if s == nil {
		http.Error(w, "relay standby disabled", 409)
		return true
	}
	if r.URL.Path == "/v1/usb-auto" {
		var q struct {
			State string `json:"state"`
		}
		if r.Method != "POST" {
			http.Error(w, "method not allowed", 405)
		} else if !boardDecode(w, r, []string{"state"}, &q) {
			http.Error(w, "invalid request", 400)
		} else if s.reportAuto(q.State) != nil {
			http.Error(w, "invalid state", 409)
		} else {
			boardJSON(w, map[string]bool{"ok": true})
		}
		return true
	}
	switch r.Method {
	case "GET":
		boardJSON(w, s.status())
	case "POST":
		var q struct {
			State string  `json:"state"`
			Seq   *uint64 `json:"seq"`
		}
		if !boardDecode(w, r, []string{"state", "seq"}, &q) || q.Seq == nil {
			http.Error(w, "invalid request", 400)
			return true
		}
		if s.report(q.State, *q.Seq) != nil {
			http.Error(w, "stale or invalid report", 409)
			return true
		}
		boardJSON(w, map[string]bool{"ok": true})
	default:
		http.Error(w, "method not allowed", 405)
	}
	return true
}
