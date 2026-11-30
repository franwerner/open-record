package verification

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"
)

// The catalogue's three gates ship a fixed number of entries: eleven aspects
// of a functional spec, sixteen quality attributes, and one entry per concern
// topic (sixty).
func TestGateCounts(t *testing.T) {
	cases := []struct {
		gate Gate
		want int
	}{
		{GateFunctional, 11},
		{GateQuality, 16},
		{GateDecisions, 60},
	}
	for _, c := range cases {
		if got := len(KeysForGate(c.gate)); got != c.want {
			t.Errorf("gate %q has %d entries, want %d", c.gate, got, c.want)
		}
	}
	if got, want := len(Keys()), 11+16+60; got != want {
		t.Errorf("Keys() returned %d entries total, want %d", got, want)
	}
}

func TestLoadErrIsNilOnAWorkingBuild(t *testing.T) {
	if err := LoadErr(); err != nil {
		t.Fatalf("the embedded verification catalogue failed to load: %v", err)
	}
}

// The file holds exactly the four top-level collections and nothing else, and
// every object in it carries only the fields the schema names — a typo in a
// field name would otherwise decode silently to an empty value.
func TestFileHasNoUnknownFields(t *testing.T) {
	raw, err := os.ReadFile("verification.json")
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Gates   []GateInfo `json:"gates"`
		Lands   []Land     `json:"lands"`
		Classes []Class    `json:"classes"`
		Entries []Entry    `json:"entries"`
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&file); err != nil {
		t.Fatalf("verification.json does not match the schema: %v", err)
	}
}

func TestVocabularyIsClosed(t *testing.T) {
	gateIDs := []Gate{}
	for _, gate := range Gates() {
		gateIDs = append(gateIDs, gate.ID)
		if gate.Title == "" || gate.KeyedBy == "" || gate.Note == "" {
			t.Errorf("gate %q is missing its title, keyed_by or note: %+v", gate.ID, gate)
		}
	}
	if want := []Gate{GateFunctional, GateQuality, GateDecisions}; !equal(gateIDs, want) {
		t.Errorf("gates = %v, want %v", gateIDs, want)
	}

	landIDs := []string{}
	for _, land := range Lands() {
		landIDs = append(landIDs, land.ID)
		if land.Means == "" || land.ChecksRegistry == "" {
			t.Errorf("land %q is missing its means or checks_registry", land.ID)
		}
	}
	if want := []string{"on-change", "pre-merge", "pre-release", "production", "manual"}; !equal(landIDs, want) {
		t.Errorf("lands = %v, want %v", landIDs, want)
	}

	classIDs := []string{}
	for _, class := range Classes() {
		classIDs = append(classIDs, class.ID)
		if class.Means == "" || class.AssignedWhen == "" {
			t.Errorf("class %q is missing its means or assigned_when", class.ID)
		}
	}
	if want := []string{"full-check", "partial-check+audit", "manual-only"}; !equal(classIDs, want) {
		t.Errorf("classes = %v, want %v", classIDs, want)
	}
}

func TestGate3NoteSaysItCarriesNoQuestion(t *testing.T) {
	gate, ok := LookupGate("decisions")
	if !ok {
		t.Fatal("decisions gate not found")
	}
	if !bytes.Contains([]byte(gate.Note), []byte("Gate 3 carries no `Question` field")) {
		t.Errorf("gate 3's note lost the no-Question fact: %q", gate.Note)
	}
}

// Every entry carries every required field, uses only vocabulary values, and
// has a key no other entry has. Gate 1 and 2 entries ask a question; gate 3
// entries never do (the question lives with the concern topic).
func TestEveryEntryIsWellFormed(t *testing.T) {
	gates := map[Gate]bool{}
	for _, gate := range Gates() {
		gates[gate.ID] = true
	}
	lands := map[string]bool{}
	for _, land := range Lands() {
		lands[land.ID] = true
	}
	classes := map[string]bool{}
	for _, class := range Classes() {
		classes[class.ID] = true
	}

	seen := map[string]bool{}
	for _, entry := range Entries() {
		if seen[entry.Key] {
			t.Errorf("key %q appears more than once", entry.Key)
		}
		seen[entry.Key] = true

		if entry.Key == "" || entry.BindsTo == "" || entry.RecordMustSay == "" || entry.Mechanism == "" {
			t.Errorf("%q is missing a required field: %+v", entry.Key, entry)
		}
		if entry.Examples == nil {
			t.Errorf("%q has no examples list (it must be [] when empty)", entry.Key)
		}
		if !gates[entry.Gate] {
			t.Errorf("%q: gate %q is not in the vocabulary", entry.Key, entry.Gate)
		}
		if !lands[entry.Lands] {
			t.Errorf("%q: lands %q is not in the vocabulary", entry.Key, entry.Lands)
		}
		if !classes[entry.Class] {
			t.Errorf("%q: class %q is not in the vocabulary", entry.Key, entry.Class)
		}
		hasQuestion := entry.Question != ""
		if entry.Gate == GateDecisions && hasQuestion {
			t.Errorf("%q (gate 3) carries a question", entry.Key)
		}
		if entry.Gate != GateDecisions && !hasQuestion {
			t.Errorf("%q (gate %s) is missing its question", entry.Key, entry.Gate)
		}
		if gate, ok := GateFor(entry.Key); !ok || gate != entry.Gate {
			t.Errorf("GateFor(%q) = %q, %v; the entry says %q", entry.Key, gate, ok, entry.Gate)
		}
	}
}

func TestLookupFoldsCase(t *testing.T) {
	entry, ok := Lookup("Security/Rate-Limiting")
	if !ok {
		t.Fatal("Lookup did not fold case")
	}
	if entry.Key != "security/rate-limiting" {
		t.Errorf("Key = %q, want the lowercase form", entry.Key)
	}
}

func TestLookupReturnsTheEntryFields(t *testing.T) {
	entry, ok := Lookup("all/test-quality")
	if !ok {
		t.Fatal("all/test-quality not found")
	}
	if entry.Gate != GateFunctional || entry.Lands != "pre-merge" || entry.Class != "partial-check+audit" {
		t.Errorf("unexpected fields: %+v", entry)
	}
	if entry.ClassNote == "" {
		t.Error("all/test-quality lost the note that qualifies its class")
	}
	if !equal(entry.Examples, []string{"go-mutesting", "Stryker"}) {
		t.Errorf("examples = %v", entry.Examples)
	}
}

func TestUnknownKeyIsNotAnError(t *testing.T) {
	if _, ok := Lookup("no-such-key"); ok {
		t.Error("an invented key was found in the catalogue")
	}
	if _, ok := LookupGate("no-such-gate"); ok {
		t.Error("an invented gate was found in the catalogue")
	}
}

// GateFor is read only when Lookup already missed, to decide which gate's
// keys an unknown-key error should list.
func TestGateFor(t *testing.T) {
	cases := []struct {
		key       string
		wantGate  Gate
		wantMatch bool
	}{
		{"flow/typo", GateFunctional, true},
		{"process/typo", GateFunctional, true},
		{"lifecycle/typo", GateFunctional, true},
		{"all/typo", GateFunctional, true},
		{"rule", GateFunctional, true}, // gate 1's one bare key
		{"security/typo", GateDecisions, true},
		{"structure/typo", GateDecisions, true},
		{"delivery/typo", GateDecisions, true},
		{"latancy", GateQuality, true}, // bare word, not "rule" -> gate 2 guess
		{"throughpuut", GateQuality, true},
		{"nonsense/typo", "", false}, // a "/" whose prefix matches neither vocabulary
	}
	for _, c := range cases {
		gate, matched := GateFor(c.key)
		if matched != c.wantMatch {
			t.Errorf("GateFor(%q) matched = %v, want %v", c.key, matched, c.wantMatch)
			continue
		}
		if matched && gate != c.wantGate {
			t.Errorf("GateFor(%q) = %q, want %q", c.key, gate, c.wantGate)
		}
	}
}

func equal[T comparable](a, b []T) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
