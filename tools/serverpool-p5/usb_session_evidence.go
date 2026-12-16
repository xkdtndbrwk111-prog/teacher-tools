package main

import (
    "net/http"
    "regexp"
    "time"
)

// Optional, memory-only evidence for the local phone supervisor. Not a new
// authentication method, not a transport switch, and never a game mutation.
// All access is serialized by Main.mu. Only the existing authenticated USB
// listener calls record; only the existing local admin handler arms/reads.
const usbEvidenceFresh = 8 * time.Second
const usbEvidenceLimit = 90 * time.Minute
var usbAttemptPattern = regexp.MustCompile("^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$")

type usbSessionEvidence struct {
    Attempt, Board, Class, Boot, tokenHash string
    generation uint64
    armedAt, observedAt time.Time
    epoch, sequence uint64
}
type usbEvidenceTicket struct {
    generation uint64
    arrived time.Time
}
type usbEvidenceScope struct {
    Attempt string `json:"attempt"`
    Board string `json:"boardId"`
    Class string `json:"classId"`
    Boot string `json:"p5Boot"`
}
type usbEvidenceReport struct {
    usbEvidenceScope
    Epoch uint64 `json:"epoch"`
    Sequence uint64 `json:"sequence"`
    AgeMS int64 `json:"ageMs"`
    Source string `json:"source"`
}
func (m *Main) armUSBEvidence(q usbEvidenceScope) bool {
    m.mu.Lock()
    defer m.mu.Unlock()
    if !m.usbEvidenceEnabled || m.storageFault || !usbAttemptPattern.MatchString(q.Attempt) ||
        q.Boot != m.boardBoot || !hex48(q.Board) || !validID(q.Class) { return false }
    b, ok := m.data.Boards[q.Board]
    if !ok || b.ClassID != q.Class { return false }
    prev := m.usbEvidence
    now := m.now()
    if prev.Attempt != "" && (now.Before(prev.armedAt) || now.Sub(prev.armedAt) < usbEvidenceLimit) { return false }
    if prev.generation == ^uint64(0) { return false }
    m.usbEvidence = usbSessionEvidence{Attempt:q.Attempt, Board:q.Board, Class:q.Class, Boot:q.Boot,
        tokenHash:b.TokenHash, generation:prev.generation+1, armedAt:now}
    return true
}
func (m *Main) captureUSBEvidence() usbEvidenceTicket {
    m.mu.RLock(); defer m.mu.RUnlock()
    if !m.usbEvidenceEnabled || m.usbEvidence.Attempt=="" {return usbEvidenceTicket{}}
    return usbEvidenceTicket{m.usbEvidence.generation,m.now()}
}
func (m *Main) recordUSBEvidence(ticket usbEvidenceTicket,id,token string,epoch uint64) {
    if ticket.generation==0 {return}
    m.mu.Lock(); defer m.mu.Unlock()
    e:=&m.usbEvidence
    now:=m.now()
    if !m.usbEvidenceEnabled || m.storageFault || e.Attempt=="" || ticket.generation!=e.generation ||
        id!=e.Board || ticket.arrived.Before(e.armedAt) || now.Before(ticket.arrived) ||
        now.Sub(ticket.arrived)>=usbEvidenceFresh || now.Sub(e.armedAt)>=usbEvidenceLimit ||
        (!e.observedAt.IsZero() && !ticket.arrived.After(e.observedAt)) ||
        e.sequence==^uint64(0) {return}
    b,auth:=m.boardAuthLocked(id,token)
    f,found:=m.data.BoardTransportFences[id]
    if !auth || b.ClassID!=e.Class || m.data.Boards[id].TokenHash!=e.tokenHash ||
        !found || f.Path!="usb" || f.Boot!=e.Boot || e.Boot!=m.boardBoot ||
        epoch==0 || f.Epoch!=epoch {return}
    e.epoch=epoch; e.sequence++; e.observedAt=ticket.arrived
}
func (m *Main) readUSBEvidence(q usbEvidenceScope) (usbEvidenceReport,bool) {
    m.mu.RLock(); defer m.mu.RUnlock()
    e:=m.usbEvidence; now:=m.now()
    b,found:=m.data.Boards[e.Board]; f,fenced:=m.data.BoardTransportFences[e.Board]
    if !m.usbEvidenceEnabled || m.storageFault || e.Attempt=="" || q.Attempt!=e.Attempt ||
        q.Board!=e.Board || q.Class!=e.Class || q.Boot!=e.Boot || e.Boot!=m.boardBoot ||
        !found || b.ClassID!=e.Class || b.TokenHash!=e.tokenHash ||
        !fenced || f.Path!="usb" || f.Boot!=e.Boot || f.Epoch!=e.epoch ||
        e.sequence==0 || now.Before(e.observedAt) || now.Sub(e.observedAt)>=usbEvidenceFresh ||
        now.Before(e.armedAt) || now.Sub(e.armedAt)>=usbEvidenceLimit {return usbEvidenceReport{},false}
    return usbEvidenceReport{q,e.epoch,e.sequence,now.Sub(e.observedAt).Milliseconds(),"authenticated-usb-loopback"},true
}
func (m *Main) clearUSBEvidence(q usbEvidenceScope) bool {
    m.mu.Lock(); defer m.mu.Unlock()
    e:=m.usbEvidence
    if !m.usbEvidenceEnabled || e.Attempt=="" || q.Attempt!=e.Attempt || q.Board!=e.Board ||
        q.Class!=e.Class || q.Boot!=e.Boot {return false}
    m.usbEvidence=usbSessionEvidence{generation:e.generation}
    return true
}

// Called only AFTER the existing local admin bearer/Origin gate. No board
// credentials, student data, relay calls or arbitrary actions in these routes.
func (m *Main) serveUSBEvidenceAdmin(w http.ResponseWriter,r *http.Request) bool {
    switch r.URL.Path {
    case "/v1/usb-session/scope","/v1/usb-session/arm","/v1/usb-session/read","/v1/usb-session/clear":
    default:return false
    }
    if !m.usbEvidenceEnabled {http.NotFound(w,r);return true}
    if r.URL.Path=="/v1/usb-session/scope" {
        if r.Method!="GET" || r.URL.RawQuery!="" {http.Error(w,"invalid request",400);return true}
        m.mu.RLock(); defer m.mu.RUnlock()
        // Single synthetic classroom only. Binding must already exist after
        // the original explicit administrator pairing/claim procedure.
        if m.storageFault || len(m.data.Boards)!=1 {http.Error(w,"USB scope unavailable",409);return true}
        for _,b:=range m.data.Boards {
            if b.ClassID!=usbEvidenceExpectedClass {http.Error(w,"USB scope unavailable",409);return true}
            boardJSON(w,map[string]string{"boardId":b.BoardID,"classId":b.ClassID,"p5Boot":m.boardBoot});return true
        }
        http.Error(w,"USB scope unavailable",409);return true
    }
    if r.Method!="POST" || r.URL.RawQuery!="" {http.Error(w,"invalid request",400);return true}
    var q usbEvidenceScope
    if !boardDecode(w,r,[]string{"attempt","boardId","classId","p5Boot"},&q) {
        http.Error(w,"invalid request",400);return true
    }
    switch r.URL.Path {
    case "/v1/usb-session/arm":
        if m.armUSBEvidence(q) {boardJSON(w,map[string]bool{"ok":true});return true}
    case "/v1/usb-session/read":
        if report,ok:=m.readUSBEvidence(q);ok {boardJSON(w,report);return true}
    case "/v1/usb-session/clear":
        if m.clearUSBEvidence(q) {boardJSON(w,map[string]bool{"ok":true});return true}
    }
    http.Error(w,"USB evidence unavailable",409)
    return true
}
