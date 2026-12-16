package main

import "errors"

// An explicit enrollment group is one physical device, not extra capacity.
// Initially only one host on it may hold an unfinished or unsettled room.
// Omitted groups retain existing independent-host behavior.
func validateDeviceGroups(c Config) error {
    networks := map[string]string{}
    for _, e := range c.Servers {
        if e.DeviceGroup == "" { continue }
        if !validID(e.DeviceGroup) || !validID(e.Network) {
            return errors.New("invalid shared device group")
        }
        if n, ok := networks[e.DeviceGroup]; ok && n != e.Network {
            return errors.New("shared device group crosses networks")
        }
        networks[e.DeviceGroup] = e.Network
    }
    return nil
}

// Call under m.mu. Reservations are authoritative even when a sibling is
// offline, or a P5 restart has not yet recovered its session. A result
// acknowledgement must be durable before allocating to a different sibling.
func (m *Main) deviceGroupAvailableLocked(d persisted, id string) bool {
    en, ok := m.cfg.Servers[id]
    if !ok { return false }
    if en.DeviceGroup == "" { return true }
    for sibling, e := range m.cfg.Servers {
        if sibling == id || e.DeviceGroup != en.DeviceGroup { continue }
        if e.ExternalUsed == nil || *e.ExternalUsed != 0 { return false }
        for _, room := range d.Rooms {
            if room.Server != sibling || cancelledBeforeBinding(d,room) { continue }
            if room.Quarantined || !room.Complete { return false }
            if isBoundGame(room.Game) {
                acked := false
                for _, result := range d.Results {
                    if result.Room == room.ID && result.Acked { acked = true; break }
                }
                if !acked { return false }
            }
        }
    }
    return true
}
