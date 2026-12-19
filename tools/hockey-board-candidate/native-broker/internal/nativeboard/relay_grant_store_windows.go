//go:build windows

package nativeboard

import (
	"encoding/json"
	"path/filepath"
)

// relay.dat: the board's automatically issued relay grant, DPAPI-protected
// next to dual.dat.
const relayGrantFile = "relay.dat"

// The relay credential source for a profile:
//   - automatically issued profile (dual.dat without a stored JWT): always a
//     manager bound to the profile's board ID and topic; with the stored
//     grant if relay.dat matches, otherwise "pending" (issued in the
//     background after USB re-verification);
//   - legacy trial profile with a stored JWT: relay.dat if it matches, else
//     nil (the stored JWT is used as before).
func openRelayGrantSource(profile string, c Credential, d dualProfile) relayConfigSource {
	path := filepath.Join(profile, relayGrantFile)
	save := func(n relayGrant) error { return saveRelayGrant(path, n) }
	var g *relayGrant
	if raw, e := loadProtected(path); e == nil {
		if v, e := parseRelayGrant(raw); e == nil && v.Side == "board" && v.Session == d.Session && v.Endpoint == d.Endpoint && v.Publishable == d.Publishable {
			g = &v
		}
		clear(raw)
	}
	api := relayIssueHTTP{Endpoint: d.Endpoint, Publishable: d.Publishable}
	if d.automaticRelay() {
		return newRelayManager(c.BoardID, d.Session, g, api, save)
	}
	if g == nil {
		return nil
	}
	return newRelayManager(c.BoardID, d.Session, g, api, save)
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
