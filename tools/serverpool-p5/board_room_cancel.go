package main

import (
	"errors"
	"fmt"
	"sort"
)

// Not-started board rooms can be cancelled by their teacher, and are dropped
// automatically when their host epoch is gone. A room counts as not started
// only with durable proof: never Active, not Complete, and no start command
// was ever recorded. A start receipt is persisted (pending) before the host
// is ever asked to prepare (board_room_ops.go), so without one the host
// cannot have begun a countdown or a match. Started matches keep every
// existing rule: they are never cancelled or dropped here.

func startRecorded(d persisted, roomID string) bool {
	for _, x := range d.BoardReceipts {
		if x.RoomID == roomID && x.Action == "start" {
			return true
		}
	}
	return false
}

func notStartedBoardRoom(d persisted, r Room) bool {
	return r.BoardRoom != nil && !r.Complete && !r.Active && !startRecorded(d, r.ID)
}

// The host may still hold this room's reservation if setup was bound or a
// setup command might have reached it.
func hostMayHoldReservation(d persisted, r Room) bool {
	if r.Binding != nil {
		return true
	}
	for _, x := range d.BoardReceipts {
		if x.RoomID == r.ID && x.Action == "setup" && x.Pending {
			return true
		}
	}
	return false
}

// Delete the room and retire every receipt that names it, so a delayed
// replay of any of its commands (open included) cannot act again.
func dropBoardRoom(d *persisted, r Room, extra string) error {
	for k, x := range d.BoardReceipts {
		if x.RoomID == r.ID {
			delete(d.BoardReceipts, k)
			d.BoardAbandoned[k] = true
		}
	}
	if extra != "" {
		d.BoardAbandoned[extra] = true
	}
	if len(d.BoardAbandoned) > 10000 {
		return errors.New("retired command capacity")
	}
	delete(d.Rooms, r.ID)
	return nil
}

// Short, non-secret room/server label for field logs only.
func diagID(s string) string {
	if len(s) > 8 {
		return s[:8]
	}
	return s
}

func (m *Main) markHostResetLocked(server, boot string) {
	if m.hostReset == nil {
		m.hostReset = map[string]string{}
	}
	m.hostReset[server] = boot
}

func (m *Main) hostResetPendingLocked(server string) bool {
	_, ok := m.hostReset[server]
	return ok
}

// Admin (app) view: game hosts to restart because they may still hold a
// cancelled reservation. Cleared when the server is rediscovered with a new boot.
func (m *Main) hostResetPending() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := []string{}
	for id := range m.hostReset {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

func (m *Main) boardRoomCancel(id, token string, q boardRoomCommand) (map[string]any, error) {
	m.boardMu.Lock()
	defer m.boardMu.Unlock()
	if !hex48(q.CommandID) || !hex48(q.RoomID) || q.ExpectedRevision == 0 {
		return nil, errors.New("invalid command")
	}
	key := id + ":" + q.CommandID
	out := map[string]any{"roomId": q.RoomID, "commandId": q.CommandID, "action": "cancel"}
	m.mu.RLock()
	b, ok := m.boardAuthLocked(id, token)
	r, found := m.data.Rooms[q.RoomID]
	retired := m.data.BoardAbandoned[key]
	rev := m.revision
	can := found && notStartedBoardRoom(m.data, r)
	live := found && m.liveLocked(r.Server) && m.sessions[r.Server].Epoch == r.ServerEpoch
	m.mu.RUnlock()
	if !ok {
		return nil, errors.New("unauthorized")
	}
	if !found {
		// Idempotent replay of this cancel: the room is gone and this command was retired with it.
		if retired {
			return out, nil
		}
		return nil, errors.New("room unavailable")
	}
	if !ownBoardRoom(r, b) {
		return nil, errors.New("unauthorized")
	}
	if retired {
		return nil, errors.New("command retired")
	}
	if rev != q.ExpectedRevision {
		return nil, errors.New("stale revision")
	}
	if !can {
		return nil, errors.New("already started")
	}
	// Extra check only: a live host that reports a countdown or match refuses.
	if live && !r.Quarantined && r.Binding != nil && hex48(r.Binding.GameSessionID) {
		if v, e := m.boundBoardStatus(r); e == nil && (v.Phase != "waiting" || v.StartAt != nil) {
			return nil, errors.New("already started")
		}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	current, still := m.data.Rooms[q.RoomID]
	if _, ok = m.boardAuthLocked(id, token); !ok || !still || !ownBoardRoom(current, b) || m.revision != q.ExpectedRevision || !notStartedBoardRoom(m.data, current) || m.data.BoardAbandoned[key] {
		return nil, errors.New("room changed")
	}
	d := cloneState(m.data)
	reset := hostMayHoldReservation(d, current)
	if e := dropBoardRoom(&d, current, key); e != nil {
		return nil, e
	}
	if e := m.commitLocked(d); e != nil {
		return nil, e
	}
	// A host already rediscovered with another boot no longer holds it.
	if s, ok := m.sessions[current.Server]; reset && ok && s.Boot != "" && current.ServerBoot != "" && s.Boot != current.ServerBoot {
		reset = false
	}
	if reset {
		m.markHostResetLocked(current.Server, current.ServerBoot)
	}
	fmt.Println("HOJA_DIAG room-cancelled room=" + diagID(current.ID) + fmt.Sprintf(" hostReset=%t", reset))
	return out, nil
}

// Field diagnostics (stdout, drained by the phone app into logcat): one line
// whenever a board room's host-reported joined/connected counts change.
// Room id prefix and counts only: no names, numbers, tokens or addresses.
func (m *Main) diagStudentsLocked(roomID, phase string, joined, connected int) {
	if m.diagLast == nil {
		m.diagLast = map[string]string{}
	}
	line := fmt.Sprintf("phase=%s joined=%d connected=%d", phase, joined, connected)
	if m.diagLast[roomID] == line {
		return
	}
	m.diagLast[roomID] = line
	fmt.Println("HOJA_DIAG students room=" + diagID(roomID) + " " + line)
}
