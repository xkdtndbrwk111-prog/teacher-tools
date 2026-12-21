package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func cancelFixture(t *testing.T) (*Main, string, string, string, Config, string, *identity) {
	t.Helper()
	m, _, _, path, cfg, addr, ident, _ := newControlFixture(t, func(q controlRequest) testControlReply {
		if q.Action == "capabilities" {
			return testControlReply{"ok", json.RawMessage(`{"schema":1,"games":["puzzle-bubble"],"modes":{"individual":true},"maxSeats":30,"maxClasses":2,"maxRounds":1,"formats":["single"]}`), false}
		}
		return testControlReply{"rejected", json.RawMessage(`{}`), false}
	})
	board := strings.Repeat("a", 48)
	code, e := m.startBoardPairing("class-a", "1반")
	if e != nil {
		t.Fatal(e)
	}
	rid, claim, e := m.requestBoardPairing(code, board)
	if e != nil {
		t.Fatal(e)
	}
	if e = m.approveBoardPairing(rid, board, "class-a"); e != nil {
		t.Fatal(e)
	}
	token, _, e := m.claimBoardPairing(rid, claim)
	if e != nil {
		t.Fatal(e)
	}
	_ = path
	return m, board, token, path, cfg, addr, ident
}

func openTestRoom(t *testing.T, m *Main, board, token, cmd string) string {
	t.Helper()
	out, e := m.openPrivateBoardRoom(board, token, boardOpen{cmd, m.revision, boundGame, "individual", "private", 4, 30000, nil})
	if e != nil {
		t.Fatal(e)
	}
	return out["roomId"].(string)
}

func bindTestRoom(t *testing.T, m *Main, room string, boot string) {
	t.Helper()
	prior, rules, session := strings.Repeat("1", 48), strings.Repeat("2", 64), strings.Repeat("3", 48)
	if e := m.bindIntent(room, "s1", boot, prior, rules); e != nil {
		t.Fatal(e)
	}
	if e := m.bindGame(room, "s1", boot, session, rules); e != nil {
		t.Fatal(e)
	}
}

func recordStart(t *testing.T, m *Main, board, room string, pending bool) {
	t.Helper()
	m.mu.Lock()
	defer m.mu.Unlock()
	d := cloneState(m.data)
	cmd := strings.Repeat("e", 48)
	d.BoardReceipts[board+":"+cmd] = BoardReceipt{BoardID: board, CommandID: cmd, Digest: strings.Repeat("f", 64), RoomID: room, Action: "start", Pending: pending}
	if e := m.commitLocked(d); e != nil {
		t.Fatal(e)
	}
}

// Field 2026-12-21: a never-started room stayed and blocked every new room.
func TestBoardCancelNotStartedRoomFreesTheClass(t *testing.T) {
	m, board, token, path, cfg, addr, _ := cancelFixture(t)
	open := strings.Repeat("c", 48)
	room := openTestRoom(t, m, board, token, open)
	if _, e := m.openPrivateBoardRoom(board, token, boardOpen{strings.Repeat("d", 48), m.revision, boundGame, "individual", "private", 4, 30000, nil}); e == nil {
		t.Fatal("second room while one is open")
	}
	cur, e := m.boardCurrent(board, token)
	if e != nil || cur["room"].(*boardCurrentRoom).CanCancel != true {
		t.Fatal("reserved room must be cancellable", e)
	}
	cancel := boardRoomCommand{strings.Repeat("9", 48), m.revision, room}
	if _, e = m.boardRoomCancel(board, strings.Repeat("0", 64), cancel); e == nil {
		t.Fatal("cancel without credential")
	}
	out, e := m.boardRoomCancel(board, token, cancel)
	if e != nil || out["action"] != "cancel" || out["roomId"] != room {
		t.Fatal("cancel", e)
	}
	if _, ok := m.data.Rooms[room]; ok {
		t.Fatal("room still stored")
	}
	if again, e := m.boardRoomCancel(board, token, cancel); e != nil || again["roomId"] != room {
		t.Fatal("cancel replay must be idempotent", e)
	}
	if len(m.hostResetPending()) != 0 {
		t.Fatal("unbound room needs no host reset")
	}
	if cur, e = m.boardCurrent(board, token); e != nil || cur["room"].(*boardCurrentRoom) != nil {
		t.Fatal("board must return home", e)
	}
	// A late replay of the cancelled room's open command cannot reopen it.
	if _, e = m.openPrivateBoardRoom(board, token, boardOpen{open, m.revision, boundGame, "individual", "private", 4, 30000, nil}); e == nil {
		t.Fatal("retired open accepted")
	}
	openTestRoom(t, m, board, token, strings.Repeat("d", 48))
	// Durable across a P5 restart.
	n, e := openMain(path, cfg)
	if e != nil {
		t.Fatal(e)
	}
	if e = n.discover("s1", addr); e != nil {
		t.Fatal(e)
	}
	if _, ok := n.data.Rooms[room]; ok || len(n.data.Rooms) != 1 {
		t.Fatal("cancel not durable")
	}
}

func TestBoardCancelBoundRoomRequiresHostResetBeforeReuse(t *testing.T) {
	m, board, token, _, _, addr, ident := cancelFixture(t)
	room := openTestRoom(t, m, board, token, strings.Repeat("c", 48))
	bindTestRoom(t, m, room, ident.Boot)
	if _, e := m.boardRoomCancel(board, token, boardRoomCommand{strings.Repeat("9", 48), m.revision, room}); e != nil {
		t.Fatal(e)
	}
	if got := m.hostResetPending(); len(got) != 1 || got[0] != "s1" {
		t.Fatal("bound host must be reset", got)
	}
	// The host still holds the old reservation: no new room on it yet.
	if _, e := m.openPrivateBoardRoom(board, token, boardOpen{strings.Repeat("d", 48), m.revision, boundGame, "individual", "private", 4, 30000, nil}); e == nil {
		t.Fatal("open on a host that holds a cancelled reservation")
	}
	// Same boot rediscovered (for example a Wi-Fi flap) keeps the reset pending.
	if e := m.discover("s1", addr); e != nil {
		t.Fatal(e)
	}
	if len(m.hostResetPending()) != 1 {
		t.Fatal("reset cleared without a host restart")
	}
	ident.Boot = strings.Repeat("b", 48)
	if e := m.discover("s1", addr); e != nil {
		t.Fatal(e)
	}
	if len(m.hostResetPending()) != 0 {
		t.Fatal("restarted host still pending")
	}
	openTestRoom(t, m, board, token, strings.Repeat("d", 48))
}

func TestBoardCancelRefusesStartedOrStartingRooms(t *testing.T) {
	for _, pending := range []bool{true, false} {
		m, board, token, _, _, _, ident := cancelFixture(t)
		room := openTestRoom(t, m, board, token, strings.Repeat("c", 48))
		bindTestRoom(t, m, room, ident.Boot)
		recordStart(t, m, board, room, pending)
		cur, e := m.boardCurrent(board, token)
		if e != nil || cur["room"].(*boardCurrentRoom).CanCancel {
			t.Fatal("start intent must not be cancellable", e)
		}
		if _, e = m.boardRoomCancel(board, token, boardRoomCommand{strings.Repeat("9", 48), m.revision, room}); e == nil {
			t.Fatal("cancel after a start command")
		}
		if _, ok := m.data.Rooms[room]; !ok {
			t.Fatal("started room removed")
		}
	}
	m, board, token, _, _, _, ident := cancelFixture(t)
	room := openTestRoom(t, m, board, token, strings.Repeat("c", 48))
	bindTestRoom(t, m, room, ident.Boot)
	if e := m.start(room, bindingProof{Server: "s1", Boot: ident.Boot, Session: strings.Repeat("3", 48)}); e != nil {
		t.Fatal(e)
	}
	if _, e := m.boardRoomCancel(board, token, boardRoomCommand{strings.Repeat("9", 48), m.revision, room}); e == nil {
		t.Fatal("cancel of an active match")
	}
}

// Field 2026-12-21: after a classroom-server restart the board stayed on
// "상세 경기 정보 확인 중" because the old room became permanently unavailable.
func TestHostRestartDropsNotStartedRoomButKeepsStartedSafety(t *testing.T) {
	m, board, token, path, cfg, addr, ident := cancelFixture(t)
	room := openTestRoom(t, m, board, token, strings.Repeat("c", 48))
	bindTestRoom(t, m, room, ident.Boot)
	ident.Boot = strings.Repeat("b", 48)
	if e := m.discover("s1", addr); e != nil {
		t.Fatal(e)
	}
	if _, ok := m.data.Rooms[room]; ok {
		t.Fatal("not-started room survived its host")
	}
	if len(m.hostResetPending()) != 0 || !m.eligibleLocked("s1") {
		t.Fatal("restarted host must be usable")
	}
	cur, e := m.boardCurrent(board, token)
	if e != nil || cur["room"].(*boardCurrentRoom) != nil || cur["controlReady"] != true {
		t.Fatal("board must return home with controls", e)
	}
	next := openTestRoom(t, m, board, token, strings.Repeat("d", 48))
	bindTestRoom(t, m, next, ident.Boot)
	recordStart(t, m, board, next, true)
	ident.Boot = strings.Repeat("7", 48)
	if e = m.discover("s1", addr); e != nil {
		t.Fatal(e)
	}
	r, ok := m.data.Rooms[next]
	if !ok || !r.Quarantined || r.QuarantineReason != "server-boot-changed" {
		t.Fatal("a room with a start intent keeps the existing quarantine")
	}
	n, e := openMain(path, cfg)
	if e != nil {
		t.Fatal(e)
	}
	if _, ok := n.data.Rooms[room]; ok {
		t.Fatal("drop not durable")
	}
}
