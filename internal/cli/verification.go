package cli

import (
	"flag"
	"strings"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/verification"
)

func verificationFlags(flags *flag.FlagSet) *string {
	return flags.String("gate", "", "print one gate (functional, quality or decisions), with its note and its keys")
}

func runVerification(env Env, args []string) error {
	positional, flagArgs := splitPositional(args)
	flags := flagSet("verification")
	gateID := verificationFlags(flags)
	if err := parseFlags(flags, flagArgs); err != nil {
		return err
	}
	if rest := flags.Args(); len(rest) > 0 {
		return Errorf(finding.CodeUsage, "verification takes at most one argument (a key), got %q", rest[0])
	}
	if len(positional) > 1 {
		return Errorf(finding.CodeUsage, "verification takes at most one argument (a key), got %d: %s",
			len(positional), strings.Join(positional, " "))
	}
	if err := verification.LoadErr(); err != nil {
		return Errorf(finding.CodeUsage, "read the bundled verification catalogue: %v", err)
	}

	gateSet := flagWasSet(flags, "gate")
	if gateSet && len(positional) == 1 {
		return Errorf(finding.CodeUsage, "verification takes a key or --gate, not both")
	}

	if gateSet {
		gate, ok := verification.LookupGate(*gateID)
		if !ok {
			return Errorf(finding.CodeUsage, "verification: %q is not a gate; valid gates: %s",
				*gateID, strings.Join(gateIDs(), ", "))
		}
		return env.WriteJSON(struct {
			Gate verification.GateInfo `json:"gate"`
			Keys []string              `json:"keys"`
		}{gate, verification.KeysForGate(gate.ID)})
	}

	if len(positional) == 0 {
		// Structs rather than maps, so the output keeps catalogue order:
		// vocabulary first, then keys gate by gate.
		type keysByGate struct {
			Functional []string `json:"functional"`
			Quality    []string `json:"quality"`
			Decisions  []string `json:"decisions"`
		}
		return env.WriteJSON(struct {
			Gates   []verification.GateInfo `json:"gates"`
			Lands   []verification.Land     `json:"lands"`
			Classes []verification.Class    `json:"classes"`
			Keys    keysByGate              `json:"keys"`
		}{
			Gates:   verification.Gates(),
			Lands:   verification.Lands(),
			Classes: verification.Classes(),
			Keys: keysByGate{
				Functional: verification.KeysForGate(verification.GateFunctional),
				Quality:    verification.KeysForGate(verification.GateQuality),
				Decisions:  verification.KeysForGate(verification.GateDecisions),
			},
		})
	}

	key := positional[0]
	entry, ok := verification.Lookup(key)
	if !ok {
		gate, matched := verification.GateFor(key)
		keys := verification.Keys()
		if matched {
			keys = verification.KeysForGate(gate)
		}
		return Errorf(finding.CodeUsage, "verification: %q is not a catalogue key; valid keys: %s",
			key, strings.Join(keys, ", "))
	}
	return env.WriteJSON(entry)
}

func gateIDs() []string {
	out := []string{}
	for _, gate := range verification.Gates() {
		out = append(out, string(gate.ID))
	}
	return out
}
