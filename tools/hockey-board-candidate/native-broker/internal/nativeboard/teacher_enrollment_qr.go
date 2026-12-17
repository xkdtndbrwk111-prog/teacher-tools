package nativeboard

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"sync"
	"time"
)

// Isolated native QR candidate. QR is a short-lived correlation challenge,
// never an authentication credential, URL to fetch, or permission to pair.
// No listener, ADB execution, network request, WebView operation or fallback
// is introduced here. The trusted native adapter is still a prerequisite.
const teacherQRPrefix = "hoja:teacher-enroll:v1:"
const teacherQRTTL = 90 * time.Second
var errTeacherQR = errors.New("teacher QR unavailable")

type teacherQRSession struct {
	mu sync.Mutex
	expected teacherApprovedSetup
	payload string
	expires time.Time
	closed bool
}

// The native caller must independently verify the approved setup before
// presenting the QR. A scanned value cannot supply or modify this snapshot.
func newTeacherQRSession(setup teacherApprovedSetup) (*teacherQRSession, string, error) {
	// Validate setup shape using the existing pairing contract. The dummy
	// code is never sent or retained; a real P5 code is separately required.
	q := usbOnlyPairInput{Endpoint: setup.Endpoint, Pin: setup.Pin, BoardID: setup.BoardID, ClassID: setup.ClassID, ADB: setup.ADB, Code: "00000000"}
	if !validTeacherPairInputs(q, setup.Boot) {
		return nil, "", errTeacherQR
	}
	var nonce [32]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return nil, "", errTeacherQR
	}
	payload := teacherQRPrefix + hex.EncodeToString(nonce[:])
	return &teacherQRSession{expected: setup, payload: payload, expires: time.Now().Add(teacherQRTTL)}, payload, nil
}

// Canonical scanner syntax only. Neither URL decoding nor whitespace
// normalization is allowed. No endpoint, pin, token, code or roster in QR.
func validTeacherQRPayload(raw string) bool {
	if len(raw) != len(teacherQRPrefix)+64 || raw[:len(teacherQRPrefix)] != teacherQRPrefix {
		return false
	}
	for _, c := range raw[len(teacherQRPrefix):] {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}

func (s *teacherQRSession) closeLocked() {
	s.closed = true
	s.payload = ""
	s.expected = teacherApprovedSetup{}
}

func (s *teacherQRSession) cancel() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closeLocked()
}

// Only a trusted native adapter may call this method, after verifying the
// phone's explicit scan/approval over the independently trusted setup path.
// Merely possessing the QR does not authorize this call. The adapter must
// obtain the existing short P5 code securely and hold the profile lock in
// pair; the existing RequestPair, phone approval, single ClaimPair, DPAPI
// commit and live verification still run unchanged.
// A QR attempt is consumed before invoking pairing, even if pairing fails.
func (s *teacherQRSession) enroll(ctx context.Context, scanned string, verified teacherApprovedSetup, code string, pair teacherPreparedPair) teacherEnrollmentState {
	s.mu.Lock()
	if s.closed || !time.Now().Before(s.expires) || ctx.Err() != nil {
		s.closeLocked()
		s.mu.Unlock()
		if ctx.Err() != nil { return teacherCancelled }
		return teacherSetupRequired
	}
	q := usbOnlyPairInput{Endpoint: verified.Endpoint, Pin: verified.Pin, BoardID: verified.BoardID, ClassID: verified.ClassID, ADB: verified.ADB, Code: code}
	if !validTeacherQRPayload(scanned) || subtle.ConstantTimeCompare([]byte(scanned), []byte(s.payload)) != 1 ||
		verified != s.expected || !validTeacherPairInputs(q, verified.Boot) || pair == nil {
		// Close on mismatch; a new offer requires fresh approved setup.
		s.closeLocked()
		s.mu.Unlock()
		return teacherSetupRequired
	}
	s.closeLocked()
	s.mu.Unlock()
	if ctx.Err() != nil { return teacherCancelled }
	// Existing enrollment procedure reserves the durable attempt marker;
	// this QR gate does not replace that protection after process restart.
	return pair(ctx, q, verified.Boot)
}
