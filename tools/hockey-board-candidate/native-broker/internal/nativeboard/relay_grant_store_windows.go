//go:build windows

package nativeboard

import (
	"encoding/json"
	"path/filepath"
)

// relay.dat: the board's automatically issued relay grant, DPAPI-protected
// next to dual.dat. Absent = no automatic credentials (legacy trial profile).
const relayGrantFile = "relay.dat"

func openRelayGrantSource(profile string, d dualProfile) relayConfigSource {
	path := filepath.Join(profile, relayGrantFile)
	raw, e := loadProtected(path)
	if e != nil {
		return nil
	}
	defer clear(raw)
	g, e := parseRelayGrant(raw)
	if e != nil || g.Side != "board" || g.Session != d.Session || g.Endpoint != d.Endpoint || g.Publishable != d.Publishable {
		return nil
	}
	api := relayIssueHTTP{Endpoint: g.Endpoint, Publishable: g.Publishable}
	return newRelayTokenSource(g, api, func(n relayGrant) error { return saveRelayGrant(path, n) })
}

func saveRelayGrant(path string, g relayGrant) error {
	if !g.valid() {
		return errDualProfile
	}
	raw, e := json.Marshal(g)
	if e != nil {
		return errDualProfile
	}
	defer clear(raw)
	return saveProtected(path, raw)
}

// For the pairing flow: commit the board grant of a fresh pairing.
func commitRelayGrant(profile string, g relayGrant) error {
	return saveRelayGrant(filepath.Join(profile, relayGrantFile), g)
}
