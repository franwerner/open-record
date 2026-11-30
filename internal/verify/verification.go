package verify

import (
	"strings"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/verification"
)

// VerificationQuery is what `verification` was asked: a key, a --gate, or
// neither. HasKey and HasGate say whether each was given at all, so an empty
// value given on purpose is told apart from one never given.
type VerificationQuery struct {
	Key     string
	HasKey  bool
	Gate    string
	HasGate bool
}

// GateKeys is `verification --gate GATE`: the gate, with its note, and its
// keys in catalogue order.
type GateKeys struct {
	Gate verification.GateInfo `json:"gate"`
	Keys []string              `json:"keys"`
}

// KeysByGate lists the keys gate by gate. A struct rather than a map, so the
// output keeps catalogue order.
type KeysByGate struct {
	Functional []string `json:"functional"`
	Quality    []string `json:"quality"`
	Decisions  []string `json:"decisions"`
}

// VerificationOverview is `verification` with neither a key nor a gate:
// vocabulary first, then keys gate by gate.
type VerificationOverview struct {
	Gates   []verification.GateInfo `json:"gates"`
	Lands   []verification.Land     `json:"lands"`
	Classes []verification.Class    `json:"classes"`
	Keys    KeysByGate              `json:"keys"`
}

// Verification answers `verification` from the bundled catalogue: a
// GateKeys for a gate, a VerificationOverview for nothing, or the
// verification.Entry of one key. A key and a gate together, an unknown gate
// and an unknown key are usage findings; an unknown key lists the keys of the
// gate it most likely meant.
func Verification(query VerificationQuery) (any, error) {
	if err := verification.LoadErr(); err != nil {
		return nil, finding.Errorf(finding.CodeUsage, "read the bundled verification catalogue: %v", err)
	}
	if query.HasGate && query.HasKey {
		return nil, finding.Errorf(finding.CodeUsage, "verification takes a key or --gate, not both")
	}

	if query.HasGate {
		gate, ok := verification.LookupGate(query.Gate)
		if !ok {
			return nil, finding.Errorf(finding.CodeUsage, "verification: %q is not a gate; valid gates: %s",
				query.Gate, strings.Join(gateIDs(), ", "))
		}
		return GateKeys{Gate: gate, Keys: verification.KeysForGate(gate.ID)}, nil
	}

	if !query.HasKey {
		return VerificationOverview{
			Gates:   verification.Gates(),
			Lands:   verification.Lands(),
			Classes: verification.Classes(),
			Keys: KeysByGate{
				Functional: verification.KeysForGate(verification.GateFunctional),
				Quality:    verification.KeysForGate(verification.GateQuality),
				Decisions:  verification.KeysForGate(verification.GateDecisions),
			},
		}, nil
	}

	entry, ok := verification.Lookup(query.Key)
	if !ok {
		gate, matched := verification.GateFor(query.Key)
		keys := verification.Keys()
		if matched {
			keys = verification.KeysForGate(gate)
		}
		return nil, finding.Errorf(finding.CodeUsage, "verification: %q is not a catalogue key; valid keys: %s",
			query.Key, strings.Join(keys, ", "))
	}
	return entry, nil
}

func gateIDs() []string {
	out := []string{}
	for _, gate := range verification.Gates() {
		out = append(out, string(gate.ID))
	}
	return out
}
